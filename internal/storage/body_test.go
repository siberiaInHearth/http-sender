package storage

import (
	"testing"

	"http-sender/internal/model"
)

func TestDefaultBodyTypeNone(t *testing.T) {
	s := openTemp(t)
	created, err := s.CreateRequest(sampleRequest())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRequest(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body.Type != model.BodyNone {
		t.Fatalf("body type = %q, want %q", got.Body.Type, model.BodyNone)
	}
}

func TestRawBodyRoundtrip(t *testing.T) {
	s := openTemp(t)
	req := sampleRequest()
	req.Body = model.Body{Type: model.BodyRaw, Raw: `{"a":1}`, ContentType: "application/json"}

	created, err := s.CreateRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRequest(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body.Type != model.BodyRaw || got.Body.Raw != `{"a":1}` || got.Body.ContentType != "application/json" {
		t.Fatalf("body = %+v", got.Body)
	}
}

func TestFormBodyRoundtrip(t *testing.T) {
	s := openTemp(t)
	req := sampleRequest()
	req.Body = model.Body{
		Type: model.BodyFormData,
		Form: []model.FormField{
			{Key: "file", Value: "x", Enabled: true},
			{Key: "note", Value: "hi", Enabled: false},
		},
	}

	created, err := s.CreateRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRequest(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body.Type != model.BodyFormData {
		t.Fatalf("type = %q", got.Body.Type)
	}
	if len(got.Body.Form) != 2 {
		t.Fatalf("form len = %d, want 2", len(got.Body.Form))
	}
	if got.Body.Form[0].Key != "file" || !got.Body.Form[0].Enabled {
		t.Fatalf("form[0] = %+v", got.Body.Form[0])
	}
	if got.Body.Form[1].Key != "note" || got.Body.Form[1].Enabled {
		t.Fatalf("form[1] = %+v", got.Body.Form[1])
	}
}

func TestFolderIDRoundtrip(t *testing.T) {
	s := openTemp(t)
	root, err := s.CreateFolder("API", 0)
	if err != nil {
		t.Fatal(err)
	}
	req := sampleRequest()
	req.FolderID = root.ID

	created, err := s.CreateRequest(req)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.GetRequest(created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.FolderID != root.ID {
		t.Fatalf("folder_id = %d, want %d", got.FolderID, root.ID)
	}
}
