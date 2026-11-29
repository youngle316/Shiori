package main

import "testing"

func TestToolTip(t *testing.T) {
	for _, c := range []struct{ version, status, want string }{
		{"0.1.1", "上次同步：刚刚 · 2 本更新", "Shiori 0.1.1\n上次同步：刚刚 · 2 本更新"},
		{"0.1.1", "  ", "Shiori 0.1.1"},
		{"", "正在同步…", "Shiori\n正在同步…"},
	} {
		if got := toolTip(c.version, c.status); got != c.want {
			t.Errorf("toolTip(%q, %q) = %q, want %q", c.version, c.status, got, c.want)
		}
	}
}
