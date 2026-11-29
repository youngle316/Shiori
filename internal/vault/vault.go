// Package vault reads the notes of an Octarine folder for the whiteboard,
// and creates new empty ones. It never changes or deletes an existing note.
package vault

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/youngle316/shiori/internal/notes"
	"github.com/youngle316/shiori/internal/syncer"
)

var (
	// ErrNotDownloaded: iCloud has not downloaded the note, or it cannot be read.
	ErrNotDownloaded = errors.New("the note is not available on this Mac")
	// ErrBadPath: the path is not a note of the vault.
	ErrBadPath = errors.New("not a note of the notes folder")
)

// Note is a note of the vault. Path is relative to the vault, with "/".
type Note struct {
	Path        string `json:"path"`
	Title       string `json:"title"`
	Folder      string `json:"folder"`
	Author      string `json:"author,omitempty"`
	Cover       string `json:"cover,omitempty"`
	WeReadID    string `json:"wereadId,omitempty"`
	Body        string `json:"body"`
	Content     string `json:"content"`
	Version     string `json:"version"`
	Unavailable bool   `json:"unavailable,omitempty"`
}

// Vault is an Octarine folder.
type Vault struct{ root string }

// Open returns the vault at root.
func Open(root string) *Vault { return &Vault{root: filepath.Clean(root)} }

// Dir returns the vault's folder.
func (v *Vault) Dir() string { return v.root }

// Root returns the Octarine folder dir is in: the nearest folder, dir
// included, that holds .octarine; dir itself when none does.
func Root(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for d := dir; ; {
		if fi, err := os.Stat(filepath.Join(d, ".octarine")); err == nil && fi.IsDir() {
			return d, nil
		}
		up := filepath.Dir(d)
		if up == d {
			return dir, nil
		}
		d = up
	}
}

// List returns every note, skipping hidden folders and files.
func (v *Vault) List() ([]Note, error) {
	var out []Note
	err := filepath.WalkDir(v.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if p == v.root {
				return err
			}
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if p != v.root && strings.HasPrefix(name, ".") {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(v.root, p)
		rel = filepath.ToSlash(rel)
		if real, ok := placeholder(name); ok {
			out = append(out, unavailable(path.Join(path.Dir(rel), real)))
			return nil
		}
		if strings.HasPrefix(name, ".") || !strings.EqualFold(path.Ext(name), ".md") || !d.Type().IsRegular() {
			return nil
		}
		n, err := v.Read(rel)
		if err != nil {
			n = unavailable(rel)
		}
		out = append(out, n)
		return nil
	})
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out, err
}

// placeholder tells whether name is iCloud's stand-in for a file it has
// not downloaded, ".Name.md.icloud", and returns the file's name.
func placeholder(name string) (string, bool) {
	if !strings.HasPrefix(name, ".") || !strings.HasSuffix(name, ".icloud") {
		return "", false
	}
	real := strings.TrimSuffix(name[1:], ".icloud")
	return real, strings.EqualFold(path.Ext(real), ".md")
}

func unavailable(rel string) Note {
	return Note{Path: rel, Title: title(rel), Folder: folder(rel), Unavailable: true}
}

func title(rel string) string { return strings.TrimSuffix(path.Base(rel), path.Ext(rel)) }

func folder(rel string) string {
	if d := path.Dir(rel); d != "." {
		return d
	}
	return ""
}

// file returns the absolute path of the note at rel, or ErrBadPath.
func (v *Vault) file(rel string) (string, error) {
	if rel == "" || strings.Contains(rel, "\\") || path.IsAbs(rel) || path.Clean(rel) != rel ||
		!strings.EqualFold(path.Ext(rel), ".md") {
		return "", ErrBadPath
	}
	for _, part := range strings.Split(rel, "/") {
		if part == ".." || strings.HasPrefix(part, ".") {
			return "", ErrBadPath
		}
	}
	full := filepath.Join(v.root, filepath.FromSlash(rel))
	// A symlink could lead out of the vault.
	if fi, err := os.Lstat(full); err == nil && !fi.Mode().IsRegular() {
		return "", ErrBadPath
	}
	if dir, err := filepath.EvalSymlinks(filepath.Dir(full)); err == nil {
		root, _ := filepath.EvalSymlinks(v.root)
		if r, err := filepath.Rel(root, dir); err != nil || r == ".." || strings.HasPrefix(r, ".."+string(filepath.Separator)) {
			return "", ErrBadPath
		}
	}
	return full, nil
}

// Read returns the note at rel.
func (v *Vault) Read(rel string) (Note, error) {
	full, err := v.file(rel)
	if err != nil {
		return Note{}, err
	}
	b, err := os.ReadFile(full)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if _, e := os.Lstat(filepath.Join(filepath.Dir(full), "."+filepath.Base(full)+".icloud")); e == nil {
				return Note{}, ErrNotDownloaded
			}
			return Note{}, err
		}
		return Note{}, fmt.Errorf("%w: %v", ErrNotDownloaded, err)
	}
	return note(rel, b), nil
}

func note(rel string, b []byte) Note {
	return Note{
		Path:     rel,
		Title:    title(rel),
		Folder:   folder(rel),
		Author:   notes.Author(b),
		Cover:    notes.Field(b, "Cover"),
		WeReadID: notes.ID(b),
		Body:     notes.Body(b),
		Content:  string(b),
		Version:  version(b),
	}
}

func version(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Create makes an empty note named title in folder ("" for the vault
// itself), numbering the name rather than replacing a note.
func (v *Vault) Create(name, dir string) (Note, error) {
	name = syncer.FileName(name)
	if name == "" {
		return Note{}, errors.New("a note needs a title")
	}
	if dir != "" {
		if _, err := v.file(dir + "/x.md"); err != nil {
			return Note{}, err
		}
		if fi, err := os.Stat(filepath.Join(v.root, filepath.FromSlash(dir))); err != nil || !fi.IsDir() {
			return Note{}, fmt.Errorf("no folder %q", dir)
		}
	}
	for i := 1; ; i++ {
		base := name
		if i > 1 {
			base += " " + strconv.Itoa(i)
		}
		rel := path.Join(dir, base+".md")
		full, err := v.file(rel)
		if err != nil {
			return Note{}, err
		}
		if _, err := os.Lstat(filepath.Join(filepath.Dir(full), "."+filepath.Base(full)+".icloud")); err == nil {
			continue
		}
		f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return Note{}, err
		}
		if err := f.Close(); err != nil {
			return Note{}, err
		}
		return note(rel, nil), nil
	}
}

// Folders returns the visible folders of the vault, sorted.
func (v *Vault) Folders() ([]string, error) {
	var out []string
	err := filepath.WalkDir(v.root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || !d.IsDir() || p == v.root {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		rel, _ := filepath.Rel(v.root, p)
		out = append(out, filepath.ToSlash(rel))
		return nil
	})
	sort.Strings(out)
	return out, err
}
