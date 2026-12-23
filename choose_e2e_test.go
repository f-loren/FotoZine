package main

import (
	"net/url"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// «Scegli le foto» in a real browser (test/foto.e2e.mjs): the photo in grande, on an issue with one album.
func TestChooseBrowser(t *testing.T) {
	chrome := needNode(t)
	a := newTestApp(t)
	b := a.browser(t)
	b.login("anna")
	id := b.newIssue("Prova in grande", "16", "group", "2026-11-16 Uscita di notte")
	u, _ := url.Parse(a.URL)
	var cookies []string
	for _, c := range b.c.Jar.Cookies(u) {
		cookies = append(cookies, c.Name+"="+c.Value)
	}
	cmd := exec.Command("node", "--test", "test/foto.e2e.mjs")
	cmd.Env = append(os.Environ(), "FOTOZINE_PAGE="+a.URL+"/numero/"+id+"/foto", "FOTOZINE_COOKIE="+strings.Join(cookies, "; "), "FOTOZINE_CHROME="+chrome)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("browser run failed:\n%s", out)
	}
}
