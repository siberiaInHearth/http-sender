package storage

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Storage wraps the SQLite database and exposes typed access to the
// application's persistent data. SQLite is the single source of truth for
// saved requests and settings.
type Storage struct {
	db *sql.DB
}

// Open opens (creating if necessary) the SQLite database at path, runs any
// pending migrations, and returns a ready Storage. The parent directory is
// created automatically.
func Open(path string) (*Storage, error) {
	if path == "" {
		return nil, fmt.Errorf("storage: empty database path")
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("storage: create data directory: %w", err)
	}

	dsn := "file:" + path + "?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("storage: open database: %w", err)
	}
	// A small pool is enough; WAL mode plus busy_timeout handle concurrent
	// access from multiple connections.
	db.SetMaxOpenConns(8)

	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("storage: enable WAL: %w", err)
	}

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("storage: ping database: %w", err)
	}

	s := &Storage{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("storage: migrate: %w", err)
	}
	return s, nil
}

// Close closes the underlying database.
func (s *Storage) Close() error {
	return s.db.Close()
}

// DB exposes the underlying handle for transactions that span multiple
// operations. Prefer the typed methods on Storage over reaching for this.
func (s *Storage) DB() *sql.DB {
	return s.db
}

// ClearCollections removes all requests and folders (and, via foreign-key
// cascades, their params/headers/form fields and nested folders) in a single
// transaction. Used by "replace" imports. History and settings are untouched.
func (s *Storage) ClearCollections() error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("clear collections: begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM requests`); err != nil {
		return fmt.Errorf("clear collections: requests: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM folders`); err != nil {
		return fmt.Errorf("clear collections: folders: %w", err)
	}
	return tx.Commit()
}

func nowUTC() string {
	return time.Now().UTC().Format(time.RFC3339)
}

// nullableID converts 0 (meaning "no parent"/"no folder") into SQL NULL.
func nullableID(id int64) any {
	if id == 0 {
		return nil
	}
	return id
}
