package storage

import (
	"path/filepath"
	"sync"
	"testing"

	"http-sender/internal/model"
)

func openTemp(t *testing.T) *Storage {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func sampleRequest() model.Request {
	return model.Request{
		Name:   "List users",
		Method: "GET",
		URL:    "https://example.com/api/users",
		Params: []model.QueryParam{
			{Key: "page", Value: "1", Enabled: true},
			{Key: "limit", Value: "20", Enabled: true},
			{Key: "hidden", Value: "x", Enabled: false},
		},
		Headers: []model.Header{
			{Key: "Accept", Value: "application/json", Enabled: true},
			{Key: "X-Off", Value: "1", Enabled: false},
		},
	}
}

func TestCreateAndGetRoundtrip(t *testing.T) {
	s := openTemp(t)

	created, err := s.CreateRequest(sampleRequest())
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == 0 {
		t.Fatal("expected assigned id")
	}
	if created.CreatedAt == "" || created.UpdatedAt == "" {
		t.Fatal("expected timestamps")
	}

	got, err := s.GetRequest(created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Name != "List users" || got.Method != "GET" || got.URL != "https://example.com/api/users" {
		t.Fatalf("scalar fields mismatch: %+v", got)
	}
	if len(got.Params) != 3 {
		t.Fatalf("params len = %d, want 3", len(got.Params))
	}
	// Order must be preserved.
	if got.Params[0].Key != "page" || got.Params[1].Key != "limit" || got.Params[2].Key != "hidden" {
		t.Fatalf("param order not preserved: %+v", got.Params)
	}
	if got.Params[2].Enabled {
		t.Fatal("disabled param should remain disabled")
	}
	if len(got.Headers) != 2 {
		t.Fatalf("headers len = %d, want 2", len(got.Headers))
	}
	if got.Headers[1].Key != "X-Off" || got.Headers[1].Enabled {
		t.Fatalf("header mismatch: %+v", got.Headers)
	}
}

func TestUpdateRequest(t *testing.T) {
	s := openTemp(t)

	created, err := s.CreateRequest(sampleRequest())
	if err != nil {
		t.Fatal(err)
	}

	created.Name = "Renamed"
	created.Method = "POST"
	created.URL = "https://example.com/other"
	created.Params = []model.QueryParam{{Key: "only", Value: "1", Enabled: true}}
	created.Headers = []model.Header{}

	if err := s.UpdateRequest(created); err != nil {
		t.Fatalf("update: %v", err)
	}

	got, err := s.GetRequest(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Renamed" || got.Method != "POST" {
		t.Fatalf("update not applied: %+v", got)
	}
	if len(got.Params) != 1 || got.Params[0].Key != "only" {
		t.Fatalf("params not replaced: %+v", got.Params)
	}
	if len(got.Headers) != 0 {
		t.Fatalf("headers not replaced: %+v", got.Headers)
	}
}

func TestUpdateMissingRequest(t *testing.T) {
	s := openTemp(t)
	err := s.UpdateRequest(model.Request{ID: 9999})
	if err == nil {
		t.Fatal("expected error updating missing request")
	}
}

func TestDeleteRequest(t *testing.T) {
	s := openTemp(t)
	created, err := s.CreateRequest(sampleRequest())
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteRequest(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetRequest(created.ID); err == nil {
		t.Fatal("expected get after delete to fail")
	}
	// Cascade: params and headers should be gone too.
	var count int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM request_params WHERE request_id = ?`, created.ID).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("orphaned params = %d", count)
	}
}

func TestListRequestsNewestFirst(t *testing.T) {
	s := openTemp(t)
	a, _ := s.CreateRequest(model.Request{Name: "A", Method: "GET", URL: "https://a"})
	b, _ := s.CreateRequest(model.Request{Name: "B", Method: "GET", URL: "https://b"})

	list, err := s.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("len = %d", len(list))
	}
	if list[0].ID != b.ID {
		t.Fatalf("newest first violated: first=%d want=%d", list[0].ID, b.ID)
	}
	if list[1].ID != a.ID {
		t.Fatalf("oldest second violated: second=%d want=%d", list[1].ID, a.ID)
	}
}

func TestSettingsSetAndGet(t *testing.T) {
	s := openTemp(t)
	if err := s.SetSettings(map[string]string{"theme": "dark", "ui.open_tabs": "[]"}); err != nil {
		t.Fatal(err)
	}
	all, err := s.GetSettings()
	if err != nil {
		t.Fatal(err)
	}
	if all["theme"] != "dark" {
		t.Fatalf("theme = %q", all["theme"])
	}
	val, ok, err := s.GetSetting("ui.open_tabs")
	if err != nil || !ok || val != "[]" {
		t.Fatalf("get setting: %q %v %v", val, ok, err)
	}
}

func TestMigrationIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	s1, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s1.CreateRequest(sampleRequest()); err != nil {
		t.Fatal(err)
	}
	s1.Close()

	// Reopen: migrations must not run twice or destroy data.
	s2, err := Open(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer s2.Close()
	list, err := s2.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 {
		t.Fatalf("data lost after reopen: len=%d", len(list))
	}
}

func TestVariablesSetAndGet(t *testing.T) {
	s := openTemp(t)
	if err := s.SetVariables(map[string]string{"domain": "https://x", "token": "t"}); err != nil {
		t.Fatalf("set: %v", err)
	}
	vars, err := s.GetVariables()
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if vars["domain"] != "https://x" || vars["token"] != "t" {
		t.Fatalf("vars = %v", vars)
	}

	// SetVariables replaces the whole set, dropping removed keys.
	if err := s.SetVariables(map[string]string{"only": "1"}); err != nil {
		t.Fatalf("replace: %v", err)
	}
	vars, _ = s.GetVariables()
	if len(vars) != 1 || vars["only"] != "1" {
		t.Fatalf("replace failed: %v", vars)
	}
}

func TestSetVariable(t *testing.T) {
	s := openTemp(t)
	if err := s.SetVariable("a", "1"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetVariable("b", "2"); err != nil {
		t.Fatal(err)
	}
	if err := s.SetVariable("a", "updated"); err != nil {
		t.Fatal(err)
	}
	vars, err := s.GetVariables()
	if err != nil {
		t.Fatal(err)
	}
	if len(vars) != 2 || vars["a"] != "updated" || vars["b"] != "2" {
		t.Fatalf("vars = %v", vars)
	}
}

func TestConcurrentAccess(t *testing.T) {
	s := openTemp(t)

	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := s.CreateRequest(model.Request{
				Name: "concurrent", Method: "GET", URL: "https://example.com",
			}); err != nil {
				errs <- err
			}
		}(i)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatalf("concurrent create: %v", err)
	}

	list, err := s.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 20 {
		t.Fatalf("expected 20 requests, got %d", len(list))
	}
}
