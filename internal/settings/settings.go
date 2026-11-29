// Package settings keeps Shiori's preferences in a JSON file, shared by
// the menu bar app and the command line. The WeRead API key is not among
// them: it lives in the Keychain.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
)

// Keychain names of the WeRead API key: the app's identifier as the
// service, as mygo.Secrets keeps it, so that the app, its development
// build and the command line share it.
const (
	KeyService = "com.youngle316.shiori"
	KeyAccount = "weread-api-key"
)

// Intervals are the automatic sync intervals, in hours; 0 is off.
var Intervals = []int{0, 1, 6, 24}

// Settings are the user's preferences.
type Settings struct {
	// Dir is the folder the notes go in.
	Dir string `json:"dir"`
	// Interval is the hours between automatic syncs; 0 is off.
	Interval int `json:"interval"`
}

// Validate checks and tidies the settings.
func (s *Settings) Validate() error {
	s.Dir = strings.TrimSpace(s.Dir)
	if s.Dir != "" {
		if strings.HasPrefix(s.Dir, "~/") {
			home, err := os.UserHomeDir()
			if err != nil {
				return err
			}
			s.Dir = filepath.Join(home, s.Dir[2:])
		}
		if !filepath.IsAbs(s.Dir) {
			return errors.New("the notes folder must be a full path")
		}
		s.Dir = filepath.Clean(s.Dir)
	}
	if !slices.Contains(Intervals, s.Interval) {
		return fmt.Errorf("automatic sync every %d hours is not offered", s.Interval)
	}
	return nil
}

// Dir is where Shiori keeps its files: ~/Library/Application Support/Shiori.
func Dir() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "Shiori"), nil
}

// StatePath is the file of what the last sync wrote.
func StatePath() (string, error) {
	dir, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "state.json"), nil
}

// OctarineBookDirs returns the Book folders of the user's Octarine
// workspaces in iCloud, the likely homes of the notes.
func OctarineBookDirs() []string {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	docs := filepath.Join(home, "Library", "Mobile Documents", "iCloud~com~octarine~notes", "Documents")
	entries, err := os.ReadDir(docs)
	if err != nil {
		return nil
	}
	var dirs []string
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(docs, e.Name(), "Book")
		if fi, err := os.Stat(p); err == nil && fi.IsDir() {
			dirs = append(dirs, p)
		}
	}
	return dirs
}

// File keeps settings in a file.
type File struct {
	path string
	mu   sync.Mutex
	cur  Settings
}

// Load reads the settings at path. Without a file, the notes folder is
// the Book folder of the user's Octarine workspace when they have one.
func Load(path string) (*File, error) {
	f := &File{path: path}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		if dirs := OctarineBookDirs(); len(dirs) == 1 {
			f.cur.Dir = dirs[0]
		}
		return f, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, &f.cur); err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}
	if err := f.cur.Validate(); err != nil {
		f.cur.Interval = 0
	}
	return f, nil
}

// Get returns the settings.
func (f *File) Get() Settings {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.cur
}

// Set validates and saves the settings.
func (f *File) Set(s Settings) (Settings, error) {
	if err := s.Validate(); err != nil {
		return f.Get(), err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return s, err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(f.path), 0o700); err != nil {
		return s, err
	}
	tmp := f.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return s, err
	}
	if err := os.Rename(tmp, f.path); err != nil {
		return s, err
	}
	f.cur = s
	return s, nil
}
