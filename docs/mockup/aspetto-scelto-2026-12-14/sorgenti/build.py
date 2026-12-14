#!/usr/bin/env python3
"""Build the FotoZine mockups in the chosen look (DESIGN.md): six screens on one static page.
Usage: python3 build.py <out.html>   (pannello.js must sit next to the output to tune the sizes)"""
import re, sys, pathlib

HERE = pathlib.Path(__file__).parent
OUT = pathlib.Path(sys.argv[1])
SCREENS = [
    ("01-numeri", "Numeri"), ("02-nuovo", "Nuovo numero, tutto in una schermata"), ("03-foto", "Scegli le foto"),
    ("04-scrivania", "Scrivania: foto libere sulla pagina"), ("05-testo", "Scrivania: un testo"), ("06-esporta", "Esporta"),
]
FONTS = ('<link rel="preconnect" href="https://fonts.googleapis.com"><link rel="preconnect" href="https://fonts.gstatic.com" crossorigin="anonymous">'
         '<link href="https://fonts.googleapis.com/css2?family=Instrument+Sans:wght@400;500&amp;family=Jost:wght@400;500&amp;'
         'family=Newsreader:opsz,wght@6..72,400;6..72,500&amp;display=swap" rel="stylesheet">')
ICONS = {
    "back": '<path d="M15 18l-6-6 6-6"/>', "plus": '<path d="M12 5v14M5 12h14"/>',
    "lock": '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
    "check": '<path d="M5 12.5l4.5 4.5L19 7.5"/>', "undo": '<path d="M9 14L4 9l5-5"/><path d="M4 9h10a6 6 0 0 1 0 12h-3"/>',
    "text": '<path d="M5 7V5h14v2M12 5v14M9 19h6"/>', "dl": '<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>',
    "warn": '<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17h.01"/>', "arrow": '<path d="M5 12h14M13 6l6 6-6 6"/>',
    "folder": '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',
    "img": '<rect x="3" y="5" width="18" height="14" rx="2"/><circle cx="9" cy="10" r="1.5"/><path d="M21 16l-5-5-8 8"/>',
    "printer": '<path d="M7 9V4h10v5M7 17H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-2M7 14h10v6H7z"/>',
    "shop": '<path d="M4 10h16v10H4zM3 10l2-6h14l2 6M9 20v-5h6v5"/>',
    "group": '<circle cx="9" cy="8" r="3"/><path d="M3 19a6 6 0 0 1 12 0"/><circle cx="17" cy="9" r="2.5"/><path d="M16 14a5 5 0 0 1 5 5"/>',
    "info": '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',
}
CURSOR = '<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 1l11 6-5 1.5L5.5 14z" fill="currentColor" stroke="#fff" stroke-width="1"/></svg>'

def icon(m):
    return ('<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" '
            f'stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">{ICONS[m.group(1)]}</svg>')


def thumb(m):  # [[th:class:on|off:count:author:date]]
    cls, state, cnt, who, when = m.group(1).split(":")
    c = f'<span class="cnt">{cnt}</span>' if cnt else ""
    ck = icon(re.match(r"(\w+)", "check")) if state == "on" else ""
    return (f'<figure class="tw {state}"><span class="th"><span class="ph {cls} full"></span><span class="chk">{ck}</span>{c}</span>'
            f'<figcaption class="cart"><b>{who}</b>{when}</figcaption></figure>')


def tray(m):  # [[tt:class:count]]
    cls, cnt = m.group(1).split(":")
    c = f'<span class="cnt">{cnt}</span>' if cnt else ""
    return f'<span class="tt"><span class="ph {cls} full"></span>{c}</span>'


def expand(s):
    s = re.sub(r"\[\[inc:([\w-]+)\]\]", lambda m: (HERE / "screens" / f"_{m.group(1)}.html").read_text(), s)
    s = re.sub(r"\[\[i:(\w+)\]\]", icon, s)
    s = re.sub(r"\[\[th:([^\]]+)\]\]", thumb, s)
    s = re.sub(r"\[\[tt:([^\]]+)\]\]", tray, s)
    return s.replace("[[cursor]]", CURSOR)


css = (HERE / "fotozine.css").read_text()
secs = []
for i, (sid, title) in enumerate(SCREENS):
    body = expand((HERE / "screens" / f"{sid}.html").read_text())
    assert "[[" not in body, sid
    secs.append(f'<section class="screen"><h2 class="sname">{i + 1}. {title}</h2><div class="scr">{body}</div></section>')
page = (f'<!doctype html><html lang="it"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width">'
        f'<title>FotoZine, mockup nell\'aspetto scelto</title><meta name="claude:search" content="Sei schermate di FotoZine, app web per impaginare in gruppo una fanzine fotografica: elenco dei numeri, nuovo numero, scelta delle foto, scrivania con foto e testi liberi, esportazione del libretto. Tela grigio chiaro a puntini con pannelli che galleggiano e un solo comando giallo. Un pannello Misure regola griglia e misure dei controlli.">{FONTS}<style>body{{margin:0;background:#e2dfd8;font-family:Jost,system-ui,sans-serif;color:#1c1b19}}'
        f'.top{{max-width:1280px;margin:0 auto;padding:48px 0 8px}}.top h1{{font:500 30px/1.2 Jost,system-ui,sans-serif;margin:0 0 8px}}.top p{{font-size:17px;line-height:1.45;color:#5d5952;margin:0;max-width:68ch}}'
        f'.screen{{width:1280px;margin:0 auto;padding:40px 0 0}}.screen:last-child{{padding-bottom:64px}}.sname{{font:500 19px/1.2 Jost,system-ui,sans-serif;margin:0 0 12px}}'
        f'.scr{{border-radius:10px;box-shadow:0 0 0 1px rgba(40,30,20,.08),0 12px 40px rgba(40,30,20,.12)}}{css}</style></head><body>'
        '<header class="top"><h1>FotoZine, sei schermate nell\'aspetto scelto</h1><p>Tela con il contrasto morbido di «Mostra» (decisione 31), valori nel DESIGN.md del repository. '
        'Il pulsante «Misure» in basso apre il pannello per regolare griglia e misure per classe.</p></header>'
        + "".join(secs) + '<script src="pannello.js"></script></body></html>')
OUT.parent.mkdir(parents=True, exist_ok=True)
OUT.write_text(page)
print("ok", OUT)
