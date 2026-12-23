// Desk: the server side of the layout page of one person (step 3).
//
// Contract (short). Everything is registered by (*deskAPI).register; who() gives
// the person (401 when ok is false). The page loads its files from /web/. Sizes are mm from the top-left
// corner of the spread (296 x 210, fold at x=148, bleed 3). Errors are JSON:
// 400 {"error":"invalid","message"}, 404 {"error":"not_found"},
// 409 {"error":"conflict","id","by","message"}.
//
//	GET  /numero/{id}/scrivania       web/desk.html (always: the page itself says "Numero non trovato")
//	GET  /api/numero/{id}             {id,name,pages,rev,me,spreads[{pos,finished,objects}],tray[{file,pw,ph,missing,used}]}
//	POST /api/numero/{id}/gesto       {"ops":[<=200]}, one transaction: put | del | finished
//	POST /api/numero/{id}/modello     {"spread","model":margine|vivo|due|testo,"lang":it|en}
//	GET  /anteprima?f=<file>&n=2000|400   upright JPEG with colour profile, cached in the previews folder
//
// put: no obj.id creates (z on top, version 1); known id updates x,y,w,h,z,fx,fy,body,font,size,color;
// restore:true with an unknown id puts back a deleted object (version+1); with an id that exists again: 409.
// ifVersion that differs: 409 (the desk sends it only for Annulla: the last gesture to arrive wins, SPEC 7).
// Bodies must be application/json (415 otherwise: a page of another site cannot post without a preflight).
// del: unknown kinds (colophon) are not deleted. finished: toggles "Finita".
// Response: {"rev","changes":[{"before","after"}],"finished":[{"spread","value"}]}.
// A model removes the auto=0 objects of the spread, then fills the least used tray photos.
// Files are checked every time: relative, "/", no hidden or ".." parts, jpg/jpeg/png/tif/tiff, no symlinks.
package main

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	deskMaxOps   = 200
	deskMaxBody  = 5000
	deskMaxFree  = 200       // the free line of the colophon; web/desk.js has the same number
	spreadW      = 2 * pageW // 296
	maxObjectMM  = 400.0
	maxTextH     = 2000.0 // a text is as tall as its words: only its width is bounded by the sheet
	maxZ         = 1e6
	safeMarginMM = 10.0
)

type deskAPI struct {
	db     *sql.DB
	albums *albums // the album folder (read only), the size of its photos, the folder of the previews
	who    func(*http.Request) (sub, name string, ok bool)
	live   *hub // who is on each issue, and how changes reach them

	mu  sync.Mutex // one desk transaction at a time: SQLite has one writer
	gen sync.Map   // preview key -> *sync.Mutex
}

type deskObj struct {
	ID      int64    `json:"id"`
	Spread  int      `json:"spread"`
	Kind    string   `json:"kind"`
	X       float64  `json:"x"`
	Y       float64  `json:"y"`
	W       float64  `json:"w"`
	H       float64  `json:"h"`
	Z       int      `json:"z"`
	Version int      `json:"version"`
	By      string   `json:"by"`
	Auto    bool     `json:"auto"`
	File    string   `json:"file,omitempty"`
	FX      *float64 `json:"fx,omitempty"`
	FY      *float64 `json:"fy,omitempty"`
	PW      int      `json:"pw,omitempty"`
	PH      int      `json:"ph,omitempty"`
	Missing *bool    `json:"missing,omitempty"`
	Body    *string  `json:"body,omitempty"`
	Font    string   `json:"font,omitempty"`
	Size    float64  `json:"size,omitempty"`
	Color   string   `json:"color,omitempty"`
	Free    *string  `json:"free,omitempty"` // colophon only: its free line, the one part the group writes
	issue   int64
}

type deskChange struct {
	Before *deskObj `json:"before"`
	After  *deskObj `json:"after"`
}

type deskFin struct {
	Spread int  `json:"spread"`
	Value  bool `json:"value"`
}

type objIn struct {
	ID      *int64   `json:"id"`
	Spread  *int     `json:"spread"`
	Kind    *string  `json:"kind"`
	X       *float64 `json:"x"`
	Y       *float64 `json:"y"`
	W       *float64 `json:"w"`
	H       *float64 `json:"h"`
	Z       *int     `json:"z"`
	Version *int     `json:"version"`
	Auto    *bool    `json:"auto"`
	File    *string  `json:"file"`
	FX      *float64 `json:"fx"`
	FY      *float64 `json:"fy"`
	Body    *string  `json:"body"`
	Free    *string  `json:"free"`
	Font    *string  `json:"font"`
	Size    *float64 `json:"size"`
	Color   *string  `json:"color"`
}

type opIn struct {
	Op        string `json:"op"`
	Obj       *objIn `json:"obj"`
	ID        int64  `json:"id"`
	IfVersion *int   `json:"ifVersion"`
	Restore   bool   `json:"restore"`
	Spread    *int   `json:"spread"`
	Value     *bool  `json:"value"`
}

type deskErr struct {
	code int
	body map[string]any
}

func (e *deskErr) Error() string { return fmt.Sprint(e.body) }

func invalid(format string, a ...any) *deskErr {
	return &deskErr{400, map[string]any{"error": "invalid", "message": fmt.Sprintf(format, a...)}}
}

var errNotFound = &deskErr{404, map[string]any{"error": "not_found"}}

func reply(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, err error) {
	var de *deskErr
	if errors.As(err, &de) {
		reply(w, de.code, de.body)
		return
	}
	log.Println("desk:", err)
	reply(w, 500, map[string]any{"error": "server"})
}

func (d *deskAPI) register(mux *http.ServeMux) {
	g := func(h func(http.ResponseWriter, *http.Request, string)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if _, name, ok := d.who(r); ok {
				h(w, r, name)
			} else if r.Method == http.MethodGet && !strings.HasPrefix(r.URL.Path, "/api/") && r.URL.Path != "/anteprima" {
				toLogin(w, r) // the page: to the club's login
			} else {
				reply(w, 401, map[string]any{"error": "unauthorized"})
			}
		}
	}
	if d.live == nil {
		d.live = newHub()
	}
	mux.HandleFunc("GET /api/numero/{id}/dal-vivo", g(d.stream))
	mux.HandleFunc("POST /api/numero/{id}/dal-vivo", g(d.here))
	mux.HandleFunc("GET /numero/{id}/scrivania", g(d.page))
	mux.HandleFunc("GET /api/numero/{id}", g(d.state))
	mux.HandleFunc("POST /api/numero/{id}/gesto", g(d.gesture))
	mux.HandleFunc("POST /api/numero/{id}/modello", g(d.model))
	mux.HandleFunc("GET /anteprima", g(d.preview))
}

// ---- files ----

// resolve checks a photo path the way every entry point must and returns the path on disk.
// A file that does not exist is allowed (it shows as missing); a symlink never is.
func (d *deskAPI) resolve(file string) (string, error) {
	bad := file == "" || strings.ContainsAny(file, "\\\x00") || !filepath.IsLocal(file) || !photoExt[strings.ToLower(filepath.Ext(file))]
	parts := strings.Split(file, "/")
	for _, p := range parts {
		bad = bad || p == "" || strings.HasPrefix(p, ".") // also catches ".." and hidden files
	}
	if bad {
		return "", invalid("Il file «%s» non è una foto dell'album.", file)
	}
	p := d.albums.dir
	for _, part := range parts {
		p = filepath.Join(p, part)
		fi, err := os.Lstat(p)
		if err != nil {
			break
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			return "", invalid("Il file «%s» è un collegamento: non si usa.", file)
		}
	}
	return p, nil
}

// dim gives the pixel size of the original, turned upright; 0, 0 when the file is missing or unreadable.
func (d *deskAPI) dim(file string) (pw, ph int) {
	p, err := d.resolve(file)
	if err != nil {
		return 0, 0
	}
	if fi, err := os.Stat(p); err != nil || !fi.Mode().IsRegular() {
		return 0, 0
	}
	ph0, _ := d.albums.photo(file) // over maxPixels or unreadable: 0 × 0
	return ph0.W, ph0.H
}

// ---- transaction runner ----

type deskTx struct {
	d        *deskAPI
	tx       *sql.Tx
	id       int64
	name     string // issue name
	pages    int
	who      string
	lang     string // of the request: the words of a conflict
	client   string // the window that makes the gesture, "" outside the desk
	newRev   int    // set by a gesture: what the other windows are told
	changes  []deskChange
	finished []deskFin
}

// run opens the transaction of an issue (404 if there is none), makes sure its
// spreads exist and answers with what fn returns; an error rolls everything back.
func (d *deskAPI) run(w http.ResponseWriter, r *http.Request, who string, fn func(*deskTx) (any, error)) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		fail(w, errNotFound)
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	tx, err := d.db.BeginTx(r.Context(), nil)
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback()
	t := &deskTx{d: d, tx: tx, id: id, who: who, lang: pickLang(r), client: r.Header.Get("X-Client"), changes: []deskChange{}, finished: []deskFin{}}
	sub, _, _ := d.who(r)
	// A personal issue is seen only by whoever made it (criterion 2): for anybody else it does not exist.
	err = tx.QueryRow(`SELECT name, pages FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?)`, id, sub).Scan(&t.name, &t.pages)
	if errors.Is(err, sql.ErrNoRows) {
		fail(w, errNotFound)
		return
	} else if err != nil {
		fail(w, err)
		return
	}
	// Spreads are named by their place: a gesture made before the pages changed would land on another one.
	if p := r.Header.Get("X-Pages"); p != "" && p != strconv.Itoa(t.pages) {
		fail(w, t.conflict(0, "", "conflict.pages"))
		return
	}
	for pos := 0; pos < t.pages/2; pos++ {
		if _, err := tx.Exec(`INSERT OR IGNORE INTO spread (issue_id, pos) VALUES (?, ?)`, id, pos); err != nil {
			fail(w, err)
			return
		}
	}
	out, err := fn(t)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		fail(w, err)
		return
	}
	if t.newRev > 0 { // still under d.mu: the changes leave in the order they were made
		d.live.send(id, t.client, "change", map[string]any{"rev": t.newRev, "changes": t.changes, "finished": t.finished})
	}
	reply(w, 200, out)
}

func (t *deskTx) rev() (rev int, err error) {
	err = t.tx.QueryRow(`SELECT rev FROM desk_rev WHERE issue_id = ?`, t.id).Scan(&rev)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	return
}

// bump raises the counter once per request and marks the issue as changed.
func (t *deskTx) bump() (rev int, err error) {
	err = t.tx.QueryRow(`INSERT INTO desk_rev (issue_id, rev) VALUES (?, 1)
		ON CONFLICT (issue_id) DO UPDATE SET rev = rev + 1 RETURNING rev`, t.id).Scan(&rev)
	if err != nil {
		return
	}
	_, err = t.tx.Exec(`UPDATE issue SET changed_at = ? WHERE id = ?`, time.Now().Unix(), t.id)
	return
}

func (t *deskTx) result() (any, error) {
	rev, err := t.bump()
	t.newRev = rev
	return map[string]any{"rev": rev, "changes": t.changes, "finished": t.finished}, err
}

// The free sizes of a text, in points (decision 45); web/deskmath.js has the same two numbers.
const minTextPt, maxTextPt = 7, 120

const objSelect = `SELECT o.id, s.pos, s.issue_id, o.kind, o.x, o.y, o.w, o.h, o.z, o.version, o."by", o.auto,
	coalesce(o.file, ''), o.fx, o.fy, o.body, coalesce(o.font, 'serif'), coalesce(o.size, 11), coalesce(o.color, 'black')
	FROM object o JOIN spread s ON s.id = o.spread_id `

func (t *deskTx) objs(where string, args ...any) ([]*deskObj, error) {
	rows, err := t.tx.Query(objSelect+where, args...)
	if err != nil {
		return nil, err
	}
	var out []*deskObj
	for rows.Next() {
		o := &deskObj{}
		var auto int
		var fx, fy float64
		var body sql.NullString
		if err := rows.Scan(&o.ID, &o.Spread, &o.issue, &o.Kind, &o.X, &o.Y, &o.W, &o.H, &o.Z, &o.Version, &o.By, &auto,
			&o.File, &fx, &fy, &body, &o.Font, &o.Size, &o.Color); err != nil {
			rows.Close()
			return nil, err
		}
		o.Auto = auto != 0
		if o.Kind == "photo" {
			o.FX, o.FY, o.Font, o.Size, o.Color = &fx, &fy, "", 0, ""
			o.PW, o.PH = t.d.dim(o.File)
			miss := o.PW == 0
			o.Missing = &miss
		} else {
			o.File = ""
			b := body.String
			o.Body = &b
		}
		out = append(out, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for _, o := range out {
		if o.Kind == "colophon" {
			b, err := t.colophon(*o.Body)
			if err != nil {
				return nil, err
			}
			o.Free, o.Body = o.Body, &b
		}
	}
	return out, nil
}

// colophon is the text the colophon shows: the free line stored in it, after the authors
// and albums of the photos on the pages, as the PDF prints it (writeColophons).
// shortcut: the desk shows it as it was when the issue was read; it follows the photos at the next reload.
func (t *deskTx) colophon(free string) (string, error) {
	var lang string
	if err := t.tx.QueryRow(`SELECT lang FROM issue WHERE id = ?`, t.id).Scan(&lang); err != nil {
		return "", err
	}
	is := &issue{Lang: lang, Spreads: [][]object{{{Kind: "colophon", Body: free}}}}
	rows, err := t.tx.Query(`SELECT DISTINCT o.file FROM object o JOIN spread s ON s.id = o.spread_id
		WHERE s.issue_id = ? AND o.kind = 'photo'`, t.id)
	if err != nil {
		return "", err
	}
	for rows.Next() {
		var f string
		if err := rows.Scan(&f); err != nil {
			rows.Close()
			return "", err
		}
		is.Spreads = append(is.Spreads, []object{{Kind: "photo", File: f}})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return "", err
	}
	manual, err := loadAuthors(t.tx)
	if err != nil {
		return "", err
	}
	writeColophons(is, t.d.albums.dir, manual)
	return is.Spreads[0][0].Body, nil
}

func (t *deskTx) obj(id int64) (*deskObj, error) {
	list, err := t.objs(`WHERE o.id = ?`, id)
	if len(list) == 0 {
		return nil, err
	}
	return list[0], err
}

// ---- state ----

func (d *deskAPI) state(w http.ResponseWriter, r *http.Request, who string) {
	d.run(w, r, who, func(t *deskTx) (any, error) {
		rev, err := t.rev()
		if err != nil {
			return nil, err
		}
		type spread struct {
			Pos      int        `json:"pos"`
			Finished bool       `json:"finished"`
			Objects  []*deskObj `json:"objects"`
		}
		spreads := make([]spread, t.pages/2)
		for i := range spreads {
			spreads[i] = spread{Pos: i, Objects: []*deskObj{}}
		}
		rows, err := t.tx.Query(`SELECT pos, finished FROM spread WHERE issue_id = ? AND pos < ?`, t.id, t.pages/2)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var pos, fin int
			if err := rows.Scan(&pos, &fin); err != nil {
				rows.Close()
				return nil, err
			}
			spreads[pos].Finished = fin != 0
		}
		rows.Close()
		list, err := t.objs(`WHERE s.issue_id = ? AND s.pos < ? ORDER BY s.pos, o.z, o.id`, t.id, t.pages/2)
		if err != nil {
			return nil, err
		}
		for _, o := range list {
			spreads[o.Spread].Objects = append(spreads[o.Spread].Objects, o)
		}
		type tray struct {
			File    string `json:"file"`
			PW      int    `json:"pw"`
			PH      int    `json:"ph"`
			Missing bool   `json:"missing"`
			Used    int    `json:"used"`
		}
		trays := []tray{}
		rows, err = t.tx.Query(`SELECT t.file, (SELECT count(*) FROM object o JOIN spread s ON s.id = o.spread_id
			WHERE s.issue_id = t.issue_id AND o.kind = 'photo' AND o.file = t.file)
			FROM tray t WHERE t.issue_id = ? ORDER BY t.added, t.rowid`, t.id)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var x tray
			if err := rows.Scan(&x.File, &x.Used); err != nil {
				rows.Close()
				return nil, err
			}
			trays = append(trays, x)
		}
		rows.Close()
		for i := range trays {
			trays[i].PW, trays[i].PH = d.dim(trays[i].File)
			trays[i].Missing = trays[i].PW == 0
		}
		return map[string]any{"id": t.id, "name": t.name, "pages": t.pages, "rev": rev,
			"me": map[string]string{"name": who}, "spreads": spreads, "tray": trays}, nil
	})
}

// ---- gestures ----

func readJSON(w http.ResponseWriter, r *http.Request, v any) error {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		return &deskErr{415, map[string]any{"error": "unsupported", "message": "La richiesta deve essere application/json."}}
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<20)).Decode(v); err != nil {
		return invalid("Richiesta non valida.")
	}
	return nil
}

func (d *deskAPI) gesture(w http.ResponseWriter, r *http.Request, who string) {
	var req struct{ Ops []opIn }
	if err := readJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	if len(req.Ops) == 0 || len(req.Ops) > deskMaxOps {
		fail(w, invalid("Un gesto ha da 1 a %d operazioni.", deskMaxOps))
		return
	}
	d.run(w, r, who, func(t *deskTx) (any, error) {
		for _, op := range req.Ops {
			var err error
			switch op.Op {
			case "put":
				if op.Obj == nil {
					err = invalid("Manca l'oggetto.")
				} else {
					err = t.put(op.Obj, op.IfVersion, op.Restore)
				}
			case "del":
				err = t.del(op.ID, op.IfVersion)
			case "finished":
				err = t.finish(op.Spread, op.Value)
			default:
				err = invalid("Operazione sconosciuta.")
			}
			if err != nil {
				return nil, err
			}
		}
		return t.result()
	})
}

// conflict says, in the language of the request, that somebody got there first.
func (t *deskTx) conflict(id int64, by, key string) *deskErr {
	name := by
	if name == "" {
		name = tr(t.lang, "conflict.someone")
	}
	return &deskErr{409, map[string]any{"error": "conflict", "id": id, "by": by, "message": tr(t.lang, key, "by", name)}}
}

// find loads an object of this issue: nil when it does not exist; 404 when it belongs to another issue.
// A missing object with ifVersion set was removed by someone since: that is a conflict, not a 404.
func (t *deskTx) find(id int64, ifV *int) (*deskObj, error) {
	o, err := t.obj(id)
	if err != nil {
		return nil, err
	}
	if o != nil && o.issue != t.id {
		return nil, errNotFound
	}
	if o != nil {
		if name, held := t.d.live.holder(t.id, o.ID, t.client); held {
			return nil, t.conflict(o.ID, name, "conflict.writing")
		}
	}
	if o != nil && ifV != nil && *ifV != o.Version {
		return nil, t.conflict(o.ID, o.By, "conflict.changed")
	}
	return o, nil
}

func (t *deskTx) put(o *objIn, ifV *int, restore bool) error {
	if o.ID == nil {
		return t.create(o, false)
	}
	cur, err := t.find(*o.ID, ifV)
	if err != nil {
		return err
	}
	if cur != nil && restore { // SQLite hands out the id of a removed object again: it is not the one to put back
		return t.conflict(cur.ID, cur.By, "conflict.taken")
	}
	if cur == nil {
		switch {
		case restore && *o.ID > 0:
			return t.create(o, true)
		case ifV != nil:
			return t.conflict(*o.ID, "", "conflict.gone")
		}
		return errNotFound
	}
	n := *cur
	for _, s := range []struct {
		dst *float64
		src *float64
	}{{&n.X, o.X}, {&n.Y, o.Y}, {&n.W, o.W}, {&n.H, o.H}} {
		if s.src != nil {
			*s.dst = *s.src
		}
	}
	if o.Z != nil {
		n.Z = *o.Z
	}
	if n.Kind == "photo" {
		n.FX, n.FY = cmp(o.FX, n.FX), cmp(o.FY, n.FY)
		if o.File != nil { // «Sostituisci foto»: the frame stays, the photo changes (and Annulla puts it back)
			n.File = *o.File
		}
	} else if n.Kind == "colophon" && o.Free != nil { // FotoZine writes the rest of it (SPEC 6)
		free := strings.Join(strings.Fields(*o.Free), " ")
		if utf8.RuneCountInString(free) > deskMaxFree {
			return invalid("La riga libera può avere al massimo %d caratteri.", deskMaxFree)
		}
		n.Free = &free
	} else if n.Kind == "text" {
		n.Body = cmp(o.Body, n.Body)
		if o.Font != nil {
			n.Font = *o.Font
		}
		if o.Size != nil {
			n.Size = *o.Size
		}
		if o.Color != nil {
			n.Color = *o.Color
		}
	}
	if err := t.d.validate(&n); err != nil {
		return err
	}
	if n.File != cur.File {
		if err := t.albumOn(n.File); err != nil {
			return err
		}
	}
	set, args := `x = ?, y = ?, w = ?, h = ?, z = ?`, []any{n.X, n.Y, n.W, n.H, n.Z}
	if n.Kind == "photo" {
		set, args = set+`, file = ?, fx = ?, fy = ?`, append(args, n.File, *n.FX, *n.FY)
	} else if n.Kind == "text" {
		set, args = set+`, body = ?, font = ?, size = ?, color = ?`, append(args, *n.Body, n.Font, n.Size, n.Color)
	} else if n.Kind == "colophon" {
		set, args = set+`, body = ?`, append(args, *n.Free) // the free line as it was, unless this gesture wrote it
	}
	if _, err := t.tx.Exec(`UPDATE object SET `+set+`, version = version + 1, "by" = ? WHERE id = ?`, append(args, t.who, n.ID)...); err != nil {
		return err
	}
	after, err := t.obj(n.ID)
	t.changes = append(t.changes, deskChange{cur, after})
	return err
}

func cmp[T any](a, b *T) *T {
	if a != nil {
		return a
	}
	return b
}

func (t *deskTx) create(o *objIn, restore bool) error {
	if o.Spread == nil || o.Kind == nil || o.X == nil || o.Y == nil || o.W == nil || o.H == nil {
		return invalid("Mancano la doppia, il tipo o le misure dell'oggetto.")
	}
	if *o.Spread < 0 || *o.Spread >= t.pages/2 {
		return invalid("Questa doppia non c'è nel numero.")
	}
	n := &deskObj{Spread: *o.Spread, Kind: *o.Kind, X: *o.X, Y: *o.Y, W: *o.W, H: *o.H, Version: 1}
	switch n.Kind {
	case "photo":
		if o.File == nil || o.FX == nil || o.FY == nil {
			return invalid("Una foto ha bisogno del file e del punto al centro.")
		}
		n.File, n.FX, n.FY = *o.File, o.FX, o.FY
		if restore {
			if err := t.albumOn(n.File); err != nil {
				return err
			}
		}
	case "text":
		if o.Body == nil || o.Font == nil || o.Size == nil {
			return invalid("Un testo ha bisogno di testo, carattere e misura.")
		}
		n.Body, n.Font, n.Size = o.Body, *o.Font, *o.Size
		if o.Color != nil {
			n.Color = *o.Color
		}
	default:
		return invalid("Tipo di oggetto sconosciuto.")
	}
	z, err := t.top(n.Spread)
	if err != nil {
		return err
	}
	n.Z = z
	if restore {
		n.ID, n.Auto = *o.ID, o.Auto != nil && *o.Auto
		if o.Z != nil {
			n.Z = *o.Z
		}
		if o.Version != nil {
			n.Version = *o.Version + 1
		}
	}
	if err := t.d.validate(n); err != nil { // after z: a restored object brings its own
		return err
	}
	return t.insert(n)
}

// albumOn refuses a photo of an album taken off the issue meanwhile (settings.go).
func (t *deskTx) albumOn(file string) error {
	album, _, ok := strings.Cut(file, "/")
	if !ok {
		return nil
	}
	var has bool
	if err := t.tx.QueryRow(`SELECT EXISTS(SELECT 1 FROM issue_album WHERE issue_id = ? AND album = ?)`, t.id, album).Scan(&has); err != nil {
		return err
	}
	if !has {
		return t.conflict(0, "", "conflict.album")
	}
	return nil
}

// top is the z that puts an object above all the others of a spread.
func (t *deskTx) top(pos int) (z int, err error) {
	err = t.tx.QueryRow(`SELECT coalesce(max(o.z) + 1, 0) FROM object o JOIN spread s ON s.id = o.spread_id
		WHERE s.issue_id = ? AND s.pos = ?`, t.id, pos).Scan(&z)
	return min(z, maxZ), err // an object already at the limit must not block every new one
}

// insert writes a validated object (with its own id if it has one) and records the change.
func (t *deskTx) insert(n *deskObj) error {
	var sid int64
	if err := t.tx.QueryRow(`SELECT id FROM spread WHERE issue_id = ? AND pos = ?`, t.id, n.Spread).Scan(&sid); err != nil {
		return err
	}
	var id, file, fx, fy, body, font, size, color any
	if n.ID != 0 {
		id = n.ID
	}
	if n.Kind == "photo" {
		file, fx, fy = n.File, *n.FX, *n.FY
	} else {
		body, font, size, color = *n.Body, n.Font, n.Size, n.Color
	}
	res, err := t.tx.Exec(`INSERT INTO object (id, spread_id, kind, x, y, w, h, z, file, fx, fy, body, font, size, color, version, "by", auto)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, coalesce(?, 0.5), coalesce(?, 0.5), ?, ?, ?, ?, ?, ?, ?)`,
		id, sid, n.Kind, n.X, n.Y, n.W, n.H, n.Z, file, fx, fy, body, font, size, color, n.Version, t.who, n.Auto)
	if err != nil {
		return err
	}
	if n.ID == 0 {
		n.ID, _ = res.LastInsertId()
	}
	after, err := t.obj(n.ID)
	t.changes = append(t.changes, deskChange{nil, after})
	return err
}

func (t *deskTx) del(id int64, ifV *int) error {
	cur, err := t.find(id, ifV)
	if err != nil {
		return err
	}
	if cur == nil {
		if ifV != nil {
			return t.conflict(id, "", "conflict.gone")
		}
		return errNotFound
	}
	if cur.Kind != "photo" && cur.Kind != "text" {
		return invalid("Questo non si toglie.")
	}
	if _, err := t.tx.Exec(`DELETE FROM object WHERE id = ?`, id); err != nil {
		return err
	}
	t.changes = append(t.changes, deskChange{cur, nil})
	return nil
}

func (t *deskTx) finish(pos *int, v *bool) error {
	if pos == nil || v == nil || *pos < 0 || *pos >= t.pages/2 {
		return invalid("Per segnare «Finita» servono la doppia e il valore.")
	}
	if _, err := t.tx.Exec(`UPDATE spread SET finished = ? WHERE issue_id = ? AND pos = ?`, *v, t.id, *pos); err != nil {
		return err
	}
	t.finished = append(t.finished, deskFin{*pos, *v})
	return nil
}

// validate applies the rules of the contract to an object as it will be stored.
func (d *deskAPI) validate(n *deskObj) error {
	for _, v := range []float64{n.X, n.Y, n.W, n.H} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return invalid("Le misure devono essere numeri.")
		}
	}
	maxH, msg := maxObjectMM, fmt.Sprintf("Larghezza e altezza devono stare fra 0 e %d mm.", int(maxObjectMM))
	if n.Kind == "text" {
		maxH, msg = maxTextH, fmt.Sprintf("La larghezza deve stare fra 0 e %d mm e l'altezza fra 0 e %d mm.", int(maxObjectMM), int(maxTextH))
	}
	if n.W <= 0 || n.W > maxObjectMM || n.H <= 0 || n.H > maxH {
		return invalid("%s", msg)
	}
	if n.Z < -maxZ || n.Z > maxZ {
		return invalid("La posizione in alto o in basso è fuori misura.")
	}
	if !(n.X+n.W > -bleedMM && n.X < spreadW+bleedMM && n.Y+n.H > -bleedMM && n.Y < pageH+bleedMM) {
		return invalid("L'oggetto deve stare sulla doppia pagina.")
	}
	if n.Kind == "photo" {
		if n.FX == nil || n.FY == nil || !(*n.FX >= 0 && *n.FX <= 1 && *n.FY >= 0 && *n.FY <= 1) {
			return invalid("Il punto della foto al centro deve stare fra 0 e 1.")
		}
		_, err := d.resolve(n.File)
		return err
	}
	if n.Font != "serif" && n.Font != "sans" {
		return invalid("Il carattere può essere solo con grazie o senza grazie.")
	}
	if !(n.Size >= minTextPt && n.Size <= maxTextPt) { // also false for NaN
		return invalid("La misura del testo va da %d a %d punti.", minTextPt, maxTextPt)
	}
	if n.Color == "" {
		n.Color = "black"
	}
	if n.Color != "black" && n.Color != "white" {
		return invalid("Il colore del testo può essere solo nero o bianco.")
	}
	if n.Body == nil || utf8.RuneCountInString(*n.Body) > deskMaxBody {
		return invalid("Il testo può avere al massimo %d caratteri.", deskMaxBody)
	}
	return nil
}

// ---- models ----

type slot struct{ x, y, w, h float64 } // fractions of a page (x over 1 is the right page), as in the guided test

var (
	right  = slot{1.12, .1, .76, .66}
	bleedR = slot{1, -bleedMM / pageH, 1 + bleedMM/pageW, 1 + 2*bleedMM/pageH}
)

type textSlot struct {
	x, y, w, size float64
	key           string
}

var deskModels = map[string]struct {
	photos []slot
	texts  []textSlot
}{
	"margine": {[]slot{{.12, .1, .76, .66}, right}, nil},
	"vivo":    {[]slot{bleedR}, []textSlot{{.12, .78, .76, 9, "text.caption"}}},
	"due":     {[]slot{{.1, .08, .8, .41}, {.1, .51, .8, .41}, right}, nil},
	"testo":   {[]slot{right}, []textSlot{{.14, .12, .72, 30, "insp.size30"}, {.14, .32, .72, 11, "text.placeholder"}}},
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

// textH estimates the height of a text (lines x size x 1.3); the page measures it again.
func textH(body string, pt, w float64) float64 {
	mm := pt * 25.4 / 72
	lines := math.Max(1, math.Ceil(float64(utf8.RuneCountInString(body))*mm*0.5/w))
	return round2(lines * mm * 1.3)
}

func (d *deskAPI) model(w http.ResponseWriter, r *http.Request, who string) {
	var req struct {
		Spread *int
		Model  string
		Lang   string
	}
	if err := readJSON(w, r, &req); err != nil {
		fail(w, err)
		return
	}
	m, ok := deskModels[req.Model]
	if !ok || !slices.Contains(supportedLangs, req.Lang) || req.Spread == nil {
		fail(w, invalid("Modello, doppia o lingua non validi."))
		return
	}
	d.run(w, r, who, func(t *deskTx) (any, error) {
		pos := *req.Spread
		if pos < 0 || pos >= t.pages/2 {
			return nil, invalid("Questa doppia non c'è nel numero.")
		}
		var files []string
		rows, err := t.tx.Query(`SELECT file FROM tray WHERE issue_id = ? ORDER BY added, rowid`, t.id)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var f string
			if err := rows.Scan(&f); err != nil {
				rows.Close()
				return nil, err
			}
			files = append(files, f)
		}
		rows.Close()
		if len(files) == 0 {
			return nil, invalid("Prima metti qualche foto sul tavolo.")
		}
		var here []string // a missing photo would only be a grey frame: skip it unless nothing else is left
		for _, f := range files {
			if pw, _ := t.d.dim(f); pw > 0 {
				here = append(here, f)
			}
		}
		if len(here) > 0 {
			files = here
		}
		old, err := t.objs(`WHERE s.issue_id = ? AND s.pos = ? AND o.auto = 0 ORDER BY o.z, o.id`, t.id, pos)
		if err != nil {
			return nil, err
		}
		for _, o := range old {
			if _, held := t.d.live.holder(t.id, o.ID, t.client); held {
				continue // somebody is writing in it: the model leaves it, like FotoZine's own texts
			}
			if _, err := t.tx.Exec(`DELETE FROM object WHERE id = ?`, o.ID); err != nil {
				return nil, err
			}
			t.changes = append(t.changes, deskChange{o, nil})
		}
		used := map[string]int{} // counted after the removal: what the model replaces does not count
		rows, err = t.tx.Query(`SELECT o.file, count(*) FROM object o JOIN spread s ON s.id = o.spread_id
			WHERE s.issue_id = ? AND o.kind = 'photo' GROUP BY o.file`, t.id)
		if err != nil {
			return nil, err
		}
		for rows.Next() {
			var f string
			var n int
			if err := rows.Scan(&f, &n); err != nil {
				rows.Close()
				return nil, err
			}
			used[f] = n
		}
		rows.Close()
		sort.SliceStable(files, func(i, j int) bool { return used[files[i]] < used[files[j]] })
		put := func(n *deskObj) error {
			n.Spread, n.Version = pos, 1
			z, err := t.top(pos)
			n.Z = z
			if err != nil {
				return err
			}
			return t.insert(n)
		}
		half := 0.5
		for i, s := range m.photos {
			if i >= len(files) {
				break // fewer photos than places: only the places that can be filled
			}
			if err := put(&deskObj{Kind: "photo", X: round2(s.x * pageW), Y: round2(s.y * pageH), W: round2(s.w * pageW),
				H: round2(s.h * pageH), File: files[i], FX: &half, FY: &half}); err != nil {
				return nil, err
			}
		}
		for _, s := range m.texts {
			body, wd := tr(req.Lang, s.key), round2(s.w*pageW)
			if err := put(&deskObj{Kind: "text", X: round2(s.x * pageW), Y: round2(s.y * pageH), W: wd,
				H: textH(body, s.size, wd), Body: &body, Font: "serif", Size: s.size, Color: "black"}); err != nil {
				return nil, err
			}
		}
		return t.result()
	})
}

// ---- pages, files and previews ----

// page serves the same file for every issue number: whether the issue exists is for the page to find out
// from the API, which answers 404 and makes it say "Numero non trovato" instead of showing JSON.
func (d *deskAPI) page(w http.ResponseWriter, r *http.Request, _ string) {
	page, err := webFiles.ReadFile("web/desk.html")
	if err != nil {
		fail(w, err)
		return
	}
	page = bytes.Replace(page, []byte(`<html lang="it">`), []byte(`<html lang="`+pickLang(r)+`">`), 1)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Write(page)
}

// preview serves the reduced photo (long side n px), made the first time and kept in <data>/anteprime.
// shortcut: previews of changed files stay on disk, nothing sweeps them; sweep when the data folder grows.
func (d *deskAPI) preview(w http.ResponseWriter, r *http.Request, _ string) {
	file, n := r.URL.Query().Get("f"), r.URL.Query().Get("n")
	long, _ := strconv.Atoi(n)
	if long != 2000 && long != 400 {
		fail(w, invalid("La misura dell'anteprima è 2000 o 400."))
		return
	}
	src, err := d.resolve(file)
	if err != nil {
		fail(w, err)
		return
	}
	fi, err := os.Stat(src)
	if err != nil || !fi.Mode().IsRegular() {
		fail(w, errNotFound)
		return
	}
	pw, ph := d.dim(file)
	if pw == 0 { // there, but not a photo we can open (damaged, or over the pixel limit)
		fail(w, &deskErr{422, map[string]any{"error": "unreadable", "message": "La foto è illeggibile: è rovinata o troppo grande (oltre 300 megapixel)."}})
		return
	}
	sum := sha256.Sum256([]byte(file))
	key := fmt.Sprintf("%x-%d-%d-%d", sum[:8], fi.Size(), fi.ModTime().UnixNano(), long)
	dir := d.albums.thumb
	cache := filepath.Join(dir, key+".jpg")
	if err := d.makePreview(src, dir, cache, key, long, pw, ph); err != nil {
		fail(w, err)
		return
	}
	f, err := os.Open(cache)
	if err != nil {
		fail(w, err)
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=300")
	w.Header().Set("ETag", `"`+key+`"`)
	http.ServeContent(w, r, "", st.ModTime(), f)
}

// At most one reduction per processor at a time. reduceFn is a variable so that a test can watch it.
var (
	reduceSem = make(chan struct{}, runtime.NumCPU())
	reduceFn  = reducePhoto
)

// makePreview writes the cached JPEG unless it is there; one at a time per file and size.
func (d *deskAPI) makePreview(src, dir, cache, key string, long, pw, ph int) error {
	lock, _ := d.gen.LoadOrStore(key, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()
	if _, err := os.Stat(cache); err == nil {
		return nil
	}
	px := long // reducePhoto sizes by width: the long side is the width of a landscape photo only
	if ph > pw {
		px = int(math.Round(float64(long) * float64(pw) / float64(ph)))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	err := func() error {
		reduceSem <- struct{}{} // a decoded photo is hundreds of MB, and the page asks for many at once
		defer func() { <-reduceSem }()
		return reduceFn(src, cache+".tmp", (float64(px)-0.5)/printPPI*25.4)
	}()
	if err != nil {
		return err
	}
	return os.Rename(cache+".tmp", cache)
}

// ---- the desk subcommand ----

// deskMain runs the desk alone, without login: everybody is "Tu".
func deskMain(args []string) error {
	fl := flag.NewFlagSet("desk", flag.ContinueOnError)
	dbPath := fl.String("db", "fotozine.db", "SQLite database")
	album := fl.String("album", ".", "album folder (read only)")
	data := fl.String("data", "data", "folder for previews")
	listen := fl.String("listen", "127.0.0.1:8080", "address to listen on")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(*data, "anteprime"), 0o755); err != nil {
		return err
	}
	db, err := openDB(*dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	db.SetMaxOpenConns(1) // one writer; every query of the desk goes through its transaction
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	var first int64
	db.QueryRow(`SELECT coalesce(min(id), 0) FROM issue`).Scan(&first)
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	if ip := net.ParseIP(host); ip == nil || ip.IsUnspecified() {
		host = "localhost"
	}
	fmt.Printf("http://%s/numero/%d/scrivania\n", net.JoinHostPort(host, port), first)
	mux := http.NewServeMux()
	mux.Handle("GET /web/", webHandler())
	al := newAlbums(*album, filepath.Join(*data, "anteprime"))
	(&deskAPI{db: db, albums: al, who: func(*http.Request) (string, string, bool) { return "dev", "Tu", true }}).register(mux)
	return (&http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}).Serve(ln)
}
