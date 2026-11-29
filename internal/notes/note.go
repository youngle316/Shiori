package notes

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrBrokenMarkers is returned for a note whose Shiori markers are not a
// start followed by an end: Shiori leaves it alone rather than guess.
var ErrBrokenMarkers = errors.New("the note's shiori:start / shiori:end markers are broken")

// The front matter properties.
const (
	keySource   = "Source"
	keyAuthor   = "Author"
	keyStatus   = "Status"
	keyRating   = "Rating"
	keyTags     = "tags"
	keyCover    = "Cover"
	keyID       = "WeReadID"
	keyProgress = "Progress"
	keyHigh     = "Highlights"
	keyThoughts = "Thoughts"
	keySynced   = "LastSynced"
)

// The reading statuses Shiori writes.
const (
	StatusReading  = "阅读中"
	StatusFinished = "已读完"
)

// New returns a new note for b.
func New(b *Book, now time.Time) []byte {
	return []byte("---\n" + strings.Join(frontMatter(b, now), "\n") + "\n---\n\n" + RenderBlock(b))
}

// frontMatter is the front matter of a new note.
func frontMatter(b *Book, now time.Time) []string {
	h, t := b.Counts()
	var fm []string
	fm = append(fm, scalar(keySource, b.URL)...)
	fm = append(fm, scalar(keyAuthor, b.Author)...)
	fm = append(fm, list(keyStatus, []string{status(b)})...)
	fm = append(fm, keyRating+": 0")
	fm = append(fm, list(keyTags, b.Categories)...)
	fm = append(fm, scalar(keyCover, b.Cover)...)
	fm = append(fm, scalar(keyID, b.ID)...)
	fm = append(fm, keyProgress+": "+strconv.Itoa(b.Progress))
	fm = append(fm, keyHigh+": "+strconv.Itoa(h))
	fm = append(fm, keyThoughts+": "+strconv.Itoa(t))
	fm = append(fm, scalar(keySynced, now.Format("2006-01-02 15:04"))...)
	return fm
}

func status(b *Book) string {
	if b.Finished {
		return StatusFinished
	}
	return StatusReading
}

// Update returns note with b's notes in place of the ones Shiori wrote
// before, or after its text when it has none: a note of the user's that
// Shiori adopts.
//
// Of the front matter, it always sets WeReadID. Progress, Highlights,
// Thoughts and LastSynced it updates only where the note has them, as the
// notes it creates do, and Status only in those notes and only from one of
// its own values to the other; the user's properties stay as they are.
func Update(note []byte, b *Book, now time.Time) ([]byte, error) {
	text := strings.ReplaceAll(string(note), "\r\n", "\n")
	fm, body, ok := splitFrontMatter(text)
	block := RenderBlock(b)

	start, end := strings.Index(body, startMarker), strings.Index(body, endMarker)
	switch {
	case start < 0 && end < 0:
		body = strings.TrimRight(body, "\n") + "\n\n" + block
		if strings.TrimSpace(body) == strings.TrimSpace(block) {
			body = block
		}
	case start < 0 || end < start || strings.Count(body, startMarker) > 1 || strings.Count(body, endMarker) > 1:
		return nil, ErrBrokenMarkers
	default:
		after := body[end+len(endMarker):]
		after = strings.TrimPrefix(after, "\n")
		body = body[:start] + block + after
	}

	h, t := b.Counts()
	if !ok {
		fm = nil
	}
	fm = set(fm, keyID, scalar(keyID, b.ID), true)
	shiori := has(fm, keyProgress)
	fm = set(fm, keyProgress, []string{keyProgress + ": " + strconv.Itoa(b.Progress)}, false)
	fm = set(fm, keyHigh, []string{keyHigh + ": " + strconv.Itoa(h)}, false)
	fm = set(fm, keyThoughts, []string{keyThoughts + ": " + strconv.Itoa(t)}, false)
	fm = set(fm, keySynced, scalar(keySynced, now.Format("2006-01-02 15:04")), false)
	if shiori {
		if cur := values(fm, keyStatus); len(cur) == 1 && (cur[0] == StatusReading || cur[0] == StatusFinished) {
			fm = set(fm, keyStatus, list(keyStatus, []string{status(b)}), false)
		}
	}
	return []byte("---\n" + strings.Join(fm, "\n") + "\n---\n" + body), nil
}

// ID returns the WeReadID in note's front matter, "" if none.
func ID(note []byte) string {
	fm, _, ok := splitFrontMatter(strings.ReplaceAll(string(note), "\r\n", "\n"))
	if !ok {
		return ""
	}
	v := values(fm, keyID)
	if len(v) == 0 {
		return ""
	}
	return v[0]
}

// Author returns the Author in note's front matter, its items joined by
// spaces; "" if none.
func Author(note []byte) string {
	fm, _, ok := splitFrontMatter(strings.ReplaceAll(string(note), "\r\n", "\n"))
	if !ok {
		return ""
	}
	return strings.Join(values(fm, keyAuthor), " ")
}

// splitFrontMatter splits text into the lines of its front matter and
// the rest; ok is false when it has none.
func splitFrontMatter(text string) (fm []string, body string, ok bool) {
	if !strings.HasPrefix(text, "---\n") {
		return nil, text, false
	}
	rest := text[4:]
	if strings.HasPrefix(rest, "---\n") || rest == "---" {
		return []string{}, strings.TrimPrefix(rest[3:], "\n"), true
	}
	i := strings.Index(rest, "\n---\n")
	if i < 0 {
		if strings.HasSuffix(rest, "\n---") {
			i = len(rest) - 4
		} else {
			return nil, text, false
		}
	}
	lines := strings.Split(rest[:i], "\n")
	body = rest[min(i+5, len(rest)):]
	return lines, body, true
}

var keyLine = regexp.MustCompile(`^([^\s#\-][^:]*):(.*)$`)

// span returns where key's lines are in fm: its line and the indented or
// list lines below it.
func span(fm []string, key string) (start, end int) {
	for i, l := range fm {
		m := keyLine.FindStringSubmatch(l)
		if m == nil || strings.TrimSpace(m[1]) != key {
			continue
		}
		j := i + 1
		for j < len(fm) && (strings.HasPrefix(fm[j], " ") || strings.HasPrefix(fm[j], "\t") || strings.HasPrefix(fm[j], "-")) {
			j++
		}
		return i, j
	}
	return -1, -1
}

func has(fm []string, key string) bool {
	s, _ := span(fm, key)
	return s >= 0
}

// set replaces key's lines in fm with lines; a key fm lacks it appends
// only when add is true.
func set(fm []string, key string, lines []string, add bool) []string {
	s, e := span(fm, key)
	if s < 0 {
		if !add {
			return fm
		}
		return append(fm, lines...)
	}
	out := append([]string{}, fm[:s]...)
	out = append(out, lines...)
	return append(out, fm[e:]...)
}

// values returns key's value, or the items of its list.
func values(fm []string, key string) []string {
	s, e := span(fm, key)
	if s < 0 {
		return nil
	}
	m := keyLine.FindStringSubmatch(fm[s])
	if v := strings.TrimSpace(m[2]); v != "" {
		if strings.HasPrefix(v, "[") && strings.HasSuffix(v, "]") {
			var out []string
			for _, p := range strings.Split(v[1:len(v)-1], ",") {
				if p = unquote(strings.TrimSpace(p)); p != "" {
					out = append(out, p)
				}
			}
			return out
		}
		return []string{unquote(v)}
	}
	var out []string
	for _, l := range fm[s+1 : e] {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "- ") {
			out = append(out, unquote(strings.TrimSpace(l[2:])))
		}
	}
	return out
}

func unquote(v string) string {
	if len(v) >= 2 && (v[0] == '"' && v[len(v)-1] == '"') {
		if u, err := strconv.Unquote(v); err == nil {
			return u
		}
	}
	if len(v) >= 2 && v[0] == '\'' && v[len(v)-1] == '\'' {
		return strings.ReplaceAll(v[1:len(v)-1], "''", "'")
	}
	return v
}

// scalar is the line of a string property.
func scalar(key, v string) []string {
	return []string{key + ": " + yamlString(v)}
}

// list is the lines of a list property.
func list(key string, items []string) []string {
	lines := []string{key + ":"}
	for _, it := range items {
		if it = oneLine(it); it != "" {
			lines = append(lines, "  - "+yamlString(it))
		}
	}
	return lines
}

var plain = regexp.MustCompile(`^[^\s\-?:,\[\]{}#&*!|>'"%@` + "`" + `][^:#\n"]*$`)
var special = regexp.MustCompile(`^(?i:true|false|yes|no|on|off|null|~|[-+]?[0-9][0-9_.:eE+-]*)$`)

// yamlString writes v as YAML: plain where it can be, else double quoted.
func yamlString(v string) string {
	v = oneLine(v)
	if v == "" {
		return `""`
	}
	if plain.MatchString(v) && !special.MatchString(v) && strings.TrimSpace(v) == v {
		return v
	}
	return fmt.Sprintf("%q", v)
}

// Field returns the first value of key in note's front matter, "" if none.
func Field(note []byte, key string) string {
	fm, _, ok := splitFrontMatter(strings.ReplaceAll(string(note), "\r\n", "\n"))
	if !ok {
		return ""
	}
	if v := values(fm, key); len(v) > 0 {
		return v[0]
	}
	return ""
}

// Body returns note without its front matter.
func Body(note []byte) string {
	_, body, _ := splitFrontMatter(strings.ReplaceAll(string(note), "\r\n", "\n"))
	return body
}

// Markers counts the start and end markers of note.
func Markers(note string) [2]int {
	return [2]int{strings.Count(note, startMarker), strings.Count(note, endMarker)}
}

// Mu is held while a note is read and written back, by a sync and by the
// whiteboard alike, so that neither writes over what the other just wrote.
var Mu sync.Mutex

// Block returns the part of note Shiori owns, markers included; ok is
// false when note has no start marker. A start without an end runs to
// the end of the note.
func Block(note string) (block string, ok bool) {
	i := strings.Index(note, startMarker)
	if i < 0 {
		return "", false
	}
	rest := note[i:]
	if j := strings.Index(rest, endMarker); j >= 0 {
		return rest[:j+len(endMarker)], true
	}
	return rest, true
}
