package storage

import (
	"database/sql"
	"fmt"

	"http-sender/internal/model"
)

// CreateFolder persists a new collection (parentID 0) or nested folder.
func (s *Storage) CreateFolder(name string, parentID int64) (model.Folder, error) {
	now := nowUTC()
	res, err := s.db.Exec(
		`INSERT INTO folders (name, parent_id, pre_request_script, post_response_script, created_at, updated_at) VALUES (?, ?, '', '', ?, ?)`,
		name, nullableID(parentID), now, now,
	)
	if err != nil {
		return model.Folder{}, fmt.Errorf("create folder: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return model.Folder{}, fmt.Errorf("create folder: last insert id: %w", err)
	}
	return model.Folder{ID: id, Name: name, ParentID: parentID, CreatedAt: now, UpdatedAt: now}, nil
}

// UpdateFolder replaces a folder's name and scripts.
func (s *Storage) UpdateFolder(f model.Folder) error {
	res, err := s.db.Exec(
		`UPDATE folders SET name = ?, pre_request_script = ?, post_response_script = ?, updated_at = ? WHERE id = ?`,
		f.Name, f.PreRequestScript, f.PostResponseScript, nowUTC(), f.ID,
	)
	if err != nil {
		return fmt.Errorf("update folder: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return fmt.Errorf("folder %d not found", f.ID)
	}
	return nil
}

// DeleteFolder removes a folder and, via foreign keys, its sub-folders,
// requests and their children.
func (s *Storage) DeleteFolder(id int64) error {
	res, err := s.db.Exec(`DELETE FROM folders WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete folder: %w", err)
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return fmt.Errorf("folder %d not found", id)
	}
	return nil
}

// ListFolders returns all folders as a flat list.
func (s *Storage) ListFolders() ([]model.Folder, error) {
	rows, err := s.db.Query(
		`SELECT id, name, parent_id, pre_request_script, post_response_script, created_at, updated_at FROM folders ORDER BY name COLLATE NOCASE ASC, id ASC`,
	)
	if err != nil {
		return nil, fmt.Errorf("list folders: %w", err)
	}
	defer rows.Close()

	out := make([]model.Folder, 0)
	for rows.Next() {
		var f model.Folder
		if err := scanFolder(rows, &f); err != nil {
			return nil, fmt.Errorf("list folders: scan: %w", err)
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// GetFolder loads a single folder by ID.
func (s *Storage) GetFolder(id int64) (model.Folder, error) {
	var f model.Folder
	err := scanFolder(
		s.db.QueryRow(`SELECT id, name, parent_id, pre_request_script, post_response_script, created_at, updated_at FROM folders WHERE id = ?`, id),
		&f,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return f, fmt.Errorf("folder %d not found", id)
		}
		return f, fmt.Errorf("get folder: %w", err)
	}
	return f, nil
}

// GetFolderChain returns the folder and all of its ancestors, ordered from the
// top-level collection down to the folder itself. A folderID of 0 (no folder)
// yields an empty slice.
func (s *Storage) GetFolderChain(folderID int64) ([]model.Folder, error) {
	var chain []model.Folder
	for id := folderID; id != 0; {
		f, err := s.GetFolder(id)
		if err != nil {
			return nil, err
		}
		chain = append(chain, f)
		id = f.ParentID
	}
	for i, j := 0, len(chain)-1; i < j; i, j = i+1, j-1 {
		chain[i], chain[j] = chain[j], chain[i]
	}
	return chain, nil
}

func scanFolder(row scanner, f *model.Folder) error {
	var parent sql.NullInt64
	err := row.Scan(
		&f.ID, &f.Name, &parent,
		&f.PreRequestScript, &f.PostResponseScript,
		&f.CreatedAt, &f.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if parent.Valid {
		f.ParentID = parent.Int64
	}
	return nil
}
