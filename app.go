package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"net/url"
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
	secure bool // https: cookies only over TLS
	tmpl   *template.Template
}

var icons = map[string]string{
	"back": `<path d="M15 18l-6-6 6-6"/>`, "plus": `<path d="M12 5v14M5 12h14"/>`,
	"lock":  `<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>`,
	"check": `<path d="M5 12.5l4.5 4.5L19 7.5"/>`, "arrow": `<path d="M5 12h14M13 6l6 6-6 6"/>`,
	"group": `<circle cx="9" cy="8" r="3"/><path d="M3 19a6 6 0 0 1 12 0"/><circle cx="17" cy="9" r="2.5"/><path d="M16 14a5 5 0 0 1 5 5"/>`,
	"img":   `<rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="9" cy="10" r="1.5"/><path d="M21 16l-5-5-8 8"/>`,
}

var monthsIT = []string{"gennaio", "febbraio", "marzo", "aprile", "maggio", "giugno", "luglio", "agosto", "settembre", "ottobre", "novembre", "dicembre"}

// dateIT writes «11 gennaio 2026», without the year when it is this year.
func dateIT(t time.Time, now time.Time) string {
	s := fmt.Sprintf("%d %s", t.Day(), monthsIT[t.Month()-1])
	if t.Year() != now.Year() {
		s += fmt.Sprintf(" %d", t.Year())
	}
	return s
}

func changedIT(unix int64, now time.Time) string {
	t := time.Unix(unix, 0)
	y1, m1, d1 := t.Date()
	y2, m2, d2 := now.Date()
	switch {
	case unix == 0:
		return ""
	case y1 == y2 && m1 == m2 && d1 == d2:
		return "cambiato oggi"
	case now.AddDate(0, 0, -1).Format(time.DateOnly) == t.Format(time.DateOnly):
		return "cambiato ieri"
	}
	return "cambiato il " + dateIT(t, now)
}

func thumbURL(p string) string { return "/miniatura?f=" + url.QueryEscape(p) }

func newServer(db *sql.DB, al *albums, o *oidc, secure bool) (*server, error) {
	s := &server{db: db, albums: al, oidc: o, secure: secure}
	var err error
	s.tmpl, err = template.New("").Funcs(template.FuncMap{
		"icon": func(name string) template.HTML {
			return template.HTML(`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">` + icons[name] + `</svg>`)
		},
		"thumb": thumbURL,
		"plural": func(n int, one, many string) string {
			if n == 1 {
				return "1 " + one
			}
			return strconv.Itoa(n) + " " + many
		},
	}).ParseFS(webFiles, "web/app.html")
	return s, err
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /web/", http.FileServerFS(webFiles))
	mux.HandleFunc("GET /accesso", s.login)
	mux.HandleFunc("GET /accesso/ritorno", s.loginReturn)
	mux.HandleFunc("GET /uscito", func(w http.ResponseWriter, r *http.Request) { s.page(w, http.StatusOK, "out", nil) })
	mux.HandleFunc("POST /esci", s.logout)
	mux.HandleFunc("GET /{$}", s.member(s.issues))
	mux.HandleFunc("GET /nuovo", s.member(s.newIssueForm))
	mux.HandleFunc("POST /nuovo", s.member(s.createIssue))
	mux.HandleFunc("GET /numero/{id}/foto", s.member(s.choose))
	mux.HandleFunc("POST /numero/{id}/tavolo", s.member(s.toggleTray))
	mux.HandleFunc("GET /miniatura", s.member(s.thumbnail))
	return http.NewCrossOriginProtection().Handler(headers(mux))
}

// headers: only our own files run in the page.
func headers(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self'; frame-ancestors 'none'; form-action 'self' https:")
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
			if r.Method == http.MethodGet && r.URL.Path == "/" {
				http.Redirect(w, r, "/accesso", http.StatusSeeOther)
			} else {
				s.fail(w, http.StatusUnauthorized, "Devi entrare con il login del club.")
			}
			return
		}
		h(w, r, p)
	}
}

func (s *server) page(w http.ResponseWriter, code int, name string, data any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	if err := s.tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("template %s: %v", name, err)
	}
}

func (s *server) fail(w http.ResponseWriter, code int, msg string) {
	s.page(w, code, "fail", msg)
}

func (s *server) error(w http.ResponseWriter, err error) {
	log.Printf("error: %v", err)
	s.fail(w, http.StatusInternalServerError, "Qualcosa non ha funzionato. Riprova; se succede ancora, avvisa chi tiene il server.")
}

type issueCard struct {
	ID         int64
	Name, Note string
	Cover      string // thumbnail of the cover photo, "" when there is none
}

// issues is «I tuoi numeri»: the group's, then one's own (20, 22).
func (s *server) issues(w http.ResponseWriter, r *http.Request, me person) {
	rows, err := s.db.Query(`SELECT i.id, i.name, i.pages, i.owner IS NOT NULL, i.changed_at,
		  (SELECT o.file FROM object o JOIN spread sp ON sp.id = o.spread_id
		   WHERE sp.issue_id = i.id AND sp.pos = 0 AND o.kind = 'photo' AND o.x + o.w / 2 > 148
		   ORDER BY o.z DESC, o.id DESC LIMIT 1)
		FROM issue i WHERE i.owner IS NULL OR i.owner = ? ORDER BY i.changed_at DESC, i.id DESC`, me.Sub)
	if err != nil {
		s.error(w, err)
		return
	}
	defer rows.Close()
	var data struct {
		Me          person
		Group, Mine []issueCard
	}
	data.Me = me
	now := time.Now()
	for rows.Next() {
		var c issueCard
		var pages int
		var mine bool
		var changed int64
		var cover sql.NullString
		if err := rows.Scan(&c.ID, &c.Name, &pages, &mine, &changed, &cover); err != nil {
			s.error(w, err)
			return
		}
		c.Note = strconv.Itoa(pages) + " pagine"
		if ch := changedIT(changed, now); ch != "" {
			c.Note += ", " + ch
		}
		if cover.Valid && s.albums.valid(cover.String) {
			c.Cover = thumbURL(cover.String)
		}
		if mine {
			data.Mine = append(data.Mine, c)
		} else {
			data.Group = append(data.Group, c)
		}
	}
	if err := rows.Err(); err != nil {
		s.error(w, err)
		return
	}
	s.page(w, http.StatusOK, "issues", data)
}

type albumCard struct {
	Name, Note string
	Count      int
	Thumbs     []string
}

func (s *server) newIssueForm(w http.ResponseWriter, r *http.Request, me person) {
	als, err := s.albums.list()
	if err != nil {
		s.error(w, err)
		return
	}
	var n int
	s.db.QueryRow(`SELECT count(*) FROM issue WHERE owner IS NULL`).Scan(&n)
	data := struct {
		Name   string
		Albums []albumCard
	}{Name: fmt.Sprintf("Numero %d", n+1)}
	now := time.Now()
	for _, a := range als {
		c := albumCard{Name: a.Name, Count: len(a.Photos), Note: fmt.Sprintf("%d foto, %s", len(a.Photos), dateIT(a.Date, now))}
		if len(a.Photos) == 1 {
			c.Note = "1 foto, " + dateIT(a.Date, now)
		}
		for _, p := range a.Photos[:min(3, len(a.Photos))] {
			c.Thumbs = append(c.Thumbs, thumbURL(p.Path))
		}
		data.Albums = append(data.Albums, c)
	}
	s.page(w, http.StatusOK, "new", data)
}

// createIssue makes the issue with its spreads and the title on the cover.
func (s *server) createIssue(w http.ResponseWriter, r *http.Request, me person) {
	if err := r.ParseForm(); err != nil {
		s.fail(w, http.StatusBadRequest, "Il modulo non è arrivato intero. Riprova.")
		return
	}
	name := strings.TrimSpace(r.PostForm.Get("name"))
	if name == "" {
		name = "Numero senza nome"
	}
	if len([]rune(name)) > 120 {
		name = string([]rune(name)[:120])
	}
	pages, _ := strconv.Atoi(r.PostForm.Get("pages"))
	if !slices.Contains([]int{8, 12, 16, 20, 24}, pages) {
		s.fail(w, http.StatusBadRequest, "Le pagine vanno da 8 a 24, a gruppi di 4.")
		return
	}
	var owner any // NULL: the group's
	if r.PostForm.Get("who") == "me" {
		owner = me.Sub
	}
	als, err := s.albums.list()
	if err != nil {
		s.error(w, err)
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
		s.error(w, err)
		return
	}
	defer tx.Rollback()
	now := time.Now().Unix()
	res, err := tx.Exec(`INSERT INTO issue (name, pages, owner, created_by, created_at, changed_at) VALUES (?, ?, ?, ?, ?, ?)`,
		name, pages, owner, me.Sub, now, now)
	if err != nil {
		s.error(w, err)
		return
	}
	id, _ := res.LastInsertId()
	for pos := range pages / 2 {
		if _, err := tx.Exec(`INSERT INTO spread (issue_id, pos) VALUES (?, ?)`, id, pos); err != nil {
			s.error(w, err)
			return
		}
	}
	// The name of the issue as the title on the cover (SPEC 6), inside the safe margin of page 1.
	if _, err := tx.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size)
		VALUES ((SELECT id FROM spread WHERE issue_id = ? AND pos = 0), 'text', 158, 20, 128, 30, ?, 'serif', 30)`, id, name); err != nil {
		s.error(w, err)
		return
	}
	for _, a := range chosen {
		if _, err := tx.Exec(`INSERT INTO issue_album (issue_id, album) VALUES (?, ?)`, id, a); err != nil {
			s.error(w, err)
			return
		}
	}
	if err := tx.Commit(); err != nil {
		s.error(w, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/numero/%d/foto", id), http.StatusSeeOther)
}

// issueFor returns the issue if me can see it; a personal issue of someone
// else answers as if it did not exist (criterion 2).
func (s *server) issueFor(w http.ResponseWriter, r *http.Request, me person) (id int64, name string, ok bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err == nil {
		err = s.db.QueryRow(`SELECT name FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?)`, id, me.Sub).Scan(&name)
	}
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || errors.Is(err, strconv.ErrSyntax) || errors.Is(err, strconv.ErrRange) {
			s.fail(w, http.StatusNotFound, "Numero non trovato.")
		} else {
			s.error(w, err)
		}
		return 0, "", false
	}
	return id, name, true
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
	Path string
	On   bool
	Used int
}

type albumSection struct {
	Name   string
	Photos []photoCard
}

type chip struct {
	Label, Href string
	On          bool
}

// choose is «Scegli le foto»: the photos of the issue's albums, by date (38).
func (s *server) choose(w http.ResponseWriter, r *http.Request, me person) {
	id, name, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	names, err := s.issueAlbums(id)
	if err != nil {
		s.error(w, err)
		return
	}
	als, err := s.albums.list()
	if err != nil {
		s.error(w, err)
		return
	}
	tray, used, err := s.usage(id)
	if err != nil {
		s.error(w, err)
		return
	}
	only := r.URL.Query().Get("album")
	base := fmt.Sprintf("/numero/%d/foto", id)
	data := struct {
		ID       int64
		Name     string
		Tray     int
		Chips    []chip
		Sections []albumSection
		NoAlbums bool
	}{ID: id, Name: name, Tray: len(tray)}
	for _, a := range als {
		if !slices.Contains(names, a.Name) {
			continue
		}
		data.Chips = append(data.Chips, chip{Label: fmt.Sprintf("%s, %d", a.Name, len(a.Photos)), Href: base + "?album=" + url.QueryEscape(a.Name), On: only == a.Name})
		if only != "" && only != a.Name {
			continue
		}
		sec := albumSection{Name: a.Name}
		for _, p := range a.Photos {
			sec.Photos = append(sec.Photos, photoCard{Path: p.Path, On: tray[p.Path], Used: used[p.Path]})
		}
		data.Sections = append(data.Sections, sec)
	}
	data.NoAlbums = len(data.Chips) == 0
	if len(data.Chips) > 1 {
		all := chip{Label: "Tutti gli album", Href: base, On: only == ""}
		if len(data.Chips) == 2 {
			all.Label = "Tutti e due gli album"
		}
		data.Chips = append([]chip{all}, data.Chips...)
	} else {
		data.Chips = nil // one album: nothing to filter
	}
	s.page(w, http.StatusOK, "choose", data)
}

// toggleTray puts a photo on the tray or takes it off (14, 25). Taking off a
// photo used in the pages takes it off the pages too (SPEC 4, «Il tavolo»).
// shortcut: no Undo yet; it comes with the desk (build step 3), the page asks first.
func (s *server) toggleTray(w http.ResponseWriter, r *http.Request, me person) {
	id, _, ok := s.issueFor(w, r, me)
	if !ok {
		return
	}
	file := r.FormValue("file")
	names, err := s.issueAlbums(id)
	if err != nil {
		s.error(w, err)
		return
	}
	if dir, _, _ := strings.Cut(file, "/"); !slices.Contains(names, dir) || !s.albums.valid(file) {
		s.fail(w, http.StatusBadRequest, "Questa foto non è negli album del numero.")
		return
	}
	on := r.FormValue("on") == "1"
	tx, err := s.db.Begin()
	if err != nil {
		s.error(w, err)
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
	var n int
	if err == nil {
		err = tx.QueryRow(`SELECT count(*) FROM tray WHERE issue_id = ?`, id).Scan(&n)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		s.error(w, err)
		return
	}
	if r.Header.Get("Accept") == "application/json" {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"tray":%d}`, n)
		return
	}
	back := fmt.Sprintf("/numero/%d/foto", id)
	if a := r.FormValue("album"); a != "" {
		back += "?album=" + url.QueryEscape(a)
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

func (s *server) thumbnail(w http.ResponseWriter, r *http.Request, me person) {
	f := r.URL.Query().Get("f")
	if !s.albums.valid(f) {
		http.NotFound(w, r)
		return
	}
	p, err := s.albums.thumbnail(f)
	if err != nil {
		log.Printf("thumbnail %s: %v", f, err)
		http.Error(w, "anteprima non riuscita", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "private, max-age=86400")
	w.Header().Set("Content-Type", "image/jpeg")
	http.ServeFile(w, r, p)
}
