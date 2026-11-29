// Package syncer brings the notes in a folder up to date with the user's
// WeRead highlights and thoughts: one Markdown note per book.
package syncer

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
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
	for _, p := range idx.unreadable {
		taken[strings.ToLower(p)] = true
	}
	for _, p := range idx.byID {
		taken[strings.ToLower(p)] = true
	}
	for _, nb := range books {
		id := nb.ID()
		if opts.Book != "" && id != opts.Book {
			continue
		}
		path := ""
		if p, ok := idx.byID[id]; ok {
			path = p
		} else if s, ok := st.Books[id]; ok && s.Path != "" && inDir(opts.Dir, s.Path) && notes.ID(read(s.Path)) == id {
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

	// Whatever ends the sync, it remembers what it wrote.
	save := func() error {
		if opts.DryRun || opts.StatePath == "" {
			return nil
		}
		return saveState(opts.StatePath, st)
	}
	for i, j := range jobs {
		if err := ctx.Err(); err != nil {
			return res, errors.Join(err, save())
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
			if fatal(err) || ctx.Err() != nil {
				return res, errors.Join(err, save())
			}
			res.Failed = append(res.Failed, BookError{title, err})
			continue
		}
		if b.Title != "" {
			title = b.Title
		}
		path := j.path
		if path == "" {
			if path = idx.pathFor(b, taken); path == "" {
				res.Failed = append(res.Failed, BookError{title, errors.New("no free file name")})
				continue
			}
			taken[strings.ToLower(path)] = true
		}
		// Not while the whiteboard saves the same note.
		notes.Mu.Lock()
		old, err := readNote(path)
		if err != nil {
			// Never take a note it cannot read for a missing one.
			res.Failed = append(res.Failed, BookError{title, err})
			notes.Mu.Unlock()
			continue
		}
		if old == nil && b.Empty() {
			// A book with nothing to write gets no note.
			st.Books[id] = bookState{Sort: int64(j.nb.Sort)}
			res.Unchanged++
			notes.Mu.Unlock()
			continue
		}
		var next []byte
		if old == nil {
			next = notes.New(b, now())
		} else if next, err = notes.Update(old, b, now()); err != nil {
			res.Failed = append(res.Failed, BookError{title, err})
			notes.Mu.Unlock()
			continue
		}
		h, _ := b.Counts()
		newHighlights := h - st.Books[id].Highlights
		if old != nil && sameBesidesSync(old, next) {
			res.Unchanged++
		} else {
			if !opts.DryRun {
				if err := writeNote(path, next, old == nil); err != nil {
					res.Failed = append(res.Failed, BookError{title, err})
					notes.Mu.Unlock()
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
		notes.Mu.Unlock()
		st.Books[id] = bookState{Path: path, Sort: int64(j.nb.Sort), Highlights: h}
	}
	if err := save(); err != nil {
		return res, err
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
	// unreadable are the notes Shiori could not read: it never writes them.
	unreadable []string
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
		h, err := head(p)
		if err != nil {
			idx.unreadable = append(idx.unreadable, p)
			continue
		}
		if id := notes.ID(h); id != "" {
			if _, dup := idx.byID[id]; !dup {
				idx.byID[id] = p
			}
		} else {
			idx.loose = append(idx.loose, p)
		}
	}
	return idx, nil
}

// inDir reports whether path is a note right in dir.
func inDir(dir, path string) bool {
	return filepath.Clean(filepath.Dir(path)) == filepath.Clean(dir)
}

// maxName is the longest file name Shiori writes, in characters, without
// ".md".
const maxName = 120

// pathFor chooses the note of a book that has none yet. It adopts a note
// of the user's named after the book: by its short title or its full
// title, or by the start of its title when the note names the same author
// ("每日斯多葛" for "每日斯多葛366次对智慧…"). Else it names a new note
// after the short title, then with the author, then with the book's ID,
// then with a number: never a file that exists or another book has.
func (idx *dirIndex) pathFor(b *notes.Book, taken map[string]bool) string {
	short := FileName(ShortTitle(b.Title))
	if short == "" {
		short = FileName(b.ID)
	}
	// The user's own note of the book, by its name.
	for _, c := range []string{short, FileName(b.Title)} {
		p := filepath.Join(idx.dir, c+".md")
		if c == "" || taken[strings.ToLower(p)] {
			continue
		}
		if data, err := readNote(p); err == nil && data != nil && notes.ID(data) == "" {
			return p
		}
	}
	if p := idx.prefixNote(b, taken); p != "" {
		return p
	}
	// A new note.
	names := []string{short}
	if b.Author != "" {
		names = append(names, nameWith(short, " - "+b.Author))
	}
	names = append(names, nameWith(short, " "+b.ID))
	for n := 2; n < 1000; n++ {
		names = append(names, nameWith(short, " "+b.ID+" "+strconv.Itoa(n)))
	}
	for _, c := range names {
		p := filepath.Join(idx.dir, c+".md")
		if taken[strings.ToLower(p)] {
			continue
		}
		if _, err := os.Lstat(p); errors.Is(err, os.ErrNotExist) {
			return p
		}
	}
	return ""
}

// nameWith is name with suffix, the name shortened to leave the suffix room.
func nameWith(name, suffix string) string {
	suffix = FileName("x" + suffix)[1:]
	room := maxName - utf8.RuneCountInString(suffix)
	if r := []rune(name); len(r) > room {
		name = strings.TrimSpace(string(r[:max(room, 1)]))
	}
	return name + suffix
}

// prefixNote returns the user's note whose name starts the book's title
// and whose Author names one of its authors, the longest of them, "" if
// none. A Latin name must end at a word's end: "Plan" is not "Planet".
func (idx *dirIndex) prefixNote(b *notes.Book, taken map[string]bool) string {
	title := strings.ToLower(FileName(b.Title))
	best, bestLen := "", 0
	for _, p := range idx.loose {
		if taken[strings.ToLower(p)] {
			continue
		}
		name := strings.ToLower(strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))
		n := utf8.RuneCountInString(name)
		if n < minPrefix || n <= bestLen || !strings.HasPrefix(title, name) || !wordEnd(name, title[len(name):]) {
			continue
		}
		data, err := readNote(p)
		if err != nil || data == nil || notes.ID(data) != "" || !sameAuthor(notes.Author(data), b.Author) {
			continue
		}
		best, bestLen = p, n
	}
	return best
}

// minPrefix is the fewest characters of a title a note's name must have
// to be taken for the book's.
const minPrefix = 2

// wordEnd reports whether a name that rest follows in a title ends a word.
func wordEnd(name, rest string) bool {
	last, _ := utf8.DecodeLastRuneInString(name)
	next, _ := utf8.DecodeRuneInString(rest)
	if rest == "" || last >= utf8.RuneSelf || next >= utf8.RuneSelf {
		return true
	}
	return !isAlnum(last) || !isAlnum(next)
}

func isAlnum(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9'
}

// sameAuthor reports whether a note's Author and the book's share an
// author: "莱恩·霍利得，史提芬·汉赛蒙" and "莱恩·霍利得 史提芬·汉赛蒙" do.
func sameAuthor(note, book string) bool {
	names := func(s string) []string {
		s = strings.ToLower(s)
		for _, c := range []string{"·", "•", "."} {
			s = strings.ReplaceAll(s, c, "")
		}
		// Spaces part Chinese names, but are inside Latin ones.
		seps := "　,，、;；/&[]［］()（）"
		for _, r := range s {
			if r >= utf8.RuneSelf && r != '　' {
				seps += " "
				break
			}
		}
		var out []string
		for _, n := range strings.FieldsFunc(s, func(r rune) bool { return strings.ContainsRune(seps, r) }) {
			if n = strings.TrimSpace(n); n != "" {
				out = append(out, n)
			}
		}
		return out
	}
	bookNames := names(book)
	for _, n := range names(note) {
		for _, b := range bookNames {
			if utf8.RuneCountInString(n) >= 2 && n == b {
				return true
			}
		}
	}
	return false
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
// Windows and Markdown links refuse, and at most maxName characters.
func FileName(title string) string {
	r := strings.NewReplacer("/", "／", "\\", "＼", ":", "：", "*", "＊", "?", "？", `"`, "“", "<", "＜", ">", "＞", "|", "｜",
		"#", "＃", "^", "＾", "[", "［", "]", "］", "\n", " ", "\r", " ", "\t", " ")
	s := strings.Join(strings.Fields(r.Replace(title)), " ")
	s = strings.Trim(s, ". ")
	if utf8.RuneCountInString(s) > maxName {
		s = strings.TrimSpace(string([]rune(s)[:maxName]))
	}
	return s
}

// readNote returns a note's content, nil if there is none, or why it
// could not read it: an iCloud file not downloaded, a permission.
func readNote(path string) ([]byte, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	return b, err
}

// read returns a file's content, or nil if it cannot.
func read(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}

// head returns the first 8 KB of a file: enough for its front matter.
func head(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, 8<<10)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, err
	}
	return buf[:n], nil
}

// writeNote writes a note; a new one only where no file has appeared
// since Shiori looked.
func writeNote(path string, data []byte, create bool) error {
	if create {
		if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("%s appeared during the sync", filepath.Base(path))
		}
	}
	return writeFile(path, data)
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
