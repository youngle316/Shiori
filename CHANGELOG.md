# Changelog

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
