package main

import (
	"bytes"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type deskEnv struct {
	t     *testing.T
	db    *sql.DB
	album string
	data  string
	srv   *httptest.Server
}

type J = map[string]any

// newDesk makes an issue of 16 pages (id 1), the three test photos in the album
// and a desk server; the person is the X-Who header, "Tu" by default.
func newDesk(t *testing.T, seedFile string) *deskEnv {
	e := &deskEnv{t: t, album: t.TempDir(), data: t.TempDir()}
	writePhotos(t, e.album, false)
	dbPath := filepath.Join(t.TempDir(), "d.db")
	if seedFile != "" {
		seed(t, dbPath, seedFile)
	}
	var err error
	if e.db, err = openDB(dbPath); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { e.db.Close() })
	if seedFile == "" {
		e.sql(`INSERT INTO issue (id, name, pages) VALUES (1, 'Prova', 16)`)
	}
	mux := http.NewServeMux()
	mux.Handle("GET /web/", http.FileServerFS(webFiles))
	(&deskAPI{db: e.db, albums: newAlbums(e.album, e.data), who: func(r *http.Request) (string, string, bool) {
		if n := r.Header.Get("X-Who"); n != "" {
			return n, n, n != "nessuno"
		}
		return "tu", "Tu", true
	}}).register(mux)
	e.srv = httptest.NewServer(headers(mux, "")) // the headers of the real server: the page must work under its security policy
	t.Cleanup(e.srv.Close)
	return e
}

func (e *deskEnv) sql(q string, args ...any) {
	e.t.Helper()
	if _, err := e.db.Exec(q, args...); err != nil {
		e.t.Fatal(err)
	}
}

func (e *deskEnv) n(q string, args ...any) (n int) {
	e.t.Helper()
	if err := e.db.QueryRow(q, args...).Scan(&n); err != nil {
		e.t.Fatal(err)
	}
	return
}

func (e *deskEnv) do(method, path, who string, body any) (int, J) {
	e.t.Helper()
	var rd bytes.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = *bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, e.srv.URL+path, &rd)
	req.Header.Set("X-Who", who)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	defer res.Body.Close()
	var out J
	json.NewDecoder(res.Body).Decode(&out)
	return res.StatusCode, out
}

func (e *deskEnv) gesto(who string, ops ...J) (int, J) {
	e.t.Helper()
	return e.do("POST", "/api/numero/1/gesto", who, J{"ops": ops})
}

func (e *deskEnv) ok(who string, ops ...J) J {
	e.t.Helper()
	code, r := e.gesto(who, ops...)
	if code != 200 {
		e.t.Fatalf("gesto: %d %v", code, r)
	}
	return r
}

func (e *deskEnv) tray(files ...string) {
	for i, f := range files {
		e.sql(`INSERT INTO tray (issue_id, file, added) VALUES (1, ?, ?)`, f, i)
	}
}

func photo(file string, spread int, x, y, w, h float64) J {
	return J{"spread": spread, "kind": "photo", "file": file, "fx": .5, "fy": .5, "x": x, "y": y, "w": w, "h": h}
}

func text(spread int, body string, size float64) J {
	return J{"spread": spread, "kind": "text", "body": body, "font": "serif", "size": size, "x": 20, "y": 20, "w": 100, "h": 20}
}

func after(r J, i int) J { return r["changes"].([]any)[i].(J)["after"].(J) }
func before(r J, i int) J {
	b, _ := r["changes"].([]any)[i].(J)["before"].(J)
	return b
}
func put(o J, extra ...J) J {
	op := J{"op": "put", "obj": o}
	for _, e := range extra {
		for k, v := range e {
			op[k] = v
		}
	}
	return op
}

func TestDeskGestures(t *testing.T) {
	e := newDesk(t, "")
	r := e.ok("Tu", put(photo("verticale.jpg", 2, 10, 10, 50, 70)), put(text(2, "Ciao", 11)))
	a, b := after(r, 0), after(r, 1)
	if before(r, 0) != nil || a["version"] != 1.0 || a["by"] != "Tu" || a["auto"] != false || a["z"] != 0.0 || b["z"] != 1.0 {
		t.Fatalf("create: %v", r)
	}
	if a["pw"] != 2000.0 || a["ph"] != 3000.0 || a["missing"] != false || b["body"] != "Ciao" || b["file"] != nil || b["fx"] != nil {
		t.Fatalf("fields: %v %v", a, b)
	}
	if r["rev"] != 1.0 {
		t.Fatal("rev", r["rev"])
	}

	// Move it as Anna: before and after, version up, by changes.
	id := a["id"].(float64)
	r = e.ok("Anna", put(J{"id": id, "x": 30.5, "y": 12, "z": 5}, J{"ifVersion": 1}))
	if before(r, 0)["x"] != 10.0 || after(r, 0)["x"] != 30.5 || after(r, 0)["version"] != 2.0 || after(r, 0)["by"] != "Anna" || after(r, 0)["w"] != 50.0 || r["rev"] != 2.0 {
		t.Fatalf("move: %v", r)
	}

	// Delete, then put it back (Annulla): same id, version + 1.
	gone := after(r, 0)
	r = e.ok("Tu", J{"op": "del", "id": id, "ifVersion": 2})
	if after2 := r["changes"].([]any)[0].(J)["after"]; after2 != nil || e.n(`SELECT count(*) FROM object WHERE id = ?`, id) != 0 {
		t.Fatal("not deleted", r)
	}
	r = e.ok("Tu", put(gone, J{"restore": true}))
	if after(r, 0)["id"] != id || after(r, 0)["version"] != 3.0 || after(r, 0)["x"] != 30.5 || after(r, 0)["z"] != 5.0 {
		t.Fatalf("restore: %v", r)
	}

	// "Finita" does not touch the objects.
	r = e.ok("Tu", J{"op": "finished", "spread": 4, "value": true})
	if fin := r["finished"].([]any); len(fin) != 1 || fin[0].(J)["spread"] != 4.0 || len(r["changes"].([]any)) != 0 {
		t.Fatal(r)
	}
	if e.n(`SELECT finished FROM spread WHERE pos = 4`) != 1 || e.n(`SELECT version FROM object WHERE id = ?`, id) != 3 {
		t.Fatal("finished")
	}

	// The state shows it all, spreads created.
	code, st := e.do("GET", "/api/numero/1", "Tu", nil)
	sp := st["spreads"].([]any)
	if code != 200 || len(sp) != 8 || len(sp[2].(J)["objects"].([]any)) != 2 || sp[4].(J)["finished"] != true || st["me"].(J)["name"] != "Tu" {
		t.Fatal(code, st)
	}
}

func TestDeskConflict(t *testing.T) {
	e := newDesk(t, "")
	id := after(e.ok("Tu", put(photo("verticale.jpg", 1, 10, 10, 50, 70))), 0)["id"]
	e.ok("Anna", put(J{"id": id, "x": 40}))
	rev := e.n(`SELECT rev FROM desk_rev`)

	code, r := e.gesto("Tu",
		put(photo("verticale.jpg", 1, 5, 5, 20, 20)), // fine by itself: must not be kept
		put(J{"id": id, "x": 99}, J{"ifVersion": 1}))
	if code != 409 || r["error"] != "conflict" || r["by"] != "Anna" || r["id"] != id || r["message"] != "L'ha cambiata Anna." {
		t.Fatal(code, r)
	}
	if e.n(`SELECT count(*) FROM object`) != 1 || e.n(`SELECT rev FROM desk_rev`) != rev || e.n(`SELECT x FROM object`) != 40 {
		t.Fatal("something was applied")
	}
	if code, _ := e.gesto("Tu", J{"op": "del", "id": id, "ifVersion": 1}); code != 409 || e.n(`SELECT count(*) FROM object`) != 1 {
		t.Fatal("delete over a conflict", code)
	}
	// Removed by someone else: conflict with ifVersion, plain 404 without.
	e.ok("Anna", J{"op": "del", "id": id})
	if code, _ := e.gesto("Tu", put(J{"id": id, "x": 1}, J{"ifVersion": 2})); code != 409 {
		t.Fatal(code)
	}
	if code, _ := e.gesto("Tu", put(J{"id": id, "x": 1})); code != 404 {
		t.Fatal(code)
	}
}

func TestDeskAtomic(t *testing.T) {
	e := newDesk(t, "")
	bad := photo("verticale.jpg", 1, 10, 10, 50, 70)
	bad["fx"] = 2
	code, r := e.gesto("Tu", put(photo("verticale.jpg", 1, 10, 10, 50, 70)), put(text(1, "x", 9)), put(bad))
	if code != 400 || r["error"] != "invalid" || r["message"] == "" {
		t.Fatal(code, r)
	}
	if e.n(`SELECT count(*) FROM object`) != 0 || e.n(`SELECT count(*) FROM desk_rev`) != 0 {
		t.Fatal("not all or nothing")
	}
}

func TestDeskValidation(t *testing.T) {
	e := newDesk(t, "")
	other := t.TempDir()
	os.WriteFile(filepath.Join(other, "fuori.jpg"), []byte("x"), 0o644)
	os.Mkdir(filepath.Join(e.album, "Uscita"), 0o755)
	os.WriteFile(filepath.Join(e.album, "Uscita", "IMG_1.jpg"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(e.album, ".nascosta.jpg"), []byte("x"), 0o644)
	if err := os.Symlink(filepath.Join(other, "fuori.jpg"), filepath.Join(e.album, "link.jpg")); err != nil {
		t.Skip("no symlinks")
	}
	os.Symlink(other, filepath.Join(e.album, "cartella-link"))

	P := func(f func(J)) J { o := photo("verticale.jpg", 1, 10, 10, 50, 70); f(o); return o }
	T := func(f func(J)) J { o := text(1, "x", 11); f(o); return o }
	for name, o := range map[string]J{
		"size 6.9":        T(func(o J) { o["size"] = 6.9 }),
		"size 121":        T(func(o J) { o["size"] = 121 }),
		"colour":          T(func(o J) { o["color"] = "red" }),
		"font":            T(func(o J) { o["font"] = "mono" }),
		"body 5001":       T(func(o J) { o["body"] = strings.Repeat("a", 5001) }),
		"kind":            P(func(o J) { o["kind"] = "colophon" }),
		"dotdot":          P(func(o J) { o["file"] = "../verticale.jpg" }),
		"dotdot inside":   P(func(o J) { o["file"] = "Uscita/../verticale.jpg" }),
		"absolute":        P(func(o J) { o["file"] = "/etc/passwd.jpg" }),
		"hidden":          P(func(o J) { o["file"] = ".nascosta.jpg" }),
		"extension":       P(func(o J) { o["file"] = "verticale.gif" }),
		"empty":           P(func(o J) { o["file"] = "" }),
		"symlink file":    P(func(o J) { o["file"] = "link.jpg" }),
		"symlink folder":  P(func(o J) { o["file"] = "cartella-link/fuori.jpg" }),
		"left of spread":  P(func(o J) { o["x"] = -60 }),
		"right of spread": P(func(o J) { o["x"] = 299 }),
		"above":           P(func(o J) { o["y"] = -80 }),
		"below":           P(func(o J) { o["y"] = 213 }),
		"w 0":             P(func(o J) { o["w"] = 0 }),
		"h negative":      P(func(o J) { o["h"] = -1 }),
		"w 401":           P(func(o J) { o["w"] = 401 }),
		"photo h 401":     P(func(o J) { o["h"] = 401 }),
		"text w 401":      T(func(o J) { o["w"] = 401 }),
		"text h 2001":     T(func(o J) { o["h"] = 2001 }),
		"fx":              P(func(o J) { o["fx"] = -0.1 }),
		"spread 8":        P(func(o J) { o["spread"] = 8 }),
		"no size":         T(func(o J) { delete(o, "size") }),
		"no x":            P(func(o J) { delete(o, "x") }),
	} {
		if code, r := e.gesto("Tu", put(o)); code != 400 || r["error"] != "invalid" {
			t.Errorf("%s: %d %v", name, code, r)
		}
	}
	// z is bounded, on an update and on a put back (a created object gets its z from the server).
	zid := after(e.ok("Tu", put(P(func(o J) {}))), 0)
	for _, z := range []any{1000001, -1000001, int64(9223372036854775807)} {
		if code, _ := e.gesto("Tu", put(J{"id": zid["id"], "z": z})); code != 400 {
			t.Errorf("update z %v: %d", z, code)
		}
		bad := P(func(o J) { o["id"], o["z"] = 4000, z })
		if code, _ := e.gesto("Tu", put(bad, J{"restore": true})); code != 400 {
			t.Errorf("restore z %v: %d", z, code)
		}
	}
	// Free sizes from 7 to 120 pt and the two colours (decision 45); a text is black unless said otherwise.
	r0 := e.ok("Tu", put(T(func(o J) { o["size"] = 7 })), put(T(func(o J) { o["size"], o["color"] = 120, "white" })), put(T(func(o J) { o["size"] = 12.5 })))
	if after(r0, 0)["color"] != "black" || after(r0, 1)["color"] != "white" || after(r0, 1)["size"] != 120.0 || after(r0, 2)["size"] != 12.5 {
		t.Fatal(after(r0, 0), after(r0, 1), after(r0, 2))
	}
	if r1 := e.ok("Tu", put(J{"id": after(r0, 0)["id"], "color": "white"})); after(r1, 0)["color"] != "white" || after(r1, 0)["size"] != 7.0 {
		t.Fatal(after(r1, 0))
	}
	// A text is as tall as its words (up to 2000 mm), a photo frame is not; z at the limit is fine.
	e.ok("Tu", put(T(func(o J) { o["h"] = 2000 })), put(P(func(o J) { o["z"] = 1000000 })))
	// Right at the edge or in a subfolder is fine; a missing file too (shown as missing).
	r := e.ok("Tu", put(P(func(o J) { o["x"], o["w"] = -3+0.1, 10 })), put(P(func(o J) { o["file"] = "Uscita/IMG_1.jpg" })), put(P(func(o J) { o["file"] = "non-c-e.jpg" })))
	if after(r, 2)["missing"] != true || after(r, 2)["pw"] != nil {
		t.Fatal(after(r, 2))
	}
	// Updates are checked on the merged object; another number's object is 404.
	id := after(r, 0)["id"]
	for _, o := range []J{{"id": id, "w": 0}, {"id": id, "fy": 3}, {"id": id, "x": 400}} {
		if code, _ := e.gesto("Tu", put(o)); code != 400 {
			t.Errorf("update %v: %d", o, code)
		}
	}
	e.sql(`INSERT INTO issue (id, name, pages) VALUES (2, 'Altro', 8)`)
	e.sql(`INSERT INTO spread (id, issue_id, pos) VALUES (900, 2, 0)`)
	e.sql(`INSERT INTO object (id, spread_id, kind, x, y, w, h, body, font, size) VALUES (777, 900, 'text', 1, 1, 10, 10, 'altro', 'sans', 9)`)
	if code, _ := e.gesto("Tu", put(J{"id": 777, "x": 3})); code != 404 {
		t.Fatal(code)
	}
	if code, _ := e.gesto("Tu", J{"op": "del", "id": 777}); code != 404 || e.n(`SELECT count(*) FROM object WHERE id = 777`) != 1 {
		t.Fatal(code)
	}
	if code, _ := e.gesto("Tu", put(text(1, "x", 11), J{"restore": true}), J{"op": "boh"}); code != 400 {
		t.Fatal(code)
	}

	// At most 200 operations.
	ops := make([]J, 201)
	for i := range ops {
		ops[i] = put(text(1, "x", 9))
	}
	if code, _ := e.gesto("Tu", ops...); code != 400 {
		t.Fatal("201 ops", code)
	}
	before := e.n(`SELECT count(*) FROM object`)
	e.ok("Tu", ops[:200]...)
	if e.n(`SELECT count(*) FROM object`) != before+200 {
		t.Fatal("200 ops")
	}
}

func TestDeskModels(t *testing.T) {
	e := newDesk(t, "")
	// 20 photos on the tray, all used once on other spreads but f03 (used on spread 3, which the model clears),
	// f10 and f15 (unused): the three least used, in tray order, are f03, f10, f15.
	var files []string
	for i := 1; i <= 20; i++ {
		f := fmt.Sprintf("f%02d.jpg", i)
		files = append(files, f)
		switch i {
		case 3:
			e.ok("Anna", put(photo(f, 3, 10, 10, 50, 50)))
		case 10, 15:
		default:
			e.ok("Anna", put(photo(f, 5+i%3, 10, 10, 50, 50)))
		}
	}
	e.tray(files...)
	e.sql(`INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size, auto, "by")
		SELECT id, 'text', 10, 10, 100, 20, 'Titolo del numero', 'serif', 30, 1, 'FotoZine' FROM spread WHERE pos = 3`)
	old := e.ok("Tu", put(text(3, "da togliere", 11)))
	oldObj := after(old, 0)

	code, r := e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 3, "model": "due", "lang": "it"})
	if code != 200 {
		t.Fatal(code, r)
	}
	ch := r["changes"].([]any)
	if len(ch) != 5 { // two removed (the photo f03 and the text), three created
		t.Fatalf("%d changes: %v", len(ch), r)
	}
	var got []string
	for _, c := range ch[2:] {
		got = append(got, c.(J)["after"].(J)["file"].(string))
	}
	if strings.Join(got, " ") != "f03.jpg f10.jpg f15.jpg" {
		t.Fatal(got)
	}
	if first := after(r, 2); first["x"] != 14.8 || first["y"] != 16.8 || first["w"] != 118.4 || first["h"] != 86.1 || after(r, 4)["x"] != 165.76 || after(r, 4)["w"] != 112.48 {
		t.Fatalf("places: %v %v", first, after(r, 4))
	}
	// The auto title stays; what the model removed comes back whole in "before" (for Annulla).
	if e.n(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.pos = 3 AND o.auto = 1`) != 1 ||
		e.n(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.pos = 3`) != 4 {
		t.Fatal("spread 3 after the model")
	}
	if b := before(r, 1); b["id"] != oldObj["id"] || b["body"] != "da togliere" || after(r, 2)["by"] != "Tu" || r["changes"].([]any)[0].(J)["after"] != nil {
		t.Fatalf("before: %v", r["changes"])
	}
	// Putting back what was removed and deleting what was made undoes the model.
	var ops []J
	for _, c := range ch {
		c := c.(J)
		if c["after"] != nil {
			a := c["after"].(J)
			ops = append(ops, J{"op": "del", "id": a["id"], "ifVersion": a["version"]})
		}
	}
	for _, c := range ch {
		if b, _ := c.(J)["before"].(J); b != nil {
			ops = append(ops, put(b, J{"restore": true}))
		}
	}
	e.ok("Tu", ops...)
	if e.n(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.pos = 3`) != 3 ||
		e.n(`SELECT count(*) FROM object WHERE id = ? AND body = 'da togliere'`, oldObj["id"]) != 1 {
		t.Fatal("undo did not bring the spread back")
	}

	// Texts: the English placeholders and the estimated height.
	_, r = e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 1, "model": "testo", "lang": "en"})
	ch = r["changes"].([]any)
	if len(ch) != 3 || after(r, 1)["body"] != "Title" || after(r, 1)["size"] != 30.0 || after(r, 2)["body"] != "Write the text here." || after(r, 2)["h"].(float64) <= 0 {
		t.Fatalf("testo: %v", r)
	}
	_, r = e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 2, "model": "vivo", "lang": "it"})
	if p := after(r, 0); p["x"] != 148.0 || p["y"] != -3.0 || p["w"] != 151.0 || p["h"] != 216.0 || after(r, 1)["body"] != "Scrivi qui la didascalia." || after(r, 1)["size"] != 9.0 {
		t.Fatalf("vivo: %v", r["changes"])
	}

	// Fewer photos than places: only the places that can be filled. Empty tray: 400, nothing removed.
	e.sql(`DELETE FROM tray WHERE file NOT IN ('f10.jpg', 'f15.jpg')`)
	_, r = e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 6, "model": "due", "lang": "it"})
	if n := e.n(`SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.pos = 6 AND o.kind = 'photo' AND o.file IN ('f10.jpg', 'f15.jpg')`); n != 2 {
		t.Fatal(n, r)
	}
	e.sql(`DELETE FROM tray`)
	n := e.n(`SELECT count(*) FROM object`)
	if code, r := e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 6, "model": "margine", "lang": "it"}); code != 400 || r["message"] != "Prima metti qualche foto sul tavolo." || e.n(`SELECT count(*) FROM object`) != n {
		t.Fatal(code, r)
	}
	for _, body := range []J{{"spread": 6, "model": "boh", "lang": "it"}, {"spread": 6, "model": "due", "lang": "fr"}, {"spread": 9, "model": "due", "lang": "it"}} {
		if code, _ := e.do("POST", "/api/numero/1/modello", "Tu", body); code != 400 {
			t.Fatal(body, code)
		}
	}
}

func imageSize(t *testing.T, e *deskEnv, query string) (int, int, *http.Response) {
	t.Helper()
	res, err := http.Get(e.srv.URL + "/anteprima?" + query)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return 0, 0, res
	}
	cfg, _, err := image.DecodeConfig(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return cfg.Width, cfg.Height, res
}

func TestDeskPreview(t *testing.T) {
	e := newDesk(t, "")
	os.WriteFile(filepath.Join(e.album, ".nascosta.jpg"), []byte("x"), 0o644)
	for _, q := range []string{"f=../x.jpg&n=400", "f=.nascosta.jpg&n=400", "f=verticale.gif&n=400", "f=&n=400", "f=verticale.jpg&n=500", "f=verticale.jpg"} {
		if _, _, res := imageSize(t, e, q); res.StatusCode != 400 {
			t.Errorf("%s: %d", q, res.StatusCode)
		}
	}
	if _, _, res := imageSize(t, e, "f=non-c-e.jpg&n=400"); res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
	// Long side 2000 or 400, upright, never enlarged; the 16-bit TIFF too.
	for q, want := range map[string][2]int{
		"f=verticale.jpg&n=400":        {267, 400},
		"f=verticale.jpg&n=2000":       {1333, 2000},
		"f=orizzontale.png&n=400":      {400, 267},
		"f=scansione-16bit.tif&n=400":  {400, 267},
		"f=scansione-16bit.tif&n=2000": {1500, 1000},
	} {
		w, h, res := imageSize(t, e, q)
		if abs(w-want[0]) > 1 || abs(h-want[1]) > 1 {
			t.Errorf("%s: %dx%d, want %v", q, w, h, want)
		}
		if res.Header.Get("Cache-Control") != "private, max-age=300" || res.Header.Get("ETag") == "" || res.Header.Get("Content-Type") != "image/jpeg" {
			t.Errorf("%s: headers %v", q, res.Header)
		}
	}
	// Same ETag: 304. A quarter-turned JPEG comes out upright.
	_, _, res := imageSize(t, e, "f=verticale.jpg&n=400")
	req, _ := http.NewRequest("GET", e.srv.URL+"/anteprima?f=verticale.jpg&n=400", nil)
	req.Header.Set("If-None-Match", res.Header.Get("ETag"))
	if r2, _ := http.DefaultClient.Do(req); r2.StatusCode != 304 {
		t.Fatal("no 304:", r2.StatusCode)
	}
	// The file changes (size and date): the preview is made again.
	img := image.NewRGBA(image.Rect(0, 0, 900, 300))
	for i := range img.Pix {
		img.Pix[i] = 200
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, nil)
	p := filepath.Join(e.album, "verticale.jpg")
	os.WriteFile(p, buf.Bytes(), 0o644)
	os.Chtimes(p, time.Now().Add(time.Hour), time.Now().Add(time.Hour))
	if w, h, _ := imageSize(t, e, "f=verticale.jpg&n=400"); w != 400 || h != 133 {
		t.Fatalf("not made again: %dx%d", w, h)
	}
}

func abs(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func TestDeskStateOfTestIssue(t *testing.T) {
	e := newDesk(t, "prova/numero.sql")
	e.tray("verticale.jpg", "orizzontale.png", "scansione-16bit.tif", "sparita.jpg")
	code, st := e.do("GET", "/api/numero/1", "Tu", nil)
	if code != 200 || st["name"] != "Numero di prova" || st["pages"] != 16.0 || st["rev"] != 0.0 {
		t.Fatal(code, st)
	}
	sp := st["spreads"].([]any)
	count := func(i int) int { return len(sp[i].(J)["objects"].([]any)) }
	if len(sp) != 8 || count(0) != 5 || count(4) != 3 || count(5) != 2 {
		t.Fatalf("objects per spread: %d %d %d %d", len(sp), count(0), count(4), count(5))
	}
	objs := sp[2].(J)["objects"].([]any)
	var seen int
	for _, o := range objs {
		if o := o.(J); o["kind"] == "photo" && o["file"] == "verticale.jpg" {
			seen++
			if o["pw"] != 2000.0 || o["ph"] != 3000.0 || o["missing"] != false || o["by"] != "" || o["auto"] != false || o["fx"] != 0.5 {
				t.Fatal(o)
			}
		}
	}
	if seen != 1 {
		t.Fatal("photo not found", objs)
	}
	tray := st["tray"].([]any)
	t0, t2, t3 := tray[0].(J), tray[2].(J), tray[3].(J)
	if len(tray) != 4 || t0["file"] != "verticale.jpg" || t0["used"] != 2.0 || t2["pw"] != 1500.0 || t2["ph"] != 1000.0 || t3["missing"] != true || t3["used"] != 0.0 {
		t.Fatal(tray)
	}
	// Asking twice does not make more spreads.
	e.do("GET", "/api/numero/1", "Tu", nil)
	if e.n(`SELECT count(*) FROM spread`) != 8 {
		t.Fatal("spreads")
	}
}

func TestDeskRoutes(t *testing.T) {
	e := newDesk(t, "")
	if code, _ := e.do("GET", "/api/numero/1", "nessuno", nil); code != 401 {
		t.Fatal("401:", code)
	}
	for _, p := range []string{"/api/numero/99", "/api/numero/x"} {
		if code, r := e.do("GET", p, "Tu", nil); code != 404 {
			t.Fatal(p, code, r)
		}
	}
	if code, _ := e.do("POST", "/api/numero/99/gesto", "Tu", J{"ops": []J{{"op": "finished", "spread": 0, "value": true}}}); code != 404 {
		t.Fatal(code)
	}
	// The page is the same for every number, also one that does not exist: it is the page that says so.
	for _, id := range []string{"1", "99", "x"} {
		res, _ := http.Get(e.srv.URL + "/numero/" + id + "/scrivania")
		var b bytes.Buffer
		b.ReadFrom(res.Body)
		if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Type"), "text/html") || !strings.Contains(b.String(), `<base href="/web/">`) {
			t.Fatal("desk page", id, res.StatusCode)
		}
	}
}

func TestDeskChangedAt(t *testing.T) {
	e := newDesk(t, "")
	e.ok("Tu", put(text(1, "x", 9)))
	if e.n(`SELECT coalesce(changed_at, 0) > 1000 FROM issue`) != 1 {
		t.Fatal("changed_at not set")
	}
}

// SQLite hands out the id of a removed object again, so "put back" on an id that exists is somebody else's object.
func TestDeskRestoreTaken(t *testing.T) {
	e := newDesk(t, "")
	gone := after(e.ok("Anna", put(photo("verticale.jpg", 2, 10, 10, 50, 70))), 0)
	id := gone["id"]
	e.ok("Anna", J{"op": "del", "id": id})
	// Bruno's new text gets the same id, and somebody changes it.
	if got := after(e.ok("Bruno", put(text(4, "di Bruno", 11))), 0)["id"]; got != id {
		t.Skipf("this SQLite did not reuse the id (%v, %v)", got, id)
	}
	e.ok("Carla", put(J{"id": id, "x": 77}))
	code, r := e.gesto("Anna", put(gone, J{"restore": true}))
	if code != 409 || r["error"] != "conflict" || r["message"] == "" {
		t.Fatal(code, r)
	}
	var x float64
	var body string
	var v int
	if err := e.db.QueryRow(`SELECT x, body, version FROM object WHERE id = ?`, id).Scan(&x, &body, &v); err != nil || x != 77 || body != "di Bruno" || v != 2 {
		t.Fatal("the other person's text was touched:", x, body, v, err)
	}
	// Put back after all of it is gone still works.
	e.ok("Tu", J{"op": "del", "id": id})
	if r := e.ok("Anna", put(gone, J{"restore": true})); after(r, 0)["id"] != id || after(r, 0)["file"] != "verticale.jpg" {
		t.Fatal(r)
	}
}

// A page of another site can post without a preflight only with a "simple" content type: refuse those.
func TestDeskNeedsJSON(t *testing.T) {
	e := newDesk(t, "")
	body := `{"ops":[{"op":"put","obj":{"spread":1,"kind":"text","body":"x","font":"serif","size":9,"x":1,"y":1,"w":10,"h":10}}]}`
	for _, ct := range []string{"text/plain", "application/x-www-form-urlencoded", "multipart/form-data; boundary=x", ""} {
		for _, path := range []string{"/gesto", "/modello"} {
			req, _ := http.NewRequest("POST", e.srv.URL+"/api/numero/1"+path, strings.NewReader(body))
			if ct != "" {
				req.Header.Set("Content-Type", ct)
			}
			res, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != 415 {
				t.Errorf("%q to %s: %d", ct, path, res.StatusCode)
			}
		}
	}
	if e.n(`SELECT count(*) FROM object`) != 0 {
		t.Fatal("a refused request changed something")
	}
	req, _ := http.NewRequest("POST", e.srv.URL+"/api/numero/1/gesto", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	if res, _ := http.DefaultClient.Do(req); res.StatusCode != 200 {
		t.Fatal("json with a charset:", res.StatusCode)
	}
}

// A photo that is on the tray but not on the disk is a grey frame: the models take the others first
// (even if that leaves a place empty).
func TestDeskModelsSkipMissing(t *testing.T) {
	e := newDesk(t, "")
	e.tray("sparita.jpg", "verticale.jpg", "orizzontale.png")
	_, r := e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 1, "model": "due", "lang": "it"})
	var got []any
	for i := range r["changes"].([]any) {
		got = append(got, after(r, i)["file"])
	}
	if len(got) != 2 || got[0] != "verticale.jpg" || got[1] != "orizzontale.png" { // the third place stays empty rather than grey
		t.Fatal(got)
	}
	// Only missing ones left: they are used, the spread is not left empty.
	e.sql(`DELETE FROM tray WHERE file <> 'sparita.jpg'`)
	_, r = e.do("POST", "/api/numero/1/modello", "Tu", J{"spread": 2, "model": "margine", "lang": "it"})
	if len(r["changes"].([]any)) == 0 || after(r, 0)["file"] != "sparita.jpg" || after(r, 0)["missing"] != true {
		t.Fatal(r)
	}
}

// pngHeader is a PNG of 150 bytes whose header claims w × h: all a decoder needs to be asked for gigabytes.
func pngHeader(w, h uint32) []byte {
	chunk := func(kind string, data []byte) []byte {
		b := binary.BigEndian.AppendUint32(nil, uint32(len(data)))
		b = append(b, kind...)
		b = append(b, data...)
		return binary.BigEndian.AppendUint32(b, crc32.ChecksumIEEE(append([]byte(kind), data...)))
	}
	ihdr := binary.BigEndian.AppendUint32(binary.BigEndian.AppendUint32(nil, w), h)
	ihdr = append(ihdr, 8, 2, 0, 0, 0)
	return append(append([]byte("\x89PNG\r\n\x1a\n"), chunk("IHDR", ihdr)...), chunk("IEND", nil)...)
}

func TestDeskPreviewLimits(t *testing.T) {
	e := newDesk(t, "")
	for name, wh := range map[string][2]uint32{"enorme.png": {65535, 65535}, "grande.png": {20000, 20000}} {
		os.WriteFile(filepath.Join(e.album, name), pngHeader(wh[0], wh[1]), 0o644)
	}
	for _, f := range []string{"enorme.png", "grande.png"} {
		for _, n := range []string{"400", "2000"} {
			code, r := e.do("GET", "/anteprima?f="+f+"&n="+n, "Tu", nil)
			if code != 422 || r["error"] != "unreadable" || !strings.Contains(fmt.Sprint(r["message"]), "illeggibile") {
				t.Fatalf("%s %s: %d %v", f, n, code, r)
			}
		}
	}
	// It is still alive and the same photo in a tray reads as unopenable, not as a crash.
	if w, _, res := imageSize(t, e, "f=verticale.jpg&n=400"); w == 0 {
		t.Fatal("the server does not answer any more", res.StatusCode)
	}
	e.tray("enorme.png")
	_, st := e.do("GET", "/api/numero/1", "Tu", nil)
	if f := st["tray"].([]any)[0].(J); f["missing"] != true || f["pw"] != 0.0 {
		t.Fatal(f)
	}
}

// A quarter-turned JPEG (EXIF 6) is a portrait photo in the state and in its preview.
func TestDeskPreviewExif(t *testing.T) {
	e := newDesk(t, "")
	img := image.NewRGBA(image.Rect(0, 0, 60, 40)) // landscape in the file
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, nil)
	os.WriteFile(filepath.Join(e.album, "cam.jpg"), withOrientation(buf.Bytes(), 6), 0o644)
	e.tray("cam.jpg")
	_, st := e.do("GET", "/api/numero/1", "Tu", nil)
	if f := st["tray"].([]any)[0].(J); f["pw"] != 40.0 || f["ph"] != 60.0 {
		t.Fatalf("state: %v, want 40 × 60", f)
	}
	for _, n := range []string{"400", "2000"} {
		if w, h, _ := imageSize(t, e, "f=cam.jpg&n="+n); w != 40 || h != 60 {
			t.Fatalf("preview %s is %d × %d, want 40 × 60", n, w, h)
		}
	}
}

// The page asks for the 400 and the 2000 of every photo at once: no more reductions than processors at a time.
func TestDeskPreviewSemaphore(t *testing.T) {
	e := newDesk(t, "")
	var now, most atomic.Int32
	real := reduceFn
	reduceFn = func(src, dst string, w float64) error {
		n := now.Add(1)
		for m := most.Load(); n > m && !most.CompareAndSwap(m, n); m = most.Load() {
		}
		time.Sleep(60 * time.Millisecond)
		defer now.Add(-1)
		return real(src, dst, w)
	}
	t.Cleanup(func() { reduceFn = real })
	b, _ := os.ReadFile(filepath.Join(e.album, "verticale.jpg"))
	var wg sync.WaitGroup
	for i := 0; i < 3*runtime.NumCPU()+2; i++ {
		name := fmt.Sprintf("c%d.jpg", i)
		os.WriteFile(filepath.Join(e.album, name), b, 0o644)
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, res := imageSize(t, e, "f="+name+"&n=400"); res.StatusCode != 200 {
				t.Error(name, res.StatusCode)
			}
		}()
	}
	wg.Wait()
	if m := int(most.Load()); m < 1 || m > runtime.NumCPU() {
		t.Fatalf("%d reductions at once with %d processors", m, runtime.NumCPU())
	}
}

// Criterion 2 on the desk: a personal issue does not exist for anybody but whoever made it.
func TestDeskPersonalIssue(t *testing.T) {
	e := newDesk(t, "")
	e.sql(`INSERT INTO issue (id, name, pages, owner) VALUES (2, 'Mio', 8, 'Anna')`)
	if code, _ := e.do("GET", "/api/numero/2", "Bruno", nil); code != 404 {
		t.Fatal("Bruno sees Anna's issue:", code)
	}
	if code, _ := e.do("POST", "/api/numero/2/gesto", "Bruno", J{"ops": []J{{"op": "finished", "spread": 0, "value": true}}}); code != 404 {
		t.Fatal("Bruno changes Anna's issue:", code)
	}
	if code, _ := e.do("GET", "/api/numero/2", "Anna", nil); code != 200 {
		t.Fatal("Anna does not see her issue:", code)
	}
}

// The colophon shows the text FotoZine writes, moves like a text, and keeps only its free line.
func TestDeskColophon(t *testing.T) {
	e := newDesk(t, "")
	e.do("GET", "/api/numero/1", "Tu", nil) // makes the spreads
	e.sql(`INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size, auto)
		VALUES ((SELECT id FROM spread WHERE issue_id = 1 AND pos = 7), 'colophon', 158, 20, 128, 60, 'Grazie', 'serif', 9, 1)`)
	os.Mkdir(filepath.Join(e.album, "Uscita"), 0o755)
	if b, err := os.ReadFile(filepath.Join(e.album, "verticale.jpg")); err != nil || os.WriteFile(filepath.Join(e.album, "Uscita", "Anna Rossi 1.jpg"), b, 0o644) != nil {
		t.Fatal(err)
	}
	e.ok("Tu", put(photo("Uscita/Anna Rossi 1.jpg", 2, 10, 10, 50, 70)))
	_, st := e.do("GET", "/api/numero/1", "Tu", nil)
	col := st["spreads"].([]any)[7].(J)["objects"].([]any)[0].(J)
	if b, _ := col["body"].(string); !strings.HasSuffix(b, "Grazie") || !strings.Contains(b, "Anna Rossi") {
		t.Fatalf("colophon on the desk: %q", b)
	}
	e.ok("Tu", put(J{"id": col["id"], "x": 160.0}))
	if e.n(`SELECT count(*) FROM object WHERE kind = 'colophon' AND body = 'Grazie' AND x = 160`) != 1 {
		t.Fatal("moving the colophon changed its free line")
	}
	if code, _ := e.gesto("Tu", J{"op": "del", "id": col["id"]}); code != 400 {
		t.Fatal("colophon deleted:", code)
	}

	// The free line is written from the desk: one line, at most 200 characters; the rest stays FotoZine's.
	res := e.ok("Tu", put(J{"id": col["id"], "free": "  Stampato\n a   casa ", "body": "altro"}))
	after := res["changes"].([]any)[0].(J)["after"].(J)
	if b, _ := after["body"].(string); after["free"] != "Stampato a casa" || !strings.Contains(b, "Anna Rossi") || !strings.HasSuffix(b, "\nStampato a casa") {
		t.Fatalf("after writing the free line: %v", after)
	}
	if code, _ := e.gesto("Tu", put(J{"id": col["id"], "free": strings.Repeat("è", 201)})); code != 400 {
		t.Fatal("too long a free line:", code)
	}
	e.ok("Tu", put(J{"id": col["id"], "free": strings.Repeat("è", 200)}))
	e.ok("Tu", put(J{"id": col["id"], "free": ""}))
	if e.n(`SELECT count(*) FROM object WHERE kind = 'colophon' AND body = ''`) != 1 {
		t.Fatal("the free line was not emptied")
	}
}

// The settings change under an open desk: a gesture for the old number of pages and a photo of an album taken off are refused.
func TestDeskAfterSettings(t *testing.T) {
	e := newDesk(t, "")
	send := func(pages string) int {
		req, _ := http.NewRequest("POST", e.srv.URL+"/api/numero/1/gesto", strings.NewReader(`{"ops":[{"op":"finished","spread":5,"value":true}]}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Pages", pages)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	if a, b := send("12"), send("16"); a != 409 || b != 200 {
		t.Errorf("12 pages: %d, 16 pages: %d", a, b)
	}
	os.Mkdir(filepath.Join(e.album, "Uscita"), 0o755)
	if err := os.Rename(filepath.Join(e.album, "verticale.jpg"), filepath.Join(e.album, "Uscita", "verticale.jpg")); err != nil {
		t.Fatal(err)
	}
	e.sql(`INSERT INTO issue_album (issue_id, album) VALUES (1, 'Uscita')`)
	gone := after(e.ok("Tu", put(photo("Uscita/verticale.jpg", 2, 10, 10, 50, 70))), 0)
	e.ok("Tu", J{"op": "del", "id": gone["id"]})
	e.sql(`DELETE FROM issue_album`)
	if code, _ := e.gesto("Tu", put(gone, J{"restore": true})); code != 409 {
		t.Error("a photo of an album taken off came back:", code)
	}
	e.sql(`INSERT INTO issue_album (issue_id, album) VALUES (1, 'Uscita')`)
	e.ok("Tu", put(gone, J{"restore": true}))
}

// «Sostituisci foto»: the frame stays and the file changes; the same checks as for a new photo.
func TestDeskReplacePhoto(t *testing.T) {
	e := newDesk(t, "")
	made := e.ok("Anna", J{"op": "put", "obj": J{"spread": 1, "kind": "photo", "file": "orizzontale.png", "fx": 0.2, "fy": 0.5, "x": 10, "y": 20, "w": 40, "h": 30}})
	id := made["changes"].([]any)[0].(J)["after"].(J)["id"]
	after := e.ok("Anna", J{"op": "put", "obj": J{"id": id, "file": "verticale.jpg", "fx": 0.5, "fy": 0.5}})["changes"].([]any)[0].(J)["after"].(J)
	if after["file"] != "verticale.jpg" || after["x"] != 10.0 || after["w"] != 40.0 || after["h"] != 30.0 || after["fx"] != 0.5 {
		t.Fatalf("replaced: %v", after)
	}
	for _, bad := range []string{"../fuori.jpg", "note.txt", ""} {
		if code, _ := e.gesto("Anna", J{"op": "put", "obj": J{"id": id, "file": bad}}); code != 400 {
			t.Fatalf("%q: %d", bad, code)
		}
	}
	// a photo of an album the issue does not have (taken off meanwhile) does not come back with Annulla
	if code, _ := e.gesto("Anna", J{"op": "put", "obj": J{"id": id, "file": "Tolto/IMG_1.jpg"}}); code != 409 {
		t.Fatalf("album taken off: %d", code)
	}
}
