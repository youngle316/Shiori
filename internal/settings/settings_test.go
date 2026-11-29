package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestValidate(t *testing.T) {
	home, _ := os.UserHomeDir()
	s := Settings{Dir: " ~/Notes/Book/ ", Interval: 6}
	if err := s.Validate(); err != nil || s.Dir != filepath.Join(home, "Notes/Book") {
		t.Fatalf("%+v, %v", s, err)
	}
	for _, bad := range []Settings{{Dir: "relative"}, {Interval: 5}} {
		if err := bad.Validate(); err == nil {
			t.Errorf("no error for %+v", bad)
		}
	}
}

func TestFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x", "settings.json")
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Set(Settings{Dir: "/tmp/notes", Interval: 24}); err != nil {
		t.Fatal(err)
	}
	g, err := Load(path)
	if err != nil || g.Get() != (Settings{Dir: "/tmp/notes", Interval: 24}) {
		t.Fatalf("%+v, %v", g.Get(), err)
	}
	if _, err := g.Set(Settings{Interval: 7}); err == nil || g.Get().Interval != 24 {
		t.Errorf("a bad setting replaced the saved ones: %+v", g.Get())
	}
}
