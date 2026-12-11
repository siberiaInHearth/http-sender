package model

import (
	"strings"
)

// AllowedMethods are the HTTP methods supported by the request builder.
var AllowedMethods = []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"}

// QueryParam is a single query parameter with an enable flag. Disabled
// parameters are not sent.
type QueryParam struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// Header is a single request header with an enable flag. Disabled headers are
// not sent.
type Header struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// RequestConfig is the input to the HTTP engine: everything needed to build
// and send one request. It is deliberately independent of persistence so both
// desktop and web modes construct it identically.
type RequestConfig struct {
	Method             string       `json:"method"`
	URL                string       `json:"url"`
	Params             []QueryParam `json:"params"`
	Headers            []Header     `json:"headers"`
	Body               Body         `json:"body"`
	FolderID           int64        `json:"folder_id"`
	PreRequestScript   string       `json:"pre_request_script"`
	PostResponseScript string       `json:"post_response_script"`
}

// Request is a persisted request: a RequestConfig plus identity and
// timestamps. Params, Headers and form fields are stored relationally, not as
// JSON.
type Request struct {
	ID                 int64        `json:"id"`
	Name               string       `json:"name"`
	Method             string       `json:"method"`
	URL                string       `json:"url"`
	Params             []QueryParam `json:"params"`
	Headers            []Header     `json:"headers"`
	Body               Body         `json:"body"`
	PreRequestScript   string       `json:"pre_request_script"`
	PostResponseScript string       `json:"post_response_script"`
	FolderID           int64        `json:"folder_id"`
	CreatedAt          string       `json:"created_at"`
	UpdatedAt          string       `json:"updated_at"`
}

// Config returns the RequestConfig needed to send this request.
func (r Request) Config() RequestConfig {
	return RequestConfig{
		Method:             r.Method,
		URL:                r.URL,
		Params:             r.Params,
		Headers:            r.Headers,
		Body:               r.Body,
		PreRequestScript:   r.PreRequestScript,
		PostResponseScript: r.PostResponseScript,
	}
}

// NormalizeMethod uppercases and validates the method, returning the empty
// string when the method is not supported.
func NormalizeMethod(method string) string {
	m := strings.ToUpper(strings.TrimSpace(method))
	for _, allowed := range AllowedMethods {
		if m == allowed {
			return m
		}
	}
	return ""
}
