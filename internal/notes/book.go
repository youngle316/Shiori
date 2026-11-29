// Package notes writes a book's WeRead highlights and thoughts into a
// Markdown note, and keeps them up to date without touching what the user
// wrote around them.
//
// Shiori owns only the part of a note between its two markers, and a few
// properties of the front matter. Everything else is the user's.
package notes

import "time"

// Book is what a note shows of a book.
type Book struct {
	ID         string
	Title      string
	Author     string
	Cover      string
	URL        string
	Categories []string
	// Progress is 0 to 100.
	Progress int
	Finished bool
	Sections []Section
	Reviews  []Review
}

// Section is a chapter with notes.
type Section struct {
	Title string
	// Level is the chapter's depth, 1 at the top.
	Level   int
	Entries []Entry
}

// Entry is a highlight, with the user's thought on it, or a thought on a
// passage they did not highlight.
type Entry struct {
	Quote string
	// Passage is set when Quote is the passage of a thought, not a
	// highlight.
	Passage bool
	Thought string
	Created time.Time
}

// Review is the user's review of the whole book.
type Review struct {
	Content string
	// Stars is 0 (none) to 5.
	Stars   int
	Created time.Time
}

// Counts returns how many highlights and thoughts the book has.
func (b *Book) Counts() (highlights, thoughts int) {
	for _, s := range b.Sections {
		for _, e := range s.Entries {
			if e.Quote != "" && !e.Passage {
				highlights++
			}
			if e.Thought != "" {
				thoughts++
			}
		}
	}
	return highlights, thoughts + len(b.Reviews)
}

// Empty reports whether the book has nothing to write.
func (b *Book) Empty() bool {
	h, t := b.Counts()
	return h == 0 && t == 0
}
