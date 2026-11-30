// Package board keeps the whiteboards as JSON Canvas files
// (https://jsoncanvas.org) in a folder of the vault. A board holds where
// notes sit and how they connect, never the notes' text.
package board

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/youngle316/shiori/internal/vault"
)

const ext = ".canvas"

// Board is a whiteboard. ID is its file's name without the extension.
type Board struct {
	ID    string `json:"-"`
	Name  string `json:"name"`
	Nodes []Node `json:"nodes"`
	Edges []Edge `json:"edges"`
}

// Node is a note ("file"), a section ("group") or a snippet ("text": a
// passage copied from a note, which keeps the note it came from in Source).
type Node struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	File     string  `json:"file,omitempty"`
	Text     string  `json:"text,omitempty"`
	Source   string  `json:"source,omitempty"` // the note a snippet came from
	X        float64 `json:"x"`
	Y        float64 `json:"y"`
	Width    float64 `json:"width"`
	Height   float64 `json:"height"`
	Label    string  `json:"label,omitempty"`
	Color    string  `json:"color,omitempty"`
	WeReadID string  `json:"wereadId,omitempty"` // finds a book note again after it moved
}

// Edge connects two nodes of a board.
type Edge struct {
	ID       string `json:"id"`
	FromNode string `json:"fromNode"`
	ToNode   string `json:"toNode"`
	FromSide string `json:"fromSide,omitempty"`
	ToSide   string `json:"toSide,omitempty"`
	Label    string `json:"label,omitempty"`
}

// Summary is a board in the list of boards.
type Summary struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Files    []string  `json:"files"`    // the notes on it
	Snippets []Snippet `json:"snippets"` // the passages copied onto it
}

// Snippet is a passage on a board and the note it came from.
type Snippet struct {
	Source string `json:"source"`
	Text   string `json:"text"`
}

// Store is the folder of the boards.
type Store struct{ Dir string }

func (s *Store) file(id string) (string, error) {
	if id == "" || strings.ContainsAny(id, `/\`) || strings.HasPrefix(id, ".") {
		return "", fmt.Errorf("no board %q", id)
	}
	return filepath.Join(s.Dir, id+ext), nil
}

// List returns the boards, by name.
func (s *Store) List() ([]Summary, error) {
	entries, err := os.ReadDir(s.Dir)
	if errors.Is(err, os.ErrNotExist) {
		return []Summary{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []Summary{}
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || strings.HasPrefix(name, ".") || path.Ext(name) != ext {
			continue
		}
		b, err := s.Load(strings.TrimSuffix(name, ext))
		if err != nil {
			continue
		}
		files, snippets := []string{}, []Snippet{}
		for _, n := range b.Nodes {
			switch {
			case n.Type == "file" && n.File != "":
				files = append(files, n.File)
			case n.Type == "text" && n.Source != "":
				snippets = append(snippets, Snippet{Source: n.Source, Text: n.Text})
			}
		}
		out = append(out, Summary{ID: b.ID, Name: b.Name, Files: files, Snippets: snippets})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// Load reads the board id.
func (s *Store) Load(id string) (Board, error) {
	f, err := s.file(id)
	if err != nil {
		return Board{}, err
	}
	data, err := os.ReadFile(f)
	if err != nil {
		return Board{}, err
	}
	var b Board
	if err := json.Unmarshal(data, &b); err != nil {
		return Board{}, fmt.Errorf("board %s: %w", id, err)
	}
	b.ID = id
	if b.Name == "" {
		b.Name = id
	}
	if b.Nodes == nil {
		b.Nodes = []Node{}
	}
	if b.Edges == nil {
		b.Edges = []Edge{}
	}
	return b, nil
}

// Save writes b, without the edges whose nodes are gone.
func (s *Store) Save(b Board) error {
	f, err := s.file(b.ID)
	if err != nil {
		return err
	}
	ids := map[string]bool{}
	for _, n := range b.Nodes {
		if n.ID == "" || ids[n.ID] {
			return fmt.Errorf("board %s: a node without a unique id", b.ID)
		}
		ids[n.ID] = true
	}
	edges := []Edge{}
	for _, e := range b.Edges {
		if ids[e.FromNode] && ids[e.ToNode] {
			edges = append(edges, e)
		}
	}
	b.Edges = edges
	if b.Nodes == nil {
		b.Nodes = []Node{}
	}
	// Snippets hold Markdown: keep its < > & readable in the file.
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(b); err != nil {
		return err
	}
	data := bytes.TrimRight(buf.Bytes(), "\n")
	if err := os.MkdirAll(s.Dir, 0o755); err != nil {
		return err
	}
	return writeFile(f, append(data, '\n'))
}

// Create makes an empty board named name.
func (s *Store) Create(name string) (Board, error) {
	var r [6]byte
	if _, err := rand.Read(r[:]); err != nil {
		return Board{}, err
	}
	b := Board{ID: hex.EncodeToString(r[:]), Name: strings.TrimSpace(name), Nodes: []Node{}, Edges: []Edge{}}
	return b, s.Save(b)
}

// Rename names the board id name.
func (s *Store) Rename(id, name string) error {
	b, err := s.Load(id)
	if err != nil {
		return err
	}
	b.Name = strings.TrimSpace(name)
	return s.Save(b)
}

// Delete removes the board id. The notes on it stay.
func (s *Store) Delete(id string) error {
	f, err := s.file(id)
	if err != nil {
		return err
	}
	return os.Remove(f)
}

// Relink points the nodes whose note is gone (a card's file, a snippet's
// source) at where it went: the note
// with the same WeReadID, else the only note with the same file name.
// Nodes it cannot place keep their path, and show the note as missing.
func Relink(b *Board, notes []vault.Note) bool {
	paths := map[string]bool{}
	byID := map[string]string{}
	byName := map[string][]string{}
	for _, n := range notes {
		paths[n.Path] = true
		if n.WeReadID != "" {
			byID[n.WeReadID] = n.Path
		}
		byName[path.Base(n.Path)] = append(byName[path.Base(n.Path)], n.Path)
	}
	changed := false
	for i := range b.Nodes {
		n := &b.Nodes[i]
		var link *string
		switch n.Type {
		case "file":
			link = &n.File
		case "text":
			link = &n.Source
		}
		if link == nil || *link == "" || paths[*link] {
			continue
		}
		to := ""
		if p, ok := byID[n.WeReadID]; ok && n.WeReadID != "" {
			to = p
		} else if same := byName[path.Base(*link)]; len(same) == 1 {
			to = same[0]
		}
		if to != "" {
			*link = to
			changed = true
		}
	}
	return changed
}

// writeFile replaces a file at once, so that iCloud never syncs half of it.
func writeFile(full string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(full), ".board-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	_ = os.Chmod(tmp.Name(), 0o644)
	return os.Rename(tmp.Name(), full)
}
