package model

// ExportData is the on-disk config format for collections, their requests,
// and the environment variables.
type ExportData struct {
	Version   int               `json:"version"`
	Folders   []ExportFolder    `json:"folders"`
	Variables map[string]string `json:"variables"`
}

// ExportFolder is a collection or nested folder with its child folders and
// requests. IDs are intentionally omitted; importing reassigns local IDs.
type ExportFolder struct {
	Name               string          `json:"name"`
	PreRequestScript   string          `json:"pre_request_script,omitempty"`
	PostResponseScript string          `json:"post_response_script,omitempty"`
	Folders            []ExportFolder  `json:"folders,omitempty"`
	Requests           []ExportRequest `json:"requests,omitempty"`
}

// ExportRequest is a request draft without local IDs/timestamps.
type ExportRequest struct {
	Name               string       `json:"name"`
	Method             string       `json:"method"`
	URL                string       `json:"url"`
	Params             []QueryParam `json:"params"`
	Headers            []Header     `json:"headers"`
	Body               Body         `json:"body"`
	PreRequestScript   string       `json:"pre_request_script"`
	PostResponseScript string       `json:"post_response_script"`
}
