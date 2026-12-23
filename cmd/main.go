package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/term"
)

type app struct {
	ctx   context.Context
	db    *pgx.Conn
	input *bufio.Reader
	user  account
}

type command struct {
	usage string
	role  string
	argc  int
	run   func([]string) error
}

func main() {
	dsn := flag.String("dsn", "", "PostgreSQL connection URL (defaults to DATABASE_URL or the Compose database)")
	flag.Parse()
	if *dsn == "" {
		*dsn = os.Getenv("DATABASE_URL")
	}
	if *dsn == "" {
		*dsn = "postgres://postgres:postgres@localhost:5432/db_lr?sslmode=disable"
	}

	ctx := context.Background()
	connect, cancel := context.WithTimeout(ctx, 5*time.Second)
	db, err := pgx.Connect(connect, *dsn)
	cancel()
	if err != nil {
		fmt.Fprintln(os.Stderr, "Database connection failed:", err)
		os.Exit(1)
	}
	defer db.Close(ctx)

	a := app{ctx: ctx, db: db, input: bufio.NewReader(os.Stdin)}
	a.run()
}

func (a *app) commands() []command {
	return []command{
		{"catalog [-page N] [-category NAME] [-brand NAME] [-search TEXT] [-sort asc|desc]", "", -1, a.catalog},
		{"product ID", "", 1, a.product},
		{"categories", "", 0, a.categories},
		{"brands", "", 0, a.brands},
		{"register", "", 0, a.register},
		{"login EMAIL", "", 1, a.login},
		{"logout", "signed-in", 0, func([]string) error { return a.logout() }},
		{"profile", "signed-in", 0, a.profile},
		{"profile-edit", "signed-in", 0, a.editProfile},
		{"password", "signed-in", 0, a.changePassword},
		{"cart", "customer", 0, a.cart},
		{"cart-add PRODUCT QUANTITY", "customer", 2, a.addCartItem},
		{"cart-set PRODUCT QUANTITY", "customer", 2, a.modifyCart("set")},
		{"cart-remove PRODUCT", "customer", 1, a.modifyCart("remove")},
		{"cart-clear", "customer", 0, a.modifyCart("clear")},
		{"wishlist", "customer", 0, a.wishlist},
		{"wish-add PRODUCT", "customer", 1, a.addWish},
		{"wish-remove PRODUCT", "customer", 1, a.removeWish},
		{"checkout ADDRESS", "customer", 1, a.checkout},
		{"orders", "signed-in", 0, a.orders},
		{"order ID", "signed-in", 1, a.order},
		{"review-add PRODUCT RATING", "signed-in", 2, a.addReview},
		{"review-edit ID RATING", "signed-in", 2, a.editReview},
		{"review-delete ID", "signed-in", 1, a.deleteReview},
		{"products", "staff", 0, a.allProducts},
		{"product-add", "staff", 0, a.writeProduct},
		{"product-edit ID", "staff", 1, a.writeProduct},
		{"product-hide ID", "staff", 1, a.hideProduct},
		{"product-delete ID", "staff", 1, a.deleteProduct},
		{"category-add", "staff", 0, a.writeCategory},
		{"category-edit ID", "staff", 1, a.writeCategory},
		{"category-delete ID", "staff", 1, a.deleteCategory},
		{"brand-add", "staff", 0, a.writeBrand},
		{"brand-edit ID", "staff", 1, a.writeBrand},
		{"brand-delete ID", "staff", 1, a.deleteBrand},
		{"order-status ID STATUS", "staff", 2, a.setOrderStatus},
		{"pay ORDER STATUS", "staff", 2, a.pay},
		{"order-stats", "staff", 0, a.orderStats},
		{"users", "admin", 0, a.users},
		{"user ID", "admin", 1, a.showUser},
		{"user-add ROLE", "admin", 1, a.addUser},
		{"user-edit ID", "admin", 1, a.editUser},
		{"user-role ID ROLE", "admin", 2, a.setRole},
		{"user-delete ID", "admin", 1, a.deleteUser},
		{"audit", "admin", 0, a.audit},
	}
}

func (a *app) run() {
	commands := a.commands()
	fmt.Println("Shop CLI. Type help for available commands.")
	for {
		line, err := a.read("shop> ")
		if err != nil {
			if !errors.Is(err, io.EOF) {
				fmt.Fprintln(os.Stderr, err)
			}
			break
		}
		args, err := splitArgs(line)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		if len(args) == 0 {
			continue
		}
		if args[0] == "quit" || args[0] == "exit" {
			break
		}
		if err := a.dispatch(commands, args); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) {
				fmt.Fprintln(os.Stderr, pgErr.Message)
			} else if !errors.Is(err, io.EOF) {
				fmt.Fprintln(os.Stderr, err)
			}
		}
	}
	if a.user.id != 0 {
		if err := a.logout(); err != nil {
			fmt.Fprintln(os.Stderr, err)
		}
	}
}

func (a *app) dispatch(commands []command, args []string) error {
	if err := a.refreshSession(); err != nil {
		return err
	}
	if args[0] == "help" {
		for _, c := range commands {
			if a.allowed(c.role) {
				fmt.Println(c.usage)
			}
		}
		fmt.Println("help\nquit\nUse double quotes around arguments containing spaces.")
		return nil
	}
	for _, c := range commands {
		name, _, _ := strings.Cut(c.usage, " ")
		if name != args[0] {
			continue
		}
		if !a.allowed(c.role) {
			if a.user.id == 0 {
				return errors.New("401 Sign in first")
			}
			return errors.New("403 This command is unavailable to your role")
		}
		if c.argc >= 0 && len(args)-1 != c.argc {
			return fmt.Errorf("Usage: %s", c.usage)
		}
		return c.run(args[1:])
	}
	return errors.New("Unknown command. Type help for available commands")
}

func (a *app) allowed(role string) bool {
	switch role {
	case "":
		return true
	case "signed-in":
		return a.user.id != 0
	case "staff":
		return a.user.role == "manager" || a.user.role == "admin"
	default:
		return a.user.role == role
	}
}

func splitArgs(line string) ([]string, error) {
	var args []string
	for line = strings.TrimSpace(line); line != ""; line = strings.TrimSpace(line) {
		if line[0] == '"' {
			token, err := strconv.QuotedPrefix(line)
			if err != nil {
				return nil, errors.New("Invalid quoted argument")
			}
			value, err := strconv.Unquote(token)
			if err != nil {
				return nil, err
			}
			args = append(args, value)
			line = line[len(token):]
		} else if end := strings.IndexAny(line, " \t"); end >= 0 {
			args = append(args, line[:end])
			line = line[end:]
		} else {
			return append(args, line), nil
		}
	}
	return args, nil
}

func (a *app) read(prompt string) (string, error) {
	fmt.Print(prompt)
	line, err := a.input.ReadString('\n')
	if err != nil && !(errors.Is(err, io.EOF) && line != "") {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func (a *app) fields(prompts ...string) ([]string, error) {
	values := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		value, err := a.read(prompt + ": ")
		if err != nil {
			return nil, err
		}
		values = append(values, strings.TrimSpace(value))
	}
	return values, nil
}

func (a *app) readPassword(prompt string) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return a.read(prompt + ": ")
	}
	fmt.Print(prompt + ": ")
	password, err := term.ReadPassword(fd)
	fmt.Println()
	return string(password), err
}

func numbers(args ...string) ([]int32, error) {
	values := make([]int32, 0, len(args))
	for _, arg := range args {
		value, err := strconv.ParseInt(arg, 10, 32)
		if err != nil || value <= 0 {
			return nil, fmt.Errorf("Expected a positive integer, got %q", arg)
		}
		values = append(values, int32(value))
	}
	return values, nil
}

func (a *app) inTransaction(work func() error) (err error) {
	if _, err = a.db.Exec(a.ctx, "BEGIN"); err != nil {
		return err
	}
	finished := false
	defer func() {
		if finished {
			return
		}
		rollbackCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, rollbackErr := a.db.Exec(rollbackCtx, "ROLLBACK"); rollbackErr != nil {
			_ = a.db.Close(rollbackCtx)
			err = errors.Join(err, fmt.Errorf("ROLLBACK failed: %w", rollbackErr))
		}
	}()

	if err = work(); err != nil {
		return err
	}
	tag, err := a.db.Exec(a.ctx, "COMMIT")
	if err != nil {
		return err
	}
	finished = true
	if tag.String() != "COMMIT" {
		return pgx.ErrTxCommitRollback
	}
	return nil
}

func (a *app) auditEvent(actor any, action, entity string, id int32, message string) error {
	_, err := a.db.Exec(a.ctx, `
		INSERT INTO audit_log (user_id, message, action, created_at, entity_type, entity_id)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP, $4, NULLIF($5, 0))`,
		actor, message, action, entity, id)
	return err
}

func (a *app) change(action, entity, query string, args ...any) error {
	var id int32
	err := a.inTransaction(func() error {
		if err := a.db.QueryRow(a.ctx, query, args...).Scan(&id); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return errors.New("No matching record")
			}
			return err
		}
		return a.auditEvent(a.user.id, action, entity, id, action+" "+entity)
	})
	if err == nil {
		fmt.Printf("%s %s %d\n", action, entity, id)
	}
	return err
}
