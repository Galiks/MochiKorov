package store

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileStoreRejectsTraversalIDs(t *testing.T) {
	root := t.TempDir()
	s := NewFileStore(root)
	badIDs := []string{"../outside", `..\outside`, `sub\..\outside`, "", ".", ".."}
	for _, id := range badIDs {
		t.Run(id, func(t *testing.T) {
			if _, err := s.CreateSession(id, "x", 2, "token", "x"); err == nil {
				t.Fatalf("CreateSession accepted %q", id)
			}
			if _, err := s.CreateCardSet(id, "x"); err == nil {
				t.Fatalf("CreateCardSet accepted %q", id)
			}
		})
	}
	outside := filepath.Join(root, "outside.json")
	if _, err := os.Stat(outside); !os.IsNotExist(err) {
		t.Fatalf("unexpected outside file: %v", err)
	}
	for _, dir := range []string{"sessions", "card_sets"} {
		base := filepath.Join(root, dir)
		for _, id := range badIDs {
			p := containedDataPath(root, dir, id)
			if p != "" {
				rel, err := filepath.Rel(base, p)
				if err != nil || rel == ".." || filepath.IsAbs(rel) || len(rel) >= 3 && rel[:3] == ".."+string(filepath.Separator) {
					t.Fatalf("path escaped storage directory: %q -> %q", id, p)
				}
			}
		}
	}
}

func TestValidIDAcceptsOpaqueIDs(t *testing.T) {
	for _, id := range []string{"base", "room_01", "card-set-2", "550e8400-e29b-41d4-a716-446655440000"} {
		if !ValidID(id) {
			t.Errorf("ValidID(%q) = false", id)
		}
	}
}
