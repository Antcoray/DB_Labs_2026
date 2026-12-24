# Online Shop — PostgreSQL and Go

A university database project for an online shop. A Go command-line client connects to PostgreSQL 16 through pgx. Stored procedures and triggers handle checkout, payment records and inventory changes.

## How checkout works

**What if another customer buys the last item in your cart?** Adding an item checks availability without reserving stock. At checkout, the [Go client](cmd/shopping.go) starts a transaction and calls [`checkout_cart`](db/09_procedures.sql).

The procedure locks the cart and the product rows, then checks availability again. If stock has run out, the transaction rolls back and your cart stays intact. Otherwise, it saves the order at current prices, deducts stock, clears the cart and writes an audit entry.

The [order demo](db/09_procedures_demo.sql) shows how [triggers](db/08_triggers.sql) handle payment and cancellation after a customer orders three phones.

| Step | Order status | Phones in stock |
| --- | --- | ---: |
| Before checkout | No order yet | 8 |
| Check out the cart | `new` | 5 |
| Record a successful payment | `paid` | 5 |
| Cancel the order | `cancelled` | 8 |

## Run the database demo

You'll need Git, Docker with Compose and a free port 5432. Go is optional for the SQL demo.

```sh
git clone https://github.com/Antcoray/DB_Labs_2026.git
cd DB_Labs_2026
docker compose up -d db
docker compose exec db pg_isready -h 127.0.0.1 -U postgres -d db_lr
```

Repeat the last command until it reports `accepting connections`. Open `psql` in the scripts directory.

```sh
docker compose exec -w /scripts/db db psql -X -U postgres -d db_lr -v ON_ERROR_STOP=1 -P pager=off
```

> [!WARNING]
> Run the following initialization only on a fresh, disposable demo database. `01_schema.sql` drops and recreates the entire `public` schema. `02_seed.sql` clears the shop tables and loads sample data.

At the `db_lr=#` prompt, run these scripts in order. The CLI uses the catalog and review views defined in `04_lr.sql`.

```text
\i 01_schema.sql
\i 02_seed.sql
\i 04_lr.sql
\i 08_triggers.sql
\i 09_procedures.sql
\i 10_demo_logins.sql
```

Run both demos in the same session, then exit.

```text
\i 08_triggers_demo.sql
\i 09_procedures_demo.sql
\q
```

The [trigger demo](db/08_triggers_demo.sql) deliberately requests 16 units when only 15 are available. The resulting notice is expected. Both demos roll back their data changes. Payments are simulated.

## Try the Go CLI

With Go 1.24.3 or later installed, run this from the repository root.

```sh
go run ./cmd -dsn "postgres://postgres:postgres@localhost:5432/db_lr?sslmode=disable"
```

At the `shop>` prompt, browse the catalog and sign in with a [local demo account](db/10_demo_logins.sql).

```text
catalog -category Phones
login ivan@gmail.com
```

Enter `shop-demo-2026` at the password prompt. The seeded cart contains one phone. These commands add two more and **save the order**.

```text
cart-add 2 2
cart
checkout "12 Demo Street"
orders
quit
```

Use `help` to see commands for the current role. Customers manage carts and wishlists, managers maintain the catalog and update orders, and administrators can also manage users and inspect the audit log.

Stop the database with `docker compose stop db`. The named volume retains your data. On subsequent runs, start the database and skip initialization.

## Project files

- [Schema](db/01_schema.sql) and [DBML model](docs/db_LR1.dbml) — 16 tables, foreign keys, uniqueness rules and checks on prices, stock and ratings.
- [SQL queries](db/03_queries.sql) and [views and reports](db/04_lr.sql) — joins, aggregation, window functions and query plans.
- [Go command handling](cmd/main.go) — role checks, transaction handling and database configuration.
- [Requirements](docs/requirements.md) and [entity descriptions](docs/Entities.md) — documentation in Russian.


