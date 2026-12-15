package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/collate"
	"golang.org/x/text/language"
)

// albumOf is the album of a photo: the first folder of its path in the album
// folder (25). A photo lying in the root belongs to no album.
func albumOf(file string) string {
	name, _, found := strings.Cut(filepath.ToSlash(file), "/")
	if !found {
		return ""
	}
	return name
}

// authorOf says who took a photo, in the order of decision 39: the name in
// the file name («Anna Rossi 12.jpg»), else the Artist tag of the photo, else
// the one chosen by hand for that file, else nobody.
func authorOf(albumDir, file string, manual map[string]string) string {
	if !filepath.IsLocal(file) {
		return ""
	}
	if n := cleanName(authorFromName(file)); n != "" {
		return n
	}
	if n := cleanName(readTags(filepath.Join(albumDir, file)).artist); n != "" {
		return n
	}
	return cleanName(manual[file])
}

// saveAuthor writes by hand who took a photo whose file says nothing about it:
// once per file, valid in every issue, never changed from the app (39).
// It answers the key of the text that says what is wrong, or "" when it is saved.
func saveAuthor(db *sql.DB, albumDir, file, name string) (string, error) {
	if authorOf(albumDir, file, nil) != "" {
		return "err.author_set", nil
	}
	name = strings.Join(strings.Fields(name), " ")
	if n := utf8.RuneCountInString(name); n == 0 || n > 80 || !utf8.ValidString(name) ||
		strings.ContainsFunc(name, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) {
		return "err.author_name", nil
	}
	res, err := db.Exec(`INSERT INTO author (file, name) VALUES (?, ?) ON CONFLICT(file) DO NOTHING`, file, name)
	if err != nil {
		return "", err
	}
	if n, err := res.RowsAffected(); err != nil || n == 0 {
		return "err.author_set", err
	}
	return "", nil
}

// albumDate is the date an album shows in the colophon: its oldest shot date;
// without one (a folder of screenshots) the day FrameClub writes in the folder
// name, else the date of the folder. Zero when the folder is gone.
// shortcut: only photos directly in the album folder count, not in folders inside it.
func albumDate(albumDir, album string) time.Time {
	dir := filepath.Join(albumDir, album)
	var oldest time.Time
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if !e.Type().IsRegular() || !photoExt[strings.ToLower(filepath.Ext(e.Name()))] {
			continue
		}
		if t := readTags(filepath.Join(dir, e.Name())).taken; !t.IsZero() && (oldest.IsZero() || t.Before(oldest)) {
			oldest = t
		}
	}
	if oldest.IsZero() {
		if t, err := time.Parse("2006-01-02", album[:min(10, len(album))]); err == nil {
			return t
		}
		if st, err := os.Stat(dir); err == nil {
			oldest = st.ModTime()
		}
	}
	return oldest
}

// colophonBody is the text of the colophon: who took the photos, the albums
// with month and year, then the free line the group wrote.
// shortcut: the albums are those of the photos on the pages, not those the issue was made from, which this thread cannot read yet.
func colophonBody(lang string, authors []string, albums map[string]time.Time, free string) string {
	coll := collate.New(language.Make(lang))
	var lines []string
	if len(authors) > 0 {
		sorted := slices.Clone(authors)
		coll.SortStrings(sorted)
		lines = append(lines, tr(lang, "colophon.photos", "names", joinNames(lang, sorted)))
	}
	if len(albums) > 0 {
		names := make([]string, 0, len(albums))
		for n := range albums {
			names = append(names, n)
		}
		sort.Slice(names, func(i, j int) bool { // oldest first, undated last, then by name
			if a, b := albums[names[i]], albums[names[j]]; !a.Equal(b) {
				return b.IsZero() || (!a.IsZero() && a.Before(b))
			}
			return coll.CompareString(names[i], names[j]) < 0
		})
		items := make([]string, len(names))
		for i, n := range names {
			d := albums[n]
			if d.IsZero() { // the folder is gone: the name alone, no made-up date
				items[i] = albumTitle(n)
				continue
			}
			items[i] = tr(lang, "colophon.album", "name", albumTitle(n),
				"month", tr(lang, fmt.Sprintf("month.%d", d.Month())), "year", strconv.Itoa(d.Year()))
		}
		lines = append(lines, tr(lang, "colophon.albums", "list", strings.Join(items, ", ")))
	}
	if free = strings.TrimSpace(free); free != "" {
		lines = append(lines, free)
	}
	return strings.Join(lines, "\n")
}

// joinNames writes "A", "A and B", "A, B and C".
func joinNames(lang string, names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " " + tr(lang, "list.and") + " " + names[len(names)-1]
}

// writeColophons turns every colophon object of the issue into the text it
// shows: authors and albums come from the photos used on the pages, so the
// colophon follows the pages by itself. It is called when a page is drawn or
// printed; the database keeps only the free line.
func writeColophons(is *issue, albumDir string, manual map[string]string) {
	authors := map[string]bool{}
	albums := map[string]time.Time{}
	var colophons []*object
	for _, sp := range is.Spreads {
		for i := range sp {
			switch o := &sp[i]; o.Kind {
			case "photo":
				if !filepath.IsLocal(o.File) {
					continue
				}
				if n := authorOf(albumDir, o.File, manual); n != "" {
					authors[n] = true
				}
				if a := albumOf(o.File); a != "" {
					if _, ok := albums[a]; !ok {
						albums[a] = albumDate(albumDir, a)
					}
				}
			case "colophon":
				colophons = append(colophons, o)
			}
		}
	}
	list := make([]string, 0, len(authors))
	for n := range authors {
		list = append(list, n)
	}
	for _, o := range colophons {
		o.Kind, o.Body = "text", colophonBody(is.Lang, list, albums, o.Body)
	}
}

// cleanName makes a name from a file or a form fit to print: valid text, no
// control or invisible characters, no stray spaces, at most 80 characters.
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) { // Cf: zero-width and direction marks, which print as nothing or turn the line around
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 80 {
		s = string(r[:80])
	}
	return s
}
