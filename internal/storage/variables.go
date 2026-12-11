package storage

import "fmt"

// GetVariables returns all environment variables as a flat map.
func (s *Storage) GetVariables() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, value FROM variables`)
	if err != nil {
		return nil, fmt.Errorf("get variables: %w", err)
	}
	defer rows.Close()

	out := make(map[string]string)
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, fmt.Errorf("get variables: scan: %w", err)
		}
		out[k] = v
	}
	return out, rows.Err()
}

// SetVariable upserts a single variable without touching the others.
func (s *Storage) SetVariable(key, value string) error {
	if _, err := s.db.Exec(
		`INSERT INTO variables (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value, nowUTC(),
	); err != nil {
		return fmt.Errorf("set variable %q: %w", key, err)
	}
	return nil
}

// SetVariables replaces the whole set of variables atomically.
func (s *Storage) SetVariables(values map[string]string) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("set variables: begin: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(`DELETE FROM variables`); err != nil {
		return fmt.Errorf("set variables: clear: %w", err)
	}
	stmt, err := tx.Prepare(`INSERT INTO variables (key, value, updated_at) VALUES (?, ?, ?)`)
	if err != nil {
		return fmt.Errorf("set variables: prepare: %w", err)
	}
	defer stmt.Close()

	now := nowUTC()
	for k, v := range values {
		if _, err := stmt.Exec(k, v, now); err != nil {
			return fmt.Errorf("set variable %q: %w", k, err)
		}
	}
	return tx.Commit()
}
