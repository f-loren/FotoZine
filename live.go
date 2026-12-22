// Live work (step 4, SPEC 7): who is on an issue, their cursors, and every change as it happens.
//
//	GET  /api/numero/{id}/dal-vivo   server-sent events: hello {client, you}, people [...], at {client, x, y, objs},
//	                                 change {rev, changes, finished}, reload, gone, ping
//	POST /api/numero/{id}/dal-vivo   {client, spread, x, y, edit, objs}: where I am, the text I hold,
//	                                 what I am moving (x, y null: the pointer is off the sheet)
//
// Nothing here is saved. A window that has not posted for liveTTL is gone, and its text is free again;
// the page posts in answer to every ping, so a hidden tab (whose timers are slowed down) stays.
// A gesture names its window in the X-Client header: the others get the change, and its own text stays writable.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
)

const (
	personColors = 3  // persona-1…3 of DESIGN.md
	liveQueue    = 64 // messages waiting for one window; a slower one is dropped and comes back
)

// Variables so that a test can shorten them. FrameClub's connection closes a silent one after 100 s.
var (
	livePing = 10 * time.Second
	liveTTL  = 25 * time.Second
)

type peer struct {
	sub, name string
	color     int
	spread    int
	edit      int64 // the text this window holds, 0 none
	seen      time.Time
	ch        chan []byte // closed when the window is dropped
}

type hub struct {
	mu    sync.Mutex
	rooms map[int64]map[string]*peer // issue → window
}

func newHub() *hub { return &hub{rooms: map[int64]map[string]*peer{}} }

func personKey(sub string) string {
	h := sha256.Sum256([]byte(sub))
	return fmt.Sprintf("%x", h[:6])
}

func message(event string, v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // only our own types are sent
	}
	return fmt.Appendf(nil, "event: %s\ndata: %s\n\n", event, b)
}

func (h *hub) join(issue int64, sub, name string) (string, *peer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	room := h.rooms[issue]
	if room == nil {
		room = map[string]*peer{}
		h.rooms[issue] = room
	}
	// A person keeps one colour in all their windows; a new one takes the first that is free.
	color, taken := 0, map[int]bool{}
	for _, p := range room {
		taken[p.color] = true
		if p.sub == sub {
			color = p.color
		}
	}
	for c := 1; color == 0 && c <= personColors; c++ {
		if !taken[c] {
			color = c
		}
	}
	if color == 0 {
		color = 1 + len(room)%personColors
	}
	id := random(9)
	p := &peer{sub: sub, name: name, color: color, seen: time.Now(), ch: make(chan []byte, liveQueue)}
	room[id] = p
	p.ch <- message("hello", map[string]any{"client": id, "you": personKey(sub)})
	h.people(issue)
	return id, p
}

// drop removes a window and tells the others. The lock is held.
func (h *hub) drop(issue int64, id string) {
	p := h.rooms[issue][id]
	if p == nil {
		return
	}
	delete(h.rooms[issue], id)
	close(p.ch)
	if len(h.rooms[issue]) == 0 {
		delete(h.rooms, issue)
		return
	}
	h.people(issue)
}

func (h *hub) leave(issue int64, id string) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.drop(issue, id)
}

// write queues a message for every window of an issue but one. The lock is held.
func (h *hub) write(issue int64, except string, m []byte) {
	var slow []string
	for id, p := range h.rooms[issue] {
		if id == except {
			continue
		}
		select {
		case p.ch <- m:
		default:
			slow = append(slow, id)
		}
	}
	for _, id := range slow {
		h.drop(issue, id)
	}
}

func (h *hub) send(issue int64, except, event string, v any) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.write(issue, except, message(event, v))
}

// people sends everybody the list of who is here. The lock is held.
func (h *hub) people(issue int64) {
	type view struct {
		Client string `json:"client"`
		Who    string `json:"who"`
		Name   string `json:"name"`
		Color  int    `json:"color"`
		Spread int    `json:"spread"`
		Edit   int64  `json:"edit"`
	}
	list := []view{}
	for id, p := range h.rooms[issue] {
		list = append(list, view{id, personKey(p.sub), p.name, p.color, p.spread, p.edit})
	}
	slices.SortFunc(list, func(a, b view) int { return a.Color - b.Color })
	h.write(issue, "", message("people", list))
}

// count is how many persons have the issue open now, without me.
func (h *hub) count(issue int64, me string) int {
	h.mu.Lock()
	defer h.mu.Unlock()
	subs := map[string]bool{}
	for _, p := range h.rooms[issue] {
		if p.sub != me {
			subs[p.sub] = true
		}
	}
	return len(subs)
}

// holder says who is writing in a text, when it is not the window asking (decision 37).
func (h *hub) holder(issue, obj int64, client string) (string, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.held(issue, obj, client)
}

func (h *hub) held(issue, obj int64, client string) (string, bool) {
	for id, p := range h.rooms[issue] {
		if id != client && p.edit == obj && time.Since(p.seen) < liveTTL {
			return p.name, true
		}
	}
	return "", false
}

// liveObj is an object as somebody is moving or writing it, before it is saved.
type liveObj struct {
	ID   int64    `json:"id"`
	X    *float64 `json:"x,omitempty"`
	Y    *float64 `json:"y,omitempty"`
	W    *float64 `json:"w,omitempty"`
	H    *float64 `json:"h,omitempty"`
	FX   *float64 `json:"fx,omitempty"`
	FY   *float64 `json:"fy,omitempty"`
	Body *string  `json:"body,omitempty"`
}

type liveAt struct {
	Client string     `json:"client"`
	Spread int        `json:"spread"`
	X      *float64   `json:"x"`
	Y      *float64   `json:"y"`
	Edit   int64      `json:"edit"`
	Objs   *[]liveObj `json:"objs,omitempty"` // absent: as before; empty: nothing is being moved any more
}

// at records where a window is and tells the others. A text held by another window is refused, with their name.
func (h *hub) at(issue int64, sub string, a liveAt) (holder string, found bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.rooms[issue][a.Client]
	if p == nil || p.sub != sub {
		return "", false
	}
	p.seen = time.Now()
	if a.Edit != 0 {
		if name, held := h.held(issue, a.Edit, a.Client); held {
			return name, true
		}
	}
	if p.spread != a.Spread || p.edit != a.Edit {
		p.spread, p.edit = a.Spread, a.Edit
		h.people(issue)
	}
	h.write(issue, a.Client, message("at", a))
	return "", true
}

func (h *hub) stale(issue int64, id string) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	p := h.rooms[issue][id]
	return p == nil || time.Since(p.seen) >= liveTTL
}

// visible is the issue of the address, if the person of the request (still logged in) may see it.
func (d *deskAPI) visible(r *http.Request) (issue int64, sub, name string, ok bool) {
	sub, name, ok = d.who(r)
	issue, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if !ok || err != nil {
		return 0, "", "", false
	}
	var one int
	err = d.db.QueryRowContext(r.Context(), `SELECT 1 FROM issue WHERE id = ? AND (owner IS NULL OR owner = ?)`, issue, sub).Scan(&one)
	return issue, sub, name, err == nil
}

func (d *deskAPI) stream(w http.ResponseWriter, r *http.Request, _ string) {
	issue, sub, name, ok := d.visible(r)
	if !ok {
		fail(w, errNotFound)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform") // a proxy must pass each message on as it comes
	w.Header().Set("X-Accel-Buffering", "no")
	rc := http.NewResponseController(w)
	defer rc.SetWriteDeadline(time.Time{})
	id, p := d.live.join(issue, sub, name)
	defer d.live.leave(issue, id)
	tick := time.NewTicker(livePing)
	defer tick.Stop()
	for {
		var m []byte
		select {
		case <-r.Context().Done():
			return
		case got, open := <-p.ch:
			if !open {
				return
			}
			m = got
		case <-tick.C:
			if _, _, _, ok := d.visible(r); !ok || d.live.stale(issue, id) {
				return
			}
			m = message("ping", struct{}{})
		}
		rc.SetWriteDeadline(time.Now().Add(livePing))
		if _, err := w.Write(m); err != nil {
			return
		}
		if rc.Flush() != nil {
			return
		}
	}
}

func (d *deskAPI) here(w http.ResponseWriter, r *http.Request, _ string) {
	issue, sub, _, ok := d.visible(r)
	if !ok {
		fail(w, errNotFound)
		return
	}
	var a liveAt
	if err := readJSON(w, r, &a); err != nil {
		fail(w, err)
		return
	}
	if a.Objs != nil {
		if len(*a.Objs) > deskMaxOps {
			fail(w, invalid("Troppi oggetti."))
			return
		}
		for _, o := range *a.Objs {
			if o.Body != nil && utf8.RuneCountInString(*o.Body) > deskMaxBody {
				fail(w, invalid("Il testo può avere al massimo %d caratteri.", deskMaxBody))
				return
			}
		}
	}
	holder, found := d.live.at(issue, sub, a)
	switch {
	case !found:
		fail(w, errNotFound) // dropped meanwhile: the page connects again
	case holder != "":
		reply(w, 409, map[string]any{"error": "conflict", "by": holder, "message": tr(pickLang(r), "conflict.writing", "by", holder)})
	default:
		reply(w, 200, struct{}{})
	}
}
