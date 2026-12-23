# Проектирование базы данных

## 1. Перечень сущностей и обоснование

Всего **16 сущностей**. Промежуточные таблицы `order_item`, `cart_item` и `wishlist_item` считаются сущностями, так как несут дополнительные данные помимо связи двух таблиц (количество, цена на момент покупки, время добавления).

1. `shop_user` — учётная запись пользователя (требования 1–11).
2. `shop_user_role` — справочник ролей (требования 12–15).
3. `audit_log` — журнал действий пользователей (требования 16–19).
4. `product` — товар каталога (требования 20–25).
5. `category` — категория товара (требования 21, 23).
6. `brand` — бренд товара (требования 21, 23).
7. `cart` — корзина пользователя (требования 26–29).
8. `cart_item` — позиция корзины: товар и количество (требования 26–29).
9. `wishlist` — список желаний пользователя (требования 30–32).
10. `wishlist_item` — позиция списка желаний: товар и время добавления (требования 30–32).
11. `shop_order` — заказ (требования 33–39).
12. `order_status` — справочник статусов заказа (требование 37).
13. `order_item` — позиция заказа: товар, количество, цена на момент покупки (требования 34, 35).
14. `payment` — платёж по заказу (требования 40–42).
15. `payment_status` — справочник статусов платежа (требование 40).
16. `review` — отзыв и оценка товара (требования 43–45).

Обоснования отдельных решений:

- `shop_user_role`, `order_status`, `payment_status`, `category`, `brand` вынесены в справочники, чтобы значения не дублировались и не допускали опечаток, а набор значений можно было менять без изменения структуры.
- `shop_order` названа так, чтобы не конфликтовать с зарезервированным словом `ORDER`.
- `order_item.unit_price` хранит цену на момент покупки: цена в `product` может измениться, а история заказов должна остаться неизменной. `shop_order.total` также хранится как зафиксированное значение заказа.
- `product.is_active` позволяет скрывать товар, не нарушая ссылки из старых заказов.
- `audit_log.user_id` допускает `NULL`, чтобы записи сохранялись для системных и неавторизованных действий (например, неудачный вход) и после удаления пользователя. Пара `entity_type` + `entity_id` — полиморфная ссылка на любую сущность, поэтому внешний ключ на неё не задаётся.

## 2. Виды связей

- **1 : 1** — `shop_user` и `cart`; `shop_user` и `wishlist` (поле `user_id` уникально).
- **1 : M**:
  - `shop_user_role` -> `shop_user`
  - `category` -> `product`
  - `brand` -> `product`
  - `shop_user` -> `shop_order`
  - `order_status` -> `shop_order`
  - `shop_order` -> `payment`
  - `payment_status` -> `payment`
  - `shop_user` -> `review`
  - `product` -> `review`
  - `shop_user` -> `audit_log`
  - `cart` -> `cart_item`
  - `wishlist` -> `wishlist_item`
  - `shop_order` -> `order_item`
- **M : N**:
  - `shop_order` и `product` через `order_item`
  - `cart` и `product` через `cart_item`
  - `wishlist` и `product` через `wishlist_item`

## 3. Описание сущностей

Обозначения: **PK** — первичный ключ, **FK** — внешний ключ, **UQ** — уникальность, **NN** — `NOT NULL`, **INC** — автоинкремент.

### 3.1. `shop_user` — пользователь

Поля:

- `id` — int; PK, INC.
- `role_id` — int; NN, FK → `shop_user_role.id` (M:1).
- `email` — varchar(255); NN, UQ.
- `password_hash` — varchar(255); NN.
- `first_name` — varchar(100); NN.
- `surname` — varchar(100); NN.

Связи: `shop_user_role` 1:M `shop_user`; `shop_user` 1:1 `cart`; `shop_user` 1:1 `wishlist`; `shop_user` 1:M `shop_order`; `shop_user` 1:M `review`; `shop_user` 1:M `audit_log`.

### 3.2. `shop_user_role` — роль пользователя

Поля:

- `id` — int; PK, INC.
- `name` — varchar(100); NN, UQ.

Связи: 1:M → `shop_user.role_id`. Начальные значения: `customer`, `manager`, `admin`.

### 3.3. `product` — товар

Поля:

- `id` — int; PK, INC.
- `name` — varchar(100); NN.
- `category_id` — int; NN, FK → `category.id` (M:1).
- `price` — decimal(10,2); NN, CHECK `price > 0`.
- `image_url` — varchar(2048); NN.
- `brand_id` — int; NN, FK → `brand.id` (M:1).
- `stock_q` — int; NN, CHECK `stock_q >= 0`.
- `description` — varchar(200); NN.
- `is_active` — bool; NN.

Связи: `category` 1:M `product`; `brand` 1:M `product`; `product` 1:M `review`; M:N с `shop_order` (через `order_item`), с `cart` (через `cart_item`), с `wishlist` (через `wishlist_item`).

### 3.4. `category` — категория

Поля:

- `id` — int; PK, INC.
- `name` — varchar(30); NN, UQ.

Связи: 1:M → `product.category_id`.

### 3.5. `brand` — бренд

Поля:

- `id` — int; PK, INC.
- `name` — varchar(30); NN, UQ.

Связи: 1:M → `product.brand_id`.

### 3.6. `shop_order` — заказ

Поля:

- `id` — int; PK, INC.
- `user_id` — int; NN, FK → `shop_user.id` (M:1).
- `status_id` — int; NN, FK → `order_status.id` (M:1).
- `total` — decimal(10,2); NN, CHECK `total > 0`.
- `address` — varchar(500); NN.
- `created_at` — timestamp; NN.

Связи: `shop_user` 1:M `shop_order`; `order_status` 1:M `shop_order`; `shop_order` 1:M `order_item`; `shop_order` 1:M `payment`.

### 3.7. `order_status` — статус заказа

Поля:

- `id` — int; PK, INC.
- `name` — varchar(20); NN, UQ.

Связи: 1:M → `shop_order.status_id`. Начальные значения: `new`, `paid`, `shipped`, `delivered`, `cancelled`.

### 3.8. `order_item` — позиция заказа

Поля:

- `id` — int; PK, INC.
- `order_id` — int; NN, FK → `shop_order.id` (M:1).
- `product_id` — int; NN, FK → `product.id` (M:1).
- `quantity` — int; NN, CHECK `quantity > 0`.
- `unit_price` — decimal(10,2); NN, CHECK `unit_price > 0`.

Ограничения таблицы: `UNIQUE (order_id, product_id)`.

Связи: реализует M:N между `shop_order` и `product`.

### 3.9. `cart` — корзина

Поля:

- `id` — int; PK, INC.
- `user_id` — int; NN, UQ, FK → `shop_user.id` (1:1).
- `created_at` — timestamp; NN.
- `updated_at` — timestamp; NN.

Связи: `shop_user` 1:1 `cart`; `cart` 1:M `cart_item`.

### 3.10. `cart_item` — позиция корзины

Поля:

- `id` — int; PK, INC.
- `cart_id` — int; NN, FK → `cart.id` (M:1).
- `product_id` — int; NN, FK → `product.id` (M:1).
- `quantity` — int; NN, CHECK `quantity > 0`.

Ограничения таблицы: `UNIQUE (cart_id, product_id)`.

Связи: реализует M:N между `cart` и `product`.

### 3.11. `wishlist` — список желаний

Поля:

- `id` — int; PK, INC.
- `user_id` — int; NN, UQ, FK → `shop_user.id` (1:1).

Связи: `shop_user` 1:1 `wishlist`; `wishlist` 1:M `wishlist_item`.

### 3.12. `wishlist_item` — позиция списка желаний

Поля:

- `id` — int; PK, INC.
- `wishlist_id` — int; NN, FK → `wishlist.id` (M:1).
- `product_id` — int; NN, FK → `product.id` (M:1).
- `added_at` — timestamp; NN.

Ограничения таблицы: `UNIQUE (wishlist_id, product_id)`.

Связи: реализует M:N между `wishlist` и `product`.

### 3.13. `review` — отзыв

Поля:

- `id` — int; PK, INC.
- `product_id` — int; NN, FK → `product.id` (M:1).
- `user_id` — int; NN, FK → `shop_user.id` (M:1).
- `rating` — int; NN, CHECK `rating >= 1 AND rating <= 5`.
- `message` — varchar(200); допускает NULL.
- `created_at` — timestamp; NN.

Связи: `product` 1:M `review`; `shop_user` 1:M `review`.

### 3.14. `payment` — платёж

Поля:

- `id` — int; PK, INC.
- `order_id` — int; NN, FK → `shop_order.id` (M:1).
- `amount` — decimal(10,2); NN, CHECK `amount > 0`.
- `status_id` — int; NN, FK → `payment_status.id` (M:1).
- `created_at` — timestamp; NN.

Связи: `shop_order` 1:M `payment`; `payment_status` 1:M `payment`.

### 3.15. `payment_status` — статус платежа

Поля:

- `id` — int; PK, INC.
- `name` — varchar(20); NN, UQ.

Связи: 1:M → `payment.status_id`. Начальные значения: `pending`, `success`, `failed`, `refunded`.

### 3.16. `audit_log` — журнал действий

Поля:

- `id` — int; PK, INC.
- `user_id` — int; FK → `shop_user.id` (M:1), допускает NULL.
- `message` — varchar(200); NN.
- `action` — varchar(100); NN.
- `created_at` — timestamp; NN.
- `entity_type` — varchar(50); допускает NULL.
- `entity_id` — int; допускает NULL. Логическая ссылка на запись в таблице, указанной в `entity_type` (без FK).

Связи: `shop_user` 1:M `audit_log`. Примеры `action`: `LOGIN`, `LOGOUT`, `CREATE`, `UPDATE`, `DELETE`, `ORDER_STATUS_CHANGE`, `PAYMENT`.