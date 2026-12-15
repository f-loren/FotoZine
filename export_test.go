package main

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"golang.org/x/image/tiff"
)

// Set FOTOZINE_OUT to a folder to keep the PDFs (for the folding test at home).

func findChrome(t *testing.T) string {
	for _, c := range []string{os.Getenv("FOTOZINE_CHROME"), "chromium", "chromium-browser", "google-chrome"} {
		if p, err := exec.LookPath(c); c != "" && err == nil {
			return p
		}
	}
	t.Skip("no Chromium")
	return ""
}

// testPhoto draws a circle on a colour gradient with a grid every 10% of the width,
// so a stretched photo or a wrong crop shows at a glance.
func testPhoto(w, h int, set func(x, y int, r, g, b float64)) {
	cx, cy, rad := float64(w)/2, float64(h)/2, float64(min(w, h))*0.4
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b := float64(x)/float64(w), float64(y)/float64(h), 0.6
			d := math.Hypot(float64(x)-cx, float64(y)-cy)
			if math.Abs(d-rad) < float64(w)/150 || x%(w/10) < 3 || y%(w/10) < 3 {
				r, g, b = 0.05, 0.05, 0.05
			}
			set(x, y, r, g, b)
		}
	}
}

func writePhotos(t testing.TB, dir string, big bool) {
	w, h := 3000, 2000
	if big {
		w, h = 6000, 4000 // a 24-megapixel camera
	}
	rgb := image.NewRGBA(image.Rect(0, 0, w, h))
	testPhoto(w, h, func(x, y int, r, g, b float64) {
		rgb.Set(x, y, color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255})
	})
	save := func(name string, enc func(*os.File) error) {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := enc(f); err != nil {
			t.Fatal(err)
		}
	}
	save("orizzontale.png", func(f *os.File) error { return png.Encode(f, rgb) })
	vert := image.NewRGBA(image.Rect(0, 0, h, w))
	testPhoto(h, w, func(x, y int, r, g, b float64) {
		vert.Set(x, y, color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255})
	})
	save("verticale.jpg", func(f *os.File) error { return jpeg.Encode(f, vert, &jpeg.Options{Quality: 90}) })

	// 16-bit RGB TIFF, like a film scan: 5000 × 3500 × 6 bytes ≈ 105 MB.
	sw, sh := 1500, 1000
	if big {
		sw, sh = 5000, 3500
	}
	scan := image.NewRGBA64(image.Rect(0, 0, sw, sh))
	testPhoto(sw, sh, func(x, y int, r, g, b float64) {
		scan.Set(x, y, color.RGBA64{uint16(r * 65535), uint16(g * 65535), uint16(b * 65535), 65535})
	})
	save("scansione-16bit.tif", func(f *os.File) error { return tiff.Encode(f, scan, nil) })
}

func seed(t testing.TB, dbPath, sqlFile string) {
	db, err := openDB(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	q, err := os.ReadFile(sqlFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(string(q)); err != nil {
		t.Fatal(err)
	}
}

// bigNumbers returns the page numbers (the 30 pt words) on one PDF page, left to right.
func bigNumbers(t *testing.T, pdf string, page int) string {
	out, err := exec.Command("pdftotext", "-f", fmt.Sprint(page), "-l", fmt.Sprint(page), "-bbox", pdf, "-").Output()
	if err != nil {
		t.Skip("no pdftotext")
	}
	re := regexp.MustCompile(`xMin="([\d.]+)" yMin="([\d.]+)" xMax="[\d.]+" yMax="([\d.]+)">(\d+)<`)
	type word struct {
		x float64
		s string
	}
	var ws []word
	for _, m := range re.FindAllStringSubmatch(string(out), -1) {
		x, _ := strconv.ParseFloat(m[1], 64)
		y0, _ := strconv.ParseFloat(m[2], 64)
		y1, _ := strconv.ParseFloat(m[3], 64)
		if y1-y0 > 20 {
			ws = append(ws, word{x, m[4]})
		}
	}
	sort.Slice(ws, func(i, j int) bool { return ws[i].x < ws[j].x })
	var ss []string
	for _, w := range ws {
		ss = append(ss, w.s)
	}
	return strings.Join(ss, " ")
}

// pixelAt renders one PDF page at 50 dpi and returns the colour at x, y mm.
func pixelAt(t *testing.T, pdf string, page int, x, y float64) color.RGBA {
	base := filepath.Join(t.TempDir(), "p")
	if err := exec.Command("pdftoppm", "-r", "50", "-f", fmt.Sprint(page), "-l", fmt.Sprint(page), "-singlefile", "-png", pdf, base).Run(); err != nil {
		t.Skip("no pdftoppm")
	}
	f, err := os.Open(base + ".png")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return color.RGBAModel.Convert(img.At(int(x/25.4*50), int(y/25.4*50))).(color.RGBA)
}

// withOrientation puts an EXIF APP1 segment with the given orientation after the SOI of a JPEG.
func withOrientation(jpg []byte, o byte) []byte {
	tiffHdr := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, 0, o, 0, 0, 0, 0, 0, 0}
	seg := append([]byte("Exif\x00\x00"), tiffHdr...)
	app1 := append([]byte{0xFF, 0xE1, 0, byte(len(seg) + 2)}, seg...)
	return append(append(append([]byte{}, jpg[:2]...), app1...), jpg[2:]...)
}

func TestPhotoPrep(t *testing.T) {
	dir := t.TempDir()
	// A landscape camera file marked "turn a quarter clockwise" (EXIF 6) is a portrait photo.
	img := image.NewRGBA(image.Rect(0, 0, 60, 40))
	draw.Draw(img, image.Rect(0, 0, 10, 40), image.Black, image.Point{}, draw.Src) // black left edge
	draw.Draw(img, image.Rect(10, 0, 60, 40), image.White, image.Point{}, draw.Src)
	var buf bytes.Buffer
	jpeg.Encode(&buf, img, nil)
	src := filepath.Join(dir, "cam.jpg")
	os.WriteFile(src, withOrientation(buf.Bytes(), 6), 0o644)
	if o := orientation(src); o != 6 {
		t.Fatalf("orientation = %d, want 6", o)
	}
	dst := filepath.Join(dir, "out.jpg")
	if err := reducePhoto(src, dst, 1000); err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(dst)
	out, err := jpeg.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if b := out.Bounds(); b.Dx() != 40 || b.Dy() != 60 {
		t.Fatalf("turned photo is %v, want 40 × 60", b)
	}
	if r, _, _, _ := out.At(20, 2).RGBA(); r > 0x4000 { // black edge now on top
		t.Errorf("top of turned photo is not black")
	}
	// Reduced too (it is turned after reducing): 20 px wide, still portrait, still black on top.
	if err := reducePhoto(src, dst, 20/printPPI*25.4); err != nil {
		t.Fatal(err)
	}
	f, _ = os.Open(dst)
	out, err = jpeg.Decode(f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if b := out.Bounds(); b.Dx() != 20 || b.Dy() != 30 {
		t.Fatalf("reduced turned photo is %v, want 20 × 30", b)
	}
	if r, _, _, _ := out.At(10, 1).RGBA(); r > 0x4000 {
		t.Errorf("top of the reduced turned photo is not black")
	}
	if r, _, _, _ := out.At(10, 25).RGBA(); r < 0xc000 {
		t.Errorf("bottom of the reduced turned photo is not white")
	}

	// A transparent PNG prints on white, not black.
	clear := image.NewNRGBA(image.Rect(0, 0, 20, 20))
	pf, _ := os.Create(filepath.Join(dir, "clear.png"))
	png.Encode(pf, clear)
	pf.Close()
	if err := reducePhoto(filepath.Join(dir, "clear.png"), dst, 1000); err != nil {
		t.Fatal(err)
	}
	f, _ = os.Open(dst)
	out, _ = jpeg.Decode(f)
	f.Close()
	if r, _, _, _ := out.At(10, 10).RGBA(); r < 0xF000 {
		t.Errorf("transparent PNG became %v, want white", out.At(10, 10))
	}
}

func TestFreePath(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "Numero – a casa – 2026-12-14 18.05.pdf")
	if freePath(p) != p {
		t.Fatal("free name changed")
	}
	os.WriteFile(p, nil, 0o644)
	p2 := freePath(p)
	os.WriteFile(p2, nil, 0o644)
	if got := filepath.Base(freePath(p)); got != "Numero – a casa – 2026-12-14 18.05 (3).pdf" {
		t.Errorf("third export named %q", got)
	}
}

func TestBookletOrder(t *testing.T) {
	got := fmt.Sprint(bookletOrder(16))
	if want := "[[16 1] [2 15] [14 3] [4 13] [12 5] [6 11] [10 7] [8 9]]"; got != want {
		t.Errorf("bookletOrder(16) = %s, want %s", got, want)
	}
	if got := fmt.Sprint(bookletOrder(8)); got != "[[8 1] [2 7] [6 3] [4 5]]" {
		t.Errorf("bookletOrder(8) = %s", got)
	}
}

func TestPageOf(t *testing.T) {
	is := &issue{Pages: 16}
	for p, want := range map[int][2]int{1: {0, 1}, 16: {0, 0}, 2: {1, 0}, 3: {1, 1}, 8: {4, 0}, 9: {4, 1}, 15: {7, 1}} {
		if sp, side := is.pageOf(p); sp != want[0] || side != want[1] {
			t.Errorf("page %d: spread %d side %d, want %v", p, sp, side, want)
		}
	}
}

func TestExport(t *testing.T) {
	chrome := findChrome(t)
	dir := t.TempDir()
	writePhotos(t, dir, false)
	db := filepath.Join(dir, "fotozine.db")
	seed(t, db, "prova/numero.sql")
	out := os.Getenv("FOTOZINE_OUT")
	if out == "" {
		out = dir
	}
	d, _ := openDB(db)
	is, err := loadIssue(d, 1)
	d.Close()
	if err != nil {
		t.Fatal(err)
	}
	home, shop, err := (&exporter{album: dir, chrome: chrome}).export(context.Background(), is, out, time.Now())
	if err != nil {
		t.Fatal(err)
	}

	// At home: 4 A4 sheets, 8 landscape faces; sheet 1 front is 16 | 1, back 2 | 15.
	dims, err := api.PageDimsFile(context.Background(), home)
	if err != nil {
		t.Fatal(err)
	}
	if len(dims) != 8 || math.Abs(dims[0].Width-841.89) > 1 || math.Abs(dims[0].Height-595.28) > 1 {
		t.Fatalf("home: %d faces, first %v, want 8 A4 landscape", len(dims), dims[0])
	}
	for i, want := range bookletOrder(16) {
		if got := bigNumbers(t, home, i+1); got != fmt.Sprintf("%d %d", want[0], want[1]) {
			t.Errorf("home face %d: %q, want %v", i+1, got, want)
		}
	}

	// Face 4 is 4 | 13; the photo to the bleed on page 13 must stop at the fold,
	// so page 4 is white below its own photo (Chromium once let it spill over).
	if c := pixelAt(t, home, 4, 100, 185); c != (color.RGBA{255, 255, 255, 255}) {
		t.Errorf("home face 4 at 100, 185 mm: %v, want white", c)
	}

	// Copy shop: 16 pages of 148 × 210 mm plus bleed and slug, in order, text selectable.
	dims, err = api.PageDimsFile(context.Background(), shop)
	if err != nil {
		t.Fatal(err)
	}
	wantW, wantH := (148.0+20)/25.4*72, (210.0+20)/25.4*72
	if len(dims) != 16 || math.Abs(dims[0].Width-wantW) > 1 || math.Abs(dims[0].Height-wantH) > 1 {
		t.Fatalf("shop: %d pages, first %v, want 16 of %.1f × %.1f pt", len(dims), dims[0], wantW, wantH)
	}
	for p := 1; p <= 16; p++ {
		if got := bigNumbers(t, shop, p); got != fmt.Sprint(p) {
			t.Errorf("shop page %d shows %q", p, got)
		}
	}
	// Fonts as TrueType: Type 3 fonts (what Chromium makes of variable fonts) trouble copy shops.
	if f, err := exec.Command("pdffonts", shop).Output(); err == nil && strings.Contains(string(f), "Type 3") {
		t.Errorf("shop PDF has Type 3 fonts:\n%s", f)
	}
	t.Logf("PDFs in %s", out)
}

// TestTextColour: a white text (decision 45) is drawn white in the PDF, a title at a free size is still selectable text.
func TestTextColour(t *testing.T) {
	chrome := findChrome(t)
	var lum [2]float64 // the cover title in black, then in white
	for i, colour := range []string{"black", "white"} {
		dir := t.TempDir()
		writePhotos(t, dir, false)
		db := filepath.Join(dir, "fotozine.db")
		seed(t, db, "prova/numero.sql")
		d, _ := openDB(db)
		if _, err := d.Exec(`UPDATE object SET size = 48, color = ? WHERE body = 'Numero di prova'`, colour); err != nil {
			t.Fatal(err)
		}
		is, err := loadIssue(d, 1)
		d.Close()
		if err != nil {
			t.Fatal(err)
		}
		_, shop, err := (&exporter{album: dir, chrome: chrome}).export(context.Background(), is, dir, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command("pdftotext", "-f", "1", "-l", "1", shop, "-").Output(); err == nil && !strings.Contains(string(out), "Numero di prova") {
			t.Errorf("%s title is not selectable text: %q", colour, out)
		}
		// mean brightness of the strip where the title is (page 1 is the right page: x 10 to 138 mm, y 20 to 40 mm,
		// plus the 10 mm of bleed and slug around the page), rendered once
		base := filepath.Join(dir, "p")
		if err := exec.Command("pdftoppm", "-r", "50", "-f", "1", "-l", "1", "-singlefile", "-png", shop, base).Run(); err != nil {
			t.Skip("no pdftoppm")
		}
		f, _ := os.Open(base + ".png")
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		n := 0.0
		for y := 30.0; y < 50; y += 1 {
			for x := 22.0; x < 148; x += 1 {
				c := color.RGBAModel.Convert(img.At(int(x/25.4*50), int(y/25.4*50))).(color.RGBA)
				lum[i] += float64(c.R) + float64(c.G) + float64(c.B)
				n++
			}
		}
		lum[i] /= n
	}
	if lum[1] <= lum[0]+1 {
		t.Errorf("white title is not lighter than the black one: black %.1f, white %.1f", lum[0], lum[1])
	}
}

// TestTiming is the second test of the first slice: 24 pages, 40 photos from a
// 24-megapixel camera plus a 105 MB 16-bit scan. Run with FOTOZINE_TIMING=1.
func TestTiming(t *testing.T) {
	if os.Getenv("FOTOZINE_TIMING") == "" {
		t.Skip("set FOTOZINE_TIMING=1")
	}
	chrome := findChrome(t)
	dir := t.TempDir()
	writePhotos(t, dir, true)

	start := time.Now()
	if err := reducePhoto(filepath.Join(dir, "scansione-16bit.tif"), filepath.Join(dir, "scan.jpg"), 148); err != nil {
		t.Fatal(err)
	}
	t.Logf("16-bit TIFF %d MB → JPEG for 148 mm: %s", fileMB(dir, "scansione-16bit.tif"), time.Since(start).Round(time.Millisecond))

	// 40 distinct camera files: copies of the two big photos under 40 names.
	var q strings.Builder
	q.WriteString("INSERT INTO issue (id, name, pages) VALUES (1, 'Tempi', 24);\n")
	for pos := 0; pos < 12; pos++ {
		fmt.Fprintf(&q, "INSERT INTO spread (issue_id, pos) VALUES (1, %d);\n", pos)
	}
	for i := 0; i < 40; i++ {
		src := []string{"verticale.jpg", "orizzontale.png"}[i%2]
		name := fmt.Sprintf("foto-%02d%s", i, filepath.Ext(src))
		if err := os.Link(filepath.Join(dir, src), filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
		pos, x := i%12, []float64{10, 158, 30, 180}[i/12]
		fmt.Fprintf(&q, "INSERT INTO object (spread_id, kind, x, y, w, h, file) VALUES (%d, 'photo', %g, 20, 100, 130, '%s');\n", pos+1, x, name)
	}
	q.WriteString("INSERT INTO object (spread_id, kind, x, y, w, h, file) VALUES (5, 'photo', 148, -3, 151, 216, 'scansione-16bit.tif');\n")
	sqlFile := filepath.Join(dir, "tempi.sql")
	os.WriteFile(sqlFile, []byte(q.String()), 0o644)
	db := filepath.Join(dir, "fotozine.db")
	seed(t, db, sqlFile)
	d, _ := openDB(db)
	is, err := loadIssue(d, 1)
	d.Close()
	if err != nil {
		t.Fatal(err)
	}
	start = time.Now()
	home, shop, err := (&exporter{album: dir, chrome: chrome}).export(context.Background(), is, dir, start)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("24 pages, 40 photos + scan: %s; home %d MB, shop %d MB", time.Since(start).Round(time.Millisecond),
		fileMB("", home), fileMB("", shop))
}

func fileMB(dir, name string) int64 {
	st, err := os.Stat(filepath.Join(dir, name))
	if err != nil {
		return -1
	}
	return st.Size() >> 20
}

// TestColourProfile: a scan saved in Adobe RGB keeps its profile in the reduced
// JPEG, so Chromium converts its colours (they came out dull when it was dropped).
// testdata/scansione-adobe-rgb.tif is a corner of a public-domain Library of
// Congress scan (fsac 1a35377), saved at 16 bits with a CC0 Adobe RGB profile.
func TestColourProfile(t *testing.T) {
	src := "testdata/scansione-adobe-rgb.tif"
	icc, err := iccProfile(src)
	if err != nil || len(icc) != 480 || string(icc[36:40]) != "acsp" {
		t.Fatalf("profile of %s: %d bytes, %v", src, len(icc), err)
	}
	dst := filepath.Join(t.TempDir(), "out.jpg")
	if err := reducePhoto(src, dst, 1000); err != nil {
		t.Fatal(err)
	}
	if got, err := iccProfile(dst); err != nil || !bytes.Equal(got, icc) {
		t.Fatalf("reduced JPEG has %d bytes of profile (%v), want the scan's %d", len(got), err, len(icc))
	}
	if _, err := jpeg.Decode(bytes.NewReader(mustRead(t, dst))); err != nil {
		t.Fatalf("JPEG with profile does not decode: %v", err)
	}
	// A profile longer than one JPEG segment is split and joined back whole.
	big := bytes.Repeat([]byte("0123456789"), 15000)
	var buf bytes.Buffer
	jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 8, 8)), nil)
	os.WriteFile(dst, withICC(buf.Bytes(), big), 0o644)
	if got, _ := iccProfile(dst); !bytes.Equal(got, big) {
		t.Fatalf("150 kB profile came back as %d bytes", len(got))
	}
	// Broken chunk numbers (0, or a missing chunk) mean no profile, not a panic.
	bad := withICC(buf.Bytes(), big)
	bad[2+4+12] = 0
	os.WriteFile(dst, bad, 0o644)
	if got, err := iccProfile(dst); got != nil || err != nil {
		t.Errorf("chunk 0: %d bytes, %v; want no profile", len(got), err)
	}
	bad[2+4+12] = 2 // first chunk now claims to be the second: chunk 1 is missing
	os.WriteFile(dst, bad, 0o644)
	if got, _ := iccProfile(dst); got != nil {
		t.Errorf("missing chunk: %d bytes, want no profile", len(got))
	}
}

func mustRead(t *testing.T, path string) []byte {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
