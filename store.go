package main

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// Schema of an issue. Sizes in mm from the top-left corner of the spread.
// Spread 0 is back cover (left) and cover (right); spread k holds pages 2k and 2k+1.
const schema = `
CREATE TABLE IF NOT EXISTS issue (
  id    INTEGER PRIMARY KEY,
  name  TEXT NOT NULL,
  pages INTEGER NOT NULL CHECK (pages IN (8, 12, 16, 20, 24)),
  lang  TEXT NOT NULL DEFAULT 'it' CHECK (lang IN ('it', 'en')), -- language of the colophon and of the PDF names
  owner      TEXT,                       -- login (sub) of the maker of a personal issue; NULL: the group's
  created_by TEXT NOT NULL DEFAULT '',
  created_at INTEGER NOT NULL DEFAULT 0, -- unix seconds
  changed_at INTEGER NOT NULL DEFAULT 0
);
-- The Cestino: an issue in it is seen by nobody, and is erased after 30 days (decision 53).
CREATE TABLE IF NOT EXISTS issue_trash (
  issue_id INTEGER PRIMARY KEY REFERENCES issue(id),
  at       INTEGER NOT NULL              -- unix seconds
);
-- Ids of deleted issues: a new issue never takes one back, or a page left open would act on it.
CREATE TABLE IF NOT EXISTS issue_gone (id INTEGER PRIMARY KEY);
CREATE TABLE IF NOT EXISTS issue_album (
  issue_id INTEGER NOT NULL REFERENCES issue(id),
  album    TEXT NOT NULL,                -- subfolder of the album folder
  PRIMARY KEY (issue_id, album)
);
CREATE TABLE IF NOT EXISTS tray (        -- the photos chosen for the issue
  issue_id INTEGER NOT NULL REFERENCES issue(id),
  file     TEXT NOT NULL,                -- album/file inside the album folder
  added    INTEGER NOT NULL,
  PRIMARY KEY (issue_id, file)
);
-- Author chosen by hand for a photo file, valid in every issue (decision 39).
CREATE TABLE IF NOT EXISTS author (
  file TEXT PRIMARY KEY,
  name TEXT NOT NULL CHECK (name <> '')
);
CREATE TABLE IF NOT EXISTS person (      -- who has logged in: names for authors and presence
  sub  TEXT PRIMARY KEY,
  name TEXT NOT NULL,
  seen INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS session (
  token   TEXT PRIMARY KEY,              -- sha256 of the cookie, never the cookie itself
  sub     TEXT NOT NULL REFERENCES person(sub),
  expires INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS spread (
  id       INTEGER PRIMARY KEY,
  issue_id INTEGER NOT NULL REFERENCES issue(id),
  pos      INTEGER NOT NULL,
  finished INTEGER NOT NULL DEFAULT 0,
  UNIQUE (issue_id, pos)
);
CREATE TABLE IF NOT EXISTS object (
  id        INTEGER PRIMARY KEY,
  spread_id INTEGER NOT NULL REFERENCES spread(id),
  kind      TEXT NOT NULL CHECK (kind IN ('photo', 'text', 'colophon')),
  x REAL NOT NULL, y REAL NOT NULL,
  w REAL NOT NULL CHECK (w > 0), h REAL NOT NULL CHECK (h > 0),
  z INTEGER NOT NULL DEFAULT 0,
  file TEXT,                         -- photo: path inside the album folder
  fx REAL NOT NULL DEFAULT 0.5,      -- photo: point of the photo at the frame centre
  fy REAL NOT NULL DEFAULT 0.5,
  body TEXT,                         -- text; colophon: the free line (the rest is written by FotoZine)
  font TEXT CHECK (font IN ('serif', 'sans')),
  size REAL CHECK (size BETWEEN 7 AND 120),  -- pt; 7 is the least that reads when printed (decision 45)
  color TEXT CHECK (color IN ('black', 'white')),
  version INTEGER NOT NULL DEFAULT 1,
  "by"    TEXT NOT NULL DEFAULT '',    -- name of who changed it last
  auto    INTEGER NOT NULL DEFAULT 0   -- 1: put there by FotoZine (cover title, colophon); a model leaves it
);
CREATE TABLE IF NOT EXISTS desk_rev (issue_id INTEGER PRIMARY KEY, rev INTEGER NOT NULL);
-- PDFs written to the «Fanzine» folder, so only they can be downloaded back.
CREATE TABLE IF NOT EXISTS export_file (
  id       INTEGER PRIMARY KEY,
  issue_id INTEGER NOT NULL REFERENCES issue(id),
  name     TEXT NOT NULL,
  kind     TEXT NOT NULL CHECK (kind IN ('home', 'shop')),
  UNIQUE (issue_id, name)
);`

type object struct {
	ID        int64   `json:"id"`
	Kind      string  `json:"kind"` // photo, text or colophon
	X         float64 `json:"x"`
	Y         float64 `json:"y"`
	W         float64 `json:"w"`
	H         float64 `json:"h"`
	File      string  `json:"-"`
	FX        float64 `json:"fx"`
	FY        float64 `json:"fy"`
	Body      string  `json:"body,omitempty"`
	Font      string  `json:"font,omitempty"`
	Size      float64 `json:"size,omitempty"`
	Color     string  `json:"color,omitempty"`
	Src       string  `json:"src,omitempty"`     // filled by the export: the reduced photo
	Missing   bool    `json:"missing,omitempty"` // the file is not in the album folder any more
	Label     string  `json:"label,omitempty"`   // what the placeholder of a missing photo says
	PW        int     `json:"pw,omitempty"`      // pixel size of the photo
	PH        int     `json:"ph,omitempty"`
	spreadPos int
}

type issue struct {
	ID      int64
	Name    string
	Pages   int
	Lang    string     // it or en
	Spreads [][]object // by position, objects bottom to top
}

func openDB(path string) (*sql.DB, error) {
	// The web server writes from many requests: wait for the lock instead of failing.
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func loadIssue(db *sql.DB, id int64) (*issue, error) {
	is := &issue{ID: id}
	err := db.QueryRow(`SELECT name, pages, lang FROM issue WHERE id = ?`, id).Scan(&is.Name, &is.Pages, &is.Lang)
	if err != nil {
		return nil, fmt.Errorf("issue %d: %w", id, err)
	}
	is.Spreads = make([][]object, is.Pages/2)
	rows, err := db.Query(`
		SELECT s.pos, o.id, o.kind, o.x, o.y, o.w, o.h, coalesce(o.file, ''), o.fx, o.fy,
		       coalesce(o.body, ''), coalesce(o.font, 'serif'), coalesce(o.size, 11), coalesce(o.color, 'black')
		FROM object o JOIN spread s ON s.id = o.spread_id
		WHERE s.issue_id = ? ORDER BY s.pos, o.z, o.id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var o object
		if err := rows.Scan(&o.spreadPos, &o.ID, &o.Kind, &o.X, &o.Y, &o.W, &o.H, &o.File, &o.FX, &o.FY, &o.Body, &o.Font, &o.Size, &o.Color); err != nil {
			return nil, err
		}
		if o.spreadPos < 0 || o.spreadPos >= len(is.Spreads) {
			return nil, fmt.Errorf("issue %d: spread %d outside %d pages", id, o.spreadPos, is.Pages)
		}
		if o.Kind == "photo" && o.File == "" {
			return nil, fmt.Errorf("issue %d: photo without file on spread %d", id, o.spreadPos)
		}
		is.Spreads[o.spreadPos] = append(is.Spreads[o.spreadPos], o)
	}
	return is, rows.Err()
}

// pageOf says where page p (1..n) sits: which spread and which side (0 left, 1 right).
func (is *issue) pageOf(p int) (spread, side int) {
	switch {
	case p == 1:
		return 0, 1
	case p == is.Pages:
		return 0, 0
	default:
		return p / 2, p % 2
	}
}
