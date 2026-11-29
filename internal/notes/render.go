package notes

import (
	"strings"
)

// The markers around the part of a note Shiori owns.
const (
	startMarker = "<!-- shiori:start"
	endMarker   = "<!-- shiori:end -->"
	startLine   = startMarker + " 以下由 Shiori 从微信读书同步，改动会在下次同步时被覆盖 -->"
)

// RenderBlock renders the part of the note Shiori owns, markers included.
func RenderBlock(b *Book) string {
	var w strings.Builder
	w.WriteString(startLine + "\n")
	for _, s := range b.Sections {
		if len(s.Entries) == 0 {
			continue
		}
		w.WriteString("\n" + heading(s.Level) + " " + oneLine(clean(s.Title)) + "\n")
		for _, e := range s.Entries {
			w.WriteString("\n")
			if e.Quote != "" {
				w.WriteString(quote(e.Quote))
			}
			if e.Thought != "" {
				if e.Quote != "" {
					w.WriteString("\n")
				}
				w.WriteString(thought(e.Thought))
			}
		}
	}
	if len(b.Reviews) > 0 {
		w.WriteString("\n## 书评\n")
		for _, r := range b.Reviews {
			w.WriteString("\n")
			if stars := min(max(r.Stars, 0), 5); stars > 0 {
				w.WriteString(strings.Repeat("★", stars) + strings.Repeat("☆", 5-stars) + "\n\n")
			}
			w.WriteString(clean(r.Content) + "\n")
		}
	}
	w.WriteString("\n" + endMarker + "\n")
	return w.String()
}

// heading is the Markdown heading of a chapter of level.
func heading(level int) string {
	switch {
	case level <= 1:
		return "##"
	case level == 2:
		return "###"
	}
	return "####"
}

// quote renders a highlight as a block quote.
func quote(s string) string {
	var w strings.Builder
	for _, line := range strings.Split(clean(s), "\n") {
		line = strings.TrimRight(line, " \t")
		if line == "" {
			w.WriteString(">\n")
			continue
		}
		w.WriteString("> " + line + "\n")
	}
	return w.String()
}

// thought renders the user's thought below its passage.
func thought(s string) string {
	return "💭 " + clean(s) + "\n"
}

// clean trims s, joins runs of blank lines, and defuses the markers, so
// that a highlight can never end Shiori's part of the note.
func clean(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	s = strings.ReplaceAll(s, "<!-- shiori:", "<!-- shiori :")
	lines := strings.Split(strings.TrimSpace(s), "\n")
	out := lines[:0]
	blank := false
	for _, l := range lines {
		l = strings.TrimRight(l, " \t")
		if l == "" {
			if blank {
				continue
			}
			blank = true
		} else {
			blank = false
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// oneLine puts s on one line.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
