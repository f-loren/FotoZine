package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/text/language"
)

// Every string the interface shows is in web/i18n/<lang>.json, one file per
// language with the same keys (a test checks it). The browser reads the same
// files (web/i18n.js), so the Go server and the pages say the same words.
// Placeholders are written {name}.

var supportedLangs = []string{"it", "en"}

const defaultLang = "it"

var strs = loadStrings()

func loadStrings() map[string]map[string]string {
	m := map[string]map[string]string{}
	for _, l := range supportedLangs {
		var v map[string]string
		b, err := webFiles.ReadFile("web/i18n/" + l + ".json")
		if err == nil {
			err = json.Unmarshal(b, &v)
		}
		if err != nil {
			panic(fmt.Sprintf("language file %s: %v", l, err)) // the files are embedded: a broken one is a build error
		}
		m[l] = v
	}
	return m
}

// tr gives the string of a key in a language; kv are placeholder name and
// value pairs. A key missing in the language falls back to Italian, then to
// the key itself, so a gap shows up as a key on screen and never as a crash.
func tr(lang, key string, kv ...string) string {
	s, ok := strs[lang][key]
	if !ok {
		if s, ok = strs[defaultLang][key]; !ok {
			return key
		}
	}
	if len(kv) == 0 {
		return s
	}
	pairs := make([]string, 0, len(kv))
	for i := 0; i+1 < len(kv); i += 2 {
		pairs = append(pairs, "{"+kv[i]+"}", kv[i+1])
	}
	return strings.NewReplacer(pairs...).Replace(s)
}

var langMatcher = language.NewMatcher([]language.Tag{language.Italian, language.English})

// pickLang is the language of a request: the one chosen from the menu (cookie
// "lang"), else the first the browser asks for that FotoZine speaks, else Italian.
func pickLang(r *http.Request) string {
	if c, err := r.Cookie("lang"); err == nil {
		for _, l := range supportedLangs {
			if c.Value == l {
				return l
			}
		}
	}
	tags, _, _ := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	if _, i, conf := langMatcher.Match(tags...); conf != language.No {
		return supportedLangs[i]
	}
	return defaultLang
}
