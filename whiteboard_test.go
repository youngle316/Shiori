package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/youngle316/shiori/internal/board"
)

func newWhiteboard(t *testing.T) (*Whiteboard, string) {
	t.Helper()
	root := t.TempDir()
	os.MkdirAll(filepath.Join(root, ".octarine"), 0o755)
	os.MkdirAll(filepath.Join(root, "Book"), 0o755)
	os.MkdirAll(filepath.Join(root, "Projects"), 0o755)
	os.WriteFile(filepath.Join(root, "Book", "a.md"), []byte("---\nWeReadID: \"7\"\n---\nhi"), 0o644)
	return &Whiteboard{dir: func() string { return filepath.Join(root, "Book") }, conf: t.TempDir()}, root
}

func TestWhiteboardNeedsAFolder(t *testing.T) {
	w := &Whiteboard{dir: func() string { return "" }, conf: t.TempDir()}
	if _, err := w.Notes(); err == nil || !strings.HasPrefix(err.Error(), "nofolder") {
		t.Fatalf("err = %v; want nofolder", err)
	}
}

func TestWhiteboardNotesOmitContent(t *testing.T) {
	w, _ := newWhiteboard(t)
	ns, err := w.Notes()
	if err != nil || len(ns) != 1 || ns[0].Path != "Book/a.md" || ns[0].Content != "" || ns[0].Body == "" {
		t.Fatalf("Notes = %+v, %v", ns, err)
	}
	n, err := w.Note("Book/a.md")
	if err != nil || n.Content == "" {
		t.Fatalf("Note = %+v, %v", n, err)
	}
}

func TestWhiteboardSaveConflictCode(t *testing.T) {
	w, root := newWhiteboard(t)
	n, _ := w.Note("Book/a.md")
	os.WriteFile(filepath.Join(root, "Book", "a.md"), []byte("other"), 0o644)
	if _, err := w.SaveNote("Book/a.md", "mine", n.Version); err == nil || !strings.HasPrefix(err.Error(), "conflict") {
		t.Fatalf("err = %v; want conflict", err)
	}
}

func TestWhiteboardRemembersLastFolder(t *testing.T) {
	w, _ := newWhiteboard(t)
	if got := w.LastFolder(); got != "" {
		t.Fatalf("first LastFolder = %q", got)
	}
	if _, err := w.CreateNote("Idea", "Projects"); err != nil {
		t.Fatal(err)
	}
	again := &Whiteboard{dir: w.dir, conf: w.conf}
	if got := again.LastFolder(); got != "Projects" {
		t.Fatalf("LastFolder = %q; want Projects", got)
	}
}

func TestWhiteboardBoardRelinksMovedNotes(t *testing.T) {
	w, root := newWhiteboard(t)
	b, err := w.CreateBoard("x")
	if err != nil {
		t.Fatal(err)
	}
	b.Nodes = []board.Node{{ID: "1", Type: "file", File: "Book/a.md", WeReadID: "7"}}
	if err := w.SaveBoard(b); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".shiori", "boards", b.ID+".canvas")); err != nil {
		t.Fatalf("board not in the vault: %v", err)
	}
	os.Rename(filepath.Join(root, "Book", "a.md"), filepath.Join(root, "Projects", "a2.md"))
	got, err := w.Board(b.ID)
	if err != nil || got.Nodes[0].File != "Projects/a2.md" {
		t.Fatalf("Board = %+v, %v", got, err)
	}
	if again, _ := (&board.Store{Dir: filepath.Join(root, ".shiori", "boards")}).Load(b.ID); again.Nodes[0].File != "Projects/a2.md" {
		t.Fatal("the relinked path was not saved")
	}
}
