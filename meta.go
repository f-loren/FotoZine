package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"strings"
	"time"
	"unicode"
)

// exifData is what FotoZine reads from the data of a photo (JPEG or TIFF).
type exifData struct {
	Orientation int       // 1 (upright) when missing
	Artist      string    // who took it, cleaned; empty when missing
	Taken       time.Time // shooting date, zero when missing; no time zone in the file, read as UTC
}

// readEXIF reads orientation, artist and shooting date without loading the
// image: a 100 MB scan costs a few small reads. Anything unreadable gives
// the defaults.
// shortcut: XMP and IPTC are not read, so an author written only there is not found; add when a real album needs it.
func readEXIF(path string) exifData {
	d := exifData{Orientation: 1}
	f, err := os.Open(path)
	if err != nil {
		return d
	}
	defer f.Close()
	head := make([]byte, 4)
	if _, err := f.ReadAt(head, 0); err != nil {
		return d
	}
	switch {
	case head[0] == 0xFF && head[1] == 0xD8:
		for pos := int64(2); ; {
			hdr := make([]byte, 4)
			if _, err := f.ReadAt(hdr, pos); err != nil || hdr[0] != 0xFF || hdr[1] == 0xDA || hdr[1] == 0xD9 {
				return d // image data or a broken file: no EXIF before it
			}
			size := int64(binary.BigEndian.Uint16(hdr[2:]))
			if size < 2 {
				return d
			}
			if hdr[1] == 0xE1 {
				seg := make([]byte, size-2)
				if _, err := f.ReadAt(seg, pos+4); err == nil && len(seg) > 6 && string(seg[:6]) == "Exif\x00\x00" {
					parseTIFFTags(bytes.NewReader(seg[6:]), &d)
					return d
				}
			}
			pos += 2 + size
		}
	case string(head) == "II*\x00" || string(head) == "MM\x00*":
		parseTIFFTags(f, &d)
	}
	return d
}

// parseTIFFTags reads the tags of IFD0 and of the Exif IFD it points to.
// The reader starts at the TIFF header (the start of a TIFF file, or the
// data after "Exif\0\0" in a JPEG).
func parseTIFFTags(ra io.ReaderAt, d *exifData) {
	h := make([]byte, 8)
	if _, err := ra.ReadAt(h, 0); err != nil {
		return
	}
	var bo binary.ByteOrder = binary.BigEndian
	if h[0] == 'I' {
		bo = binary.LittleEndian
	}
	ascii := func(e []byte) string { // type 2: up to 4 bytes sit in the entry itself, more at an offset
		n := bo.Uint32(e[4:])
		if n == 0 || n > 512 {
			return ""
		}
		b := e[8 : 8+min(n, 4)]
		if n > 4 {
			b = make([]byte, n)
			if _, err := ra.ReadAt(b, int64(bo.Uint32(e[8:]))); err != nil {
				return ""
			}
		}
		return string(bytes.TrimRight(b, "\x00"))
	}
	var exifIFD int64
	walk := func(off int64, handle func(tag uint16, e []byte)) {
		n := make([]byte, 2)
		if _, err := ra.ReadAt(n, off); err != nil {
			return
		}
		count := min(int(bo.Uint16(n)), 512)
		entries := make([]byte, 12*count)
		if _, err := ra.ReadAt(entries, off+2); err != nil {
			return
		}
		for ; len(entries) >= 12; entries = entries[12:] {
			handle(bo.Uint16(entries), entries[:12])
		}
	}
	walk(int64(bo.Uint32(h[4:])), func(tag uint16, e []byte) {
		switch tag {
		case 0x0112: // Orientation
			if v := int(bo.Uint16(e[8:])); v >= 1 && v <= 8 {
				d.Orientation = v
			}
		case 0x013B: // Artist
			d.Artist = cleanName(ascii(e))
		case 0x8769: // pointer to the Exif IFD
			exifIFD = int64(bo.Uint32(e[8:]))
		}
	})
	if exifIFD > 0 {
		walk(exifIFD, func(tag uint16, e []byte) {
			if tag == 0x9003 { // DateTimeOriginal
				d.Taken, _ = time.Parse("2006:01:02 15:04:05", ascii(e))
			}
		})
	}
}

// cleanName makes a name from a file or a form fit to print: valid text,
// no control characters, no stray spaces, at most 80 characters.
func cleanName(s string) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) { // Cf: zero-width and direction marks, which print as nothing or turn the line around
			return ' '
		}
		return r
	}, strings.ToValidUTF8(s, ""))
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 80 {
		s = string(r[:80])
	}
	return s
}
