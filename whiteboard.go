package main

// The whiteboard: a window showing a web page (web/) that lays the notes of
// the Octarine folder out on boards. Go does every file read and write, so
// the page never touches a path itself; there is no way to delete a note.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/youngle316/shiori/internal/board"
	"github.com/youngle316/shiori/internal/vault"
)

// NotesChanged tells the whiteboard which notes changed on disk.
var NotesChanged = mygo.NewEvent[[]string]("notes:changed")

// WindowClosing asks the whiteboard to save before its window closes; it
// answers with CloseWindow, or KeepWindow to stay open.
var WindowClosing = mygo.NewEvent[struct{}]("window:closing")

// How long a close waits for the page to save before closing anyway.
const closeWait = 5 * time.Second

// Whiteboard is what the whiteboard page calls. Its errors start with a
// code the page tells apart: "nofolder", "conflict", "managed",
// "unavailable", "badpath".
type Whiteboard struct {
	dir  func() string // the notes folder of the settings
	conf string        // where it keeps its own settings

	mu     sync.Mutex
	win    *mygo.Window
	cancel context.CancelFunc // stops the watch of the open window
	asked  *time.Timer        // a close waiting on the page
	closes bool               // the page saved: let the close through
	quit   bool               // a quit is closing the windows
	then   bool               // quit once the window closed

	watchQuit sync.Once
}

func (w *Whiteboard) setQuit(q bool) {
	w.mu.Lock()
	w.quit = q
	w.mu.Unlock()
}

func (w *Whiteboard) vault() (*vault.Vault, error) {
	dir := w.dir()
	if dir == "" {
		return nil, errors.New("nofolder: choose the notes folder in Shiori's settings first")
	}
	root, err := vault.Root(dir)
	if err != nil {
		return nil, err
	}
	return vault.Open(root), nil
}

func (w *Whiteboard) store() (*board.Store, error) {
	v, err := w.vault()
	if err != nil {
		return nil, err
	}
	return &board.Store{Dir: filepath.Join(v.Dir(), ".shiori", "boards")}, nil
}

// code prefixes err with the code of the vault error it is.
func code(err error) error {
	for c, e := range map[string]error{
		"conflict": vault.ErrConflict, "managed": vault.ErrManagedBlock,
		"unavailable": vault.ErrNotDownloaded, "badpath": vault.ErrBadPath,
	} {
		if errors.Is(err, e) {
			return fmt.Errorf("%s: %w", c, err)
		}
	}
	return err
}

// Notes returns every note of the Octarine folder, without its full text.
func (w *Whiteboard) Notes() ([]vault.Note, error) {
	v, err := w.vault()
	if err != nil {
		return nil, err
	}
	ns, err := v.List()
	for i := range ns {
		ns[i].Content = ""
	}
	return ns, err
}

// Note returns the note at path with its full text and version.
func (w *Whiteboard) Note(path string) (vault.Note, error) {
	v, err := w.vault()
	if err != nil {
		return vault.Note{}, err
	}
	n, err := v.Read(path)
	return n, code(err)
}

// SaveNote replaces the note at path with content, if it is still the
// version the page opened.
func (w *Whiteboard) SaveNote(path, content, version string) (vault.Note, error) {
	v, err := w.vault()
	if err != nil {
		return vault.Note{}, err
	}
	n, err := v.Save(path, content, version)
	return n, code(err)
}

// CreateNote makes an empty note named title in folder.
func (w *Whiteboard) CreateNote(title, folder string) (vault.Note, error) {
	v, err := w.vault()
	if err != nil {
		return vault.Note{}, err
	}
	n, err := v.Create(title, folder)
	if err != nil {
		return n, code(err)
	}
	w.saveConf(whiteboardConf{LastFolder: folder})
	return n, nil
}

// Folders returns the folders of the Octarine folder.
func (w *Whiteboard) Folders() ([]string, error) {
	v, err := w.vault()
	if err != nil {
		return nil, err
	}
	return v.Folders()
}

// LastFolder is the folder of the last note created, "" for the top.
func (w *Whiteboard) LastFolder() string { return w.loadConf().LastFolder }

// Boards returns the boards.
func (w *Whiteboard) Boards() ([]board.Summary, error) {
	s, err := w.store()
	if err != nil {
		return nil, err
	}
	return s.List()
}

// BoardData is a board as the page sees it.
type BoardData struct {
	ID    string       `json:"id"`
	Name  string       `json:"name"`
	Nodes []board.Node `json:"nodes"`
	Edges []board.Edge `json:"edges"`
}

func toData(b board.Board) BoardData {
	return BoardData{ID: b.ID, Name: b.Name, Nodes: b.Nodes, Edges: b.Edges}
}

// Board returns the board id, its cards pointed at notes that moved.
func (w *Whiteboard) Board(id string) (BoardData, error) {
	s, err := w.store()
	if err != nil {
		return BoardData{}, err
	}
	b, err := s.Load(id)
	if err != nil {
		return BoardData{}, err
	}
	if v, err := w.vault(); err == nil {
		if ns, err := v.List(); err == nil && board.Relink(&b, ns) {
			if err := s.Save(b); err != nil {
				log.Println("shiori: board", id, err)
			}
		}
	}
	return toData(b), nil
}

// SaveBoard writes the board.
func (w *Whiteboard) SaveBoard(b BoardData) error {
	s, err := w.store()
	if err != nil {
		return err
	}
	old, err := s.Load(b.ID)
	if err != nil {
		return err
	}
	old.Nodes, old.Edges = b.Nodes, b.Edges
	return s.Save(old)
}

// CreateBoard makes an empty board named name.
func (w *Whiteboard) CreateBoard(name string) (BoardData, error) {
	s, err := w.store()
	if err != nil {
		return BoardData{}, err
	}
	b, err := s.Create(name)
	return toData(b), err
}

// RenameBoard names the board id name.
func (w *Whiteboard) RenameBoard(id, name string) error {
	s, err := w.store()
	if err != nil {
		return err
	}
	return s.Rename(id, name)
}

// DeleteBoard removes the board id; its notes stay.
func (w *Whiteboard) DeleteBoard(id string) error {
	s, err := w.store()
	if err != nil {
		return err
	}
	return s.Delete(id)
}

// RevealNote opens the note at path in Octarine, or the app that opens
// Markdown files.
func (w *Whiteboard) RevealNote(path string) error {
	v, err := w.vault()
	if err != nil {
		return err
	}
	if _, err := v.Read(path); err != nil {
		return code(err)
	}
	return mygo.Shell.OpenPath(filepath.Join(v.Dir(), filepath.FromSlash(path)))
}

// ---- Its settings ----

type whiteboardConf struct {
	LastFolder string `json:"lastFolder"`
}

func (w *Whiteboard) confFile() string { return filepath.Join(w.conf, "whiteboard.json") }

func (w *Whiteboard) loadConf() whiteboardConf {
	var c whiteboardConf
	if b, err := os.ReadFile(w.confFile()); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	return c
}

func (w *Whiteboard) saveConf(c whiteboardConf) {
	b, _ := json.Marshal(c)
	if err := os.WriteFile(w.confFile(), b, 0o644); err != nil {
		log.Println("shiori: whiteboard settings:", err)
	}
}

// ---- The window ----

// open shows the whiteboard window, with a Dock icon while it is open.
func (w *Whiteboard) open() {
	mygo.RunOnMain(func() {
		w.mu.Lock()
		defer w.mu.Unlock()
		if w.win == nil || w.win.IsDestroyed() {
			w.win = mygo.NewWindow(mygo.WindowOptions{
				Title: tr("Shiori 白板", "Shiori Whiteboard"), URL: "/",
				Width: 1280, Height: 820, MinWidth: 760, MinHeight: 480,
				StateKey: "whiteboard",
			})
			win := w.win
			w.closes, w.then = false, false // nothing left over from the last window
			ctx, cancel := context.WithCancel(context.Background())
			w.cancel = cancel
			go w.watch(ctx, win)
			win.OnClose(func(e *mygo.CloseEvent) { w.closing(win, e) })
			w.watchQuit.Do(func() {
				mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) { w.setQuit(true) })
				mygo.App.OnQuitCanceled(func() { w.setQuit(false) })
			})
			win.OnClosed(func() {
				cancel()
				mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
			})
		}
		mygo.App.SetActivationPolicy(mygo.ActivationPolicyRegular)
		w.win.Show()
		mygo.App.Focus()
	})
}

// closing holds the close of win until the page saved what it holds: a
// note typed into a moment ago, a card just moved. A page that does not
// answer is closed all the same, after closeWait.
func (w *Whiteboard) closing(win *mygo.Window, e *mygo.CloseEvent) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closes || e.DefaultPrevented() {
		w.closes = false
		return
	}
	e.PreventDefault()
	// This stops the quit; it goes on once the page saved.
	w.then = w.then || w.quit
	if w.asked != nil {
		return // already asked
	}
	if WindowClosing.Emit(win, struct{}{}) != nil {
		go w.CloseWindow() // no page to ask
		return
	}
	w.asked = time.AfterFunc(closeWait, func() { w.CloseWindow() })
}

// CloseWindow closes the whiteboard window: the page saved everything.
func (w *Whiteboard) CloseWindow() {
	w.mu.Lock()
	win := w.win
	if w.asked != nil {
		w.asked.Stop()
		w.asked = nil
	}
	w.closes = true
	quit := w.then
	w.then = false
	w.mu.Unlock()
	if quit {
		mygo.App.Quit()
	} else if win != nil && !win.IsDestroyed() {
		win.Close()
	}
}

// KeepWindow keeps the window open: a note has edits waiting on a choice.
func (w *Whiteboard) KeepWindow() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.then = false
	if w.asked != nil {
		w.asked.Stop()
		w.asked = nil
	}
}

// watch tells win of the notes that change until ctx ends.
func (w *Whiteboard) watch(ctx context.Context, win *mygo.Window) {
	v, err := w.vault()
	if err != nil {
		return
	}
	fw, err := mygo.WatchFiles(ctx, v.Dir(), mygo.FileWatchOptions{
		Recursive: true,
		Ignore: func(p string, isDir bool) bool {
			return strings.HasPrefix(path.Base(p), ".") && !strings.HasSuffix(p, ".icloud")
		},
	})
	if err != nil {
		log.Println("shiori: watch:", err)
		return
	}
	defer fw.Close()
	for {
		events, err := fw.Next(ctx)
		if err != nil {
			return
		}
		if changed := changedNotes(events); len(changed) > 0 {
			if NotesChanged.Emit(win, changed) != nil {
				return
			}
		}
	}
}

// changedNotes returns the notes events name: the paths of .md files, an
// iCloud placeholder as its note's path.
func changedNotes(events []mygo.FileEvent) []string {
	var out []string
	add := func(p string) {
		dir, name := path.Split(p)
		if strings.HasPrefix(name, ".") && strings.HasSuffix(name, ".icloud") {
			name = strings.TrimSuffix(name[1:], ".icloud")
		}
		if strings.EqualFold(path.Ext(name), ".md") && !strings.HasPrefix(name, ".") {
			out = append(out, dir+name)
		}
	}
	for _, e := range events {
		if e.IsDir {
			out = append(out, "*") // a folder moved: look at everything
			continue
		}
		add(e.Path)
		if e.OldPath != "" {
			add(e.OldPath)
		}
	}
	return out
}
