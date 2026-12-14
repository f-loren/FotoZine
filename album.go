package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"time"
)

// albumPhoto is one photo of the album folder. Path is "album/file", with
// forward slashes, relative to the album folder.
type albumPhoto struct {
	Path   string
	Taken  time.Time // capture date, else the file date (decision 38)
	W, H   int       // pixels, upright
	Author string    // from the file name or the photo's own data (39); "" when neither says it
	size   int64
	mod    time.Time
	dated  bool // Taken comes from the photo's own data, not from the file date
}

// maxPixels is the most a photo may declare (a 100 MP scan fits; a file made to eat memory does not).
const maxPixels = 300_000_000

type album struct {
	Name   string    // the folder
	Title  string    // what people read: the folder without the date FrameClub puts first
	Date   time.Time // oldest photo, else the folder date
	Photos []albumPhoto
}

// albums reads the shared album folder: every subfolder is an album (25).
// It only opens files for reading. Tags are read once per file and kept
// while size and date of the file stay the same.
type albums struct {
	dir   string
	mu    sync.Mutex
	cache map[string]albumPhoto
	thumb string        // folder of the thumbnails
	sem   chan struct{} // decoding a big TIFF takes memory: a few at a time
}

func newAlbums(dir, thumbDir string) *albums {
	return &albums{dir: dir, cache: map[string]albumPhoto{}, thumb: thumbDir, sem: make(chan struct{}, runtime.NumCPU())}
}

var photoExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".tif": true, ".tiff": true}

// list returns the albums, newest first; photos by date, then name.
// shortcut: photos in sub-subfolders are not read; read them if FrameClub nests albums.
func (a *albums) list() ([]album, error) {
	dirs, err := os.ReadDir(a.dir)
	if err != nil {
		return nil, err
	}
	var out []album
	for _, d := range dirs {
		if !d.IsDir() || strings.HasPrefix(d.Name(), ".") { // symlinks are not followed: they could point outside
			continue
		}
		al := album{Name: d.Name(), Title: albumTitle(d.Name())}
		files, err := os.ReadDir(filepath.Join(a.dir, d.Name()))
		if err != nil {
			continue
		}
		for _, f := range files {
			if !f.Type().IsRegular() || strings.HasPrefix(f.Name(), ".") || !photoExt[strings.ToLower(filepath.Ext(f.Name()))] {
				continue
			}
			if p, ok := a.photo(d.Name() + "/" + f.Name()); ok {
				al.Photos = append(al.Photos, p)
			}
		}
		slices.SortStableFunc(al.Photos, func(x, y albumPhoto) int {
			if c := x.Taken.Compare(y.Taken); c != 0 {
				return c
			}
			return strings.Compare(x.Path, y.Path)
		})
		// SPEC 4: the album date is its oldest shot date; a file without one (a screenshot)
		// must not pull it back, so without any shot date the folder date counts.
		for _, p := range al.Photos {
			if p.dated {
				al.Date = p.Taken
				break
			}
		}
		if al.Date.IsZero() {
			if t, err := time.Parse("2006-01-02", d.Name()[:min(10, len(d.Name()))]); err == nil {
				al.Date = t // FrameClub writes the day in the folder name
			} else if fi, err := d.Info(); err == nil {
				al.Date = fi.ModTime()
			}
		}
		out = append(out, al)
	}
	slices.SortStableFunc(out, func(x, y album) int { return y.Date.Compare(x.Date) })
	return out, nil
}

var (
	// FrameClub names an album folder «2026-11-16 Uscita in Garfagnana».
	datePrefix = regexp.MustCompile(`^\d{4}-\d{2}-\d{2} +`)
	// After the vote FrameClub names the files «Anna Rossi 12.jpg»; before it they are «12.jpg» (39).
	// shortcut: a camera name with a space («DSC 0012.jpg») reads as an author; ask FrameClub for a safer mark if it happens.
	authorName = regexp.MustCompile(`^(.*\S) +\d+\.[A-Za-z0-9]+$`)
)

func albumTitle(folder string) string {
	if t := datePrefix.ReplaceAllString(folder, ""); t != "" {
		return t
	}
	return folder
}

func authorFromName(rel string) string {
	if m := authorName.FindStringSubmatch(path.Base(rel)); m != nil {
		return m[1]
	}
	return ""
}

// photo reads (or takes from the cache) the data of one file. A file that is
// not an image it can read is skipped (false).
func (a *albums) photo(rel string) (albumPhoto, bool) {
	full := filepath.Join(a.dir, filepath.FromSlash(rel))
	fi, err := os.Stat(full)
	if err != nil {
		return albumPhoto{}, false
	}
	a.mu.Lock()
	p, ok := a.cache[rel]
	a.mu.Unlock()
	if ok && p.size == fi.Size() && p.mod.Equal(fi.ModTime()) {
		return p, p.W > 0
	}
	p = albumPhoto{Path: rel, size: fi.Size(), mod: fi.ModTime()}
	if f, err := os.Open(full); err == nil {
		// A file that declares more than maxPixels is skipped: decoding it for a
		// thumbnail would need gigabytes and could take the server down.
		if cfg, _, err := image.DecodeConfig(f); err == nil && int64(cfg.Width)*int64(cfg.Height) <= maxPixels {
			p.W, p.H = cfg.Width, cfg.Height
		}
		f.Close()
	}
	tags := readTags(full)
	if tags.orient >= 5 { // turned a quarter: width and height swap
		p.W, p.H = p.H, p.W
	}
	p.Taken, p.dated = tags.taken, !tags.taken.IsZero()
	if p.Author = authorFromName(rel); p.Author == "" {
		p.Author = strings.TrimSpace(tags.artist)
	}
	if p.Taken.IsZero() {
		p.Taken = fi.ModTime()
	}
	a.mu.Lock()
	a.cache[rel] = p
	a.mu.Unlock()
	return p, p.W > 0
}

// valid says whether rel names a photo of an album: the only paths the
// server ever opens come through here.
func (a *albums) valid(rel string) bool {
	dir, file := path.Split(rel)
	dir = strings.TrimSuffix(dir, "/")
	if dir == "" || strings.Contains(dir, "/") || dir == "." || dir == ".." || strings.HasPrefix(dir, ".") ||
		file == "" || strings.HasPrefix(file, ".") || !photoExt[strings.ToLower(path.Ext(file))] || !filepath.IsLocal(filepath.FromSlash(rel)) {
		return false
	}
	for _, p := range []string{dir, rel} { // no symlinks: they could lead outside the album folder
		fi, err := os.Lstat(filepath.Join(a.dir, filepath.FromSlash(p)))
		if err != nil || fi.Mode()&os.ModeSymlink != 0 {
			return false
		}
	}
	_, ok := a.photo(rel)
	return ok
}

// thumbnail returns the path of a 400 px thumbnail of rel, made the first
// time and again when the file changes.
func (a *albums) thumbnail(rel string) (string, error) {
	p, ok := a.photo(rel)
	if !ok {
		return "", fmt.Errorf("%s: not a photo", rel)
	}
	h := sha256.Sum256(fmt.Appendf(nil, "%s|%d|%d", rel, p.size, p.mod.UnixNano()))
	dst := filepath.Join(a.thumb, hex.EncodeToString(h[:12])+".jpg")
	if _, err := os.Stat(dst); err == nil {
		return dst, nil
	}
	a.sem <- struct{}{}
	defer func() { <-a.sem }()
	if _, err := os.Stat(dst); err == nil { // made by another request while this one waited
		return dst, nil
	}
	tmp := fmt.Sprintf("%s.%d.tmp", dst, time.Now().UnixNano())
	if err := writeReduced(filepath.Join(a.dir, filepath.FromSlash(rel)), tmp, 400, 400); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return dst, os.Rename(tmp, dst)
}
