package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/youngle316/shiori/internal/settings"
	"github.com/youngle316/shiori/internal/syncer"
	"github.com/youngle316/shiori/internal/weread"
)

// KeyPage is where a signed-in WeRead web user gets their API key.
const KeyPage = "https://weread.qq.com/api/skills/apikeyGet"

// Shiori is the app: the sync, the menu bar that starts it, and the
// settings window.
type Shiori struct {
	settings *settings.File
	conf     string // ~/Library/Application Support/Shiori

	mu       sync.Mutex
	syncing  bool
	cancel   context.CancelFunc
	lastSync time.Time // the end of the last sync that ran to its end
	tried    time.Time // the end of the last sync, whatever its end
	status   string    // what the menu says of the last sync
	failed   bool      // whether that sync failed

	tray       *mygo.Tray
	syncItem   *mygo.MenuItem
	statusItem *mygo.MenuItem
	autoItems  []*mygo.MenuItem
	main       *mygo.Window

	// The state of the settings window's view, read and changed on the
	// main thread only.
	view settingsState
}

// start loads the settings, shows the menu bar icon, and starts the
// automatic sync. It runs on the main thread once the app is ready.
func (s *Shiori) start() error {
	dir, err := settings.Dir()
	if err != nil {
		return err
	}
	s.conf = dir
	if s.settings, err = settings.Load(filepath.Join(dir, "settings.json")); err != nil {
		return err
	}
	s.lastSync = s.loadLastSync()
	s.tried = s.lastSync
	s.status = "还没有同步过"
	if !s.lastSync.IsZero() {
		s.status = "上次同步：" + when(s.lastSync)
	}
	s.makeTray()
	// A quit stops a sync between two books; each note is written whole.
	mygo.App.OnQuit(func() {
		s.mu.Lock()
		if s.cancel != nil {
			s.cancel()
		}
		s.mu.Unlock()
	})
	go s.autoSync()
	if !s.HasKey() || s.settings.Get().Dir == "" {
		s.OpenSettings()
	}
	return nil
}

// ---- The key ----

func secrets() mygo.SecretsModule { return mygo.Secrets.Service(settings.KeyService) }

// HasKey reports whether an API key is in the Keychain.
func (s *Shiori) HasKey() bool {
	key, err := s.key()
	return err == nil && key != ""
}

// SetKey keeps the key in the Keychain; an empty key removes it.
func (s *Shiori) SetKey(key string) error {
	key = strings.TrimSpace(key)
	if key == "" {
		return secrets().Delete(settings.KeyAccount)
	}
	return secrets().Set(settings.KeyAccount, []byte(key))
}

func (s *Shiori) key() (string, error) {
	b, err := secrets().Get(settings.KeyAccount)
	if errors.Is(err, mygo.ErrSecretNotFound) {
		// For development: a key in the environment, used only while the
		// Keychain has none.
		return strings.TrimSpace(os.Getenv("WEREAD_API_KEY")), nil
	}
	return strings.TrimSpace(string(b)), err
}

// TestKey checks the key with WeRead and says how many books have notes.
func (s *Shiori) TestKey(ctx context.Context) (string, error) {
	key, err := s.key()
	if err != nil {
		return "", err
	}
	books, err := (&weread.Client{Key: key}).Notebooks(ctx)
	if err != nil {
		return "", explain(err)
	}
	return fmt.Sprintf("Key 有效：%d 本书有笔记", len(books)), nil
}

// ---- Syncing ----

// Sync syncs the books now, unless a sync is running. manual is set when
// the user asked: they then hear of the result whatever it is.
func (s *Shiori) Sync(manual bool) {
	s.mu.Lock()
	if s.syncing {
		s.mu.Unlock()
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	s.syncing, s.cancel = true, cancel
	before, beforeFailed := s.status, s.failed
	s.mu.Unlock()
	s.setStatus("正在同步…", false)

	res, err := s.runSync(ctx)
	cancel()

	summary, failed := summarize(res, err)
	status := summary
	if !failed {
		status = "上次同步：" + when(time.Now()) + " · " + summary
	}
	s.mu.Lock()
	s.syncing, s.cancel = false, nil
	s.status, s.failed = status, failed
	s.tried = time.Now()
	if err == nil {
		s.lastSync = s.tried
		s.saveLastSync(s.lastSync)
	}
	s.mu.Unlock()
	s.updateMenu()

	// A sync that fails as the one before did says so once.
	repeated := failed && beforeFailed && before == summary
	changed := res != nil && len(res.Created)+len(res.Updated) > 0
	if manual || failed && !repeated || changed {
		s.notify(summary, res, failed)
	}
	s.reloadView()
}

func (s *Shiori) runSync(ctx context.Context) (*syncer.Result, error) {
	st := s.settings.Get()
	if st.Dir == "" {
		return nil, errors.New("还没有选择笔记文件夹")
	}
	key, err := s.key()
	if err != nil {
		return nil, err
	}
	if key == "" {
		return nil, weread.ErrNoKey
	}
	state, err := settings.StatePath()
	if err != nil {
		return nil, err
	}
	return syncer.Run(ctx, &weread.Client{Key: key}, syncer.Options{
		Dir: st.Dir, StatePath: state,
		OnBook: func(done, total int, title string) {
			s.setStatus(fmt.Sprintf("正在同步 %d/%d：%s", done+1, total, title), false)
		},
	})
}

// summarize says what a sync did, in a line.
func summarize(res *syncer.Result, err error) (string, bool) {
	if err != nil {
		return "同步失败：" + explain(err).Error(), true
	}
	var parts []string
	if n := len(res.Created); n > 0 {
		parts = append(parts, fmt.Sprintf("新增 %d 本", n))
	}
	if n := len(res.Updated); n > 0 {
		parts = append(parts, fmt.Sprintf("更新 %d 本", n))
	}
	if res.NewHighlights > 0 {
		parts = append(parts, fmt.Sprintf("新划线 %d 条", res.NewHighlights))
	}
	if n := len(res.Failed); n > 0 {
		parts = append(parts, fmt.Sprintf("%d 本失败", n))
	}
	if len(parts) == 0 {
		return "已是最新", false
	}
	return strings.Join(parts, " · "), len(res.Failed) > 0 && len(res.Created)+len(res.Updated) == 0
}

// explain puts the errors the user can act on in their words.
func explain(err error) error {
	switch {
	case errors.Is(err, weread.ErrNoKey):
		return errors.New("还没有填写微信读书 API Key")
	case errors.Is(err, weread.ErrUnauthorized):
		return errors.New("API Key 无效或已过期，请在设置里重新填写")
	case errors.Is(err, weread.ErrUpgradeRequired):
		return errors.New("微信读书接口已升级，请更新 Shiori")
	case errors.Is(err, context.DeadlineExceeded):
		return errors.New("同步超时，请稍后再试")
	}
	return err
}

// notify shows the result of a sync in Notification Center.
func (s *Shiori) notify(summary string, res *syncer.Result, failed bool) {
	body := ""
	if res != nil {
		titles := append(append([]string{}, res.Created...), res.Updated...)
		if len(titles) > 3 {
			titles = append(titles[:3], "…")
		}
		body = strings.Join(titles, "、")
		if len(res.Failed) > 0 {
			body = strings.TrimSpace(body + "\n" + res.Failed[0].Error())
		}
	}
	title := "Shiori 同步完成"
	if failed {
		title = "Shiori 同步失败"
	}
	n := mygo.NewNotification(mygo.NotificationOptions{ID: "sync", Title: title, Subtitle: summary, Body: body, Silent: !failed})
	if err := n.Show(); err != nil {
		log.Println("notification:", err)
	}
}

// autoSync syncs when the interval the user chose has passed since the
// last sync, checking every minute, and once at start when it is due. A
// sync that failed waits the interval too before the next try.
func (s *Shiori) autoSync() {
	for {
		h := s.settings.Get().Interval
		s.mu.Lock()
		due := h > 0 && !s.syncing && time.Since(s.tried) >= time.Duration(h)*time.Hour && s.settings.Get().Dir != ""
		s.mu.Unlock()
		if due && s.HasKey() {
			s.Sync(false)
		}
		time.Sleep(time.Minute)
	}
}

// lastSyncFile keeps when the last sync ended, for the automatic sync.
func (s *Shiori) lastSyncFile() string { return filepath.Join(s.conf, "last-sync.json") }

func (s *Shiori) loadLastSync() time.Time {
	var v struct{ At time.Time }
	if b, err := os.ReadFile(s.lastSyncFile()); err == nil {
		_ = json.Unmarshal(b, &v)
	}
	return v.At
}

func (s *Shiori) saveLastSync(t time.Time) {
	b, _ := json.Marshal(struct{ At time.Time }{t})
	_ = os.MkdirAll(s.conf, 0o700)
	if err := os.WriteFile(s.lastSyncFile(), b, 0o600); err != nil {
		log.Println("last sync:", err)
	}
}

// when says a time the way the menu shows it.
func when(t time.Time) string {
	now := time.Now()
	switch {
	case t.YearDay() == now.YearDay() && t.Year() == now.Year():
		return "今天 " + t.Format("15:04")
	case t.Add(24*time.Hour).YearDay() == now.YearDay() && t.Add(24*time.Hour).Year() == now.Year():
		return "昨天 " + t.Format("15:04")
	}
	return t.Format("1月2日 15:04")
}

// ---- Settings ----

// SaveSettings saves the settings, and ticks the automatic sync's item.
func (s *Shiori) SaveSettings(st settings.Settings) (settings.Settings, error) {
	st, err := s.settings.Set(st)
	s.updateMenu()
	return st, err
}

// SetOpenAtLogin starts Shiori at login, or stops.
func (s *Shiori) SetOpenAtLogin(open bool) error { return mygo.App.SetOpenAtLogin(open) }

// OpenFolder shows the notes folder in Finder.
func (s *Shiori) OpenFolder() {
	if dir := s.settings.Get().Dir; dir != "" {
		if err := mygo.Shell.OpenPath(dir); err != nil {
			log.Println("open folder:", err)
		}
		return
	}
	s.OpenSettings()
}

// ---- The menu bar ----

var intervalLabels = map[int]string{0: "关闭", 1: "每 1 小时", 6: "每 6 小时", 24: "每 24 小时"}

func (s *Shiori) makeTray() {
	s.syncItem = &mygo.MenuItem{Label: "立即同步", Accelerator: "Cmd+S", Click: func(*mygo.MenuItem, *mygo.Window) { go s.Sync(true) }}
	s.statusItem = &mygo.MenuItem{Label: s.status, Disabled: true}
	var auto []*mygo.MenuItem
	for _, h := range settings.Intervals {
		it := &mygo.MenuItem{Label: intervalLabels[h], Type: mygo.MenuItemRadio, Checked: s.settings.Get().Interval == h,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				st := s.settings.Get()
				st.Interval = h
				if _, err := s.SaveSettings(st); err != nil {
					log.Println("settings:", err)
				}
				s.reloadView()
			}}
		auto = append(auto, it)
	}
	s.autoItems = auto
	t, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "shiori",
		Icon:           trayIcon(),
		IconIsTemplate: true,
		ToolTip:        "Shiori",
		Menu: mygo.NewMenu([]*mygo.MenuItem{
			s.syncItem,
			s.statusItem,
			mygo.Separator(),
			{Label: "自动同步", Submenu: auto},
			{Label: "打开笔记文件夹", Click: func(*mygo.MenuItem, *mygo.Window) { go s.OpenFolder() }},
			{Label: "设置…", Accelerator: "Cmd+,", Click: func(*mygo.MenuItem, *mygo.Window) { go s.OpenSettings() }},
			updater.MenuItem(),
			mygo.Separator(),
			{Role: mygo.RoleQuit, Label: "退出 Shiori"},
		}),
	})
	if err != nil {
		log.Println("tray:", err)
		return
	}
	s.tray = t
}

// setStatus shows what the sync is doing in the menu.
func (s *Shiori) setStatus(status string, failed bool) {
	s.mu.Lock()
	s.status, s.failed = status, failed
	s.mu.Unlock()
	s.updateMenu()
}

// updateMenu makes the menu show the state of the sync and the settings.
func (s *Shiori) updateMenu() {
	if s.tray == nil {
		return
	}
	s.mu.Lock()
	status, syncing := s.status, s.syncing
	s.mu.Unlock()
	s.statusItem.SetLabel(status)
	s.tray.SetToolTip(toolTip(mygo.App.Version(), status))
	s.syncItem.SetEnabled(!syncing)
	if syncing {
		s.syncItem.SetLabel("正在同步…")
	} else {
		s.syncItem.SetLabel("立即同步")
	}
	interval := s.settings.Get().Interval
	for i, h := range settings.Intervals {
		s.autoItems[i].SetChecked(h == interval)
	}
}

// toolTip is the menu bar icon's hover text: the app, its version and what
// the sync last did.
func toolTip(version, status string) string {
	tip := "Shiori"
	if version != "" {
		tip += " " + version
	}
	if status = strings.TrimSpace(status); status != "" {
		tip += "\n" + status
	}
	return tip
}

// trayIcon draws a bookmark as a 32×32 template image, which macOS tints
// with the menu bar's color.
func trayIcon() []byte {
	var b bytes.Buffer
	_ = png.Encode(&b, lucide.Bookmark().Image(32, 32, color.Black))
	return b.Bytes()
}

// tildePath writes a path under the home folder with ~.
func tildePath(p string) string {
	if home, err := os.UserHomeDir(); err == nil && strings.HasPrefix(p, home+"/") {
		return "~" + p[len(home):]
	}
	return p
}

// octarineName names an Octarine Book folder by its workspace: "Le/Book".
func octarineName(dir string) string {
	return filepath.Base(filepath.Dir(dir)) + "/" + filepath.Base(dir)
}
