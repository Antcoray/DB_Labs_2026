BEGIN;

-- Добавляем два iPhone в корзину пользователя 3
SELECT 'до' AS этап, quantity AS айфонов_в_корзине
FROM cart_item WHERE cart_id = 1 AND product_id = 2;

CALL add_to_cart(3, 2, 2);

SELECT 'после' AS этап, quantity AS айфонов_в_корзине
FROM cart_item WHERE cart_id = 1 AND product_id = 2;

-- Оформляем заказ и проверяем корзину и склад
SELECT 'до' AS этап, stock_q AS айфонов_на_складе,
       (SELECT count(*) FROM cart_item WHERE cart_id = 1) AS позиций_в_корзине
FROM product WHERE id = 2;

CALL checkout_cart(3, 'Минск, ул. Сурганова, 6', NULL)
\gset

SELECT o.id AS заказ, s.name AS статус, o.total AS сумма
FROM shop_order o JOIN order_status s ON s.id = o.status_id
WHERE o.id = :p_order_id;

SELECT 'после' AS этап, stock_q AS айфонов_на_складе,
       (SELECT count(*) FROM cart_item WHERE cart_id = 1) AS позиций_в_корзине
FROM product WHERE id = 2;

-- Записываем успешный платёж по этому заказу
SELECT count(*) AS платежей_до
FROM payment WHERE order_id = :p_order_id;

CALL record_order_payment(:p_order_id, 'success', NULL)
\gset

SELECT p.id AS платёж, p.amount AS сумма,
       ps.name AS статус_платежа, os.name AS статус_заказа
FROM payment p
JOIN payment_status ps ON ps.id = p.status_id
JOIN shop_order o ON o.id = p.order_id
JOIN order_status os ON os.id = o.status_id
WHERE p.id = :p_payment_id;

-- Менеджер 2 отменяет заказ
CALL change_order_status(2, :p_order_id, 'cancelled');

SELECT s.name AS статус_заказа,
       (SELECT stock_q FROM product WHERE id = 2) AS айфонов_на_складе
FROM shop_order o JOIN order_status s ON s.id = o.status_id
WHERE o.id = :p_order_id;

ROLLBACK;
