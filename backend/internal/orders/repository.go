package orders

import (
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/logancooper/roastery/backend/internal/audit"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock")
)

// Repository defines data access for orders.
type Repository interface {
	// CreateIdempotent places an order exactly once per (userSub, idempotencyKey).
	// When the key has already been used, it returns the previously created order
	// with replayed=true and performs no writes.
	CreateIdempotent(ctx context.Context, userSub, idempotencyKey, requestHash string, req CreateOrderRequest) (order *Order, replayed bool, err error)
}

type pgxRepository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) Repository {
	return &pgxRepository{pool: pool}
}

func (r *pgxRepository) CreateIdempotent(ctx context.Context, userSub, idempotencyKey, requestHash string, req CreateOrderRequest) (*Order, bool, error) {
	// Fast path: the key was already used, so replay the stored order.
	existing, err := r.getByKey(ctx, userSub, idempotencyKey)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return nil, false, err
	}
	if existing != nil {
		return existing, true, nil
	}

	order, err := r.create(ctx, userSub, idempotencyKey, requestHash, req)
	if err == nil {
		return order, false, nil
	}

	// A concurrent request with the same key won the insert race; the unique
	// constraint rolled ours back (stock decrements included), so replay theirs.
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "orders_user_idempotency_key" {
		existing, getErr := r.getByKey(ctx, userSub, idempotencyKey)
		if getErr != nil {
			return nil, false, fmt.Errorf("fetch order after key conflict: %w", getErr)
		}
		return existing, true, nil
	}

	return nil, false, err
}

// create decrements stock for every line and inserts the order and its items
// in one transaction, so a failure on any line leaves all stock untouched.
func (r *pgxRepository) create(ctx context.Context, userSub, idempotencyKey, requestHash string, req CreateOrderRequest) (*Order, error) {
	// Lock product rows in a stable order so two checkouts with overlapping
	// carts can't deadlock each other.
	items := make([]OrderItemRequest, len(req.Items))
	copy(items, req.Items)
	sort.Slice(items, func(i, j int) bool {
		return items[i].ProductID.String() < items[j].ProductID.String()
	})

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after commit

	if err := audit.SetContext(ctx, tx, userSub); err != nil {
		return nil, err
	}

	lines := make([]OrderItem, 0, len(items))
	total := 0
	for _, item := range items {
		// Decrement stock only if enough remains; the row lock serializes
		// concurrent purchases of the same product.
		var unitPrice int
		err = tx.QueryRow(ctx, `
			UPDATE products
			SET stock_quantity = stock_quantity - $2, updated_at = NOW()
			WHERE id = $1 AND deleted_at IS NULL AND stock_quantity >= $2
			RETURNING price_cents
		`, item.ProductID, item.Quantity).Scan(&unitPrice)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, r.classifyStockFailure(ctx, item.ProductID)
			}
			return nil, fmt.Errorf("decrement stock: %w", err)
		}

		lines = append(lines, OrderItem{
			ProductID:      item.ProductID,
			Quantity:       item.Quantity,
			UnitPriceCents: unitPrice,
			LineTotalCents: unitPrice * item.Quantity,
		})
		total += unitPrice * item.Quantity
	}

	var order Order
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (user_sub, total_cents, idempotency_key, request_hash)
		VALUES ($1, $2, $3, $4)
		RETURNING id, user_sub, total_cents, status, idempotency_key, request_hash, created_at
	`, userSub, total, idempotencyKey, requestHash).Scan(
		&order.ID, &order.UserSub, &order.TotalCents, &order.Status,
		&order.IdempotencyKey, &order.RequestHash, &order.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	for _, line := range lines {
		_, err = tx.Exec(ctx, `
			INSERT INTO order_items (order_id, product_id, quantity, unit_price_cents, line_total_cents)
			VALUES ($1, $2, $3, $4, $5)
		`, order.ID, line.ProductID, line.Quantity, line.UnitPriceCents, line.LineTotalCents)
		if err != nil {
			return nil, fmt.Errorf("insert order item: %w", err)
		}
	}
	order.Items = lines

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit order: %w", err)
	}
	return &order, nil
}

// classifyStockFailure distinguishes a missing product from one that exists
// but lacks stock, after the conditional UPDATE matched no rows.
func (r *pgxRepository) classifyStockFailure(ctx context.Context, productID uuid.UUID) error {
	var stock int
	err := r.pool.QueryRow(ctx,
		`SELECT stock_quantity FROM products WHERE id = $1 AND deleted_at IS NULL`,
		productID,
	).Scan(&stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("%w: %s", ErrProductNotFound, productID)
	}
	if err != nil {
		return fmt.Errorf("check product stock: %w", err)
	}
	return fmt.Errorf("%w: %s", ErrInsufficientStock, productID)
}

func (r *pgxRepository) getByKey(ctx context.Context, userSub, idempotencyKey string) (*Order, error) {
	var order Order
	err := r.pool.QueryRow(ctx, `
		SELECT id, user_sub, total_cents, status, idempotency_key, request_hash, created_at
		FROM orders WHERE user_sub = $1 AND idempotency_key = $2
	`, userSub, idempotencyKey).Scan(
		&order.ID, &order.UserSub, &order.TotalCents, &order.Status,
		&order.IdempotencyKey, &order.RequestHash, &order.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		return nil, fmt.Errorf("get order by key: %w", err)
	}

	rows, err := r.pool.Query(ctx, `
		SELECT product_id, quantity, unit_price_cents, line_total_cents
		FROM order_items WHERE order_id = $1
	`, order.ID)
	if err != nil {
		return nil, fmt.Errorf("get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item OrderItem
		if err := rows.Scan(&item.ProductID, &item.Quantity, &item.UnitPriceCents, &item.LineTotalCents); err != nil {
			return nil, fmt.Errorf("scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order items: %w", err)
	}

	return &order, nil
}
