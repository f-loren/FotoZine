package main

import (
	"html"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

// «Impostazioni del numero» (SPEC 3): what can change, what cannot, and that nothing is half done.
func TestSettings(t *testing.T) {
	a := newTestApp(t)
	anna, bea := a.browser(t), a.browser(t)
	anna.login("anna")
	a.club.who = "bea"
	bea.login("bea")
	night, windows := "2026-11-16 Uscita di notte", "2026-12-01 Finestre"
	id := anna.newIssue("Notte", "8", "me", night)
	at := "/numero/" + id + "/impostazioni"
	num := func(q string, args ...any) (n int) {
		t.Helper()
		if err := a.db.QueryRow(q, append([]any{id}, args...)...).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// The form as it is when it is opened now, with what the person puts in it.
	form := func(name, pages, who string, albums ...string) url.Values {
		t.Helper()
		v := url.Values{"name": {name}, "pages": {pages}, "who": {who}, "album": albums, "da": {"scrivania"}}
		_, body := anna.get(at)
		for _, m := range regexp.MustCompile(`name="(was_\w+)" value="([^"]*)"`).FindAllStringSubmatch(body, -1) {
			v.Add(m[1], html.UnescapeString(m[2]))
		}
		return v
	}
	colophonAt := func() int {
		return num(`SELECT s.pos FROM object o JOIN spread s ON s.id = o.spread_id WHERE s.issue_id = ? AND o.kind = 'colophon'`)
	}
	spreads := func() int { return num(`SELECT count(*) * 100 + max(pos) FROM spread WHERE issue_id = ?`) }

	// A personal issue is somebody else's: neither seen nor changed.
	code, _ := bea.get(at)
	mustCode(t, code, http.StatusNotFound, "settings of somebody else")
	code, _, _ = bea.post(at, form("Mio", "8", "group", night))
	mustCode(t, code, http.StatusNotFound, "saving the settings of somebody else")

	// Name, more pages, one more album. The colophon stays in the last spread; back to where one came from.
	code, _, h := anna.post(at, form("  Notte 2 ", "16", "me", night, windows, "non esiste"))
	mustCode(t, code, http.StatusSeeOther, "save")
	if h.Get("Location") != "/numero/"+id+"/scrivania" {
		t.Errorf("goes to %s", h.Get("Location"))
	}
	if num(`SELECT count(*) FROM issue WHERE id = ? AND name = 'Notte 2' AND pages = 16 AND owner IS NOT NULL`) != 1 {
		t.Error("name or pages not saved")
	}
	if colophonAt() != 7 || spreads() != 807 {
		t.Errorf("colophon on %d, spreads %d", colophonAt(), spreads())
	}
	if num(`SELECT count(*) FROM issue_album WHERE issue_id = ?`) != 2 {
		t.Error("albums not saved")
	}

	// A photo on page 13 (spread 6): 12 pages lose spreads 5 and 6, so no; its album stays; nothing else is saved.
	photo := night + "/13.jpg"
	for _, f := range []string{photo, windows + "/Carlo Neri 3.jpg"} {
		anna.post("/numero/"+id+"/tavolo", url.Values{"file": {f}, "on": {"1"}})
	}
	if _, err := a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', 160, 10, 90, 60, ? FROM spread WHERE issue_id = ? AND pos = 6`, photo, id); err != nil {
		t.Fatal(err)
	}
	code, body, _ := anna.post(at, form("Altro", "12", "group", windows))
	mustCode(t, code, http.StatusConflict, "what cannot be done")
	for _, w := range []string{"vanno prima svuotate queste: 12, 13.", "«Uscita di notte» non si può togliere: le sue foto stanno nelle pagine 13.", `value="Altro"`} {
		if !strings.Contains(body, w) {
			t.Errorf("the page does not say %q", w)
		}
	}
	if num(`SELECT count(*) FROM issue WHERE id = ? AND name = 'Notte 2' AND pages = 16 AND owner IS NOT NULL`) != 1 || spreads() != 807 {
		t.Error("something was saved although it could not all be done")
	}
	code, body, _ = anna.post(at, form(" ", "16", "me", night, windows))
	mustCode(t, code, http.StatusConflict, "no name")
	if !strings.Contains(body, "deve avere un nome") {
		t.Error("the page does not ask for a name")
	}
	code, _, _ = anna.post(at, form("Notte 2", "10", "me", night, windows))
	mustCode(t, code, http.StatusBadRequest, "10 pages")

	// The photo goes: fewer pages, and an album leaves with its photos on the tray.
	if _, err := a.db.Exec(`DELETE FROM object WHERE kind = 'photo'`); err != nil {
		t.Fatal(err)
	}
	code, _, _ = anna.post(at, form("Notte 2", "8", "group", night))
	mustCode(t, code, http.StatusSeeOther, "fewer pages")
	if colophonAt() != 3 || spreads() != 403 {
		t.Errorf("colophon on %d, spreads %d", colophonAt(), spreads())
	}
	if num(`SELECT count(*) FROM tray WHERE issue_id = ?`) != 1 || num(`SELECT count(*) FROM tray WHERE issue_id = ? AND file = ?`, photo) != 1 {
		t.Error("the tray must keep only the photos of the albums left")
	}

	// A form left open takes nothing back: Bea's window saves nothing it did not change.
	old := form("Notte 2", "8", "group", night)
	code, _, _ = anna.post(at, form("Notte 3", "12", "group", night, windows))
	mustCode(t, code, http.StatusSeeOther, "the other window")
	anna.post("/numero/"+id+"/tavolo", url.Values{"file": {windows + "/Carlo Neri 3.jpg"}, "on": {"1"}})
	code, _, _ = bea.post(at, old)
	mustCode(t, code, http.StatusSeeOther, "an old form")
	if num(`SELECT count(*) FROM issue WHERE id = ? AND name = 'Notte 3' AND pages = 12`) != 1 || num(`SELECT count(*) FROM issue_album WHERE issue_id = ?`) != 2 || num(`SELECT count(*) FROM tray WHERE issue_id = ?`) != 2 {
		t.Error("an old form took back what was saved after it was opened")
	}

	// A photo only in the bleed of page 6 still keeps its album, and the pages are those of before the change.
	if _, err := a.db.Exec(`INSERT INTO object (spread_id, kind, x, y, w, h, file) SELECT id, 'photo', -62, 10, 60, 40, ? FROM spread WHERE issue_id = ? AND pos = 5`, windows+"/Carlo Neri 3.jpg", id); err != nil {
		t.Fatal(err)
	}
	code, body, _ = anna.post(at, form("Notte 3", "16", "group", night))
	mustCode(t, code, http.StatusConflict, "an album in the bleed")
	if !strings.Contains(body, "le sue foto stanno nelle pagine 10.") {
		t.Error("wrong pages for the album")
	}

	// Now it is the group's: Bea opens it, and nobody makes it personal again.
	code, body = bea.get(at)
	mustCode(t, code, http.StatusOK, "settings of a group issue")
	if strings.Contains(body, `name="who"`) {
		t.Error("a group issue offers to become personal")
	}
	bea.post(at, form("Notte 3", "12", "me", night, windows))
	if num(`SELECT count(*) FROM issue WHERE id = ? AND owner IS NULL`) != 1 {
		t.Error("a group issue became personal")
	}
}

// An address that is not there answers with a page of FotoZine.
func TestUnknownPage(t *testing.T) {
	a := newTestApp(t)
	code, body := a.browser(t).get("/niente/qui")
	mustCode(t, code, http.StatusNotFound, "unknown page")
	if !strings.Contains(body, "Questa pagina non c&#39;è.") || !strings.Contains(body, "<title>") {
		t.Error("not a page of FotoZine: " + body)
	}
}
