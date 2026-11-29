// Shiori is a menu bar app that syncs the user's WeRead (微信读书)
// highlights and thoughts into a folder of Markdown notes, such as an
// Octarine workspace's Book folder: one note per book.
//
// The sync itself (internal/syncer) calls WeRead's official Agent API with
// the user's API key, kept in the Keychain, and writes only its own part of
// each note. The menu bar starts a sync and shows the last one; the
// settings window, in native UI drawn with Lobe MyGo's components, takes
// the key, the folder and the automatic sync.
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/youngle316/shiori/internal/settings"
)

func main() {
	// One instance: two would sync into the same notes at once.
	// mygo generate runs main too, beside a running app.
	if os.Getenv("MYGO_GENERATE") == "" && !mygo.App.RequestSingleInstanceLock() {
		return
	}
	s := &Shiori{}
	s.board = &Whiteboard{dir: func() string {
		if s.settings == nil {
			return ""
		}
		return s.settings.Get().Dir
	}}
	if dir, err := settings.Dir(); err == nil {
		s.board.conf = dir
	}
	mygo.Bind(s.board)
	mygo.App.OnSecondInstance(func([]string, string) { go s.OpenSettings() })
	// Checks GitHub Releases in the background and offers new versions;
	// builds without updates (development, no public key) never check.
	mygo.Use(updater.Plugin)

	mygo.App.SetLanguages(languages...)
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory) // menu bar only, no Dock icon
	mygo.App.OnWindowAllClosed(func() {})                        // keep running in the menu bar

	mygo.App.WhenReady(func() {
		if err := s.start(); err != nil {
			log.Println("shiori:", err)
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
