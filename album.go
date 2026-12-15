package main

import (
	cmpx "cmp"
	"encoding/json"
	"image"
	"os"
	"path"
	"path/filepath"
	"regexp"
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
	Author string    // from album.json, else the file name, else the photo's own data (39); "" when none says it
	Hearts int       // from album.json; 0 without it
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
	lists map[string]albumList // album.json of each album, kept while the file stays the same
	thumb string               // folder of the previews (desk.go)
}

// albumEntry is one photo as FrameClub lists it in the album.json of an album
// folder: {"foto": [{"id": 123, "file": "123.jpg", "autore": "Anna Rossi", "cuori": 4}]}.
type albumEntry struct {
	File   string `json:"file"`
	Author string `json:"autore"`
	Hearts int    `json:"cuori"`
}

type albumList struct {
	fi     os.FileInfo // FrameClub renames a new file in: same size and time but another file is a change
	byFile map[string]albumEntry
}

// maxListSize bounds album.json: thousands of photos fit, a runaway file does not.
const maxListSize = 8 << 20

func newAlbums(dir, thumbDir string) *albums {
	a := &albums{dir: dir, cache: map[string]albumPhoto{}, lists: map[string]albumList{}, thumb: thumbDir}
	albumsByDir.Store(dir, a)
	return a
}

// albumsByDir lets code that knows only the folder (the colophon, the PDF) share the tags
// already read, instead of opening every photo again.
var albumsByDir sync.Map // album folder -> *albums

func albumsOf(dir string) *albums {
	if a, ok := albumsByDir.Load(dir); ok {
		return a.(*albums)
	}
	return newAlbums(dir, "")
}

// date is the date of an album (SPEC 4): its oldest shot date; a file without one (a
// screenshot) must not pull it back, so without any shot date the day FrameClub writes in
// the folder name, else the date of the folder. Zero when the folder is gone.
func (a *albums) date(album string) time.Time {
	files, err := os.ReadDir(filepath.Join(a.dir, album))
	if err != nil {
		return time.Time{}
	}
	var oldest time.Time
	for _, f := range files {
		if !f.Type().IsRegular() || strings.HasPrefix(f.Name(), ".") || !photoExt[strings.ToLower(filepath.Ext(f.Name()))] {
			continue
		}
		if p, _ := a.photo(album + "/" + f.Name()); p.dated && (oldest.IsZero() || p.Taken.Before(oldest)) {
			oldest = p.Taken
		}
	}
	if !oldest.IsZero() {
		return oldest
	}
	if t, err := time.Parse("2006-01-02", album[:min(10, len(album))]); err == nil {
		return t
	}
	if fi, err := os.Stat(filepath.Join(a.dir, album)); err == nil {
		return fi.ModTime()
	}
	return time.Time{}
}

var photoExt = map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".tif": true, ".tiff": true}

// listed reads the album.json FrameClub writes in an album folder, by file name.
// Without it, or when it cannot be read, nil: the photos then say who took them
// with their file name or their own data, as before FrameClub had the list.
func (a *albums) listed(album string) map[string]albumEntry {
	full := filepath.Join(a.dir, album, "album.json")
	fi, err := os.Lstat(full)
	if err != nil || !fi.Mode().IsRegular() || fi.Size() > maxListSize {
		return nil
	}
	a.mu.Lock()
	l, ok := a.lists[album]
	a.mu.Unlock()
	if ok && os.SameFile(l.fi, fi) && l.fi.Size() == fi.Size() && l.fi.ModTime().Equal(fi.ModTime()) {
		return l.byFile
	}
	l = albumList{fi: fi}
	var doc struct {
		Photos []albumEntry `json:"foto"`
	}
	// FrameClub writes it whole and renames it, so a half-written file is not expected;
	// a broken one is kept as «no list» until it changes.
	if b, err := os.ReadFile(full); err == nil && json.Unmarshal(b, &doc) == nil {
		l.byFile = map[string]albumEntry{}
		for _, e := range doc.Photos {
			e.Author = strings.TrimSpace(e.Author)
			l.byFile[e.File] = e
		}
	}
	a.mu.Lock()
	a.lists[album] = l
	a.mu.Unlock()
	return l.byFile
}

// list returns the albums, newest first; photos by hearts when FrameClub lists
// them (14), then by date (38), then name.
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
		listed := a.listed(d.Name())
		for _, f := range files {
			if !f.Type().IsRegular() || strings.HasPrefix(f.Name(), ".") || !photoExt[strings.ToLower(filepath.Ext(f.Name()))] {
				continue
			}
			if p, ok := a.photo(d.Name() + "/" + f.Name()); ok {
				if e, ok := listed[f.Name()]; ok {
					p.Hearts = e.Hearts
					if e.Author != "" {
						p.Author = e.Author
					}
				}
				al.Photos = append(al.Photos, p)
			}
		}
		slices.SortStableFunc(al.Photos, func(x, y albumPhoto) int {
			if c := cmpx.Compare(y.Hearts, x.Hearts); c != 0 {
				return c
			}
			if c := x.Taken.Compare(y.Taken); c != 0 {
				return c
			}
			return strings.Compare(x.Path, y.Path)
		})
		al.Date = a.date(d.Name())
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
