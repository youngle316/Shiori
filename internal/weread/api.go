package weread

import (
	"context"
	"errors"
	"fmt"
)

// BookBrief is the part of a book the lists carry.
type BookBrief struct {
	BookID ID     `json:"bookId"`
	Title  string `json:"title"`
	Author string `json:"author"`
	Cover  string `json:"cover"`
	// ReaderLink is the book's page in the web reader.
	ReaderLink string     `json:"readerLink"`
	Categories []Category `json:"categories"`
}

// Notebook is a book the user has notes in.
type Notebook struct {
	BookID ID        `json:"bookId"`
	Book   BookBrief `json:"book"`
	// Sort is when its notes last changed (Unix seconds); the list is
	// ordered by it, newest first.
	Sort Int `json:"sort"`
	// NoteCount is the number of highlights, ReviewCount of thoughts and
	// reviews.
	NoteCount     Int `json:"noteCount"`
	ReviewCount   Int `json:"reviewCount"`
	BookmarkCount Int `json:"bookmarkCount"`
	// ReadingProgress is 0 to 100.
	ReadingProgress Int `json:"readingProgress"`
	// MarkedStatus is MarkedFinished once the user marked the book read.
	MarkedStatus Int `json:"markedStatus"`
}

// MarkedFinished is the MarkedStatus of a book the user has finished.
const MarkedFinished = 4

// ID returns the book's ID.
func (n Notebook) ID() string {
	if n.BookID != "" {
		return string(n.BookID)
	}
	return string(n.Book.BookID)
}

// maxPages bounds the pagination loops, against a cursor that never ends.
const maxPages = 1000

// Notebooks returns every book the user has notes in.
func (c *Client) Notebooks(ctx context.Context) ([]Notebook, error) {
	var all []Notebook
	seen := map[string]bool{}
	cursors := map[Int]bool{}
	params := map[string]any{"count": 300}
	for range maxPages {
		var page struct {
			Books   []Notebook `json:"books"`
			HasMore Int        `json:"hasMore"`
		}
		if err := c.call(ctx, "/user/notebooks", params, &page); err != nil {
			return nil, err
		}
		for _, b := range page.Books {
			id := b.ID()
			if id == "" {
				return nil, errors.New("weread: a notebook without a book ID")
			}
			if !seen[id] {
				seen[id] = true
				all = append(all, b)
			}
		}
		if page.HasMore != 1 {
			return all, nil
		}
		if len(page.Books) == 0 {
			return nil, errors.New("weread: notebooks: more pages promised but none sent")
		}
		next := page.Books[len(page.Books)-1].Sort
		if cursors[next] {
			return nil, errors.New("weread: notebooks: the page cursor repeats")
		}
		cursors[next] = true
		params = map[string]any{"count": 300, "lastSort": int64(next)}
	}
	return nil, errors.New("weread: notebooks: too many pages")
}

// Category is one of a book's categories.
type Category struct {
	Title string `json:"title"`
}

// BookInfo is a book's details.
type BookInfo struct {
	BookID      ID         `json:"bookId"`
	Title       string     `json:"title"`
	Author      string     `json:"author"`
	Translator  string     `json:"translator"`
	Cover       string     `json:"cover"`
	Intro       string     `json:"intro"`
	Category    string     `json:"category"`
	Categories  []Category `json:"categories"`
	Publisher   string     `json:"publisher"`
	PublishTime string     `json:"publishTime"`
	ISBN        string     `json:"isbn"`
}

// Book returns a book's details.
func (c *Client) Book(ctx context.Context, bookID string) (*BookInfo, error) {
	var b BookInfo
	if err := c.call(ctx, "/book/info", map[string]any{"bookId": bookID}, &b); err != nil {
		return nil, err
	}
	return &b, nil
}

// Chapter is a chapter of a book.
type Chapter struct {
	ChapterUID Int    `json:"chapterUid"`
	ChapterIdx Int    `json:"chapterIdx"`
	Title      string `json:"title"`
	// Level is the depth in the table of contents, 1 at the top.
	Level Int `json:"level"`
}

// Chapters returns a book's table of contents.
func (c *Client) Chapters(ctx context.Context, bookID string) ([]Chapter, error) {
	var r struct {
		Chapters []Chapter `json:"chapters"`
		// Updated is where the older answer kept them.
		Updated []Chapter `json:"updated"`
		Data    []struct {
			Updated []Chapter `json:"updated"`
		} `json:"data"`
	}
	if err := c.call(ctx, "/book/chapterinfo", map[string]any{"bookId": bookID}, &r); err != nil {
		return nil, err
	}
	switch {
	case len(r.Chapters) > 0:
		return r.Chapters, nil
	case len(r.Updated) > 0:
		return r.Updated, nil
	case len(r.Data) > 0:
		return r.Data[0].Updated, nil
	}
	return nil, nil
}

// Bookmark is a highlight (划线).
type Bookmark struct {
	BookmarkID ID     `json:"bookmarkId"`
	ChapterUID Int    `json:"chapterUid"`
	MarkText   string `json:"markText"`
	// Range is the highlight's place in its chapter, "start-end".
	Range      string `json:"range"`
	ColorStyle Int    `json:"colorStyle"`
	CreateTime Int    `json:"createTime"`
}

// Bookmarks returns a book's highlights, and the chapters it names.
func (c *Client) Bookmarks(ctx context.Context, bookID string) ([]Bookmark, []Chapter, error) {
	var r struct {
		Updated  []Bookmark `json:"updated"`
		Chapters []Chapter  `json:"chapters"`
	}
	if err := c.call(ctx, "/book/bookmarklist", map[string]any{"bookId": bookID}, &r); err != nil {
		return nil, nil, err
	}
	return r.Updated, r.Chapters, nil
}

// Review types.
const (
	// ReviewThought is a thought (想法) on a passage.
	ReviewThought = 1
	// ReviewBook is a review of the whole book (书评).
	ReviewBook = 4
)

// Review is a thought on a passage, or a review of the book.
type Review struct {
	ReviewID   ID  `json:"reviewId"`
	Type       Int `json:"type"`
	ChapterUID Int `json:"chapterUid"`
	// Abstract is the passage the thought is about.
	Abstract   string `json:"abstract"`
	Content    string `json:"content"`
	Range      string `json:"range"`
	CreateTime Int    `json:"createTime"`
	// Star is a book review's rating, 0 for none (20, 40, … 100).
	Star  Int    `json:"star"`
	Title string `json:"title"`
}

// Reviews returns the user's thoughts and reviews of a book.
func (c *Client) Reviews(ctx context.Context, bookID string) ([]Review, error) {
	var all []Review
	seen := map[string]bool{}
	cursors := map[Int]bool{}
	var synckey Int
	for range maxPages {
		cursors[synckey] = true
		var page struct {
			Reviews []struct {
				ReviewID ID     `json:"reviewId"`
				Review   Review `json:"review"`
			} `json:"reviews"`
			HasMore    Int `json:"hasMore"`
			Synckey    Int `json:"synckey"`
			TotalCount Int `json:"totalCount"`
		}
		params := map[string]any{"bookid": bookID, "synckey": int64(synckey)}
		if err := c.call(ctx, "/review/list/mine", params, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Reviews {
			r := item.Review
			if r.ReviewID == "" {
				r.ReviewID = item.ReviewID
			}
			if r.ReviewID == "" {
				return nil, errors.New("weread: a review without an ID")
			}
			if !seen[string(r.ReviewID)] {
				seen[string(r.ReviewID)] = true
				all = append(all, r)
			}
		}
		if page.HasMore != 1 {
			if int(page.TotalCount) > len(all) {
				return nil, fmt.Errorf("weread: reviews: got %d of %d", len(all), page.TotalCount)
			}
			return all, nil
		}
		if len(page.Reviews) == 0 || cursors[page.Synckey] {
			return nil, errors.New("weread: reviews: the page cursor repeats")
		}
		synckey = page.Synckey
	}
	return nil, errors.New("weread: reviews: too many pages")
}

// Progress is how far the user has read a book.
type Progress struct {
	// Percent is 0 to 100.
	Percent Int `json:"progress"`
	// FinishTime is when they finished it (Unix seconds), 0 if not.
	FinishTime Int `json:"finishTime"`
	// UpdateTime is when they last read it (Unix seconds).
	UpdateTime Int `json:"updateTime"`
	// ReadingTime is how long they have read it, in seconds.
	ReadingTime Int `json:"readingTime"`
}

// Finished reports whether the user has finished the book.
func (p Progress) Finished() bool { return p.FinishTime > 0 || p.Percent >= 100 }

// Progress returns how far the user has read a book.
func (c *Client) Progress(ctx context.Context, bookID string) (*Progress, error) {
	var r struct {
		Book Progress `json:"book"`
	}
	if err := c.call(ctx, "/book/getprogress", map[string]any{"bookId": bookID}, &r); err != nil {
		return nil, err
	}
	return &r.Book, nil
}
