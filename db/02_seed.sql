BEGIN;
TRUNCATE TABLE shop_user_role,
shop_user,
category,
brand,
product,
order_status,
shop_order,
order_item,
cart,
cart_item,
wishlist,
wishlist_item,
review,
payment_status,
payment,
audit_log RESTART IDENTITY CASCADE;
INSERT INTO shop_user_role (name)
VALUES ('admin'),
    ('manager'),
    ('customer');
INSERT INTO shop_user (
        role_id,
        email,
        password_hash,
        first_name,
        surname
    )
VALUES (
        1,
        'admin@shop.by',
        'EXAMPLE_HASH',
        'Admin',
        'Blank'
    ),
    (
        2,
        'manager@shop.by',
        'EXAMPLE_HASH',
        'Rei',
        'Ayanami'
    ),
    (
        3,
        'ivan@gmail.com',
        'EXAMPLE_HASH',
        'Ivan',
        'Ivanov'
    ),
    (
        3,
        'anna@gmail.com',
        'EXAMPLE_HASH',
        'Anna',
        'Aksenova'
    ),
    (
        3,
        'dmitry@gmail.com',
        'EXAMPLE_HASH',
        'Dmitry',
        'Osintsau'
    ),
    (
        3,
        'alex@gmail.com',
        'EXAMPLE_HASH',
        'Alexander',
        'Ivanov'
    );
INSERT INTO category (name)
VALUES ('Phones'),
    ('Laptops'),
    ('Headphones'),
    ('Accesories');
INSERT INTO brand (name)
VALUES ('Samsung'),
    ('Apple'),
    ('Xiaomi'),
    ('Sony'),
    ('JBL');
INSERT INTO product (
        name,
        category_id,
        price,
        image_url,
        brand_id,
        stock_q,
        description,
        is_active
    )
VALUES (
        'Samsung Galaxy S24',
        1,
        500.00,
        '/images/products/samsung-galaxy-s24.jpg',
        1,
        15,
        'Meet samsung s24, a phone definetely worth buying!',
        TRUE
    ),
    (
        'Apple iPhone 15',
        1,
        1100.00,
        '/images/products/iphone-15.jpg',
        2,
        8,
        'Old and reliable iphone 15, a phone still worth buying!',
        TRUE
    ),
    (
        'Xiaomi Redmi Note 13',
        1,
        400.00,
        '/images/products/redmi-note-13.jpg',
        3,
        40,
        'Meet Redmi Note 15, a phone designed for mobile gaming!',
        TRUE
    ),
    (
        'Apple MacBook Air 13',
        2,
        2400.00,
        '/images/products/macbook-air-13.jpg',
        2,
        5,
        'Meet the Air 13, a tiny laptop designed to do huge tasks!',
        TRUE
    ),
    (
        'Samsung Galaxy Book4',
        2,
        1200.00,
        '/images/products/galaxy-book4.jpg',
        1,
        7,
        'No description',
        TRUE
    ),
    (
        'Sony WH-1000XM5',
        3,
        350.00,
        '/images/products/sony-wh-1000xm5.jpg',
        4,
        12,
        'Sony headphones with noise cancelling!',
        TRUE
    ),
    (
        'Apple AirPods Pro 2',
        3,
        250.00,
        '/images/products/airpods-pro-2.jpg',
        2,
        20,
        'Airpods, everybody loves them',
        TRUE
    ),
    (
        'JBL Tune 520BT',
        3,
        50.00,
        '/images/products/jbl-tune-520bt.jpg',
        5,
        50,
        'Cheap and good JBL headphones',
        TRUE
    ),
    (
        'Apple MagSafe Case',
        4,
        40.00,
        '/images/products/magsafe-case.jpg',
        2,
        30,
        'Case for iphone, keeps it safe',
        TRUE
    ),
    (
        'Samsung 45W Charger',
        4,
        30.00,
        '/images/products/samsung-45w.jpg',
        1,
        25,
        'Fast charger for your phone',
        FALSE
    ),
    (
        'JBL Go 4',
        4,
        60.00,
        '/images/products/jbl-go-4.jpg',
        5,
        18,
        'Small speaker with loud sound',
        TRUE
    ),
    (
        'Xiaomi Power Bank 20000',
        4,
        35.00,
        '/images/products/xiaomi-pb-20000.jpg',
        3,
        0,
        'Power bank, charges your phone anywhere',
        TRUE
    );
INSERT INTO order_status (name)
VALUES ('new'),
    ('paid'),
    ('shipped'),
    ('delivered'),
    ('cancelled');
INSERT INTO shop_order (user_id, status_id, total, address, created_at)
VALUES (
        3,
        1,
        600.00,
        'Moscow, Lenina 10',
        '2026-11-20 12:30:00+03'
    ),
    (
        3,
        3,
        440.00,
        'Moscow, Lenina 10',
        '2026-11-15 09:10:00+03'
    ),
    (
        4,
        4,
        420.00,
        'Saint Petersburg, Nevsky 25',
        '2026-11-12 18:45:00+03'
    ),
    (
        5,
        2,
        2400.00,
        'Kazan, Bauman 7',
        '2026-11-22 14:05:00+03'
    ),
    (
        4,
        5,
        250.00,
        'Saint Petersburg, Nevsky 25',
        '2026-11-18 11:20:00+03'
    ),
    (
        6,
        4,
        2300.00,
        'Yekaterinburg, Mira 40',
        '2026-11-10 16:00:00+03'
    );
INSERT INTO order_item (order_id, product_id, quantity, unit_price)
VALUES (
        1,
        1,
        1,
        500.00
    ),
    (
        1,
        8,
        2,
        50.00
    ),
    (
        2,
        3,
        1,
        400.00
    ),
    (
        2,
        9,
        1,
        40.00
    ),
    (
        3,
        6,
        1,
        350.00
    ),
    (
        3,
        12,
        2,
        35.00
    ),
    (
        4,
        4,
        1,
        2400.00
    ),
    (
        5,
        7,
        1,
        250.00
    ),
    (
        6,
        2,
        1,
        1100.00
    ),
    (
        6,
        5,
        1,
        1200.00
    );
INSERT INTO cart (user_id, created_at, updated_at)
VALUES (
        3,
        '2026-11-01 10:00:00+03',
        '2026-11-20 12:20:00+03'
    ),
    (
        4,
        '2026-11-02 11:30:00+03',
        '2026-11-18 11:00:00+03'
    ),
    (
        5,
        '2026-11-03 12:15:00+03',
        '2026-11-22 13:50:00+03'
    ),
    (
        6,
        '2026-11-04 13:40:00+03',
        '2026-11-10 15:45:00+03'
    ),
    (
        1,
        '2026-11-01 10:00:00+03',
        '2026-11-01 10:00:00+03'
    ),
    (
        2,
        '2026-11-01 10:00:00+03',
        '2026-11-01 10:00:00+03'
    );
INSERT INTO cart_item (product_id, quantity, cart_id)
VALUES (2, 1, 1),
    (9, 2, 1),
    (10, 1, 2),
    (11, 3, 3),
    (7, 1, 4),
    (1, 1, 4);
INSERT INTO wishlist (user_id)
VALUES (3),
    (4),
    (6),
    (1),
    (2),
    (5);
INSERT INTO wishlist_item (product_id, wishlist_id, added_at)
VALUES (
        4,
        1,
        '2026-11-05 09:00:00+03'
    ),
    (
        6,
        1,
        '2026-11-06 10:00:00+03'
    ),
    (
        2,
        2,
        '2026-11-07 11:00:00+03'
    ),
    (
        3,
        3,
        '2026-11-08 12:00:00+03'
    ),
    (
        5,
        3,
        '2026-11-09 13:00:00+03'
    );
INSERT INTO review (product_id, user_id, rating, message, created_at)
VALUES (
        1,
        3,
        5,
        'Great phone, battery lasts all day',
        '2026-11-21 10:00:00+03'
    ),
    (
        1,
        4,
        4,
        'Good but expensive',
        '2026-11-21 12:00:00+03'
    ),
    (
        3,
        3,
        5,
        NULL,
        '2026-11-16 09:30:00+03'
    ),
    (
        2,
        6,
        5,
        'Camera is great, recommend',
        '2026-11-11 18:00:00+03'
    ),
    (
        4,
        5,
        4,
        'Quiet and light, few ports',
        '2026-11-23 16:00:00+03'
    ),
    (
        6,
        4,
        5,
        'Best noise cancelling',
        '2026-11-13 20:00:00+03'
    ),
    (
        8,
        5,
        3,
        'Average sound, ok for the price',
        '2026-11-19 15:00:00+03'
    ),
    (
        12,
        6,
        2,
        'Discharges fast',
        '2026-11-12 10:00:00+03'
    );
INSERT INTO payment_status (name)
VALUES ('pending'),
    ('success'),
    ('failed'),
    ('refunded');
INSERT INTO payment (order_id, amount, status_id, created_at)
VALUES (
        1,
        600.00,
        1,
        '2026-11-20 12:35:00+03'
    ),
    (
        2,
        440.00,
        2,
        '2026-11-15 09:15:00+03'
    ),
    (
        3,
        420.00,
        2,
        '2026-11-12 18:50:00+03'
    ),
    (
        4,
        2400.00,
        3,
        '2026-11-22 14:10:00+03'
    ),
    (
        4,
        2400.00,
        2,
        '2026-11-22 14:15:00+03'
    ),
    (
        5,
        250.00,
        3,
        '2026-11-18 11:25:00+03'
    ),
    (
        6,
        2300.00,
        2,
        '2026-11-10 16:05:00+03'
    );
INSERT INTO audit_log (
        user_id,
        message,
        action,
        created_at,
        entity_type,
        entity_id
    )
VALUES (
        3,
        'User logged in',
        'LOGIN',
        '2026-11-20 12:25:00+03',
        NULL,
        NULL
    ),
    (
        3,
        'Order created',
        'CREATE',
        '2026-11-20 12:30:00+03',
        'shop_order',
        1
    ),
    (
        2,
        'Status changed to shipped',
        'ORDER_STATUS_CHANGE',
        '2026-11-16 10:00:00+03',
        'shop_order',
        2
    ),
    (
        4,
        'Payment success',
        'PAYMENT',
        '2026-11-12 18:50:00+03',
        'payment',
        3
    ),
    (
        1,
        'Product added',
        'CREATE',
        '2026-11-05 08:00:00+03',
        'product',
        11
    ),
    (
        2,
        'Product hidden',
        'UPDATE',
        '2026-11-06 09:00:00+03',
        'product',
        10
    ),
    (
        NULL,
        'Login failed',
        'LOGIN',
        '2026-11-19 22:10:00+03',
        NULL,
        NULL
    ),
    (
        5,
        'Logout',
        'LOGOUT',
        '2026-11-22 14:30:00+03',
        NULL,
        NULL
    );
COMMIT;
