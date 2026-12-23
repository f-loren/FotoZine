package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

// Login with the club's OpenID Connect provider (decision 4): authorization
// code flow with PKCE. Name and id come from userinfo, which the server asks
// the provider directly over TLS, so the ID token signature is not needed
// (OIDC Core 3.1.3.7). FotoZine has no accounts of its own.
type oidc struct {
	Issuer, ClientID, Secret string
	Redirect                 string // public address + /accesso/ritorno
	client                   *http.Client

	mu   sync.Mutex
	conf *struct {
		Issuer   string `json:"issuer"`
		Auth     string `json:"authorization_endpoint"`
		Token    string `json:"token_endpoint"`
		UserInfo string `json:"userinfo_endpoint"`
	}
}

const (
	cookieLogin   = "fz_login"
	cookieSession = "fz_session"
	sessionLife   = 30 * 24 * time.Hour
)

// sessionKey is what the database keeps of a session cookie: its fingerprint, so a copy of
// the database does not let anybody in.
func sessionKey(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

func random(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// discover reads the provider's endpoints once; a failure is retried at the next login.
// shortcut: the server calls the provider at its public address; add an internal one if the container cannot reach it.
func (o *oidc) discover() error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.conf != nil {
		return nil
	}
	req, err := http.NewRequest("GET", strings.TrimSuffix(o.Issuer, "/")+"/.well-known/openid-configuration", nil)
	if err != nil {
		return err
	}
	conf := &struct {
		Issuer   string `json:"issuer"`
		Auth     string `json:"authorization_endpoint"`
		Token    string `json:"token_endpoint"`
		UserInfo string `json:"userinfo_endpoint"`
	}{}
	if err := o.json(req, conf); err != nil {
		return fmt.Errorf("discovery: %w", err)
	}
	if strings.TrimSuffix(conf.Issuer, "/") != strings.TrimSuffix(o.Issuer, "/") || conf.Auth == "" || conf.Token == "" || conf.UserInfo == "" {
		return fmt.Errorf("discovery: issuer %q or endpoints do not match", conf.Issuer)
	}
	o.conf = conf
	return nil
}

func (o *oidc) json(req *http.Request, dest any) error {
	req.Header.Set("Accept", "application/json")
	res, err := o.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d: %.200s", res.StatusCode, b)
	}
	return json.Unmarshal(b, dest)
}

// backPage is a page of ours the login may send back to: anything else goes to «I tuoi numeri»,
// so a made-up ?torna= cannot send anybody to another site.
var backPage = regexp.MustCompile(`^/(nuovo|numero/[0-9]+/(foto|scrivania|esporta|elimina))(\?[!-\[\]-~]{0,1000})?$`)

// toLogin sends to the club's login, remembering the page asked for.
func toLogin(w http.ResponseWriter, r *http.Request) {
	to := "/accesso"
	if p := r.URL.RequestURI(); backPage.MatchString(p) {
		to += "?torna=" + url.QueryEscape(p)
	}
	w.Header().Set("Cache-Control", "no-store")
	http.Redirect(w, r, to, http.StatusSeeOther)
}

// login sends the browser to the club's login page.
// Inside the Home's frame the provider's page cannot be shown (it refuses frames): the frame offers a
// button that opens the login in a small window (?finestra=1), and the window tells the frame when it is done.
func (s *server) login(w http.ResponseWriter, r *http.Request) {
	// The redirects to the login are never cached: «Indietro» would replay them, over and over.
	w.Header().Set("Cache-Control", "no-store")
	popup := r.URL.Query().Get("finestra") == "1"
	if !popup && r.Header.Get("Sec-Fetch-Dest") == "iframe" {
		back := r.URL.Query().Get("torna")
		if !backPage.MatchString(back) {
			back = "/"
		}
		s.page(w, r, http.StatusOK, "frame", back) // the frame goes there itself, when the small window says it is done
		return
	}
	if err := s.oidc.discover(); err != nil {
		log.Printf("login: %v", err)
		s.fail(w, r, http.StatusBadGateway, "err.login_down")
		return
	}
	state, verifier := random(24), random(48)
	http.SetCookie(w, &http.Cookie{Name: cookieLogin, Value: state + "." + verifier + "." + map[bool]string{true: "f"}[popup] + "." + base64.RawURLEncoding.EncodeToString([]byte(r.URL.Query().Get("torna"))), Path: "/accesso",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, Secure: s.secure, MaxAge: 600})
	challenge := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {s.oidc.ClientID},
		"redirect_uri":          {s.oidc.Redirect},
		"scope":                 {"openid profile"},
		"state":                 {state},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(challenge[:])},
		"code_challenge_method": {"S256"},
	}
	sep := "?"
	if strings.Contains(s.oidc.conf.Auth, "?") {
		sep = "&"
	}
	http.Redirect(w, r, s.oidc.conf.Auth+sep+q.Encode(), http.StatusSeeOther)
}

// loginReturn is where the provider sends the browser back.
func (s *server) loginReturn(w http.ResponseWriter, r *http.Request) {
	var state, verifier, mark, back string // mark "f": the login was opened in the small window
	if c, err := r.Cookie(cookieLogin); err == nil {
		part := append(strings.Split(c.Value, "."), "", "", "")
		state, verifier, mark = part[0], part[1], part[2]
		b, _ := base64.RawURLEncoding.DecodeString(part[3])
		back = string(b)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieLogin, Value: "", Path: "/accesso", MaxAge: -1})
	q := r.URL.Query()
	if state == "" || subtle.ConstantTimeCompare([]byte(state), []byte(q.Get("state"))) != 1 {
		s.fail(w, r, http.StatusBadRequest, "err.login_expired")
		return
	}
	if e := q.Get("error"); e != "" {
		log.Printf("login: provider says %q: %q", e, q.Get("error_description"))
		s.fail(w, r, http.StatusUnauthorized, "err.login_failed")
		return
	}
	if err := s.oidc.discover(); err != nil { // the server may have restarted since /accesso
		log.Printf("login: %v", err)
		s.fail(w, r, http.StatusBadGateway, "err.login_down")
		return
	}
	sub, name, err := s.oidc.user(q.Get("code"), verifier)
	if err != nil {
		log.Printf("login: %v", err)
		s.fail(w, r, http.StatusBadGateway, "err.login_down")
		return
	}
	now := time.Now()
	if _, err := s.db.Exec(`INSERT INTO person (sub, name, seen) VALUES (?, ?, ?)
		ON CONFLICT(sub) DO UPDATE SET name = excluded.name, seen = excluded.seen`, sub, name, now.Unix()); err != nil {
		s.error(w, r, err)
		return
	}
	if old, err := r.Cookie(cookieSession); err == nil {
		s.db.Exec(`DELETE FROM session WHERE token = ?`, sessionKey(old.Value))
	}
	s.db.Exec(`DELETE FROM session WHERE expires < ?`, now.Unix())
	token := random(32)
	if _, err := s.db.Exec(`INSERT INTO session (token, sub, expires) VALUES (?, ?, ?)`, sessionKey(token), sub, now.Add(sessionLife).Unix()); err != nil {
		s.error(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieSession, Value: token, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: s.secure, MaxAge: int(sessionLife.Seconds())})
	if mark == "f" {
		s.page(w, r, http.StatusOK, "done", nil)
		return
	}
	if !backPage.MatchString(back) {
		back = "/"
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}

// user swaps the code for a token and reads who logged in.
func (o *oidc) user(code, verifier string) (sub, name string, err error) {
	if code == "" || verifier == "" {
		return "", "", errors.New("code or verifier missing")
	}
	body := url.Values{"grant_type": {"authorization_code"}, "code": {code},
		"redirect_uri": {o.Redirect}, "code_verifier": {verifier}}
	req, err := http.NewRequest("POST", o.conf.Token, strings.NewReader(body.Encode()))
	if err != nil {
		return "", "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(url.QueryEscape(o.ClientID), url.QueryEscape(o.Secret)) // RFC 6749 §2.3.1
	var tok struct {
		AccessToken string `json:"access_token"`
	}
	if err := o.json(req, &tok); err != nil {
		return "", "", fmt.Errorf("token: %w", err)
	}
	if tok.AccessToken == "" {
		return "", "", errors.New("token: no access_token")
	}
	if req, err = http.NewRequest("GET", o.conf.UserInfo, nil); err != nil {
		return "", "", err
	}
	req.Header.Set("Authorization", "Bearer "+tok.AccessToken)
	var info struct {
		Sub      string `json:"sub"`
		Name     string `json:"name"`
		Username string `json:"preferred_username"`
	}
	if err := o.json(req, &info); err != nil {
		return "", "", fmt.Errorf("userinfo: %w", err)
	}
	if info.Sub == "" {
		return "", "", errors.New("userinfo: no sub")
	}
	name = strings.TrimSpace(info.Name)
	if name == "" {
		name = strings.TrimSpace(info.Username)
	}
	if name == "" {
		name = info.Sub
	}
	return info.Sub, name, nil
}

// person is who is logged in.
type person struct {
	Sub, Name string
}

// Initials: first letter of the first two words, «Anna Maria Rossi» → «AM».
func (p person) Initials() string {
	var out []rune
	for _, w := range strings.FieldsFunc(p.Name, func(r rune) bool { return unicode.IsSpace(r) || r == '.' || r == '@' }) {
		out = append(out, unicode.ToUpper([]rune(w)[0]))
		if len(out) == 2 {
			break
		}
	}
	return string(out)
}

// who returns the person of the session cookie, false when there is none.
func (s *server) who(r *http.Request) (person, bool) {
	c, err := r.Cookie(cookieSession)
	if err != nil {
		return person{}, false
	}
	var p person
	err = s.db.QueryRow(`SELECT p.sub, p.name FROM session s JOIN person p ON p.sub = s.sub
		WHERE s.token = ? AND s.expires > ?`, sessionKey(c.Value), time.Now().Unix()).Scan(&p.Sub, &p.Name)
	if err != nil {
		if !errors.Is(err, sql.ErrNoRows) {
			log.Printf("session: %v", err)
		}
		return person{}, false
	}
	return p, true
}

func (s *server) logout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieSession); err == nil {
		s.db.Exec(`DELETE FROM session WHERE token = ?`, sessionKey(c.Value))
	}
	http.SetCookie(w, &http.Cookie{Name: cookieSession, Value: "", Path: "/", MaxAge: -1})
	http.Redirect(w, r, "/uscito", http.StatusSeeOther)
}
