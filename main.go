// FotoZine: group photo fanzines.
//
//	fotozine serve           the web app, configured by the FOTOZINE_* variables (see serve.go)
//	fotozine desk ...        the desk alone, without login, for trying it out
//	fotozine -issue 1 ...    turns an issue of the database into the two PDFs
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, "fotozine:", err)
			os.Exit(1)
		}
		return
	}
	if len(os.Args) > 1 && os.Args[1] == "desk" {
		if err := deskMain(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "fotozine:", err)
			os.Exit(1)
		}
		return
	}
	dbPath := flag.String("db", "fotozine.db", "SQLite database")
	id := flag.Int64("issue", 1, "issue id")
	album := flag.String("album", ".", "album folder (read only)")
	out := flag.String("out", ".", "folder for the PDFs")
	chrome := flag.String("chrome", "chromium", "Chromium or Chrome binary")
	flag.Parse()

	if err := run(*dbPath, *id, *album, *out, *chrome); err != nil {
		fmt.Fprintln(os.Stderr, "fotozine:", err)
		os.Exit(1)
	}
}

func run(dbPath string, id int64, album, out, chrome string) error {
	db, err := openDB(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	is, err := loadIssue(db, id)
	if err != nil {
		return err
	}
	authors, err := loadAuthors(db)
	if err != nil {
		return err
	}
	start := time.Now()
	e := &exporter{album: album, chrome: chrome, authors: authors}
	home, shop, err := e.export(context.Background(), is, out, start)
	if err != nil {
		return err
	}
	fmt.Printf("%s\n%s\n%d pages in %s\n", home, shop, is.Pages, time.Since(start).Round(time.Millisecond))
	return nil
}
