package main

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"time"
)

// photoTags are the few EXIF fields FotoZine reads.
type photoTags struct {
	orient int       // 1..8, 1 when missing
	taken  time.Time // DateTimeOriginal, else DateTime; zero when missing
	artist string    // the Artist tag: who took the photo (decision 39); empty when missing
}

// orientation returns the EXIF orientation of a JPEG or TIFF, 1 when missing.
func orientation(path string) int { return readTags(path).orient }

// readTags reads the EXIF block of a JPEG (APP1 segment) or the tags of a TIFF.
// Any damage gives the defaults: a photo with odd tags is still shown.
func readTags(path string) photoTags {
	t := photoTags{orient: 1}
	f, err := os.Open(path)
	if err != nil {
		return t
	}
	defer f.Close()
	head := make([]byte, 64<<10)
	n, _ := io.ReadFull(f, head)
	head = head[:n]
	switch {
	case len(head) > 4 && (string(head[:4]) == "II*\x00" || string(head[:4]) == "MM\x00*"):
		tiffTags(f, &t) // the tags of a TIFF can sit anywhere in the file
	case len(head) > 4 && head[0] == 0xFF && head[1] == 0xD8:
		for i := 2; i+4 <= len(head) && head[i] == 0xFF; {
			size := int(binary.BigEndian.Uint16(head[i+2:]))
			if size < 2 || head[i+1] == 0xDA { // image data: no EXIF before it
				break
			}
			seg := head[i+4 : min(i+2+size, len(head))]
			if head[i+1] == 0xE1 && len(seg) > 14 && string(seg[:6]) == "Exif\x00\x00" {
				tiffTags(bytes.NewReader(seg[6:]), &t)
				break
			}
			i += 2 + size
		}
	}
	return t
}

// tiffTags walks IFD0 and the EXIF IFD of a TIFF structure.
func tiffTags(r io.ReaderAt, t *photoTags) {
	hdr := make([]byte, 8)
	if _, err := r.ReadAt(hdr, 0); err != nil {
		return
	}
	var bo binary.ByteOrder = binary.BigEndian
	if string(hdr[:2]) == "II" {
		bo = binary.LittleEndian
	}
	// ascii reads a text value: inline when it fits in 4 bytes, else at an offset.
	ascii := func(e []byte) string {
		n := bo.Uint32(e[4:])
		if bo.Uint16(e[2:]) != 2 || n == 0 || n > 64 {
			return ""
		}
		b := make([]byte, n)
		if n <= 4 {
			copy(b, e[8:])
		} else if _, err := r.ReadAt(b, int64(bo.Uint32(e[8:]))); err != nil {
			return ""
		}
		return string(bytes.TrimRight(b, "\x00 "))
	}
	date := func(s string) time.Time {
		d, _ := time.ParseInLocation("2006:01:02 15:04:05", s, time.Local)
		return d
	}
	var dateTime time.Time
	walk := func(off uint32, each func(tag uint16, e []byte)) {
		cnt := make([]byte, 2)
		if _, err := r.ReadAt(cnt, int64(off)); err != nil {
			return
		}
		n := min(int(bo.Uint16(cnt)), 512)
		ents := make([]byte, 12*n)
		m, _ := r.ReadAt(ents, int64(off)+2)
		for e := 0; e+12 <= m; e += 12 {
			each(bo.Uint16(ents[e:]), ents[e:e+12])
		}
	}
	var exifIFD uint32
	walk(bo.Uint32(hdr[4:]), func(tag uint16, e []byte) {
		switch tag {
		case 0x0112:
			if v := int(bo.Uint16(e[8:])); v >= 1 && v <= 8 {
				t.orient = v
			}
		case 0x0132:
			dateTime = date(ascii(e))
		case 0x013B:
			t.artist = ascii(e)
		case 0x8769:
			exifIFD = bo.Uint32(e[8:])
		}
	})
	if exifIFD != 0 {
		walk(exifIFD, func(tag uint16, e []byte) {
			if tag == 0x9003 {
				t.taken = date(ascii(e))
			}
		})
	}
	if t.taken.IsZero() {
		t.taken = dateTime
	}
}
