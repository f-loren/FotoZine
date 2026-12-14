package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sync"
	"time"

	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
	"golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
)

//go:embed web
var webFiles embed.FS

const (
	pageW, pageH = 148.0, 210.0
	bleedMM      = 3.0
	slugMM       = 7.0 // room for the crop marks outside the bleed
	printPPI     = 300.0
)

type exporter struct {
	album  string // album folder, read only
	chrome string // Chromium binary
	work   string // scratch folder of this export
}

// prepPhotos writes every photo used in the issue as a JPEG no larger than
// 300 ppi at the biggest size it is printed, and fills Src, PW, PH.
// shortcut: the whole photo is reduced, not cropped to its frame, and ICC
// profiles are ignored; crop and sRGB conversion when the copy shop asks.
func (e *exporter) prepPhotos(is *issue) error {
	need := map[string]float64{} // file -> widest printed photo, in mm
	sizes := map[string][2]int{}
	for _, sp := range is.Spreads {
		for _, o := range sp {
			if o.Kind != "photo" {
				continue
			}
			if !filepath.IsLocal(o.File) {
				return fmt.Errorf("photo %q is outside the album folder", o.File)
			}
			if _, ok := sizes[o.File]; !ok {
				f, err := os.Open(filepath.Join(e.album, o.File))
				if err != nil {
					return err
				}
				cfg, _, err := image.DecodeConfig(f)
				f.Close()
				if err != nil {
					return fmt.Errorf("%s: %w", o.File, err)
				}
				sizes[o.File] = [2]int{cfg.Width, cfg.Height}
			}
			px := sizes[o.File]
			coverW := float64(px[0]) * math.Max(o.W/float64(px[0]), o.H/float64(px[1]))
			need[o.File] = math.Max(need[o.File], coverW)
		}
	}

	out := map[string]string{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	errs := make(chan error, len(need))
	sem := make(chan struct{}, runtime.NumCPU())
	i := 0
	for file, wMM := range need {
		name := fmt.Sprintf("photo-%d.jpg", i)
		i++
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			if err := reducePhoto(filepath.Join(e.album, file), filepath.Join(e.work, name), wMM); err != nil {
				errs <- fmt.Errorf("%s: %w", file, err)
				return
			}
			mu.Lock()
			out[file] = name
			mu.Unlock()
		}()
	}
	wg.Wait()
	close(errs)
	if err := <-errs; err != nil {
		return err
	}
	for _, sp := range is.Spreads {
		for i := range sp {
			if o := &sp[i]; o.Kind == "photo" {
				o.Src, o.PW, o.PH = out[o.File], sizes[o.File][0], sizes[o.File][1]
			}
		}
	}
	return nil
}

func reducePhoto(src, dst string, widthMM float64) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	b := img.Bounds()
	w := int(math.Ceil(widthMM / 25.4 * printPPI))
	if w < b.Dx() {
		h := int(math.Round(float64(b.Dy()) * float64(w) / float64(b.Dx())))
		small := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(small, small.Bounds(), img, b, draw.Src, nil)
		img = small
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 92}); err != nil {
		return err
	}
	return os.WriteFile(dst, buf.Bytes(), 0o644)
}

type pdfPage struct {
	Side    int      `json:"side"`
	Objects []object `json:"objects"`
}

// bookletOrder lists the A4 faces of the booklet at home, each with its two
// pages left to right, for duplex printing flipped on the short edge:
// with 16 pages sheet 1 is 16 | 1 and 2 | 15, the last sheet 10 | 7 and 8 | 9.
func bookletOrder(n int) [][]int {
	var faces [][]int
	for s := 0; s < n/4; s++ {
		faces = append(faces, []int{n - 2*s, 1 + 2*s}, []int{2 + 2*s, n - 1 - 2*s})
	}
	return faces
}

// render draws the given sheets (page numbers, left to right) with Chromium
// into one PDF of w × h mm pages.
func (e *exporter) render(ctx context.Context, is *issue, sheets [][]int, w, h, bleed, slug float64, pdf string) error {
	out := make([][]pdfPage, len(sheets))
	for i, pages := range sheets {
		for _, p := range pages {
			sp, side := is.pageOf(p)
			objs := is.Spreads[sp]
			if objs == nil {
				objs = []object{}
			}
			out[i] = append(out[i], pdfPage{side, objs})
		}
	}
	data, err := json.Marshal(map[string]any{"W": w, "H": h, "bleed": bleed, "slug": slug, "sheets": out})
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(e.work, "data.js"), append([]byte("const EXPORT = "), data...), 0o644); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, e.chrome, "--headless", "--no-sandbox", "--disable-gpu",
		"--no-pdf-header-footer", "--virtual-time-budget=30000",
		"--print-to-pdf="+pdf, "file://"+filepath.Join(e.work, "export.html"))
	if msg, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("chromium: %w\n%s", err, msg)
	}
	return nil
}

// export writes the two PDFs of an issue into outDir and returns their paths.
func (e *exporter) export(ctx context.Context, is *issue, outDir string, now time.Time) (home, shop string, err error) {
	e.work, err = os.MkdirTemp("", "fotozine-export-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(e.work)
	web, _ := fs.Sub(webFiles, "web")
	if err := os.CopyFS(e.work, web); err != nil {
		return "", "", err
	}
	if err := e.prepPhotos(is); err != nil {
		return "", "", err
	}

	stamp := now.Format("2006-01-02 15.04")
	home = filepath.Join(outDir, fmt.Sprintf("%s – a casa – %s.pdf", is.Name, stamp))
	shop = filepath.Join(outDir, fmt.Sprintf("%s – copisteria – %s.pdf", is.Name, stamp))

	// At home: A4 landscape faces with two final-size pages each, in booklet order.
	// Imposed here and not with pdfcpu's booklet, which turns the pages a
	// quarter or half turn and needs another duplex setting.
	if err := e.render(ctx, is, bookletOrder(is.Pages), 297, 210, 0, 0, home); err != nil {
		return "", "", err
	}

	// Copy shop: pages in order with bleed and crop marks, plus TrimBox and
	// BleedBox so the shop's software knows where to cut.
	raw := filepath.Join(e.work, "shop-pages.pdf")
	inOrder := make([][]int, is.Pages)
	for p := range inOrder {
		inOrder[p] = []int{p + 1}
	}
	t, b := slugMM+bleedMM, slugMM
	W, H := pageW+2*t, pageH+2*t
	if err := e.render(ctx, is, inOrder, W, H, bleedMM, slugMM, raw); err != nil {
		return "", "", err
	}
	pt := func(mm float64) float64 { return mm / 25.4 * 72 }
	box := func(m float64) *types.Rectangle {
		return types.NewRectangle(pt(m), pt(m), pt(W-m), pt(H-m))
	}
	pb := &model.PageBoundaries{Trim: &model.Box{Rect: box(t)}, Bleed: &model.Box{Rect: box(b)}}
	if err := api.AddBoxesFile(ctx, raw, shop, nil, pb, nil); err != nil {
		return "", "", fmt.Errorf("boxes: %w", err)
	}
	return home, shop, nil
}
