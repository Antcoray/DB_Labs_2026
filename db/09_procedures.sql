BEGIN;

CREATE OR REPLACE PROCEDURE add_to_cart(
    IN p_user_id INTEGER,
    IN p_product_id INTEGER,
    IN p_quantity INTEGER
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_cart_id INTEGER;
BEGIN
    IF p_quantity IS NULL OR p_quantity <= 0 THEN
        RAISE EXCEPTION 'Quantity must be positive' USING ERRCODE = '22023';
    END IF;

    IF EXISTS (SELECT 1 FROM product WHERE id = p_product_id AND NOT is_active) THEN
        RAISE EXCEPTION 'Product % is inactive', p_product_id USING ERRCODE = '23514';
    END IF;

    INSERT INTO cart (user_id, created_at, updated_at)
    VALUES (p_user_id, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)
    ON CONFLICT (user_id) DO NOTHING;

    SELECT id INTO STRICT v_cart_id
    FROM cart
    WHERE user_id = p_user_id
    FOR NO KEY UPDATE;

    INSERT INTO cart_item (cart_id, product_id, quantity)
    VALUES (v_cart_id, p_product_id, p_quantity)
    ON CONFLICT (cart_id, product_id) DO UPDATE
    SET quantity = cart_item.quantity + EXCLUDED.quantity;

    UPDATE cart
    SET updated_at = GREATEST(updated_at, CURRENT_TIMESTAMP)
    WHERE id = v_cart_id;
END;
$$;

CREATE OR REPLACE PROCEDURE checkout_cart(
    IN p_user_id INTEGER,
    IN p_address TEXT,
    OUT p_order_id INTEGER
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_cart_id INTEGER;
    v_items cart_item[];
BEGIN
    IF NULLIF(btrim(p_address), '') IS NULL THEN
        RAISE EXCEPTION 'A delivery address is required' USING ERRCODE = '22023';
    END IF;

    SELECT id INTO v_cart_id
    FROM cart
    WHERE user_id = p_user_id
    FOR NO KEY UPDATE;

    WITH removed_items AS (
        DELETE FROM cart_item AS ci
        WHERE ci.cart_id = v_cart_id
        RETURNING ci AS item
    )
    SELECT array_agg(item) INTO v_items
    FROM removed_items;

    IF v_items IS NULL THEN
        RAISE EXCEPTION 'The cart for user % is empty', p_user_id USING ERRCODE = '22023';
    END IF;

    PERFORM p.id
    FROM unnest(v_items) AS ci
    JOIN product AS p ON p.id = ci.product_id
    ORDER BY p.id
    FOR NO KEY UPDATE OF p;

    IF EXISTS (
        SELECT 1
        FROM unnest(v_items) AS ci
        LEFT JOIN product AS p ON p.id = ci.product_id
        WHERE p.id IS NULL OR NOT p.is_active OR ci.quantity > p.stock_q
    ) THEN
        RAISE EXCEPTION 'The cart contains an unavailable product or exceeds stock'
            USING ERRCODE = '23514';
    END IF;

    INSERT INTO shop_order (user_id, status_id, total, address, created_at)
    SELECT p_user_id,
        (SELECT id FROM order_status WHERE name = 'new'),
        SUM(ci.quantity * p.price),
        btrim(p_address),
        CURRENT_TIMESTAMP
    FROM unnest(v_items) AS ci
    JOIN product AS p ON p.id = ci.product_id
    RETURNING id INTO p_order_id;

    INSERT INTO order_item (order_id, product_id, quantity, unit_price)
    SELECT p_order_id, p.id, ci.quantity, p.price
    FROM unnest(v_items) AS ci
    JOIN product AS p ON p.id = ci.product_id;

    UPDATE product AS p
    SET stock_q = p.stock_q - ci.quantity
    FROM unnest(v_items) AS ci
    WHERE p.id = ci.product_id;

    UPDATE cart
    SET updated_at = GREATEST(updated_at, CURRENT_TIMESTAMP)
    WHERE id = v_cart_id;

    INSERT INTO audit_log (user_id, message, action, created_at, entity_type, entity_id)
    VALUES (p_user_id, 'Order created', 'CREATE', CURRENT_TIMESTAMP, 'shop_order', p_order_id);
END;
$$;

CREATE OR REPLACE PROCEDURE record_order_payment(
    IN p_order_id INTEGER,
    IN p_status TEXT,
    OUT p_payment_id INTEGER
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_amount NUMERIC(10, 2);
    v_status_id INTEGER;
BEGIN
    SELECT total INTO v_amount
    FROM shop_order
    WHERE id = p_order_id
    FOR NO KEY UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order % does not exist', p_order_id USING ERRCODE = '23503';
    END IF;

    SELECT id INTO v_status_id FROM payment_status WHERE name = p_status;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Unknown payment status %', p_status USING ERRCODE = '22023';
    END IF;

    INSERT INTO payment (order_id, amount, status_id, created_at)
    VALUES (p_order_id, v_amount, v_status_id, CURRENT_TIMESTAMP)
    RETURNING id INTO p_payment_id;

    INSERT INTO audit_log (message, action, created_at, entity_type, entity_id)
    VALUES ('Payment attempt marked ' || p_status, 'PAYMENT', CURRENT_TIMESTAMP, 'payment', p_payment_id);
END;
$$;

CREATE OR REPLACE PROCEDURE change_order_status(
    IN p_actor_id INTEGER,
    IN p_order_id INTEGER,
    IN p_status TEXT
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_old_status_id INTEGER;
    v_new_status_id INTEGER;
BEGIN
    IF NOT EXISTS (
        SELECT 1
        FROM shop_user AS u
        JOIN shop_user_role AS r ON r.id = u.role_id
        WHERE u.id = p_actor_id AND r.name IN ('manager', 'admin')
    ) THEN
        RAISE EXCEPTION 'Only managers and administrators can change order status'
            USING ERRCODE = '42501';
    END IF;

    SELECT id INTO v_new_status_id FROM order_status WHERE name = p_status;
    IF NOT FOUND THEN
        RAISE EXCEPTION 'Unknown order status %', p_status USING ERRCODE = '22023';
    END IF;

    SELECT status_id INTO v_old_status_id
    FROM shop_order
    WHERE id = p_order_id
    FOR NO KEY UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Order % does not exist', p_order_id USING ERRCODE = '23503';
    END IF;
    IF v_old_status_id = v_new_status_id THEN
        RETURN;
    END IF;

    UPDATE shop_order SET status_id = v_new_status_id WHERE id = p_order_id;

    INSERT INTO audit_log (user_id, message, action, created_at, entity_type, entity_id)
    VALUES (
        p_actor_id, 'Status changed to ' || p_status, 'ORDER_STATUS_CHANGE',
        CURRENT_TIMESTAMP, 'shop_order', p_order_id
    );
END;
$$;

COMMIT;
