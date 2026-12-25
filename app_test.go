package main

import (
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"html"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"io/fs"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// exifJPEG makes a small JPEG with an Artist and a DateTimeOriginal in its EXIF block.
func exifJPEG(t testing.TB, artist, taken string) []byte {
	img := image.NewRGBA(image.Rect(0, 0, 90, 60))
	for x := range 90 {
		for y := range 60 {
			img.Set(x, y, color.RGBA{uint8(x * 2), uint8(y * 3), 120, 255})
		}
	}
	var buf strings.Builder
	if err := jpeg.Encode(writerFunc(buf.Write), img, nil); err != nil {
		t.Fatal(err)
	}
	jpg := []byte(buf.String())
	if artist == "" && taken == "" {
		return jpg
	}
	be := binary.BigEndian
	var tf []byte
	tf = append(tf, 'M', 'M', 0, 42, 0, 0, 0, 8)
	entries := 0
	if artist != "" {
		entries++
	}
	if taken != "" {
		entries++
	}
	ifd0 := 8 + 2 + 12*entries + 4
	exifAt := ifd0
	dataAt := exifAt + 2 + 12 + 4
	tf = be.AppendUint16(tf, uint16(entries))
	var tail []byte
	if artist != "" {
		tf = be.AppendUint16(tf, 0x013B)
		tf = be.AppendUint16(tf, 2)
		tf = be.AppendUint32(tf, uint32(len(artist)+1))
		tf = be.AppendUint32(tf, uint32(dataAt+len(tail)))
		tail = append(append(tail, artist...), 0)
	}
	if taken != "" {
		tf = be.AppendUint16(tf, 0x8769)
		tf = be.AppendUint16(tf, 4)
		tf = be.AppendUint32(tf, 1)
		tf = be.AppendUint32(tf, uint32(exifAt))
	}
	tf = be.AppendUint32(tf, 0)
	if taken != "" {
		tf = be.AppendUint16(tf, 1)
		tf = be.AppendUint16(tf, 0x9003)
		tf = be.AppendUint16(tf, 2)
		tf = be.AppendUint32(tf, 20)
		tf = be.AppendUint32(tf, uint32(dataAt+len(tail)))
		tf = be.AppendUint32(tf, 0)
		tail = append(append(tail, taken...), 0)
	}
	tf = append(tf, tail...)
	seg := append([]byte("Exif\x00\x00"), tf...)
	app1 := append([]byte{0xFF, 0xE1, byte((len(seg) + 2) >> 8), byte(len(seg) + 2)}, seg...)
	return append(append(append([]byte{}, jpg[:2]...), app1...), jpg[2:]...)
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(b []byte) (int, error) { return f(b) }

// albumFixture is a small album folder like FrameClub's.
func albumFixture(t testing.TB) string {
	dir := t.TempDir()
	put := func(album, name string, data []byte, mod time.Time) {
		if err := os.MkdirAll(filepath.Join(dir, album), 0o755); err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, album, name)
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, mod, mod); err != nil {
			t.Fatal(err)
		}
	}
	mod := time.Date(2026, 11, 20, 12, 0, 0, 0, time.Local)
	a := "2026-11-16 Uscita di notte"
	put(a, "Anna Rossi 12.jpg", exifJPEG(t, "", "2026:11:16 22:00:00"), mod)
	put(a, "13.jpg", exifJPEG(t, "Bea Verdi", "2026:11:16 21:00:00"), mod)
	put(a, "14.jpg", exifJPEG(t, "", ""), mod.Add(24*time.Hour)) // no data: the date of the file
	put(a, "note.txt", []byte("not a photo"), mod)
	put(a, ".nascosto.jpg", exifJPEG(t, "", ""), mod)
	put("2026-12-01 Finestre", "Carlo Neri 3.jpg", exifJPEG(t, "", "2026:12:01 10:00:00"), mod)
	return dir
}

// treeHash lists every file of dir with its SHA-256 (criterion 20).
func treeHash(t testing.TB, dir string) string {
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(b)
		rel, _ := filepath.Rel(dir, p)
		out = append(out, rel+" "+hex.EncodeToString(sum[:]))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join(out, "\n")
}

// clubLogin is a stand-in for the club's login: OpenID Connect with PKCE.
type clubLogin struct {
	*httptest.Server
	challenge map[string]string // code → PKCE challenge
	who       string            // who the login lets in when a browser comes to /authorize (the screenshots)
}

func newClubLogin(t testing.TB) *clubLogin {
	c := &clubLogin{challenge: map[string]string{}, who: "anna"}
	people := map[string]string{"anna": `{"sub":"u-anna","name":"Anna Rossi"}`, "bea": `{"sub":"u-bea","preferred_username":"bea"}`}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `{"issuer":%q,"authorization_endpoint":%q,"token_endpoint":%q,"userinfo_endpoint":%q}`,
			c.URL, c.URL+"/authorize", c.URL+"/token", c.URL+"/userinfo")
	})
	mux.HandleFunc("/authorize", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		c.challenge["code-"+c.who] = q.Get("code_challenge")
		http.Redirect(w, r, q.Get("redirect_uri")+"?code=code-"+c.who+"&state="+url.QueryEscape(q.Get("state")), http.StatusSeeOther)
	})
	mux.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		r.ParseForm()
		id, secret, ok := r.BasicAuth()
		sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
		if !ok || id != "fotozine" || secret != "segreto" || c.challenge[r.PostForm.Get("code")] != base64.RawURLEncoding.EncodeToString(sum[:]) {
			http.Error(w, `{"error":"invalid_grant"}`, http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, `{"access_token":"tok-%s"}`, strings.TrimPrefix(r.PostForm.Get("code"), "code-"))
	})
	mux.HandleFunc("/userinfo", func(w http.ResponseWriter, r *http.Request) {
		who := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer tok-")
		if p, ok := people[who]; ok {
			io.WriteString(w, p)
			return
		}
		http.Error(w, "no", http.StatusUnauthorized)
	})
	c.Server = httptest.NewServer(mux)
	t.Cleanup(c.Close)
	return c
}

type testApp struct {
	*httptest.Server
	srv    *server
	db     *sql.DB
	club   *clubLogin
	albums string
	data   string
}

func newTestApp(t testing.TB) *testApp {
	a := &testApp{club: newClubLogin(t), albums: albumFixture(t), data: t.TempDir()}
	db, err := openDB(filepath.Join(a.data, "fotozine.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	a.db = db
	thumbs := filepath.Join(a.data, "anteprime")
	os.MkdirAll(thumbs, 0o755)
	a.Server = httptest.NewUnstartedServer(nil)
	o := &oidc{Issuer: a.club.URL, ClientID: "fotozine", Secret: "segreto", client: a.club.Client(),
		Redirect: "http://" + a.Listener.Addr().String() + "/accesso/ritorno"}
	if a.srv, err = newServer(db, newAlbums(a.albums, thumbs), o, false); err != nil {
		t.Fatal(err)
	}
	a.Config.Handler = a.srv.routes()
	a.Start()
	t.Cleanup(a.Close)
	return a
}

// browser is a client that keeps cookies and shows redirects instead of following them.
type browser struct {
	t testing.TB
	a *testApp
	c *http.Client
}

func (a *testApp) browser(t testing.TB) *browser {
	jar, _ := cookiejar.New(nil)
	return &browser{t: t, a: a, c: &http.Client{Jar: jar, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

func (b *browser) do(method, path string, form url.Values, header http.Header) (int, string, http.Header) {
	var body io.Reader
	if form != nil {
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequest(method, b.a.URL+path, body)
	if err != nil {
		b.t.Fatal(err)
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	for k, v := range header {
		req.Header[k] = v
	}
	res, err := b.c.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()
	out, _ := io.ReadAll(res.Body)
	return res.StatusCode, string(out), res.Header
}

func (b *browser) get(path string) (int, string) {
	code, body, _ := b.do("GET", path, nil, nil)
	return code, body
}

func (b *browser) post(path string, form url.Values) (int, string, http.Header) {
	return b.do("POST", path, form, nil)
}

// login goes through the whole flow with the club's login as who («anna» or «bea»).
func (b *browser) login(who string) {
	code, _, h := b.do("GET", "/accesso", nil, nil)
	if code != http.StatusSeeOther {
		b.t.Fatalf("/accesso: %d", code)
	}
	loc, _ := url.Parse(h.Get("Location"))
	q := loc.Query()
	if loc.Host != strings.TrimPrefix(b.a.club.URL, "http://") || q.Get("code_challenge_method") != "S256" || q.Get("client_id") != "fotozine" {
		b.t.Fatalf("login sends to %s", loc)
	}
	b.a.club.challenge["code-"+who] = q.Get("code_challenge")
	code, _, h = b.do("GET", "/accesso/ritorno?code=code-"+who+"&state="+url.QueryEscape(q.Get("state")), nil, nil)
	if code != http.StatusSeeOther || h.Get("Location") != "/" {
		b.t.Fatalf("return from the login: %d %s", code, h.Get("Location"))
	}
}

// After the login one is back on the page asked for, and only ever on one of ours.
func TestLoginReturnsToPage(t *testing.T) {
	a := newTestApp(t)
	for torna, want := range map[string]string{
		"/numero/3/scrivania?spread=2&object=7":  "/numero/3/scrivania?spread=2&object=7",
		"/numero/3/foto?album=2026-01-11+Uscita": "/numero/3/foto?album=2026-01-11+Uscita",
		"/nuovo":                                 "/nuovo",
		"":                                       "/",
		"https://evil.example/":                  "/",
		"//evil.example":                         "/",
		"/\\evil.example":                        "/",
		"/nuovo?x=\\\r\nSet-Cookie":              "/",
		"/numero/3/foto/../../x":                 "/",
	} {
		b := a.browser(t)
		_, _, h := b.do("GET", "/accesso?torna="+url.QueryEscape(torna), nil, nil)
		loc, _ := url.Parse(h.Get("Location"))
		a.club.challenge["code-anna"] = loc.Query().Get("code_challenge")
		code, _, h := b.do("GET", "/accesso/ritorno?code=code-anna&state="+url.QueryEscape(loc.Query().Get("state")), nil, nil)
		if code != http.StatusSeeOther || h.Get("Location") != want {
			t.Errorf("torna=%q: %d %q, want %q", torna, code, h.Get("Location"), want)
		}
	}
}

func mustCode(t testing.TB, got, want int, what string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: HTTP %d, want %d", what, got, want)
	}
}

// issueID creates an issue through the form and returns its id.
func (b *browser) newIssue(name, pages, who string, albums ...string) string {
	form := url.Values{"name": {name}, "pages": {pages}, "who": {who}, "album": albums}
	code, _, h := b.post("/nuovo", form)
	mustCode(b.t, code, http.StatusSeeOther, "create issue")
	var id string
	fmt.Sscanf(h.Get("Location"), "/numero/%s", &id)
	return strings.TrimSuffix(id, "/foto")
}

// Criterion 1: without the club's login nothing shows; after it «I tuoi numeri».
func TestLoginGate(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	code, _, h := b.do("GET", "/", nil, nil)
	mustCode(t, code, http.StatusSeeOther, "home without login")
	if h.Get("Location") != "/accesso" {
		t.Fatalf("home sends to %q", h.Get("Location"))
	}
	for _, p := range []string{"/nuovo", "/numero/1/foto"} {
		code, body, h := b.do("GET", p, nil, nil)
		if code != http.StatusSeeOther || h.Get("Location") != "/accesso?torna="+url.QueryEscape(p) || strings.Contains(body, "Nuovo numero") {
			t.Errorf("%s without login: %d %s", p, code, h.Get("Location"))
		}
	}
	if code, _ := b.get("/anteprima?n=400&f=x/y.jpg"); code != http.StatusUnauthorized {
		t.Errorf("preview without login: %d", code)
	}
	if code, _, _ := b.post("/nuovo", url.Values{"name": {"x"}, "pages": {"8"}}); code != http.StatusUnauthorized {
		t.Errorf("POST /nuovo without login: %d", code)
	}
	b.login("anna")
	code, body := b.get("/")
	mustCode(t, code, http.StatusOK, "home after login")
	if !strings.Contains(body, "I tuoi numeri") || !strings.Contains(body, "Del gruppo") || !strings.Contains(body, ">AR<") {
		t.Errorf("home after login:\n%s", body)
	}
	// A wrong state, or a code the provider does not know, gets nobody in.
	c := a.browser(t)
	if code, _, _ := c.do("GET", "/accesso/ritorno?code=code-anna&state=x", nil, nil); code != http.StatusBadRequest {
		t.Errorf("return without having started: %d", code)
	}
	c.do("GET", "/accesso", nil, nil)
	if code, _, _ := c.do("GET", "/accesso/ritorno?code=code-nobody&state=wrong", nil, nil); code != http.StatusBadRequest {
		t.Errorf("wrong state: %d", code)
	}
	if code, _, _ := c.do("GET", "/", nil, nil); code != http.StatusSeeOther {
		t.Errorf("after a failed login the home is open: %d", code)
	}
	// The redirects to the login are never cached: «Indietro» would replay them.
	for _, path := range []string{"/", "/accesso"} {
		if _, _, h := c.do("GET", path, nil, nil); h.Get("Cache-Control") != "no-store" {
			t.Errorf("%s can be cached: %q", path, h.Get("Cache-Control"))
		}
	}
	// A request from another site is refused even with the cookie.
	code, _, _ = b.do("POST", "/nuovo", url.Values{"name": {"x"}, "pages": {"8"}}, http.Header{"Origin": {"https://evil.example"}})
	mustCode(t, code, http.StatusForbidden, "POST from another site")
	// Logging out ends the session. A page taken back from the browser's history asks with HEAD (web/menu.js).
	if code, _, _ := b.do("HEAD", "/", nil, nil); code != http.StatusOK {
		t.Errorf("HEAD while in: %d", code)
	}
	b.post("/esci", nil)
	if code, _, _ := b.do("HEAD", "/", nil, nil); code != http.StatusUnauthorized {
		t.Errorf("HEAD after logout: %d", code)
	}
	if code, _, _ := b.do("GET", "/", nil, nil); code != http.StatusSeeOther {
		t.Errorf("home after logout: %d", code)
	}
}

// Criterion 2: a personal issue is seen only by who made it, not even by its address.
func TestPersonalIssue(t *testing.T) {
	a := newTestApp(t)
	anna, bea := a.browser(t), a.browser(t)
	anna.login("anna")
	bea.login("bea")
	mine := anna.newIssue("Prove di copertina", "8", "me")
	group := anna.newIssue("Numero 1", "16", "group")
	_, body := anna.get("/")
	if !strings.Contains(body, "Prove di copertina") || !strings.Contains(body, "Solo tuoi") {
		t.Errorf("Anna does not see her personal issue:\n%s", body)
	}
	_, body = bea.get("/")
	if strings.Contains(body, "Prove di copertina") || strings.Contains(body, "Solo tuoi") || !strings.Contains(body, "Numero 1") {
		t.Errorf("Bea sees what she should not or misses the group's issue:\n%s", body)
	}
	for _, p := range []string{"/numero/" + mine + "/foto", "/numero/99/foto", "/numero/x/foto"} {
		if code, body := bea.get(p); code != http.StatusNotFound || !strings.Contains(body, "Numero non trovato") {
			t.Errorf("%s as Bea: %d", p, code)
		}
	}
	if code, _, _ := bea.post("/numero/"+mine+"/tavolo", url.Values{"file": {"2026-11-16 Uscita di notte/13.jpg"}, "on": {"1"}}); code != http.StatusNotFound {
		t.Errorf("Bea changes Anna's tray: %d", code)
	}
	if code, _ := bea.get("/numero/" + group + "/foto"); code != http.StatusOK {
		t.Errorf("Bea cannot open the group's issue: %d", code)
	}
}

// Criterion 3: pages only 8, 12, 16, 20 or 24; 16 pages make 8 spreads with the title on the cover.
func TestNewIssue(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	code, body := b.get("/nuovo")
	mustCode(t, code, http.StatusOK, "new issue form")
	for _, want := range []string{`value="8"`, `value="12"`, `value="16" checked`, `value="20"`, `value="24"`, "Uscita di notte", "Finestre", "2 fogli A4", "6 fogli A4", "3 foto"} {
		if !strings.Contains(body, want) {
			t.Errorf("form misses %q", want)
		}
	}
	if strings.Contains(body, `value="4"`) || strings.Contains(body, `value="28"`) || strings.Contains(body, "2026-11-16 Uscita") && strings.Contains(body, "<b>2026-11-16") {
		t.Error("form offers odd page counts or shows the date of the folder as the title")
	}
	for _, p := range []string{"4", "10", "15", "28", "abc", ""} {
		if code, _, _ := b.post("/nuovo", url.Values{"name": {"x"}, "pages": {p}}); code != http.StatusBadRequest {
			t.Errorf("pages %q accepted: %d", p, code)
		}
	}
	var n int
	a.db.QueryRow(`SELECT count(*) FROM issue`).Scan(&n)
	if n != 0 {
		t.Fatalf("%d issues after refusals", n)
	}
	id := b.newIssue("  Di notte  ", "16", "group", "2026-11-16 Uscita di notte", "non esiste", "2026-11-16 Uscita di notte")
	var name string
	var pages, spreads, texts int
	var owner sql.NullString
	a.db.QueryRow(`SELECT name, pages, owner FROM issue WHERE id = ?`, id).Scan(&name, &pages, &owner)
	a.db.QueryRow(`SELECT count(*) FROM spread WHERE issue_id = ?`, id).Scan(&spreads)
	a.db.QueryRow(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.issue_id = ? AND s.pos = 0 AND o.kind = 'text' AND o.auto = 1 AND o.body = ?`, id, "Di notte").Scan(&texts)
	if name != "Di notte" || pages != 16 || spreads != 8 || texts != 1 || owner.Valid {
		t.Errorf("issue: %q, %d pages, %d spreads, %d cover titles, owner %v", name, pages, spreads, texts, owner)
	}
	// The colophon is born on page 15 (n−1): the right page of spread 7, inside the margin, FotoZine's.
	var colophons int
	a.db.QueryRow(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.issue_id = ? AND s.pos = 7
		AND o.kind = 'colophon' AND o.auto = 1 AND o.x >= 158`, id).Scan(&colophons)
	if colophons != 1 {
		t.Errorf("%d colophons on page 15", colophons)
	}
	var albums []string
	rows, _ := a.db.Query(`SELECT album FROM issue_album WHERE issue_id = ?`, id)
	for rows.Next() {
		var s string
		rows.Scan(&s)
		albums = append(albums, s)
	}
	rows.Close()
	if len(albums) != 1 || albums[0] != "2026-11-16 Uscita di notte" {
		t.Errorf("albums %v", albums)
	}
	// The issue loads for the export.
	is, err := loadIssue(a.db, 1)
	if err != nil || len(is.Spreads) != 8 || len(is.Spreads[0]) != 1 {
		t.Errorf("loadIssue: %v %v", err, is)
	}
	// A personal issue has its owner; the cover shows in the list.
	b.newIssue("Mio", "8", "me")
	var mine int
	a.db.QueryRow(`SELECT count(*) FROM issue WHERE owner = 'u-anna'`).Scan(&mine)
	if mine != 1 {
		t.Errorf("personal issues of Anna: %d", mine)
	}
}

// Criterion 4: a click puts a photo on the tray, another takes it off; «usata 2 volte».
func TestTray(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	alb := "2026-11-16 Uscita di notte"
	id := b.newIssue("Di notte", "8", "group", alb)
	file := alb + "/13.jpg"
	json := http.Header{"Accept": {"application/json"}}
	toggle := func(on string, extra ...string) (int, string) {
		form := url.Values{"file": {file}, "on": {on}}
		for i := 0; i+1 < len(extra); i += 2 {
			form.Set(extra[i], extra[i+1])
		}
		code, body, _ := b.do("POST", "/numero/"+id+"/tavolo", form, json)
		return code, body
	}
	if code, body := toggle("1"); code != 200 || body != `{"tray":1}` {
		t.Fatalf("on: %d %s", code, body)
	}
	if code, body := toggle("1"); code != 200 || body != `{"tray":1}` {
		t.Fatalf("on twice: %d %s", code, body)
	}
	_, page := b.get("/numero/" + id + "/foto")
	if !strings.Contains(page, `class="tw on"`) || !strings.Contains(page, `id="tavolo" data-n="1"`) {
		t.Errorf("the photo is not on the tray in the page")
	}
	// A photo of an album that is not in the issue, or a path out of the folder, is refused.
	for _, f := range []string{"2026-12-01 Finestre/Carlo Neri 3.jpg", "../x.jpg", alb + "/../../etc/passwd", alb + "/note.txt", alb + "/non-c-e.jpg", "13.jpg"} {
		if code, _, _ := b.do("POST", "/numero/"+id+"/tavolo", url.Values{"file": {f}, "on": {"1"}}, json); code != http.StatusBadRequest {
			t.Errorf("tray accepted %q: %d", f, code)
		}
	}
	// Two pages with the photo: «usata 2 volte»; taking it off asks first and then takes it off the pages too.
	for _, pos := range []int{1, 2} {
		if _, err := a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 10, 10, 70, 50, ? FROM spread WHERE issue_id = ? AND pos = ?`, file, id, pos); err != nil {
			t.Fatal(err)
		}
	}
	if _, page = b.get("/numero/" + id + "/foto"); !strings.Contains(page, "usata 2 volte") {
		t.Errorf("no «usata 2 volte» in the page")
	}
	code, body := toggle("0")
	if code != http.StatusConflict || body != `{"used":2}` {
		t.Fatalf("off without confirming: %d %s", code, body)
	}
	if code, _, _ := b.post("/numero/"+id+"/tavolo", url.Values{"file": {file}, "on": {"0"}}); code != http.StatusConflict {
		t.Errorf("off without script and without confirming: %d", code)
	}
	var objs, tray int
	a.db.QueryRow(`SELECT count(*) FROM object WHERE kind = 'photo'`).Scan(&objs)
	a.db.QueryRow(`SELECT count(*) FROM tray`).Scan(&tray)
	if objs != 2 || tray != 1 {
		t.Fatalf("refused removal changed data: %d objects, %d on the tray", objs, tray)
	}
	if code, body := toggle("0", "confirm", "1"); code != 200 || body != `{"tray":0}` {
		t.Fatalf("off confirmed: %d %s", code, body)
	}
	a.db.QueryRow(`SELECT count(*) FROM object WHERE kind = 'photo'`).Scan(&objs)
	if objs != 0 {
		t.Errorf("%d photos stay on the pages", objs)
	}
	// Someone else took it off a moment ago: not an error, the page just catches up.
	if code, body := toggle("0"); code != 200 || body != `{"tray":0}` {
		t.Errorf("taking off a photo that is already off: %d %s", code, body)
	}
	// Without the script a click is a form: it comes back to the page.
	code, _, h := b.post("/numero/"+id+"/tavolo", url.Values{"file": {file}, "on": {"1"}, "album": {alb}})
	if code != http.StatusSeeOther || h.Get("Location") != "/numero/"+id+"/foto?album="+url.QueryEscape(alb) {
		t.Errorf("form click: %d %s", code, h.Get("Location"))
	}
}

// Criterion 21 (the tray's part): a file renamed in the folder shows as «Foto mancante» and can leave the tray.
func TestMissingPhoto(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	alb := "2026-11-16 Uscita di notte"
	id := b.newIssue("Di notte", "8", "group", alb)
	b.do("POST", "/numero/"+id+"/tavolo", url.Values{"file": {alb + "/13.jpg"}, "on": {"1"}}, nil)
	if _, page := b.get("/numero/" + id + "/foto"); strings.Contains(page, "Foto mancante") {
		t.Fatal("a photo that is there is missing")
	}
	if err := os.Rename(filepath.Join(a.albums, alb, "13.jpg"), filepath.Join(a.albums, alb, "13 nuova.jpg")); err != nil {
		t.Fatal(err)
	}
	code, page := b.get("/numero/" + id + "/foto")
	mustCode(t, code, http.StatusOK, "page with a missing photo")
	if !strings.Contains(page, "Foto mancante: 13.jpg") || !strings.Contains(page, `id="tavolo" data-n="1"`) {
		t.Errorf("the missing photo is not shown:\n%s", page)
	}
	if code, _, _ := b.post("/numero/"+id+"/tavolo", url.Values{"file": {alb + "/13.jpg"}, "on": {"0"}, "confirm": {"1"}}); code != http.StatusSeeOther {
		t.Errorf("taking a missing photo off the tray: %d", code)
	}
	if _, page = b.get("/numero/" + id + "/foto"); strings.Contains(page, "Foto mancante") {
		t.Errorf("still missing after taking it off")
	}
}

// Decisions 38 and 39: photos by date of shooting (else of the file); author from the file name, the photo, or by hand.
func TestOrderAndAuthor(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	alb := "2026-11-16 Uscita di notte"
	id := b.newIssue("Di notte", "8", "group", alb)
	_, page := b.get("/numero/" + id + "/foto")
	at := func(s string) int { return strings.Index(page, s) }
	if !(at("13.jpg") > 0 && at("13.jpg") < at("Anna Rossi 12.jpg") && at("Anna Rossi 12.jpg") < at("14.jpg")) {
		t.Errorf("order is not by date: 13 %d, 12 %d, 14 %d", at("13.jpg"), at("Anna Rossi 12.jpg"), at("14.jpg"))
	}
	if strings.Contains(page, "note.txt") || strings.Contains(page, "nascosto") {
		t.Error("files that are not photos are shown")
	}
	if !strings.Contains(page, `<b title="Anna Rossi">Anna Rossi</b>`) || !strings.Contains(page, `<b title="Bea Verdi">Bea Verdi</b>`) {
		t.Errorf("authors from the name and from the photo are not shown")
	}
	if strings.Count(page, "Senza autore") != 1 || !strings.Contains(page, `data-author="`+alb+`/14.jpg"`) {
		t.Errorf("only 14.jpg should be without author")
	}
	if !strings.Contains(page, "16 nov") || !strings.Contains(page, "21 nov") {
		t.Errorf("dates are not shown")
	}
	// By hand, once per file; it counts in every issue. One that already has an author cannot be changed.
	set := func(id, file, name string) int {
		code, _, _ := b.post("/numero/"+id+"/autore", url.Values{"file": {file}, "name": {name}})
		return code
	}
	if code := set(id, alb+"/14.jpg", "  Dario   Gialli "); code != http.StatusSeeOther {
		t.Fatalf("author by hand: %d", code)
	}
	other := b.newIssue("Altro", "8", "group", alb)
	if _, page = b.get("/numero/" + other + "/foto"); !strings.Contains(page, `<b title="Dario Gialli">Dario Gialli</b>`) || strings.Contains(page, "Senza autore") {
		t.Errorf("the author by hand is not in the other issue")
	}
	for _, bad := range [][2]string{{alb + "/13.jpg", "Un altro"}, {alb + "/14.jpg", "Mallory"}, {alb + "/14.jpg", ""}, {alb + "/14.jpg", strings.Repeat("x", 81)}, {"../x.jpg", "Eve"}, {"2026-12-01 Finestre/Carlo Neri 3.jpg", "Eve"}} {
		if code := set(id, bad[0], bad[1]); code != http.StatusBadRequest {
			t.Errorf("author %q for %q accepted: %d", bad[1], bad[0], code)
		}
	}
	if _, page = b.get("/numero/" + id + "/foto"); !strings.Contains(page, "Dario Gialli") || strings.Contains(page, "Mallory") {
		t.Errorf("a name chosen by hand was overwritten")
	}
}

// Criterion 20: using the issue never writes in the album folder.
func TestAlbumsStayUntouched(t *testing.T) {
	a := newTestApp(t)
	before := treeHash(t, a.albums)
	b := a.browser(t)
	b.login("bea")
	alb := "2026-11-16 Uscita di notte"
	id := b.newIssue("Di notte", "8", "group", alb, "2026-12-01 Finestre")
	b.get("/nuovo")
	for _, f := range []string{"13.jpg", "14.jpg", "Anna Rossi 12.jpg"} {
		b.do("POST", "/numero/"+id+"/tavolo", url.Values{"file": {alb + "/" + f}, "on": {"1"}}, nil)
	}
	b.post("/numero/"+id+"/autore", url.Values{"file": {alb + "/14.jpg"}, "name": {"Dario"}})
	_, page := b.get("/numero/" + id + "/foto")
	var thumbs int
	for _, part := range strings.Split(page, `src="`)[1:] {
		src, _, _ := strings.Cut(part, `"`)
		if strings.HasPrefix(src, "/anteprima") {
			code, body := b.get(html.UnescapeString(src))
			mustCode(t, code, http.StatusOK, src)
			if _, err := jpeg.DecodeConfig(strings.NewReader(body)); err != nil {
				t.Errorf("%s is not a JPEG: %v", src, err)
			}
			thumbs++
		}
	}
	if thumbs < 4 {
		t.Errorf("%d thumbnails in the page", thumbs)
	}
	b.get("/")
	if after := treeHash(t, a.albums); after != before {
		t.Errorf("the album folder changed:\nbefore\n%s\nafter\n%s", before, after)
	}
	if n, _ := os.ReadDir(filepath.Join(a.data, "anteprime")); len(n) == 0 {
		t.Error("no thumbnails were kept in the data folder")
	}
	// Thumbnails of paths outside the albums are refused.
	for _, f := range []string{"../x.jpg", alb + "/../../x.jpg", "x.jpg", alb + "/note.txt", "/etc/passwd"} {
		if code, _ := b.get("/anteprima?n=400&f=" + url.QueryEscape(f)); code == http.StatusOK {
			t.Errorf("thumbnail of %q: %d", f, code)
		}
	}
}

func TestAlbumLinksStayOut(t *testing.T) {
	a := newTestApp(t)
	outside := t.TempDir()
	os.WriteFile(filepath.Join(outside, "x.jpg"), exifJPEG(t, "", ""), 0o644)
	if err := os.Symlink(outside, filepath.Join(a.albums, "link")); err != nil {
		t.Skip("no symlinks")
	}
	if err := os.Symlink(filepath.Join(outside, "x.jpg"), filepath.Join(a.albums, "2026-12-01 Finestre", "l.jpg")); err != nil {
		t.Skip("no symlinks")
	}
	al := newAlbums(a.albums, t.TempDir())
	list, err := al.list()
	if err != nil || len(list) != 2 {
		t.Fatalf("albums: %v %v", len(list), err)
	}
	if len(list[0].Photos)+len(list[1].Photos) != 4 { // 3 + 1: neither link is read
		t.Errorf("photos %d", len(list[0].Photos)+len(list[1].Photos))
	}
	if al.valid("link/x.jpg") || al.valid("2026-12-01 Finestre/l.jpg") {
		t.Error("a link leads outside the album folder")
	}
}

func TestAuthorFromName(t *testing.T) {
	for name, want := range map[string]string{
		"Anna Rossi 12.jpg": "Anna Rossi", "Anna 7.JPG": "Anna", "12.jpg": "", "IMG_1234.jpg": "", "Anna Rossi.jpg": "",
		"2026-11-16 Uscita/Maria De Luca 130.tif": "Maria De Luca",
	} {
		if got := authorFromName(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
	for folder, want := range map[string]string{"2026-11-16 Uscita in Garfagnana": "Uscita in Garfagnana", "Mare": "Mare", "2026-11-16 ": "2026-11-16 ", "2026-11-16": "2026-11-16"} {
		if got := albumTitle(folder); got != want {
			t.Errorf("%q: %q, want %q", folder, got, want)
		}
	}
	if got := (person{Name: "Anna Maria Rossi"}).Initials(); got != "AM" {
		t.Errorf("initials %q", got)
	}
}

// Criterion 22 (the screens of this step): English with an English browser, Italian from the menu, and back.
func TestEnglish(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	en := http.Header{"Accept-Language": {"en-GB,en;q=0.9,it;q=0.8"}}
	get := func(path string, h http.Header) string {
		code, body, _ := b.do("GET", path, nil, h)
		if code != http.StatusOK && code != http.StatusNotFound {
			t.Fatalf("%s: %d", path, code)
		}
		return body
	}
	alb := "2026-11-16 Uscita di notte"
	id := b.newIssue("Di notte", "8", "group", alb)
	file := alb + "/13.jpg"
	b.do("POST", "/numero/"+id+"/tavolo", url.Values{"file": {file}, "on": {"1"}}, nil)
	a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 10, 10, 70, 50, ? FROM spread WHERE issue_id = ? AND pos IN (1, 2)`, file, id)
	for path, want := range map[string][]string{
		"/":                       {"Your issues", "New issue", "The group&#39;s", "8 pages", `’s menu"`, `src="/web/menu.js"`, `<html lang="en" class="compatta">`},
		"/nuovo":                  {"Create the issue", "2 A4 sheets", "Just me", "Click to take it", "Photos from these albums"},
		"/numero/" + id + "/foto": {"Choose the photos for this issue", "1 photo on the table", "used 2 times", "No author", "Who took this photo?", "Take it off the pages too"},
		"/numero/99/foto":         {"Issue not found."},
		"/uscito":                 {"You have left FotoZine"},
	} {
		body := get(path, en)
		for _, w := range want {
			if !strings.Contains(body, w) {
				t.Errorf("%s in English misses %q", path, w)
			}
		}
		for _, it := range []string{"I tuoi numeri", "Nuovo numero", "Esci", "Scegli le foto"} {
			if strings.Contains(body, it) {
				t.Errorf("%s in English still says %q", path, it)
			}
		}
	}
	// A browser without a preference, or in a language FotoZine does not speak, gets Italian.
	for _, h := range []http.Header{nil, {"Accept-Language": {"de-DE,de;q=0.9"}}} {
		if body := get("/", h); !strings.Contains(body, "I tuoi numeri") || !strings.Contains(body, `<html lang="it" class="compatta">`) {
			t.Errorf("default language is not Italian: %v", h)
		}
	}
	// The menu: English for the English browser's reader who asks for Italian, and back.
	code, _, h := b.do("POST", "/lingua", url.Values{"lang": {"it"}}, http.Header{"Referer": {a.URL + "/nuovo"}})
	if code != http.StatusSeeOther || h.Get("Location") != "/nuovo" {
		t.Fatalf("menu: %d %s", code, h.Get("Location"))
	}
	if body := get("/", en); !strings.Contains(body, "I tuoi numeri") {
		t.Errorf("after choosing Italian the page is not Italian")
	}
	b.do("POST", "/lingua", url.Values{"lang": {"en"}}, nil)
	if body := get("/", nil); !strings.Contains(body, "Your issues") {
		t.Errorf("after choosing English the page is not English")
	}
	// Anything else is ignored; a referer from another site is not followed.
	b.do("POST", "/lingua", url.Values{"lang": {"xx"}}, nil)
	if code, _, h = b.do("POST", "/lingua", url.Values{"lang": {"it"}}, http.Header{"Referer": {"https://evil.example/x"}}); h.Get("Location") != "/" {
		t.Errorf("menu follows another site: %d %s", code, h.Get("Location"))
	}
	// The photo page's dates and the issue's dates come in the language too.
	now := time.Date(2026, 12, 14, 12, 0, 0, 0, time.Local)
	for lang, want := range map[string]string{"it": "11 gennaio", "en": "January 11"} {
		if got := dateIn(lang, time.Date(2026, 1, 11, 9, 0, 0, 0, time.Local), now); got != want {
			t.Errorf("%s date: %q", lang, got)
		}
	}
	if got := dateIn("en", time.Date(2025, 8, 3, 9, 0, 0, 0, time.Local), now); got != "August 3, 2025" {
		t.Errorf("date with year: %q", got)
	}
	if got := dateShortIn("it", time.Date(2025, 8, 3, 9, 0, 0, 0, time.Local), now); got != "3 ago 2025" {
		t.Errorf("short date with year: %q", got)
	}
	if got := changedIn("en", now.AddDate(0, 0, -1).Unix(), now); got != "changed yesterday" {
		t.Errorf("changed: %q", got)
	}
}

// The two language files say the same, with the same placeholders, and every key the code uses is there.
func TestLanguages(t *testing.T) {
	read := func(l string) map[string]string {
		var m map[string]string
		b, err := os.ReadFile("web/i18n/" + l + ".json")
		if err == nil {
			err = json.Unmarshal(b, &m)
		}
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	it, en := read("it"), read("en")
	holes := regexp.MustCompile(`\{(\w+)\}`)
	names := func(s string) string {
		var out []string
		for _, m := range holes.FindAllStringSubmatch(s, -1) {
			out = append(out, m[1])
		}
		slices.Sort(out)
		return strings.Join(out, ",")
	}
	for k, v := range it {
		if e, ok := en[k]; !ok {
			t.Errorf("en.json misses %q", k)
		} else if names(v) != names(e) {
			t.Errorf("%q: placeholders %q in Italian, %q in English", k, names(v), names(e))
		}
		if strings.TrimSpace(v) == "" || strings.TrimSpace(en[k]) == "" {
			t.Errorf("%q is empty", k)
		}
	}
	for k := range en {
		if _, ok := it[k]; !ok {
			t.Errorf("it.json misses %q", k)
		}
	}
	// Keys used: in the pages, in the Go files, in the scripts. «x.one» and «x.other» come with «tn x».
	uses := []struct {
		glob string
		re   *regexp.Regexp
		n    bool
	}{
		{"web/*.html", regexp.MustCompile(`(?:^|[^\w])t "([\w.]+)"`), false},
		{"web/*.html", regexp.MustCompile(`tn "([\w.]+)"`), true},
		{"*.go", regexp.MustCompile(`\btr\([\w().]+, "([\w.]+)"`), false},
		{"*.go", regexp.MustCompile(`\btrn\([\w().]+, "([\w.]+)"`), true},
		{"*.go", regexp.MustCompile(`s\.fail\(w, r, [\w.]+, "([\w.]+)"\)`), false},
		{"web/*.js", regexp.MustCompile(`fz\.t\('([\w.]+)'`), false},
		{"web/*.js", regexp.MustCompile(`(?:^|[^\w.])t\('([\w.]*\w)'`), false}, // the t() of desk.js and esporta.js; 'key.' + x is not checked
		{"web/*.js", regexp.MustCompile(`fz\.n\('([\w.]+)'`), true},
	}
	var found int
	for _, u := range uses {
		files, _ := filepath.Glob(u.glob)
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			b, _ := os.ReadFile(f)
			code := regexp.MustCompile(`(?m)^\s*//.*$`).ReplaceAllString(string(b), "") // comments explain with made-up keys
			for _, m := range u.re.FindAllStringSubmatch(code, -1) {
				found++
				for _, k := range map[bool][]string{false: {m[1]}, true: {m[1] + ".one", m[1] + ".other"}}[u.n] {
					if _, ok := it[k]; !ok {
						t.Errorf("%s uses %q, which is in no language file", f, k)
					}
				}
			}
		}
	}
	if found < 60 {
		t.Errorf("only %d keys found in the code: the search is broken", found)
	}
}

// «Elimina» on the card of an issue: the group's by any member, a personal one only by its maker.
// The issue goes to the Cestino, where nobody can open it and whoever could delete it can put it
// back; after 30 days all its rows go, the photos and the PDFs stay (decision 53).
func TestDeleteIssue(t *testing.T) {
	a := newTestApp(t)
	a.srv.fanzine = t.TempDir()
	anna, bea := a.browser(t), a.browser(t)
	anna.login("anna")
	bea.login("bea")
	alb := "2026-11-16 Uscita di notte"
	// rows counts what belongs to an issue, table by table.
	rows := func(id string) []int {
		var out []int
		for _, q := range []string{
			`SELECT count(*) FROM issue WHERE id = ?`, `SELECT count(*) FROM issue_album WHERE issue_id = ?`,
			`SELECT count(*) FROM tray WHERE issue_id = ?`, `SELECT count(*) FROM spread WHERE issue_id = ?`,
			`SELECT count(*) FROM object WHERE spread_id IN (SELECT id FROM spread WHERE issue_id = ?)`,
			`SELECT count(*) FROM desk_rev WHERE issue_id = ?`, `SELECT count(*) FROM export_file WHERE issue_id = ?`,
		} {
			var n int
			if err := a.db.QueryRow(q, id).Scan(&n); err != nil {
				t.Fatal(err)
			}
			out = append(out, n)
		}
		return out
	}
	fill := func(id string) {
		anna.post("/numero/"+id+"/tavolo", url.Values{"file": {alb + "/13.jpg"}, "on": {"1"}})
		for _, q := range []string{
			`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 10, 10, 70, 50, '` + alb + `/13.jpg' FROM spread WHERE issue_id = ? AND pos = 1`,
			`INSERT INTO desk_rev (issue_id, rev) VALUES (?, 3)`,
			`INSERT INTO export_file (issue_id, name, kind) VALUES (?, 'Numero.pdf', 'home')`,
		} {
			if _, err := a.db.Exec(q, id); err != nil {
				t.Fatal(err)
			}
		}
	}
	group := anna.newIssue("Numero 1", "16", "group", alb)
	other := anna.newIssue("Resta", "8", "group", alb)
	mine := anna.newIssue("Prove di copertina", "8", "me", alb)
	for _, id := range []string{group, other, mine} {
		fill(id)
	}
	pdf := filepath.Join(a.srv.fanzine, "Numero.pdf")
	os.WriteFile(pdf, []byte("%PDF"), 0o644)
	albums, otherRows := treeHash(t, a.albums), rows(other)
	if got := rows(group); slices.Contains(got, 0) {
		t.Fatalf("the fixture is not full: %v", got)
	}

	// The card offers it, as a button that sends by itself.
	if _, list := anna.get("/"); !strings.Contains(list, `action="/numero/`+group+`/elimina"`) || strings.Contains(list, "Cestino") {
		t.Errorf("no «Elimina» on the card, or an empty Cestino shown:\n%s", list)
	}
	// Following a link does not delete.
	if code, _ := anna.get("/numero/" + group + "/elimina"); code == http.StatusSeeOther {
		t.Error("a GET deletes")
	}
	// Not logged in, or somebody else's personal issue: nothing happens.
	if code, _, _ := a.browser(t).post("/numero/"+group+"/elimina", url.Values{}); code != http.StatusUnauthorized {
		t.Errorf("without login: %d", code)
	}
	for _, p := range []string{"/numero/" + mine + "/elimina", "/numero/" + mine + "/ripristina", "/numero/999/elimina", "/numero/x/elimina"} {
		if code, body, _ := bea.post(p, url.Values{}); code != http.StatusNotFound || !strings.Contains(body, "Numero non trovato") {
			t.Errorf("Bea posts %s: %d", p, code)
		}
	}

	// Bea deletes the group's issue Anna made: the notice offers «Annulla», the rows stay.
	full := rows(group)
	code, _, h := bea.post("/numero/"+group+"/elimina", url.Values{})
	if code != http.StatusSeeOther || h.Get("Location") != "/?eliminato="+group {
		t.Fatalf("delete: %d %s", code, h.Get("Location"))
	}
	_, list := bea.get(h.Get("Location"))
	if !strings.Contains(list, "«Numero 1» è nel Cestino") || !strings.Contains(list, `action="/numero/`+group+`/ripristina"`) || !strings.Contains(list, "sparisce tra 30 giorni") {
		t.Errorf("the list after the delete:\n%s", list)
	}
	if strings.Contains(list, `href="/numero/`+group+`/foto"`) {
		t.Error("the deleted issue still has its card")
	}
	if got := rows(group); !slices.Equal(got, full) {
		t.Errorf("rows of an issue in the Cestino: %v, were %v", got, full)
	}
	// Nobody opens it, by any door.
	closed := []string{"/api/numero/" + group, "/numero/" + group + "/foto", "/numero/" + group + "/impostazioni", "/numero/" + group + "/esporta", "/api/numero/" + group + "/esporta/file/Numero.pdf"}
	for _, p := range closed {
		if code, _ := anna.get(p); code != http.StatusNotFound {
			t.Errorf("%s of an issue in the Cestino: %d", p, code)
		}
	}
	// A second click is not an error, and does not start the 30 days again.
	a.db.Exec(`UPDATE issue_trash SET at = at - 86400`)
	if code, _, _ := anna.post("/numero/"+group+"/elimina", url.Values{}); code != http.StatusSeeOther {
		t.Errorf("deleting twice: %d", code)
	}
	if _, list := anna.get("/"); !strings.Contains(list, "sparisce tra 29 giorni") || strings.Contains(list, `id="avviso"`) {
		t.Errorf("after a day:\n%s", list)
	}
	// «Annulla»: everything is back, also a second time.
	for range 2 {
		if code, _, h := anna.post("/numero/"+group+"/ripristina", url.Values{}); code != http.StatusSeeOther || h.Get("Location") != "/" {
			t.Errorf("restore: %d", code)
		}
	}
	if code, _ := anna.get("/api/numero/" + group); code != http.StatusOK || !slices.Equal(rows(group), full) {
		t.Errorf("after «Annulla»: %d %v", code, rows(group))
	}

	// A personal issue in the Cestino is seen only by who made it.
	anna.post("/numero/"+mine+"/elimina", url.Values{})
	if _, list := bea.get("/?eliminato=" + mine); strings.Contains(list, "Prove di copertina") {
		t.Error("Bea sees Anna's personal issue in the Cestino")
	}
	if code, _, _ := bea.post("/numero/"+mine+"/ripristina", url.Values{}); code != http.StatusNotFound {
		t.Errorf("Bea restores Anna's personal issue: %d", code)
	}

	// An export that waited its turn while the issue was deleted writes nothing.
	asked := 0
	mux := http.NewServeMux()
	(&exportService{DB: a.db, Album: a.albums, Fanzine: t.TempDir(), Authorize: func(*http.Request, int64) error {
		if asked++; asked > 1 {
			return errNoIssue
		}
		return nil
	}}).Routes(mux)
	req := httptest.NewRequest("POST", "/api/numero/"+other+"/esporta", strings.NewReader(`{"kind":"home"}`))
	req.Header.Set("Content-Type", "application/json")
	res := httptest.NewRecorder()
	if mux.ServeHTTP(res, req); res.Code != http.StatusNotFound {
		t.Errorf("export of an issue deleted while waiting: %d %s", res.Code, res.Body)
	}

	// A minute before the 30 days it is still there.
	anna.post("/numero/"+group+"/elimina", url.Values{})
	a.db.Exec(`UPDATE issue_trash SET at = at - ?`, 30*24*3600-60)
	if _, list := anna.get("/"); !strings.Contains(list, "Numero 1") || !strings.Contains(list, "sparisce tra 1 giorno") || !slices.Equal(rows(group), full) {
		t.Errorf("just before the 30 days:\n%s", list)
	}
	a.db.Exec(`UPDATE issue_trash SET at = at + ?`, 30*24*3600-60)

	// After 30 days they go, when the list is opened: a failure halfway leaves the issue whole.
	a.db.Exec(`UPDATE issue_trash SET at = at - ?`, 30*24*3600)
	if _, err := a.db.Exec(`CREATE TRIGGER stop BEFORE DELETE ON issue BEGIN SELECT RAISE(ABORT, 'stop'); END`); err != nil {
		t.Fatal(err)
	}
	if code, list := anna.get("/"); code != http.StatusOK || !strings.Contains(list, "Numero 1") || !slices.Equal(rows(group), full) {
		t.Errorf("a purge that fails halfway: %d, rows %v", code, rows(group))
	}
	if _, err := a.db.Exec(`DROP TRIGGER stop`); err != nil {
		t.Fatal(err)
	}
	if _, list := anna.get("/"); strings.Contains(list, "Numero 1") || strings.Contains(list, "Prove di copertina") || !strings.Contains(list, "Resta") {
		t.Errorf("the list after 30 days:\n%s", list)
	}
	for _, id := range []string{group, mine} {
		if got := rows(id); !slices.Equal(got, make([]int, len(got))) {
			t.Errorf("rows left of issue %s: %v", id, got)
		}
	}
	if got := rows(other); !slices.Equal(got, otherRows) {
		t.Errorf("another issue changed: %v, was %v", got, otherRows)
	}
	if treeHash(t, a.albums) != albums {
		t.Error("the album folder changed")
	}
	if _, err := os.Stat(pdf); err != nil {
		t.Errorf("the exported PDF is gone: %v", err)
	}
	if code, _, _ := anna.post("/numero/"+group+"/ripristina", url.Values{}); code != http.StatusNotFound {
		t.Errorf("restoring what is gone: %d", code)
	}
	// «mine» was the newest: a new issue does not take its id, so a page left open on it keeps getting «not found».
	if again := anna.newIssue("Nuovo", "8", "group", alb); again == mine || again == group {
		t.Errorf("the new issue took the id %s of a deleted one", again)
	}
}

// After an update the browser must not keep the old scripts: every file is asked again, and 304 when it is the same.
func TestWebFilesAskedAgain(t *testing.T) {
	b := newTestApp(t).browser(t)
	code, _, h := b.do("GET", "/web/desk.js", nil, nil)
	if code != http.StatusOK || h.Get("Cache-Control") != "no-cache" || h.Get("ETag") == "" {
		t.Fatalf("%d %v", code, h)
	}
	if code, _, _ = b.do("GET", "/web/desk.js", nil, http.Header{"If-None-Match": {h.Get("ETag")}}); code != http.StatusNotModified {
		t.Fatalf("same file: %d", code)
	}
	if code, _, _ = b.do("GET", "/web/desk.js", nil, http.Header{"If-None-Match": {`"old"`}}); code != http.StatusOK {
		t.Fatalf("changed file: %d", code)
	}
}
