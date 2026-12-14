# FotoZine

A web app for making photo zines together: facing pages, a handful of page templates, and a print-ready A4 booklet to fold and staple.

**Status:** first slice of code. An issue written by hand in the SQLite database becomes the two PDFs: an A4 booklet to print at home and pages with bleed and crop marks for a copy shop. The specification is `docs/SPEC.md`.

## Try it

Needs Go 1.26 and Chromium or Chrome. The tests build a 16-page test issue (`prova/numero.sql`) with generated photos and check both PDFs; `pdftotext`, `pdffonts` and `pdftoppm` (poppler) make the checks stricter.

```sh
FOTOZINE_OUT=/tmp/pdf go test -v .          # keeps the two PDFs in /tmp/pdf
FOTOZINE_TIMING=1 go test -run Timing -v .  # 24 pages, 40 photos, a 16-bit scan
go run . -db fotozine.db -issue 1 -album /path/to/album -out /path/to/pdf -chrome chromium
```

Page drawing lives in `web/page.js` and `web/page.css`, shared by the PDF export and, later, the desk. Fonts: Newsreader and Instrument Sans, SIL Open Font License, in `web/fonts/`.

FotoZine is open source and meant to be self-hosted by small groups of photographers. Project documents (decisions, specification, status) are written in Italian and live in `docs/` and `STATO.md`.

## License

AGPL-3.0. See `LICENSE`.
