package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"strings"
	"testing"
)

// web/pindot is a copy of the PindotUI library (strumenti/copia.sh of that repository): it is never edited here.
// Read from disk, not from webFiles: go:embed leaves out .gitattributes, which IMPRONTE lists too.
func TestPindotIsUntouched(t *testing.T) {
	disk := os.DirFS("web/pindot")
	list, err := fs.ReadFile(disk, "IMPRONTE")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(list)), "\n") {
		sum, name, _ := strings.Cut(line, "  ")
		want[name] = sum
	}
	err = fs.WalkDir(disk, ".", func(name string, d fs.DirEntry, err error) error {
		base := path.Base(name)
		if err != nil || d.IsDir() || name == "IMPRONTE" || base == ".DS_Store" || strings.HasPrefix(base, "._") {
			return err
		}
		data, err := fs.ReadFile(disk, name)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		switch got := hex.EncodeToString(sum[:]); {
		case want[name] == "":
			t.Errorf("web/pindot/%s: not part of the library, keep the app's files outside its folder", name)
		case got != want[name]:
			t.Errorf("web/pindot/%s: edited; change the app's own sheet, or ask PindotUI for the change and copy it again", name)
		}
		delete(want, name)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	for name := range want {
		t.Errorf("web/pindot/%s: missing, copy the library again", name)
	}
}
