-- Команды для докера и psql
--   docker exec db_lr psql -U postgres -d db_lr -P pager=off -a -f /scripts/db/04_lr.sql
--   docker exec -it db_lr psql -U postgres -d db_lr -a
--   \i /scripts/db/04_lr.sql
--
-- 1) Сложная выборка
-- 1.1)
SELECT p.id,
    p.name,
    p.stock_q,
    c.name AS category,
    b.name AS brand,
    p.price
FROM product p
    JOIN category c ON p.category_id = c.id
    JOIN brand b ON b.id = p.brand_id
WHERE p.is_active = TRUE
    AND p.stock_q > 0
    AND c.name IN ('Phones', 'Headphones')
    AND p.price BETWEEN 100 AND 1200
ORDER BY p.price ASC;
-- 1.2)
SELECT p.id,
    p.name,
    p.price,
    -- (
    --     SELECT name
    --     FROM category
    --     WHERE category.id = p.category_id
    -- ) AS category,
    c.name AS category,
    p.is_active
FROM product p
    JOIN category c ON c.id = p.category_id
WHERE p.price < 500
    OR p.is_active = FALSE
ORDER BY p.id;
-- 2) Представления
-- 2.1)
CREATE OR REPLACE VIEW v_active_catalog AS
SELECT p.id AS product_id,
    p.name AS product,
    c.name AS category,
    b.name AS brand,
    p.price,
    p.stock_q,
    p.image_url,
    p.description
FROM product p
    JOIN category c ON c.id = p.category_id
    JOIN brand b ON p.brand_id = b.id
WHERE p.is_active = TRUE;
SELECT *
FROM v_active_catalog;
-- 2.2)
CREATE OR REPLACE VIEW v_product_reviews AS
SELECT p.id AS product_id,
    p.name AS product,
    r.id AS review_id,
    r.rating,
    r.message,
    r.created_at AS reviewed_at
FROM product p
    LEFT JOIN review r ON r.product_id = p.id;
SELECT *
FROM v_product_reviews;
-- 2.3)
CREATE OR REPLACE VIEW v_cart_wishlist AS
SELECT ci.product_id AS in_cart,
    wi.product_id AS in_wishlist
FROM cart_item ci
    FULL JOIN wishlist_item wi ON ci.product_id = wi.product_id;
SELECT *
FROM v_cart_wishlist;
-- 2.4)
CREATE OR REPLACE VIEW v_category_brand AS
SELECT c.name AS category,
    b.name AS brand
FROM category c
    CROSS JOIN brand b;
SELECT *
FROM v_category_brand;
-- 2.5)
CREATE OR REPLACE VIEW v_product_alternatives AS
SELECT c.name AS category,
    p.id AS product_id,
    p.name AS product,
    p.price,
    alternative.id AS alternative_id,
    alternative.name AS alternative,
    alternative.price AS alternative_price
FROM product AS p
    JOIN product AS alternative ON alternative.category_id = p.category_id
    AND alternative.brand_id <> p.brand_id
    AND p.id < alternative.id
    JOIN category AS c ON c.id = p.category_id
WHERE p.is_active
    AND alternative.is_active
    AND p.stock_q > 0
    AND alternative.stock_q > 0;
SELECT *
FROM v_product_alternatives;
-- 3) Сгруппированные данные
-- 3.1)
SELECT status_id,
    COUNT(*) AS orders,
    SUM(total) AS total_value,
    ROUND(AVG(total), 2) AS avg_value
FROM shop_order
GROUP BY status_id
ORDER BY status_id;
-- 3.2) 
SELECT u.email,
    COUNT(*) AS order_count
FROM shop_order so
    JOIN shop_user u ON u.id = so.user_id
GROUP BY u.id,
    u.email
HAVING COUNT(*) >= 2;
-- 3.3)
SELECT p.name,
    p.price,
    DENSE_RANK() OVER (
        PARTITION BY category_id
        ORDER BY price DESC
    ) AS rnk
FROM product p
WHERE p.is_active
ORDER BY category_id,
    rnk;
--3.4)
SELECT product_id
FROM cart_item
UNION
SELECT product_id
FROM wishlist_item
ORDER BY product_id;
-- 4) Сложные операции с данными
-- 4.1)
SELECT so.id,
    so.user_id,
    so.total
FROM shop_order so
WHERE EXISTS (
        SELECT 1
        FROM payment pay
            JOIN payment_status ps ON ps.id = pay.status_id
        WHERE pay.order_id = so.id
            AND ps.name = 'failed'
    );
-- 4.2)
BEGIN;
INSERT INTO cart_item (cart_id, product_id, quantity)
SELECT c.id,
    wi.product_id,
    1
FROM shop_user u
    JOIN cart c ON c.user_id = u.id
    JOIN wishlist w ON w.user_id = u.id
    JOIN wishlist_item wi ON wi.wishlist_id = w.id
WHERE u.email = 'ivan@gmail.com' ON CONFLICT (cart_id, product_id) DO NOTHING
RETURNING *;
ROLLBACK;
-- 4.3)
SELECT id,
    name,
    stock_q,
    CASE
        WHEN NOT is_active THEN 'inactive'
        WHEN stock_q = 0 THEN 'out_of_stock'
        WHEN stock_q <= 5 THEN 'low_stock'
        ELSE 'in_stock'
    END AS availability
FROM product
ORDER BY id;
-- 4.4)
EXPLAIN
SELECT status_id,
    COUNT(*),
    SUM(total)
FROM shop_order
GROUP BY status_id;