package model

// HistoryEntry is a single sent request recorded for the history view.
type HistoryEntry struct {
	ID         int64  `json:"id"`
	Method     string `json:"method"`
	URL        string `json:"url"`
	Status     string `json:"status"`
	StatusCode int    `json:"status_code"`
	DurationMS int64  `json:"duration_ms"`
	CreatedAt  string `json:"created_at"`
}
