package vault

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// tree writes files under a new vault root and returns it.
func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for p, s := range files {
		full := filepath.Join(root, p)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func content(t *testing.T, root, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

const book = "---\nAuthor: \"卡尔\"\nCover: \"https://x/c.jpg\"\nWeReadID: \"42\"\n---\n\nmine\n\n" +
	"<!-- shiori:start 以下由 Shiori 从微信读书同步 -->\n\n> quote\n\n<!-- shiori:end -->\n"

func TestRootWalksUpToOctarine(t *testing.T) {
	root := tree(t, map[string]string{".octarine/types.json": "{}", "Book/a.md": ""})
	got, err := Root(filepath.Join(root, "Book"))
	if err != nil || got != root {
		t.Fatalf("Root = %q, %v; want %q", got, err, root)
	}
	plain := tree(t, map[string]string{"a.md": ""})
	if got, _ := Root(plain); got != plain {
		t.Fatalf("Root without .octarine = %q; want the folder itself", got)
	}
}

func TestListReadsNotesAndSkipsHidden(t *testing.T) {
	root := tree(t, map[string]string{
		"Book/Deep Work.md":          book,
		"Daily/2026-11-05.md":        "hello",
		".octarine/x.md":             "hidden",
		".shiori/boards/b.canvas":    "{}",
		"Book/.Cloud Only.md.icloud": "",
		"readme.txt":                 "not a note",
	})
	notes, err := Open(root).List()
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Note{}
	for _, n := range notes {
		by[n.Path] = n
	}
	if len(by) != 3 {
		t.Fatalf("paths = %v; want 3 notes", keys(by))
	}
	d := by["Book/Deep Work.md"]
	if d.Title != "Deep Work" || d.Folder != "Book" || d.Author != "卡尔" || d.Cover != "https://x/c.jpg" || d.WeReadID != "42" {
		t.Fatalf("book note = %+v", d)
	}
	if strings.Contains(d.Body, "Author:") || !strings.Contains(d.Body, "mine") {
		t.Fatalf("body should drop the front matter: %q", d.Body)
	}
	if d.Version == "" || d.Content != book {
		t.Fatalf("version/content missing: %+v", d)
	}
	c := by["Book/Cloud Only.md"]
	if !c.Unavailable || c.Title != "Cloud Only" {
		t.Fatalf("iCloud placeholder = %+v; want unavailable note", c)
	}
	if _, err := Open(root).Read("Book/Cloud Only.md"); !errors.Is(err, ErrNotDownloaded) {
		t.Fatalf("Read placeholder err = %v; want ErrNotDownloaded", err)
	}
}

func keys(m map[string]Note) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestSaveRefusesStaleVersion(t *testing.T) {
	root := tree(t, map[string]string{"a.md": "one"})
	v := Open(root)
	n, err := v.Read("a.md")
	if err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(root, "a.md"), []byte("changed in Octarine"), 0o644)
	if _, err := v.Save("a.md", "mine", n.Version); !errors.Is(err, ErrConflict) {
		t.Fatalf("Save err = %v; want ErrConflict", err)
	}
	if got := content(t, root, "a.md"); got != "changed in Octarine" {
		t.Fatalf("file = %q; must not be overwritten", got)
	}
}

func TestSaveWritesAndReturnsNewVersion(t *testing.T) {
	root := tree(t, map[string]string{"a.md": "one"})
	v := Open(root)
	n, _ := v.Read("a.md")
	saved, err := v.Save("a.md", "two", n.Version)
	if err != nil {
		t.Fatal(err)
	}
	if content(t, root, "a.md") != "two" || saved.Version == n.Version || saved.Content != "two" {
		t.Fatalf("saved = %+v", saved)
	}
	if _, err := v.Save("a.md", "three", saved.Version); err != nil {
		t.Fatalf("second save with the returned version: %v", err)
	}
}

func TestSaveKeepsManagedBlock(t *testing.T) {
	root := tree(t, map[string]string{"b.md": book, "c.md": "plain"})
	v := Open(root)
	n, _ := v.Read("b.md")
	edited := strings.Replace(book, "mine", "mine, edited", 1)
	if _, err := v.Save("b.md", edited, n.Version); err != nil {
		t.Fatalf("editing outside the block: %v", err)
	}
	n, _ = v.Read("b.md")
	for name, bad := range map[string]string{
		"changed": strings.Replace(edited, "> quote", "> other", 1),
		"removed": strings.Split(edited, "<!-- shiori:start")[0],
		// The first block is as it was, but the markers are not.
		"duplicated": edited + "\n" + edited,
		"stray end":  edited + "\n<!-- shiori:end -->\n",
	} {
		if _, err := v.Save("b.md", bad, n.Version); !errors.Is(err, ErrManagedBlock) {
			t.Fatalf("%s block: err = %v; want ErrManagedBlock", name, err)
		}
	}
	c, _ := v.Read("c.md")
	if _, err := v.Save("c.md", "plain\n<!-- shiori:start x -->\n<!-- shiori:end -->\n", c.Version); !errors.Is(err, ErrManagedBlock) {
		t.Fatalf("adding a block: err = %v; want ErrManagedBlock", err)
	}
}

func TestPathsStayInsideTheVault(t *testing.T) {
	root := tree(t, map[string]string{"a.md": "x", ".octarine/s.md": "x"})
	outside := filepath.Join(t.TempDir(), "o.md")
	os.WriteFile(outside, []byte("secret"), 0o644)
	os.Symlink(outside, filepath.Join(root, "link.md"))
	v := Open(root)
	for _, p := range []string{"../o.md", "/etc/passwd", ".octarine/s.md", "a.txt", "", "x/../../o.md", "link.md"} {
		if _, err := v.Read(p); !errors.Is(err, ErrBadPath) {
			t.Errorf("Read(%q) err = %v; want ErrBadPath", p, err)
		}
		if _, err := v.Save(p, "y", ""); !errors.Is(err, ErrBadPath) {
			t.Errorf("Save(%q) err = %v; want ErrBadPath", p, err)
		}
	}
}

func TestCreateNeverOverwrites(t *testing.T) {
	root := tree(t, map[string]string{"Projects/Idea.md": "old"})
	v := Open(root)
	n, err := v.Create("Idea", "Projects")
	if err != nil {
		t.Fatal(err)
	}
	if n.Path != "Projects/Idea 2.md" || content(t, root, "Projects/Idea.md") != "old" {
		t.Fatalf("created %q", n.Path)
	}
	n, _ = v.Create("Idea", "Projects")
	if n.Path != "Projects/Idea 3.md" {
		t.Fatalf("third = %q", n.Path)
	}
	if n, err := v.Create("a/b: c", ""); err != nil || strings.ContainsAny(n.Path, ":") || strings.Count(n.Path, "/") != 0 {
		t.Fatalf("unsafe title -> %q, %v", n.Path, err)
	}
	for _, bad := range [][2]string{{"", ""}, {"x", "../out"}, {"x", ".octarine"}, {"x", "Missing"}} {
		if _, err := v.Create(bad[0], bad[1]); err == nil {
			t.Errorf("Create(%q, %q) succeeded; want an error", bad[0], bad[1])
		}
	}
}

func TestFoldersListsVisibleDirectories(t *testing.T) {
	root := tree(t, map[string]string{"Book/a.md": "", "Daily/Weekly/w.md": "", ".octarine/x": ""})
	got, err := Open(root).Folders()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(got, ",") != "Book,Daily,Daily/Weekly" {
		t.Fatalf("Folders = %v", got)
	}
}
