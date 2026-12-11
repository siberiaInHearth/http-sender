package storage

import (
	"database/sql"
	"fmt"

	"http-sender/internal/model"
)

const defaultBodyType = model.BodyNone

// CreateRequest persists a new request and its params/headers/form fields.
func (s *Storage) CreateRequest(r model.Request) (model.Request, error) {
	now := nowUTC()
	tx, err := s.db.Begin()
	if err != nil {
		return r, fmt.Errorf("create request: begin: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`INSERT INTO requests
		 (name, method, url, folder_id, body_type, body_raw, body_content_type, pre_request_script, post_response_script, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		r.Name, r.Method, r.URL, nullableID(r.FolderID),
		normalizeBodyType(r.Body.Type), r.Body.Raw, r.Body.ContentType,
		r.PreRequestScript, r.PostResponseScript, now, now,
	)
	if err != nil {
		return r, fmt.Errorf("create request: insert: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return r, fmt.Errorf("create request: last insert id: %w", err)
	}

	if err := insertParams(tx, id, r.Params); err != nil {
		return r, err
	}
	if err := insertHeaders(tx, id, r.Headers); err != nil {
		return r, err
	}
	if err := insertFormFields(tx, id, r.Body.Form); err != nil {
		return r, err
	}

	if err := tx.Commit(); err != nil {
		return r, fmt.Errorf("create request: commit: %w", err)
	}

	r.ID = id
	r.CreatedAt = now
	r.UpdatedAt = now
	return r, nil
}

// UpdateRequest replaces an existing request's fields and children, preserving
// the ID and creation time.
func (s *Storage) UpdateRequest(r model.Request) error {
	if r.ID == 0 {
		return fmt.Errorf("update request: id is required")
	}
	now := nowUTC()
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("update request: begin: %w", err)
	}
	defer tx.Rollback()

	res, err := tx.Exec(
		`UPDATE requests SET
		 name = ?, method = ?, url = ?, folder_id = ?,
		 body_type = ?, body_raw = ?, body_content_type = ?,
		 pre_request_script = ?, post_response_script = ?, updated_at = ?
		 WHERE id = ?`,
		r.Name, r.Method, r.URL, nullableID(r.FolderID),
		normalizeBodyType(r.Body.Type), r.Body.Raw, r.Body.ContentType,
		r.PreRequestScript, r.PostResponseScript, now, r.ID,
	)
	if err != nil {
		return fmt.Errorf("update request: update: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("update request: request %d not found", r.ID)
	}

	if _, err := tx.Exec(`DELETE FROM request_params WHERE request_id = ?`, r.ID); err != nil {
		return fmt.Errorf("update request: clear params: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM request_headers WHERE request_id = ?`, r.ID); err != nil {
		return fmt.Errorf("update request: clear headers: %w", err)
	}
	if _, err := tx.Exec(`DELETE FROM request_form_fields WHERE request_id = ?`, r.ID); err != nil {
		return fmt.Errorf("update request: clear form fields: %w", err)
	}
	if err := insertParams(tx, r.ID, r.Params); err != nil {
		return err
	}
	if err := insertHeaders(tx, r.ID, r.Headers); err != nil {
		return err
	}
	if err := insertFormFields(tx, r.ID, r.Body.Form); err != nil {
		return err
	}

	return tx.Commit()
}

// DeleteRequest removes a request and (via foreign keys) its children.
func (s *Storage) DeleteRequest(id int64) error {
	res, err := s.db.Exec(`DELETE FROM requests WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete request: %w", err)
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return fmt.Errorf("delete request: request %d not found", id)
	}
	return nil
}

// GetRequest loads one request with its params, headers and body.
func (s *Storage) GetRequest(id int64) (model.Request, error) {
	var r model.Request
	if err := s.scanRequestRow(
		s.db.QueryRow(`SELECT id, name, method, url, folder_id, body_type, body_raw, body_content_type, pre_request_script, post_response_script, created_at, updated_at FROM requests WHERE id = ?`, id),
		&r,
	); err != nil {
		if err == sql.ErrNoRows {
			return r, fmt.Errorf("request %d not found", id)
		}
		return r, err
	}
	if err := s.loadChildren(&r); err != nil {
		return r, err
	}
	return r, nil
}

// ListRequests loads all requests (newest first) with their children.
func (s *Storage) ListRequests() ([]model.Request, error) {
	rows, err := s.db.Query(
		`SELECT id, name, method, url, folder_id, body_type, body_raw, body_content_type, pre_request_script, post_response_script, created_at, updated_at
		 FROM requests ORDER BY updated_at DESC, id DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list requests: %w", err)
	}
	defer rows.Close()

	requests := make([]model.Request, 0)
	for rows.Next() {
		var r model.Request
		if err := s.scanRequestRow(rows, &r); err != nil {
			return nil, err
		}
		requests = append(requests, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list requests: iterate: %w", err)
	}

	for i := range requests {
		if err := s.loadChildren(&requests[i]); err != nil {
			return nil, err
		}
	}
	return requests, nil
}

// scanRequestRow scans a request row (without children) into r.
func (s *Storage) scanRequestRow(row scanner, r *model.Request) error {
	var folderID sql.NullInt64
	err := row.Scan(
		&r.ID, &r.Name, &r.Method, &r.URL, &folderID,
		&r.Body.Type, &r.Body.Raw, &r.Body.ContentType,
		&r.PreRequestScript, &r.PostResponseScript,
		&r.CreatedAt, &r.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("scan request: %w", err)
	}
	if folderID.Valid {
		r.FolderID = folderID.Int64
	}
	return nil
}

// scanner abstracts *sql.Row and *sql.Rows for scanRequestRow.
type scanner interface {
	Scan(dest ...any) error
}

func (s *Storage) loadChildren(r *model.Request) error {
	params, err := s.loadParams(r.ID)
	if err != nil {
		return err
	}
	headers, err := s.loadHeaders(r.ID)
	if err != nil {
		return err
	}
	form, err := s.loadFormFields(r.ID)
	if err != nil {
		return err
	}
	r.Params = params
	r.Headers = headers
	r.Body.Form = form
	return nil
}

func (s *Storage) loadParams(requestID int64) ([]model.QueryParam, error) {
	rows, err := s.db.Query(
		`SELECT "key", value, enabled FROM request_params WHERE request_id = ? ORDER BY position ASC, id ASC`,
		requestID,
	)
	if err != nil {
		return nil, fmt.Errorf("load params: %w", err)
	}
	defer rows.Close()

	params := make([]model.QueryParam, 0)
	for rows.Next() {
		var p model.QueryParam
		var enabled int
		if err := rows.Scan(&p.Key, &p.Value, &enabled); err != nil {
			return nil, fmt.Errorf("load params: scan: %w", err)
		}
		p.Enabled = enabled != 0
		params = append(params, p)
	}
	return params, rows.Err()
}

func (s *Storage) loadHeaders(requestID int64) ([]model.Header, error) {
	rows, err := s.db.Query(
		`SELECT "key", value, enabled FROM request_headers WHERE request_id = ? ORDER BY position ASC, id ASC`,
		requestID,
	)
	if err != nil {
		return nil, fmt.Errorf("load headers: %w", err)
	}
	defer rows.Close()

	headers := make([]model.Header, 0)
	for rows.Next() {
		var h model.Header
		var enabled int
		if err := rows.Scan(&h.Key, &h.Value, &enabled); err != nil {
			return nil, fmt.Errorf("load headers: scan: %w", err)
		}
		h.Enabled = enabled != 0
		headers = append(headers, h)
	}
	return headers, rows.Err()
}

func (s *Storage) loadFormFields(requestID int64) ([]model.FormField, error) {
	rows, err := s.db.Query(
		`SELECT "key", value, enabled FROM request_form_fields WHERE request_id = ? ORDER BY position ASC, id ASC`,
		requestID,
	)
	if err != nil {
		return nil, fmt.Errorf("load form fields: %w", err)
	}
	defer rows.Close()

	fields := make([]model.FormField, 0)
	for rows.Next() {
		var f model.FormField
		var enabled int
		if err := rows.Scan(&f.Key, &f.Value, &enabled); err != nil {
			return nil, fmt.Errorf("load form fields: scan: %w", err)
		}
		f.Enabled = enabled != 0
		fields = append(fields, f)
	}
	return fields, rows.Err()
}

func insertParams(tx *sql.Tx, requestID int64, params []model.QueryParam) error {
	for i, p := range params {
		enabled := 0
		if p.Enabled {
			enabled = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO request_params (request_id, "key", value, enabled, position) VALUES (?, ?, ?, ?, ?)`,
			requestID, p.Key, p.Value, enabled, i,
		); err != nil {
			return fmt.Errorf("insert param: %w", err)
		}
	}
	return nil
}

func insertHeaders(tx *sql.Tx, requestID int64, headers []model.Header) error {
	for i, h := range headers {
		enabled := 0
		if h.Enabled {
			enabled = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO request_headers (request_id, "key", value, enabled, position) VALUES (?, ?, ?, ?, ?)`,
			requestID, h.Key, h.Value, enabled, i,
		); err != nil {
			return fmt.Errorf("insert header: %w", err)
		}
	}
	return nil
}

func insertFormFields(tx *sql.Tx, requestID int64, fields []model.FormField) error {
	for i, f := range fields {
		enabled := 0
		if f.Enabled {
			enabled = 1
		}
		if _, err := tx.Exec(
			`INSERT INTO request_form_fields (request_id, "key", value, enabled, position) VALUES (?, ?, ?, ?, ?)`,
			requestID, f.Key, f.Value, enabled, i,
		); err != nil {
			return fmt.Errorf("insert form field: %w", err)
		}
	}
	return nil
}

func normalizeBodyType(t string) string {
	if t == "" {
		return defaultBodyType
	}
	return t
}
