package storage

import (
	"fmt"
)

// migrations is an ordered list of schema migrations. Each entry is applied
// exactly once, tracked in the schema_migrations table, so existing user data
// is preserved across upgrades. New schema changes are appended here, never
// edited in place.
var migrations = []string{
	// 1: initial schema — requests, params, headers, settings.
	`
CREATE TABLE IF NOT EXISTS requests (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL DEFAULT '',
    method     TEXT NOT NULL DEFAULT 'GET',
    url        TEXT NOT NULL DEFAULT '',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS request_params (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    "key"      TEXT NOT NULL,
    value      TEXT NOT NULL,
    enabled    INTEGER NOT NULL DEFAULT 1,
    position   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_request_params_request_id ON request_params(request_id);

CREATE TABLE IF NOT EXISTS request_headers (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    "key"      TEXT NOT NULL,
    value      TEXT NOT NULL,
    enabled    INTEGER NOT NULL DEFAULT 1,
    position   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_request_headers_request_id ON request_headers(request_id);

CREATE TABLE IF NOT EXISTS settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
`,
	// 2: environment variables for {{name}} substitution in requests.
	`
CREATE TABLE IF NOT EXISTS variables (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
`,
	// 3: collections/folders, request bodies, and request history.
	`
CREATE TABLE IF NOT EXISTS folders (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    parent_id  INTEGER REFERENCES folders(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_folders_parent_id ON folders(parent_id);

ALTER TABLE requests ADD COLUMN folder_id INTEGER REFERENCES folders(id) ON DELETE CASCADE;
ALTER TABLE requests ADD COLUMN body_type TEXT NOT NULL DEFAULT 'none';
ALTER TABLE requests ADD COLUMN body_raw TEXT NOT NULL DEFAULT '';
ALTER TABLE requests ADD COLUMN body_content_type TEXT NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS request_form_fields (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES requests(id) ON DELETE CASCADE,
    "key"      TEXT NOT NULL,
    value      TEXT NOT NULL,
    enabled    INTEGER NOT NULL DEFAULT 1,
    position   INTEGER NOT NULL DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_request_form_fields_request_id ON request_form_fields(request_id);

CREATE TABLE IF NOT EXISTS request_history (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    method      TEXT NOT NULL,
    url         TEXT NOT NULL,
    status      TEXT NOT NULL DEFAULT '',
    status_code INTEGER NOT NULL DEFAULT 0,
    duration_ms INTEGER NOT NULL DEFAULT 0,
    created_at  TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_request_history_created_at ON request_history(created_at);
`,
	// 4: pre/post request scripts attached to saved requests.
	`
ALTER TABLE requests ADD COLUMN pre_request_script TEXT NOT NULL DEFAULT '';
ALTER TABLE requests ADD COLUMN post_response_script TEXT NOT NULL DEFAULT '';
`,
	// 5: pre/post request scripts attached to collections (folders).
	`
ALTER TABLE folders ADD COLUMN pre_request_script TEXT NOT NULL DEFAULT '';
ALTER TABLE folders ADD COLUMN post_response_script TEXT NOT NULL DEFAULT '';
`,
}

func (s *Storage) migrate() error {
	if _, err := s.db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    INTEGER PRIMARY KEY,
			applied_at TEXT NOT NULL
		)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	for i, migration := range migrations {
		version := i + 1
		applied, err := s.migrationApplied(version)
		if err != nil {
			return err
		}
		if applied {
			continue
		}

		tx, err := s.db.Begin()
		if err != nil {
			return fmt.Errorf("begin migration %d: %w", version, err)
		}
		if _, err := tx.Exec(migration); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply migration %d: %w", version, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`,
			version, nowUTC(),
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("record migration %d: %w", version, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %d: %w", version, err)
		}
	}
	return nil
}

func (s *Storage) migrationApplied(version int) (bool, error) {
	var count int
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM schema_migrations WHERE version = ?`, version,
	).Scan(&count); err != nil {
		return false, fmt.Errorf("check migration %d: %w", version, err)
	}
	return count > 0, nil
}
