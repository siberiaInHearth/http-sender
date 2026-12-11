package web

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"http-sender/internal/engine"
	"http-sender/internal/service"
	"http-sender/internal/storage"
)

func newTestHandler(t *testing.T, allowPrivate bool, frontendDir string) http.Handler {
	t.Helper()
	store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	eng := engine.New(engine.Options{AllowPrivate: allowPrivate})
	svc := service.New(eng, store)
	return New(svc, frontendDir).Handler()
}

func doJSON(t *testing.T, h http.Handler, method, path string, body any) (*http.Response, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result(), rec.Body.Bytes()
}

func TestHealth(t *testing.T) {
	h := newTestHandler(t, false, "")
	resp, _ := doJSON(t, h, "GET", "/api/health", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestRequestCRUD(t *testing.T) {
	h := newTestHandler(t, false, "")

	// Create
	createBody := map[string]any{
		"name":   "Test",
		"method": "GET",
		"url":    "https://example.com",
		"params": []map[string]any{{"key": "page", "value": "1", "enabled": true}},
		"headers": []map[string]any{
			{"key": "Accept", "value": "application/json", "enabled": true},
		},
	}
	resp, raw := doJSON(t, h, "POST", "/api/requests", createBody)
	if resp.StatusCode != 201 {
		t.Fatalf("create status = %d: %s", resp.StatusCode, raw)
	}
	var created struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(raw, &created); err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 {
		t.Fatal("no id returned")
	}

	// Get
	resp, raw = doJSON(t, h, "GET", "/api/requests", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("list len = %d", len(list))
	}

	// Update
	updateBody := createBody
	updateBody["name"] = "Updated"
	updateBody["id"] = created.ID
	resp, raw = doJSON(t, h, "PUT", "/api/requests/1", updateBody)
	if resp.StatusCode != 204 {
		t.Fatalf("update status = %d: %s", resp.StatusCode, raw)
	}

	// Delete
	resp, _ = doJSON(t, h, "DELETE", "/api/requests/1", nil)
	if resp.StatusCode != 204 {
		t.Fatalf("delete status = %d", resp.StatusCode)
	}

	// Delete again should 404
	resp, _ = doJSON(t, h, "DELETE", "/api/requests/1", nil)
	if resp.StatusCode != 404 {
		t.Fatalf("second delete status = %d, want 404", resp.StatusCode)
	}
}

func TestSettings(t *testing.T) {
	h := newTestHandler(t, false, "")
	resp, raw := doJSON(t, h, "PUT", "/api/settings", map[string]string{"theme": "dark"})
	if resp.StatusCode != 204 {
		t.Fatalf("set status = %d: %s", resp.StatusCode, raw)
	}
	resp, raw = doJSON(t, h, "GET", "/api/settings", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("get status = %d", resp.StatusCode)
	}
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["theme"] != "dark" {
		t.Fatalf("theme = %q", got["theme"])
	}
}

func TestSendBlockedBySSRF(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("secret"))
	}))
	defer target.Close()

	h := newTestHandler(t, false, "")
	resp, raw := doJSON(t, h, "POST", "/api/send", map[string]any{
		"method": "GET", "url": target.URL, "params": []any{}, "headers": []any{},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d: %s", resp.StatusCode, raw)
	}
	var result map[string]any
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	errMsg, _ := result["error"].(string)
	if !strings.Contains(errMsg, "blocked address") {
		t.Fatalf("expected blocked address error, got %q", errMsg)
	}
}

func TestSendSuccess(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"ok":true}`))
	}))
	defer target.Close()

	// A permissive policy is used here purely to exercise the happy path of
	// the HTTP API; the strict policy is covered by TestSendBlockedBySSRF.
	h := newTestHandler(t, true, "")
	resp, raw := doJSON(t, h, "POST", "/api/send", map[string]any{
		"method": "GET", "url": target.URL, "params": []any{}, "headers": []any{},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d: %s", resp.StatusCode, raw)
	}
	var result struct {
		StatusCode int    `json:"status_code"`
		Body       string `json:"body"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if result.StatusCode != 200 || result.Body != `{"ok":true}` {
		t.Fatalf("unexpected result: %+v", result)
	}
}

func TestVariables(t *testing.T) {
	h := newTestHandler(t, false, "")
	resp, raw := doJSON(t, h, "PUT", "/api/variables", map[string]string{"domain": "https://x"})
	if resp.StatusCode != 204 {
		t.Fatalf("set status = %d: %s", resp.StatusCode, raw)
	}
	resp, raw = doJSON(t, h, "GET", "/api/variables", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("get status = %d", resp.StatusCode)
	}
	var got map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got["domain"] != "https://x" {
		t.Fatalf("domain = %q", got["domain"])
	}
}

func TestSendSubstitutesVariables(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Header.Get("X-Token")))
	}))
	defer target.Close()

	h := newTestHandler(t, true, "")
	resp, raw := doJSON(t, h, "PUT", "/api/variables", map[string]string{
		"base":  target.URL,
		"token": "secret",
	})
	if resp.StatusCode != 204 {
		t.Fatalf("set variables status = %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, h, "POST", "/api/send", map[string]any{
		"method": "GET",
		"url":    "{{base}}/x",
		"params": []map[string]any{},
		"headers": []map[string]any{
			{"key": "X-Token", "value": "{{token}}", "enabled": true},
		},
	})
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d: %s", resp.StatusCode, raw)
	}
	var result struct {
		Body string `json:"body"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if result.Body != "secret" {
		t.Fatalf("body = %q, want secret (variable substitution failed)", result.Body)
	}
}

func TestImportReplace(t *testing.T) {
	h := newTestHandler(t, false, "")

	// Seed existing data that the replace import should wipe out.
	resp, raw := doJSON(t, h, "POST", "/api/requests", map[string]any{
		"name": "Old", "method": "GET", "url": "https://old.example.com",
	})
	if resp.StatusCode != 201 {
		t.Fatalf("seed status = %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, h, "POST", "/api/import", map[string]any{
		"version": 1,
		"folders": []map[string]any{
			{"name": "New", "requests": []map[string]any{
				{"name": "New req", "method": "POST", "url": "https://new.example.com"},
			}},
		},
		"variables": map[string]string{"k": "v"},
		"replace":   true,
	})
	if resp.StatusCode != 204 {
		t.Fatalf("import status = %d: %s", resp.StatusCode, raw)
	}

	resp, raw = doJSON(t, h, "GET", "/api/requests", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("list status = %d", resp.StatusCode)
	}
	var list []map[string]any
	if err := json.Unmarshal(raw, &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0]["name"] != "New req" {
		t.Fatalf("requests after replace = %+v", list)
	}

	resp, raw = doJSON(t, h, "GET", "/api/variables", nil)
	if resp.StatusCode != 200 {
		t.Fatalf("variables status = %d", resp.StatusCode)
	}
	var vars map[string]string
	if err := json.Unmarshal(raw, &vars); err != nil {
		t.Fatal(err)
	}
	if len(vars) != 1 || vars["k"] != "v" {
		t.Fatalf("variables after replace = %+v", vars)
	}
}

func TestStaticSPAFallback(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("SPA"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("console.log(1)"), 0o644); err != nil {
		t.Fatal(err)
	}
	h := newTestHandler(t, false, dir)

	// Root serves index.html
	resp, body := doJSON(t, h, "GET", "/", nil)
	if resp.StatusCode != 200 || string(body) != "SPA" {
		t.Fatalf("root: %d %q", resp.StatusCode, body)
	}
	// A real asset is served directly
	resp, body = doJSON(t, h, "GET", "/app.js", nil)
	if resp.StatusCode != 200 || string(body) != "console.log(1)" {
		t.Fatalf("asset: %d %q", resp.StatusCode, body)
	}
	// A deep client route falls back to index.html
	resp, body = doJSON(t, h, "GET", "/some/deep/route", nil)
	if resp.StatusCode != 200 || string(body) != "SPA" {
		t.Fatalf("fallback: %d %q", resp.StatusCode, body)
	}
}
