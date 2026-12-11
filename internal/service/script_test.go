package service

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"http-sender/internal/model"
)

func TestSendPostScriptRetry(t *testing.T) {
	var protectedCalls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/refresh", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"fresh-token","refresh_token":"fresh-refresh"}`))
	})
	mux.HandleFunc("/protected", func(w http.ResponseWriter, r *http.Request) {
		protectedCalls.Add(1)
		if r.Header.Get("Authorization") != "Bearer fresh-token" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte("expired"))
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := newTestService(t)
	if err := svc.SetVariable("refresh_token", "initial-refresh"); err != nil {
		t.Fatal(err)
	}

	cfg := model.RequestConfig{
		Method:  "GET",
		URL:     srv.URL + "/protected",
		Headers: []model.Header{{Key: "Authorization", Value: "Bearer {{access_token}}", Enabled: true}},
		PostResponseScript: `
			if (response.status_code === 401) {
				var r = send({
					method: 'POST',
					url: '` + srv.URL + `/refresh',
					headers: {'Content-Type': 'application/json'},
					body: JSON.stringify({refresh_token: vars.refresh_token})
				});
				var data = JSON.parse(r.body);
				vars.access_token = data.access_token;
				vars.refresh_token = data.refresh_token;
				retry();
			}
		`,
	}

	resp := svc.Send(context.Background(), cfg)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, error=%q script_error=%q", resp.StatusCode, resp.Error, resp.ScriptError)
	}
	if protectedCalls.Load() != 2 {
		t.Fatalf("protected calls = %d, want 2", protectedCalls.Load())
	}
	vars, err := svc.GetVariables()
	if err != nil {
		t.Fatal(err)
	}
	if vars["access_token"] != "fresh-token" {
		t.Fatalf("access_token = %q, want fresh-token", vars["access_token"])
	}
}

func TestSendPreScriptInjectsHeader(t *testing.T) {
	var gotAuth string
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("X-Signature")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := newTestService(t)
	cfg := model.RequestConfig{
		Method: "GET",
		URL:    srv.URL + "/",
		PreRequestScript: `
			vars.sig = 'computed-' + vars.seed;
			request.headers['X-Signature'] = vars.sig;
		`,
	}
	if err := svc.SetVariable("seed", "42"); err != nil {
		t.Fatal(err)
	}

	resp := svc.Send(context.Background(), cfg)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, error=%q script_error=%q", resp.StatusCode, resp.Error, resp.ScriptError)
	}
	if gotAuth != "computed-42" {
		t.Fatalf("X-Signature = %q, want computed-42", gotAuth)
	}
}

func TestSendPreScriptErrorSurfaces(t *testing.T) {
	svc := newTestService(t)
	cfg := model.RequestConfig{
		Method:           "GET",
		URL:              "https://example.com/",
		PreRequestScript: `throw new Error('boom');`,
	}
	resp := svc.Send(context.Background(), cfg)
	if resp.Error == "" {
		t.Fatal("expected a script error to be surfaced")
	}
}

func TestSendFolderPostScriptReauthOn200(t *testing.T) {
	var protectedCalls atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/agregator/refreshToken", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"success":true,"response":{"access_token":"Bearer fresh-token","refresh_token":"fresh-refresh","mega_dev_id":1426982}}`))
	})
	mux.HandleFunc("/protected", func(w http.ResponseWriter, r *http.Request) {
		protectedCalls.Add(1)
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer fresh-token" {
			_, _ = w.Write([]byte(`{"success":false,"response":{},"code":901,"message":"Access token is invalid","trace":{}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true}`))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := newTestService(t)
	folder, err := svc.CreateFolder("API", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdateFolder(model.Folder{
		ID:   folder.ID,
		Name: folder.Name,
		PostResponseScript: `
			let data = null;
			try { data = JSON.parse(response.body); } catch (e) {}
			const tokenInvalid = (data && data.code === 901) || response.status_code === 401;
			if (tokenInvalid && vars.refresh_token) {
				const r = send({
					method: 'POST',
					url: vars.domain + '/v1/agregator/refreshToken',
					body: JSON.stringify({ refresh_token: vars.refresh_token }),
					headers: { 'Content-Type': 'application/json' },
				});
				if (r && !r.error && r.body) {
					let d = null;
					try { d = JSON.parse(r.body); } catch (e) {}
					const payload = d && (d.response || d);
					if (payload && payload.access_token) {
						vars.access_token = String(payload.access_token).replace(/^Bearer\s+/i, '');
					}
					if (payload && payload.refresh_token) {
						vars.refresh_token = String(payload.refresh_token);
					}
				}
				if (vars.access_token) retry();
			}
		`,
	}); err != nil {
		t.Fatal(err)
	}

	if err := svc.SetVariable("access_token", "old-token"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetVariable("refresh_token", "initial-refresh"); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetVariable("domain", srv.URL); err != nil {
		t.Fatal(err)
	}

	cfg := model.RequestConfig{
		Method:   "GET",
		URL:      srv.URL + "/protected",
		FolderID: folder.ID,
		Headers:  []model.Header{{Key: "Authorization", Value: "Bearer {{access_token}}", Enabled: true}},
	}

	resp := svc.Send(context.Background(), cfg)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, error=%q script_error=%q", resp.StatusCode, resp.Error, resp.ScriptError)
	}
	if protectedCalls.Load() != 2 {
		t.Fatalf("protected calls = %d, want 2", protectedCalls.Load())
	}
	vars, err := svc.GetVariables()
	if err != nil {
		t.Fatal(err)
	}
	if vars["access_token"] != "fresh-token" {
		t.Fatalf("access_token = %q, want fresh-token (Bearer prefix stripped)", vars["access_token"])
	}
	if vars["refresh_token"] != "fresh-refresh" {
		t.Fatalf("refresh_token = %q, want fresh-refresh", vars["refresh_token"])
	}
}

func TestSendFolderScriptsRunBeforeRequestScripts(t *testing.T) {
	var gotHeader string
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Order")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	srv := httptest.NewServer(mux)
	defer srv.Close()

	svc := newTestService(t)
	folder, err := svc.CreateFolder("API", 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.UpdateFolder(model.Folder{
		ID:               folder.ID,
		Name:             folder.Name,
		PreRequestScript: `vars.order = 'collection'; request.headers['X-Order'] = vars.order;`,
	}); err != nil {
		t.Fatal(err)
	}

	cfg := model.RequestConfig{
		Method:   "GET",
		URL:      srv.URL + "/",
		FolderID: folder.ID,
		PreRequestScript: `
			vars.order = vars.order + '-request';
			request.headers['X-Order'] = vars.order;
		`,
	}

	resp := svc.Send(context.Background(), cfg)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, error=%q script_error=%q", resp.StatusCode, resp.Error, resp.ScriptError)
	}
	if gotHeader != "collection-request" {
		t.Fatalf("X-Order = %q, want collection-request", gotHeader)
	}
}
