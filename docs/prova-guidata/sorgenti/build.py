#!/usr/bin/env python3
"""Build the FotoZine guided trial (prova guidata) as one HTML file, in the chosen look (DESIGN.md).
Reuses the stylesheet of the chosen-look mockups and pannello.js (strumento-disegno-app) for the «Misure» panel.
Usage: python3 build.py [out.html]   (default: ../index.html)"""
import pathlib, sys

HERE = pathlib.Path(__file__).parent
MOCK = HERE.parent.parent / "mockup" / "aspetto-scelto-2026-12-14"
out = pathlib.Path(sys.argv[1]) if len(sys.argv) > 1 else HERE.parent / "index.html"
parts = {
    "/*CSS*/": (MOCK / "sorgenti" / "fotozine.css").read_text() + (HERE / "prova.css").read_text(),
    "/*PANNELLO*/": (MOCK / "pannello.js").read_text().replace("</script", "<\\/script"),
    "/*JS*/": (HERE / "prova.js").read_text().replace("</script", "<\\/script"),
}
page = (HERE / "prova.html").read_text()
for key, text in parts.items():
    assert page.count(key) == 1, key
    page = page.replace(key, text)
out.write_text(page)
print("ok", out, len(page))
