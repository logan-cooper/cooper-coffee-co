package products

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/logancooper/roastery/backend/internal/audit"
)

var ErrNotFound = errors.New("product not found")

// Repository defines the data access interface for products.
// The interface makes the service layer testable without a live DB.
type Repository interface {
	List(ctx context.Context, params ListParams) ([]Product, string, error)
	GetByIDOrSlug(ctx context.Context, idOrSlug string) (*Product, error)
	Create(ctx context.Context, req CreateProductRequest) (*Product, error)
	Update(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*Product, error)
	SoftDelete(ctx context.Context, id uuid.UUID) error
	UpdateImageURL(ctx context.Context, id uuid.UUID, imageURL string) error
}

type pgxRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgxRepository{pool: pool}
}

func (r *pgxRepository) List(ctx context.Context, params ListParams) ([]Product, string, error) {
	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 12
	}

	// Fetch one extra to detect whether there is a next page
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, slug, origin, roast_level, description,
		       price_cents, stock_quantity, image_url, is_featured,
		       deleted_at, created_at, updated_at
		FROM products
		WHERE deleted_at IS NULL
		  AND ($1::uuid IS NULL OR id > $1::uuid)
		  AND ($2 = '' OR roast_level = $2)
		ORDER BY id ASC
		LIMIT $3
	`, nullableUUID(params.Cursor), params.RoastLevel, limit+1)
	if err != nil {
		return nil, "", fmt.Errorf("list products: %w", err)
	}
	defer rows.Close()

	products, err := scanProducts(rows)
	if err != nil {
		return nil, "", err
	}

	var nextCursor string
	if len(products) > limit {
		nextCursor = products[limit-1].ID.String()
		products = products[:limit]
	}

	return products, nextCursor, nil
}

func (r *pgxRepository) GetByIDOrSlug(ctx context.Context, idOrSlug string) (*Product, error) {
	const cols = `SELECT id, name, slug, origin, roast_level, description,
		price_cents, stock_quantity, image_url, is_featured,
		deleted_at, created_at, updated_at
		FROM products WHERE deleted_at IS NULL`

	// Split UUID vs slug to avoid type-inference conflict ($1::uuid makes PostgreSQL
	// infer the parameter as UUID, breaking the OR slug = $1 text comparison).
	var row pgx.Row
	if id, err := uuid.Parse(idOrSlug); err == nil {
		row = r.pool.QueryRow(ctx, cols+" AND id = $1", id)
	} else {
		row = r.pool.QueryRow(ctx, cols+" AND slug = $1", idOrSlug)
	}

	p, err := scanProduct(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("get product: %w", err)
	}
	return p, nil
}

// inAuditedTx runs fn inside a transaction stamped with the acting user and
// request ID, so the audit_log triggers can attribute the write.
func (r *pgxRepository) inAuditedTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	if err := audit.SetContext(ctx, tx, ""); err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func (r *pgxRepository) Create(ctx context.Context, req CreateProductRequest) (*Product, error) {
	var p *Product
	err := r.inAuditedTx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			INSERT INTO products (name, slug, origin, roast_level, description,
			                      price_cents, stock_quantity, is_featured)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id, name, slug, origin, roast_level, description,
			          price_cents, stock_quantity, image_url, is_featured,
			          deleted_at, created_at, updated_at
		`,
			req.Name, req.Slug, req.Origin, req.RoastLevel, req.Description,
			req.PriceCents, req.StockQuantity, req.IsFeatured,
		)

		var err error
		if p, err = scanProduct(row); err != nil {
			return fmt.Errorf("create product: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *pgxRepository) Update(ctx context.Context, id uuid.UUID, req UpdateProductRequest) (*Product, error) {
	var p *Product
	err := r.inAuditedTx(ctx, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx, `
			UPDATE products SET
			  name           = COALESCE($2, name),
			  slug           = COALESCE($3, slug),
			  origin         = COALESCE($4, origin),
			  roast_level    = COALESCE($5, roast_level),
			  description    = COALESCE($6, description),
			  price_cents    = COALESCE($7, price_cents),
			  stock_quantity = COALESCE($8, stock_quantity),
			  image_url      = COALESCE($9, image_url),
			  is_featured    = COALESCE($10, is_featured),
			  updated_at     = NOW()
			WHERE id = $1 AND deleted_at IS NULL
			RETURNING id, name, slug, origin, roast_level, description,
			          price_cents, stock_quantity, image_url, is_featured,
			          deleted_at, created_at, updated_at
		`,
			id,
			req.Name, req.Slug, req.Origin, (*string)(req.RoastLevel),
			req.Description, req.PriceCents, req.StockQuantity,
			req.ImageURL, req.IsFeatured,
		)

		var err error
		if p, err = scanProduct(row); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return fmt.Errorf("update product: %w", err)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (r *pgxRepository) SoftDelete(ctx context.Context, id uuid.UUID) error {
	return r.inAuditedTx(ctx, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx,
			`UPDATE products SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`,
			id,
		)
		if err != nil {
			return fmt.Errorf("soft delete: %w", err)
		}
		if result.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

func (r *pgxRepository) UpdateImageURL(ctx context.Context, id uuid.UUID, imageURL string) error {
	return r.inAuditedTx(ctx, func(tx pgx.Tx) error {
		result, err := tx.Exec(ctx,
			`UPDATE products SET image_url = $2, updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`,
			id, imageURL,
		)
		if err != nil {
			return fmt.Errorf("update image url: %w", err)
		}
		if result.RowsAffected() == 0 {
			return ErrNotFound
		}
		return nil
	})
}

// scanProducts collects all rows from a multi-row query.
func scanProducts(rows pgx.Rows) ([]Product, error) {
	var products []Product
	for rows.Next() {
		p, err := scanProductRow(rows)
		if err != nil {
			return nil, err
		}
		products = append(products, *p)
	}
	return products, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanProduct(row pgx.Row) (*Product, error) {
	return scanProductRow(row)
}

func scanProductRow(s scanner) (*Product, error) {
	var p Product
	var imageURL *string
	var deletedAt *time.Time

	err := s.Scan(
		&p.ID, &p.Name, &p.Slug, &p.Origin, &p.RoastLevel, &p.Description,
		&p.PriceCents, &p.StockQuantity, &imageURL, &p.IsFeatured,
		&deletedAt, &p.CreatedAt, &p.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	if imageURL != nil {
		p.ImageURL = *imageURL
	}
	p.DeletedAt = deletedAt

	return &p, nil
}

// nullableUUID returns nil if the string is empty, so the SQL $1::uuid IS NULL check works.
func nullableUUID(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
