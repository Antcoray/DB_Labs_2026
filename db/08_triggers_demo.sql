-- первый триггер
BEGIN;
SELECT 'до' AS этап,
    cart_id,
    product_id,
    quantity
FROM cart_item
WHERE cart_id = 4
    AND product_id = 1;
DO $$ BEGIN
UPDATE cart_item
SET quantity = 16
WHERE cart_id = 4
    AND product_id = 1;
RAISE EXCEPTION 'Expected the stock trigger to reject the update';
EXCEPTION
WHEN check_violation THEN RAISE NOTICE '%',
SQLERRM;
END;
$$;
SELECT 'после' AS этап,
    cart_id,
    product_id,
    quantity
FROM cart_item
WHERE cart_id = 4
    AND product_id = 1;
ROLLBACK;
-- второй
BEGIN;
SELECT 'до' AS этап,
    p.order_id,
    ps.name AS платёж,
    os.name AS заказ
FROM payment p
    JOIN payment_status ps ON ps.id = p.status_id
    JOIN shop_order o ON o.id = p.order_id
    JOIN order_status os ON os.id = o.status_id
WHERE p.id = 1;
UPDATE payment
SET status_id = (
        SELECT id
        FROM payment_status
        WHERE name = 'success'
    )
WHERE id = 1;
SELECT 'после' AS этап,
    p.order_id,
    ps.name AS платёж,
    os.name AS заказ
FROM payment p
    JOIN payment_status ps ON ps.id = p.status_id
    JOIN shop_order o ON o.id = p.order_id
    JOIN order_status os ON os.id = o.status_id
WHERE p.id = 1;
ROLLBACK;
-- третий
BEGIN;
SELECT 'до' AS этап,
    o.id AS заказ,
    os.name AS статус,
    p.id AS товар,
    i.quantity AS в_заказе,
    p.stock_q AS на_складе
FROM shop_order o
    JOIN order_status os ON os.id = o.status_id
    JOIN order_item i ON i.order_id = o.id
    JOIN product p ON p.id = i.product_id
WHERE o.id = 4;
UPDATE shop_order
SET status_id = (
        SELECT id
        FROM order_status
        WHERE name = 'cancelled'
    )
WHERE id = 4;
SELECT 'после' AS этап,
    o.id AS заказ,
    os.name AS статус,
    p.id AS товар,
    i.quantity AS в_заказе,
    p.stock_q AS на_складе
FROM shop_order o
    JOIN order_status os ON os.id = o.status_id
    JOIN order_item i ON i.order_id = o.id
    JOIN product p ON p.id = i.product_id
WHERE o.id = 4;
ROLLBACK;