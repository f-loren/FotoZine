package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"
)

// ---- helpers

// exifTIFF builds a little-endian TIFF structure with an orientation, an
// artist and a shooting date, the way cameras write them.
func exifTIFF(orient uint16, artist, taken string) []byte {
	var b []byte
	le := binary.LittleEndian
	entry := func(tag, typ uint16, count, val uint32) {
		b = le.AppendUint16(b, tag)
		b = le.AppendUint16(b, typ)
		b = le.AppendUint32(b, count)
		b = le.AppendUint32(b, val)
	}
	b = append(b, 'I', 'I', 42, 0)
	b = le.AppendUint32(b, 8)
	b = le.AppendUint16(b, 3) // IFD0: orientation, artist, pointer to the Exif IFD
	artistAt := uint32(8 + 2 + 3*12 + 4)
	exifAt := artistAt + uint32(len(artist)+1)
	entry(0x0112, 3, 1, uint32(orient))
	entry(0x013B, 2, uint32(len(artist)+1), artistAt)
	entry(0x8769, 4, 1, exifAt)
	b = le.AppendUint32(b, 0)
	b = append(append(b, artist...), 0)
	b = le.AppendUint16(b, 1) // Exif IFD: DateTimeOriginal
	entry(0x9003, 2, uint32(len(taken)+1), exifAt+2+12+4)
	b = le.AppendUint32(b, 0)
	return append(append(b, taken...), 0)
}

// jpegWith is a flat JPEG of w × h pixels carrying the given EXIF tags.
func jpegWith(w, h int, tiff []byte) []byte {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0x90
	}
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, &jpeg.Options{Quality: 50})
	if tiff == nil {
		return buf.Bytes()
	}
	seg := append([]byte("Exif\x00\x00"), tiff...)
	app1 := binary.BigEndian.AppendUint16([]byte{0xFF, 0xE1}, uint16(len(seg)+2))
	return slices.Concat(buf.Bytes()[:2], app1, seg, buf.Bytes()[2:])
}

func write(t testing.TB, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

type obj struct {
	spread     int
	kind       string
	x, y, w, h float64
	file, body string
}

// newIssue writes an issue with the given objects into db and returns its id.
func newIssue(t testing.TB, db *sql.DB, name string, pages int, lang string, objs ...obj) int64 {
	t.Helper()
	res, err := db.Exec(`INSERT INTO issue (name, pages, lang) VALUES (?, ?, ?)`, name, pages, lang)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	for pos := 0; pos < pages/2; pos++ {
		db.Exec(`INSERT INTO spread (issue_id, pos) VALUES (?, ?)`, id, pos)
	}
	for _, o := range objs {
		var file, body any
		font, size := any(nil), any(nil)
		if o.kind == "photo" {
			file = o.file
		} else {
			body, font, size = o.body, "serif", 11
		}
		if _, err := db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file, body, font, size)
			VALUES ((SELECT id FROM spread WHERE issue_id = ? AND pos = ?), ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			id, o.spread, o.kind, o.x, o.y, o.w, o.h, file, body, font, size); err != nil {
			t.Fatal(err)
		}
	}
	return id
}

func testDB(t testing.TB) *sql.DB {
	t.Helper()
	db, err := openDB(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

// ---- EXIF

func TestTags(t *testing.T) {
	dir := t.TempDir()
	tiff := exifTIFF(6, "Anna Rossi", "2026:08:12 21:30:05")
	cases := map[string][]byte{"camera.jpg": jpegWith(60, 40, tiff), "scan.tif": tiff}
	for name, b := range cases {
		write(t, filepath.Join(dir, name), b)
		d := readTags(filepath.Join(dir, name))
		if d.orient != 6 || d.artist != "Anna Rossi" || !d.taken.Equal(time.Date(2026, 8, 12, 21, 30, 5, 0, time.UTC)) {
			t.Errorf("%s: %+v", name, d)
		}
		// A file cut short anywhere must give defaults, not a crash.
		for n := 0; n < len(b) && n < 140; n++ {
			write(t, filepath.Join(dir, "cut"), b[:n])
			readTags(filepath.Join(dir, "cut"))
		}
	}
	// No EXIF, an unreadable file and a missing file all give the defaults.
	write(t, filepath.Join(dir, "plain.jpg"), jpegWith(10, 10, nil))
	write(t, filepath.Join(dir, "junk.jpg"), []byte("not an image at all"))
	for _, n := range []string{"plain.jpg", "junk.jpg", "absent.jpg"} {
		if d := readTags(filepath.Join(dir, n)); d.orient != 1 || d.artist != "" || !d.taken.IsZero() {
			t.Errorf("%s: %+v, want defaults", n, d)
		}
	}
	if got := cleanName("  Anna\x00 \tRossi\n"); got != "Anna Rossi" {
		t.Errorf("cleanName = %q", got)
	}
	if got := cleanName(strings.Repeat("é", 200)); len([]rune(got)) != 80 {
		t.Errorf("cleanName keeps %d characters, want 80", len([]rune(got)))
	}
}

// ---- languages (criterion 22)

func TestLanguageFiles(t *testing.T) {
	ph := regexp.MustCompile(`\{(\w+)\}`)
	places := func(s string) string {
		m := ph.FindAllString(s, -1)
		sort.Strings(m)
		return strings.Join(m, " ")
	}
	for k, it := range strs["it"] {
		en, ok := strs["en"][k]
		if !ok {
			t.Errorf("key %q is not in en.json", k)
		} else if places(it) != places(en) {
			t.Errorf("key %q: placeholders %q in it, %q in en", k, places(it), places(en))
		}
		if strings.TrimSpace(it) == "" || strings.TrimSpace(en) == "" {
			t.Errorf("key %q is empty", k)
		}
	}
	for k := range strs["en"] {
		if _, ok := strs["it"][k]; !ok {
			t.Errorf("key %q is not in it.json", k)
		}
	}

	// Every key the code asks for exists. Keys built from a variable are listed here.
	keys := map[string]bool{}
	for _, k := range []string{"file.home", "file.shop"} {
		keys[k] = true
	}
	for m := 1; m <= 12; m++ {
		keys[fmt.Sprint("month.", m)] = true
	}
	for _, kind := range []string{"photo_limit", "photo_no", "empty", "text_margin", "missing", "damaged", "no_author"} {
		keys["esporta.problem."+kind] = true
	}
	quoted := regexp.MustCompile(`["']((?:esporta|error|colophon|photo|file|lang|list|month)\.[a-z_0-9.]*[a-z_0-9])["']`)
	files, _ := filepath.Glob("*.go")
	files = append(files, "web/esporta.js", "web/esporta.html")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range quoted.FindAllStringSubmatch(string(b), -1) {
			keys[m[1]] = true
		}
		for _, m := range regexp.MustCompile(`data-i18n(?:-label)?="([^"]+)"`).FindAllStringSubmatch(string(b), -1) {
			keys[m[1]] = true
		}
	}
	for k := range keys {
		if _, ok := strs["it"][k]; !ok {
			t.Errorf("the code asks for %q and the language files do not have it", k)
		}
	}
}

func TestPickLang(t *testing.T) {
	for _, c := range []struct{ cookie, accept, want string }{
		{"", "", "it"},
		{"", "en-GB,en;q=0.9", "en"},
		{"", "fr-FR,fr;q=0.9", "it"},
		{"", "it-IT,it;q=0.9,en;q=0.5", "it"},
		{"", "de,en;q=0.5", "en"},
		{"en", "it", "en"}, // the menu wins over the browser
		{"xx", "en", "en"}, // an unknown cookie is ignored
	} {
		r := httptest.NewRequest("GET", "/", nil)
		if c.accept != "" {
			r.Header.Set("Accept-Language", c.accept)
		}
		if c.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "lang", Value: c.cookie})
		}
		if got := pickLang(r); got != c.want {
			t.Errorf("cookie %q, Accept-Language %q: %s, want %s", c.cookie, c.accept, got, c.want)
		}
	}
	if got := tr("en", "esporta.page", "n", "7"); got != "Page 7" {
		t.Errorf("tr = %q", got)
	}
	if got := tr("fr", "esporta.page", "n", "7"); got != "Pagina 7" {
		t.Errorf("an unknown language should fall back to Italian, got %q", got)
	}
	if got := tr("it", "no.such.key"); got != "no.such.key" {
		t.Errorf("a missing key shows as itself, got %q", got)
	}
}

// ---- colophon (criterion 10)

func TestColophon(t *testing.T) {
	album := t.TempDir()
	taken := func(artist, date string) []byte { return jpegWith(20, 20, exifTIFF(1, artist, date)) }
	write(t, filepath.Join(album, "Notte", "a.jpg"), taken("Anna Rossi", "2026:11:03 20:00:00"))
	write(t, filepath.Join(album, "Notte", "b.jpg"), taken("Élodie Martin", "2026:10:30 22:00:00")) // oldest of the album
	write(t, filepath.Join(album, "Mare", "c.jpg"), taken("Zoe Verdi", "2026:08:12 12:00:00"))
	write(t, filepath.Join(album, "Mare", "d.jpg"), jpegWith(20, 20, nil)) // no author in its data

	manual := map[string]string{"Mare/d.jpg": "Marco Bruni"}
	photo := func(spread int, file string) obj {
		return obj{spread: spread, kind: "photo", x: 10, y: 10, w: 50, h: 50, file: file}
	}
	col := obj{spread: 7, kind: "colophon", x: 158, y: 20, w: 120, h: 50, body: "Stampato a casa."}
	db := testDB(t)
	id := newIssue(t, db, "Di notte", 16, "it", photo(1, "Notte/a.jpg"), photo(2, "Notte/b.jpg"), photo(3, "Mare/c.jpg"), photo(3, "Mare/d.jpg"), photo(3, "Mare/c.jpg"), col)

	body := func(lang string, manual map[string]string, dropFile string) string {
		db.Exec(`UPDATE issue SET lang = ? WHERE id = ?`, lang, id)
		is, err := loadIssue(db, id)
		if err != nil {
			t.Fatal(err)
		}
		if dropFile != "" { // as if the photo had been taken off the pages
			for i := range is.Spreads {
				is.Spreads[i] = slices.DeleteFunc(is.Spreads[i], func(o object) bool { return o.File == dropFile })
			}
		}
		writeColophons(is, album, manual)
		for _, o := range is.Spreads[7] {
			if o.Kind != "colophon" && o.Kind != "text" {
				continue
			}
			if o.Kind == "colophon" {
				t.Fatal("the colophon was not turned into text")
			}
			return o.Body
		}
		t.Fatal("no colophon on the spread")
		return ""
	}

	// Authors in alphabetical order (the accent does not push Élodie to the end), each once;
	// albums from the oldest to the newest, with month and year of the oldest photo.
	want := "Foto di Anna Rossi, Élodie Martin, Marco Bruni e Zoe Verdi.\nAlbum: Mare (agosto 2026), Notte (ottobre 2026).\nStampato a casa."
	if got := body("it", manual, ""); got != want {
		t.Errorf("it:\n%s\nwant:\n%s", got, want)
	}
	// In the language of the issue, not of the viewer.
	wantEN := "Photos by Anna Rossi, Élodie Martin, Marco Bruni and Zoe Verdi.\nAlbums: Mare (August 2026), Notte (October 2026).\nStampato a casa."
	if got := body("en", manual, ""); got != wantEN {
		t.Errorf("en:\n%s\nwant:\n%s", got, wantEN)
	}
	// The only photo of an author goes off the pages: the name goes off the colophon.
	if got := body("it", manual, "Notte/b.jpg"); strings.Contains(got, "Élodie") || !strings.Contains(got, "Anna Rossi") {
		t.Errorf("after removing Élodie's only photo: %q", got)
	}
	// Without a hand-written author the photo has none, and the others stay.
	if got := body("it", nil, ""); strings.Contains(got, "Marco") || !strings.Contains(got, "Foto di Anna Rossi, Élodie Martin e Zoe Verdi.") {
		t.Errorf("without manual authors: %q", got)
	}
	// An empty issue gives an empty colophon, not a stray heading.
	if got := colophonBody("it", nil, nil, "  "); got != "" {
		t.Errorf("empty colophon = %q", got)
	}
	// A photo path that climbs out of the album folder is never read.
	if authorOf(album, "../x.jpg", map[string]string{}) != "" {
		t.Error("author read from outside the album folder")
	}
}

// ---- what Esporta lists (criteria 5, 19, 21)

func TestCheckIssue(t *testing.T) {
	album := t.TempDir()
	write(t, filepath.Join(album, "A", "1200.jpg"), jpegWith(1200, 800, exifTIFF(1, "Anna Rossi", "2026:08:12 12:00:00")))
	write(t, filepath.Join(album, "A", "600.jpg"), jpegWith(600, 400, exifTIFF(1, "Anna Rossi", "2026:08:12 12:00:00")))
	write(t, filepath.Join(album, "A", "anon.jpg"), jpegWith(2400, 1600, nil))
	write(t, filepath.Join(album, "A", "broken.jpg"), []byte("junk"))
	db := testDB(t)
	// 16 pages. Spread k holds pages 2k and 2k+1; spread 0 holds the back (left) and the cover (right).
	photo := func(spread int, x, w, h float64, file string) obj {
		return obj{spread: spread, kind: "photo", x: x, y: 20, w: w, h: h, file: file}
	}
	text := func(spread int, x, y, w, h float64) obj {
		return obj{spread: spread, kind: "text", x: x, y: y, w: w, h: h, body: "t"}
	}
	id := newIssue(t, db, "T", 16, "it",
		photo(0, 148, 148, 98.67, "A/1200.jpg"), // cover: 1200 px over 148 mm = 206 ppi, yellow
		photo(1, 158, 100, 66.67, "A/1200.jpg"), // page 3: 100 mm: 305 ppi, fine
		photo(2, 0, 148, 98.67, "A/600.jpg"),    // page 4: 600 px over 148 mm = 103 ppi, red
		photo(3, 158, 128, 85, "A/anon.jpg"),    // page 7: no author anywhere
		photo(3, 10, 60, 40, "A/gone.jpg"),      // page 6: the file is not there
		photo(4, 20, 256, 100, "A/1200.jpg"),    // pages 8-9 across the fold: listed once, on page 8
		photo(5, 10, 40, 30, "A/broken.jpg"),    // page 10: a damaged file
		text(6, 20, 20, 100, 30),                // page 12: inside the margin
		text(6, 158, 100, 140, 20),              // page 13: runs out of the right margin
		obj{spread: 7, kind: "colophon", x: 158, y: 20, w: 120, h: 60},
	)
	is, err := loadIssue(db, id)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, p := range checkIssue(is, album, nil) {
		got[fmt.Sprintf("%s@%d", p.Kind, p.Page)] = true
		if p.Kind == "photo_limit" && p.Page == 1 && p.PPI != 206 {
			t.Errorf("cover photo: %d ppi, want 206 (criterion 5)", p.PPI)
		}
		if p.Kind == "photo_no" && p.Page == 4 && p.PPI != 103 {
			t.Errorf("small photo: %d ppi, want 103 (criterion 5)", p.PPI)
		}
		if p.Kind == "text_margin" && p.Page != 13 {
			t.Errorf("text over the margin listed on page %d, want 13", p.Page)
		}
	}
	for _, want := range []string{
		"photo_limit@1", "photo_no@4", "missing@6", "no_author@7", "text_margin@13",
		"empty@2" /* see below */, "empty@5",
	} {
		if want == "empty@2" { // the inside of the cover may stay empty: no line
			if got[want] {
				t.Errorf("page 2 may stay empty, but it is listed")
			}
			continue
		}
		if !got[want] {
			t.Errorf("missing %s; got %v", want, keys(got))
		}
	}
	if got["empty@16"] || got["photo_limit@3"] || got["photo_limit@9"] || got["photo_limit@8"] && got["photo_limit@9"] {
		t.Errorf("unexpected lines: %v", keys(got))
	}
	// The photo over the fold is 256 mm wide: 1200 px over 256 mm = 119 ppi, red, once.
	if !got["photo_no@8"] || got["photo_no@9"] {
		t.Errorf("a photo across the fold should be listed once, on page 8: %v", keys(got))
	}
	// A damaged file is not "missing" and has no ppi: its own line says which file will not open.
	if !got["damaged@10"] || got["missing@10"] || got["photo_no@10"] || got["photo_limit@10"] {
		t.Errorf("damaged file: %v", keys(got))
	}
	// An author written by hand clears the line, and one in the photo data never had one.
	if got["no_author@1"] {
		t.Error("a photo with an artist in its data has no 'no author' line")
	}
	again := checkIssue(is, album, map[string]string{"A/anon.jpg": "Marco"})
	for _, p := range again {
		if p.Kind == "no_author" && p.File == "A/anon.jpg" {
			t.Error("author by hand not taken into account")
		}
	}
	// Criterion 19: a clean issue gives an empty list, never nil-pointer or noise.
	cleanDB := testDB(t)
	objs := []obj{}
	for s := 0; s < 8; s++ {
		objs = append(objs, text(s, 20, 20, 100, 20), text(s, 158, 20, 100, 20))
	}
	cid := newIssue(t, cleanDB, "ok", 16, "it", objs...)
	cis, _ := loadIssue(cleanDB, cid)
	if ps := checkIssue(cis, album, nil); len(ps) != 0 {
		t.Errorf("clean issue lists %v", ps)
	}
}

func keys(m map[string]bool) []string {
	var s []string
	for k := range m {
		s = append(s, k)
	}
	sort.Strings(s)
	return s
}

// ---- PDFs go into «Fanzine» without replacing anything (criterion 18)

func TestPublish(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.pdf")
	write(t, src, []byte("new"))
	dst := filepath.Join(dir, "out", "N – a casa – 2026-12-14 18.05.pdf")
	os.MkdirAll(filepath.Dir(dst), 0o755)
	write(t, dst, []byte("earlier"))

	var wg sync.WaitGroup
	paths := make([]string, 8)
	for i := range paths {
		wg.Add(1)
		go func() {
			defer wg.Done()
			p, err := publish(src, dst)
			if err != nil {
				t.Error(err)
			}
			paths[i] = p
		}()
	}
	wg.Wait()
	if b, _ := os.ReadFile(dst); string(b) != "earlier" {
		t.Errorf("an earlier PDF was replaced: %q", b)
	}
	slices.Sort(paths)
	if len(slices.Compact(paths)) != len(paths) {
		t.Errorf("two exports took the same name: %v", paths)
	}
	entries, _ := os.ReadDir(filepath.Dir(dst))
	if len(entries) != 9 {
		var names []string
		for _, e := range entries {
			names = append(names, e.Name())
		}
		t.Errorf("%d files in the folder, want the old one and 8 new: %v", len(entries), names) // no hidden leftovers either
	}
}

// ---- the service (criteria 10, 18, 19, 21, 22)

func pdfText(t *testing.T, pdf string, page int) string {
	out, err := exec.Command("pdftotext", "-f", fmt.Sprint(page), "-l", fmt.Sprint(page), "-layout", pdf, "-").Output()
	if err != nil {
		t.Skip("no pdftotext")
	}
	return string(out)
}

func TestExportService(t *testing.T) {
	chrome := findChrome(t)
	album := t.TempDir()
	out := filepath.Join(t.TempDir(), "Fanzine")
	for name, artist := range map[string]string{"a.jpg": "Anna Rossi", "b.jpg": "Luca Bianchi"} {
		write(t, filepath.Join(album, "Notte", name), jpegWith(1800, 1200, exifTIFF(1, artist, "2026:11:03 20:00:00")))
	}
	db := testDB(t)
	photo := func(spread int, file string) obj {
		return obj{spread: spread, kind: "photo", x: 10, y: 20, w: 120, h: 80, file: file}
	}
	nums := func() (o []obj) { // every page has its number, so nothing is empty
		for p := 1; p <= 16; p++ {
			sp, x := p/2, 10.0
			if p == 1 || p == 16 {
				sp = 0
			}
			if p == 1 || (p%2 == 1 && p != 16) {
				x = 264
			}
			o = append(o, obj{spread: sp, kind: "text", x: x, y: 182, w: 22, h: 12, body: fmt.Sprint("p", p)})
		}
		return
	}()
	mine := newIssue(t, db, "Numero 1 / Di notte", 16, "en", append(nums,
		photo(1, "Notte/a.jpg"), photo(2, "Notte/b.jpg"), photo(3, "Notte/sparita.jpg"),
		obj{spread: 7, kind: "colophon", x: 158, y: 20, w: 120, h: 50, body: "Printed at home."})...)
	other := newIssue(t, db, "Personal of someone else", 8, "it")

	now := time.Date(2026, 12, 14, 18, 5, 0, 0, time.UTC)
	s := &exportService{DB: db, Album: album, Fanzine: out, Chrome: chrome, now: func() time.Time { return now },
		Authorize: func(r *http.Request, id int64) error {
			if id == other {
				return fmt.Errorf("not yours")
			}
			return nil
		}}
	mux := http.NewServeMux()
	s.Routes(mux)
	srv := httptest.NewServer(mux)
	defer srv.Close()

	do := func(method, path, lang, ctype, body string) (int, []byte) {
		req, _ := http.NewRequest(method, srv.URL+path, strings.NewReader(body))
		if ctype != "" {
			req.Header.Set("Content-Type", ctype)
		}
		if lang != "" {
			req.AddCookie(&http.Cookie{Name: "lang", Value: lang})
		}
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		return res.StatusCode, b
	}
	base := fmt.Sprintf("/api/numero/%d", mine)

	// An issue of someone else, or one that does not exist, is "not found" in the language asked for (criterion 22).
	for _, p := range []string{fmt.Sprintf("/api/numero/%d/esporta/controlli", other), "/api/numero/999/esporta/controlli", fmt.Sprintf("/numero/%d/esporta", other)} {
		for lang, want := range map[string]string{"it": "Numero non trovato", "en": "Issue not found"} {
			if code, b := do("GET", p, lang, "", ""); code != 404 || !strings.Contains(string(b), want) {
				t.Errorf("%s in %s: %d %s", p, lang, code, b)
			}
		}
	}
	if code, b := do("GET", fmt.Sprintf("/numero/%d/esporta", mine), "", "", ""); code != 200 || !bytes.Contains(b, []byte("esporta.js")) {
		t.Errorf("page: %d", code)
	}

	// The list: the missing photo (criterion 21), no author for nobody (the photos carry theirs).
	var chk checksReply
	code, b := do("GET", base+"/esporta/controlli", "", "", "")
	if err := json.Unmarshal(b, &chk); err != nil || code != 200 {
		t.Fatalf("checks: %d %s", code, b)
	}
	if len(chk.Problems) != 1 || chk.Problems[0].Kind != "missing" || chk.Problems[0].File != "Notte/sparita.jpg" || chk.Problems[0].Page != 6 {
		t.Errorf("problems: %+v", chk.Problems)
	}

	// A form on another site cannot start an export, and a wrong kind does nothing.
	if code, _ := do("POST", base+"/esporta", "", "text/plain", `{"kind":"home"}`); code != 400 {
		t.Errorf("text/plain: %d, want 400", code)
	}
	if code, _ := do("POST", base+"/esporta", "", "application/json", `{"kind":"x"}`); code != 400 {
		t.Errorf("kind x: %d, want 400", code)
	}

	// A casa, twice: the second does not replace the first (criterion 18). The issue is in English, so the name is too.
	type reply struct{ Name, Kind, URL string }
	var first, second reply
	code, b = do("POST", base+"/esporta", "", "application/json", `{"kind":"home"}`)
	json.Unmarshal(b, &first)
	if code != 200 || first.Name != "Numero 1 - Di notte – at home – 2026-12-14 18.05.pdf" {
		t.Fatalf("first export: %d %s", code, b)
	}
	sum := func(p string) [32]byte { b, _ := os.ReadFile(p); return sha256.Sum256(b) }
	before := sum(filepath.Join(out, first.Name))
	code, b = do("POST", base+"/esporta", "", "application/json", `{"kind":"home"}`)
	json.Unmarshal(b, &second)
	if code != 200 || second.Name != "Numero 1 - Di notte – at home – 2026-12-14 18.05 (2).pdf" {
		t.Fatalf("second export: %d %s", code, b)
	}
	if sum(filepath.Join(out, first.Name)) != before {
		t.Error("the first PDF changed")
	}
	// Nothing but the PDFs in the folder: no half-written leftovers.
	if es, _ := os.ReadDir(out); len(es) != 2 {
		t.Errorf("%d files in Fanzine, want 2", len(es))
	}
	// The colophon (criterion 10) and the placeholder of the missing photo are in the PDF.
	// Page 15 is the left of face 2 (face 1 is 16 | 1, face 2 is 2 | 15): the right half; use the whole face.
	face := pdfText(t, filepath.Join(out, first.Name), 2)
	for _, want := range []string{"Photos by Anna Rossi and Luca Bianchi.", "Albums: Notte (November 2026).", "Printed at home."} {
		if !strings.Contains(face, want) {
			t.Errorf("colophon on face 2 lacks %q:\n%s", want, face)
		}
	}
	if face = pdfText(t, filepath.Join(out, first.Name), 6); !strings.Contains(face, "Photo missing") || !strings.Contains(face, "Notte/sparita.jpg") {
		t.Errorf("no placeholder for the missing photo on face 6:\n%s", face)
	}

	// Download: what this issue wrote, and nothing else of the folder.
	code, got := do("GET", first.URL, "", "", "")
	if want, _ := os.ReadFile(filepath.Join(out, first.Name)); code != 200 || !bytes.Equal(got, want) {
		t.Errorf("download: %d, %d bytes, want %d", code, len(got), len(want))
	}
	write(t, filepath.Join(out, "segreto.pdf"), []byte("%PDF other issue"))
	for _, p := range []string{base + "/esporta/file/segreto.pdf", base + "/esporta/file/..%2Fsegreto.pdf", fmt.Sprintf("/api/numero/%d/esporta/file/x.pdf", other)} {
		if code, _ := do("GET", p, "", "", ""); code != 404 {
			t.Errorf("%s: %d, want 404", p, code)
		}
	}

	// In copisteria: 16 pages with the name of the shop kind.
	code, b = do("POST", base+"/esporta", "it", "application/json", `{"kind":"shop"}`)
	var shop reply
	json.Unmarshal(b, &shop)
	if code != 200 || !strings.Contains(shop.Name, "copy shop") {
		t.Fatalf("shop: %d %s", code, b)
	}

	// An author by hand (decision 39): only for a photo of this issue; it changes the colophon.
	put := func(file, name string) int {
		body, _ := json.Marshal(map[string]string{"file": file, "name": name})
		c, _ := do("PUT", base+"/autori", "", "application/json", string(body))
		return c
	}
	if c := put("Notte/other.jpg", "X"); c != 400 {
		t.Errorf("author of a photo not in the issue: %d, want 400", c)
	}
	if c := put("../x.jpg", "X"); c != 400 {
		t.Errorf("author of a photo outside the album: %d, want 400", c)
	}
	if c := put("Notte/a.jpg", "Mallory"); c != 400 { // its Artist tag already says Anna Rossi
		t.Errorf("author over the Artist tag: %d, want 400", c)
	}
	if c := put("Notte/sparita.jpg", "Maria\x00Neri"); c != 400 {
		t.Errorf("author with a control character: %d, want 400", c)
	}
	if c := put("Notte/sparita.jpg", "  Maria   Neri "); c != 204 {
		t.Errorf("author by hand: %d", c)
	}
	m, _ := loadAuthors(db)
	if m["Notte/sparita.jpg"] != "Maria Neri" {
		t.Errorf("stored %q", m["Notte/sparita.jpg"])
	}
	// Once per file (39): neither changed nor cleared afterwards.
	for _, name := range []string{"Mallory", ""} {
		if c := put("Notte/sparita.jpg", name); c != 400 {
			t.Errorf("author %q over a chosen one: %d, want 400", name, c)
		}
	}
	if m, _ = loadAuthors(db); m["Notte/sparita.jpg"] != "Maria Neri" {
		t.Errorf("author changed: %v", m)
	}
}

// A name of 80 wide characters is 240 bytes: longer than a file name may be.
// The export must cut it, and a name the folder refuses must be an error, never a loop.
func TestPublishLongNameAndMode(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.pdf")
	write(t, src, []byte("%PDF"))
	out := filepath.Join(dir, "Fanzine")
	os.MkdirAll(out, 0o755)

	long := cleanName(strings.Repeat("語", 100))
	name := cutBytes(long, 120)
	if len(name) > 120 || !utf8.ValidString(name) {
		t.Fatalf("cutBytes gave %d bytes, valid=%v", len(name), utf8.ValidString(name))
	}
	got, err := publish(src, filepath.Join(out, name+" – a casa – 2026-12-14 18.05.pdf"))
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(got); err != nil || st.Mode().Perm() != 0o644 {
		t.Errorf("published PDF: %v, %v; want mode 0644", st, err)
	}

	done := make(chan error, 1)
	go func() {
		_, err := publish(src, filepath.Join(out, long+strings.Repeat("語", 40)+".pdf")) // over 255 bytes
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil {
			t.Error("a name over 255 bytes was accepted")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("publish does not return for a name the folder refuses")
	}
}

func TestCleanNameFormatChars(t *testing.T) {
	if got := cleanName("Ana\u202eBo\u200bb"); got != "Ana Bo b" {
		t.Errorf("cleanName kept direction or zero-width marks: %q", got)
	}
}

// An album whose folder is gone has no date: its name is listed alone, after the dated ones.
func TestColophonUndatedAlbum(t *testing.T) {
	d := time.Date(2026, 1, 5, 0, 0, 0, 0, time.UTC)
	got := colophonBody("it", nil, map[string]time.Time{"Roma": {}, "Mare": d}, "")
	if want := "Album: Mare (gennaio 2026), Roma."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
