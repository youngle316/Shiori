package board

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/youngle316/shiori/internal/vault"
)

func store(t *testing.T) *Store { return &Store{Dir: filepath.Join(t.TempDir(), ".shiori", "boards")} }

func TestBoardsRoundTrip(t *testing.T) {
	s := store(t)
	b, err := s.Create("读书")
	if err != nil {
		t.Fatal(err)
	}
	b.Nodes = []Node{
		{ID: "n1", Type: "file", File: "Book/a.md", X: 10, Y: 20, Width: 300, Height: 200, WeReadID: "42"},
		{ID: "g1", Type: "group", Label: "Ideas", Color: "3", X: 0, Y: 0, Width: 800, Height: 600},
		{ID: "n2", Type: "file", File: "b.md"},
	}
	b.Edges = []Edge{{ID: "e1", FromNode: "n1", ToNode: "n2", Label: "Supports"}, {ID: "e2", FromNode: "n1", ToNode: "gone"}}
	if err := s.Save(b); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "读书" || len(got.Nodes) != 3 || got.Nodes[0].WeReadID != "42" || got.Nodes[1].Label != "Ideas" {
		t.Fatalf("loaded %+v", got)
	}
	if len(got.Edges) != 1 || got.Edges[0].Label != "Supports" {
		t.Fatalf("edges = %+v; want the dangling one dropped", got.Edges)
	}
	list, _ := s.List()
	if len(list) != 1 || list[0].Name != "读书" || len(list[0].Files) != 2 {
		t.Fatalf("list = %+v", list)
	}
}

func TestRenameAndDelete(t *testing.T) {
	s := store(t)
	b, _ := s.Create("a")
	if err := s.Rename(b.ID, "b"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Load(b.ID); got.Name != "b" {
		t.Fatalf("name = %q", got.Name)
	}
	outside := filepath.Join(filepath.Dir(s.Dir), "keep.canvas")
	os.WriteFile(outside, []byte("{}"), 0o644)
	for _, id := range []string{"../keep", "", "x/y", ".."} {
		if err := s.Delete(id); err == nil {
			t.Errorf("Delete(%q) succeeded", id)
		}
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("deleted a file outside the boards folder")
	}
	if err := s.Delete(b.ID); err != nil {
		t.Fatal(err)
	}
	if list, _ := s.List(); len(list) != 0 {
		t.Fatalf("list after delete = %+v", list)
	}
}

func TestListWithoutFolder(t *testing.T) {
	if list, err := store(t).List(); err != nil || len(list) != 0 {
		t.Fatalf("List = %v, %v", list, err)
	}
}

func TestRelinkFollowsMovedNotes(t *testing.T) {
	notes := []vault.Note{
		{Path: "Archive/Deep Work.md", WeReadID: "42"},
		{Path: "Projects/Plan.md"},
		{Path: "A/Same.md"}, {Path: "B/Same.md"},
		{Path: "here.md"},
	}
	b := Board{Nodes: []Node{
		{ID: "1", Type: "file", File: "Book/Deep Work 2.md", WeReadID: "42"},
		{ID: "2", Type: "file", File: "Plan.md"},
		{ID: "3", Type: "file", File: "C/Same.md"},
		{ID: "4", Type: "file", File: "here.md"},
		{ID: "5", Type: "file", File: "gone.md"},
		{ID: "6", Type: "group"},
	}}
	if !Relink(&b, notes) {
		t.Fatal("Relink reported no change")
	}
	want := []string{"Archive/Deep Work.md", "Projects/Plan.md", "C/Same.md", "here.md", "gone.md", ""}
	for i, n := range b.Nodes {
		if n.File != want[i] {
			t.Errorf("node %s file = %q; want %q", n.ID, n.File, want[i])
		}
	}
	if Relink(&b, notes) {
		t.Fatal("second Relink changed something")
	}
}
