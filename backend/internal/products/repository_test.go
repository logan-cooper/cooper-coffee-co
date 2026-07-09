package products_test

import (
	"context"
	"fmt"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/logancooper/roastery/backend/internal/products"
)

// migrationsDir returns the absolute path to Flyway SQL migrations.
func migrationsDir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "../../db/migrations")
}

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

	// Run migrations manually (without Flyway binary in test)
	runMigrations(t, ctx, pool)

	return pool
}

func runMigrations(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	migrations := []string{
		`CREATE EXTENSION IF NOT EXISTS "pgcrypto"`,
		`CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
			cognito_sub TEXT UNIQUE NOT NULL,
			email TEXT NOT NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)`,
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
	}
	for _, m := range migrations {
		if _, err := pool.Exec(ctx, m); err != nil {
			t.Fatalf("migration failed: %v\nSQL: %s", err, m)
		}
	}
}

func makeProduct(t *testing.T, repo products.Repository, slug string) products.Product {
	t.Helper()
	p, err := repo.Create(context.Background(), products.CreateProductRequest{
		Name:       "Test Coffee " + slug,
		Slug:       slug,
		Origin:     "Ethiopia",
		RoastLevel: products.RoastLight,
		PriceCents: 1500,
	})
	if err != nil {
		t.Fatalf("create product %q: %v", slug, err)
	}
	return *p
}

func TestList_CursorPagination_NoSkipNoDuplicate(t *testing.T) {
	pool := setupTestDB(t)
	repo := products.NewRepository(pool)
	ctx := context.Background()

	// Insert products a, b, c, d, e
	slugs := []string{"aaa-coffee", "bbb-coffee", "ccc-coffee", "ddd-coffee", "eee-coffee"}
	var created []products.Product
	for _, s := range slugs {
		p := makeProduct(t, repo, s)
		created = append(created, p)
	}

	// Page 1: limit 2
	page1, cursor1, err := repo.List(ctx, products.ListParams{Limit: 2})
	if err != nil {
		t.Fatalf("list page 1: %v", err)
	}
	if len(page1) != 2 {
		t.Fatalf("page 1: expected 2, got %d", len(page1))
	}
	if cursor1 == "" {
		t.Fatal("expected non-empty cursor after page 1")
	}

	// Insert a product after the cursor position with an explicit maximal ID.
	// makeProduct's random UUID would land before cursor1 ~1/3 of the time and
	// be (correctly) excluded from later pages, making the test flaky.
	// The key test: page 2 fetched with cursor must not contain duplicates or skip the new item.
	_, err = pool.Exec(ctx, `
		INSERT INTO products (id, name, slug, origin, roast_level, description, price_cents)
		VALUES ('ffffffff-ffff-4fff-8fff-ffffffffffff', 'Inserted Between', 'fff-inserted-between', 'Ethiopia', 'light', '', 1500)
	`)
	if err != nil {
		t.Fatalf("insert between product: %v", err)
	}

	// Page 2: using cursor from page 1
	page2, cursor2, err := repo.List(ctx, products.ListParams{Cursor: cursor1, Limit: 2})
	if err != nil {
		t.Fatalf("list page 2: %v", err)
	}

	// Verify page 1 and page 2 have no overlap
	seen := map[uuid.UUID]bool{}
	for _, p := range page1 {
		seen[p.ID] = true
	}
	for _, p := range page2 {
		if seen[p.ID] {
			t.Errorf("duplicate product %s appeared in both page 1 and page 2", p.ID)
		}
		seen[p.ID] = true
	}

	// Page 3 — drain remaining
	if cursor2 != "" {
		page3, _, err := repo.List(ctx, products.ListParams{Cursor: cursor2, Limit: 10})
		if err != nil {
			t.Fatalf("list page 3: %v", err)
		}
		for _, p := range page3 {
			if seen[p.ID] {
				t.Errorf("duplicate product %s found in page 3", p.ID)
			}
			seen[p.ID] = true
		}
	}

	// All originally inserted products (plus the inserted-between one) must be seen exactly once
	if len(seen) != len(created)+1 {
		t.Fatalf("expected to see %d unique products across pages, saw %d", len(created)+1, len(seen))
	}
}

func TestSoftDelete_HidesFromList(t *testing.T) {
	pool := setupTestDB(t)
	repo := products.NewRepository(pool)
	ctx := context.Background()

	p := makeProduct(t, repo, fmt.Sprintf("delete-me-%s", uuid.New().String()[:8]))

	// Product should appear in list
	before, _, err := repo.List(ctx, products.ListParams{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, item := range before {
		if item.ID == p.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("product should appear in list before soft delete")
	}

	// Soft delete
	if err := repo.SoftDelete(ctx, p.ID); err != nil {
		t.Fatalf("soft delete: %v", err)
	}

	// Product should NOT appear in list anymore
	after, _, err := repo.List(ctx, products.ListParams{Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range after {
		if item.ID == p.ID {
			t.Fatal("soft-deleted product should not appear in list")
		}
	}

	// But GetByIDOrSlug should also return not found
	_, err = repo.GetByIDOrSlug(ctx, p.ID.String())
	if err == nil {
		t.Fatal("expected ErrNotFound for soft-deleted product")
	}
}

func TestRoastLevelFilter(t *testing.T) {
	pool := setupTestDB(t)
	repo := products.NewRepository(pool)
	ctx := context.Background()

	// Insert a light and a dark
	light, _ := repo.Create(ctx, products.CreateProductRequest{
		Name: "Light One", Slug: "filter-light-" + uuid.New().String()[:8],
		Origin: "Colombia", RoastLevel: products.RoastLight, PriceCents: 1500,
	})
	_, _ = repo.Create(ctx, products.CreateProductRequest{
		Name: "Dark One", Slug: "filter-dark-" + uuid.New().String()[:8],
		Origin: "Sumatra", RoastLevel: products.RoastDark, PriceCents: 1500,
	})

	results, _, err := repo.List(ctx, products.ListParams{RoastLevel: "light", Limit: 100})
	if err != nil {
		t.Fatal(err)
	}

	for _, p := range results {
		if p.RoastLevel != products.RoastLight {
			t.Errorf("expected only light products, got %s (id=%s)", p.RoastLevel, p.ID)
		}
	}

	found := false
	for _, p := range results {
		if p.ID == light.ID {
			found = true
		}
	}
	if !found {
		t.Error("expected the light product to appear in filtered results")
	}
}
