package main

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// exportService is the Esporta screen on the server: the list of what to fix,
// the two PDFs written to the «Fanzine» folder, their download, and the author
// of a photo chosen by hand. The server mounts Routes on its mux (routes in app.go).
type exportService struct {
	DB      *sql.DB
	Album   string // album folder, read only
	Fanzine string // folder the PDFs go to
	Chrome  string // Chromium binary
	Cornice string // origin that may frame the page, "" = nobody (see frameAncestors)

	// Authorize says whether the person of the request may see the issue (a
	// personal issue is seen by whoever made it, 22). A non-nil error means
	// "Issue not found", the same answer as for an issue that does not exist.
	// Required: with no way to tell who may see what, nothing is served.
	Authorize func(r *http.Request, issueID int64) error
	// Who is asking, for the initials that open the menu; nil leaves the bar without them.
	Who func(r *http.Request) (name string, ok bool)

	mu  sync.Mutex // one PDF at a time: Chromium and the photos are heavy
	now func() time.Time
}

// Routes puts the page and the API of Esporta on mux.
func (s *exportService) Routes(mux *http.ServeMux) {
	if s.Authorize == nil {
		panic("exportService needs Authorize: without it nobody could be told apart")
	}
	mux.HandleFunc("GET /numero/{id}/esporta", s.page)
	mux.HandleFunc("GET /api/numero/{id}/esporta/controlli", s.checks)
	mux.HandleFunc("POST /api/numero/{id}/esporta", s.export)
	mux.HandleFunc("GET /api/numero/{id}/esporta/file/{name}", s.download)
	mux.HandleFunc("PUT /api/numero/{id}/autori", s.setAuthor)
}

type apiError struct {
	Error string `json:"error"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// issueFor reads the issue of the request, or answers "Issue not found" and returns nil.
func (s *exportService) issueFor(w http.ResponseWriter, r *http.Request) *issue {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.Authorize(r, id)
	}
	var is *issue
	if err == nil {
		is, err = loadIssue(s.DB, id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			log.Printf("issue %d: %v", id, err)
			writeJSON(w, http.StatusInternalServerError, apiError{tr(pickLang(r), "error.export_failed")})
			return nil
		}
	}
	switch {
	case errors.Is(err, errNoLogin) && !strings.HasPrefix(r.URL.Path, "/api/"):
		toLogin(w, r) // the page: to the club's login
		return nil
	case errors.Is(err, errNoLogin):
		writeJSON(w, http.StatusUnauthorized, apiError{tr(pickLang(r), "err.login_needed")})
		return nil
	case err != nil:
		writeJSON(w, http.StatusNotFound, apiError{tr(pickLang(r), "error.issue_not_found")})
		return nil
	}
	return is
}

// loadAuthors reads the authors chosen by hand, by photo file.
func loadAuthors(db interface {
	Query(string, ...any) (*sql.Rows, error)
}) (map[string]string, error) {
	rows, err := db.Query(`SELECT file, name FROM author`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]string{}
	for rows.Next() {
		var f, n string
		if err := rows.Scan(&f, &n); err != nil {
			return nil, err
		}
		m[f] = n
	}
	return m, rows.Err()
}

func (s *exportService) page(w http.ResponseWriter, r *http.Request) {
	if s.issueFor(w, r) == nil {
		return
	}
	b, _ := webFiles.ReadFile("web/esporta.html")
	b = bytes.Replace(b, []byte(`<html lang="it"`), []byte(`<html lang="`+pickLang(r)+`"`), 1)
	me := ""
	if s.Who != nil {
		if name, ok := s.Who(r); ok {
			n := html.EscapeString(name)
			me = `<button type="button" class="av" popovertarget="io" data-name="` + n + `" aria-haspopup="menu" aria-label="` + html.EscapeString(tr(pickLang(r), "menu.open", "name", name)) + `">` + html.EscapeString(person{Name: name}.Initials()) + `</button>`
		}
	}
	b = bytes.Replace(b, []byte("<!--me-->"), []byte(me), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors "+frameAncestors(s.Cornice))
	w.Write(b)
}

type checksReply struct {
	Issue struct {
		ID    int64  `json:"id"`
		Name  string `json:"name"`
		Pages int    `json:"pages"`
		Lang  string `json:"lang"`
	} `json:"issue"`
	Problems []problem `json:"problems"`
	Authors  []string  `json:"authors"` // names already used, to suggest when one is missing
}

func (s *exportService) checks(w http.ResponseWriter, r *http.Request) {
	is := s.issueFor(w, r)
	if is == nil {
		return
	}
	manual, err := loadAuthors(s.DB)
	if err != nil {
		log.Printf("authors: %v", err)
		writeJSON(w, http.StatusInternalServerError, apiError{tr(pickLang(r), "error.export_failed")})
		return
	}
	var out checksReply
	out.Issue.ID, out.Issue.Name, out.Issue.Pages, out.Issue.Lang = is.ID, is.Name, is.Pages, is.Lang
	out.Problems = checkIssue(is, s.Album, manual)
	if out.Problems == nil {
		out.Problems = []problem{}
	}
	seen := map[string]bool{}
	out.Authors = []string{}
	for _, n := range manual {
		if !seen[n] {
			seen[n] = true
			out.Authors = append(out.Authors, n)
		}
	}
	writeJSON(w, http.StatusOK, out)
}

// sameOriginJSON refuses a body that a form on another site could have sent.
func sameOriginJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if mt != "application/json" || json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(v) != nil {
		writeJSON(w, http.StatusBadRequest, apiError{tr(pickLang(r), "error.save_failed")})
		return false
	}
	return true
}

func (s *exportService) export(w http.ResponseWriter, r *http.Request) {
	is := s.issueFor(w, r)
	if is == nil {
		return
	}
	var req struct {
		Kind string `json:"kind"` // home or shop
	}
	if !sameOriginJSON(w, r, &req) {
		return
	}
	if req.Kind != "home" && req.Kind != "shop" {
		writeJSON(w, http.StatusBadRequest, apiError{tr(pickLang(r), "error.export_failed")})
		return
	}
	fail := func(err error) {
		log.Printf("export of issue %d: %v", is.ID, err)
		writeJSON(w, http.StatusInternalServerError, apiError{tr(pickLang(r), "error.export_failed")})
	}
	// The scrivania or the authors form may be saving while we wait: read both again once we hold our turn.
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Authorize(r, is.ID) != nil { // gone to the Cestino while we waited
		writeJSON(w, http.StatusNotFound, apiError{tr(pickLang(r), "error.issue_not_found")})
		return
	}
	is, err := loadIssue(s.DB, is.ID)
	if err != nil {
		fail(err)
		return
	}
	manual, err := loadAuthors(s.DB)
	if err != nil {
		fail(err)
		return
	}
	now := time.Now
	if s.now != nil {
		now = s.now
	}
	e := &exporter{album: s.Album, chrome: s.Chrome, authors: manual}
	home, shop, err := e.exportKinds(r.Context(), is, s.Fanzine, now(), req.Kind == "home", req.Kind == "shop")
	if err != nil {
		fail(err)
		return
	}
	path := home + shop
	name := filepath.Base(path)
	if _, err := s.DB.ExecContext(context.WithoutCancel(r.Context()), `INSERT INTO export_file (issue_id, name, kind) VALUES (?, ?, ?) ON CONFLICT (issue_id, name) DO UPDATE SET kind = excluded.kind`, is.ID, name, req.Kind); err != nil {
		fail(err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"name": name,
		"kind": req.Kind,
		"url":  "/api/numero/" + strconv.FormatInt(is.ID, 10) + "/esporta/file/" + url.PathEscape(name),
	})
}

func (s *exportService) download(w http.ResponseWriter, r *http.Request) {
	is := s.issueFor(w, r)
	if is == nil {
		return
	}
	name := r.PathValue("name")
	var n int
	// Only a PDF this issue wrote can be read back: the folder holds those of other issues too.
	if err := s.DB.QueryRow(`SELECT count(*) FROM export_file WHERE issue_id = ? AND name = ?`, is.ID, name).Scan(&n); err != nil || n == 0 || name != filepath.Base(name) {
		writeJSON(w, http.StatusNotFound, apiError{tr(pickLang(r), "error.issue_not_found")})
		return
	}
	f, err := os.Open(filepath.Join(s.Fanzine, name))
	if err != nil {
		writeJSON(w, http.StatusNotFound, apiError{tr(pickLang(r), "error.issue_not_found")})
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// An ASCII name for old programs, and the real one (the PDF names hold dashes and accents) for the others.
	ascii := strings.Map(func(r rune) rune {
		if r < 0x20 || r > 0x7e || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"; filename*=utf-8''%s`, ascii, strings.ReplaceAll(url.QueryEscape(name), "+", "%20")))
	http.ServeContent(w, r, name, st.ModTime(), f)
}

// setAuthor writes by hand the author of a photo of this issue, with the rule of saveAuthor.
func (s *exportService) setAuthor(w http.ResponseWriter, r *http.Request) {
	is := s.issueFor(w, r)
	if is == nil {
		return
	}
	var req struct{ File, Name string }
	if !sameOriginJSON(w, r, &req) {
		return
	}
	used := false
	for _, sp := range is.Spreads {
		for _, o := range sp {
			used = used || (o.Kind == "photo" && o.File == req.File)
		}
	}
	if !used || !filepath.IsLocal(req.File) {
		writeJSON(w, http.StatusBadRequest, apiError{tr(pickLang(r), "error.save_failed")})
		return
	}
	key, err := saveAuthor(s.DB, s.Album, req.File, req.Name)
	if err != nil {
		log.Printf("author of %q: %v", req.File, err)
		writeJSON(w, http.StatusInternalServerError, apiError{tr(pickLang(r), "error.save_failed")})
		return
	}
	if key != "" {
		writeJSON(w, http.StatusBadRequest, apiError{tr(pickLang(r), key)})
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
