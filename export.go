package main

import (
	"bytes"
	"context"
	"embed"
	"encoding/binary"
	"encoding/json"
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
// The colour profile of the file (a scan in Adobe RGB, say) goes into the
// JPEG with the pixels, and Chromium converts the colours when it prints.
// shortcut: the whole photo is reduced, not cropped to its frame; crop when the copy shop asks.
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
				if orientation(filepath.Join(e.album, o.File)) >= 5 { // turned a quarter: width and height swap
					cfg.Width, cfg.Height = cfg.Height, cfg.Width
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
	img = upright(img, orientation(src))
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if px := int(math.Ceil(widthMM / 25.4 * printPPI)); px < w {
		w, h = px, int(math.Round(float64(h)*float64(px)/float64(w)))
	}
	// On white, so transparent parts of a PNG do not turn black in the JPEG.
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(out, out.Bounds(), image.White, image.Point{}, draw.Src)
	draw.CatmullRom.Scale(out, out.Bounds(), img, b, draw.Over, nil)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 92}); err != nil {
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

// orientation reads the EXIF orientation of a JPEG (1 = upright, 6 and 8 = a
// quarter turn); 1 for other files or when there is none.
// shortcut: only the APP1 segment right after SOI or APP0 is read, enough for cameras and phones.
func orientation(path string) int {
	f, err := os.Open(path)
	if err != nil {
		return 1
	}
	defer f.Close()
	head := make([]byte, 64<<10)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	if len(head) < 4 || head[0] != 0xFF || head[1] != 0xD8 {
		return 1
	}
	for i := 2; i+4 <= len(head) && head[i] == 0xFF; {
		size := int(binary.BigEndian.Uint16(head[i+2:]))
		if size < 2 {
			return 1
		}
		seg := head[i+4 : min(i+2+size, len(head))]
		if head[i+1] == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
			t := seg[6:]
			var bo binary.ByteOrder = binary.BigEndian
			if string(t[:2]) == "II" {
				bo = binary.LittleEndian
			}
			ifd := int(bo.Uint32(t[4:]))
			if ifd+2 > len(t) {
				return 1
			}
			for k, e := 0, ifd+2; k < int(bo.Uint16(t[ifd:])) && e+12 <= len(t); k, e = k+1, e+12 {
				if bo.Uint16(t[e:]) == 0x0112 {
					if v := int(bo.Uint16(t[e+8:])); v >= 1 && v <= 8 {
						return v
					}
				}
			}
			return 1
		}
		if head[i+1] == 0xDA { // image data: no EXIF before it
			return 1
		}
		i += 2 + size
	}
	return 1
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
		if _, err := os.Stat(path); os.IsNotExist(err) {
			return path
		}
		path = fmt.Sprintf("%s (%d)%s", base, i, ext)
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
	name := strings.NewReplacer("/", "-", "\\", "-").Replace(is.Name) // the name is free text
	home = freePath(filepath.Join(outDir, fmt.Sprintf("%s – a casa – %s.pdf", name, stamp)))
	shop = freePath(filepath.Join(outDir, fmt.Sprintf("%s – copisteria – %s.pdf", name, stamp)))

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
