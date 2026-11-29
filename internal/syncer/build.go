package syncer

import (
	"cmp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/youngle316/shiori/internal/notes"
	"github.com/youngle316/shiori/internal/weread"
)

// otherChapter is where notes go whose chapter WeRead does not name.
const otherChapter = "其他"

// build makes what a note shows of a book from what WeRead returned.
func build(id string, nb weread.Notebook, info *weread.BookInfo, chapters []weread.Chapter,
	marks []weread.Bookmark, reviews []weread.Review, progress *weread.Progress) *notes.Book {
	b := &notes.Book{
		ID:     id,
		Title:  nb.Book.Title,
		Author: nb.Book.Author,
		Cover:  nb.Book.Cover,
		URL:    cmp.Or(nb.Book.ReaderLink, weread.ReaderURL(id)),
	}
	for _, c := range nb.Book.Categories {
		if t := strings.TrimSpace(c.Title); t != "" && !slices.Contains(b.Categories, t) {
			b.Categories = append(b.Categories, t)
		}
	}
	if info != nil {
		b.Title = cmp.Or(info.Title, b.Title)
		b.Author = cmp.Or(info.Author, b.Author)
		b.Cover = cmp.Or(info.Cover, b.Cover)
		for _, c := range info.Categories {
			if t := strings.TrimSpace(c.Title); t != "" && !slices.Contains(b.Categories, t) && len(nb.Book.Categories) == 0 {
				b.Categories = append(b.Categories, t)
			}
		}
		if len(b.Categories) == 0 && strings.TrimSpace(info.Category) != "" {
			b.Categories = []string{strings.TrimSpace(info.Category)}
		}
	}
	b.Cover = bigCover(b.Cover)
	b.Progress = int(min(max(nb.ReadingProgress, 0), 100))
	if progress != nil {
		b.Progress = int(min(max(progress.Percent, 0), 100))
		b.Finished = progress.Finished()
	}
	if nb.MarkedStatus == weread.MarkedFinished {
		b.Finished = true
	}
	if b.Finished {
		b.Progress = 100
	}

	// The chapters, in reading order.
	type chapter struct {
		idx     int64
		title   string
		level   int
		entries []entry
	}
	byUID := map[int64]*chapter{}
	for _, c := range chapters {
		uid := int64(c.ChapterUID)
		if ch := byUID[uid]; ch != nil {
			ch.title = cmp.Or(ch.title, c.Title)
			continue
		}
		byUID[uid] = &chapter{idx: int64(c.ChapterIdx), title: c.Title, level: int(c.Level)}
	}
	chapterOf := func(uid int64) *chapter {
		if ch := byUID[uid]; ch != nil {
			return ch
		}
		ch := &chapter{idx: 1 << 62, title: otherChapter, level: 1}
		byUID[uid] = ch
		return ch
	}

	// Highlights, with the thoughts on them.
	type key struct {
		uid int64
		rng string
	}
	type at struct {
		ch *chapter
		i  int
	}
	byRange := map[key]at{}
	for _, m := range marks {
		text := strings.TrimSpace(m.MarkText)
		if text == "" {
			continue
		}
		ch := chapterOf(int64(m.ChapterUID))
		ch.entries = append(ch.entries, entry{start: rangeStart(m.Range), created: int64(m.CreateTime), Entry: notes.Entry{
			Quote:   text,
			Created: unix(m.CreateTime),
		}})
		if m.Range != "" {
			byRange[key{int64(m.ChapterUID), m.Range}] = at{ch, len(ch.entries) - 1}
		}
	}

	var standalone []struct {
		uid int64
		e   entry
	}
	for _, r := range reviews {
		content := strings.TrimSpace(r.Content)
		switch int(r.Type) {
		case weread.ReviewBook:
			if content != "" {
				b.Reviews = append(b.Reviews, notes.Review{Content: content, Stars: min(max(int(r.Star)/20, 0), 5), Created: unix(r.CreateTime)})
			}
		case weread.ReviewThought:
			if content == "" {
				continue
			}
			if a, ok := byRange[key{int64(r.ChapterUID), r.Range}]; r.Range != "" && ok {
				e := &a.ch.entries[a.i]
				if e.Thought != "" {
					e.Thought += "\n\n"
				}
				e.Thought += content
				continue
			}
			standalone = append(standalone, struct {
				uid int64
				e   entry
			}{int64(r.ChapterUID), entry{start: rangeStart(r.Range), created: int64(r.CreateTime), Entry: notes.Entry{
				Quote: strings.TrimSpace(r.Abstract), Passage: true, Thought: content, Created: unix(r.CreateTime),
			}}})
		}
	}
	for _, s := range standalone {
		ch := chapterOf(s.uid)
		ch.entries = append(ch.entries, s.e)
	}
	slices.SortFunc(b.Reviews, func(x, y notes.Review) int { return x.Created.Compare(y.Created) })

	list := make([]*chapter, 0, len(byUID))
	for _, ch := range byUID {
		if len(ch.entries) > 0 {
			list = append(list, ch)
		}
	}
	slices.SortStableFunc(list, func(x, y *chapter) int {
		return cmp.Or(cmp.Compare(x.idx, y.idx), strings.Compare(x.title, y.title))
	})
	for _, ch := range list {
		slices.SortStableFunc(ch.entries, func(x, y entry) int {
			return cmp.Or(cmp.Compare(x.start, y.start), cmp.Compare(x.created, y.created))
		})
		s := notes.Section{Title: cmp.Or(strings.TrimSpace(ch.title), otherChapter), Level: max(ch.level, 1)}
		for _, e := range ch.entries {
			s.Entries = append(s.Entries, e.Entry)
		}
		b.Sections = append(b.Sections, s)
	}
	return b
}

// entry is a notes.Entry with where it is in its chapter.
type entry struct {
	notes.Entry
	start   int64
	created int64
}

// rangeStart is where a "start-end" range starts; ranges WeRead leaves
// out sort last.
func rangeStart(r string) int64 {
	s, _, _ := strings.Cut(r, "-")
	n, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return 1 << 62
	}
	return n
}

func unix(t weread.Int) time.Time {
	if t <= 0 {
		return time.Time{}
	}
	return time.Unix(int64(t), 0)
}

// bigCover asks for the large cover in place of the small one WeRead
// lists ("…/s_xxx.jpg" → "…/t7_xxx.jpg").
func bigCover(u string) string {
	i := strings.LastIndex(u, "/s_")
	if i < 0 {
		return u
	}
	return u[:i] + "/t7_" + u[i+3:]
}
