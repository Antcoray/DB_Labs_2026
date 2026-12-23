BEGIN;
DROP SCHEMA public CASCADE;
CREATE SCHEMA public;
CREATE TABLE shop_user_role (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL UNIQUE
);
CREATE TABLE shop_user (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role_id INTEGER NOT NULL REFERENCES shop_user_role(id),
    email VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    surname VARCHAR(100) NOT NULL
);
CREATE TABLE category (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(30) NOT NULL UNIQUE
);
CREATE TABLE brand (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(30) NOT NULL UNIQUE
);
CREATE TABLE product (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    category_id INTEGER NOT NULL REFERENCES category(id),
    price DECIMAL(10, 2) NOT NULL,
    image_url VARCHAR(2048) NOT NULL,
    brand_id INTEGER NOT NULL REFERENCES brand(id),
    stock_q INTEGER NOT NULL,
    description VARCHAR(200) NOT NULL,
    is_active BOOLEAN NOT NULL,
    CONSTRAINT product_price_positive CHECK (price > 0),
    CONSTRAINT product_stock_q_not_negative CHECK (stock_q >= 0)
);
CREATE TABLE order_status (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE
);
CREATE TABLE shop_order (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER NOT NULL REFERENCES shop_user(id),
    status_id INTEGER NOT NULL REFERENCES order_status(id),
    total DECIMAL(10, 2) NOT NULL,
    address VARCHAR(500) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT total_positive CHECK (total > 0)
);
CREATE TABLE order_item (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES shop_order(id),
    product_id INTEGER NOT NULL REFERENCES product(id),
    quantity INTEGER NOT NULL,
    unit_price DECIMAL(10, 2) NOT NULL,
    CONSTRAINT unit_price_positive CHECK (unit_price > 0),
    CONSTRAINT quantity_positive CHECK (quantity > 0)
);
CREATE UNIQUE INDEX unique_order_product ON order_item (order_id, product_id);
CREATE TABLE cart (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER NOT NULL UNIQUE REFERENCES shop_user(id),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
CREATE TABLE cart_item (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES product(id),
    quantity INTEGER NOT NULL,
    cart_id INTEGER NOT NULL REFERENCES cart(id),
    CONSTRAINT quantity_positive CHECK (quantity > 0)
);
CREATE UNIQUE INDEX unique_cart_product ON cart_item (cart_id, product_id);
CREATE TABLE wishlist (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER NOT NULL UNIQUE REFERENCES shop_user(id)
);
CREATE TABLE wishlist_item (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES product(id),
    wishlist_id INTEGER NOT NULL REFERENCES wishlist(id),
    added_at TIMESTAMPTZ NOT NULL
);
CREATE UNIQUE INDEX unique_wishlist_product ON wishlist_item(wishlist_id, product_id);
CREATE TABLE review (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id INTEGER NOT NULL REFERENCES product(id),
    user_id INTEGER NOT NULL REFERENCES shop_user(id),
    rating INTEGER NOT NULL,
    message VARCHAR(200),
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT rating_between_one_and_five CHECK (
        rating >= 1
        AND rating <= 5
    )
);
CREATE TABLE payment_status (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(20) NOT NULL UNIQUE
);
CREATE TABLE payment (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id INTEGER NOT NULL REFERENCES shop_order(id),
    amount DECIMAL(10, 2) NOT NULL,
    status_id INTEGER NOT NULL REFERENCES payment_status(id),
    created_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT amount_positive CHECK (amount > 0)
);
CREATE TABLE audit_log (
    id INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id INTEGER REFERENCES shop_user(id) ON DELETE
    SET NULL,
        message VARCHAR(200) NOT NULL,
        action VARCHAR(100) NOT NULL,
        created_at TIMESTAMPTZ NOT NULL,
        entity_type VARCHAR(50),
        entity_id INTEGER
);
COMMIT;