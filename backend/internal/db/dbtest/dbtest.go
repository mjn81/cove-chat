// Package dbtest opens the database for tests. By default every test gets its own embedded Badger database in a
// temporary directory. When COVE_TEST_POSTGRES_DSN is set, every test gets a fresh PostgreSQL schema instead (dropped
// when the test ends), so the whole suite can run against either engine: `COVE_TEST_POSTGRES_DSN=... go test ./...`.
package dbtest

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"cove/backend/internal/db"
	"cove/backend/internal/db/engine/postgres"
)

// EnvDSN is the environment variable that switches the suite to PostgreSQL.
const EnvDSN = "COVE_TEST_POSTGRES_DSN"

// UsingPostgres reports whether the suite is running against PostgreSQL.
func UsingPostgres() bool { return os.Getenv(EnvDSN) != "" }

// SkipOnPostgres skips a test that only makes sense for the embedded Badger engine (its table repair, its backup
// stream format), saying why.
func SkipOnPostgres(t testing.TB, reason string) {
	t.Helper()
	if UsingPostgres() {
		t.Skip("Badger-only test: " + reason)
	}
}

// Open returns a new empty database for t, closed when the test ends. kek is the key derived from the test's master
// password; dir is a scratch directory (used by Badger for its meta and data directories).
func Open(t testing.TB, dir string, kek []byte) *db.DB {
	t.Helper()
	if dsn := os.Getenv(EnvDSN); dsn != "" {
		cfg := postgres.Config{DSN: dsn, Schema: postgres.RandomSchema(), MaxConns: 10}
		eng, err := postgres.Open(context.Background(), cfg, kek)
		if err != nil {
			t.Fatalf("open PostgreSQL test database: %v", err)
		}
		d := db.OpenEngine(eng)
		t.Cleanup(func() {
			_ = d.Close()
			if err := postgres.DropSchema(context.Background(), cfg); err != nil {
				t.Logf("could not drop test schema %s: %v", cfg.Schema, err)
			}
		})
		return d
	}
	dek, err := db.BootstrapDEK(filepath.Join(dir, "meta"), kek)
	if err != nil {
		t.Fatalf("BootstrapDEK: %v", err)
	}
	d, err := db.Open(filepath.Join(dir, "main"), dek)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}
