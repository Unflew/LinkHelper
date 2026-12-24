package migrations

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func testPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("set TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)
	var suffix string
	if err := admin.QueryRow(ctx, "SELECT md5(random()::text || clock_timestamp()::text)").Scan(&suffix); err != nil {
		t.Fatal(err)
	}
	schema := pgx.Identifier{fmt.Sprintf("migration_test_%s", suffix)}.Sanitize()
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "migration_test_" + suffix
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

func TestMigrationsIntegration(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	t.Run("concurrent and repeated startup", func(t *testing.T) {
		const n = 5
		errs := make(chan error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() { defer wg.Done(); errs <- Apply(ctx, pool) }()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Errorf("apply: %v", err)
			}
		}
		if err := Apply(ctx, pool); err != nil {
			t.Fatal(err)
		}
		var count int
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&count); err != nil || count != 2 {
			t.Fatalf("migration count=%d err=%v", count, err)
		}
		if _, err := pool.Exec(ctx, "INSERT INTO users (email, password_hash) VALUES ('migration@example.com','hash')"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("failed migration is rolled back", func(t *testing.T) {
		files := fstest.MapFS{"001.sql": {Data: []byte("CREATE TABLE rolled_back (id int); INVALID SQL;")}}
		// Use a fresh schema so the first migration is pending.
		fresh := testPool(t)
		if err := apply(ctx, fresh, files); err == nil {
			t.Fatal("expected migration error")
		}
		var exists bool
		if err := fresh.QueryRow(ctx, "SELECT to_regclass('rolled_back') IS NOT NULL").Scan(&exists); err != nil || exists {
			t.Fatalf("migration left table behind: %v %v", exists, err)
		}
	})
	t.Run("changed migration is rejected", func(t *testing.T) {
		files := fstest.MapFS{"001.sql": {Data: []byte("CREATE TABLE first_version (id int);")}}
		fresh := testPool(t)
		if err := apply(ctx, fresh, files); err != nil {
			t.Fatal(err)
		}
		files["001.sql"].Data = []byte("CREATE TABLE modified_version (id int);")
		if err := apply(ctx, fresh, files); err == nil {
			t.Fatal("expected checksum mismatch")
		}
	})
}
