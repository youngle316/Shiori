package main

// Shiori says its texts in Chinese to people who read Chinese and in
// English to everyone else, by the languages of their Mac. The notes it
// writes are in Chinese whatever the language, as WeRead's books are.

import (
	"strings"

	"github.com/egoist/mygo"
	// MyGo's own texts, as its menus' and dialogs', in Chinese.
	_ "github.com/egoist/mygo/locales/zh-Hans"
	_ "github.com/egoist/mygo/locales/zh-Hant"
)

// languages are the languages Shiori is written in, English first: the one
// shown when the user reads none of the others. Declaring them also makes
// MyGo's own texts, as the update window's, follow the user's language.
var languages = []string{"en", "zh-Hans", "zh-Hant"}

// chinese reports whether the app shows Chinese.
func chinese() bool { return isChinese(mygo.App.Locale()) }

func isChinese(locale string) bool { return strings.HasPrefix(strings.ToLower(locale), "zh") }

// tr returns zh to people who read Chinese and en to everyone else.
func tr(zh, en string) string {
	if chinese() {
		return zh
	}
	return en
}
