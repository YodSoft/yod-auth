package pgstore_test

import (
	"context"
	"fmt"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/YodSoft/yod-auth/authtest"
	"github.com/YodSoft/yod-auth/pgstore"
	"github.com/YodSoft/yod-auth/store"
)

var schemas atomic.Int64

// TestConformance runs authtest against a real PostgreSQL. Set YODAUTH_TEST_DATABASE_URL, e.g.
// postgres://postgres@127.0.0.1:5432/postgres?sslmode=disable. Every case gets its own schema.
func TestConformance(t *testing.T) {
	url := os.Getenv("YODAUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("YODAUTH_TEST_DATABASE_URL not set")
	}
	authtest.Run(t, func(t *testing.T, now func() time.Time) store.Store {
		return pgstore.New(freshPool(t, url), pgstore.WithClock(now))
	})
}

func freshPool(t *testing.T, url string) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	schema := fmt.Sprintf("yodauth_test_%d_%d", os.Getpid(), schemas.Add(1))
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		admin.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		admin.Close()
	})
	if err := pgstore.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// Migrating twice is a no-op.
	if err := pgstore.Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	return pool
}

func TestSweep(t *testing.T) {
	url := os.Getenv("YODAUTH_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("YODAUTH_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool := freshPool(t, url)
	past := func() time.Time { return time.Now().Add(-time.Hour) }
	s := pgstore.New(pool, pgstore.WithClock(past))
	s.Ephemeral.Set(ctx, "old", []byte("v"), time.Minute)
	live := pgstore.New(pool)
	live.Ephemeral.Set(ctx, "new", []byte("v"), time.Minute)
	n, err := pgstore.Sweep(ctx, pool, 100)
	if err != nil || n != 1 {
		t.Fatalf("Sweep = %d, %v", n, err)
	}
	if _, ok, _ := live.Ephemeral.Get(ctx, "new"); !ok {
		t.Fatal("Sweep removed a live row")
	}
}
