package service

import (
	"path/filepath"
	"reflect"
	"testing"

	"http-sender/internal/engine"
	"http-sender/internal/model"
	"http-sender/internal/storage"
)

func newTestService(t *testing.T) *Service {
	t.Helper()
	store, err := storage.Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { store.Close() })
	return New(engine.New(engine.Options{AllowPrivate: true}), store)
}

func TestExportImportRoundtrip(t *testing.T) {
	svc := newTestService(t)

	root, err := svc.CreateFolder("API", 0)
	if err != nil {
		t.Fatal(err)
	}
	child, err := svc.CreateFolder("Users", root.ID)
	if err != nil {
		t.Fatal(err)
	}
	req := model.Request{
		Name:     "List users",
		Method:   "GET",
		URL:      "https://api.example.com/users",
		Params:   []model.QueryParam{{Key: "page", Value: "1", Enabled: true}},
		Headers:  []model.Header{{Key: "Accept", Value: "application/json", Enabled: true}},
		Body:     model.Body{Type: model.BodyRaw, Raw: `{"x":1}`, ContentType: "application/json"},
		FolderID: child.ID,
	}
	if _, err := svc.CreateRequest(req); err != nil {
		t.Fatal(err)
	}

	data, err := svc.Export()
	if err != nil {
		t.Fatal(err)
	}
	if data.Version != 1 {
		t.Fatalf("version = %d", data.Version)
	}
	if len(data.Folders) != 1 || data.Folders[0].Name != "API" {
		t.Fatalf("root folders = %+v", data.Folders)
	}
	users := data.Folders[0].Folders
	if len(users) != 1 || users[0].Name != "Users" {
		t.Fatalf("child folders = %+v", users)
	}
	reqs := users[0].Requests
	if len(reqs) != 1 {
		t.Fatalf("requests = %+v", reqs)
	}
	if reqs[0].Name != "List users" || reqs[0].Body.Raw != `{"x":1}` || reqs[0].Body.ContentType != "application/json" {
		t.Fatalf("exported request = %+v", reqs[0])
	}
	if len(reqs[0].Params) != 1 || len(reqs[0].Headers) != 1 {
		t.Fatalf("params/headers not exported: %+v", reqs[0])
	}

	// Import into a fresh service and verify the tree is recreated.
	svc2 := newTestService(t)
	if err := svc2.Import(data, false); err != nil {
		t.Fatalf("import: %v", err)
	}
	folders, err := svc2.ListFolders()
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 2 {
		t.Fatalf("imported folders = %d, want 2", len(folders))
	}
	requests, err := svc2.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 {
		t.Fatalf("imported requests = %d, want 1", len(requests))
	}
	if requests[0].Body.Raw != `{"x":1}` || requests[0].FolderID == 0 {
		t.Fatalf("imported request = %+v", requests[0])
	}
}

func TestExportImportVariables(t *testing.T) {
	svc := newTestService(t)
	if err := svc.SetVariables(map[string]string{
		"base":  "https://api.example.com",
		"token": "abc",
	}); err != nil {
		t.Fatal(err)
	}

	data, err := svc.Export()
	if err != nil {
		t.Fatal(err)
	}
	if data.Variables["base"] != "https://api.example.com" || data.Variables["token"] != "abc" {
		t.Fatalf("exported variables = %+v", data.Variables)
	}

	svc2 := newTestService(t)
	if err := svc2.Import(data, false); err != nil {
		t.Fatalf("import: %v", err)
	}
	vars, err := svc2.GetVariables()
	if err != nil {
		t.Fatal(err)
	}
	if vars["base"] != "https://api.example.com" || vars["token"] != "abc" {
		t.Fatalf("imported variables = %+v", vars)
	}
}

func TestImportVariablesMergesOverExisting(t *testing.T) {
	svc := newTestService(t)
	if err := svc.SetVariables(map[string]string{"keep": "1", "overwrite": "old"}); err != nil {
		t.Fatal(err)
	}

	data := model.ExportData{
		Version:   1,
		Folders:   []model.ExportFolder{},
		Variables: map[string]string{"overwrite": "new", "added": "2"},
	}
	if err := svc.Import(data, false); err != nil {
		t.Fatal(err)
	}
	vars, err := svc.GetVariables()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"keep": "1", "overwrite": "new", "added": "2"}
	if !reflect.DeepEqual(vars, want) {
		t.Fatalf("variables after merge = %+v, want %+v", vars, want)
	}
}

func TestImportReplace(t *testing.T) {
	svc := newTestService(t)

	oldFolder, err := svc.CreateFolder("Old", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateRequest(model.Request{Name: "Old request", Method: "GET", URL: "https://old.example.com", FolderID: oldFolder.ID}); err != nil {
		t.Fatal(err)
	}
	if err := svc.SetVariables(map[string]string{"stale": "yes", "kept": "old"}); err != nil {
		t.Fatal(err)
	}

	data := model.ExportData{
		Version: 1,
		Folders: []model.ExportFolder{
			{
				Name: "New",
				Requests: []model.ExportRequest{
					{Name: "New request", Method: "POST", URL: "https://new.example.com"},
				},
			},
		},
		Variables: map[string]string{"kept": "new"},
	}
	if err := svc.Import(data, true); err != nil {
		t.Fatalf("replace import: %v", err)
	}

	folders, err := svc.ListFolders()
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 1 || folders[0].Name != "New" {
		t.Fatalf("folders after replace = %+v, want only New", folders)
	}
	requests, err := svc.ListRequests()
	if err != nil {
		t.Fatal(err)
	}
	if len(requests) != 1 || requests[0].Name != "New request" {
		t.Fatalf("requests after replace = %+v, want only New request", requests)
	}
	vars, err := svc.GetVariables()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(vars, map[string]string{"kept": "new"}) {
		t.Fatalf("variables after replace = %+v, want only kept:new", vars)
	}
}
