package main

import (
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestDev serves the app with a fake club login and made-up photos, for looking at the
// screens (screenshots). It runs only with FOTOZINE_DEV=<file>: the address is written there, the app stays up for 25 minutes.
func TestDev(t *testing.T) {
	port := os.Getenv("FOTOZINE_DEV")
	if port == "" {
		t.Skip("set FOTOZINE_DEV=<file for the address> to serve the app for screenshots")
	}
	a := newTestApp(t)
	os.RemoveAll(a.albums)
	os.MkdirAll(a.albums, 0o755)
	albums := []struct {
		dir   string
		n     int
		hue   float64
		names bool
		start time.Time
	}{
		{"2026-01-11 Uscita di notte", 24, 210, true, time.Date(2026, 1, 11, 21, 0, 0, 0, time.Local)},
		{"2026-02-15 Tema «Finestre»", 18, 30, true, time.Date(2026, 2, 15, 10, 0, 0, 0, time.Local)},
		{"2025-08-03 Uscita al mare, con un nome di cartella molto lungo che deve andare a capo senza rompere niente", 31, 170, false, time.Date(2025, 8, 3, 9, 0, 0, 0, time.Local)},
	}
	// The worst case, for looking: names that cannot break, an empty album, markup in a name.
	albums = append(albums, struct {
		dir   string
		n     int
		hue   float64
		names bool
		start time.Time
	}{"2026-03-01 " + strings.Repeat("W", 90), 2, 300, true, time.Date(2026, 3, 1, 9, 0, 0, 0, time.Local)})
	os.MkdirAll(filepath.Join(a.albums, "2026-04-01 Vuoto"), 0o755)
	authors := []string{"Anna Rossi", "Bea Verdi", "Carlo Neri", "Maria Giuseppina De Luca-Fontanarosa", "李小龍", "Zoë Ñandú"}
	for _, al := range albums {
		dir := filepath.Join(a.albums, al.dir)
		os.MkdirAll(dir, 0o755)
		for i := 0; i < al.n; i++ {
			w, h := 1200, 800
			if i%5 == 3 {
				w, h = 800, 1200
			}
			img := image.NewRGBA(image.Rect(0, 0, w, h))
			for y := 0; y < h; y++ {
				for x := 0; x < w; x++ {
					hue := math.Mod(al.hue+float64(i)*11+float64(x)/float64(w)*40, 360)
					l := 0.25 + 0.5*float64(y)/float64(h)
					img.Set(x, y, hsl(hue, 0.45, l))
				}
			}
			name := fmt.Sprintf("%d.jpg", i+1)
			if al.names && i%7 != 5 {
				name = fmt.Sprintf("%s %d.jpg", authors[i%len(authors)], i+1)
			}
			f, _ := os.Create(filepath.Join(dir, name))
			jpeg.Encode(f, img, &jpeg.Options{Quality: 80})
			f.Close()
			ts := al.start.Add(time.Duration(i*(25+i%3)) * time.Minute)
			os.Chtimes(filepath.Join(dir, name), ts, ts)
		}
	}
	b := a.browser(t)
	b.login("anna")
	g1 := b.newIssue("Numero 1 · Di notte", "16", "group", "2026-01-11 Uscita di notte", "2026-02-15 Tema «Finestre»")
	b.newIssue("Numero 0 · Prova", "8", "group")
	b.newIssue("Un numero con un nome davvero lungo, che non finisce mai e deve restare dentro la sua scheda senza spingere via il pulsante", "24", "group", "2026-01-11 Uscita di notte")
	b.newIssue("<script>alert(1)</script> "+strings.Repeat("N", 100), "12", "group", "2026-03-01 "+strings.Repeat("W", 90), "2026-04-01 Vuoto")
	b.newIssue("Prove di copertina", "8", "me", "2026-02-15 Tema «Finestre»")
	// A cover photo and a tray for the first issue.
	cover := "2026-01-11 Uscita di notte/Anna Rossi 1.jpg"
	a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 158, 10, 128, 190, ? FROM spread WHERE issue_id = ? AND pos = 0`, cover, g1)
	a.db.Exec(`INSERT INTO tray (issue_id, file, added) VALUES (?, ?, 0)`, g1, cover)
	a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 10, 10, 70, 50, ? FROM spread WHERE issue_id = ? AND pos = 1`, cover, g1)
	for i := 2; i <= 20; i++ {
		files, _ := os.ReadDir(filepath.Join(a.albums, albums[0].dir))
		if i < len(files) {
			a.db.Exec(`INSERT INTO tray (issue_id, file, added) VALUES (?, ?, 0)`, g1, albums[0].dir+"/"+files[i].Name())
		}
	}
	if err := os.WriteFile(port, []byte(a.URL), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(25 * time.Minute)
}

func hsl(h, s, l float64) color.RGBA {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h/60, 2)-1))
	m := l - c/2
	var r, g, b float64
	switch int(h/60) % 6 {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return color.RGBA{uint8((r + m) * 255), uint8((g + m) * 255), uint8((b + m) * 255), 255}
}
