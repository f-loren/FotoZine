package main

import (
	"bufio"
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

type liveEvent struct {
	name string
	data string
}

// listen opens the stream of issue 1 as who and gives its window id and what arrives; the channel closes with the stream.
func listen(t *testing.T, e *deskEnv, who string) (client string, events chan liveEvent) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	req, _ := http.NewRequestWithContext(ctx, "GET", e.srv.URL+"/api/numero/1/dal-vivo", nil)
	req.Header.Set("X-Who", who)
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != 200 || res.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("stream: %d %s", res.StatusCode, res.Header.Get("Content-Type"))
	}
	events = make(chan liveEvent, 100)
	go func() {
		defer close(events)
		defer res.Body.Close()
		var ev liveEvent
		for sc := bufio.NewScanner(res.Body); sc.Scan(); {
			switch k, v, _ := strings.Cut(sc.Text(), ": "); k {
			case "event":
				ev.name = v
			case "data":
				ev.data = v
				events <- ev
			}
		}
	}()
	var hello struct{ Client string }
	json.Unmarshal([]byte(next(t, events, "hello")), &hello)
	return hello.Client, events
}

// next waits for the next event of that name.
func next(t *testing.T, events chan liveEvent, name string) string {
	t.Helper()
	for {
		select {
		case ev, open := <-events:
			if !open {
				t.Fatalf("stream closed while waiting for %q", name)
			}
			if ev.name == name {
				return ev.data
			}
		case <-time.After(2 * time.Second):
			t.Fatalf("no %q event", name)
		}
	}
}

func TestLive(t *testing.T) {
	e := newDesk(t, "")
	a, forA := listen(t, e, "Anna")
	b, forB := listen(t, e, "Bruno")
	for !strings.Contains(next(t, forA, "people"), `"Bruno"`) {
	}

	// a gesture reaches the others, not the window that made it
	send := func(who, client, path string, body J) int {
		t.Helper()
		j, _ := json.Marshal(body)
		req, _ := http.NewRequest("POST", e.srv.URL+path, strings.NewReader(string(j)))
		req.Header.Set("X-Who", who)
		req.Header.Set("X-Client", client)
		req.Header.Set("Content-Type", "application/json")
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
		return res.StatusCode
	}
	gesto := func(who, client string, op J) int { return send(who, client, "/api/numero/1/gesto", J{"ops": []J{op}}) }
	here := func(who, client string, body J) int {
		body["client"] = client
		return send(who, client, "/api/numero/1/dal-vivo", body)
	}
	text := J{"spread": 1, "kind": "text", "x": 10, "y": 10, "w": 50, "h": 10, "body": "Ciao", "font": "serif", "size": 11}
	if code := gesto("Anna", a, J{"op": "put", "obj": text}); code != 200 {
		t.Fatal(code)
	}
	if got := next(t, forB, "change"); !strings.Contains(got, `"rev":1`) || !strings.Contains(got, `"Ciao"`) {
		t.Errorf("change for Bruno: %s", got)
	}
	id := e.n(`SELECT id FROM object`)

	// a text held by a window is not written, moved or removed by another (decision 37)
	if code := here("Anna", a, J{"spread": 1, "edit": id}); code != 200 {
		t.Fatal(code)
	}
	move := J{"op": "put", "obj": J{"id": id, "x": 20}}
	for what, code := range map[string]int{
		"hold the same text":  here("Bruno", b, J{"spread": 1, "edit": id}),
		"move it":             gesto("Bruno", b, move),
		"remove it":           gesto("Bruno", b, J{"op": "del", "id": id}),
		"move with no window": gesto("Anna", "", move),
	} {
		if code != 409 {
			t.Errorf("%s: %d, want 409", what, code)
		}
	}
	if code := gesto("Anna", a, move); code != 200 {
		t.Errorf("the holder moves it: %d", code)
	}
	if got := next(t, forB, "at"); !strings.Contains(got, `"client":"`+a+`"`) {
		t.Errorf("Bruno is not told where Anna is: %s", got)
	}
	if code := here("Bruno", a, J{"spread": 0}); code != 404 {
		t.Errorf("speaking for somebody else's window: %d, want 404", code)
	}
	if code := here("Bruno", b, J{"objs": []J{{"id": id, "body": strings.Repeat("a", deskMaxBody+1)}}}); code != 400 {
		t.Errorf("a draft too long: %d, want 400", code)
	}
}

func TestLiveWindowGoneFreesItsText(t *testing.T) {
	ping, ttl := livePing, liveTTL
	t.Cleanup(func() { livePing, liveTTL = ping, ttl }) // after the server is closed
	livePing, liveTTL = 30*time.Millisecond, 150*time.Millisecond
	e := newDesk(t, "")
	a, forA := listen(t, e, "Anna")
	code, _ := e.do("POST", "/api/numero/1/dal-vivo", "Anna", J{"client": a, "spread": 0, "edit": 7})
	if code != 200 {
		t.Fatal(code)
	}
	// Anna says nothing more: her stream is closed by the server, and the text is free
	for range forA {
	}
	b, _ := listen(t, e, "Bruno")
	if code, r := e.do("POST", "/api/numero/1/dal-vivo", "Bruno", J{"client": b, "spread": 0, "edit": 7}); code != 200 {
		t.Errorf("the text of a window gone: %d %v", code, r)
	}
}

func TestLiveWhoMayListen(t *testing.T) {
	e := newDesk(t, "")
	e.sql(`INSERT INTO issue (id, name, pages, owner) VALUES (2, 'Mio', 8, 'Anna')`)
	for who, want := range map[string]int{"Bruno": 404, "nessuno": 401} {
		if code, _ := e.do("GET", "/api/numero/2/dal-vivo", who, nil); code != want {
			t.Errorf("%s listens to Anna's issue: %d, want %d", who, code, want)
		}
		if code, _ := e.do("POST", "/api/numero/2/dal-vivo", who, J{}); code != want {
			t.Errorf("%s speaks on Anna's issue: %d, want %d", who, code, want)
		}
	}
}

// What changes outside the desk reaches the open desks, and the list of issues says who is in them.
func TestLiveFromTheOtherPages(t *testing.T) {
	a := newTestApp(t)
	anna := a.browser(t)
	anna.login("anna")
	alb := "2026-11-16 Uscita di notte"
	id := anna.newIssue("Notte", "8", "group", alb)
	n, _ := strconv.ParseInt(id, 10, 64)
	_, desk := a.srv.live.join(n, "bea", "Bea")
	heard := func(event string) {
		t.Helper()
		for {
			select {
			case m := <-desk.ch:
				if strings.HasPrefix(string(m), "event: "+event+"\n") {
					return
				}
			default:
				t.Fatalf("the open desk heard no %q", event)
			}
		}
	}
	if _, body := anna.get("/"); !strings.Contains(body, "1 persona ora") {
		t.Error("the list of issues does not say that somebody is in it")
	}
	anna.post("/numero/"+id+"/tavolo", url.Values{"file": {alb + "/13.jpg"}, "on": {"1"}})
	heard("reload")
	anna.post("/numero/"+id+"/elimina", url.Values{"confirm": {"1"}})
	heard("gone")
}
