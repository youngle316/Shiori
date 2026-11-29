// Command shiori syncs WeRead highlights and thoughts into a Markdown
// folder from the terminal, with the menu bar app's settings and key.
//
//	shiori sync [-dir DIR] [-force] [-dry-run] [-book ID] [-state FILE]
//	shiori books
//
// The API key is the one the app keeps in the Keychain, or
// $WEREAD_API_KEY. To store it:
//
//	security add-generic-password -U -s com.youngle316.shiori -a weread-api-key -w
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/youngle316/shiori/internal/settings"
	"github.com/youngle316/shiori/internal/syncer"
	"github.com/youngle316/shiori/internal/weread"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var err error
	switch os.Args[1] {
	case "sync":
		err = runSync(ctx, os.Args[2:])
	case "books":
		err = runBooks(ctx)
	default:
		usage()
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "shiori:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: shiori sync [-dir DIR] [-force] [-dry-run] [-book ID] | shiori books")
	os.Exit(2)
}

func runSync(ctx context.Context, args []string) error {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	dir := fs.String("dir", "", "the notes folder (default: the app's setting)")
	force := fs.Bool("force", false, "rewrite every book, changed or not")
	dry := fs.Bool("dry-run", false, "show what would change, write nothing")
	book := fs.String("book", "", "sync only the book of this ID (see shiori books)")
	statePath := fs.String("state", "", "the file of what the last sync wrote (default: the app's)")
	_ = fs.Parse(args)

	conf, err := settings.Dir()
	if err != nil {
		return err
	}
	f, err := settings.Load(filepath.Join(conf, "settings.json"))
	if err != nil {
		return err
	}
	if *dir == "" {
		*dir = f.Get().Dir
	}
	if *dir == "" {
		return errors.New("no notes folder: pass -dir or choose one in the app's settings")
	}
	state := *statePath
	if state == "" {
		if state, err = settings.StatePath(); err != nil {
			return err
		}
	}
	client, err := newClient()
	if err != nil {
		return err
	}
	res, err := syncer.Run(ctx, client, syncer.Options{
		Dir: *dir, StatePath: state, Force: *force, DryRun: *dry, Book: *book,
		OnBook: func(done, total int, title string) { fmt.Printf("[%d/%d] %s\n", done+1, total, title) },
	})
	if res != nil {
		verb := "Wrote"
		if *dry {
			verb = "Would write"
		}
		fmt.Printf("%s to %s: %d new, %d updated, %d unchanged, %d new highlights\n",
			verb, *dir, len(res.Created), len(res.Updated), res.Unchanged, res.NewHighlights)
		for _, t := range res.Created {
			fmt.Println("  + " + t)
		}
		for _, t := range res.Updated {
			fmt.Println("  ~ " + t)
		}
		for _, e := range res.Failed {
			fmt.Println("  ! " + e.Error())
		}
	}
	return err
}

func runBooks(ctx context.Context) error {
	client, err := newClient()
	if err != nil {
		return err
	}
	books, err := client.Notebooks(ctx)
	if err != nil {
		return err
	}
	for _, b := range books {
		fmt.Printf("%-14s %3d highlights %3d thoughts  %s — %s\n", b.ID(), b.NoteCount, b.ReviewCount, b.Book.Title, b.Book.Author)
	}
	return nil
}

// newClient reads the API key from $WEREAD_API_KEY or the Keychain.
func newClient() (*weread.Client, error) {
	key := strings.TrimSpace(os.Getenv("WEREAD_API_KEY"))
	if key == "" {
		out, err := exec.Command("security", "find-generic-password",
			"-s", settings.KeyService, "-a", settings.KeyAccount, "-w").Output()
		if err != nil {
			return nil, errors.New("no WeRead API key: store it with\n  security add-generic-password -U -s " +
				settings.KeyService + " -a " + settings.KeyAccount + " -w")
		}
		key = strings.TrimSpace(string(out))
	}
	return &weread.Client{Key: key}, nil
}
