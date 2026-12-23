package main

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

func (a *app) cart(_ []string) error {
	return a.list(`
		SELECT p.id AS product_id, p.name, ci.quantity, p.price::text,
		       (ci.quantity * p.price)::text AS line_total, p.stock_q, p.is_active
		FROM cart AS c
		JOIN cart_item AS ci ON ci.cart_id = c.id
		JOIN product AS p ON p.id = ci.product_id
		WHERE c.user_id = $1 ORDER BY p.id`, a.user.id)
}

func (a *app) addCartItem(args []string) error {
	values, err := numbers(args...)
	if err != nil {
		return err
	}
	err = a.inTransaction(func() error {
		if _, err := a.db.Exec(a.ctx, "CALL add_to_cart($1, $2, $3)", a.user.id, values[0], values[1]); err != nil {
			return err
		}
		var cartID int32
		if err := a.db.QueryRow(a.ctx, "SELECT id FROM cart WHERE user_id = $1", a.user.id).Scan(&cartID); err != nil {
			return err
		}
		return a.auditEvent(a.user.id, "UPDATE", "cart", cartID, "Product added to cart")
	})
	if err == nil {
		fmt.Println("Cart updated")
	}
	return err
}

func (a *app) modifyCart(operation string) func([]string) error {
	return func(args []string) error {
		values, err := numbers(args...)
		if err != nil {
			return err
		}
		err = a.inTransaction(func() error {
			var cartID int32
			err := a.db.QueryRow(a.ctx, "SELECT id FROM cart WHERE user_id = $1 FOR NO KEY UPDATE", a.user.id).Scan(&cartID)
			if errors.Is(err, pgx.ErrNoRows) {
				return errors.New("The cart is empty")
			}
			if err != nil {
				return err
			}
			var query string
			params := []any{cartID}
			switch operation {
			case "set":
				query = `UPDATE cart_item AS ci SET quantity = $3
					FROM product AS p WHERE ci.cart_id = $1 AND ci.product_id = $2
					  AND p.id = ci.product_id AND (p.is_active OR $3 <= ci.quantity)`
				params = append(params, values[0], values[1])
			case "remove":
				query = "DELETE FROM cart_item WHERE cart_id = $1 AND product_id = $2"
				params = append(params, values[0])
			case "clear":
				query = "DELETE FROM cart_item WHERE cart_id = $1"
			}
			tag, err := a.db.Exec(a.ctx, query, params...)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				return errors.New("No matching cart item to change")
			}
			if _, err := a.db.Exec(a.ctx, "UPDATE cart SET updated_at = GREATEST(updated_at, CURRENT_TIMESTAMP) WHERE id = $1", cartID); err != nil {
				return err
			}
			return a.auditEvent(a.user.id, "UPDATE", "cart", cartID, "Cart updated")
		})
		if err == nil {
			fmt.Println("Cart updated")
		}
		return err
	}
}

func (a *app) wishlist(_ []string) error {
	return a.list(`
		SELECT p.id AS product_id, p.name, p.price::text, p.is_active, wi.added_at
		FROM wishlist AS w
		JOIN wishlist_item AS wi ON wi.wishlist_id = w.id
		JOIN product AS p ON p.id = wi.product_id
		WHERE w.user_id = $1 ORDER BY wi.added_at DESC, wi.id DESC`, a.user.id)
}

func (a *app) addWish(args []string) error {
	product, err := numbers(args[0])
	if err != nil {
		return err
	}
	err = a.inTransaction(func() error {
		if _, err := a.db.Exec(a.ctx, `
			INSERT INTO wishlist (user_id) VALUES ($1)
			ON CONFLICT (user_id) DO NOTHING`, a.user.id); err != nil {
			return err
		}
		var id int32
		err := a.db.QueryRow(a.ctx, `
			INSERT INTO wishlist_item (wishlist_id, product_id, added_at)
			SELECT w.id, p.id, CURRENT_TIMESTAMP FROM wishlist AS w CROSS JOIN product AS p
			WHERE w.user_id = $1 AND p.id = $2 AND p.is_active
			ON CONFLICT (wishlist_id, product_id) DO NOTHING RETURNING id`, a.user.id, product[0]).Scan(&id)
		if errors.Is(err, pgx.ErrNoRows) {
			return errors.New("The product is unavailable or already on the wishlist")
		}
		if err != nil {
			return err
		}
		return a.auditEvent(a.user.id, "CREATE", "wishlist_item", id, "Product added to wishlist")
	})
	if err == nil {
		fmt.Println("Wishlist updated")
	}
	return err
}

func (a *app) removeWish(args []string) error {
	product, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.change("DELETE", "wishlist_item", `
		DELETE FROM wishlist_item AS wi USING wishlist AS w
		WHERE wi.wishlist_id = w.id AND w.user_id = $1 AND wi.product_id = $2
		RETURNING wi.id`, a.user.id, product[0])
}

func (a *app) checkout(args []string) error {
	var orderID int32
	err := a.inTransaction(func() error {
		return a.db.QueryRow(a.ctx, "CALL checkout_cart($1, $2, NULL)", a.user.id, args[0]).Scan(&orderID)
	})
	if err == nil {
		fmt.Printf("Created order %d\n", orderID)
	}
	return err
}

func (a *app) orders(_ []string) error {
	return a.list(`
		SELECT so.id AS order_id, u.email, os.name AS status, so.total::text,
		       so.created_at, latest.payment_status
		FROM shop_order AS so
		JOIN shop_user AS u ON u.id = so.user_id
		JOIN order_status AS os ON os.id = so.status_id
		LEFT JOIN LATERAL (
		    SELECT ps.name AS payment_status
		    FROM payment AS pay JOIN payment_status AS ps ON ps.id = pay.status_id
		    WHERE pay.order_id = so.id ORDER BY pay.created_at DESC, pay.id DESC LIMIT 1
		) AS latest ON TRUE
		WHERE so.user_id = $1 OR $2 ORDER BY so.created_at DESC, so.id DESC`, a.user.id, a.allowed("staff"))
}

func (a *app) order(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	var visible bool
	if err := a.db.QueryRow(a.ctx, "SELECT EXISTS (SELECT 1 FROM shop_order WHERE id = $1 AND (user_id = $2 OR $3))",
		id[0], a.user.id, a.allowed("staff")).Scan(&visible); err != nil {
		return err
	}
	if !visible {
		return errors.New("Order not found")
	}
	if err := a.list(`
		SELECT so.id, os.name AS status, so.total::text, so.address, so.created_at
		FROM shop_order AS so JOIN order_status AS os ON os.id = so.status_id WHERE so.id = $1`, id[0]); err != nil {
		return err
	}
	if err := a.list(`
		SELECT oi.product_id, p.name, oi.quantity, oi.unit_price::text,
		       (oi.quantity * oi.unit_price)::text AS line_total
		FROM order_item AS oi JOIN product AS p ON p.id = oi.product_id
		WHERE oi.order_id = $1 ORDER BY oi.product_id`, id[0]); err != nil {
		return err
	}
	return a.list(`
		SELECT pay.id AS payment_id, pay.amount::text, ps.name AS payment_status, pay.created_at
		FROM payment AS pay JOIN payment_status AS ps ON ps.id = pay.status_id
		WHERE pay.order_id = $1 ORDER BY pay.created_at DESC, pay.id DESC`, id[0])
}

func (a *app) setOrderStatus(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	err = a.inTransaction(func() error {
		_, err := a.db.Exec(a.ctx, "CALL change_order_status($1, $2, $3)", a.user.id, id[0], args[1])
		return err
	})
	if err == nil {
		fmt.Printf("Order %d status is %s\n", id[0], args[1])
	}
	return err
}

func (a *app) pay(args []string) error {
	order, err := numbers(args[0])
	if err != nil {
		return err
	}
	var paymentID int32
	err = a.inTransaction(func() error {
		if err := a.db.QueryRow(a.ctx, "CALL record_order_payment($1, $2, NULL)", order[0], args[1]).Scan(&paymentID); err != nil {
			return err
		}

		_, err := a.db.Exec(a.ctx, `
			UPDATE audit_log SET user_id = $1
			WHERE entity_type = 'payment' AND entity_id = $2 AND action = 'PAYMENT' AND user_id IS NULL`,
			a.user.id, paymentID)
		return err
	})
	if err == nil {
		fmt.Printf("Recorded payment %d\n", paymentID)
	}
	return err
}

func (a *app) orderStats(_ []string) error {
	return a.list(`
		SELECT os.name AS status, COUNT(so.id) AS order_count,
		       COALESCE(SUM(so.total), 0)::text AS total_order_value,
		       ROUND(AVG(so.total), 2)::text AS average_order_value
		FROM order_status AS os LEFT JOIN shop_order AS so ON so.status_id = os.id
		GROUP BY os.id, os.name ORDER BY os.id`)
}
