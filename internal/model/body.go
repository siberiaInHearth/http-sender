package model

// Body types.
const (
	BodyNone       = "none"
	BodyRaw        = "raw"
	BodyFormData   = "form"
	BodyURLEncoded = "urlencoded"
)

// FormField is a single form-data or x-www-form-urlencoded field.
type FormField struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// Body describes the request body. Type is one of BodyNone, BodyRaw,
// BodyFormData or BodyURLEncoded.
type Body struct {
	Type        string      `json:"type"`
	Raw         string      `json:"raw"`
	ContentType string      `json:"content_type"`
	Form        []FormField `json:"form"`
}
