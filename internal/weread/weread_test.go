package weread

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The values the obsidian-weread-plugin's encoder gives.
func TestReaderURL(t *testing.T) {
	for id, want := range map[string]string{
		"26785321":         "eac32a007198b629eac60e4",
		"3300012345":       "1d6322f0813ab6b52g015239",
		"CB_3300012345678": "55d42482043425f33333030303132333435363738503",
		"812443":           "47532ac05c659b47554a825",
	} {
		if got := ReaderURL(id); got != "https://weread.qq.com/web/reader/"+want {
			t.Errorf("ReaderURL(%q) = %s, want …/%s", id, got, want)
		}
	}
}

// server answers each api_name with the function for it.
func server(t *testing.T, apis map[string]func(params map[string]any) any) *Client {
	t.Helper()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer wrk-test" {
			t.Errorf("Authorization = %q", got)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if body["skill_version"] != SkillVersion {
			t.Errorf("skill_version = %v", body["skill_version"])
		}
		api, _ := body["api_name"].(string)
		fn := apis[api]
		if fn == nil {
			t.Errorf("unexpected api %q", api)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(fn(body))
	}))
	t.Cleanup(s.Close)
	return &Client{Key: " wrk-test\n", URL: s.URL}
}

func TestNotebooksPages(t *testing.T) {
	var cursors []any
	c := server(t, map[string]func(map[string]any) any{
		"/user/notebooks": func(p map[string]any) any {
			cursors = append(cursors, p["lastSort"])
			if p["lastSort"] == nil {
				return map[string]any{"hasMore": 1, "books": []any{
					map[string]any{"bookId": "1", "sort": 300, "book": map[string]any{"title": "A"}},
					map[string]any{"book": map[string]any{"bookId": 2, "title": "B"}, "sort": "200"},
				}}
			}
			return map[string]any{"hasMore": 0, "books": []any{
				map[string]any{"bookId": "2", "sort": 200}, // repeated across pages
				map[string]any{"bookId": "3", "sort": 100, "bookmarkCount": 4},
			}}
		},
	})
	got, err := c.Notebooks(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 || got[0].ID() != "1" || got[1].ID() != "2" || got[2].ID() != "3" {
		t.Fatalf("got %+v", got)
	}
	if got[1].Sort != 200 || got[2].BookmarkCount != 4 || got[0].Book.Title != "A" {
		t.Errorf("fields: %+v", got)
	}
	if len(cursors) != 2 || cursors[1] != float64(200) {
		t.Errorf("cursors %v", cursors)
	}
}

func TestNotebooksCursorLoop(t *testing.T) {
	c := server(t, map[string]func(map[string]any) any{
		"/user/notebooks": func(map[string]any) any {
			return map[string]any{"hasMore": 1, "books": []any{map[string]any{"bookId": "1", "sort": 5}}}
		},
	})
	if _, err := c.Notebooks(context.Background()); err == nil {
		t.Fatal("no error for a cursor that repeats")
	}
}

func TestReviewsPagesAndCount(t *testing.T) {
	c := server(t, map[string]func(map[string]any) any{
		"/review/list/mine": func(p map[string]any) any {
			if p["bookid"] != "9" {
				t.Errorf("bookid %v", p["bookid"])
			}
			if p["synckey"] == float64(0) {
				return map[string]any{"hasMore": 1, "synckey": 77, "totalCount": 2, "reviews": []any{
					map[string]any{"reviewId": "r1", "review": map[string]any{"type": 1, "content": "think", "abstract": "passage", "chapterUid": 3, "range": "10-20"}},
				}}
			}
			return map[string]any{"hasMore": 0, "totalCount": 2, "reviews": []any{
				map[string]any{"review": map[string]any{"reviewId": "r2", "type": 4, "content": "good book", "star": 80}},
			}}
		},
	})
	got, err := c.Reviews(context.Background(), "9")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ReviewID != "r1" || got[0].Abstract != "passage" || got[1].Type != ReviewBook || got[1].Star != 80 {
		t.Fatalf("got %+v", got)
	}
}

func TestReviewsIncomplete(t *testing.T) {
	c := server(t, map[string]func(map[string]any) any{
		"/review/list/mine": func(map[string]any) any {
			return map[string]any{"hasMore": 0, "totalCount": 5, "reviews": []any{}}
		},
	})
	if _, err := c.Reviews(context.Background(), "9"); err == nil {
		t.Fatal("no error when fewer reviews came than the total")
	}
}

func TestErrors(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		answer any
		want   func(error) bool
	}{
		"api error": {map[string]any{"errcode": 1001, "errmsg": "boom"}, func(err error) bool {
			var e *APIError
			return errors.As(err, &e) && e.Code == 1001 && e.Msg == "boom"
		}},
		"expired": {map[string]any{"errcode": -2012}, func(err error) bool { return errors.Is(err, ErrUnauthorized) }},
		"upgrade": {map[string]any{"upgrade_info": map[string]any{"latest_version": "2.0.0"}}, func(err error) bool { return errors.Is(err, ErrUpgradeRequired) }},
	} {
		t.Run(name, func(t *testing.T) {
			c := server(t, map[string]func(map[string]any) any{"/book/info": func(map[string]any) any { return tc.answer }})
			_, err := c.Book(ctx, "1")
			if !tc.want(err) {
				t.Errorf("err = %v", err)
			}
		})
	}
	if _, err := (&Client{}).Book(ctx, "1"); !errors.Is(err, ErrNoKey) {
		t.Errorf("no key: %v", err)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	defer s.Close()
	if _, err := (&Client{Key: "k", URL: s.URL}).Book(ctx, "1"); !errors.Is(err, ErrUnauthorized) {
		t.Errorf("401: %v", err)
	}
}

func TestChaptersShapes(t *testing.T) {
	for name, answer := range map[string]any{
		"chapters": map[string]any{"chapters": []any{map[string]any{"chapterUid": 1, "title": "One", "level": 1}}},
		"v1":       map[string]any{"data": []any{map[string]any{"updated": []any{map[string]any{"chapterUid": 1, "title": "One", "level": 1}}}}},
	} {
		t.Run(name, func(t *testing.T) {
			c := server(t, map[string]func(map[string]any) any{"/book/chapterinfo": func(map[string]any) any { return answer }})
			got, err := c.Chapters(context.Background(), "1")
			if err != nil || len(got) != 1 || got[0].Title != "One" || got[0].ChapterUID != 1 {
				t.Fatalf("got %+v, %v", got, err)
			}
		})
	}
}

func TestProgress(t *testing.T) {
	c := server(t, map[string]func(map[string]any) any{"/book/getprogress": func(map[string]any) any {
		return map[string]any{"book": map[string]any{"progress": 100, "updateTime": 1700000000}}
	}})
	p, err := c.Progress(context.Background(), "1")
	if err != nil || p.Percent != 100 || !p.Finished() {
		t.Fatalf("got %+v, %v", p, err)
	}
}
