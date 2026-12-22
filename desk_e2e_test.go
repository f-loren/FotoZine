package main

import (
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// The desk in a real browser (test/desk.e2e.mjs, Playwright) on a test issue; afterwards the PDFs of the same
// issue are compared with what the screen showed (criteria 6, 9, 15 and 23). Skipped without node, Playwright
// or Chromium. FOTOZINE_CHROME points to the Chromium binary; FOTOZINE_SERVE=1 only starts the fixture and waits,
// to look at the page by hand.

// deskFixture is the issue of prova/numero.sql with a tray, plus three more issues: 2 has 24 pages and long
// names, 3 is empty with an empty tray, 4 has exactly 20 photos on the tray.
func deskFixture(t *testing.T) *deskEnv {
	e := newDesk(t, "prova/numero.sql")
	jpg := func(name string, w, h int) {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		testPhoto(w, h, func(x, y int, r, g, b float64) {
			img.Set(x, y, color.RGBA{uint8(r * 255), uint8(g * 255), uint8(b * 255), 255})
		})
		p := filepath.Join(e.album, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		f, err := os.Create(p)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		jpeg.Encode(f, img, &jpeg.Options{Quality: 85})
	}
	long := "Uscita di notte con il gruppo al porto vecchio/IMG_20260111_223045_HDR_PANO_finale_versione_definitiva_2.jpg"
	jpg("foto-1200.jpg", 1200, 800)
	jpg("foto-600.jpg", 600, 400)
	jpg("Foto d'argento 🌙.jpg", 800, 533)
	jpg(long, 1000, 667)
	if os.Getenv("FOTOZINE_BIG") != "" { // a 20 megapixel photo, slow to make: only when asked
		jpg("grande-20mp.jpg", 5472, 3648)
	}
	for i := 1; i <= 20; i++ {
		jpg(fmt.Sprintf("f%02d.jpg", i), 300, 200)
	}
	e.tray("orizzontale.png", "verticale.jpg", "scansione-16bit.tif", "foto-1200.jpg", "foto-600.jpg", "Foto d'argento 🌙.jpg", "sparita.jpg")
	for _, q := range []string{
		`INSERT INTO issue (id, name, pages) VALUES (2, 'Numero 2 · Uscita di notte con il gruppo al porto vecchio, tema «Finestre», edizione speciale per la mostra di primavera', 24)`,
		`INSERT INTO issue (id, name, pages) VALUES (3, 'Vuoto', 16)`,
		`INSERT INTO issue (id, name, pages) VALUES (4, 'Venti foto', 16)`,
	} {
		e.sql(q)
	}
	if os.Getenv("FOTOZINE_BIG") != "" {
		e.sql(`INSERT INTO tray (issue_id, file, added) VALUES (1, 'grande-20mp.jpg', 99)`)
	}
	e.sql(`INSERT INTO tray (issue_id, file, added) VALUES (2, ?, 0)`, long)
	e.sql(`INSERT INTO tray (issue_id, file, added) VALUES (2, 'orizzontale.png', 1)`)
	for i := 1; i <= 20; i++ {
		e.sql(`INSERT INTO tray (issue_id, file, added) VALUES (4, ?, ?)`, fmt.Sprintf("f%02d.jpg", i), i)
	}
	e.sql(`INSERT INTO issue (id, name, pages) VALUES (5, 'Colofone', 16)`) // for the colophon's free line
	e.do("GET", "/api/numero/5", "Setup", nil)                              // makes the spreads
	e.sql(`INSERT INTO object (spread_id, kind, x, y, w, h, body, font, size, auto)
		VALUES ((SELECT id FROM spread WHERE issue_id = 5 AND pos = 7), 'colophon', 158, 20, 128, 10, '', 'serif', 9, 1)`)
	return e
}

// needNode gives the Chromium to use. A missing piece skips the browser tests, unless FOTOZINE_REQUIRE_BROWSER is set
// (as in a run that must prove the desk): then it is a failure, so that nothing passes by not having run.
func needNode(t *testing.T) (chrome string) {
	t.Helper()
	if _, err := exec.LookPath("node"); err != nil {
		missing(t, "no node")
	}
	if err := exec.Command("node", "-e", "require('playwright')").Run(); err != nil {
		missing(t, "no Playwright")
	}
	for _, c := range []string{os.Getenv("FOTOZINE_CHROME"), "chromium", "chromium-browser", "google-chrome"} {
		if _, err := exec.LookPath(c); c != "" && err == nil {
			return findChrome(t)
		}
	}
	missing(t, "no Chromium")
	return ""
}

func missing(t *testing.T, what string) {
	t.Helper()
	if os.Getenv("FOTOZINE_REQUIRE_BROWSER") != "" {
		t.Fatalf("%s, and FOTOZINE_REQUIRE_BROWSER is set: the browser tests must run", what)
	}
	t.Skip(what)
}

func TestDeskServe(t *testing.T) {
	if os.Getenv("FOTOZINE_SERVE") == "" {
		t.Skip("set FOTOZINE_SERVE=1 to keep the fixture running")
	}
	e := deskFixture(t)
	fmt.Println("SERVING", e.srv.URL)
	time.Sleep(2 * time.Hour)
}

func TestDeskBrowser(t *testing.T) {
	chrome := needNode(t)
	e := deskFixture(t)
	out := os.Getenv("FOTOZINE_OUT")
	if out == "" {
		out = t.TempDir()
	}
	cmd := exec.Command("node", "--test", "--test-concurrency=1", "test/desk.e2e.mjs")
	cmd.Env = append(os.Environ(), "FOTOZINE_BASE="+e.srv.URL, "FOTOZINE_OUT="+out, "FOTOZINE_CHROME="+chrome)
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser run failed:\n%s", b)
	} else if testing.Verbose() {
		t.Logf("%s", b)
	}

	is, err := loadIssue(e.db, 1)
	if err != nil {
		t.Fatal(err)
	}
	home, shop, err := (&exporter{album: e.album, chrome: chrome}).export(context.Background(), is, out, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	pdfText := func(pdf string, page int, args ...string) string {
		a := append([]string{"-f", fmt.Sprint(page), "-l", fmt.Sprint(page)}, args...)
		b, err := exec.Command("pdftotext", append(a, pdf, "-")...).Output()
		if err != nil {
			missing(t, "no pdftotext")
		}
		return string(b)
	}

	// 23: the five-line text wraps on the same words on the screen and in the PDF.
	t.Run("23 righe del testo", func(t *testing.T) {
		var r struct {
			Page  int
			Lines []string
		}
		readFileJSON(t, filepath.Join(out, "righe-23.json"), &r)
		screen := r.Lines
		if len(screen) != 5 {
			t.Fatalf("on screen %d lines, want 5: %q", len(screen), screen)
		}
		word := regexp.MustCompile(`xMin="[\d.]+" yMin="([\d.]+)" xMax="[\d.]+" yMax="[\d.]+">([^<]*)<`)
		type line struct {
			y float64
			w []string
		}
		var lines []line
		for _, m := range word.FindAllStringSubmatch(pdfText(shop, r.Page, "-bbox"), -1) {
			y, _ := strconv.ParseFloat(m[1], 64)
			if n := len(lines); n > 0 && math.Abs(lines[n-1].y-y) < 2 {
				lines[n-1].w = append(lines[n-1].w, m[2])
			} else {
				lines = append(lines, line{y, []string{m[2]}})
			}
		}
		var pdf []string
		for _, l := range lines {
			pdf = append(pdf, strings.Join(l.w, " "))
		}
		for i := 0; i+len(screen) <= len(pdf); i++ {
			if reflect.DeepEqual(pdf[i:i+len(screen)], screen) {
				return
			}
		}
		t.Errorf("screen lines %q are not a run of the PDF lines %q", screen, pdf)
	})

	// 9: the text of the pages can be selected and copied (it is text in the PDF, not an image).
	t.Run("9 testo selezionabile", func(t *testing.T) {
		for _, p := range []string{"Un testo di cinque righe", "Didascalia a 9 punti"} {
			if !strings.Contains(strings.Join(strings.Fields(pdfText(shop, 2)+" "+pdfText(shop, 3)), " "), p) { // spread 1 = pages 2 and 3
				t.Errorf("the PDF text does not contain %q", p)
			}
		}
	})

	// 9, again: what was written in the browser (not a seeded text) is text in the PDF, on page 12 (spread 6).
	t.Run("9 testo scritto nel browser", func(t *testing.T) {
		got := strings.Join(strings.Fields(pdfText(shop, 12)), " ")
		if !strings.Contains(got, "Da qui e basta") {
			t.Errorf("page 12 of the PDF has %q, want the text written on the desk", got)
		}
	})

	// 15: the print guides are only on the screen.
	t.Run("15 guide fuori dal PDF", func(t *testing.T) {
		for _, pdf := range []string{home, shop} {
			all := pdfText(pdf, 1) + pdfText(pdf, 2)
			for _, w := range []string{"Abbondanza", "Margine sicuro", "Piega"} {
				if strings.Contains(all, w) {
					t.Errorf("%s has the guide label %q", filepath.Base(pdf), w)
				}
			}
		}
	})

	// 6: a circle in a frame widened on one side only is still a circle, on screen and in the PDF.
	t.Run("6 cerchio", func(t *testing.T) {
		var g struct {
			Spread     int
			X, Y, W, H float64 // the frame, mm from the corner of the spread
		}
		readFileJSON(t, filepath.Join(out, "cerchio-6.json"), &g)
		screen := readPNG(t, filepath.Join(out, "cerchio-6.png"))
		sw, sh := ringSize(screen)
		if r := sw / sh; r < 0.96 || r > 1.04 {
			t.Errorf("on screen the circle is %.0f × %.0f px (ratio %.3f)", sw, sh, r)
		}
		// the shop PDF: page n of 16, spread k has pages 2k and 2k+1; 10 mm of bleed and slug around the page
		page, local := 2*g.Spread, g.X
		if g.X >= 148 {
			page, local = 2*g.Spread+1, g.X-148
		}
		base := filepath.Join(t.TempDir(), "p")
		if err := exec.Command("pdftoppm", "-r", "200", "-f", fmt.Sprint(page), "-l", fmt.Sprint(page), "-singlefile", "-png", shop, base).Run(); err != nil {
			missing(t, "no pdftoppm")
		}
		ppm := 200 / 25.4
		pg := readPNG(t, base+".png")
		crop := pg.(interface {
			SubImage(image.Rectangle) image.Image
		}).SubImage(image.Rect(int((10+local)*ppm), int((10+g.Y)*ppm), int((10+local+g.W)*ppm), int((10+g.Y+g.H)*ppm)))
		pw, ph := ringSize(crop)
		if r := pw / ph; r < 0.96 || r > 1.04 {
			t.Errorf("in the PDF the circle is %.0f × %.0f px (ratio %.3f)", pw, ph, r)
		}
		// the same size on both: 0.8 of the short side of the photo (2000 px) at 0.03 mm per pixel = 48 mm
		if mm := pw / ppm; mm < 46 || mm > 50 {
			t.Errorf("the circle in the PDF is %.1f mm wide, want 48", mm)
		}
	})
}

func readFileJSON(t *testing.T, path string, v any) {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("the browser run left no %s: %v", filepath.Base(path), err)
	}
	if err := json.Unmarshal(b, v); err != nil {
		t.Fatal(err)
	}
}

func readPNG(t *testing.T, path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		t.Fatal(err)
	}
	return img
}

// ringSize is the width and height of the dark ring of the test circle, measured near the centre of the image
// (the centre of the circle): along the middle row and the middle column the ring is crossed twice by a dark run
// as wide as the ring is thick; the grid lines of the photo are dark too but a fraction as thick, so only runs of
// at least 40% of the widest one count.
func ringSize(img image.Image) (w, h float64) {
	b := img.Bounds()
	dark := func(x, y int) bool {
		r, g, bl, _ := img.At(x, y).RGBA()
		return r>>8 < 90 && g>>8 < 90 && bl>>8 < 90
	}
	span := func(n int, at func(i int) bool) float64 {
		type run struct{ a, b int }
		var runs []run
		widest := 0
		for i := 0; i < n; i++ {
			if !at(i) {
				continue
			}
			j := i
			for j+1 < n && at(j+1) {
				j++
			}
			runs = append(runs, run{i, j})
			widest = max(widest, j-i+1)
			i = j
		}
		first, last := -1, -1
		for _, r := range runs {
			if (r.b-r.a+1)*5 >= widest*2 {
				if first < 0 {
					first = r.a
				}
				last = r.b
			}
		}
		return float64(last - first + 1)
	}
	cx, cy := b.Min.X+b.Dx()/2+8, b.Min.Y+b.Dy()/2+8 // 8 px off the centre: a vertical grid line runs through it
	return span(b.Dx(), func(i int) bool { return dark(b.Min.X+i, cy) }), span(b.Dy(), func(i int) bool { return dark(cx, b.Min.Y+i) })
}
