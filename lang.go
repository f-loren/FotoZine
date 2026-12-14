package main

import (
	"html/template"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// On top of i18n.go (the files web/i18n/<code>.json, tr(), pickLang()):
//
//	in a page:      {{t "key"}}  {{t "key" "name" "value" ...}}  {{tn "key" n}}  {{lang}}  {{otherLang}}
//	in Go:          lg := pickLang(r); tr(lg, "key", "name", "value"); trn(lg, "key", n); dateIn(lg, time, now)
//	in the browser: fz.t("key", {name: value}), fz.n("key", n) from web/i18n.js
//
// A count has two keys, «key.one» and «key.other», both with {n}. TestLanguages
// keeps the two files equal and every key used present. The words inside the
// pages of an issue are not here: people write them.

const langCookie = "lang"

// trn is the text of a key for a count.
func trn(lang, key string, n int) string {
	if n == 1 {
		return tr(lang, key+".one", "n", "1")
	}
	return tr(lang, key+".other", "n", strconv.Itoa(n))
}

// dateIn writes «11 gennaio 2026» or «January 11, 2026», without the year when it is this year.
func dateIn(lang string, t, now time.Time) string { return dateWith(lang, "month.", t, now) }

// dateShortIn is the same with short months, for a caption.
func dateShortIn(lang string, t, now time.Time) string { return dateWith(lang, "monthshort.", t, now) }

func dateWith(lang, months string, t, now time.Time) string {
	kv := []string{"day", strconv.Itoa(t.Day()), "month", tr(lang, months+strconv.Itoa(int(t.Month())))}
	if t.Year() == now.Year() {
		return tr(lang, "date.day", kv...)
	}
	return tr(lang, "date.full", append(kv, "year", strconv.Itoa(t.Year()))...)
}

// changedIn says when an issue changed last: «cambiato oggi», «changed yesterday»…; "" when never.
func changedIn(lang string, unix int64, now time.Time) string {
	t := time.Unix(unix, 0)
	switch {
	case unix == 0:
		return ""
	case t.Format(time.DateOnly) == now.Format(time.DateOnly):
		return tr(lang, "changed.today")
	case t.Format(time.DateOnly) == now.AddDate(0, 0, -1).Format(time.DateOnly):
		return tr(lang, "changed.yesterday")
	}
	return tr(lang, "changed.on", "date", dateIn(lang, t, now))
}

// langFuncs are the functions of the pages in one language.
func langFuncs(lang string) template.FuncMap {
	return template.FuncMap{
		"t":    func(key string, kv ...string) string { return tr(lang, key, kv...) },
		"tn":   func(key string, n int) string { return trn(lang, key, n) },
		"lang": func() string { return lang },
		"otherLang": func() string { // the language the menu offers
			for _, l := range supportedLangs {
				if l != lang {
					return l
				}
			}
			return lang
		},
	}
}

// setLang is the menu: it keeps the choice for a year and comes back to the page it was on.
func (s *server) setLang(w http.ResponseWriter, r *http.Request) {
	if l := r.FormValue("lang"); l == "it" || l == "en" {
		http.SetCookie(w, &http.Cookie{Name: langCookie, Value: l, Path: "/", MaxAge: 365 * 24 * 3600,
			HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secure})
	}
	back := "/"
	if u, err := url.Parse(r.Referer()); err == nil && u.Host == r.Host && strings.HasPrefix(u.Path, "/") && !strings.HasPrefix(u.Path, "//") {
		back = u.RequestURI()
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}
