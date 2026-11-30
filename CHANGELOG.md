# Changelog

## 0.4.1

- The note panel is simpler to drag from: hover a passage and drag it; the handle and the hint are gone.
- Passages already on a board are highlighted in the panel. Hover one to see which boards hold it; every board counts, not only the open one.

## 0.4.0

- Click a note in the list to read it in a panel beside the board, with a button to open it in Octarine.
- Drag a passage (a paragraph, heading, list, quote or code block) from the panel onto the board as an excerpt card. A highlight and the 💭 thought below it drag together. Notes no longer drag from the list; whole-note cards already on a board stay.
- An excerpt keeps the text it had when you dragged it. If the note changes that passage, the card says so ("原文已修改"); click it to open the note again.

## 0.3.0

- A whiteboard for your Octarine notes: choose **打开白板** (⌘B) in the menu bar. Drag notes onto boards as cards, connect them with labeled lines, and group them in sections. A note can sit on several boards.
- The board only shows notes: double-click a card to open the note in Octarine (the app that opens your `.md` files) and write there; the card shows the latest as soon as you save. A new note can be created from the board and opens in Octarine. The whiteboard never changes or deletes a note.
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
