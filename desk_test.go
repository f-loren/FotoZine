package main

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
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
	if err := deskSchema(e.db); err != nil {
		t.Fatal(err)
	}
	if seedFile == "" {
		e.sql(`INSERT INTO issue (id, name, pages) VALUES (1, 'Prova', 16)`)
	}
	mux := http.NewServeMux()
	(&deskAPI{db: e.db, album: e.album, data: e.data, who: func(r *http.Request) (string, string, bool) {
		if n := r.Header.Get("X-Who"); n != "" {
			return n, n, n != "nessuno"
		}
		return "tu", "Tu", true
	}}).register(mux)
	e.srv = httptest.NewServer(mux)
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

func TestDeskSchemaTwice(t *testing.T) {
	db, err := openDB(filepath.Join(t.TempDir(), "old.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, q := range []string{
		`INSERT INTO issue (id, name, pages) VALUES (1, 'Vecchio', 8)`,
		`INSERT INTO spread (issue_id, pos) VALUES (1, 0)`,
		`INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size) VALUES (1, 'text', 1, 1, 10, 10, 'ciao', 'sans', 9)`,
	} {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	for i := 0; i < 2; i++ {
		if err := deskSchema(db); err != nil {
			t.Fatalf("run %d: %v", i, err)
		}
	}
	var by string
	var auto int
	if err := db.QueryRow(`SELECT "by", auto FROM object`).Scan(&by, &auto); err != nil || by != "" || auto != 0 {
		t.Fatal(by, auto, err)
	}
	if _, err := db.Exec(`INSERT INTO tray (issue_id, file, added) VALUES (1, 'a.jpg', 1)`); err != nil {
		t.Fatal(err)
	}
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
		"size 10":         T(func(o J) { o["size"] = 10 }),
		"size 7":          T(func(o J) { o["size"] = 7 }),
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
		"fx":              P(func(o J) { o["fx"] = -0.1 }),
		"spread 8":        P(func(o J) { o["spread"] = 8 }),
		"no size":         T(func(o J) { delete(o, "size") }),
		"no x":            P(func(o J) { delete(o, "x") }),
	} {
		if code, r := e.gesto("Tu", put(o)); code != 400 || r["error"] != "invalid" {
			t.Errorf("%s: %d %v", name, code, r)
		}
	}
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
	for _, p := range []string{"/api/numero/99", "/api/numero/x", "/numero/99/scrivania"} {
		if code, r := e.do("GET", p, "Tu", nil); code != 404 {
			t.Fatal(p, code, r)
		}
	}
	if code, _ := e.do("POST", "/api/numero/99/gesto", "Tu", J{"ops": []J{{"op": "finished", "spread": 0, "value": true}}}); code != 404 {
		t.Fatal(code)
	}
	res, _ := http.Get(e.srv.URL + "/s/page.js")
	if res.StatusCode != 200 || !strings.Contains(res.Header.Get("Content-Type"), "javascript") {
		t.Fatal("page.js", res.StatusCode, res.Header)
	}
	if res, _ := http.Get(e.srv.URL + "/s/fonts/"); res.StatusCode != 404 {
		t.Fatal("listing", res.StatusCode)
	}
	if res, _ := http.Get(e.srv.URL + "/s/nulla.js"); res.StatusCode != 404 {
		t.Fatal(res.StatusCode)
	}
	if _, err := webFiles.ReadFile("web/desk.html"); err == nil { // written by another thread
		res, _ := http.Get(e.srv.URL + "/numero/1/scrivania")
		var b bytes.Buffer
		b.ReadFrom(res.Body)
		if res.StatusCode != 200 || !strings.Contains(b.String(), `<base href="/s/">`) {
			t.Fatal("desk page", res.StatusCode)
		}
	}
	for in, want := range map[string]string{
		"<html><head><title>x</title></head>": `<html><head><base href="/s/"><title>x</title></head>`,
		`<HEAD lang="it"><base href="/x/">`:   `<HEAD lang="it"><base href="/x/">`,
	} {
		if got := string(withBase([]byte(in))); got != want {
			t.Errorf("withBase(%q) = %q", in, got)
		}
	}
}

func TestDeskChangedAt(t *testing.T) {
	e := newDesk(t, "")
	e.ok("Tu", J{"op": "finished", "spread": 1, "value": true}) // no changed_at column yet: no error
	e.sql(`ALTER TABLE issue ADD COLUMN changed_at INTEGER`)
	e.ok("Tu", put(text(1, "x", 9)))
	if e.n(`SELECT coalesce(changed_at, 0) > 1000 FROM issue`) != 1 {
		t.Fatal("changed_at not set")
	}
}
