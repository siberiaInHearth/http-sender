package script

import (
	"context"
	"testing"
	"time"

	"http-sender/internal/model"
)

func cannedSend(resp *model.Response) Sender {
	return func(context.Context, model.RequestConfig) (*model.Response, error) {
		return resp, nil
	}
}

func TestRunPreMutatesRequestAndVars(t *testing.T) {
	r := New(Options{Send: cannedSend(&model.Response{})})
	vars := map[string]string{"token": "old"}
	req := model.RequestConfig{
		Method:  "GET",
		URL:     "https://example.com",
		Headers: []model.Header{{Key: "X-Test", Value: "a", Enabled: true}},
		Body:    model.Body{Type: model.BodyNone},
	}
	src := `
		vars.token = 'new';
		request.method = 'POST';
		request.url = 'https://changed.com';
		request.headers['Authorization'] = 'Bearer ' + vars.token;
		request.body = '{"x":1}';
	`
	if err := r.RunPre(context.Background(), src, &req, vars); err != nil {
		t.Fatalf("RunPre: %v", err)
	}
	if vars["token"] != "new" {
		t.Fatalf("vars.token = %q, want new", vars["token"])
	}
	if req.Method != "POST" {
		t.Fatalf("method = %q, want POST", req.Method)
	}
	if req.URL != "https://changed.com" {
		t.Fatalf("url = %q", req.URL)
	}
	if req.Body.Type != model.BodyRaw || req.Body.Raw != `{"x":1}` {
		t.Fatalf("body = %+v", req.Body)
	}
	found := false
	for _, h := range req.Headers {
		if h.Key == "Authorization" && h.Value == "Bearer new" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Authorization header not set: %+v", req.Headers)
	}
}

func TestRunPreLeavesUntouchedBodyAlone(t *testing.T) {
	r := New(Options{Send: cannedSend(&model.Response{})})
	req := model.RequestConfig{
		Method: "POST",
		URL:    "https://example.com",
		Body: model.Body{
			Type: model.BodyFormData,
			Form: []model.FormField{{Key: "a", Value: "b", Enabled: true}},
		},
	}
	if err := r.RunPre(context.Background(), "vars.x = 'y';", &req, map[string]string{}); err != nil {
		t.Fatalf("RunPre: %v", err)
	}
	if req.Body.Type != model.BodyFormData || len(req.Body.Form) != 1 {
		t.Fatalf("body was corrupted: %+v", req.Body)
	}
}

func TestRunPostRetryAndVars(t *testing.T) {
	var sent []model.RequestConfig
	r := New(Options{Send: func(_ context.Context, cfg model.RequestConfig) (*model.Response, error) {
		sent = append(sent, cfg)
		return &model.Response{
			StatusCode: 200,
			Body:       `{"access_token":"fresh"}`,
			Headers:    []model.HeaderKV{{Key: "Content-Type", Value: "application/json"}},
		}, nil
	}})
	vars := map[string]string{"base": "https://api"}
	resp := &model.Response{StatusCode: 401, Body: "unauthorized"}
	retry := false
	src := `
		if (response.status_code === 401) {
			var r = send({
				method: 'POST',
				url: vars.base + '/refresh',
				headers: {'Content-Type': 'application/json'},
				body: JSON.stringify({refresh_token: 'rt'})
			});
			var data = JSON.parse(r.body);
			vars.access_token = data.access_token;
			retry();
		}
	`
	if err := r.RunPost(context.Background(), src, resp, vars, &retry); err != nil {
		t.Fatalf("RunPost: %v", err)
	}
	if !retry {
		t.Fatal("expected retry")
	}
	if vars["access_token"] != "fresh" {
		t.Fatalf("access_token = %q, want fresh", vars["access_token"])
	}
	if len(sent) != 1 {
		t.Fatalf("nested sends = %d, want 1", len(sent))
	}
	if sent[0].URL != "https://api/refresh" {
		t.Fatalf("nested url = %q", sent[0].URL)
	}
	if sent[0].Body.Raw != `{"refresh_token":"rt"}` {
		t.Fatalf("nested body = %q", sent[0].Body.Raw)
	}
}

func TestScriptTimeout(t *testing.T) {
	r := New(Options{Send: cannedSend(&model.Response{}), Timeout: 50 * time.Millisecond})
	err := r.RunPre(context.Background(), "while(true) {}", &model.RequestConfig{}, map[string]string{})
	if err == nil {
		t.Fatal("expected a timeout error")
	}
}
