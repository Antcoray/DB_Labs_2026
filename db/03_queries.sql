-- 1)
SELECT *
FROM product
ORDER BY id;
-- 2)
SELECT *
FROM product
WHERE price BETWEEN 1000 AND 3000
ORDER BY price,
    id;
-- 3)
SELECT name,
    price,
    is_active AS active
FROM product
WHERE price <= 1000
ORDER BY price,
    id;
-- 4)
SELECT id,
    name,
    price,
    stock_q
FROM product
WHERE category_id = 1
    AND is_active
    AND stock_q > 0
ORDER BY price,
    id
LIMIT 5 OFFSET 0;
-- 5)
SELECT id,
    name,
    price
FROM product
WHERE is_active
    AND name ILIKE '%galaxy_'
ORDER BY name,
    id;
-- 6)
SELECT id,
    email,
    first_name,
    surname,
    role_id
FROM shop_user
WHERE email = 'ivan@gmail.com';
-- 7)
SELECT product_id,
    quantity
FROM cart_item
WHERE cart_id = 1
ORDER BY product_id;
-- 8)
SELECT product_id,
    added_at
FROM wishlist_item
WHERE wishlist_id = 1
ORDER BY added_at DESC,
    id DESC;
-- 9)
SELECT id,
    status_id,
    total,
    address,
    created_at
FROM shop_order
WHERE user_id = 3
ORDER BY created_at DESC,
    id DESC;
-- 10)
SELECT product_id,
    quantity,
    unit_price,
    quantity * unit_price AS line_total
FROM order_item
WHERE order_id = 1
ORDER BY product_id;
-- 11)
SELECT id,
    amount,
    status_id,
    created_at
FROM payment
WHERE order_id = 4
ORDER BY created_at DESC,
    id DESC;
-- 12)
SELECT id,
    user_id,
    rating,
    message,
    created_at
FROM review
WHERE product_id = 1
ORDER BY created_at DESC,
    id DESC;
-- 13)
SELECT id,
    message,
    created_at
FROM audit_log
WHERE action = 'LOGIN'
    AND user_id IS NULL
ORDER BY created_at DESC,
    id DESC;
BEGIN;
-- 14)
INSERT INTO shop_user (
        role_id,
        email,
        password_hash,
        first_name,
        surname
    )
VALUES (
        (
            SELECT id
            FROM shop_user_role
            WHERE name = 'customer'
        ),
        'lab3-demo@shop.by',
        'EXAMPLE_HASH',
        'Lab',
        'Demo'
    )
RETURNING id,
    email,
    first_name,
    surname;
SELECT id,
    email,
    first_name,
    surname
FROM shop_user
WHERE email = 'lab3-demo@shop.by';
-- 16)
UPDATE shop_user
SET surname = 'Updated'
WHERE email = 'lab3-demo@shop.by'
RETURNING id,
    email,
    surname;
-- 17)
UPDATE product
SET price = 520.00
WHERE id = 1
RETURNING id,
    name,
    price;
-- 18)
DELETE FROM shop_user
WHERE email = 'lab3-demo@shop.by'
RETURNING id,
    email;
ROLLBACK;