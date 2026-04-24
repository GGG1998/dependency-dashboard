// Package testdb spins up an in-process SQLite database with all migrations
// applied, for use in unit tests that need a real repository.
package testdb

import (
	"database/sql"
	"testing"

	dbpkg "github.com/gabrieldomanowski/dependency-dashboard/backend/internal/db"
	_ "github.com/mattn/go-sqlite3"
)

// New returns a migrated in-memory SQLite DB; closed via t.Cleanup.
func New(t *testing.T) *sql.DB {
	t.Helper()
	conn, err := sql.Open("sqlite3", "file::memory:?cache=shared&_foreign_keys=on")
	if err != nil {
		t.Fatalf("open in-memory sqlite: %v", err)
	}
	if err := conn.Ping(); err != nil {
		conn.Close()
		t.Fatalf("ping: %v", err)
	}
	if err := dbpkg.Migrate(conn); err != nil {
		conn.Close()
		t.Fatalf("migrate: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}
