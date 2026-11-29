# Changelog

## 0.3.0

- A whiteboard for your Octarine notes: choose **打开白板** (⌘B) in the menu bar. Drag notes onto boards as cards, connect them with labeled lines, and group them in sections. A note can sit on several boards.
- Edit a note's Markdown beside the board, or create a new note from it. Saves only when the note has not changed elsewhere since you opened it, and never touches the part Shiori syncs from WeRead. Shiori cannot delete notes.
- Boards are JSON Canvas files in the Octarine folder (`.shiori/boards/`), so they sync with iCloud. Cards follow notes that are moved or renamed.

## 0.2.0

- Shiori speaks your Mac's language: Chinese if you read Chinese, English otherwise. The update window and "Check for Updates…" follow it too. The notes it writes are unchanged.

## 0.1.1

- Hover over the menu bar icon to see Shiori's version and what the last sync did.

## 0.1.0

First release.

- Sync WeRead highlights, thoughts and book reviews into a folder of Markdown notes, one note per book, from the menu bar.
- Automatic sync every 1, 6 or 24 hours, and launch at login.
- Only the block between Shiori's markers is rewritten; your own text and properties are kept.
- Existing notes for a book are adopted instead of duplicated, and renamed notes are found by their `WeReadID`.
- Incremental sync: only books with new notes are fetched.
- The API key is kept in the macOS Keychain.
- `shiori` command line tool for syncing from the terminal.
