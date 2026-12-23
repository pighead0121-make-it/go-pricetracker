package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ProductRepository interface {
	Upsert(ctx context.Context, p *Product) error
	ListByOwner(ctx context.Context, owner string) ([]Product, error)
	ListAll(ctx context.Context) ([]Product, error)
	Delete(ctx context.Context, owner, source, productCode string) error
	MarkDelisted(ctx context.Context, source, productCode string) error
}

type PostgresRepo struct {
	pool *pgxpool.Pool
}

func NewPostgresRepo(ctx context.Context, dbURL string) (*PostgresRepo, error) {
	config, err := pgxpool.ParseConfig(dbURL)
	if err != nil {
		return nil, fmt.Errorf("parse db config: %w", err)
	}

	config.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	config.MaxConns = 5
	config.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		return nil, fmt.Errorf("create postgres pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping postgres: %w", err)
	}
	return &PostgresRepo{pool: pool}, nil
}

func (r *PostgresRepo) Close() {
	r.pool.Close()
}

func (r *PostgresRepo) Upsert(ctx context.Context, p *Product) error {
	query := `
		INSERT INTO products (owner, source, product_code, target_url, name, origin_price, current_price, image_url)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (owner, source, product_code) DO UPDATE SET
			target_url = EXCLUDED.target_url,
			name = EXCLUDED.name,
			origin_price = EXCLUDED.origin_price,
			current_price = EXCLUDED.current_price,
			image_url = EXCLUDED.image_url,
			updated_at = NOW(),
			is_delisted = FALSE;
	`
	_, err := r.pool.Exec(ctx, query,
		p.Owner, p.Source, p.ProductCode, p.TargetURL, p.Name, p.OriginPrice, p.CurrentPrice, p.ImageURL,
	)
	if err != nil {
		return fmt.Errorf("upsert product (%s/%s/%s): %w", p.Owner, p.Source, p.ProductCode, err)
	}
	return nil
}

func (r *PostgresRepo) ListByOwner(ctx context.Context, owner string) ([]Product, error) {
	query := `
		SELECT owner, source, product_code, target_url, name, origin_price, current_price, image_url, is_delisted
		FROM products
		WHERE owner = $1
		ORDER BY is_delisted ASC, (current_price < origin_price) DESC;
	`
	return r.queryProducts(ctx, query, owner)
}

func (r *PostgresRepo) ListAll(ctx context.Context) ([]Product, error) {
	query := `
		SELECT owner, source, product_code, target_url, name, origin_price, current_price, image_url, is_delisted
		FROM products
		WHERE is_delisted = FALSE
		ORDER BY updated_at DESC;
	`
	return r.queryProducts(ctx, query)
}

func (r *PostgresRepo) queryProducts(ctx context.Context, query string, args ...any) ([]Product, error) {
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	var products []Product
	for rows.Next() {
		var p Product
		if err := rows.Scan(
			&p.Owner, &p.Source, &p.ProductCode, &p.TargetURL, &p.Name, &p.OriginPrice, &p.CurrentPrice, &p.ImageURL, &p.IsDelisted,
		); err != nil {
			return nil, fmt.Errorf("scan product (%s/%s/%s): %w", p.Owner, p.Source, p.ProductCode, err)
		}
		products = append(products, p)
	}
	return products, rows.Err()
}

func (r *PostgresRepo) Delete(ctx context.Context, owner, source, productCode string) error {
	query := `DELETE FROM products WHERE owner = $1 AND source = $2 AND product_code = $3;`
	tag, err := r.pool.Exec(ctx, query, owner, source, productCode)
	if err != nil {
		return fmt.Errorf("delete product (%s/%s/%s): %w", owner, source, productCode, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("%w: %s/%s/%s", ErrProductNotFound, owner, source, productCode)
	}
	return nil
}

func (r *PostgresRepo) MarkDelisted(ctx context.Context, source, productCode string) error {
	query := `
		UPDATE products
		SET is_delisted = TRUE, updated_at = NOW()
		WHERE source = $1 AND product_code = $2;
	`
	if _, err := r.pool.Exec(ctx, query, source, productCode); err != nil {
		return fmt.Errorf("mark delisted (%s/%s): %w", source, productCode, err)
	}
	return nil
}
