package storage

import (
	"testing"

	"http-sender/internal/model"
)

func TestHistoryAddAndList(t *testing.T) {
	s := openTemp(t)

	if err := s.AddHistory(model.HistoryEntry{Method: "GET", URL: "https://a", Status: "200 OK", StatusCode: 200, DurationMS: 12}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddHistory(model.HistoryEntry{Method: "POST", URL: "https://b"}); err != nil {
		t.Fatal(err)
	}

	list, err := s.ListHistory()
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 {
		t.Fatalf("len = %d, want 2", len(list))
	}
	// Newest first.
	if list[0].Method != "POST" || list[0].URL != "https://b" {
		t.Fatalf("list[0] = %+v", list[0])
	}
	if list[1].Method != "GET" || list[1].StatusCode != 200 || list[1].DurationMS != 12 {
		t.Fatalf("list[1] = %+v", list[1])
	}
	if list[1].CreatedAt == "" {
		t.Fatal("expected created_at timestamp")
	}
}
