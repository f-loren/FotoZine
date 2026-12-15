package main

import (
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/jpeg"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// A real photo sits just outside the album folder: only valid() keeps it out (criterion 20, SPEC 3).
func TestOnlyAlbumPhotosAreServed(t *testing.T) {
	a := newTestApp(t)
	alb := "2026-11-16 Uscita di notte"
	os.WriteFile(filepath.Join(filepath.Dir(a.albums), "segreta.jpg"), exifJPEG(t, "", ""), 0o644)
	os.WriteFile(filepath.Join(a.albums, "loose.jpg"), exifJPEG(t, "", ""), 0o644) // a file, not in an album
	os.MkdirAll(filepath.Join(a.albums, alb, "sotto"), 0o755)
	os.WriteFile(filepath.Join(a.albums, alb, "sotto", "x.jpg"), exifJPEG(t, "", ""), 0o644)
	os.MkdirAll(filepath.Join(a.albums, ".privato"), 0o755)
	os.WriteFile(filepath.Join(a.albums, ".privato", "x.jpg"), exifJPEG(t, "", ""), 0o644)
	b := a.browser(t)
	b.login("anna")
	id := b.newIssue("Di notte", "8", "group", alb)
	for _, f := range []string{"../segreta.jpg", alb + "/../../segreta.jpg", "loose.jpg", alb + "/sotto/x.jpg", ".privato/x.jpg", alb + "/.nascosto.jpg"} {
		if a.srv.albums.valid(f) {
			t.Errorf("valid(%q)", f)
		}
		// The previews serve any photo inside the album folder (the desk's rule, resolve in desk.go); never one outside, hidden or behind a link.
		if code, _ := b.get("/anteprima?n=400&f=" + url.QueryEscape(f)); code == http.StatusOK && (strings.Contains(f, "..") || strings.Contains(f, "/.") || strings.HasPrefix(f, ".")) {
			t.Errorf("thumbnail of %q: %d", f, code)
		}
		if code, _, _ := b.do("POST", "/numero/"+id+"/tavolo", url.Values{"file": {f}, "on": {"1"}}, nil); code != http.StatusBadRequest {
			t.Errorf("tray accepted %q: %d", f, code)
		}
	}
	if !a.srv.albums.valid(alb + "/13.jpg") {
		t.Error("a real photo is refused")
	}
}

// The same photo in two issues: taking it off one leaves the other alone.
func TestSharedPhotoStaysInOtherIssue(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	alb := "2026-11-16 Uscita di notte"
	file := alb + "/13.jpg"
	one, two := b.newIssue("Uno", "8", "group", alb), b.newIssue("Due", "8", "group", alb)
	for _, id := range []string{one, two} {
		b.post("/numero/"+id+"/tavolo", url.Values{"file": {file}, "on": {"1"}})
		if _, err := a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 10, 10, 70, 50, ? FROM spread WHERE issue_id = ? AND pos = 1`, file, id); err != nil {
			t.Fatal(err)
		}
	}
	json := http.Header{"Accept": {"application/json"}}
	if code, body, _ := b.do("POST", "/numero/"+one+"/tavolo", url.Values{"file": {file}, "on": {"0"}}, json); code != http.StatusConflict || body != `{"used":1}` {
		t.Fatalf("the count must be this issue's only: %d %s", code, body)
	}
	if code, _, _ := b.do("POST", "/numero/"+one+"/tavolo", url.Values{"file": {file}, "on": {"0"}, "confirm": {"1"}}, json); code != 200 {
		t.Fatalf("off: %d", code)
	}
	var tray, objs int
	a.db.QueryRow(`SELECT count(*) FROM tray WHERE issue_id = ?`, two).Scan(&tray)
	a.db.QueryRow(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.issue_id = ? AND o.kind = 'photo'`, two).Scan(&objs)
	if tray != 1 || objs != 1 {
		t.Errorf("the other issue lost its photo: tray %d, on the pages %d", tray, objs)
	}
}

// Logging out and expiry end the session on the server, not only in the browser.
func TestSessionEnds(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	var token, stored string
	u, _ := url.Parse(a.URL)
	for _, c := range b.c.Jar.Cookies(u) {
		if c.Name == cookieSession {
			token = c.Value
		}
	}
	if err := a.db.QueryRow(`SELECT token FROM session`).Scan(&stored); err != nil || token == "" {
		t.Fatal(err, token)
	}
	// The database keeps only a fingerprint: its value is no cookie.
	if stored == token {
		t.Error("the session cookie is stored as it is")
	}
	if code, _, _ := a.browser(t).do("GET", "/", nil, http.Header{"Cookie": {cookieSession + "=" + stored}}); code == 200 {
		t.Error("the value in the database opens a session")
	}
	withToken := func() int {
		code, _, _ := a.browser(t).do("GET", "/", nil, http.Header{"Cookie": {cookieSession + "=" + token}})
		return code
	}
	if withToken() != 200 {
		t.Fatal("the session does not work")
	}
	a.db.Exec(`UPDATE session SET expires = ?`, time.Now().Add(-time.Minute).Unix())
	if withToken() == 200 {
		t.Error("an expired session still works")
	}
	a.db.Exec(`UPDATE session SET expires = ?`, time.Now().Add(time.Hour).Unix())
	if withToken() != 200 {
		t.Fatal("the session does not work again")
	}
	b.post("/esci", url.Values{})
	if withToken() == 200 {
		t.Error("a stolen cookie still works after the logout")
	}
}

// The cookie flags: no script can read the session, and with an https address it is Secure.
func TestSessionCookieFlags(t *testing.T) {
	a := newTestApp(t)
	for _, secure := range []bool{false, true} {
		a.srv.secure = secure
		b := a.browser(t)
		_, _, h := b.do("GET", "/accesso", nil, nil)
		var login string
		for _, c := range h.Values("Set-Cookie") {
			if strings.HasPrefix(c, cookieLogin+"=") {
				login = c
			}
		}
		if !strings.Contains(login, "HttpOnly") || !strings.Contains(login, "SameSite=Lax") || strings.Contains(login, "Secure") == !secure {
			t.Errorf("login cookie (secure=%v): %s", secure, login)
		}
	}
}

// A return from the club's login that finds the server freshly started (no discovery yet) must not crash.
func TestLoginReturnAfterRestart(t *testing.T) {
	a := newTestApp(t)
	code, _, _ := a.browser(t).do("GET", "/accesso/ritorno?state=x&code=y", nil, http.Header{"Cookie": {cookieLogin + "=x.v"}})
	if code != http.StatusBadGateway { // the club refuses the made-up code; the point is an answer, not a dropped connection
		t.Errorf("return without a prior login: %d", code)
	}
}

// pngDeclaring is a few bytes of PNG that claim w×h pixels.
func pngDeclaring(w, h uint32) []byte {
	chunk := func(kind string, data []byte) []byte {
		out := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
		out = append(out, kind...)
		out = append(out, data...)
		return binary.BigEndian.AppendUint32(out, crc32.ChecksumIEEE(append([]byte(kind), data...)))
	}
	ihdr := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, w), h)
	ihdr = append(ihdr, 8, 6, 0, 0, 0)
	return append(append([]byte("\x89PNG\r\n\x1a\n"), chunk("IHDR", ihdr)...), chunk("IEND", nil)...)
}

// A file that declares a monstrous size is left out instead of being decoded for a thumbnail.
func TestHugePhotoIsSkipped(t *testing.T) {
	a := newTestApp(t)
	alb := "2026-11-16 Uscita di notte"
	os.WriteFile(filepath.Join(a.albums, alb, "Bomba 1.png"), pngDeclaring(30000, 30000), 0o644)
	if a.srv.albums.valid(alb + "/Bomba 1.png") {
		t.Fatal("a 900 MP file is accepted")
	}
	list, err := a.srv.albums.list()
	if err != nil {
		t.Fatal(err)
	}
	for _, al := range list {
		for _, p := range al.Photos {
			if strings.Contains(p.Path, "Bomba") {
				t.Error("the huge file is listed")
			}
		}
	}
}

// jpegTurned is a JPEG w×h whose only EXIF tag is Orientation.
func jpegTurned(t *testing.T, w, h, orientation int) []byte {
	var buf strings.Builder
	if err := jpeg.Encode(writerFunc(func(b []byte) (int, error) { return buf.Write(b) }), image.NewGray(image.Rect(0, 0, w, h)), nil); err != nil {
		t.Fatal(err)
	}
	jpg := []byte(buf.String())
	be := binary.BigEndian
	tf := []byte("MM\x00\x2a\x00\x00\x00\x08")
	tf = be.AppendUint16(tf, 1)
	tf = be.AppendUint16(tf, 0x0112)
	tf = be.AppendUint16(tf, 3)
	tf = be.AppendUint32(tf, 1)
	tf = be.AppendUint16(tf, uint16(orientation))
	tf = append(tf, 0, 0)
	tf = be.AppendUint32(tf, 0)
	seg := append([]byte("Exif\x00\x00"), tf...)
	app1 := append([]byte{0xFF, 0xE1, byte((len(seg) + 2) >> 8), byte(len(seg) + 2)}, seg...)
	return append(append(append([]byte{}, jpg[:2]...), app1...), jpg[2:]...)
}

func TestOrientationSwapsSize(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "alb"), 0o755)
	for name, o := range map[string]int{"dritta.jpg": 1, "sei.jpg": 6, "otto.jpg": 8} {
		os.WriteFile(filepath.Join(dir, "alb", name), jpegTurned(t, 40, 20, o), 0o644)
	}
	al := newAlbums(dir, t.TempDir())
	for name, want := range map[string][2]int{"dritta.jpg": {40, 20}, "sei.jpg": {20, 40}, "otto.jpg": {20, 40}} {
		p, ok := al.photo("alb/" + name)
		if !ok || p.W != want[0] || p.H != want[1] {
			t.Errorf("%s: %dx%d, want %v", name, p.W, p.H, want)
		}
	}
}

// SPEC 4: the album date is its oldest shot date; a screenshot without one does not pull it back.
func TestAlbumDate(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "2026-11-16 Uscita"), 0o755)
	old := time.Date(2019, 3, 1, 12, 0, 0, 0, time.Local)
	shot := filepath.Join(dir, "2026-11-16 Uscita", "schermata.png")
	os.WriteFile(shot, exifJPEG(t, "", ""), 0o644)
	os.Chtimes(shot, old, old)
	os.WriteFile(filepath.Join(dir, "2026-11-16 Uscita", "1.jpg"), exifJPEG(t, "", "2026:11:16 21:00:00"), 0o644)
	os.MkdirAll(filepath.Join(dir, "2026-12-01 Solo schermate"), 0o755)
	os.WriteFile(filepath.Join(dir, "2026-12-01 Solo schermate", "a.jpg"), exifJPEG(t, "", ""), 0o644)
	os.Chtimes(filepath.Join(dir, "2026-12-01 Solo schermate", "a.jpg"), old, old)
	list, err := newAlbums(dir, t.TempDir()).list()
	if err != nil || len(list) != 2 {
		t.Fatalf("%v %v", len(list), err)
	}
	if got := list[1].Date.Format("2006-01-02"); list[1].Name != "2026-11-16 Uscita" || got != "2026-11-16" {
		t.Errorf("album with a shot date: %s %s", list[1].Name, got)
	}
	if got := list[0].Date.Format("2006-01-02"); list[0].Name != "2026-12-01 Solo schermate" || got != "2026-12-01" {
		t.Errorf("album with no shot date: %s %s", list[0].Name, got)
	}
}

// FrameClub's album.json (its docs/FOTOZINE.md): author before the file name and
// the Artist tag, photos by hearts; a photo it does not list keeps the old ways.
func TestAlbumJSON(t *testing.T) {
	dir := t.TempDir()
	alb := filepath.Join(dir, "2026-12-01 Tema")
	os.MkdirAll(alb, 0o755)
	os.WriteFile(filepath.Join(alb, "1.jpg"), exifJPEG(t, "Exif Uno", "2026:12:01 10:00:00"), 0o644)
	os.WriteFile(filepath.Join(alb, "2.jpg"), exifJPEG(t, "", "2026:12:01 11:00:00"), 0o644)
	os.WriteFile(filepath.Join(alb, "3.jpg"), exifJPEG(t, "Exif Tre", "2026:12:01 09:00:00"), 0o644)
	list := `{"foto": [{"id": 1, "file": "1.jpg", "autore": "Anna Rossi", "cuori": 1},
		{"id": 2, "file": "2.jpg", "autore": " Marco Bianchi ", "cuori": 4}]}`
	os.WriteFile(filepath.Join(alb, "album.json"), []byte(list), 0o644)

	a := newAlbums(dir, t.TempDir())
	got, err := a.list()
	if err != nil || len(got) != 1 {
		t.Fatalf("%v %v", got, err)
	}
	var order, authors []string
	for _, p := range got[0].Photos {
		order, authors = append(order, path.Base(p.Path)), append(authors, p.Author)
	}
	if want := "2.jpg 1.jpg 3.jpg"; strings.Join(order, " ") != want {
		t.Errorf("order %v, want %s", order, want)
	}
	if want := "Marco Bianchi|Anna Rossi|Exif Tre"; strings.Join(authors, "|") != want {
		t.Errorf("authors %v, want %s", authors, want)
	}
	if n := authorOf(dir, "2026-12-01 Tema/1.jpg", nil); n != "Anna Rossi" {
		t.Errorf("authorOf = %q", n)
	}

	// FrameClub rewrites the file after an author is corrected: the change is seen.
	// Same length as before and renamed in, as FrameClub does: a cache by size and time alone would miss it.
	fixed := strings.Replace(list, "Anna Rossi", "Anna Russo", 1)
	tmp := filepath.Join(alb, ".album.json.tmp")
	os.WriteFile(tmp, []byte(fixed), 0o644)
	old, _ := os.Stat(filepath.Join(alb, "album.json"))
	os.Chtimes(tmp, old.ModTime(), old.ModTime())
	if err := os.Rename(tmp, filepath.Join(alb, "album.json")); err != nil {
		t.Fatal(err)
	}
	if n := authorOf(dir, "2026-12-01 Tema/1.jpg", nil); n != "Anna Russo" {
		t.Errorf("after the rewrite authorOf = %q", n)
	}
	// A broken list is no list: the Artist tag speaks again.
	os.WriteFile(filepath.Join(alb, "album.json"), []byte(`{"foto": [`), 0o644)
	if n := authorOf(dir, "2026-12-01 Tema/1.jpg", nil); n != "Exif Uno" {
		t.Errorf("with a broken list authorOf = %q", n)
	}
}
