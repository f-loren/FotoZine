# FotoZine

A web app for making photo zines together: facing pages, a handful of page templates, and a print-ready A4 booklet to fold and staple.

**Status:** version 0.1 is built: group login, choosing photos from the shared albums, a desk where several people lay out the pages together, and export. An issue becomes two PDFs: an A4 booklet to print at home and pages with bleed and crop marks for a copy shop. The specification is `docs/SPEC.md`; what is still open is in `STATO.md`.

## Try it

Needs Go 1.26 and Chromium or Chrome. The tests build a 16-page test issue (`prova/numero.sql`) with generated photos and check both PDFs; `pdftotext`, `pdffonts` and `pdftoppm` (poppler) make the checks stricter.

```sh
FOTOZINE_OUT=/tmp/pdf go test -v .          # keeps the two PDFs in /tmp/pdf
FOTOZINE_TIMING=1 go test -run Timing -v .  # 24 pages, 40 photos, a 16-bit scan
go run . desk -db x.db -album /path/to/album -data /path/to/data  # the desk alone, without login
go run . -db fotozine.db -issue 1 -album /path/to/album -out /path/to/pdf -chrome chromium
```

The whole app is `go run . serve`, configured by the `FOTOZINE_*` variables listed in `serve.go`.

Page drawing lives in `web/page.js` and `web/page.css`, shared by the PDF export and the desk. Fonts of the printed page: Newsreader and Instrument Sans, SIL Open Font License, in `web/fonts/`.

The interface uses [PindotUI](https://github.com/f-loren/pindotui) (AGPL-3.0), copied as it is into `web/pindot/`: never edit that folder, change the app's own sheets or ask the library for the change, then copy it again with its `strumenti/copia.sh`. `pindot_test.go` checks that the copy is untouched. With it come the Jost font (SIL Open Font License), icons from [Lucide](https://lucide.dev) (ISC, some from Feather, MIT) and parts derived from [Basecoat](https://basecoatui.com) (MIT); their licences are in `web/pindot/`.

FotoZine is open source and meant to be self-hosted by small groups of photographers. Project documents (decisions, specification, status) are written in Italian and live in `docs/` and `STATO.md`.

## License

AGPL-3.0. See `LICENSE`.
