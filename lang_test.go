package main

import (
	"testing"
	"time"
)

func TestIsChinese(t *testing.T) {
	for locale, want := range map[string]bool{"zh-Hans": true, "zh-Hant": true, "ZH-hans": true, "en": false, "ja": false, "": false} {
		if got := isChinese(locale); got != want {
			t.Errorf("isChinese(%q) = %v, want %v", locale, got, want)
		}
	}
}

func TestWhenIn(t *testing.T) {
	now := time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local)
	for _, c := range []struct {
		t      time.Time
		zh, en string
	}{
		{time.Date(2026, 1, 1, 8, 5, 0, 0, time.Local), "今天 08:05", "today 08:05"},
		// Yesterday across the turn of the year.
		{time.Date(2025, 12, 31, 23, 30, 0, 0, time.Local), "昨天 23:30", "yesterday 23:30"},
		{time.Date(2025, 12, 30, 23, 30, 0, 0, time.Local), "12月30日 23:30", "Dec 30 23:30"},
	} {
		if got := whenIn(c.t, now, true); got != c.zh {
			t.Errorf("whenIn(%v, zh) = %q, want %q", c.t, got, c.zh)
		}
		if got := whenIn(c.t, now, false); got != c.en {
			t.Errorf("whenIn(%v, en) = %q, want %q", c.t, got, c.en)
		}
	}
}
