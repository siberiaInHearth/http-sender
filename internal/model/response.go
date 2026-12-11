package model

// HeaderKV is a single response header. Repeated response headers are
// preserved as separate entries so the raw header list is not lost.
type HeaderKV struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

// Response is the engine's output for a single request. Exactly one of the
// "success" fields or Error is meaningful: when a request never produced an
// HTTP response (DNS failure, connection refused, timeout, cancellation),
// Error holds the message and the rest of the fields are zero.
type Response struct {
	Status     string     `json:"status"`
	StatusCode int        `json:"status_code"`
	Proto      string     `json:"proto"`
	DurationMS int64      `json:"duration_ms"`
	SizeBytes  int64      `json:"size_bytes"`
	Truncated  bool       `json:"truncated"`
	Body       string     `json:"body"`
	BodyBase64 bool       `json:"body_base64"`
	Headers    []HeaderKV `json:"headers"`
	Error      string     `json:"error,omitempty"`
	// ScriptError reports a pre/post request script failure. It is kept separate
	// from Error (a transport failure) so a successful HTTP response with a
	// failing post-response script still renders its body in the UI.
	ScriptError string `json:"script_error,omitempty"`
}
