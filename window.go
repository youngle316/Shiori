package main

// The settings window: the WeRead API key, the notes folder, the automatic
// sync, in native UI drawn with Lobe MyGo's components.

import (
	"context"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/choice"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/lucide"
	"github.com/lobehub/lobe-mygo/pkg/theme"
	"github.com/youngle316/shiori/internal/settings"
)

// settingsState is what the settings window shows.
type settingsState struct {
	gen      int // the newest load: the results of older ones are dropped
	ready    bool
	settings settings.Settings
	hasKey   bool
	login    bool
	status   string // the last sync, as the menu says it
	failed   bool
	syncing  bool
	version  string
	newer    string // a newer version an update check found

	keyInput  string
	keyMsg    string
	keyErr    bool
	testing   bool
	interval  int // into settings.Intervals
	formMsg   string
	formErr   bool
	octarines []string
}

// OpenSettings shows the settings window.
func (s *Shiori) OpenSettings() {
	mygo.RunOnMain(func() {
		if s.main == nil || s.main.IsDestroyed() {
			s.view = settingsState{}
			s.main = mygo.NewWindow(mygo.WindowOptions{
				Title: "Shiori", Width: 640, Height: 680, MinWidth: 520, MinHeight: 480,
				TitleBarStyle:        mygo.TitleBarHidden,
				TrafficLightPosition: &mygo.Point{X: 18, Y: 18},
				BackgroundColor:      "light-dark(#f8f8f8, #141414)",
				StateKey:             "settings",
				Content:              ui.View(s.settingsView),
			})
		}
		s.load()
		s.main.Show()
		mygo.App.Focus()
	})
}

// reloadView shows the settings again, as after a sync.
func (s *Shiori) reloadView() {
	mygo.RunOnMain(func() {
		if s.main != nil && !s.main.IsDestroyed() {
			s.load()
		}
	})
}

// load reads what the window shows off the main thread. It runs on the
// main thread.
func (s *Shiori) load() {
	v := &s.view
	v.gen++
	gen, win := v.gen, s.main
	login := mygo.App.OpenAtLogin()
	go func() {
		st, hasKey := s.settings.Get(), s.HasKey()
		s.mu.Lock()
		status, failed, syncing := s.status, s.failed, s.syncing
		s.mu.Unlock()
		octarines := settings.OctarineBookDirs()
		win.Update(func() {
			if gen != v.gen {
				return
			}
			v.settings, v.hasKey, v.status, v.failed, v.syncing = st, hasKey, status, failed, syncing
			v.version, v.newer, v.octarines = mygo.App.Version(), updater.AvailableVersion(), octarines
			for i, h := range settings.Intervals {
				if h == st.Interval {
					v.interval = i // as the menu may have changed it
				}
			}
			if !v.ready {
				v.login, v.ready = login, true
			}
		})
	}()
}

func (s *Shiori) settingsView(c *ui.Context) {
	theme.Apply(c)
	tk := theme.TokensOf(c)
	v := &s.view
	c.OnShortcut(ui.Cmd, ui.KeyW, func() { s.main.Close() })
	c.Root().Background(tk.BgLayout)
	ui.Column(c).Fill().Children(func() {
		ui.Box(c).Height(36).Shrink(0).DragWindow()
		ui.Scroll(c).Grow(1).Basis(0).Children(func() {
			ui.Column(c).Padding(4, 28, 32, 28).Gap(16).Children(func() {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, lucide.Bookmark()).FontSize(22).TextColor(tk.Text)
					display.Text(c, "Shiori", display.TextProps{Heading: 3})
					display.Text(c, "微信读书笔记 → Markdown", display.TextProps{Type: display.TextSecondary})
				})
				if !v.ready {
					return
				}
				s.syncSection(c, tk)
				s.keySection(c, tk)
				s.folderSection(c, tk)
				s.autoSection(c, tk)
				s.aboutSection(c, tk)
			})
		})
	})
}

func (s *Shiori) syncSection(c *ui.Context, tk *theme.Tokens) {
	v := &s.view
	section(c, tk, "同步", func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			label := "立即同步"
			if v.syncing {
				label = "正在同步…"
			}
			ready := v.hasKey && v.settings.Dir != ""
			if action.Button(c, label, action.ButtonProps{Variant: action.Primary}).Disabled(v.syncing || !ready).Clicked() {
				v.syncing = true
				go s.Sync(true)
			}
			t := display.TextSecondary
			if v.failed {
				t = display.TextDanger
			}
			display.Text(c, v.status, display.TextProps{Type: t, FontSize: tk.FontSizeSM}).Grow(1).Basis(0)
		})
	})
}

func (s *Shiori) keySection(c *ui.Context, tk *theme.Tokens) {
	v := &s.view
	section(c, tk, "微信读书 API Key", func() {
		display.Text(c, "在微信读书 App「我 → 设置 → 微信读书 Skill」获取，或登录网页版后打开获取页面。Key 只存在本机钥匙串里。",
			display.TextProps{Type: display.TextSecondary, FontSize: tk.FontSizeSM})
		ui.Row(c).Gap(8).Children(func() {
			placeholder := "wrk-…"
			if v.hasKey {
				placeholder = "已保存，输入新的可替换"
			}
			ui.Column(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
				field.InputPassword(c.Key("key"), &v.keyInput, field.InputProps{Placeholder: placeholder}).Label("API Key")
			})
			if action.Button(c, "保存", action.ButtonProps{}).Disabled(strings.TrimSpace(v.keyInput) == "").Clicked() {
				s.saveKey(v.keyInput)
			}
		})
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			if action.Button(c, "打开获取页面", action.ButtonProps{}).Clicked() {
				go func() { _ = mygo.Shell.OpenExternal(KeyPage) }()
			}
			if v.hasKey {
				label := "测试 Key"
				if v.testing {
					label = "测试中…"
				}
				if action.Button(c, label, action.ButtonProps{}).Disabled(v.testing).Clicked() {
					s.testKey()
				}
				if action.Button(c, "删除", action.ButtonProps{}).Clicked() {
					s.saveKey("")
				}
			}
			if v.keyMsg != "" {
				t := display.TextSuccess
				if v.keyErr {
					t = display.TextDanger
				}
				display.Text(c, v.keyMsg, display.TextProps{Type: t, FontSize: tk.FontSizeSM}).Grow(1).Basis(0)
			}
		})
	})
}

func (s *Shiori) folderSection(c *ui.Context, tk *theme.Tokens) {
	v := &s.view
	section(c, tk, "笔记文件夹", func() {
		display.Text(c, "每本书一个 Markdown 文件。同名的笔记会被接管：同步内容加在末尾，你写的内容不会被改动。",
			display.TextProps{Type: display.TextSecondary, FontSize: tk.FontSizeSM})
		dir := v.settings.Dir
		if dir == "" {
			feedback.Alert(c, "还没有选择文件夹", feedback.AlertProps{Type: feedback.Warning})
		} else {
			display.Text(c, tildePath(dir), display.TextProps{}).TextColor(tk.Text)
		}
		ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			if action.Button(c, "选择文件夹…", action.ButtonProps{}).Clicked() {
				s.chooseFolder()
			}
			if dir != "" && action.Button(c, "在访达中打开", action.ButtonProps{}).Clicked() {
				go s.OpenFolder()
			}
			for _, o := range v.octarines {
				if o != dir && action.Button(c.Key(o), "用 Octarine 的 "+octarineName(o), action.ButtonProps{}).Clicked() {
					s.setDir(o)
				}
			}
		})
		if v.formMsg != "" {
			t := display.TextSuccess
			if v.formErr {
				t = display.TextDanger
			}
			display.Text(c, v.formMsg, display.TextProps{Type: t, FontSize: tk.FontSizeSM})
		}
	})
}

func (s *Shiori) autoSection(c *ui.Context, tk *theme.Tokens) {
	v := &s.view
	section(c, tk, "自动同步", func() {
		labels := make([]string, len(settings.Intervals))
		for i, h := range settings.Intervals {
			labels[i] = intervalLabels[h]
		}
		before := v.interval
		action.Segmented(c.Key("interval"), &v.interval, labels, action.SegmentedProps{}).AlignSelf(ui.Start)
		if v.interval != before {
			st := v.settings
			st.Interval = settings.Intervals[v.interval]
			if saved, err := s.SaveSettings(st); err != nil {
				v.interval = before
				v.formMsg, v.formErr = err.Error(), true
			} else {
				v.settings = saved
			}
		}
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "开机时启动 Shiori").Grow(1).TextColor(tk.Text)
			login := v.login
			choice.Switch(c.Key("login"), &v.login, choice.SwitchProps{}).Label("开机时启动 Shiori")
			if login != v.login {
				if err := s.SetOpenAtLogin(v.login); err != nil {
					v.login = login
					v.formMsg, v.formErr = err.Error(), true
				}
			}
		})
	})
}

func (s *Shiori) aboutSection(c *ui.Context, tk *theme.Tokens) {
	v := &s.view
	section(c, tk, "关于", func() {
		ui.Row(c).Gap(12).AlignItems(ui.Center).Children(func() {
			ui.Text(c, "Shiori "+v.version).TextColor(tk.Text)
			if v.newer != "" {
				display.Tag(c, v.newer+" 可更新", display.TagProps{Color: display.TagSuccess})
			}
			ui.Spacer(c)
			if mygo.Updater.Enabled() && action.Button(c, "检查更新…", action.ButtonProps{}).Clicked() {
				updater.CheckForUpdates()
			}
		})
	})
}

// section is a titled card.
func section(c *ui.Context, tk *theme.Tokens, title string, body func()) {
	layout.Block(c.Key(title), layout.BlockProps{Variant: layout.BlockOutlined}).Padding(16, 20).Gap(12).
		Radius(tk.BorderRadiusLG).Background(tk.BgContainer).Children(func() {
		ui.Text(c, title).FontWeight(600).TextColor(tk.Text)
		body()
	})
}

// saveKey keeps the API key in the Keychain off the main thread; an empty
// key removes it.
func (s *Shiori) saveKey(key string) {
	v := &s.view
	win := s.main
	go func() {
		err := s.SetKey(key)
		win.Update(func() {
			if err != nil {
				v.keyMsg, v.keyErr = err.Error(), true
				return
			}
			v.keyInput, v.keyMsg, v.keyErr = "", "已保存", false
			if key == "" {
				v.keyMsg = "已删除"
			}
			s.load()
			if key != "" {
				s.testKey()
			}
		})
	}()
}

// testKey checks the key with WeRead.
func (s *Shiori) testKey() {
	v := &s.view
	v.testing, v.keyMsg = true, ""
	win := s.main
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
		defer cancel()
		out, err := s.TestKey(ctx)
		win.Update(func() {
			v.testing, v.keyMsg, v.keyErr = false, out, err != nil
			if err != nil {
				v.keyMsg = err.Error()
			}
		})
	}()
}

// chooseFolder asks for the notes folder.
func (s *Shiori) chooseFolder() {
	win, dir := s.main, s.view.settings.Dir
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: win, Title: "选择笔记文件夹", DefaultPath: dir, ButtonLabel: "选择",
			Directory: true, CreateDirectories: true,
		})
		if err != nil || len(paths) == 0 {
			return
		}
		mygo.RunOnMain(func() { s.setDir(paths[0]) })
	}()
}

// setDir saves the notes folder. It runs on the main thread.
func (s *Shiori) setDir(dir string) {
	v := &s.view
	st := v.settings
	st.Dir = dir
	saved, err := s.SaveSettings(st)
	if err != nil {
		v.formMsg, v.formErr = err.Error(), true
		return
	}
	v.settings, v.formMsg, v.formErr = saved, "已保存", false
}
