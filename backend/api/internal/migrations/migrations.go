// Package migrations applies the SQL schema embedded in the API binary.
package migrations

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed sql/*.sql
var migrationFiles embed.FS

// Apply applies all pending migrations atomically before the API starts serving.
func Apply(ctx context.Context, pool *pgxpool.Pool) error {
	files, err := fs.Sub(migrationFiles, "sql")
	if err != nil {
		return fmt.Errorf("load migrations: %w", err)
	}
	return apply(ctx, pool, files)
}

func apply(ctx context.Context, pool *pgxpool.Pool, files fs.FS) error {
	entries, err := fs.ReadDir(files, ".")
	if err != nil {
		return fmt.Errorf("read migrations: %w", err)
	}
	names := make([]string, 0, len(entries))
	contents := map[string][]byte{}
	checksums := map[string]string{}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".sql") {
			continue
		}
		name := entry.Name()
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", name, err)
		}
		sum := sha256.Sum256(data)
		names = append(names, name)
		contents[name] = data
		checksums[name] = hex.EncodeToString(sum[:])
	}
	sort.Strings(names)
	if len(names) == 0 {
		return fmt.Errorf("no migrations found")
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin migrations: %w", err)
	}
	defer tx.Rollback(context.Background())
	// The transaction-level lock serializes migrations across all API processes.
	if _, err = tx.Exec(ctx, "SELECT pg_advisory_xact_lock($1)", int64(0x4c494e4b48454c50)); err != nil {
		return fmt.Errorf("lock migrations: %w", err)
	}
	if _, err = tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (name text PRIMARY KEY, checksum text NOT NULL, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
		return fmt.Errorf("create migration history: %w", err)
	}
	rows, err := tx.Query(ctx, "SELECT name, checksum FROM schema_migrations")
	if err != nil {
		return fmt.Errorf("read migration history: %w", err)
	}
	applied := map[string]bool{}
	for rows.Next() {
		var name, checksum string
		if err := rows.Scan(&name, &checksum); err != nil {
			rows.Close()
			return fmt.Errorf("read migration history: %w", err)
		}
		expected, ok := checksums[name]
		if !ok || expected != checksum {
			rows.Close()
			return fmt.Errorf("migration %s is missing or has changed", name)
		}
		applied[name] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return fmt.Errorf("read migration history: %w", err)
	}
	rows.Close()
	for _, name := range names {
		if applied[name] {
			continue
		}
		if _, err := tx.Exec(ctx, string(contents[name])); err != nil {
			return fmt.Errorf("apply migration %s: %w", name, err)
		}
		if _, err := tx.Exec(ctx, "INSERT INTO schema_migrations (name, checksum) VALUES ($1, $2)", name, checksums[name]); err != nil {
			return fmt.Errorf("record migration %s: %w", name, err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migrations: %w", err)
	}
	return nil
}
