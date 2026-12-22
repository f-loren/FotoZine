package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The whole round on the server, as the club will use it: login, a personal issue, the
// photos, the desk, Esporta and the PDF in the Fanzine folder; and nobody else sees it.
func TestWholeRound(t *testing.T) {
	a := newTestApp(t)
	a.srv.chrome, a.srv.fanzine = findChrome(t), filepath.Join(t.TempDir(), "Fanzine")
	a.Config.Handler = a.srv.routes()
	anna, bea := a.browser(t), a.browser(t)
	anna.login("anna")
	bea.login("bea")
	alb := "2026-11-16 Uscita di notte"
	id := anna.newIssue("Il giro", "8", "me", alb)
	for _, f := range []string{"13.jpg", "Anna Rossi 12.jpg"} {
		anna.do("POST", "/numero/"+id+"/tavolo", url.Values{"file": {alb + "/" + f}, "on": {"1"}}, nil)
	}
	api := func(b *browser, method, path, body string) (int, map[string]any) {
		t.Helper()
		req, _ := http.NewRequest(method, a.URL+path, strings.NewReader(body))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		res, err := b.c.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var out map[string]any
		json.NewDecoder(res.Body).Decode(&out)
		return res.StatusCode, out
	}

	// Without the login the pages send to it, and the API says 401.
	out := a.browser(t)
	for _, p := range []string{"/numero/" + id + "/scrivania", "/numero/" + id + "/esporta"} {
		if code, _, h := out.do("GET", p, nil, nil); code != http.StatusSeeOther || h.Get("Location") != "/accesso?torna="+url.QueryEscape(p) {
			t.Errorf("%s without login: %d %s", p, code, h.Get("Location"))
		}
	}
	for _, p := range []string{"/api/numero/" + id, "/api/numero/" + id + "/esporta/controlli"} {
		if code, _ := api(out, "GET", p, ""); code != http.StatusUnauthorized {
			t.Errorf("%s without login: %d", p, code)
		}
	}

	// Criterion 2 on every screen: for Bea the issue does not exist.
	for _, p := range []string{"/numero/" + id + "/foto", "/numero/" + id + "/esporta"} {
		if code, _ := bea.get(p); code != http.StatusNotFound {
			t.Errorf("Bea opens %s: %d", p, code)
		}
	}
	for _, p := range []string{"/api/numero/" + id, "/api/numero/" + id + "/esporta/controlli"} {
		if code, _ := api(bea, "GET", p, ""); code != http.StatusNotFound {
			t.Errorf("Bea reads %s: %d", p, code)
		}
	}

	// The desk: a model on the cover leaves the title; the colophon names the authors of the pages.
	if code, page := anna.get("/numero/" + id + "/scrivania"); code != 200 || !strings.Contains(page, "desk.js") {
		t.Fatalf("desk page: %d", code)
	}
	if code, r := api(anna, "POST", "/api/numero/"+id+"/modello", `{"spread":0,"model":"margine","lang":"it"}`); code != 200 {
		t.Fatalf("model: %d %v", code, r)
	}
	code, st := api(anna, "GET", "/api/numero/"+id, "")
	if code != 200 {
		t.Fatalf("desk state: %d", code)
	}
	var title, colophon string
	for _, sp := range st["spreads"].([]any) {
		for _, o := range sp.(map[string]any)["objects"].([]any) {
			o := o.(map[string]any)
			switch {
			case o["kind"] == "colophon":
				colophon, _ = o["body"].(string)
			case o["kind"] == "text" && o["auto"] == true:
				title, _ = o["body"].(string)
			}
		}
	}
	if title != "Il giro" || !strings.Contains(colophon, "Anna Rossi") || !strings.Contains(colophon, "Bea Verdi") {
		t.Errorf("after the model: title %q, colophon %q", title, colophon)
	}

	// Esporta: the list, the PDF at home in the Fanzine folder, its download.
	if code, r := api(anna, "GET", "/api/numero/"+id+"/esporta/controlli", ""); code != 200 || r["issue"] == nil {
		t.Fatalf("checks: %d %v", code, r)
	}
	code, r := api(anna, "POST", "/api/numero/"+id+"/esporta", `{"kind":"home"}`)
	if code != 200 {
		t.Fatalf("export: %d %v", code, r)
	}
	if _, err := os.Stat(filepath.Join(a.srv.fanzine, r["name"].(string))); err != nil {
		t.Fatal(err)
	}
	code, pdf, h := anna.do("GET", r["url"].(string), nil, nil)
	if code != 200 || h.Get("Content-Type") != "application/pdf" || !strings.HasPrefix(pdf, "%PDF") {
		t.Errorf("download: %d %s", code, h.Get("Content-Type"))
	}
	if code, _, _ := bea.do("GET", r["url"].(string), nil, nil); code != http.StatusNotFound {
		t.Errorf("Bea downloads Anna's PDF: %d", code)
	}
}
