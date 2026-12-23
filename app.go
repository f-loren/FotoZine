package main

import (
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"maps"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"
	"time"
)

// server is the web app: login, the list of issues, a new issue, choosing the photos.
type server struct {
	db     *sql.DB
	albums *albums
	oidc   *oidc
	secure bool                          // https: cookies only over TLS
	tmpl   map[string]*template.Template // by language
	live   *hub

	fanzine, chrome string // where Esporta writes the PDFs, and the Chromium that makes them
	cornice         string // origin of the club's Home that may frame the app, "" = nobody (FOTOZINE_CORNICE)
}

var icons = map[string]string{
	"back": `<path d="M15 18l-6-6 6-6"/>`, "plus": `<path d="M12 5v14M5 12h14"/>`,
	"lock":  `<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>`,
	"check": `<path d="M5 12.5l4.5 4.5L19 7.5"/>`, "arrow": `<path d="M5 12h14M13 6l6 6-6 6"/>`,
	"group":    `<circle cx="9" cy="8" r="3"/><path d="M3 19a6 6 0 0 1 12 0"/><circle cx="17" cy="9" r="2.5"/><path d="M16 14a5 5 0 0 1 5 5"/>`,
	"warn":     `<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17h.01"/>`,
	"settings": `<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>`,
	"img":      `<rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="9" cy="10" r="1.5"/><path d="M21 16l-5-5-8 8"/>`,
	"zoom":     `<circle cx="11" cy="11" r="6.5"/><path d="M20 20l-4.4-4.4"/>`, "next": `<path d="M9 18l6-6-6-6"/>`, "close": `<path d="M6 6l12 12M18 6L6 18"/>`,
}

// pageCounts: multiples of 4, because every A4 sheet carries four pages (SPEC 3).
var pageCounts = []int{8, 12, 16, 20, 24}

// thumbURL is the 400 px preview of a photo, the same the desk shows (desk.go).
func thumbURL(p string) string { return "/anteprima?n=400&f=" + url.QueryEscape(p) }

func newServer(db *sql.DB, al *albums, o *oidc, secure bool) (*server, error) {
	s := &server{db: db, albums: al, oidc: o, secure: secure, tmpl: map[string]*template.Template{}, live: newHub()}
	for _, lang := range supportedLangs { // one set of pages per language: its words are in its functions
		funcs := langFuncs(lang)
		funcs["icon"] = func(name string) template.HTML {
			return template.HTML(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + icons[name] + `</svg>`)
		}
		funcs["thumb"] = thumbURL
		t, err := template.New("").Funcs(funcs).ParseFS(webFiles, "web/app.html")
		if err != nil {
			return nil, err
		}
		s.tmpl[lang] = t
	}
	return s, nil
}

// webHandler serves the files of the pages. Browsers and proxies must ask again every time (304 if nothing changed):
// a new page with an old script does not start.
func webHandler() http.Handler {
	files := http.FileServerFS(webFiles)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if b, err := webFiles.ReadFile(strings.TrimPrefix(r.URL.Path, "/")); err == nil {
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(b)))
		}
		files.ServeHTTP(w, r)
	})
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /web/", webHandler())
	mux.HandleFunc("GET /accesso", s.login)
	mux.HandleFunc("GET /accesso/ritorno", s.loginReturn)
	mux.HandleFunc("GET /uscito", func(w http.ResponseWriter, r *http.Request) { s.page(w, r, http.StatusOK, "out", nil) })
	mux.HandleFunc("POST /esci", s.logout)
	mux.HandleFunc("POST /lingua", s.setLang)
	mux.HandleFunc("GET /{$}", s.member(s.issues))
	mux.HandleFunc("GET /nuovo", s.member(s.newIssueForm))
	mux.HandleFunc("POST /nuovo", s.member(s.createIssue))
	mux.HandleFunc("GET /numero/{id}/elimina", s.member(s.deleteIssue))
	mux.HandleFunc("POST /numero/{id}/elimina", s.member(s.deleteIssue))
	mux.HandleFunc("GET /numero/{id}/impostazioni", s.member(s.settings))
	mux.HandleFunc("POST /numero/{id}/impostazioni", s.member(s.settings))
	mux.HandleFunc("GET /numero/{id}/foto", s.member(s.choose))
	mux.HandleFunc("POST /numero/{id}/tavolo", s.member(s.toggleTray))
	mux.HandleFunc("POST /numero/{id}/autore", s.member(s.setAuthor))
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) { s.fail(w, r, http.StatusNotFound, "err.page_not_found") })
	(&deskAPI{db: s.db, albums: s.albums, live: s.live, who: func(r *http.Request) (string, string, bool) {
		p, ok := s.who(r)
		return p.Sub, p.Name, ok
	}}).register(mux)
	(&exportService{DB: s.db, Album: s.albums.dir, Fanzine: s.fanzine, Chrome: s.chrome, Cornice: s.cornice, Authorize: func(r *http.Request, id int64) error {
		_, err := s.mayView(r, id)
		return err
	}}).Routes(mux)
	return http.NewCrossOriginProtection().Handler(headers(mux, s.cornice))
}

// frameAncestors is who may put the pages in a frame: nobody, or the club's Home when FOTOZINE_CORNICE is set.
func frameAncestors(cornice string) string {
	if cornice == "" {
		return "'none'"
	}
	return "'self' " + cornice
}

// headers: only our own files run in the page. Style attributes are allowed: the desk places
// its frames, guides and miniatures with them; scripts and style sheets stay our own.
func headers(h http.Handler, cornice string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; style-src-attr 'unsafe-inline'; frame-ancestors "+frameAncestors(cornice)+"; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		h.ServeHTTP(w, r)
	})
}

// member lets in only who has logged in with the club; the others go to the login (criterion 1).
func (s *server) member(h func(http.ResponseWriter, *http.Request, person)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		p, ok := s.who(r)
		if !ok {
			if r.Method == http.MethodGet && r.URL.Path != "/anteprima" {
				toLogin(w, r)
			} else {
				s.fail(w, r, http.StatusUnauthorized, "err.login_needed")
			}
			return
		}
		h(w, r, p)
	}
}

// page writes a page of the app in the language of the request.
func (s *server) page(w http.ResponseWriter, r *http.Request, code int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := s.tmpl[pickLang(r)].ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
	}
}

// fail shows a message, given by the key of its text.
func (s *server) fail(w http.ResponseWriter, r *http.Request, code int, key string) {
	s.page(w, r, code, "fail", tr(pickLang(r), key))
}

func (s *server) error(w http.ResponseWriter, r *http.Request, err error) {
	log.Printf("error: %v", err)
	s.fail(w, r, http.StatusInternalServerError, "err.generic")
}

type issueCard struct {
	ID          int64
	Name, Note  string
	Cover       string // thumbnail of the cover photo, "" when there is none
	Pages, Tray int    // what deleting it loses, said in the confirmation
	Mine        bool
}

// issues is «I tuoi numeri»: the group's, then one's own (20, 22).
func (s *server) issues(w http.ResponseWriter, r *http.Request, me person) {
	rows, err := s.db.Query(`SELECT i.id, i.name, i.pages, i.owner IS NOT NULL, i.changed_at,
		  (SELECT o.file FROM object o JOIN spread sp ON sp.id = o.spread_id
		   WHERE sp.issue_id = i.id AND sp.pos = 0 AND o.kind = 'photo' AND o.x + o.w / 2 > 148
		   ORDER BY o.z DESC, o.id DESC LIMIT 1),
		  (SELECT count(*) FROM tray t WHERE t.issue_id = i.id)
		FROM issue i WHERE i.owner IS NULL OR i.owner = ? ORDER BY i.changed_at DESC, i.id DESC`, me.Sub)
	if err != nil {
		s.error(w, r, err)
		return
	}
	defer rows.Close()
	var data struct {
		Me          person
		Group, Mine []issueCard
	}
	data.Me = me
	now, lg := time.Now(), pickLang(r)
	for rows.Next() {
		var c issueCard
		var changed int64
		var cover sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &c.Pages, &c.Mine, &changed, &cover, &c.Tray); err != nil {
			s.error(w, r, err)
			return
		}
		c.Note = trn(lg, "pages_n", c.Pages)
		if ch := changedIn(lg, changed, now); ch != "" {
			c.Note = tr(lg, "issues.note", "pages", c.Note, "changed", ch)
		}
		if cover.Valid && s.albums.valid(cover.String) {
			c.Cover = thumbURL(cover.String)
		}
		if n := s.live.count(c.ID, me.Sub); n > 0 && !c.Mine {
			c.Note = tr(lg, "issues.here", "note", c.Note, "here", trn(lg, "here_n", n))
		}
		if c.Mine {
			data.Mine = append(data.Mine, c)
		} else {
			data.Group = append(data.Group, c)
		}
	}
	if err := rows.Err(); err != nil {
		s.error(w, r, err)
		return
	}
	s.page(w, r, http.StatusOK, "issues", data)
}

// deleteIssue is «Elimina» on the card of an issue. Who may see an issue may delete it: any member
// for the group's, only its maker for a personal one (issueFor answers «not found» to the others).
// Without confirm=1 it only asks, as a page: the card's dialog is the same question for browsers with scripts.
// shortcut: no Undo (the rows are really gone), so the confirmation is the only guard; a trash can if it is missed.
func (s *server) deleteIssue(w http.ResponseWriter, r *http.Request, me person) {
	id, name, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	if r.Method != http.MethodPost || r.FormValue("confirm") != "1" {
		var pages, tray int
		var mine bool
		if err := s.db.QueryRow(`SELECT pages, owner IS NOT NULL, (SELECT count(*) FROM tray WHERE issue_id = issue.id) FROM issue WHERE id = ?`, id).Scan(&pages, &mine, &tray); err != nil {
			s.error(w, r, err)
			return
		}
		lg, key := pickLang(r), "delete.text.group"
		if mine {
			key = "delete.text.mine"
		}
		s.page(w, r, http.StatusOK, "delete", struct {
			ID   int64
			Text string
		}{id, tr(lg, key, "name", name, "pages", trn(lg, "pages_n", pages), "tray", trn(lg, "choose.tray", tray))})
		return
	}
	tx, err := s.db.Begin()
	if err != nil {
		s.error(w, r, err)
		return
	}
	defer tx.Rollback()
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
			s.error(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		s.error(w, r, err)
		return
	}
	s.live.send(id, "", "gone", struct{}{})
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

type albumCard struct {
	Name, Title, Note string
	Count             int
	On                bool
	Thumbs            []string
}

type pageChoice struct {
	N, Sheets int
	On        bool
}

func (s *server) cardOf(lg string, a album, now time.Time) albumCard {
	c := albumCard{Name: a.Name, Title: a.Title, Count: len(a.Photos), Note: trn(lg, "photo_n", len(a.Photos))}
	if !a.Date.IsZero() {
		c.Note = tr(lg, "new.album_note", "photos", c.Note, "date", dateIn(lg, a.Date, now))
	}
	for _, p := range a.Photos[:min(3, len(a.Photos))] {
		c.Thumbs = append(c.Thumbs, thumbURL(p.Path))
	}
	return c
}

func (s *server) newIssueForm(w http.ResponseWriter, r *http.Request, me person) {
	als, err := s.albums.list()
	if err != nil {
		s.error(w, r, err)
		return
	}
	var n int
	s.db.QueryRow(`SELECT count(*) FROM issue WHERE owner IS NULL`).Scan(&n)
	data := struct {
		Name   string
		Mine   bool
		Pages  []pageChoice
		Albums []albumCard
	}{Name: tr(pickLang(r), "new.default_name", "n", strconv.Itoa(n+1))}
	for _, p := range pageCounts {
		data.Pages = append(data.Pages, pageChoice{N: p, Sheets: p / 4, On: p == 16})
	}
	now, lg := time.Now(), pickLang(r)
	for i, a := range als {
		c := s.cardOf(lg, a, now)
		c.On = i == 0 // the newest album is taken from the start
		data.Albums = append(data.Albums, c)
	}
	s.page(w, r, http.StatusOK, "new", data)
}

// createIssue makes the issue with its spreads and the title on the cover.
func (s *server) createIssue(w http.ResponseWriter, r *http.Request, me person) {
	if err := r.ParseForm(); err != nil {
		s.fail(w, r, http.StatusBadRequest, "err.form")
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if name == "" {
		name = tr(pickLang(r), "new.unnamed")
	}
	if len([]rune(name)) > 120 {
		name = string([]rune(name)[:120])
	}
	pages, _ := strconv.Atoi(r.PostForm.Get("pages"))
	if !slices.Contains(pageCounts, pages) {
		s.fail(w, r, http.StatusBadRequest, "err.pages")
		return
	}
	var owner any                      // NULL: the group's
	if r.PostForm.Get("who") == "me" { // «Solo io»
		owner = me.Sub
	}
	als, err := s.albums.list()
	if err != nil {
		s.error(w, r, err)
		return
	}
	var chosen []string
	for _, a := range r.PostForm["album"] {
		if slices.ContainsFunc(als, func(x album) bool { return x.Name == a }) && !slices.Contains(chosen, a) {
			chosen = append(chosen, a)
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		s.error(w, r, err)
		return
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	res, err := tx.Exec(`INSERT INTO issue (id, name, pages, lang, owner, created_by, created_at, changed_at)
		VALUES ((SELECT coalesce(max(m), 0) + 1 FROM (SELECT max(id) AS m FROM issue UNION ALL SELECT max(id) FROM issue_gone)), ?, ?, ?, ?, ?, ?, ?)`,
		name, pages, pickLang(r), owner, me.Sub, now, now) // the colophon and the PDF names are in the language of who made the issue
	if err != nil {
		s.error(w, r, err)
		return
	}
	id, _ := res.LastInsertId()
	for pos := range pages / 2 {
		if _, err := tx.Exec(`INSERT INTO spread (issue_id, pos) VALUES (?, ?)`, id, pos); err != nil {
			s.error(w, r, err)
			return
		}
	}
	// The texts FotoZine puts itself (SPEC 6), inside the safe margin: the name of the issue as the
	// title on the cover (page 1), the colophon on page n−1, the right page of the last spread
	// but the cover's. Both auto: a model leaves them where they are.
	if _, err := tx.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size, auto)
		VALUES ((SELECT id FROM spread WHERE issue_id = ? AND pos = 0), 'text', 158, 20, 128, 30, ?, 'serif', 30, 1),
		       ((SELECT id FROM spread WHERE issue_id = ? AND pos = ?), 'colophon', 158, 20, 128, 60, '', 'serif', 9, 1)`,
		id, name, id, pages/2-1); err != nil {
		s.error(w, r, err)
		return
	}
	for _, a := range chosen {
		if _, err := tx.Exec(`INSERT INTO issue_album (issue_id, album) VALUES (?, ?)`, id, a); err != nil {
			s.error(w, r, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		s.error(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/numero/%d/foto", id), http.StatusSeeOther)
}

var (
	errNoLogin = errors.New("not logged in")
	errNoIssue = errors.New("no such issue") // also a personal issue of someone else (criterion 2)
)

// mayView is the one question for any page or call about an issue: who asks, and may they see it?
// It answers errNoLogin, errNoIssue, or the error of the database.
func (s *server) mayView(r *http.Request, id int64) (person, error) {
	me, ok := s.who(r)
	if !ok {
		return person{}, errNoLogin
	}
	_, err := s.issueOf(me, id)
	return me, err
}

// issueOf is the name of an issue that me may see.
func (s *server) issueOf(me person, id int64) (name string, err error) {
	err = s.db.QueryRow(`SELECT name FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?)`, id, me.Sub).Scan(&name)
	if errors.Is(err, sql.ErrNoRows) {
		err = errNoIssue
	}
	return name, err
}

// issueFor reads the issue of the address, and answers the browser when it cannot be shown.
func (s *server) issueFor(w http.ResponseWriter, r *http.Request, me person) (id int64, name string, ok bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		err = errNoIssue // not a number, or too big
	} else {
		name, err = s.issueOf(me, id)
	}
	switch {
	case err == nil:
		return id, name, true
	case errors.Is(err, errNoIssue):
		s.fail(w, r, http.StatusNotFound, "err.not_found")
	default:
		s.error(w, r, err)
	}
	return 0, "", false
}

func (s *server) issueAlbums(id int64) ([]string, error) {
	rows, err := s.db.Query(`SELECT album FROM issue_album WHERE issue_id = ? ORDER BY album`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var a string
		if err := rows.Scan(&a); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// usage counts the photos on the tray and how many times each is in the pages.
func (s *server) usage(id int64) (tray map[string]bool, used map[string]int, err error) {
	tray, used = map[string]bool{}, map[string]int{}
	rows, err := s.db.Query(`SELECT file FROM tray WHERE issue_id = ?`, id)
	if err != nil {
		return nil, nil, err
	}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			rows.Close()
			return nil, nil, err
		}
		tray[f] = true
	}
	rows.Close()
	rows, err = s.db.Query(`SELECT o.file, count(*) FROM object o JOIN spread sp ON sp.id = o.spread_id
		WHERE sp.issue_id = ? AND o.kind = 'photo' GROUP BY o.file`, id)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var f string
		var n int
		if err := rows.Scan(&f, &n); err != nil {
			return nil, nil, err
		}
		used[f] = n
	}
	return tray, used, rows.Err()
}

type photoCard struct {
	Path, Name, Author, Date string
	On                       bool
	Used                     int
}

type albumSection struct {
	Title  string
	Photos []photoCard
}

type chip struct {
	Label, Href string
	On          bool
}

// missingPhoto is a photo of the tray that is no longer in the album folder («Foto mancante», SPEC 4).
type missingPhoto struct {
	Path, Name string
	Used       int
}

func (s *server) people() ([]string, error) {
	rows, err := s.db.Query(`SELECT name FROM person ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func chooseURL(id int64, album string) string {
	u := fmt.Sprintf("/numero/%d/foto", id)
	if album != "" {
		u += "?album=" + url.QueryEscape(album)
	}
	return u
}

// choose is «Scegli le foto»: the photos of the issue's albums, by date (38).
func (s *server) choose(w http.ResponseWriter, r *http.Request, me person) {
	id, name, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	names, err := s.issueAlbums(id)
	if err != nil {
		s.error(w, r, err)
		return
	}
	als, err := s.albums.list()
	if err != nil {
		s.error(w, r, err)
		return
	}
	tray, used, err := s.usage(id)
	if err != nil {
		s.error(w, r, err)
		return
	}
	manual, err := loadAuthors(s.db)
	if err != nil {
		s.error(w, r, err)
		return
	}
	people, err := s.people()
	if err != nil {
		s.error(w, r, err)
		return
	}
	only := r.URL.Query().Get("album")
	base := chooseURL(id, "")
	now, lg := time.Now(), pickLang(r)
	data := struct {
		ID       int64
		Me       person
		Name     string
		Tray     int
		Only     string
		Chips    []chip
		Sections []albumSection
		Missing  []missingPhoto
		People   []string
		NoAlbums bool
	}{ID: id, Me: me, Name: name, Tray: len(tray), Only: only, People: people}
	for _, a := range als {
		if !slices.Contains(names, a.Name) {
			continue
		}
		data.Chips = append(data.Chips, chip{Label: fmt.Sprintf("%s, %d", a.Title, len(a.Photos)), Href: chooseURL(id, a.Name), On: only == a.Name})
		if only != "" && only != a.Name {
			continue
		}
		sec := albumSection{Title: a.Title}
		for _, p := range a.Photos {
			author := p.Author
			if author == "" {
				author = manual[p.Path]
			}
			sec.Photos = append(sec.Photos, photoCard{Path: p.Path, Name: path.Base(p.Path), Author: author,
				Date: dateShortIn(lg, p.Taken, now), On: tray[p.Path], Used: used[p.Path]})
		}
		data.Sections = append(data.Sections, sec)
	}
	for _, f := range slices.Sorted(maps.Keys(tray)) {
		if !s.albums.valid(f) {
			data.Missing = append(data.Missing, missingPhoto{Path: f, Name: path.Base(f), Used: used[f]})
		}
	}
	data.NoAlbums = len(names) == 0
	if len(data.Chips) > 1 {
		all := chip{Label: tr(lg, "choose.all"), Href: base, On: only == ""}
		if len(data.Chips) == 2 {
			all.Label = tr(lg, "choose.both")
		}
		data.Chips = append([]chip{all}, data.Chips...)
	} else {
		data.Chips = nil // one album: nothing to filter
	}
	s.page(w, r, http.StatusOK, "choose", data)
}

func wantsJSON(r *http.Request) bool { return r.Header.Get("Accept") == "application/json" }

// toggleTray puts a photo on the tray or takes it off (14, 25). Taking off a
// photo used in the pages takes it off the pages too, after asking (SPEC 4, «Il tavolo»).
// shortcut: no Undo yet; it comes with the desk (build step 3).
func (s *server) toggleTray(w http.ResponseWriter, r *http.Request, me person) {
	id, _, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	file := r.FormValue("file")
	on := r.FormValue("on") == "1"
	var inTray bool
	if err := s.db.QueryRow(`SELECT count(*) > 0 FROM tray WHERE issue_id = ? AND file = ?`, id, file).Scan(&inTray); err != nil {
		s.error(w, r, err)
		return
	}
	if on {
		names, err := s.issueAlbums(id)
		if err != nil {
			s.error(w, r, err)
			return
		}
		if dir, _, _ := strings.Cut(file, "/"); !slices.Contains(names, dir) || !s.albums.valid(file) {
			s.fail(w, r, http.StatusBadRequest, "err.not_in_issue")
			return
		}
	}
	// Taking off a photo that is not on the tray (someone else just did) is not an error: it
	// falls through, deletes nothing and answers with the current count.
	var n int // times the photo is in the pages
	if !on {
		if err := s.db.QueryRow(`SELECT count(*) FROM object o JOIN spread sp ON sp.id = o.spread_id
			WHERE sp.issue_id = ? AND o.kind = 'photo' AND o.file = ?`, id, file).Scan(&n); err != nil {
			s.error(w, r, err)
			return
		}
		if n > 0 && r.FormValue("confirm") != "1" {
			if wantsJSON(r) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusConflict)
				fmt.Fprintf(w, `{"used":%d}`, n)
				return
			}
			s.page(w, r, http.StatusConflict, "ask", struct {
				ID          int64
				Path, Album string
				Used        int
				Back        string
			}{id, file, r.FormValue("album"), n, chooseURL(id, r.FormValue("album"))})
			return
		}
	}
	tx, err := s.db.Begin()
	if err != nil {
		s.error(w, r, err)
		return
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	if on {
		_, err = tx.Exec(`INSERT INTO tray (issue_id, file, added) VALUES (?, ?, ?) ON CONFLICT DO NOTHING`, id, file, now)
	} else if _, err = tx.Exec(`DELETE FROM tray WHERE issue_id = ? AND file = ?`, id, file); err == nil {
		_, err = tx.Exec(`DELETE FROM object WHERE kind = 'photo' AND file = ? AND spread_id IN (SELECT id FROM spread WHERE issue_id = ?)`, file, id)
	}
	if err == nil {
		_, err = tx.Exec(`UPDATE issue SET changed_at = ? WHERE id = ?`, now, id)
	}
	var count int
	if err == nil {
		err = tx.QueryRow(`SELECT count(*) FROM tray WHERE issue_id = ?`, id).Scan(&count)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.error(w, r, err)
		return
	}
	s.live.send(id, "", "reload", struct{}{}) // the tray and maybe the pages changed under the open desks
	if wantsJSON(r) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"tray":%d}`, count)
		return
	}
	http.Redirect(w, r, chooseURL(id, r.FormValue("album")), http.StatusSeeOther)
}

// setAuthor writes who took a photo that says nothing about it, once per file (39).
func (s *server) setAuthor(w http.ResponseWriter, r *http.Request, me person) {
	id, _, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	file := r.FormValue("file")
	names, err := s.issueAlbums(id)
	if err != nil {
		s.error(w, r, err)
		return
	}
	dir, _, _ := strings.Cut(file, "/")
	if !slices.Contains(names, dir) || !s.albums.valid(file) {
		s.fail(w, r, http.StatusBadRequest, "err.not_in_issue")
		return
	}
	// shortcut: a name chosen by hand cannot be changed here; whoever keeps the server edits the author table.
	if key, err := saveAuthor(s.db, s.albums.dir, file, r.FormValue("name")); err != nil {
		s.error(w, r, err)
		return
	} else if key != "" {
		s.fail(w, r, http.StatusBadRequest, key)
		return
	}
	s.live.send(id, "", "reload", struct{}{}) // the colophon names the author
	http.Redirect(w, r, chooseURL(id, r.FormValue("album")), http.StatusSeeOther)
}
