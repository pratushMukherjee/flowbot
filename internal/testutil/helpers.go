package testutil

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/user/flowbot/internal/database"

	"database/sql"
)

// TempDB creates a temporary SQLite database for testing. It returns the
// open *sql.DB handle and a cleanup function. The caller should defer cleanup.
func TempDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	db, err := database.Open(dbPath)
	if err != nil {
		t.Fatalf("opening temp DB: %v", err)
	}

	cleanup := func() {
		db.Close()
		os.Remove(dbPath)
	}

	return db, cleanup
}

// TempDBSeeded returns a temporary database pre-populated with seed data.
func TempDBSeeded(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	db, cleanup := TempDB(t)

	if err := database.Seed(db); err != nil {
		cleanup()
		t.Fatalf("seeding temp DB: %v", err)
	}

	return db, cleanup
}
