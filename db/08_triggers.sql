BEGIN;

CREATE OR REPLACE FUNCTION check_cart_item_stock()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    v_stock INTEGER;
BEGIN
    IF TG_OP = 'UPDATE'
        AND NEW.cart_id = OLD.cart_id
        AND NEW.product_id = OLD.product_id
        AND NEW.quantity <= OLD.quantity THEN
        RETURN NEW;
    END IF;

    SELECT p.stock_q INTO v_stock
    FROM product AS p
    WHERE p.id = NEW.product_id;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Product % does not exist', NEW.product_id USING ERRCODE = '23503';
    END IF;
    IF NEW.quantity > v_stock THEN
        RAISE EXCEPTION 'Product % has only % units available', NEW.product_id, v_stock
            USING ERRCODE = '23514';
    END IF;

    RETURN NEW;
END;
$$;

CREATE OR REPLACE TRIGGER cart_item_check_stock
BEFORE INSERT OR UPDATE OF cart_id, product_id, quantity ON cart_item
FOR EACH ROW
EXECUTE FUNCTION check_cart_item_stock();

CREATE OR REPLACE FUNCTION mark_order_paid()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    v_order_status TEXT;
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM payment_status
        WHERE id = NEW.status_id AND name = 'success'
    ) THEN
        RETURN NEW;
    END IF;

    SELECT os.name
    INTO v_order_status
    FROM shop_order AS so
    JOIN order_status AS os ON os.id = so.status_id
    WHERE so.id = NEW.order_id
    FOR NO KEY UPDATE OF so;

    IF v_order_status = 'cancelled' THEN
        RAISE EXCEPTION 'Cancelled order % cannot be paid', NEW.order_id USING ERRCODE = '23514';
    ELSIF v_order_status = 'new' THEN
        UPDATE shop_order
        SET status_id = (SELECT id FROM order_status WHERE name = 'paid')
        WHERE id = NEW.order_id;
    END IF;

    RETURN NEW;
END;
$$;

CREATE OR REPLACE TRIGGER payment_mark_order_paid
AFTER INSERT OR UPDATE OF status_id ON payment
FOR EACH ROW
EXECUTE FUNCTION mark_order_paid();

CREATE OR REPLACE FUNCTION restore_cancelled_order_stock()
RETURNS trigger
LANGUAGE plpgsql
AS $$
DECLARE
    v_cancelled_status_id INTEGER;
BEGIN
    SELECT id INTO STRICT v_cancelled_status_id
    FROM order_status
    WHERE name = 'cancelled';

    IF OLD.status_id = v_cancelled_status_id THEN
        RAISE EXCEPTION 'Cancelled order % cannot change status', NEW.id USING ERRCODE = '23514';
    END IF;

    IF NEW.status_id = v_cancelled_status_id THEN
        PERFORM p.id
        FROM order_item AS oi
        JOIN product AS p ON p.id = oi.product_id
        WHERE oi.order_id = NEW.id
        ORDER BY p.id
        FOR NO KEY UPDATE OF p;

        UPDATE product AS p
        SET stock_q = p.stock_q + oi.quantity
        FROM order_item AS oi
        WHERE oi.order_id = NEW.id AND oi.product_id = p.id;
    END IF;

    RETURN NEW;
END;
$$;

CREATE OR REPLACE TRIGGER order_restore_stock_on_cancel
AFTER UPDATE OF status_id ON shop_order
FOR EACH ROW
WHEN (OLD.status_id IS DISTINCT FROM NEW.status_id)
EXECUTE FUNCTION restore_cancelled_order_stock();

COMMIT;
