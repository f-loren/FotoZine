package main

import (
	"errors"
	"io/fs"
	"math"
	"path/filepath"
	"sort"
)

// What Esporta lists before the PDF is made (SPEC, section 8). The list never
// blocks the export (28).

const (
	ppiGood  = 240 // from here on a photo prints well (green)
	ppiLimit = 150 // from here on it is at its limit (yellow), below it is red
	safeMM   = 10  // safe margin inside the trim
)

// problem is one line of the list. Page is the first page it shows on;
// Spread and Object say where "Go to the page" leads.
type problem struct {
	Kind   string `json:"kind"`  // photo_limit, photo_no, empty, text_margin, missing, damaged, no_author
	Level  string `json:"level"` // limit (yellow) or no (red)
	Page   int    `json:"page"`  // 1..n
	Spread int    `json:"spread"`
	Object int64  `json:"object,omitempty"`
	File   string `json:"file,omitempty"`
	PPI    int    `json:"ppi,omitempty"`
}

// ppiOf is the resolution a photo prints at: pixels of the original over
// inches of the photo as printed. The photo covers its frame at the smallest
// size that fills it, so width and height give the same number.
func ppiOf(o object, pw, ph int) float64 {
	return 25.4 / math.Max(o.W/float64(pw), o.H/float64(ph))
}

// touches says whether an object lies on the page that starts at x0 mm on the spread.
func touches(o object, x0 float64) bool { return o.X < x0+pageW && o.X+o.W > x0 }

// checkIssue lists what is wrong with an issue before it is printed.
// shortcut: a text is checked by the box the group gave it, not by the lines it really takes; the server does not lay text out.
func checkIssue(is *issue, albumDir string, manual map[string]string) []problem {
	var out []problem
	type once struct { // an object or a file is listed once, on the first page it shows on
		kind string
		id   int64
		file string
	}
	seen := map[once]bool{}
	sizes := map[string][2]int{}
	absent := map[string]bool{}
	damaged := map[string]bool{}

	for p := 1; p <= is.Pages; p++ {
		sp, side := is.pageOf(p)
		x0 := float64(side) * pageW
		empty := true
		for _, o := range is.Spreads[sp] {
			if !touches(o, x0) {
				continue
			}
			empty = false
			add := func(kind, level string, ppi int) {
				if k := (once{kind, o.ID, ""}); !seen[k] {
					seen[k] = true
					out = append(out, problem{kind, level, p, sp, o.ID, o.File, ppi})
				}
			}
			switch o.Kind {
			case "photo":
				if _, ok := sizes[o.File]; !ok {
					w, h, err := 0, 0, fs.ErrNotExist
					if filepath.IsLocal(o.File) {
						w, h, err = photoSize(filepath.Join(albumDir, o.File))
					}
					absent[o.File] = errors.Is(err, fs.ErrNotExist)
					damaged[o.File] = err != nil && !absent[o.File]
					sizes[o.File] = [2]int{w, h}
				}
				if absent[o.File] {
					add("missing", "no", 0)
					continue
				}
				if damaged[o.File] { // the export would stop on it: say which file
					add("damaged", "no", 0)
					continue
				}
				if px := sizes[o.File]; px[0] > 0 && px[1] > 0 {
					switch ppi := int(math.Round(ppiOf(o, px[0], px[1]))); {
					case ppi < ppiLimit:
						add("photo_no", "no", ppi)
					case ppi < ppiGood:
						add("photo_limit", "limit", ppi)
					}
				}
				if k := (once{"no_author", 0, o.File}); !seen[k] && authorOf(albumDir, o.File, manual) == "" {
					seen[k] = true
					out = append(out, problem{"no_author", "limit", p, sp, o.ID, o.File, 0})
				}
			case "text", "colophon":
				// The part of the box on this page must stay inside the safe margin.
				left, right := math.Max(o.X, x0), math.Min(o.X+o.W, x0+pageW)
				if left < x0+safeMM || right > x0+pageW-safeMM || o.Y < safeMM || o.Y+o.H > pageH-safeMM {
					add("text_margin", "limit", 0)
				}
			}
		}
		// The back cover and the inside of the front cover may stay empty.
		if empty && p != 2 && p != is.Pages {
			out = append(out, problem{Kind: "empty", Level: "no", Page: p, Spread: sp})
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Page < out[j].Page })
	return out
}
