#!/usr/bin/env python3
"""Mockup of the desk: today's web/ files plus proposta.css and proposta.js, in one page. python3 build.py <fotozine repo> <out.html>"""
import base64, json, pathlib, re, sys
here, web, out = pathlib.Path(__file__).parent, pathlib.Path(sys.argv[1]) / 'web', sys.argv[2]
rd = lambda p: p.read_text(encoding='utf-8')
font = lambda m: 'url(data:font/woff2;base64,' + base64.b64encode((web / m[1]).read_bytes()).decode() + ')'
css = re.sub(r'url\((fonts/[^)]+)\)', font, rd(web / 'page.css') + rd(web / 'desk.css')) + rd(here / 'proposta.css')
body = re.search(r'<div id="app".*?\n</div>\n', rd(web / 'desk.html'), re.S)[0]
desk = rd(web / 'desk.js')
old = "const src = (file, n) => `/anteprima?f=${encodeURIComponent(file).replace(/'/g, '%27')}&n=${n}`;"
assert old in desk
desk = desk.replace(old, 'const src = (file) => FOTO[file];')
js = ['const PAROLE = ' + json.dumps(json.loads(rd(web / 'i18n/it.json')), ensure_ascii=False) + ';', rd(here / 'dati.js')]
js += [rd(web / f) for f in ('i18n.js', 'deskmath.js', 'page.js', 'live.js')] + [desk, rd(here / 'proposta.js')]
tags = '\n'.join('<script>\n' + j.replace('</script', '<\\/script') + '\n</script>' for j in js)
pathlib.Path(out).write_text(f'''<!DOCTYPE html>
<html lang="it"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width, initial-scale=1">
<title>Scrivania di FotoZine, proposta</title>
<meta name="claude:search" content="Mockup della scrivania di FotoZine da provare: zoom, pannelli che si chiudono, pagine e comandi in una riga, pannello del testo corto. In alto si passa da com'è ora alla proposta. Foto disegnate e numero inventato, niente si salva.">
<style>{css}</style></head>
<body class="desk-page">
<div class="mock"><span>Mockup da provare</span><div class="seg" role="group" aria-label="Versione"><button type="button" data-v="o">Com'è ora</button><button type="button" data-v="n">Proposta</button></div><span>Foto disegnate, niente si salva</span></div>
{body}
<script>try {{ localStorage.setItem('fotozine.desk.NaN', '2') }} catch {{}} addEventListener('click', (e) => e.target.closest('a[href]') && e.preventDefault(), true);</script>
{tags}
</body></html>''', encoding='utf-8')
