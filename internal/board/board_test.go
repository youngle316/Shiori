package board

import (
	"os"
	"path/filepath"
	"strings"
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
		{ID: "t1", Type: "text", Text: "> a line", Source: "Book/a.md"},
		{ID: "t2", Type: "text", Text: "a card of its own"},
	}
	b.Edges = []Edge{{ID: "e1", FromNode: "n1", ToNode: "n2", Label: "Supports"}, {ID: "e2", FromNode: "n1", ToNode: "gone"}}
	if err := s.Save(b); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "读书" || len(got.Nodes) != 5 || got.Nodes[0].WeReadID != "42" || got.Nodes[1].Label != "Ideas" {
		t.Fatalf("loaded %+v", got)
	}
	if len(got.Edges) != 1 || got.Edges[0].Label != "Supports" {
		t.Fatalf("edges = %+v; want the dangling one dropped", got.Edges)
	}
	list, _ := s.List()
	if len(list) != 1 || list[0].Name != "读书" || len(list[0].Files) != 2 ||
		len(list[0].Snippets) != 1 || list[0].Snippets[0] != (Snippet{Source: "Book/a.md", Text: "> a line"}) {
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

func TestTextNodeRoundTrip(t *testing.T) {
	s := &Store{Dir: t.TempDir()}
	b, err := s.Create("Snippets")
	if err != nil {
		t.Fatal(err)
	}
	b.Nodes = []Node{{ID: "t1", Type: "text", Text: "A paragraph.\n\n> and a quote", Source: "Book/a.md", WeReadID: "42", X: 1, Y: 2, Width: 320, Height: 160}}
	if err := s.Save(b); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(s.Dir, b.ID+".canvas"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"text": "A paragraph.`) || strings.Contains(string(raw), `\u003e`) {
		t.Fatalf("snippet text not written plainly:\n%s", raw)
	}
	got, err := s.Load(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	if n := got.Nodes[0]; n.Type != "text" || n.Text != "A paragraph.\n\n> and a quote" || n.Source != "Book/a.md" || n.WeReadID != "42" {
		t.Fatalf("text node = %+v", n)
	}
	list, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(list[0].Files) != 0 {
		t.Fatalf("a snippet counted as a note on the board: %v", list[0].Files)
	}
}

func TestRelinkFollowsSnippetSources(t *testing.T) {
	notes := []vault.Note{{Path: "Archive/Deep Work.md", WeReadID: "42"}, {Path: "Projects/Plan.md"}}
	b := Board{Nodes: []Node{
		{ID: "1", Type: "text", Text: "x", Source: "Book/Deep Work.md", WeReadID: "42"},
		{ID: "2", Type: "text", Text: "y", Source: "Plan.md"},
		{ID: "3", Type: "text", Text: "z"},
	}}
	if !Relink(&b, notes) {
		t.Fatal("Relink reported no change")
	}
	want := []string{"Archive/Deep Work.md", "Projects/Plan.md", ""}
	for i, n := range b.Nodes {
		if n.Source != want[i] || n.File != "" {
			t.Errorf("node %s source = %q file = %q; want source %q", n.ID, n.Source, n.File, want[i])
		}
	}
}
