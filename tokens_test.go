package main

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"regexp"
	"strings"
	"testing"
)

// docs/tokens.json is the one list of colours and measures (decision 57); web/tokens.css is generated from it.
// page.css draws the printed fanzine, not the interface, so it stays out (decision 27).

func webFile(t *testing.T, name string) string {
	b, err := webFiles.ReadFile("web/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
}

func TestTokensCSSMatchesList(t *testing.T) {
	var list map[string]any
	file, err := os.ReadFile("docs/tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(file, &list); err != nil {
		t.Fatal(err)
	}
	css := map[string]string{}
	for _, m := range regexp.MustCompile(`--([a-z0-9-]+):\s*([^;]+);`).FindAllStringSubmatch(webFile(t, "tokens.css"), -1) {
		css[m[1]] = m[2]
	}
	ref := regexp.MustCompile(`\{([^}]+)\}`)
	name := func(path []string) string { // the generator leaves "classi" out of the name
		if path[0] == "classi" {
			path = path[1:]
		}
		return strings.Join(path, "-")
	}
	value := func(v any) string {
		switch v := v.(type) {
		case string:
			return ref.ReplaceAllStringFunc(v, func(r string) string { return "var(--" + name(strings.Split(r[1:len(r)-1], ".")) + ")" })
		case []any:
			var parts []string
			for _, p := range v {
				switch p := p.(type) {
				case string:
					parts = append(parts, p)
				case map[string]any: // one layer of a shadow
					parts = append(parts, fmt.Sprintf("%s %s %s %s %s", p["offsetX"], p["offsetY"], p["blur"], p["spread"], p["color"]))
				}
			}
			if _, curve := v[0].(string); curve && strings.HasPrefix(parts[0], ".") {
				return "cubic-bezier(" + strings.Join(parts, ", ") + ")"
			}
			return strings.Join(parts, ", ")
		}
		return fmt.Sprint(v)
	}
	seen := 0
	var walk func(node map[string]any, path []string)
	walk = func(node map[string]any, path []string) {
		if v, ok := node["$value"]; ok {
			seen++
			if got, want := css[name(path)], value(v); got != want {
				t.Errorf("--%s: tokens.css has %q, tokens.json has %q (generate tokens.css again)", name(path), got, want)
			}
			return
		}
		for k, child := range node {
			if c, ok := child.(map[string]any); ok {
				walk(c, append(append([]string{}, path...), k))
			}
		}
	}
	walk(list, nil)
	if seen != len(css) {
		t.Errorf("tokens.json has %d tokens, tokens.css has %d variables", seen, len(css))
	}
}

func TestNoHandWrittenValues(t *testing.T) {
	// The px still written by hand, per file (sizes of one piece only, and values off the scale). The count may only
	// go down: use a token, or add one to docs/tokens.json. A new style sheet starts from zero.
	most := map[string]int{"app.css": 144, "common.css": 21, "desk.css": 216, "esporta.css": 73}
	// Pseudo-elements that older browsers cut off from :root repeat the value as a fallback.
	fallbacks := strings.NewReplacer("var(--colore-velo-dialogo, rgba(0,0,0,.18))", "", "var(--durata-pressione, 160ms)", "")
	colour := regexp.MustCompile(`[;{]\s*[a-z-]+\s*:[^;{}]*?(#[0-9a-fA-F]{3,8}\b|\b(rgba?|hsla?|oklch)\(\s*[\d.]|\s(white|black)\b)`)
	timing := regexp.MustCompile(`(transition|animation)[a-z-]*\s*:[^;{}]*?(\s\d*\.?[1-9]\d*m?s\b|cubic-bezier\()`)
	px := regexp.MustCompile(`\b\d*\.?\d+px\b`)
	sheets, err := fs.Glob(webFiles, "web/*.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range sheets {
		name := strings.TrimPrefix(path, "web/")
		if name == "tokens.css" || name == "page.css" {
			continue
		}
		css := fallbacks.Replace(webFile(t, name))
		if m := colour.FindString(css); m != "" {
			t.Errorf("%s: colour written by hand, use a token of docs/tokens.json: %q", path, m)
		}
		if m := timing.FindString(css); m != "" {
			t.Errorf("%s: duration or curve written by hand, use a token of docs/tokens.json: %q", path, m)
		}
		if n := len(px.FindAllString(css, -1)); n != most[name] {
			t.Errorf("%s: %d sizes in px written by hand, expected %d: more means use a token, fewer means lower the number here", path, n, most[name])
		}
	}
}

func TestEveryPageLoadsTokens(t *testing.T) {
	pages, err := fs.Glob(webFiles, "web/*.html")
	if err != nil {
		t.Fatal(err)
	}
	sheet := regexp.MustCompile(`href="(?:/web/)?([a-z]+)\.css"`)
	for _, path := range pages {
		for _, head := range strings.Split(webFile(t, strings.TrimPrefix(path, "web/")), "<head")[1:] {
			loaded := false
			for _, m := range sheet.FindAllStringSubmatch(head, -1) {
				if m[1] == "tokens" {
					loaded = true
				} else if m[1] != "page" && !loaded {
					t.Errorf("%s loads %s.css without tokens.css before it", path, m[1])
				}
			}
		}
	}
}

func TestEveryVariableIsDefined(t *testing.T) {
	def := regexp.MustCompile(`(?:--([a-z0-9-]+)\s*:|setProperty\('--([a-z0-9-]+)')`)
	use := regexp.MustCompile(`var\(--([a-z0-9-]+)\)`)
	defined := map[string]bool{}
	used := map[string]string{}
	err := fs.WalkDir(webFiles, "web", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !regexp.MustCompile(`\.(css|js|html)$`).MatchString(path) {
			return err
		}
		s := webFile(t, strings.TrimPrefix(path, "web/"))
		for _, m := range def.FindAllStringSubmatch(s, -1) {
			defined[m[1]+m[2]] = true
		}
		for _, m := range use.FindAllStringSubmatch(s, -1) {
			used[m[1]] = path
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name, path := range used {
		if !defined[name] {
			t.Errorf("%s uses var(--%s), which is defined nowhere", path, name)
		}
	}
}
