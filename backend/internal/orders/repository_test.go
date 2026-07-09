package orders_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/logancooper/roastery/backend/internal/orders"
	"github.com/logancooper/roastery/backend/internal/products"
)

func setupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()

	ctr, err := postgres.Run(ctx,
		"postgres:16-alpine",
		postgres.WithDatabase("coffee_test"),
		postgres.WithUsername("coffee"),
		postgres.WithPassword("coffee"),
		// Postgres logs "ready to accept connections" once during initdb's
		// bootstrap server, then restarts; BasicWaitStrategies waits for the
		// second occurrence plus a listening port.
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		t.Fatalf("start postgres container: %v", err)
	}
	t.Cleanup(func() { _ = ctr.Terminate(ctx) })

	dsn, err := ctr.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("get connection string: %v", err)
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("create pool: %v", err)
	}
	t.Cleanup(pool.Close)

	runMigrations(t, ctx, pool)
	return pool
}

func runMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "pgcrypto"`,
		`CREATE TABLE IF NOT EXISTS products (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			name TEXT NOT NULL,
			slug TEXT UNIQUE NOT NULL,
			origin TEXT NOT NULL,
			roast_level TEXT NOT NULL CHECK (roast_level IN ('light', 'medium', 'dark')),
			description TEXT,
			price_cents INT NOT NULL CHECK (price_cents > 0),
			stock_quantity INT NOT NULL DEFAULT 0 CHECK (stock_quantity >= 0),
			image_url TEXT,
			is_featured BOOLEAN NOT NULL DEFAULT false,
			deleted_at TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS orders (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			user_sub TEXT NOT NULL,
			total_cents INT NOT NULL CHECK (total_cents > 0),
			status TEXT NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
			idempotency_key TEXT NOT NULL,
			request_hash TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			CONSTRAINT orders_user_idempotency_key UNIQUE (user_sub, idempotency_key)
		)`,
		`CREATE TABLE IF NOT EXISTS order_items (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			order_id UUID NOT NULL REFERENCES orders (id) ON DELETE CASCADE,
			product_id UUID NOT NULL REFERENCES products (id),
			quantity INT NOT NULL CHECK (quantity > 0),
			unit_price_cents INT NOT NULL CHECK (unit_price_cents > 0),
			line_total_cents INT NOT NULL CHECK (line_total_cents > 0)
		)`,
		`CREATE TABLE IF NOT EXISTS audit_log (
			id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
			occurred_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			table_name TEXT NOT NULL,
			action TEXT NOT NULL CHECK (action IN ('INSERT', 'UPDATE', 'DELETE')),
			row_id UUID NOT NULL,
			actor_sub TEXT,
			request_id TEXT,
			old_data JSONB,
			new_data JSONB
		)`,
		`CREATE OR REPLACE FUNCTION audit_row_change() RETURNS trigger AS $$
		BEGIN
			INSERT INTO audit_log (table_name, action, row_id, actor_sub, request_id, old_data, new_data)
			VALUES (
				TG_TABLE_NAME,
				TG_OP,
				CASE WHEN TG_OP = 'DELETE' THEN OLD.id ELSE NEW.id END,
				NULLIF(current_setting('app.user_sub', true), ''),
				NULLIF(current_setting('app.request_id', true), ''),
				CASE WHEN TG_OP IN ('UPDATE', 'DELETE') THEN to_jsonb(OLD) END,
				CASE WHEN TG_OP IN ('INSERT', 'UPDATE') THEN to_jsonb(NEW) END
			);
			RETURN NULL;
		END;
		$$ LANGUAGE plpgsql`,
		`CREATE TRIGGER audit_products AFTER INSERT OR UPDATE OR DELETE ON products FOR EACH ROW EXECUTE FUNCTION audit_row_change()`,
		`CREATE TRIGGER audit_orders AFTER INSERT OR UPDATE OR DELETE ON orders FOR EACH ROW EXECUTE FUNCTION audit_row_change()`,
		`CREATE TRIGGER audit_order_items AFTER INSERT OR UPDATE OR DELETE ON order_items FOR EACH ROW EXECUTE FUNCTION audit_row_change()`,
		`CREATE OR REPLACE FUNCTION audit_log_append_only() RETURNS trigger AS $$
		BEGIN
			RAISE EXCEPTION 'audit_log is append-only: % is not allowed', TG_OP;
		END;
		$$ LANGUAGE plpgsql`,
		`CREATE TRIGGER audit_log_no_mutation BEFORE UPDATE OR DELETE ON audit_log FOR EACH ROW EXECUTE FUNCTION audit_log_append_only()`,
	}
	for _, m := range migrations {
		if _, err := pool.Exec(ctx, m); err != nil {
			t.Fatalf("migration failed: %v\nSQL: %s", err, m)
		}
	}
}

func makeProduct(t *testing.T, pool *pgxpool.Pool, priceCents, stock int) uuid.UUID {
	t.Helper()
	p, err := products.NewRepository(pool).Create(context.Background(), products.CreateProductRequest{
		Name:          "Test Coffee",
		Slug:          "test-coffee-" + uuid.New().String()[:8],
		Origin:        "Ethiopia",
		RoastLevel:    products.RoastLight,
		PriceCents:    priceCents,
		StockQuantity: stock,
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	return p.ID
}

func stockOf(t *testing.T, pool *pgxpool.Pool, productID uuid.UUID) int {
	t.Helper()
	var stock int
	err := pool.QueryRow(context.Background(),
		`SELECT stock_quantity FROM products WHERE id = $1`, productID,
	).Scan(&stock)
	if err != nil {
		t.Fatalf("read stock: %v", err)
	}
	return stock
}

func TestCreateIdempotent_MultiItemDecrementsStockOnce(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)
	ctx := context.Background()
	coffeeA := makeProduct(t, pool, 1500, 10)
	coffeeB := makeProduct(t, pool, 2000, 5)

	req := orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
		{ProductID: coffeeA, Quantity: 2},
		{ProductID: coffeeB, Quantity: 1},
	}}

	first, replayed, err := repo.CreateIdempotent(ctx, "user-1", "key-1", "hash-1", req)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	if replayed {
		t.Fatal("first create should not be a replay")
	}
	if first.TotalCents != 2*1500+2000 {
		t.Fatalf("expected total %d, got %d", 2*1500+2000, first.TotalCents)
	}
	if len(first.Items) != 2 {
		t.Fatalf("expected 2 line items, got %d", len(first.Items))
	}
	if got := stockOf(t, pool, coffeeA); got != 8 {
		t.Fatalf("coffee A: expected stock 8, got %d", got)
	}
	if got := stockOf(t, pool, coffeeB); got != 4 {
		t.Fatalf("coffee B: expected stock 4, got %d", got)
	}

	// Same key again: same order back with items, no second decrement.
	second, replayed, err := repo.CreateIdempotent(ctx, "user-1", "key-1", "hash-1", req)
	if err != nil {
		t.Fatalf("replay create: %v", err)
	}
	if !replayed {
		t.Fatal("second create with same key should be a replay")
	}
	if second.ID != first.ID {
		t.Fatalf("replay returned a different order: %s vs %s", second.ID, first.ID)
	}
	if len(second.Items) != 2 {
		t.Fatalf("replayed order missing items: got %d", len(second.Items))
	}
	if got := stockOf(t, pool, coffeeA); got != 8 {
		t.Fatalf("stock decremented twice: expected 8, got %d", got)
	}
}

func TestCreateIdempotent_ConcurrentSameKey_SingleOrder(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)
	productID := makeProduct(t, pool, 1500, 10)

	req := orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
		{ProductID: productID, Quantity: 1},
	}}

	const attempts = 8
	ids := make([]uuid.UUID, attempts)
	errs := make([]error, attempts)
	var wg sync.WaitGroup
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			o, _, err := repo.CreateIdempotent(context.Background(), "user-1", "double-click", "hash-1", req)
			if err == nil {
				ids[i] = o.ID
			}
			errs[i] = err
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("attempt %d failed: %v", i, err)
		}
	}
	for i := 1; i < attempts; i++ {
		if ids[i] != ids[0] {
			t.Fatalf("attempt %d created a different order: %s vs %s", i, ids[i], ids[0])
		}
	}
	if got := stockOf(t, pool, productID); got != 9 {
		t.Fatalf("expected exactly one decrement (stock 9), got %d", got)
	}
}

func TestCreateIdempotent_InsufficientStockRollsBackWholeCart(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)
	ctx := context.Background()
	plenty := makeProduct(t, pool, 1500, 10)
	scarce := makeProduct(t, pool, 2000, 1)

	_, _, err := repo.CreateIdempotent(ctx, "user-1", "key-1", "hash-1",
		orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
			{ProductID: plenty, Quantity: 2},
			{ProductID: scarce, Quantity: 5},
		}})
	if !errors.Is(err, orders.ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}

	// The in-stock line's decrement must have been rolled back too.
	if got := stockOf(t, pool, plenty); got != 10 {
		t.Fatalf("failed cart must not change any stock: expected 10, got %d", got)
	}
	if got := stockOf(t, pool, scarce); got != 1 {
		t.Fatalf("failed cart must not change any stock: expected 1, got %d", got)
	}
}

func TestCreateIdempotent_DifferentUsersSameKey(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)
	ctx := context.Background()
	productID := makeProduct(t, pool, 1500, 10)

	req := orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
		{ProductID: productID, Quantity: 1},
	}}

	a, replayedA, err := repo.CreateIdempotent(ctx, "user-a", "shared-key", "hash-1", req)
	if err != nil {
		t.Fatalf("user-a create: %v", err)
	}
	b, replayedB, err := repo.CreateIdempotent(ctx, "user-b", "shared-key", "hash-1", req)
	if err != nil {
		t.Fatalf("user-b create: %v", err)
	}
	if replayedA || replayedB {
		t.Fatal("keys are scoped per user; neither should be a replay")
	}
	if a.ID == b.ID {
		t.Fatal("different users must get distinct orders")
	}
}

func TestAudit_CheckoutWritesAttributedLog(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)
	ctx := context.Background()
	coffeeA := makeProduct(t, pool, 1500, 10)
	coffeeB := makeProduct(t, pool, 2000, 5)

	order, _, err := repo.CreateIdempotent(ctx, "auditor-1", "key-1", "hash-1",
		orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
			{ProductID: coffeeA, Quantity: 2},
			{ProductID: coffeeB, Quantity: 1},
		}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}

	// The order INSERT must be logged and attributed to the buyer.
	var actor string
	err = pool.QueryRow(ctx, `
		SELECT actor_sub FROM audit_log
		WHERE table_name = 'orders' AND action = 'INSERT' AND row_id = $1
	`, order.ID).Scan(&actor)
	if err != nil {
		t.Fatalf("expected one audit row for the order insert: %v", err)
	}
	if actor != "auditor-1" {
		t.Fatalf("expected actor 'auditor-1', got %q", actor)
	}

	// Both line-item INSERTs must be logged.
	var itemRows int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM audit_log
		WHERE table_name = 'order_items' AND action = 'INSERT' AND actor_sub = 'auditor-1'
	`).Scan(&itemRows); err != nil {
		t.Fatal(err)
	}
	if itemRows != 2 {
		t.Fatalf("expected 2 order_items audit rows, got %d", itemRows)
	}

	// The stock decrement must be logged with the old and new quantity.
	var oldStock, newStock int
	err = pool.QueryRow(ctx, `
		SELECT (old_data->>'stock_quantity')::int, (new_data->>'stock_quantity')::int
		FROM audit_log
		WHERE table_name = 'products' AND action = 'UPDATE' AND row_id = $1
	`, coffeeA).Scan(&oldStock, &newStock)
	if err != nil {
		t.Fatalf("expected one audit row for the stock decrement: %v", err)
	}
	if oldStock != 10 || newStock != 8 {
		t.Fatalf("expected stock 10 -> 8 in audit row, got %d -> %d", oldStock, newStock)
	}
}

func TestAudit_FailedCheckoutLogsNothing(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)
	ctx := context.Background()
	plenty := makeProduct(t, pool, 1500, 10)
	scarce := makeProduct(t, pool, 2000, 1)

	_, _, err := repo.CreateIdempotent(ctx, "user-1", "key-1", "hash-1",
		orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
			{ProductID: plenty, Quantity: 2},
			{ProductID: scarce, Quantity: 5},
		}})
	if !errors.Is(err, orders.ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}

	// The rolled-back decrement of the in-stock line must not appear in the
	// log: trigger inserts roll back with the transaction.
	var n int
	if err := pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM audit_log WHERE table_name IN ('orders', 'order_items') OR action = 'UPDATE'`,
	).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatalf("failed checkout must leave no audit rows, found %d", n)
	}
}

func TestAudit_LogIsAppendOnly(t *testing.T) {
	pool := setupTestDB(t)
	ctx := context.Background()
	makeProduct(t, pool, 1500, 10) // generates at least one audit row

	if _, err := pool.Exec(ctx, `UPDATE audit_log SET actor_sub = 'tampered'`); err == nil {
		t.Fatal("UPDATE on audit_log should be rejected")
	}
	if _, err := pool.Exec(ctx, `DELETE FROM audit_log`); err == nil {
		t.Fatal("DELETE on audit_log should be rejected")
	}
}

func TestCreateIdempotent_ProductNotFound(t *testing.T) {
	pool := setupTestDB(t)
	repo := orders.NewRepository(pool)

	_, _, err := repo.CreateIdempotent(context.Background(), "user-1", "key-1", "hash-1",
		orders.CreateOrderRequest{Items: []orders.OrderItemRequest{
			{ProductID: uuid.New(), Quantity: 1},
		}})
	if !errors.Is(err, orders.ErrProductNotFound) {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}
