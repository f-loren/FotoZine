package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// settingsFrom: the pages «Impostazioni del numero» is opened from, and goes back to (?da=); the first when it does not say.
var settingsFrom = []string{"foto", "scrivania", "esporta"}

type settingsAlbum struct {
	albumCard
	Used string // «in pages 4, 5» when its photos are there: it cannot be removed; "" otherwise
}

// settingsWas goes back and forth in the form: only what the person changed is saved, so a form left open
// does not take back what somebody else saved meanwhile.
type settingsWas struct {
	Name   string
	Pages  int
	Albums []string
}

type settingsPage struct {
	ID            int64
	Issue, Name   string // the name it has, the name in the field
	From, Back    string
	Mine, ToGroup bool
	Pages         []pageChoice
	Albums        []settingsAlbum
	Errors        []string
	Was           settingsWas // what the form showed when it was opened
	pages         int         // chosen
	has, chosen   []string    // the albums it has, the albums chosen
}

// querier is what the settings read with: the database, or the transaction that saves them.
type querier interface {
	Query(string, ...any) (*sql.Rows, error)
	QueryRow(string, ...any) *sql.Row
}

// albumPages says in which pages the photos of each album are, in order.
func albumPages(q querier, id int64, pages int) (map[string][]int, error) {
	rows, err := q.Query(`SELECT s.pos, o.x, o.w, o.file FROM object o JOIN spread s ON s.id = o.spread_id
		WHERE s.issue_id = ? AND o.kind = 'photo'`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string][]int{}
	for rows.Next() {
		var pos int
		var o object
		if err := rows.Scan(&pos, &o.X, &o.W, &o.File); err != nil {
			return nil, err
		}
		dir, _, _ := strings.Cut(o.File, "/")
		o.X = min(max(o.X, 1-o.W), 2*pageW-1) // all in the bleed, off the paper: it is the nearer page's
		for side, p := range spreadPages(pos, pages) {
			if touches(o, float64(side)*pageW) && !slices.Contains(out[dir], p) {
				out[dir] = append(out[dir], p)
			}
		}
	}
	for _, l := range out {
		slices.Sort(l)
	}
	return out, rows.Err()
}

// spreadPages are the left and right page of a spread (the opposite of pageOf).
func spreadPages(pos, pages int) [2]int {
	if pos == 0 {
		return [2]int{pages, 1}
	}
	return [2]int{2 * pos, 2*pos + 1}
}

func joinInts(l []int) string {
	s := make([]string, len(l))
	for i, n := range l {
		s[i] = strconv.Itoa(n)
	}
	return strings.Join(s, ", ")
}

// settings is «Impostazioni del numero» (SPEC 3): name, pages, who works on it, albums.
func (s *server) settings(w http.ResponseWriter, r *http.Request, me person) {
	id, name, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	from := r.FormValue("da")
	if !slices.Contains(settingsFrom, from) {
		from = settingsFrom[0]
	}
	d := &settingsPage{ID: id, Issue: name, Name: name, From: from, Back: fmt.Sprintf("/numero/%d/%s", id, from)}
	if err := s.db.QueryRow(`SELECT pages, owner IS NOT NULL FROM issue WHERE id = ?`, id).Scan(&d.pages, &d.Mine); err != nil {
		s.error(w, r, err)
		return
	}
	var err error
	if d.has, err = s.issueAlbums(id); err != nil {
		s.error(w, r, err)
		return
	}
	als, err := s.albums.list()
	if err != nil {
		s.error(w, r, err)
		return
	}
	d.chosen = d.has
	current := d.pages
	d.Was = settingsWas{name, current, d.has}
	if r.Method == http.MethodPost {
		d.Name, d.ToGroup = strings.TrimSpace(r.FormValue("name")), r.FormValue("who") == "group"
		if n := []rune(d.Name); len(n) > 120 {
			d.Name = string(n[:120])
		}
		if d.pages, _ = strconv.Atoi(r.FormValue("pages")); !slices.Contains(pageCounts, d.pages) {
			s.fail(w, r, http.StatusBadRequest, "err.pages")
			return
		}
		d.Was = settingsWas{Name: r.FormValue("was_name"), Albums: r.PostForm["was_album"]}
		d.Was.Pages, _ = strconv.Atoi(r.FormValue("was_pages"))
		d.chosen = nil
		for _, a := range r.PostForm["album"] {
			if (slices.Contains(d.has, a) || slices.ContainsFunc(als, func(x album) bool { return x.Name == a })) && !slices.Contains(d.chosen, a) {
				d.chosen = append(d.chosen, a)
			}
		}
		if err := s.saveSettings(pickLang(r), d); err != nil {
			s.error(w, r, err)
			return
		}
		if len(d.Errors) == 0 {
			s.live.send(id, "", "reload", struct{}{})
			http.Redirect(w, r, d.Back, http.StatusSeeOther)
			return
		}
	}
	used, err := albumPages(s.db, id, current)
	if err != nil {
		s.error(w, r, err)
		return
	}
	lg, now := pickLang(r), time.Now()
	for _, p := range pageCounts {
		d.Pages = append(d.Pages, pageChoice{N: p, Sheets: p / 4, On: p == d.pages})
	}
	for _, a := range d.has { // an album that left the folder is still shown, to be taken off
		if !slices.ContainsFunc(als, func(x album) bool { return x.Name == a }) {
			als = append(als, album{Name: a, Title: albumTitle(a)})
		}
	}
	for _, a := range als {
		c := settingsAlbum{albumCard: s.cardOf(lg, a, now)}
		c.On = slices.Contains(d.chosen, a.Name)
		if p := used[a.Name]; len(p) > 0 && slices.Contains(d.has, a.Name) {
			c.On, c.Used = true, tr(lg, "settings.album_in", "pages", joinInts(p))
		}
		d.Albums = append(d.Albums, c)
	}
	code := http.StatusOK
	if len(d.Errors) > 0 {
		code = http.StatusConflict
	}
	s.page(w, r, code, "settings", d)
}

// saveSettings writes everything or nothing. What cannot be done goes into d.Errors, in words.
func (s *server) saveSettings(lg string, d *settingsPage) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	// Written first: from here on nobody puts anything on the pages looked at below.
	if _, err := tx.Exec(`UPDATE issue SET changed_at = ? WHERE id = ?`, time.Now().Unix(), d.ID); err != nil {
		return err
	}
	var pages int
	var name string
	if err := tx.QueryRow(`SELECT name, pages FROM issue WHERE id = ?`, d.ID).Scan(&name, &pages); err != nil {
		return err
	}
	newName, newPages := d.Name, d.pages
	if newName == d.Was.Name {
		newName = name
	}
	if newPages == d.Was.Pages {
		newPages = pages
	}
	if d.Name == "" {
		d.Errors = append(d.Errors, tr(lg, "settings.err_name"))
	}
	used, err := albumPages(tx, d.ID, pages) // before the last spread moves
	if err != nil {
		return err
	}
	full, err := resizeIssue(tx, d.ID, pages, newPages)
	if err != nil {
		return err
	}
	if len(full) > 0 {
		d.Errors = append(d.Errors, tr(lg, "settings.err_pages", "pages", joinInts(full)))
	}
	for _, a := range d.Was.Albums {
		if slices.Contains(d.chosen, a) {
			continue
		}
		if p := used[a]; len(p) > 0 {
			d.Errors = append(d.Errors, tr(lg, "settings.err_album", "album", albumTitle(a), "pages", joinInts(p)))
			continue
		}
		if _, err := tx.Exec(`DELETE FROM issue_album WHERE issue_id = ? AND album = ?`, d.ID, a); err != nil {
			return err
		}
		if _, err := tx.Exec(`DELETE FROM tray WHERE issue_id = ? AND substr(file, 1, length(?) + 1) = ? || '/'`, d.ID, a, a); err != nil {
			return err
		}
	}
	for _, a := range d.chosen {
		if slices.Contains(d.Was.Albums, a) {
			continue
		}
		if _, err := tx.Exec(`INSERT INTO issue_album (issue_id, album) VALUES (?, ?) ON CONFLICT DO NOTHING`, d.ID, a); err != nil {
			return err
		}
	}
	if len(d.Errors) > 0 {
		return nil // rolled back
	}
	if _, err := tx.Exec(`UPDATE issue SET name = ?, pages = ? WHERE id = ?`, newName, newPages, d.ID); err != nil {
		return err
	}
	if d.ToGroup { // never the other way (SPEC 3)
		if _, err := tx.Exec(`UPDATE issue SET owner = NULL WHERE id = ?`, d.ID); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// resizeIssue adds or removes the spreads just before the last one, the colophon's, which keeps what it has
// and moves. Spreads to remove must be empty: otherwise their pages come back and nothing is done.
func resizeIssue(tx *sql.Tx, id int64, from, to int) (full []int, err error) {
	last, newLast := from/2-1, to/2-1
	if from == to {
		return nil, nil
	}
	rows, err := tx.Query(`SELECT DISTINCT s.pos FROM spread s JOIN object o ON o.spread_id = s.id
		WHERE s.issue_id = ? AND s.pos >= ? AND s.pos < ? ORDER BY s.pos`, id, newLast, last)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var pos int
		if err := rows.Scan(&pos); err != nil {
			rows.Close()
			return nil, err
		}
		p := spreadPages(pos, from)
		full = append(full, p[:]...)
	}
	rows.Close()
	if err := rows.Err(); err != nil || len(full) > 0 {
		return full, err
	}
	if _, err := tx.Exec(`DELETE FROM spread WHERE issue_id = ? AND pos >= ? AND pos < ?`, id, newLast, last); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`UPDATE spread SET pos = ? WHERE issue_id = ? AND pos = ?`, newLast, id, last); err != nil {
		return nil, err
	}
	for pos := last; pos < newLast; pos++ {
		if _, err := tx.Exec(`INSERT INTO spread (issue_id, pos) VALUES (?, ?)`, id, pos); err != nil {
			return nil, err
		}
	}
	return nil, nil
}
