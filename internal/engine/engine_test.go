package engine

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"http-sender/internal/model"
)

func testEngine(t *testing.T, opts Options) *Engine {
	t.Helper()
	return New(opts)
}

func defaultEngine() *Engine {
	return New(Options{AllowPrivate: true})
}

func do(t *testing.T, e *Engine, cfg model.RequestConfig) (*model.Response, error) {
	t.Helper()
	return e.Send(context.Background(), cfg)
}

func TestGetRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"ok":true}`))
	}))
	defer srv.Close()

	resp, err := do(t, defaultEngine(), model.RequestConfig{Method: "GET", URL: srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d, want 200", resp.StatusCode)
	}
	if resp.Body != `{"ok":true}` {
		t.Fatalf("body = %q", resp.Body)
	}
	if resp.Headers == nil || len(resp.Headers) == 0 {
		t.Fatal("expected headers to be captured")
	}
}

func TestPostPutPatchDeleteMethods(t *testing.T) {
	methods := []string{"POST", "PUT", "PATCH", "DELETE"}
	for _, method := range methods {
		method := method
		t.Run(method, func(t *testing.T) {
			var got string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Method
				w.WriteHeader(204)
			}))
			defer srv.Close()

			resp, err := do(t, defaultEngine(), model.RequestConfig{Method: method, URL: srv.URL})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if resp.StatusCode != 204 {
				t.Fatalf("status = %d", resp.StatusCode)
			}
			if got != method {
				t.Fatalf("server saw method %q, want %q", got, method)
			}
		})
	}
}

func TestHeadRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Custom", "yes")
		w.Write([]byte("ignored for HEAD"))
	}))
	defer srv.Close()

	resp, err := do(t, defaultEngine(), model.RequestConfig{Method: "HEAD", URL: srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
	if resp.Body != "" {
		t.Fatalf("HEAD body should be empty, got %q", resp.Body)
	}
}

func TestOptionsRequest(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Allow", "GET, POST, OPTIONS")
		w.WriteHeader(200)
	}))
	defer srv.Close()

	resp, err := do(t, defaultEngine(), model.RequestConfig{Method: "OPTIONS", URL: srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("status = %d", resp.StatusCode)
	}
}

func TestQueryParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.URL.RawQuery))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL + "/search",
		Params: []model.QueryParam{
			{Key: "page", Value: "1", Enabled: true},
			{Key: "q", Value: "hello world", Enabled: true},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	q := resp.Body
	if !strings.Contains(q, "page=1") {
		t.Fatalf("missing page param: %q", q)
	}
	if !strings.Contains(q, "q=hello+world") {
		t.Fatalf("missing encoded q param: %q", q)
	}
}

func TestRepeatedQueryParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.URL.Query()["tag"]
		w.Write([]byte(strings.Join(values, ",")))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL,
		Params: []model.QueryParam{
			{Key: "tag", Value: "a", Enabled: true},
			{Key: "tag", Value: "b", Enabled: true},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "a,b" {
		t.Fatalf("repeated params = %q, want a,b", resp.Body)
	}
}

func TestDisabledQueryParams(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.URL.RawQuery))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL,
		Params: []model.QueryParam{
			{Key: "on", Value: "1", Enabled: true},
			{Key: "off", Value: "1", Enabled: false},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if strings.Contains(resp.Body, "off") {
		t.Fatalf("disabled param should not be sent: %q", resp.Body)
	}
	if !strings.Contains(resp.Body, "on=1") {
		t.Fatalf("enabled param missing: %q", resp.Body)
	}
}

func TestURLEncodingNotDoubleEncoded(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.URL.Query().Get("q")))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL,
		Params: []model.QueryParam{{Key: "q", Value: "a&b=c d", Enabled: true}},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// The value is encoded exactly once and decoded by the server to the original.
	if resp.Body != "a&b=c d" {
		t.Fatalf("value = %q, want %q (double encoding suspected)", resp.Body, "a&b=c d")
	}
}

func TestHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.Header.Get("X-API-Key")))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL,
		Headers: []model.Header{
			{Key: "X-API-Key", Value: "secret", Enabled: true},
			{Key: "X-Content-Type", Value: "application/json", Enabled: true},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "secret" {
		t.Fatalf("header value = %q", resp.Body)
	}
}

func TestRepeatedHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values := r.Header.Values("X-Multi")
		w.Write([]byte(strings.Join(values, ",")))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL,
		Headers: []model.Header{
			{Key: "X-Multi", Value: "one", Enabled: true},
			{Key: "X-Multi", Value: "two", Enabled: true},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "one,two" {
		t.Fatalf("repeated headers = %q, want one,two", resp.Body)
	}
}

func TestDisabledHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Off") != "" {
			w.Write([]byte("leaked"))
			return
		}
		w.Write([]byte("clean"))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL,
		Headers: []model.Header{
			{Key: "X-On", Value: "1", Enabled: true},
			{Key: "X-Off", Value: "1", Enabled: false},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "clean" {
		t.Fatalf("disabled header leaked: %q", resp.Body)
	}
}

func TestHTTPErrorStatuses(t *testing.T) {
	for _, code := range []int{404, 500} {
		code := code
		t.Run(http.StatusText(code), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(code)
				w.Write([]byte("body"))
			}))
			defer srv.Close()

			resp, err := do(t, defaultEngine(), model.RequestConfig{Method: "GET", URL: srv.URL})
			if err != nil {
				t.Fatalf("HTTP %d must be a normal response, got error: %v", code, err)
			}
			if resp.StatusCode != code {
				t.Fatalf("status = %d, want %d", resp.StatusCode, code)
			}
		})
	}
}

func TestDNSError(t *testing.T) {
	e := testEngine(t, Options{AllowPrivate: true, Timeout: 5 * time.Second})
	_, err := do(t, e, model.RequestConfig{Method: "GET", URL: "http://nonexistent.invalid/"})
	if err == nil {
		t.Fatal("expected a DNS error, got nil")
	}
	if !strings.Contains(err.Error(), "DNS error") {
		t.Fatalf("expected DNS error, got: %v", err)
	}
}

func TestConnectionRefused(t *testing.T) {
	// Reserve a port, then release it so connections to it are refused.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()

	_, err = do(t, defaultEngine(), model.RequestConfig{Method: "GET", URL: "http://" + addr + "/"})
	if err == nil {
		t.Fatal("expected a connection error, got nil")
	}
}

func TestTimeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	e := testEngine(t, Options{AllowPrivate: true, Timeout: 100 * time.Millisecond})
	_, err := do(t, e, model.RequestConfig{Method: "GET", URL: srv.URL})
	if err == nil {
		t.Fatal("expected a timeout error")
	}
	if !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout, got: %v", err)
	}
}

func TestCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	e := testEngine(t, Options{AllowPrivate: true, Timeout: 5 * time.Second})

	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()

	_, err := e.Send(ctx, model.RequestConfig{Method: "GET", URL: srv.URL})
	if err == nil {
		t.Fatal("expected a cancellation error")
	}
	if !strings.Contains(err.Error(), "cancelled") {
		t.Fatalf("expected cancellation, got: %v", err)
	}
}

func TestLargeResponseTruncated(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(bytesOf(1000))
	}))
	defer srv.Close()

	e := testEngine(t, Options{AllowPrivate: true, MaxResponseBytes: 100})
	resp, err := do(t, e, model.RequestConfig{Method: "GET", URL: srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !resp.Truncated {
		t.Fatal("expected truncated flag")
	}
	if resp.SizeBytes != 100 {
		t.Fatalf("size = %d, want 100", resp.SizeBytes)
	}
	if len(resp.Body) != 100 {
		t.Fatalf("body length = %d, want 100", len(resp.Body))
	}
}

func TestInvalidJSONBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte("{not valid json"))
	}))
	defer srv.Close()

	resp, err := do(t, defaultEngine(), model.RequestConfig{Method: "GET", URL: srv.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "{not valid json" {
		t.Fatalf("body = %q", resp.Body)
	}
}

func TestRedirectFollowedAndValidated(t *testing.T) {
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("final"))
	}))
	defer target.Close()

	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redirect.Close()

	resp, err := do(t, defaultEngine(), model.RequestConfig{Method: "GET", URL: redirect.URL})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "final" {
		t.Fatalf("body = %q, want final", resp.Body)
	}
	if resp.StatusCode != 200 {
		t.Fatalf("final status = %d", resp.StatusCode)
	}
}

func TestUnsupportedMethod(t *testing.T) {
	_, err := do(t, defaultEngine(), model.RequestConfig{Method: "FOO", URL: "http://example.com"})
	if err == nil || !strings.Contains(err.Error(), "unsupported HTTP method") {
		t.Fatalf("expected unsupported method error, got: %v", err)
	}
}

func TestUnsupportedScheme(t *testing.T) {
	_, err := do(t, defaultEngine(), model.RequestConfig{Method: "GET", URL: "file:///etc/passwd"})
	if err == nil || !strings.Contains(err.Error(), "scheme") {
		t.Fatalf("expected scheme error, got: %v", err)
	}
}

func TestSSRFBlocksLoopbackAndPrivate(t *testing.T) {
	// The engine with AllowPrivate=false must refuse loopback addresses even
	// though a real server is listening there.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("should not reach"))
	}))
	defer srv.Close()

	e := testEngine(t, Options{AllowPrivate: false})
	_, err := do(t, e, model.RequestConfig{Method: "GET", URL: srv.URL})
	if err == nil {
		t.Fatal("expected blocked address error")
	}
	if !strings.Contains(err.Error(), "blocked address") {
		t.Fatalf("expected blocked address, got: %v", err)
	}
}

func TestSubstituteVariables(t *testing.T) {
	vars := map[string]string{
		"domain": "https://api.example.com",
		"token":  "abc123",
	}
	cfg := model.RequestConfig{
		Method: "GET",
		URL:    "{{domain}}/v1/users?from={{token}}",
		Params: []model.QueryParam{{Key: "q", Value: "{{token}}", Enabled: true}},
		Headers: []model.Header{{Key: "Authorization", Value: "Bearer {{token}}", Enabled: true}},
	}
	got := Substitute(cfg, vars)
	if got.URL != "https://api.example.com/v1/users?from=abc123" {
		t.Fatalf("url = %q", got.URL)
	}
	if got.Headers[0].Value != "Bearer abc123" {
		t.Fatalf("header = %q", got.Headers[0].Value)
	}
	if got.Params[0].Value != "abc123" {
		t.Fatalf("param = %q", got.Params[0].Value)
	}
}

func TestSubstituteTrimsNameAndLeavesUnknown(t *testing.T) {
	got := Substitute(
		model.RequestConfig{Method: "GET", URL: "{{ domain }}/{{missing}}"},
		map[string]string{"domain": "https://x"},
	)
	// Whitespace around the name is tolerated; unknown names stay literal.
	if got.URL != "https://x/{{missing}}" {
		t.Fatalf("url = %q", got.URL)
	}
}

func TestSubstituteEmptyVarsIsNoop(t *testing.T) {
	cfg := model.RequestConfig{Method: "GET", URL: "{{a}}"}
	got := Substitute(cfg, nil)
	if got.URL != "{{a}}" {
		t.Fatalf("url = %q", got.URL)
	}
}

func bytesOf(n int) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = 'x'
	}
	return b
}
