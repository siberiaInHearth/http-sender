package engine

import (
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"http-sender/internal/model"
)

func readAll(t *testing.T, r io.Reader) string {
	t.Helper()
	if r == nil {
		return ""
	}
	b, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(b)
}

func TestSubstituteBody(t *testing.T) {
	vars := map[string]string{"stb_type": "STB"}
	cfg := model.RequestConfig{
		Method: "POST",
		URL:    "https://example.com",
		Body: model.Body{
			Type:        model.BodyRaw,
			Raw:         `{"dev_type":"{{stb_type}}"}`,
			ContentType: "application/json",
			Form:        []model.FormField{{Key: "k", Value: "{{stb_type}}", Enabled: true}},
		},
	}
	got := Substitute(cfg, vars)
	if got.Body.Raw != `{"dev_type":"STB"}` {
		t.Fatalf("raw = %q", got.Body.Raw)
	}
	if got.Body.Form[0].Value != "STB" {
		t.Fatalf("form value = %q", got.Body.Form[0].Value)
	}
}

func TestBuildBodyNone(t *testing.T) {
	for _, typ := range []string{"", model.BodyNone} {
		r, ct, err := buildBody(model.Body{Type: typ})
		if err != nil {
			t.Fatalf("type %q: %v", typ, err)
		}
		if r != nil || ct != "" {
			t.Fatalf("type %q: want nil reader and empty content type, got reader=%v ct=%q", typ, r != nil, ct)
		}
	}
}

func TestBuildBodyRaw(t *testing.T) {
	r, ct, err := buildBody(model.Body{Type: model.BodyRaw, Raw: `{"a":1}`, ContentType: "application/json"})
	if err != nil {
		t.Fatal(err)
	}
	if ct != "application/json" {
		t.Fatalf("content type = %q", ct)
	}
	if readAll(t, r) != `{"a":1}` {
		t.Fatalf("body = %q", readAll(t, r))
	}
}

func TestBuildBodyRawEmpty(t *testing.T) {
	r, ct, err := buildBody(model.Body{Type: model.BodyRaw, Raw: ""})
	if err != nil {
		t.Fatal(err)
	}
	if r != nil || ct != "" {
		t.Fatalf("empty raw body should send nothing, got reader=%v ct=%q", r != nil, ct)
	}
}

func TestBuildBodyURLEncoded(t *testing.T) {
	r, ct, err := buildBody(model.Body{
		Type: model.BodyURLEncoded,
		Form: []model.FormField{
			{Key: "b", Value: "2", Enabled: true},
			{Key: "a", Value: "1", Enabled: true},
			{Key: "off", Value: "x", Enabled: false},
			{Key: "", Value: "skip", Enabled: true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if ct != "application/x-www-form-urlencoded" {
		t.Fatalf("content type = %q", ct)
	}
	if got := readAll(t, r); got != "a=1&b=2" {
		t.Fatalf("encoded = %q, want a=1&b=2", got)
	}
}

func TestBuildBodyFormData(t *testing.T) {
	r, ct, err := buildBody(model.Body{
		Type: model.BodyFormData,
		Form: []model.FormField{
			{Key: "field", Value: "hello world", Enabled: true},
			{Key: "skip", Value: "x", Enabled: false},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(ct, "multipart/form-data; boundary=") {
		t.Fatalf("content type = %q", ct)
	}
	boundary := strings.TrimPrefix(ct, "multipart/form-data; boundary=")
	mr := multipart.NewReader(r, boundary)
	form, err := mr.ReadForm(1 << 20)
	if err != nil {
		t.Fatalf("parse multipart: %v", err)
	}
	if len(form.Value["field"]) != 1 || form.Value["field"][0] != "hello world" {
		t.Fatalf("fields = %+v", form.Value)
	}
	if len(form.Value["skip"]) != 0 {
		t.Fatalf("disabled field should be omitted: %+v", form.Value)
	}
}

func TestBuildBodyUnsupported(t *testing.T) {
	if _, _, err := buildBody(model.Body{Type: "bogus"}); err == nil {
		t.Fatal("expected error for unsupported body type")
	}
}

func TestSendURLEncodedBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(r.PostFormValue("a") + "|" + r.Header.Get("Content-Type")))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "POST",
		URL:    srv.URL,
		Body: model.Body{
			Type: model.BodyURLEncoded,
			Form: []model.FormField{{Key: "a", Value: "1", Enabled: true}},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(resp.Body, "1|application/x-www-form-urlencoded") {
		t.Fatalf("server saw body %q", resp.Body)
	}
}

func TestSendFormDataBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			w.Write([]byte("parse error: " + err.Error()))
			return
		}
		w.Write([]byte(r.FormValue("field")))
	}))
	defer srv.Close()

	cfg := model.RequestConfig{
		Method: "POST",
		URL:    srv.URL,
		Body: model.Body{
			Type: model.BodyFormData,
			Form: []model.FormField{{Key: "field", Value: "value", Enabled: true}},
		},
	}
	resp, err := do(t, defaultEngine(), cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Body != "value" {
		t.Fatalf("server saw form value %q", resp.Body)
	}
}
