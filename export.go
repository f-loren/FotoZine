package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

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
	album   string            // album folder, read only
	chrome  string            // Chromium binary
	authors map[string]string // authors chosen by hand, by photo file (decision 39)
	work    string            // scratch folder of this export
}

// prepPhotos writes every photo used in the issue as a JPEG no larger than
// 300 ppi at the biggest size it is printed, and fills Src, PW, PH.
// The colour profile of the file (a scan in Adobe RGB, say) goes into the
// JPEG with the pixels, and Chromium converts the colours when it prints.
// shortcut: the whole photo is reduced, not cropped to its frame; crop when the copy shop asks.
func (e *exporter) prepPhotos(is *issue) error {
	need := map[string]float64{} // file -> widest printed photo, in mm
	sizes := map[string][2]int{}
	missing := map[string]bool{}
	for _, sp := range is.Spreads {
		for _, o := range sp {
			if o.Kind != "photo" {
				continue
			}
			if !filepath.IsLocal(o.File) {
				return fmt.Errorf("photo %q is outside the album folder", o.File)
			}
			if _, ok := sizes[o.File]; !ok {
				w, h, err := photoSize(filepath.Join(e.album, o.File))
				if errors.Is(err, fs.ErrNotExist) { // the file left the album: a placeholder takes its place
					missing[o.File] = true
				} else if err != nil {
					return fmt.Errorf("%s: %w", o.File, err)
				}
				sizes[o.File] = [2]int{w, h}
			}
			if missing[o.File] {
				continue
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
		if missing[file] {
			continue
		}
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
				o.Src, o.PW, o.PH, o.Missing = out[o.File], sizes[o.File][0], sizes[o.File][1], missing[o.File]
				if o.Missing {
					o.Label = tr(is.Lang, "photo.missing") + "\n" + o.File
				}
			}
		}
	}
	return nil
}

// photoSize is the size in pixels of a photo as it is meant to be seen
// (turned upright), read from its header without decoding it.
func photoSize(path string) (w, h int, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	cfg, _, err := image.DecodeConfig(f)
	f.Close()
	if err != nil {
		return 0, 0, err
	}
	if orientation(path) >= 5 { // turned a quarter: width and height swap
		cfg.Width, cfg.Height = cfg.Height, cfg.Width
	}
	return cfg.Width, cfg.Height, nil
}

func reducePhoto(src, dst string, widthMM float64) error {
	return writeReduced(src, dst, int(math.Ceil(widthMM/25.4*printPPI)))
}

// writeReduced writes src upright as a JPEG no wider than maxW. It keeps the colour profile.
// It turns the photo after reducing it: turning the full original first took seconds and
// hundreds of MB for a portrait photo of a phone.
func writeReduced(src, dst string, maxW int) error {
	f, err := os.Open(src)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}
	o := orientation(src)
	b := img.Bounds()
	w, h := b.Dx(), b.Dy() // upright
	if o >= 5 {
		w, h = h, w
	}
	if maxW < w {
		w, h = maxW, max(1, int(math.Round(float64(h)*float64(maxW)/float64(w))))
	}
	sw, sh := w, h // the reduced size before turning
	if o >= 5 {
		sw, sh = h, w
	}
	// On white, so transparent parts of a PNG do not turn black in the JPEG.
	small := image.NewRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(small, small.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(small, small.Bounds(), img, b, draw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, upright(small, o), &jpeg.Options{Quality: 92}); err != nil {
		return err
	}
	icc, err := iccProfile(src)
	if err != nil {
		return err
	}
	if len(icc) < 20 || string(icc[16:20]) != "RGB " { // a grey or CMYK profile does not fit RGB pixels
		icc = nil
	}
	return os.WriteFile(dst, withICC(buf.Bytes(), icc), 0o644)
}

// iccProfile returns the colour profile embedded in a TIFF or JPEG, nil when
// there is none (the file is then taken as sRGB).
// shortcut: profiles in PNG files (iCCP) are not read; photos rarely come as PNG.
func iccProfile(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	head := make([]byte, 8)
	if _, err := io.ReadFull(f, head); err != nil {
		return nil, nil
	}
	switch {
	case head[0] == 0xFF && head[1] == 0xD8:
		return jpegICC(f)
	case string(head[:4]) == "II*\x00" || string(head[:4]) == "MM\x00*":
		var bo binary.ByteOrder = binary.BigEndian
		if head[0] == 'I' {
			bo = binary.LittleEndian
		}
		n := make([]byte, 2)
		ifd := int64(bo.Uint32(head[4:]))
		if _, err := f.ReadAt(n, ifd); err != nil {
			return nil, fmt.Errorf("broken TIFF: %w", err)
		}
		entries := make([]byte, 12*int(bo.Uint16(n)))
		if _, err := f.ReadAt(entries, ifd+2); err != nil {
			return nil, fmt.Errorf("broken TIFF: %w", err)
		}
		for e := entries; len(e) >= 12; e = e[12:] {
			if bo.Uint16(e) == 34675 { // InterColorProfile, always longer than 4 bytes
				size := bo.Uint32(e[4:])
				if size > 255*65519 { // the most a JPEG can carry; real profiles are a few kB
					return nil, fmt.Errorf("TIFF profile of %d bytes", size)
				}
				icc := make([]byte, size)
				if _, err := f.ReadAt(icc, int64(bo.Uint32(e[8:]))); err != nil {
					return nil, fmt.Errorf("broken TIFF profile: %w", err)
				}
				return icc, nil
			}
		}
	}
	return nil, nil
}

// jpegICC joins the ICC_PROFILE chunks of the APP2 segments, read up to the image data.
func jpegICC(f *os.File) ([]byte, error) {
	if _, err := f.Seek(2, io.SeekStart); err != nil {
		return nil, err
	}
	var chunks [][]byte
	count := 0
	for {
		m := make([]byte, 4)
		if _, err := io.ReadFull(f, m); err != nil || m[0] != 0xFF || m[1] == 0xDA {
			break
		}
		size := int(binary.BigEndian.Uint16(m[2:]))
		if size < 2 {
			break
		}
		seg := make([]byte, size-2)
		if _, err := io.ReadFull(f, seg); err != nil {
			break
		}
		if m[1] == 0xE2 && len(seg) > 14 && string(seg[:12]) == "ICC_PROFILE\x00" {
			seq, n := int(seg[12]), int(seg[13]) // chunk seq of n, numbered from 1
			if seq == 0 || seq > n || (count != 0 && n != count) {
				return nil, nil // broken numbering: no profile rather than a wrong one
			}
			if count == 0 {
				count, chunks = n, make([][]byte, n)
			}
			chunks[seq-1] = seg[14:]
		}
	}
	for _, c := range chunks {
		if c == nil {
			return nil, nil // a chunk is missing
		}
	}
	return bytes.Join(chunks, nil), nil
}

// withICC puts a colour profile into a JPEG right after its start marker,
// split into APP2 chunks as the ICC specification says.
func withICC(jpg, icc []byte) []byte {
	if len(icc) == 0 {
		return jpg
	}
	const max = 65519 // 65535 minus length, "ICC_PROFILE\0" and the two counters
	n := (len(icc) + max - 1) / max
	out := append([]byte{}, jpg[:2]...)
	for i := 0; i < n; i++ {
		c := icc[i*max : min((i+1)*max, len(icc))]
		out = append(out, 0xFF, 0xE2)
		out = binary.BigEndian.AppendUint16(out, uint16(2+14+len(c)))
		out = append(out, "ICC_PROFILE\x00"...)
		out = append(out, byte(i+1), byte(n))
		out = append(out, c...)
	}
	return append(out, jpg[2:]...)
}

// upright applies an EXIF orientation. shortcut: mirrored values (2, 4, 5, 7)
// are only turned, not mirrored; they practically never come from cameras.
func upright(img image.Image, o int) image.Image {
	turns := map[int]int{3: 2, 4: 2, 5: 1, 6: 1, 7: 3, 8: 3}[o] // quarter turns clockwise
	if turns == 0 {
		return img
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if turns != 2 {
		w, h = h, w
	}
	out := image.NewRGBA64(image.Rect(0, 0, w, h))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := img.At(b.Min.X+x, b.Min.Y+y)
			switch turns {
			case 1:
				out.Set(b.Dy()-1-y, x, c)
			case 2:
				out.Set(b.Dx()-1-x, b.Dy()-1-y, c)
			case 3:
				out.Set(y, b.Dx()-1-x, c)
			}
		}
	}
	return out
}

// freePath returns path, or path with " (2)", " (3)"… before the extension
// if a file is already there: an export never replaces an earlier one.
func freePath(path string) string {
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 2; ; i++ {
		if _, err := os.Stat(path); err != nil {
			return path // free, or not readable for another reason: the caller meets that error when it writes, instead of looping here
		}
		path = fmt.Sprintf("%s (%d)%s", base, i, ext)
	}
}

// publish puts a finished PDF into outDir under the first free name, and
// returns the name it took. The PDF is copied under a hidden name first, so a
// half-written file never shows in the folder, then linked to its final name:
// the link fails if the name is taken, so two exports at the same minute can
// not replace each other or an earlier one.
func publish(src, dst string) (string, error) {
	in, err := os.Open(src)
	if err != nil {
		return "", err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".fotozine-*.tmp")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmp.Name())
	if _, err := io.Copy(tmp, in); err != nil {
		tmp.Close()
		return "", err
	}
	if err := tmp.Close(); err != nil {
		return "", err
	}
	if err := os.Chmod(tmp.Name(), 0o644); err != nil { // CreateTemp makes it private to the owner; a PDF in the shared folder is not
		return "", err
	}
	for {
		path := freePath(dst)
		err := os.Link(tmp.Name(), path)
		if err == nil {
			return path, nil
		}
		if errors.Is(err, fs.ErrExist) {
			continue // taken a moment ago: look for the next free name
		}
		// shortcut: a folder without hard links gets a rename, which could replace a file made between the check and the rename; exports are made one at a time, so only another program writing there could do it.
		if _, serr := os.Stat(path); serr == nil {
			continue
		}
		return path, os.Rename(tmp.Name(), path)
	}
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
	return e.exportKinds(ctx, is, outDir, now, true, true)
}

// exportKinds writes the PDF at home, the one for the copy shop, or both.
// Each is made in a scratch folder and then put into outDir without
// replacing a file that is already there; a kind not asked for gives "".
func (e *exporter) exportKinds(ctx context.Context, is *issue, outDir string, now time.Time, wantHome, wantShop bool) (home, shop string, err error) {
	e.work, err = os.MkdirTemp("", "fotozine-export-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(e.work)
	web, _ := fs.Sub(webFiles, "web")
	if err := os.CopyFS(e.work, web); err != nil {
		return "", "", err
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return "", "", err
	}
	if err := e.prepPhotos(is); err != nil {
		return "", "", err
	}
	writeColophons(is, e.album, e.authors)

	stamp := now.Format("2006-01-02 15.04")
	name := cutBytes(cleanName(strings.NewReplacer("/", "-", "\\", "-").Replace(is.Name)), 120) // the name is free text; a file name is at most 255 bytes
	target := func(kind string) string {
		return filepath.Join(outDir, fmt.Sprintf("%s – %s – %s.pdf", name, tr(is.Lang, fmt.Sprintf("file.%s", kind)), stamp))
	}

	if wantHome {
		// At home: A4 landscape faces with two final-size pages each, in booklet order.
		// Imposed here and not with pdfcpu's booklet, which turns the pages a
		// quarter or half turn and needs another duplex setting.
		pdf := filepath.Join(e.work, "home.pdf")
		if err := e.render(ctx, is, bookletOrder(is.Pages), 297, 210, 0, 0, pdf); err != nil {
			return "", "", err
		}
		if home, err = publish(pdf, target("home")); err != nil {
			return "", "", err
		}
	}
	if wantShop {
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
			return home, "", err
		}
		pt := func(mm float64) float64 { return mm / 25.4 * 72 }
		box := func(m float64) *types.Rectangle {
			return types.NewRectangle(pt(m), pt(m), pt(W-m), pt(H-m))
		}
		pb := &model.PageBoundaries{Trim: &model.Box{Rect: box(t)}, Bleed: &model.Box{Rect: box(b)}}
		pdf := filepath.Join(e.work, "shop.pdf")
		if err := api.AddBoxesFile(ctx, raw, pdf, nil, pb, nil); err != nil {
			return home, "", fmt.Errorf("boxes: %w", err)
		}
		if shop, err = publish(pdf, target("shop")); err != nil {
			return home, "", err
		}
	}
	return home, shop, nil
}

// cutBytes shortens s to at most n bytes without cutting a character in half.
func cutBytes(s string, n int) string {
	for len(s) > n {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}
