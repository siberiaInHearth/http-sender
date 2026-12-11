package storage

import (
	"testing"

	"http-sender/internal/model"
)

func TestFolderCRUD(t *testing.T) {
	s := openTemp(t)

	root, err := s.CreateFolder("API", 0)
	if err != nil {
		t.Fatalf("create root: %v", err)
	}
	if root.ID == 0 || root.ParentID != 0 {
		t.Fatalf("root = %+v", root)
	}

	child, err := s.CreateFolder("Users", root.ID)
	if err != nil {
		t.Fatalf("create child: %v", err)
	}
	if child.ParentID != root.ID {
		t.Fatalf("child parent = %d, want %d", child.ParentID, root.ID)
	}

	folders, err := s.ListFolders()
	if err != nil {
		t.Fatal(err)
	}
	if len(folders) != 2 {
		t.Fatalf("len = %d, want 2", len(folders))
	}

	if err := s.UpdateFolder(model.Folder{ID: child.ID, Name: "Users v2", PreRequestScript: "vars.a = 1"}); err != nil {
		t.Fatalf("rename: %v", err)
	}
	folders, _ = s.ListFolders()
	found := false
	for _, f := range folders {
		if f.ID == child.ID && f.Name == "Users v2" && f.PreRequestScript == "vars.a = 1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("rename not applied: %+v", folders)
	}

	chain, err := s.GetFolderChain(child.ID)
	if err != nil {
		t.Fatalf("get folder chain: %v", err)
	}
	if len(chain) != 2 || chain[0].ID != root.ID || chain[1].ID != child.ID {
		t.Fatalf("chain = %+v, want [root child]", chain)
	}

	if err := s.DeleteFolder(root.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	folders, _ = s.ListFolders()
	if len(folders) != 0 {
		t.Fatalf("after delete len = %d, want 0", len(folders))
	}
}

func TestFolderCascadeDeletesRequests(t *testing.T) {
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

	if err := s.DeleteFolder(root.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetRequest(created.ID); err == nil {
		t.Fatal("expected request to be cascade-deleted with its folder")
	}
}
