# Shiori

Shiori is a macOS menu bar app that syncs your [WeRead (微信读书)](https://weread.qq.com) highlights and thoughts into a folder of Markdown notes, one note per book. It works with any Markdown app that reads a folder, such as [Octarine](https://octarine.app) or Obsidian.

## Features

- **One-click sync** from the menu bar, or automatically every 1, 6 or 24 hours.
- **One note per book**, with highlights grouped by chapter, your thoughts under the passages they refer to, and your book reviews.
- **Your writing stays yours.** Shiori only rewrites the block between its `<!-- shiori:start -->` and `<!-- shiori:end -->` markers. Text you add above or below, and the properties you edit, are left alone.
- **Works with existing notes.** If the folder already has a note for a book, Shiori adds its block to the end of that note instead of creating a new one. Renamed notes are found again by their `WeReadID` property.
- **Incremental.** Only books with new notes are fetched and written.
- **A whiteboard for your notes.** Open **打开白板** (⌘B) to lay the notes of your Octarine folder out on boards: drag notes in as cards, connect them with labeled lines, group them in sections, and edit a note's Markdown beside the board. Boards are [JSON Canvas](https://jsoncanvas.org) files in `.shiori/boards/` inside the Octarine folder, so they sync with iCloud. They hold only positions and connections, never a copy of your notes.
- **Never overwrites, never deletes.** The whiteboard saves a note only if it is still the version it opened: if Octarine or a sync changed it, it asks you to load the latest instead. The part Shiori syncs from WeRead is read-only there, and nothing in Shiori can delete a note.
- **Private.** Your API key is kept in the macOS Keychain. Shiori talks only to WeRead.

## Install

1. Download `shiori-<version>.dmg` from the [latest release](https://github.com/youngle316/Shiori/releases/latest) and drag Shiori to Applications. It runs on Apple silicon and Intel Macs with macOS 13 or later.
2. Shiori is not notarized. The first time you open it, macOS says it cannot verify the developer: open **System Settings ▸ Privacy & Security** and click **Open Anyway**.
3. Shiori updates itself from GitHub Releases.

## Setup

1. Get your WeRead API key: in the WeRead app, go to **我 ▸ 设置 ▸ 微信读书 Skill** and tap **获取 API Key**, or sign in at weread.qq.com and open <https://weread.qq.com/api/skills/apikeyGet>.
2. Click the bookmark icon in the menu bar, choose **设置…**, and paste the key.
3. Choose the folder for your notes. If you use Octarine, Shiori suggests your workspace's `Book` folder.
4. Click **立即同步**.

## Note format

```markdown
---
Source: https://weread.qq.com/web/reader/…
Author: …
Status:
  - 阅读中
Rating: 0
tags:
  - 哲学
Cover: https://…
WeReadID: "3300012345"
Progress: 45
Highlights: 23
Thoughts: 5
LastSynced: 2026-11-29 17:42
---

<!-- shiori:start … -->
## Chapter

> A highlighted passage.

💭 Your thought on it.
<!-- shiori:end -->
```

`WeReadID` identifies the book; keep it if you edit the properties. In a note Shiori adopted, it adds only `WeReadID`.

## Command line

The same sync runs from the terminal, with the app's settings and key:

```sh
go run ./cmd/shiori sync            # -dir, -force, -dry-run, -book ID
go run ./cmd/shiori books           # the books with notes, and their IDs
```

## Build from source

Requires Xcode 26+, Go 1.27+ and Bun 1.4.4+.

```sh
bun install
bun run dev     # run a development build
bun run build   # build the .app and .dmg
go test ./...
bun run test:web   # the whiteboard page (web/)
```

Built with [MyGo](https://github.com/egoist/mygo) and [Lobe MyGo](https://mygo.lobehub.com).

## Acknowledgements

Shiori uses WeRead's official Agent API. The web reader URL encoding follows the MIT-licensed [obsidian-weread-plugin](https://github.com/zhaohongxuan/obsidian-weread-plugin).

## License

[MIT](LICENSE)
