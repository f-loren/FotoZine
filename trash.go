package main

import (
	"log"
	"net/http"
	"strconv"
	"time"
)

// The Cestino (decision 53): «Elimina» only puts an issue there, «Annulla» and «Rimetti» take it
// out, and after trashDays its rows go for good. Photos in the albums and exported PDFs stay.

const (
	trashDays  = 30
	daySeconds = 24 * 60 * 60
)

// seen is the condition on the issues a person may see (the argument is their sub): the group's
// and their own, never one in the trash. Every page and call about an issue goes through it.
const seen = `(owner IS NULL OR owner = ?) AND id NOT IN (SELECT issue_id FROM issue_trash)`

type trashCard struct {
	ID         int64
	Name, Note string
}

// trashed lists the trash as me sees it, the last one in first.
func (s *server) trashed(me person, lg string, now time.Time) (out []trashCard, err error) {
	rows, err := s.db.Query(`SELECT i.id, i.name, i.pages, t.at FROM issue_trash t JOIN issue i ON i.id = t.issue_id
		WHERE i.owner IS NULL OR i.owner = ? ORDER BY t.at DESC, i.id DESC`, me.Sub)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var c trashCard
		var pages int
		var at int64
		if err := rows.Scan(&c.ID, &c.Name, &pages, &at); err != nil {
			return nil, err
		}
		left := max(1, int((at+trashDays*daySeconds-now.Unix()+daySeconds-1)/daySeconds)) // rounded up
		c.Note = tr(lg, "trash.note", "pages", trn(lg, "pages_n", pages), "left", trn(lg, "trash.left", left))
		out = append(out, c)
	}
	return out, rows.Err()
}

// move handles the two POSTs of the trash. change writes it (arguments: id, sub); when it changes
// nothing the answer is still fine if the issue is already where it was sent (a second click).
func (s *server) move(w http.ResponseWriter, r *http.Request, me person, change, already string, args ...any) (id int64, ok bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.fail(w, r, http.StatusNotFound, "err.not_found")
		return 0, false
	}
	res, err := s.db.Exec(change, append(args, id, me.Sub)...)
	if err != nil {
		s.error(w, r, err)
		return 0, false
	}
	if n, _ := res.RowsAffected(); n > 0 {
		return id, true
	}
	var there bool
	if err := s.db.QueryRow(already, id, me.Sub).Scan(&there); err != nil {
		s.error(w, r, err)
		return 0, false
	}
	if !there {
		s.fail(w, r, http.StatusNotFound, "err.not_found")
	}
	return id, there
}

// deleteIssue is «Elimina» on the card of an issue. Who may see an issue may delete it: any member
// for the group's, only its maker for a personal one.
func (s *server) deleteIssue(w http.ResponseWriter, r *http.Request, me person) {
	id, ok := s.move(w, r, me,
		`INSERT OR IGNORE INTO issue_trash (issue_id, at) SELECT id, ? FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?)`,
		`SELECT count(*) > 0 FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?)`, time.Now().Unix())
	if !ok {
		return
	}
	s.live.send(id, "", "gone", struct{}{})
	http.Redirect(w, r, "/?eliminato="+strconv.FormatInt(id, 10), http.StatusSeeOther)
}

// restoreIssue is «Annulla» after «Elimina», and «Rimetti» in the Cestino.
func (s *server) restoreIssue(w http.ResponseWriter, r *http.Request, me person) {
	if _, ok := s.move(w, r, me,
		`DELETE FROM issue_trash WHERE issue_id = (SELECT id FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?))`,
		`SELECT count(*) > 0 FROM issue WHERE id = ? AND `+seen); ok {
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

// purge deletes for good what has been in the trash for trashDays. It runs when the list of issues
// is opened: what nobody looks at can wait. A failure is logged and tried again the next time.
func (s *server) purge(now time.Time) {
	limit := now.Unix() - trashDays*daySeconds
	var old []int64
	rows, err := s.db.Query(`SELECT issue_id FROM issue_trash WHERE at <= ?`, limit)
	if err != nil {
		log.Printf("trash: %v", err)
		return
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			log.Printf("trash: %v", err)
			break
		}
		old = append(old, id)
	}
	rows.Close()
	for _, id := range old {
		if err := s.erase(id, limit); err != nil {
			log.Printf("trash: issue %d: %v", id, err)
		}
	}
}

// erase removes every row of an issue, only if it is still in the trash since before limit: one
// taken out in the meantime stays.
func (s *server) erase(id, limit int64) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`DELETE FROM issue_trash WHERE issue_id = ? AND at <= ?`, id, limit)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); n == 0 {
		return err
	}
	for _, q := range []string{ // children before parents: foreign keys are on
		`DELETE FROM export_file WHERE issue_id = ?`,
		`DELETE FROM tray WHERE issue_id = ?`,
		`DELETE FROM issue_album WHERE issue_id = ?`,
		`DELETE FROM object WHERE spread_id IN (SELECT id FROM spread WHERE issue_id = ?)`,
		`DELETE FROM spread WHERE issue_id = ?`,
		`DELETE FROM desk_rev WHERE issue_id = ?`,
		`INSERT INTO issue_gone (id) VALUES (?)`,
		`DELETE FROM issue WHERE id = ?`,
	} {
		if _, err := tx.Exec(q, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}
