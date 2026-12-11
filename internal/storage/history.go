package storage

import (
	"fmt"

	"http-sender/internal/model"
)

// AddHistory records a sent request for the history view.
func (s *Storage) AddHistory(e model.HistoryEntry) error {
	_, err := s.db.Exec(
		`INSERT INTO request_history (method, url, status, status_code, duration_ms, created_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		e.Method, e.URL, e.Status, e.StatusCode, e.DurationMS, nowUTC(),
	)
	if err != nil {
		return fmt.Errorf("add history: %w", err)
	}
	return nil
}

// ListHistory returns history entries newest first, capped at a fixed size.
func (s *Storage) ListHistory() ([]model.HistoryEntry, error) {
	rows, err := s.db.Query(
		`SELECT id, method, url, status, status_code, duration_ms, created_at
		 FROM request_history ORDER BY id DESC LIMIT 500`,
	)
	if err != nil {
		return nil, fmt.Errorf("list history: %w", err)
	}
	defer rows.Close()

	out := make([]model.HistoryEntry, 0)
	for rows.Next() {
		var e model.HistoryEntry
		if err := rows.Scan(&e.ID, &e.Method, &e.URL, &e.Status, &e.StatusCode, &e.DurationMS, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("list history: scan: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
