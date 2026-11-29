// Package syncer brings the notes in a folder up to date with the user's
// WeRead highlights and thoughts: one Markdown note per book.
package syncer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/youngle316/shiori/internal/notes"
	"github.com/youngle316/shiori/internal/weread"
)

// API is the part of the WeRead client a sync calls.
type API interface {
	Notebooks(ctx context.Context) ([]weread.Notebook, error)
	Book(ctx context.Context, bookID string) (*weread.BookInfo, error)
	Chapters(ctx context.Context, bookID string) ([]weread.Chapter, error)
	Bookmarks(ctx context.Context, bookID string) ([]weread.Bookmark, []weread.Chapter, error)
	Reviews(ctx context.Context, bookID string) ([]weread.Review, error)
	Progress(ctx context.Context, bookID string) (*weread.Progress, error)
}

// Options are a sync's settings.
type Options struct {
	// Dir is the folder of the notes.
	Dir string
	// StatePath is the file that remembers what the last sync wrote.
	StatePath string
	// Force rewrites every book, changed in WeRead or not.
	Force bool
	// DryRun reports what a sync would write, and writes nothing.
	DryRun bool
	// Book limits the sync to the book of this ID.
	Book string
	// OnBook is called before each book that needs fetching.
	OnBook func(done, total int, title string)
	// Now is the clock; nil means time.Now.
	Now func() time.Time
}

// Result is what a sync did.
type Result struct {
	Created   []string // the titles of the books whose notes it created
	Updated   []string // … whose notes it changed
	Unchanged int      // books whose notes were already up to date
	Failed    []BookError
	// NewHighlights is how many more highlights the notes have than before.
	NewHighlights int
}

// BookError is a book a sync could not write.
type BookError struct {
	Title string
	Err   error
}

func (e BookError) Error() string { return e.Title + ": " + e.Err.Error() }

// state is what the last sync wrote: per book, its note and when its notes
// changed in WeRead.
type state struct {
	Books map[string]bookState `json:"books"`
}

type bookState struct {
	Path       string `json:"path"`
	Sort       int64  `json:"sort"`
	Highlights int    `json:"highlights"`
}

// Run syncs the user's books into opts.Dir. It fails only when it cannot
// start, as without the list of books; a book it cannot write is in
// Result.Failed.
func Run(ctx context.Context, api API, opts Options) (*Result, error) {
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	if opts.Dir == "" {
		return nil, errors.New("no notes folder")
	}
	if fi, err := os.Stat(opts.Dir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("the notes folder %s does not exist", opts.Dir)
	}
	st := loadState(opts.StatePath)
	books, err := api.Notebooks(ctx)
	if err != nil {
		return nil, err
	}
	idx, err := indexDir(opts.Dir)
	if err != nil {
		return nil, err
	}

	res := &Result{}
	type job struct {
		nb   weread.Notebook
		path string
	}
	var jobs []job
	taken := map[string]bool{} // the notes books have, by lower-case path
	for _, nb := range books {
		id := nb.ID()
		if opts.Book != "" && id != opts.Book {
			continue
		}
		path := ""
		if p, ok := idx.byID[id]; ok {
			path = p
		} else if s, ok := st.Books[id]; ok && s.Path != "" && notes.ID(read(s.Path)) == id {
			path = s.Path
		}
		if path != "" {
			taken[strings.ToLower(path)] = true
		}
		prev, seen := st.Books[id]
		// Unchanged in WeRead since the last sync, and its note (or, for a
		// book with nothing to write, its lack of one) still in place.
		if !opts.Force && seen && prev.Sort == int64(nb.Sort) && prev.Path == path {
			res.Unchanged++
			continue
		}
		jobs = append(jobs, job{nb, path})
	}

	for i, j := range jobs {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		id := j.nb.ID()
		title := strings.TrimSpace(j.nb.Book.Title)
		if title == "" {
			title = id
		}
		if opts.OnBook != nil {
			opts.OnBook(i, len(jobs), title)
		}
		b, err := fetch(ctx, api, j.nb)
		if err != nil {
			if errors.Is(err, weread.ErrUnauthorized) || errors.Is(err, weread.ErrUpgradeRequired) || ctx.Err() != nil {
				return res, err
			}
			res.Failed = append(res.Failed, BookError{title, err})
			continue
		}
		if b.Title != "" {
			title = b.Title
		}
		path := j.path
		if path == "" {
			path = idx.pathFor(b, taken)
			taken[strings.ToLower(path)] = true
		}
		old := read(path)
		if old == nil && b.Empty() {
			// A book with nothing to write gets no note.
			st.Books[id] = bookState{Sort: int64(j.nb.Sort)}
			res.Unchanged++
			continue
		}
		var next []byte
		if old == nil {
			next = notes.New(b, now())
		} else if next, err = notes.Update(old, b, now()); err != nil {
			res.Failed = append(res.Failed, BookError{title, err})
			continue
		}
		h, _ := b.Counts()
		newHighlights := h - st.Books[id].Highlights
		if old != nil && sameBesidesSync(old, next) {
			res.Unchanged++
		} else {
			if !opts.DryRun {
				if err := writeFile(path, next); err != nil {
					res.Failed = append(res.Failed, BookError{title, err})
					continue
				}
			}
			if old == nil {
				res.Created = append(res.Created, title)
			} else {
				res.Updated = append(res.Updated, title)
			}
			res.NewHighlights += max(newHighlights, 0)
		}
		st.Books[id] = bookState{Path: path, Sort: int64(j.nb.Sort), Highlights: h}
	}
	if !opts.DryRun && opts.StatePath != "" {
		if err := saveState(opts.StatePath, st); err != nil {
			return res, err
		}
	}
	return res, nil
}

// fetch reads a book's details and notes from WeRead.
func fetch(ctx context.Context, api API, nb weread.Notebook) (*notes.Book, error) {
	id := nb.ID()
	marks, markChapters, err := api.Bookmarks(ctx, id)
	if err != nil {
		return nil, err
	}
	reviews, err := api.Reviews(ctx, id)
	if err != nil {
		return nil, err
	}
	chapters, err := api.Chapters(ctx, id)
	if err != nil {
		return nil, err
	}
	// The details and the progress only dress the note: without them it
	// is still right.
	info, err := api.Book(ctx, id)
	if err != nil && fatal(err) {
		return nil, err
	}
	progress, err := api.Progress(ctx, id)
	if err != nil && fatal(err) {
		return nil, err
	}
	return build(id, nb, info, append(chapters, markChapters...), marks, reviews, progress), nil
}

func fatal(err error) bool {
	return errors.Is(err, weread.ErrUnauthorized) || errors.Is(err, weread.ErrUpgradeRequired) ||
		errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

// sameBesidesSync reports whether two versions of a note differ in their
// LastSynced only.
func sameBesidesSync(a, b []byte) bool {
	strip := func(x []byte) []byte {
		var out [][]byte
		for _, l := range bytes.Split(x, []byte("\n")) {
			if !bytes.HasPrefix(l, []byte("LastSynced:")) {
				out = append(out, l)
			}
		}
		return bytes.Join(out, []byte("\n"))
	}
	return bytes.Equal(strip(a), strip(b))
}

// dirIndex is what the notes folder has.
type dirIndex struct {
	dir string
	// byID is the note of each book, by its WeReadID.
	byID map[string]string
	// loose are the notes of no book yet, the user's own.
	loose []string
}

// indexDir reads the WeReadID of every note in dir.
func indexDir(dir string) (*dirIndex, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	idx := &dirIndex{dir: dir, byID: map[string]string{}}
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".md") || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		p := filepath.Join(dir, e.Name())
		if id := notes.ID(head(p)); id != "" {
			if _, dup := idx.byID[id]; !dup {
				idx.byID[id] = p
			}
		} else {
			idx.loose = append(idx.loose, p)
		}
	}
	return idx, nil
}

// pathFor chooses the note of a book that has none yet. It adopts a note
// of the user's named after the book: by its short title or its full
// title, or by the start of its title ("每日斯多葛" for
// "每日斯多葛366次对智慧…"). Else it names a new note after the short
// title, then with the author, then with the book's ID.
func (idx *dirIndex) pathFor(b *notes.Book, taken map[string]bool) string {
	short := FileName(ShortTitle(b.Title))
	if short == "" {
		short = b.ID
	}
	// The user's own note of the book, by its name.
	for _, c := range []string{short, FileName(b.Title)} {
		p := filepath.Join(idx.dir, c+".md")
		if c == "" || taken[strings.ToLower(p)] {
			continue
		}
		if data := read(p); data != nil && notes.ID(data) == "" {
			return p
		}
	}
	if p := idx.prefixNote(b.Title, taken); p != "" {
		return p
	}
	// A new note.
	names := []string{short}
	if b.Author != "" {
		names = append(names, FileName(short+" - "+b.Author))
	}
	for _, c := range names {
		p := filepath.Join(idx.dir, c+".md")
		if !taken[strings.ToLower(p)] && read(p) == nil {
			return p
		}
	}
	return filepath.Join(idx.dir, FileName(short+" "+b.ID)+".md")
}

// minPrefix is the fewest characters of a title a note's name must have
// to be taken for the book's.
const minPrefix = 4

// prefixNote returns the user's note whose name starts the title, the
// longest of them, "" if none.
func (idx *dirIndex) prefixNote(title string, taken map[string]bool) string {
	title = FileName(title)
	best, bestLen := "", 0
	for _, p := range idx.loose {
		if taken[strings.ToLower(p)] {
			continue
		}
		name := strings.TrimSuffix(filepath.Base(p), filepath.Ext(p))
		n := utf8.RuneCountInString(name)
		if n >= minPrefix && n > bestLen && strings.HasPrefix(strings.ToLower(title), strings.ToLower(name)) {
			best, bestLen = p, n
		}
	}
	return best
}

// ShortTitle drops a title's notes: what follows its first "(", "（",
// "[" or "【", when something is left before it. It keeps what follows a
// colon, which may be the subtitle or the title after a series' name
// ("作家榜名著：月亮与六便士").
func ShortTitle(title string) string {
	title = strings.TrimSpace(title)
	cut := len(title)
	for _, sep := range []string{"（", "(", "【", "["} {
		if i := strings.Index(title, sep); i > 0 && i < cut && utf8.RuneCountInString(strings.TrimSpace(title[:i])) >= 2 {
			cut = i
		}
	}
	return strings.TrimSpace(title[:cut])
}

// FileName makes a title a file name: without the characters macOS,
// Windows and Markdown links refuse, and at most 120 characters.
func FileName(title string) string {
	r := strings.NewReplacer("/", "／", "\\", "＼", ":", "：", "*", "＊", "?", "？", `"`, "“", "<", "＜", ">", "＞", "|", "｜",
		"#", "＃", "^", "＾", "[", "［", "]", "］", "\n", " ", "\r", " ", "\t", " ")
	s := strings.Join(strings.Fields(r.Replace(title)), " ")
	s = strings.Trim(s, ". ")
	if utf8.RuneCountInString(s) > 120 {
		s = strings.TrimSpace(string([]rune(s)[:120]))
	}
	return s
}

// read returns a file's content, or nil if it cannot.
func read(path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return b
}

// head returns the first 8 KB of a file: enough for its front matter.
func head(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	buf := make([]byte, 8<<10)
	n, _ := f.Read(buf)
	return buf[:n]
}

// writeFile replaces a file at once, so that iCloud and the note app never
// see half of it.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".shiori-*.tmp")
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
	if fi, err := os.Stat(path); err == nil {
		_ = os.Chmod(tmp.Name(), fi.Mode().Perm())
	} else {
		_ = os.Chmod(tmp.Name(), 0o644)
	}
	return os.Rename(tmp.Name(), path)
}

func loadState(path string) *state {
	st := &state{Books: map[string]bookState{}}
	if data := read(path); data != nil {
		_ = json.Unmarshal(data, st)
		if st.Books == nil {
			st.Books = map[string]bookState{}
		}
	}
	return st
}

func saveState(path string, st *state) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(st, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, data)
}
