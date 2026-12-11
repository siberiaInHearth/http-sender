package model

// Folder is a collection (top-level, ParentID 0) or a nested folder.
type Folder struct {
	ID                 int64  `json:"id"`
	Name               string `json:"name"`
	ParentID           int64  `json:"parent_id"`
	PreRequestScript   string `json:"pre_request_script"`
	PostResponseScript string `json:"post_response_script"`
	CreatedAt          string `json:"created_at"`
	UpdatedAt          string `json:"updated_at"`
}
