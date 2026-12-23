package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

func (a *app) catalog(args []string) error {
	flags := flag.NewFlagSet("catalog", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	page := flags.Int("page", 1, "page number")
	category := flags.String("category", "", "category name")
	brand := flags.String("brand", "", "brand name")
	search := flags.String("search", "", "product name")
	sort := flags.String("sort", "asc", "price order")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *page < 1 || *page > 1<<31-1 || (*sort != "asc" && *sort != "desc") {
		return errors.New("Use a positive page number and asc or desc for sorting. See help for catalog options")
	}
	return a.list(`
		SELECT product_id AS id, product, category, brand, price::text, stock_q
		FROM v_active_catalog
		WHERE ($1 = '' OR lower(category) = lower($1))
		  AND ($2 = '' OR lower(brand) = lower($2))
		  AND ($3 = '' OR strpos(lower(product), lower($3)) > 0)
		ORDER BY CASE WHEN $4 = 'asc' THEN price END ASC,
		         CASE WHEN $4 = 'desc' THEN price END DESC, product_id
		LIMIT 5 OFFSET $5`, *category, *brand, *search, *sort, int64(*page-1)*5)
}

func (a *app) product(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	staff := a.allowed("staff")
	var name, category, brand, price, imageURL, description string
	var stock int32
	var active bool
	var averageRating *string
	err = a.db.QueryRow(a.ctx, `
		SELECT p.name, c.name, b.name, p.price::text, p.stock_q,
		       p.is_active, r.average_rating, p.image_url, p.description
		FROM product AS p
		JOIN category AS c ON c.id = p.category_id
		JOIN brand AS b ON b.id = p.brand_id
		CROSS JOIN LATERAL (
		    SELECT ROUND(AVG(rating), 2)::text AS average_rating
		    FROM v_product_reviews WHERE product_id = p.id
		) AS r
		WHERE p.id = $1 AND (p.is_active OR $2)`, id[0], staff).
		Scan(&name, &category, &brand, &price, &stock, &active, &averageRating, &imageURL, &description)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("Product not found")
	}
	if err != nil {
		return err
	}

	reviews, err := a.db.Query(a.ctx, `
		SELECT r.review_id, r.rating, r.message, r.reviewed_at
		FROM v_product_reviews AS r JOIN product AS p ON p.id = r.product_id
		WHERE p.id = $1 AND (p.is_active OR $2) AND r.review_id IS NOT NULL
		ORDER BY r.reviewed_at DESC, r.review_id DESC`, id[0], staff)
	if err != nil {
		return err
	}
	defer reviews.Close()

	status := "Hidden"
	if active {
		status = "Active"
	}
	ratingLabel := "-"
	if averageRating != nil {
		ratingLabel = *averageRating + "/5"
	}
	width := min(terminalWidth(), 80)
	var output strings.Builder
	writeWrapped(&output, "", displayValue(name), width)
	writeFields(&output, width,
		[]string{"Product ID", "Category", "Brand", "Price", "Stock", "Status", "Average rating", "Image", "Description"},
		[]string{displayValue(id[0]), displayValue(category), displayValue(brand), price, displayValue(stock), status,
			ratingLabel, displayValue(imageURL), displayValue(description)})

	output.WriteString("\nReviews\n")
	hasReviews := false
	for reviews.Next() {
		var reviewID, rating int32
		var message *string
		var reviewedAt time.Time
		if err := reviews.Scan(&reviewID, &rating, &message, &reviewedAt); err != nil {
			return err
		}
		if hasReviews {
			output.WriteByte('\n')
		}
		heading := fmt.Sprintf("#%d  %d/5  %s", reviewID, rating, displayValue(reviewedAt))
		writeWrapped(&output, "  ", heading, width)
		if message != nil && *message != "" {
			writeWrapped(&output, "  ", displayValue(*message), width)
		}
		hasReviews = true
	}
	if err := reviews.Err(); err != nil {
		return err
	}
	if !hasReviews {
		output.WriteString("  No reviews yet.\n")
	}
	_, err = io.WriteString(os.Stdout, output.String())
	return err
}

func (a *app) categories(_ []string) error {
	return a.list("SELECT id, name FROM category ORDER BY name")
}

func (a *app) brands(_ []string) error {
	return a.list("SELECT id, name FROM brand ORDER BY name")
}

func (a *app) writeCategory(args []string) error {
	return a.writeLookup(args, "category",
		"INSERT INTO category (name) VALUES ($1) RETURNING id",
		"UPDATE category SET name = $1 WHERE id = $2 RETURNING id")
}

func (a *app) writeBrand(args []string) error {
	return a.writeLookup(args, "brand",
		"INSERT INTO brand (name) VALUES ($1) RETURNING id",
		"UPDATE brand SET name = $1 WHERE id = $2 RETURNING id")
}

func (a *app) writeLookup(args []string, entity, insertSQL, updateSQL string) error {
	var id []int32
	if len(args) != 0 {
		var err error
		if id, err = numbers(args[0]); err != nil {
			return err
		}
	}
	values, err := a.fields("Name")
	if err != nil {
		return err
	}
	if values[0] == "" {
		return errors.New("Name is required")
	}
	if len(id) == 0 {
		return a.change("CREATE", entity, insertSQL, values[0])
	}
	return a.change("UPDATE", entity, updateSQL, values[0], id[0])
}

func (a *app) deleteCategory(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.change("DELETE", "category", "DELETE FROM category WHERE id = $1 RETURNING id", id[0])
}

func (a *app) deleteBrand(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.change("DELETE", "brand", "DELETE FROM brand WHERE id = $1 RETURNING id", id[0])
}

func (a *app) allProducts(_ []string) error {
	return a.list(`
		SELECT p.id, p.name, c.name AS category, b.name AS brand, p.price::text, p.stock_q, p.is_active
		FROM product AS p
		JOIN category AS c ON c.id = p.category_id
		JOIN brand AS b ON b.id = p.brand_id ORDER BY p.id`)
}

func (a *app) writeProduct(args []string) error {
	var id []int32
	if len(args) != 0 {
		var err error
		if id, err = numbers(args[0]); err != nil {
			return err
		}
	}
	fields, err := a.fields("Name", "Category ID", "Brand ID", "Price", "Stock", "Image URL", "Description", "Active (true/false)")
	if err != nil {
		return err
	}
	if fields[0] == "" {
		return errors.New("Name is required")
	}
	price, err := strconv.ParseFloat(fields[3], 64)
	if err != nil || !(price > 0 && price <= 99999999.99) {
		return errors.New("Price must be positive and at most 99999999.99")
	}
	ids, err := numbers(fields[1], fields[2])
	if err != nil {
		return err
	}
	stock, err := strconv.ParseInt(fields[4], 10, 32)
	if err != nil || stock < 0 {
		return errors.New("Stock must be a nonnegative integer")
	}
	active, err := strconv.ParseBool(strings.ToLower(fields[7]))
	if err != nil {
		return errors.New("Active must be true or false")
	}
	values := []any{fields[0], ids[0], ids[1], fields[3], int32(stock), fields[5], fields[6], active}
	if len(id) == 0 {
		return a.change("CREATE", "product", `
			INSERT INTO product (name, category_id, brand_id, price, stock_q, image_url, description, is_active)
			VALUES ($1, $2, $3, $4::text::numeric, $5, $6, $7, $8) RETURNING id`, values...)
	}
	return a.change("UPDATE", "product", `
		UPDATE product SET name = $1, category_id = $2, brand_id = $3, price = $4::text::numeric,
		    stock_q = $5, image_url = $6, description = $7, is_active = $8
		WHERE id = $9 RETURNING id`, append(values, id[0])...)
}

func (a *app) hideProduct(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.change("UPDATE", "product", "UPDATE product SET is_active = FALSE WHERE id = $1 RETURNING id", id[0])
}

func (a *app) deleteProduct(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.change("DELETE", "product", "DELETE FROM product WHERE id = $1 RETURNING id", id[0])
}

func (a *app) addReview(args []string) error { return a.writeReview(args, true) }

func (a *app) editReview(args []string) error { return a.writeReview(args, false) }

func (a *app) writeReview(args []string, create bool) error {
	ids, err := numbers(args...)
	if err != nil {
		return err
	}
	if ids[1] > 5 {
		return errors.New("Rating must be between 1 and 5")
	}
	fields, err := a.fields("Review message (optional)")
	if err != nil {
		return err
	}
	if create {
		return a.change("CREATE", "review", `
			INSERT INTO review (product_id, user_id, rating, message, created_at)
			SELECT id, $1, $2, NULLIF($3, ''), CURRENT_TIMESTAMP
			FROM product WHERE id = $4 AND is_active RETURNING id`, a.user.id, ids[1], fields[0], ids[0])
	}
	return a.change("UPDATE", "review", `
		UPDATE review SET rating = $1, message = NULLIF($2, '')
		WHERE id = $4 AND (user_id = $3 OR $5)
		RETURNING id`, ids[1], fields[0], a.user.id, ids[0], a.allowed("admin"))
}

func (a *app) deleteReview(args []string) error {
	id, err := numbers(args[0])
	if err != nil {
		return err
	}
	return a.change("DELETE", "review", `
		DELETE FROM review WHERE id = $1 AND (user_id = $2 OR $3) RETURNING id`, id[0], a.user.id, a.allowed("admin"))
}
