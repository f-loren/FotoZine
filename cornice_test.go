package main

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// frame-ancestors: nobody by default, the club's Home when FOTOZINE_CORNICE is set (pages and Esporta).
func TestFrameAncestors(t *testing.T) {
	for _, c := range []struct{ cornice, want string }{
		{"", "frame-ancestors 'none'"},
		{"https://home.example.org", "frame-ancestors 'self' https://home.example.org"},
	} {
		a := newTestApp(t)
		a.srv.cornice = c.cornice
		a.Config.Handler = a.srv.routes()
		b := a.browser(t)
		b.login("anna")
		id := b.newIssue("N", "8", "group")
		for _, p := range []string{"/", "/numero/" + id + "/esporta"} {
			_, _, h := b.do("GET", p, nil, nil)
			if csp := h.Get("Content-Security-Policy"); !strings.Contains(csp, c.want+";") && !strings.HasSuffix(csp, c.want) {
				t.Errorf("cornice %q, %s: %q", c.cornice, p, csp)
			}
		}
	}
}

func TestCorniceOrigin(t *testing.T) {
	for o, ok := range map[string]bool{"https://home.example.org": true, "https://h.org:8443": true, "http://h.org": false,
		"https://h.org/x": false, "https://h.org;x": false, "https://h.org?a": false, "home.org": false} {
		if corniceOrigin.MatchString(o) != ok {
			t.Errorf("%q: want %v", o, ok)
		}
	}
}

// Inside the Home's frame /accesso is a page with one button; in the small window and in a plain tab it is the login;
// the window's return closes itself and tells the frame.
func TestLoginInFrame(t *testing.T) {
	a := newTestApp(t)
	b := a.browser(t)
	framed := http.Header{"Sec-Fetch-Dest": {"iframe"}}
	// The frame remembers the page asked for, and only one of ours.
	for torna, want := range map[string]string{"/numero/3/foto": "/numero/3/foto", "javascript:alert(1)": "/"} {
		if _, body, _ := b.do("GET", "/accesso?torna="+url.QueryEscape(torna), nil, framed); !strings.Contains(body, `data-torna="`+want+`"`) {
			t.Errorf("frame for %q: %s", torna, body)
		}
	}
	code, body, _ := b.do("GET", "/accesso", nil, framed)
	if code != http.StatusOK || !strings.Contains(body, "Entra con FrameClub") || !strings.Contains(body, "/web/cornice.js") {
		t.Fatalf("in a frame: %d %.200s", code, body)
	}
	if code, _, _ = b.do("GET", "/accesso", nil, nil); code != http.StatusSeeOther {
		t.Fatalf("plain tab: %d", code)
	}
	code, _, h := b.do("GET", "/accesso?finestra=1", nil, http.Header{"Sec-Fetch-Dest": {"document"}})
	if code != http.StatusSeeOther {
		t.Fatalf("small window: %d", code)
	}
	q := mustParse(t, h.Get("Location")).Query()
	a.club.challenge["code-anna"] = q.Get("code_challenge")
	code, body, h = b.do("GET", "/accesso/ritorno?code=code-anna&state="+url.QueryEscape(q.Get("state")), nil, nil)
	if code != http.StatusOK || !strings.Contains(body, "/web/finestra.js") || !strings.Contains(strings.Join(h.Values("Set-Cookie"), ";"), cookieSession) {
		t.Fatalf("return in the small window: %d %.200s", code, body)
	}
	if code, _ := b.get("/"); code != http.StatusOK {
		t.Fatalf("logged in after the small window: %d", code)
	}
	for _, f := range []string{"app.js", "cornice.js"} { // «pronto»: the Home hides its «Non si vede?» line
		if _, body := b.get("/web/" + f); !strings.Contains(body, "parent.postMessage({ frameclub: 'pronto' }, '*')") {
			t.Errorf("%s does not tell the Home that it is ready", f)
		}
	}
	for _, f := range []string{"cornice.js", "finestra.js"} {
		if code, body := b.get("/web/" + f); code != http.StatusOK || !strings.Contains(body, "frameclub-accesso") {
			t.Errorf("%s: %d", f, code)
		} else if f == "cornice.js" && !strings.Contains(body, "opaqueredirect") {
			t.Error("cornice.js has no fallback for browsers that split BroadcastChannel")
		}
	}
}

func mustParse(t testing.TB, s string) *url.URL {
	u, err := url.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return u
}
