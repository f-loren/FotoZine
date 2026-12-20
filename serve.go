package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// serve runs the web app. Addresses and keys come from the environment,
// never from the repository:
//
//	FOTOZINE_ALBUMS       album folder of the group, mounted read only
//	FOTOZINE_DATA         folder for the database and the previews
//	FOTOZINE_FANZINE      the group's «Fanzine» folder, where Esporta writes the PDFs
//	FOTOZINE_CHROME       Chromium or Chrome binary, default chromium
//	FOTOZINE_URL          public address, e.g. https://fotozine.example.org
//	FOTOZINE_OIDC_ISSUER  the club's login (OpenID Connect issuer)
//	FOTOZINE_OIDC_CLIENT_ID, FOTOZINE_OIDC_CLIENT_SECRET
//	FOTOZINE_CORNICE      origin of the club's Home that may show the app in a frame, e.g. https://home.example.org; empty = no frames
//	FOTOZINE_LISTEN       address to listen on, default :8080
var corniceOrigin = regexp.MustCompile(`^https://[a-z0-9]([a-z0-9.-]*[a-z0-9])?(:[0-9]{1,5})?$`)

func serve() error {
	env := map[string]string{}
	var missing []string
	for _, k := range []string{"FOTOZINE_ALBUMS", "FOTOZINE_DATA", "FOTOZINE_FANZINE", "FOTOZINE_URL", "FOTOZINE_OIDC_ISSUER", "FOTOZINE_OIDC_CLIENT_ID", "FOTOZINE_OIDC_CLIENT_SECRET"} {
		if env[k] = os.Getenv(k); env[k] == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing settings: %s", strings.Join(missing, ", "))
	}
	if fi, err := os.Stat(env["FOTOZINE_ALBUMS"]); err != nil || !fi.IsDir() {
		return fmt.Errorf("album folder %q not found", env["FOTOZINE_ALBUMS"])
	}
	thumbs := filepath.Join(env["FOTOZINE_DATA"], "anteprime")
	if err := os.MkdirAll(thumbs, 0o755); err != nil {
		return err
	}
	db, err := openDB(filepath.Join(env["FOTOZINE_DATA"], "fotozine.db"))
	if err != nil {
		return err
	}
	defer db.Close()
	public := strings.TrimSuffix(env["FOTOZINE_URL"], "/")
	o := &oidc{Issuer: env["FOTOZINE_OIDC_ISSUER"], ClientID: env["FOTOZINE_OIDC_CLIENT_ID"], Secret: env["FOTOZINE_OIDC_CLIENT_SECRET"],
		Redirect: public + "/accesso/ritorno", client: &http.Client{Timeout: 15 * time.Second}}
	s, err := newServer(db, newAlbums(env["FOTOZINE_ALBUMS"], thumbs), o, strings.HasPrefix(public, "https://"))
	if err != nil {
		return err
	}
	s.fanzine, s.chrome = env["FOTOZINE_FANZINE"], os.Getenv("FOTOZINE_CHROME")
	if s.chrome == "" {
		s.chrome = "chromium"
	}
	if s.cornice = strings.TrimSuffix(os.Getenv("FOTOZINE_CORNICE"), "/"); s.cornice != "" && !corniceOrigin.MatchString(s.cornice) {
		return fmt.Errorf("FOTOZINE_CORNICE %q: want an https origin without path, e.g. https://home.example.org", s.cornice)
	}
	addr := os.Getenv("FOTOZINE_LISTEN")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("FotoZine on %s", addr)
	srv := &http.Server{Addr: addr, Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
	return srv.ListenAndServe()
}
