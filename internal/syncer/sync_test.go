package syncer

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/youngle316/shiori/internal/notes"
	"github.com/youngle316/shiori/internal/weread"
)

// fake is WeRead with a few books.
type fake struct {
	books    []weread.Notebook
	marks    map[string][]weread.Bookmark
	reviews  map[string][]weread.Review
	chapters map[string][]weread.Chapter
	fail     map[string]error // by book ID, from Bookmarks
	calls    map[string]int   // Bookmarks calls by book ID
}

func (f *fake) Notebooks(context.Context) ([]weread.Notebook, error) { return f.books, nil }
func (f *fake) Book(_ context.Context, id string) (*weread.BookInfo, error) {
	for _, b := range f.books {
		if b.ID() == id {
			return &weread.BookInfo{Title: b.Book.Title, Author: b.Book.Author, Categories: []weread.Category{{Title: "哲学"}}}, nil
		}
	}
	return nil, errors.New("no book")
}
func (f *fake) Chapters(_ context.Context, id string) ([]weread.Chapter, error) {
	return f.chapters[id], nil
}
func (f *fake) Bookmarks(_ context.Context, id string) ([]weread.Bookmark, []weread.Chapter, error) {
	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[id]++
	if err := f.fail[id]; err != nil {
		return nil, nil, err
	}
	return f.marks[id], nil, nil
}
func (f *fake) Reviews(_ context.Context, id string) ([]weread.Review, error) {
	return f.reviews[id], nil
}
func (f *fake) Progress(context.Context, string) (*weread.Progress, error) {
	return nil, &weread.APIError{Code: 1, Msg: "no progress"} // not fatal
}

func newFake() *fake {
	return &fake{
		books: []weread.Notebook{
			{BookID: "1", Sort: 100, Book: weread.BookBrief{Title: "每日斯多葛", Author: "霍利得"}},
			{BookID: "2", Sort: 90, Book: weread.BookBrief{Title: "A/B: Test?", Author: "X"}},
			{BookID: "3", Sort: 80, Book: weread.BookBrief{Title: "Empty"}},
		},
		chapters: map[string][]weread.Chapter{
			"1": {{ChapterUID: 10, ChapterIdx: 2, Title: "第二章", Level: 1}, {ChapterUID: 5, ChapterIdx: 1, Title: "第一章", Level: 1}},
		},
		marks: map[string][]weread.Bookmark{
			"1": {
				{ChapterUID: 10, Range: "50-60", MarkText: "后面的划线"},
				{ChapterUID: 10, Range: "5-9", MarkText: "前面的划线"},
				{ChapterUID: 5, Range: "1-2", MarkText: "第一章划线"},
				{ChapterUID: 99, Range: "1-2", MarkText: "不知道哪章"},
			},
			"2": {{ChapterUID: 1, Range: "1-2", MarkText: "quote"}},
		},
		reviews: map[string][]weread.Review{
			"1": {
				{ReviewID: "a", Type: weread.ReviewThought, ChapterUID: 10, Range: "5-9", Content: "对前面的想法"},
				{ReviewID: "b", Type: weread.ReviewThought, ChapterUID: 5, Range: "30-40", Abstract: "没划线的原文", Content: "单独的想法"},
				{ReviewID: "c", Type: weread.ReviewBook, Content: "整本书评", Star: 100},
			},
		},
	}
}

func setup(t *testing.T) (dir, statePath string) {
	t.Helper()
	root := t.TempDir()
	dir = filepath.Join(root, "Book")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	return dir, filepath.Join(root, "state", "state.json")
}

var clock = func() time.Time { return time.Date(2026, 11, 29, 9, 0, 0, 0, time.UTC) }

func TestRunCreatesNotes(t *testing.T) {
	dir, statePath := setup(t)
	f := newFake()
	res, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 2 || len(res.Failed) != 0 || res.NewHighlights != 5 {
		t.Fatalf("result %+v", res)
	}
	note := string(read(filepath.Join(dir, "每日斯多葛.md")))
	order := []string{"## 第一章", "第一章划线", "💭 单独的想法", "## 第二章", "前面的划线", "💭 对前面的想法", "后面的划线", "## 其他", "不知道哪章", "## 书评", "★★★★★", "整本书评"}
	last := -1
	for _, s := range order {
		i := strings.Index(note, s)
		if i < 0 || i < last {
			t.Fatalf("%q missing or out of order in\n%s", s, note)
		}
		last = i
	}
	if !strings.Contains(note, "> 没划线的原文\n\n💭 单独的想法") {
		t.Errorf("a thought without a highlight lost its passage:\n%s", note)
	}
	if !strings.Contains(note, "tags:\n  - 哲学") || !strings.Contains(note, "Highlights: 4") {
		t.Errorf("front matter:\n%s", note)
	}
	if read(filepath.Join(dir, "A／B： Test？.md")) == nil {
		entries, _ := os.ReadDir(dir)
		t.Errorf("no note for a title with / and :, have %v", entries)
	}
	if read(filepath.Join(dir, "Empty.md")) != nil {
		t.Error("a book without notes got a note")
	}
}

func TestRunIsIncremental(t *testing.T) {
	dir, statePath := setup(t)
	f := newFake()
	opts := Options{Dir: dir, StatePath: statePath, Now: clock}
	if _, err := Run(context.Background(), f, opts); err != nil {
		t.Fatal(err)
	}
	f.calls = nil
	res, err := Run(context.Background(), f, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 0 || res.Unchanged != 3 || len(res.Updated)+len(res.Created) != 0 {
		t.Fatalf("second run fetched %v, result %+v", f.calls, res)
	}

	// A new highlight in book 1 moves its sort.
	f.books[0].Sort = 200
	f.marks["1"] = append(f.marks["1"], weread.Bookmark{ChapterUID: 5, Range: "3-4", MarkText: "新划线"})
	res, err = Run(context.Background(), f, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.calls) != 1 || len(res.Updated) != 1 || res.NewHighlights != 1 {
		t.Fatalf("fetched %v, result %+v", f.calls, res)
	}
	if !strings.Contains(string(read(filepath.Join(dir, "每日斯多葛.md"))), "新划线") {
		t.Error("the new highlight is not in the note")
	}

	// Force refetches everything, and finds nothing to change.
	f.calls = nil
	res, err = Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock, Force: true})
	if err != nil || len(f.calls) != 3 || res.Unchanged != 3 {
		t.Fatalf("force: fetched %v, result %+v, %v", f.calls, res, err)
	}
}

func TestRunAdoptsAndFollowsRenames(t *testing.T) {
	dir, statePath := setup(t)
	hand := "---\nStatus:\n  - 阅读中\n---\n\n我的读后感。\n"
	os.WriteFile(filepath.Join(dir, "每日斯多葛.md"), []byte(hand), 0o644)
	f := newFake()
	opts := Options{Dir: dir, StatePath: statePath, Now: clock}
	res, err := Run(context.Background(), f, opts)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Updated) != 1 || res.Updated[0] != "每日斯多葛" {
		t.Fatalf("result %+v", res)
	}
	note := string(read(filepath.Join(dir, "每日斯多葛.md")))
	if !strings.Contains(note, "我的读后感。\n\n<!-- shiori:start") || !strings.Contains(note, `WeReadID: "1"`) {
		t.Fatalf("adopted note:\n%s", note)
	}

	// The user renames the note; the next sync finds it by its WeReadID.
	os.Rename(filepath.Join(dir, "每日斯多葛.md"), filepath.Join(dir, "Stoic.md"))
	f.books[0].Sort = 300
	f.marks["1"] = append(f.marks["1"], weread.Bookmark{ChapterUID: 5, Range: "3-4", MarkText: "改名后"})
	if _, err := Run(context.Background(), f, opts); err != nil {
		t.Fatal(err)
	}
	if read(filepath.Join(dir, "每日斯多葛.md")) != nil {
		t.Error("made a second note instead of following the rename")
	}
	if !strings.Contains(string(read(filepath.Join(dir, "Stoic.md"))), "改名后") {
		t.Error("the renamed note was not updated")
	}
}

func TestRunNameTakenByAnotherBook(t *testing.T) {
	dir, statePath := setup(t)
	other := "---\nWeReadID: \"77\"\n---\nanother edition\n"
	os.WriteFile(filepath.Join(dir, "每日斯多葛.md"), []byte(other), 0o644)
	if _, err := Run(context.Background(), newFake(), Options{Dir: dir, StatePath: statePath, Now: clock}); err != nil {
		t.Fatal(err)
	}
	if string(read(filepath.Join(dir, "每日斯多葛.md"))) != other {
		t.Error("overwrote another book's note")
	}
	if read(filepath.Join(dir, "每日斯多葛 - 霍利得.md")) == nil {
		t.Error("no note under the second name")
	}
}

func TestRunFailures(t *testing.T) {
	dir, statePath := setup(t)
	f := newFake()
	f.fail = map[string]error{"2": errors.New("timeout")}
	res, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Failed) != 1 || res.Failed[0].Title != "A/B: Test?" || len(res.Created) != 1 {
		t.Fatalf("result %+v", res)
	}
	// The failed book is tried again next time.
	f.fail = nil
	f.calls = nil
	if _, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock}); err != nil {
		t.Fatal(err)
	}
	if f.calls["2"] != 1 || f.calls["1"] != 0 {
		t.Errorf("calls %v", f.calls)
	}

	// An expired key stops the sync.
	f.fail = map[string]error{"1": weread.ErrUnauthorized}
	if _, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock, Force: true}); !errors.Is(err, weread.ErrUnauthorized) {
		t.Errorf("err = %v", err)
	}
	if _, err := Run(context.Background(), f, Options{Dir: filepath.Join(dir, "missing"), Now: clock}); err == nil {
		t.Error("no error for a missing folder")
	}
}

func TestRunDryRun(t *testing.T) {
	dir, statePath := setup(t)
	res, err := Run(context.Background(), newFake(), Options{Dir: dir, StatePath: statePath, Now: clock, DryRun: true})
	if err != nil || len(res.Created) != 2 {
		t.Fatalf("result %+v, %v", res, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 0 {
		t.Errorf("dry run wrote %v", entries)
	}
	if read(statePath) != nil {
		t.Error("dry run saved the state")
	}
}

func TestFileName(t *testing.T) {
	for in, want := range map[string]string{
		"A/B: Test?": "A／B： Test？", "  .hidden ": "hidden", "a\nb  c": "a b c",
		strings.Repeat("长", 130): strings.Repeat("长", 120),
	} {
		if got := FileName(in); got != want {
			t.Errorf("FileName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestBigCover(t *testing.T) {
	if got := bigCover("https://cdn.weread.qq.com/weread/cover/1/s_abc.jpg"); got != "https://cdn.weread.qq.com/weread/cover/1/t7_abc.jpg" {
		t.Error(got)
	}
}

func TestShortTitle(t *testing.T) {
	for in, want := range map[string]string{
		"苏东坡新传（豆瓣评分9.7，全新增订版）":                                      "苏东坡新传",
		"掌控习惯：如何养成好习惯并戒除坏习惯（新版）":                                    "掌控习惯：如何养成好习惯并戒除坏习惯",
		"作家榜名著：月亮与六便士":                                              "作家榜名著：月亮与六便士",
		"TypeScript in 50 Lessons (Stefan Baumgartner) (Z-Library)": "TypeScript in 50 Lessons",
		"每日斯多葛366次对智慧、毅力和生活艺术的沉思":                                   "每日斯多葛366次对智慧、毅力和生活艺术的沉思",
		"（序）开头就是括号":                                                 "（序）开头就是括号",
		"我（一）":                                                      "我（一）",
	} {
		if got := ShortTitle(in); got != want {
			t.Errorf("ShortTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRunAdoptsByTitlePrefix(t *testing.T) {
	dir, statePath := setup(t)
	f := newFake()
	f.books[0].Book.Title = "每日斯多葛366次对智慧、毅力和生活艺术的沉思"
	os.WriteFile(filepath.Join(dir, "每日斯多葛.md"), []byte("---\nAuthor: 霍利得\n---\n我的笔记\n"), 0o644)
	os.WriteFile(filepath.Join(dir, "每日.md"), []byte("another author's\n"), 0o644)
	if _, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(read(filepath.Join(dir, "每日斯多葛.md"))), "<!-- shiori:start") {
		t.Error("did not adopt the note named by the start of the title")
	}
	if string(read(filepath.Join(dir, "每日.md"))) != "another author's\n" {
		t.Error("adopted a note without the book's author")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 3 { // the two notes, and A／B： Test？
		t.Errorf("files %v", entries)
	}
}

func TestPrefixNeedsWordEndAndAuthor(t *testing.T) {
	dir, statePath := setup(t)
	f := &fake{books: []weread.Notebook{{BookID: "1", Sort: 1, Book: weread.BookBrief{Title: "Planet Earth", Author: "Alastair Fothergill"}}},
		marks: map[string][]weread.Bookmark{"1": {{ChapterUID: 1, Range: "1-2", MarkText: "q"}}}}
	plan := "---\nAuthor: Alastair Fothergill\n---\nmy plan\n"
	os.WriteFile(filepath.Join(dir, "Plan.md"), []byte(plan), 0o644)
	if _, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock}); err != nil {
		t.Fatal(err)
	}
	if string(read(filepath.Join(dir, "Plan.md"))) != plan {
		t.Error("Plan.md was taken for Planet Earth")
	}
	if !wordEnd("planet", " earth") || wordEnd("plan", "et earth") || !wordEnd("每日斯多葛", "366次") {
		t.Error("wordEnd")
	}
	if !sameAuthor("莱恩·霍利得，史提芬·汉赛蒙", "莱恩·霍利得 史提芬·汉赛蒙") || !sameAuthor("[美]卡尔·纽波特", "卡尔·纽波特") ||
		sameAuthor("", "x") || sameAuthor("Ann Lee", "Bob Lee") {
		t.Error("sameAuthor")
	}
}

func TestRunSkipsUnreadableNotes(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads everything")
	}
	dir, statePath := setup(t)
	p := filepath.Join(dir, "每日斯多葛.md")
	os.WriteFile(p, []byte("---\nAuthor: 霍利得\n---\nprivate\n"), 0o644)
	os.Chmod(p, 0o000)
	defer os.Chmod(p, 0o644)
	res, err := Run(context.Background(), newFake(), Options{Dir: dir, StatePath: statePath, Now: clock})
	if err != nil {
		t.Fatal(err)
	}
	os.Chmod(p, 0o644)
	if string(read(p)) != "---\nAuthor: 霍利得\n---\nprivate\n" {
		t.Fatal("overwrote a note it could not read")
	}
	if len(res.Created) != 2 { // under another name
		t.Errorf("result %+v", res)
	}
}

func TestRunNewFolderIgnoresTheOld(t *testing.T) {
	dir, statePath := setup(t)
	f := newFake()
	if _, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock}); err != nil {
		t.Fatal(err)
	}
	before := string(read(filepath.Join(dir, "每日斯多葛.md")))
	other := filepath.Join(filepath.Dir(dir), "Other")
	os.Mkdir(other, 0o755)
	f.books[0].Sort = 999
	f.marks["1"] = append(f.marks["1"], weread.Bookmark{ChapterUID: 5, Range: "3-4", MarkText: "新的"})
	res, err := Run(context.Background(), f, Options{Dir: other, StatePath: statePath, Now: clock})
	if err != nil || len(res.Created) != 2 {
		t.Fatalf("result %+v, %v", res, err)
	}
	if string(read(filepath.Join(dir, "每日斯多葛.md"))) != before {
		t.Error("wrote into the old folder")
	}
	if !strings.Contains(string(read(filepath.Join(other, "每日斯多葛.md"))), "新的") {
		t.Error("no note in the new folder")
	}
}

func TestRunLongTitlesNeverCollide(t *testing.T) {
	dir, statePath := setup(t)
	long := strings.Repeat("长", 130)
	f := &fake{books: []weread.Notebook{
		{BookID: "1", Sort: 2, Book: weread.BookBrief{Title: long, Author: "甲"}},
		{BookID: "2", Sort: 1, Book: weread.BookBrief{Title: long, Author: "甲"}},
		{BookID: "3", Sort: 0, Book: weread.BookBrief{Title: long + "又", Author: "甲"}},
	}, marks: map[string][]weread.Bookmark{
		"1": {{ChapterUID: 1, Range: "1-2", MarkText: "one"}},
		"2": {{ChapterUID: 1, Range: "1-2", MarkText: "two"}},
		"3": {{ChapterUID: 1, Range: "1-2", MarkText: "three"}},
	}}
	res, err := Run(context.Background(), f, Options{Dir: dir, StatePath: statePath, Now: clock})
	if err != nil || len(res.Created) != 3 || len(res.Failed) != 0 {
		t.Fatalf("result %+v, %v", res, err)
	}
	ids := map[string]bool{}
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if n := utf8.RuneCountInString(strings.TrimSuffix(e.Name(), ".md")); n > maxName {
			t.Errorf("%d characters: %s", n, e.Name())
		}
		ids[notesID(filepath.Join(dir, e.Name()))] = true
	}
	if len(entries) != 3 || len(ids) != 3 {
		t.Errorf("%d notes for %d books", len(entries), len(ids))
	}
}

func notesID(p string) string { return notes.ID(read(p)) }

func TestBuildClampsStars(t *testing.T) {
	b := build("1", weread.Notebook{}, nil, nil, nil, []weread.Review{{ReviewID: "r", Type: weread.ReviewBook, Content: "x", Star: 999}}, nil)
	if b.Reviews[0].Stars != 5 {
		t.Errorf("stars %d", b.Reviews[0].Stars)
	}
}
