package main

import (
	"errors"
	"fmt"
	"net/mail"
	"strings"

	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

type account struct {
	id    int32
	email string
	role  string
}

func (a *app) refreshSession() error {
	if a.user.id == 0 {
		return nil
	}
	err := a.db.QueryRow(a.ctx, `
		SELECT u.email, r.name FROM shop_user AS u
		JOIN shop_user_role AS r ON r.id = u.role_id
		WHERE u.id = $1`, a.user.id).Scan(&a.user.email, &a.user.role)
	if errors.Is(err, pgx.ErrNoRows) {
		a.user = account{}
		return nil
	}
	return err
}

func (a *app) login(args []string) error {
	if a.user.id != 0 {
		return errors.New("Sign out before signing in again")
	}
	password, err := a.readPassword("Password")
	if err != nil {
		return err
	}
	var user account
	var hash string
	err = a.db.QueryRow(a.ctx, `
		SELECT u.id, u.email, r.name, u.password_hash FROM shop_user AS u
		JOIN shop_user_role AS r ON r.id = u.role_id
		WHERE u.email = $1`, strings.ToLower(args[0])).Scan(&user.id, &user.email, &user.role, &hash)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if user.id == 0 || bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		if err := a.sessionEvent(nil, "LOGIN", "Login failed"); err != nil {
			return err
		}
		return errors.New("401 Invalid email or password")
	}
	if err := a.sessionEvent(user.id, "LOGIN", "User logged in"); err != nil {
		return err
	}
	a.user = user
	fmt.Printf("Signed in as %s (%s)\n", user.email, user.role)
	return nil
}

func (a *app) sessionEvent(actor any, action, message string) error {
	_, err := a.db.Exec(a.ctx, `
		INSERT INTO audit_log (user_id, message, action, created_at)
		VALUES ($1, $2, $3, CURRENT_TIMESTAMP)`, actor, message, action)
	return err
}

func (a *app) logout() error {
	id := a.user.id
	a.user = account{}
	if err := a.sessionEvent(id, "LOGOUT", "User logged out"); err != nil {
		return err
	}
	fmt.Println("Signed out")
	return nil
}

func (a *app) userFields() ([]string, error) {
	values, err := a.fields("Email", "First name", "Surname")
	if err != nil {
		return nil, err
	}
	address, err := mail.ParseAddress(values[0])
	if err != nil || address.Address != values[0] {
		return nil, errors.New("Enter a valid email address")
	}
	if values[1] == "" || values[2] == "" {
		return nil, errors.New("First name and surname are required")
	}
	values[0] = strings.ToLower(values[0])
	return values, nil
}

func (a *app) newPassword() (string, error) {
	password, err := a.readPassword("New password")
	if err != nil {
		return "", err
	}
	if len(password) < 8 || len(password) > 72 {
		return "", errors.New("Password must contain 8 to 72 bytes")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(hash), err
}

func (a *app) register(_ []string) error {
	if a.user.id != 0 {
		return errors.New("Sign out before registering")
	}
	return a.createUser("customer")
}

func (a *app) addUser(args []string) error { return a.createUser(args[0]) }

func (a *app) createUser(role string) error {
	if !validRole(role) {
		return errors.New("Role must be customer, manager, or admin")
	}
	values, err := a.userFields()
	if err != nil {
		return err
	}
	hash, err := a.newPassword()
	if err != nil {
		return err
	}
	var id int32
	err = a.inTransaction(func() error {
		err := a.db.QueryRow(a.ctx, `
			INSERT INTO shop_user (role_id, email, first_name, surname, password_hash)
			VALUES ((SELECT id FROM shop_user_role WHERE name = $1), $2, $3, $4, $5)
			RETURNING id`, role, values[0], values[1], values[2], hash).Scan(&id)
		if err != nil {
			return err
		}
		if _, err := a.db.Exec(a.ctx, `
			INSERT INTO cart (user_id, created_at, updated_at)
			VALUES ($1, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, id); err != nil {
			return err
		}
		if _, err := a.db.Exec(a.ctx, "INSERT INTO wishlist (user_id) VALUES ($1)", id); err != nil {
			return err
		}
		actor := a.user.id
		if actor == 0 {
			actor = id
		}
		return a.auditEvent(actor, "CREATE", "shop_user", id, "User created")
	})
	if err == nil {
		fmt.Printf("Created user %d\n", id)
	}
	return err
}

func validRole(role string) bool {
	return role == "customer" || role == "manager" || role == "admin"
}

func (a *app) profile(_ []string) error {
	return a.userDetails(a.user.id)
}

func (a *app) editProfile(_ []string) error { return a.writeUser(a.user.id) }

func (a *app) users(_ []string) error {
	return a.list(`
		SELECT u.id, u.email, u.first_name, u.surname, r.name AS role
		FROM shop_user AS u JOIN shop_user_role AS r ON r.id = u.role_id
		ORDER BY u.id`)
}

func (a *app) showUser(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.userDetails(id[0])
}

func (a *app) userDetails(id int32) error {
	return a.list(`
		SELECT u.id, u.email, u.first_name, u.surname, r.name AS role
		FROM shop_user AS u JOIN shop_user_role AS r ON r.id = u.role_id
		WHERE u.id = $1`, id)
}

func (a *app) editUser(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.writeUser(id[0])
}

func (a *app) writeUser(id int32) error {
	values, err := a.userFields()
	if err != nil {
		return err
	}
	return a.change("UPDATE", "shop_user", `
		UPDATE shop_user SET email = $1, first_name = $2, surname = $3
		WHERE id = $4 RETURNING id`, values[0], values[1], values[2], id)
}

func (a *app) changePassword(_ []string) error {
	password, err := a.readPassword("Current password")
	if err != nil {
		return err
	}
	var oldHash string
	if err := a.db.QueryRow(a.ctx, "SELECT password_hash FROM shop_user WHERE id = $1", a.user.id).Scan(&oldHash); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(oldHash), []byte(password)) != nil {
		return errors.New("401 Incorrect current password")
	}
	hash, err := a.newPassword()
	if err != nil {
		return err
	}
	return a.change("UPDATE", "shop_user", `
		UPDATE shop_user SET password_hash = $1
		WHERE id = $2 AND password_hash = $3 RETURNING id`, hash, a.user.id, oldHash)
}

func (a *app) setRole(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	if !validRole(args[1]) {
		return errors.New("Role must be customer, manager, or admin")
	}
	return a.change("UPDATE", "shop_user", `
		UPDATE shop_user SET role_id = (SELECT id FROM shop_user_role WHERE name = $1)
		WHERE id = $2 RETURNING id`, args[1], id[0])
}

func (a *app) deleteUser(args []string) error {
	ids, err := numbers(args[0])
	if err != nil {
		return err
	}
	id := ids[0]
	err = a.inTransaction(func() error {
		var target int32
		if err := a.db.QueryRow(a.ctx, "SELECT id FROM shop_user WHERE id = $1 FOR UPDATE", id).Scan(&target); err != nil {
			return err
		}
		var hasOrders bool
		if err := a.db.QueryRow(a.ctx, "SELECT EXISTS (SELECT 1 FROM shop_order WHERE user_id = $1)", id).Scan(&hasOrders); err != nil {
			return err
		}
		if hasOrders {
			return errors.New("This account has orders and cannot be deleted")
		}
		for _, query := range []string{
			"DELETE FROM cart_item WHERE cart_id = (SELECT id FROM cart WHERE user_id = $1)",
			"DELETE FROM cart WHERE user_id = $1",
			"DELETE FROM wishlist_item WHERE wishlist_id = (SELECT id FROM wishlist WHERE user_id = $1)",
			"DELETE FROM wishlist WHERE user_id = $1",
			"DELETE FROM review WHERE user_id = $1",
			"DELETE FROM shop_user WHERE id = $1",
		} {
			if _, err := a.db.Exec(a.ctx, query, id); err != nil {
				return err
			}
		}
		var actor any = a.user.id
		if a.user.id == id {
			actor = nil
		}
		return a.auditEvent(actor, "DELETE", "shop_user", id, "User deleted")
	})
	if err == nil {
		if a.user.id == id {
			a.user = account{}
		}
		fmt.Printf("Deleted user %d\n", id)
	}
	return err
}

func (a *app) audit(_ []string) error {
	return a.list(`
		SELECT l.id, l.created_at, u.email AS actor, l.action, l.entity_type, l.entity_id, l.message
		FROM audit_log AS l LEFT JOIN shop_user AS u ON u.id = l.user_id
		ORDER BY l.created_at DESC, l.id DESC`)
}
