package notes

import (
	"errors"
	"strings"
	"testing"
	"time"
)

var now = time.Date(2026, 11, 29, 17, 42, 0, 0, time.UTC)

func book() *Book {
	return &Book{
		ID:         "3300012345",
		Title:      "每日斯多葛",
		Author:     "莱恩·霍利得",
		Cover:      "https://cdn.weread.qq.com/cover.jpg",
		URL:        "https://weread.qq.com/web/reader/abc",
		Categories: []string{"哲学"},
		Progress:   45,
		Sections: []Section{
			{Title: "感知的原则", Level: 1, Entries: []Entry{
				{Quote: "生命中的首要任务\n\n\n不过是：明确并区分", Thought: "分清可控与不可控"},
				{Quote: "只有受教育的人，才是自由人。"},
			}},
			{Title: "空章节", Level: 2},
			{Title: "清晰的头脑", Level: 2, Entries: []Entry{{Quote: "引文", Thought: ""}, {Thought: "只有想法"}}},
		},
		Reviews: []Review{{Content: "好书", Stars: 4}},
	}
}

func TestRenderBlock(t *testing.T) {
	got := RenderBlock(book())
	want := startLine + `

## 感知的原则

> 生命中的首要任务
>
> 不过是：明确并区分

💭 分清可控与不可控

> 只有受教育的人，才是自由人。

### 清晰的头脑

> 引文

💭 只有想法

## 书评

★★★★☆

好书

` + endMarker + "\n"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestRenderDefusesMarkers(t *testing.T) {
	b := &Book{Sections: []Section{{Title: "x", Entries: []Entry{{Quote: "a <!-- shiori:end --> b"}}}}}
	if n := strings.Count(RenderBlock(b), endMarker); n != 1 {
		t.Errorf("%d end markers", n)
	}
}

func TestNew(t *testing.T) {
	got := string(New(book(), now))
	wantFM := `---
Source: "https://weread.qq.com/web/reader/abc"
Author: 莱恩·霍利得
Status:
  - 阅读中
Rating: 0
tags:
  - 哲学
Cover: "https://cdn.weread.qq.com/cover.jpg"
WeReadID: "3300012345"
Progress: 45
Highlights: 3
Thoughts: 3
LastSynced: "2026-11-29 17:42"
---

` + startLine
	if !strings.HasPrefix(got, wantFM) {
		t.Errorf("got\n%s", got)
	}
	if ID([]byte(got)) != "3300012345" {
		t.Errorf("ID = %q", ID([]byte(got)))
	}
}

func TestUpdateOwnNote(t *testing.T) {
	b := book()
	note := New(b, now)
	// The user edits around the block, and their properties.
	edited := strings.Replace(string(note), "Rating: 0", "Rating: 5\nMine: yes", 1)
	edited = strings.Replace(edited, "---\n\n"+startLine, "---\n\nMy intro.\n\n"+startLine, 1)
	edited += "\nMy outro.\n"

	b.Finished, b.Progress = true, 100
	b.Sections[0].Entries = b.Sections[0].Entries[:1] // a highlight removed in WeRead
	later := now.Add(time.Hour)
	got, err := Update([]byte(edited), b, later)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	for _, want := range []string{
		"Rating: 5\nMine: yes", "My intro.\n\n" + startLine, endMarker + "\n\nMy outro.\n",
		"Status:\n  - 已读完", "Progress: 100", "Highlights: 2", `LastSynced: "2026-11-29 18:42"`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %q in\n%s", want, s)
		}
	}
	if strings.Contains(s, "只有受教育的人") {
		t.Error("a highlight removed in WeRead is still in the note")
	}
	// Updating again with the same data changes only nothing.
	again, err := Update(got, b, later)
	if err != nil || string(again) != s {
		t.Errorf("not stable:\n%s", again)
	}
}

func TestUpdateAdoptsHandNote(t *testing.T) {
	hand := `---
Source: https://book.douban.com/subject/35933419
Author: 莱恩·霍利得
Status:
  - 阅读中
Rating: 0
tags:
  - 哲学
---


之前听过[[Backlinks/斯多葛主义]]。

# 感知的原则
`
	b := book()
	b.Finished = true
	got, err := Update([]byte(hand), b, now)
	if err != nil {
		t.Fatal(err)
	}
	s := string(got)
	wantHead := `---
Source: https://book.douban.com/subject/35933419
Author: 莱恩·霍利得
Status:
  - 阅读中
Rating: 0
tags:
  - 哲学
WeReadID: "3300012345"
---


之前听过[[Backlinks/斯多葛主义]]。

# 感知的原则

` + startLine
	if !strings.HasPrefix(s, wantHead) {
		t.Errorf("got\n%s", s)
	}
	if strings.Contains(s, "Progress") || strings.Contains(s, "LastSynced") || strings.Contains(s, "已读完") {
		t.Errorf("changed the user's properties:\n%s", s)
	}
	// The second sync replaces the block instead of adding another.
	again, err := Update(got, b, now)
	if err != nil || strings.Count(string(again), startMarker) != 1 || string(again) != s {
		t.Errorf("second sync:\n%s", again)
	}
}

func TestUpdateWithoutFrontMatter(t *testing.T) {
	got, err := Update([]byte("Just text.\n"), book(), now)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(got), "---\nWeReadID: \"3300012345\"\n---\nJust text.\n\n"+startLine) {
		t.Errorf("got\n%s", got)
	}
}

func TestUpdateBrokenMarkers(t *testing.T) {
	for _, note := range []string{
		"---\n---\n" + startLine + "\nno end\n",
		"---\n---\n" + endMarker + "\n" + startLine + "\n",
		"---\n---\n" + startLine + "\n" + endMarker + "\n" + startLine + "\n" + endMarker + "\n",
	} {
		if _, err := Update([]byte(note), book(), now); !errors.Is(err, ErrBrokenMarkers) {
			t.Errorf("err = %v for\n%s", err, note)
		}
	}
}

func TestYAMLString(t *testing.T) {
	for in, want := range map[string]string{
		"哲学": "哲学", "": `""`, "a: b": `"a: b"`, "123": `"123"`, "true": `"true"`,
		"#tag": `"#tag"`, "- x": `"- x"`, `say "hi"`: `"say \"hi\""`, "a\nb": "a b",
	} {
		if got := yamlString(in); got != want {
			t.Errorf("yamlString(%q) = %s, want %s", in, got, want)
		}
	}
}

func TestValues(t *testing.T) {
	fm := []string{"tags: [a, \"b c\"]", "Status:", "  - x", "- y", "Name: 'it''s'"}
	if v := values(fm, "tags"); len(v) != 2 || v[1] != "b c" {
		t.Errorf("inline list %v", v)
	}
	if v := values(fm, "Status"); len(v) != 2 || v[0] != "x" || v[1] != "y" {
		t.Errorf("block list %v", v)
	}
	if v := values(fm, "Name"); len(v) != 1 || v[0] != "it's" {
		t.Errorf("single quoted %v", v)
	}
}

func TestRenderClampsStars(t *testing.T) {
	out := RenderBlock(&Book{Reviews: []Review{{Content: "a", Stars: 9}, {Content: "b", Stars: -3}}})
	if !strings.Contains(out, "★★★★★\n\na") || strings.Contains(out, "☆\n\nb") {
		t.Errorf("got\n%s", out)
	}
}

func TestAuthor(t *testing.T) {
	if a := Author([]byte("---\nAuthor:\n  - A\n  - B\n---\n")); a != "A B" {
		t.Errorf("Author = %q", a)
	}
}
