// The desk in a real browser (Playwright + Chromium), on the issues that desk_e2e_test.go prepares:
// 1 = prova/numero.sql with a tray, 2 = 24 pages and long names, 3 = empty, 4 = exactly 20 photos on the tray.
// Run by `go test -run TestDeskBrowser .`; alone it needs FOTOZINE_BASE (server URL), FOTOZINE_OUT (folder for
// what the Go test compares with the PDFs) and optionally FOTOZINE_CHROME. Without them every test is skipped.
// The numbers in the names are the acceptance criteria of docs/SPEC.md, section 11.
import test, { before, after } from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
import fs from 'node:fs';
import os from 'node:os';
import path from 'node:path';

const BASE = process.env.FOTOZINE_BASE;
const OUT = process.env.FOTOZINE_OUT || fs.mkdtempSync(path.join(os.tmpdir(), 'desk-e2e-'));
const skip = BASE ? false : 'FOTOZINE_BASE is not set (desk_e2e_test.go starts the server)'; // with FOTOZINE_REQUIRE_BROWSER=1 that fails instead
let browser;
before(async () => {
  if (skip && process.env.FOTOZINE_REQUIRE_BROWSER) throw new Error(skip + ', and FOTOZINE_REQUIRE_BROWSER is set: the browser tests must run');
  if (skip) return;
  const { chromium } = createRequire(import.meta.url)('playwright');
  browser = await chromium.launch({ executablePath: process.env.FOTOZINE_CHROME || undefined });
});
after(() => browser?.close());

// ---- helpers ----
const api = async (method, url, body, who = 'Anna') => {
  const r = await fetch(BASE + url, { method, headers: { 'Content-Type': 'application/json', 'X-Who': who }, body: body && JSON.stringify(body) });
  return { status: r.status, body: await r.json().catch(() => ({})) };
};
const state = async (issue = 1) => (await api('GET', `/api/numero/${issue}`)).body;
const onSpread = async (pos, issue = 1) => (await state(issue)).spreads[pos].objects;
const gesto = async (ops, issue = 1, who = 'Anna') => {
  const r = await api('POST', `/api/numero/${issue}/gesto`, { ops }, who);
  assert.equal(r.status, 200, JSON.stringify(r.body));
  return r.body;
};
// Empties a spread of everything that is not FotoZine's own.
async function clear(pos, issue = 1) {
  const ids = (await onSpread(pos, issue)).filter((o) => o.kind === 'photo' || o.kind === 'text').map((o) => ({ op: 'del', id: o.id }));
  if (!ids.length) return;
  for (let i = 0; ; i++) { // a page that has just left a text gives it up a moment later
    const r = await api('POST', `/api/numero/${issue}/gesto`, { ops: ids }, 'Setup');
    if (r.status === 409 && i < 20) { await new Promise((ok) => setTimeout(ok, 100)); continue; }
    return assert.equal(r.status, 200, JSON.stringify(r.body));
  }
}
const photoObj = (spread, file, x, y, w, h) => ({ spread, kind: 'photo', file, fx: 0.5, fy: 0.5, x, y, w, h });
const textObj = (spread, body, x = 20, y = 20, w = 100, h = 10, size = 11) => ({ spread, kind: 'text', body, font: 'serif', size, x, y, w, h });
const create = (...objs) => gesto(objs.map((obj) => ({ op: 'put', obj })));

// A page with its own context; every error of the page is collected and the test fails on any of them.
async function withPage(fn, { issue = 1, w = 1280, h = 800, dsf = 1, pos, ignore, who } = {}) {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, deviceScaleFactor: dsf, locale: 'it-IT', extraHTTPHeaders: who ? { 'X-Who': who } : {} }); // the words checked here are the Italian ones
  if (pos !== undefined) await ctx.addInitScript(([k, v]) => { if (localStorage.getItem(k) === null) localStorage.setItem(k, v); }, [`fotozine.desk.${issue}`, pos]);
  const page = await ctx.newPage();
  const errs = (page.errs = []);
  page.on('pageerror', (e) => errs.push('pageerror: ' + e.message));
  page.on('console', (m) => m.type() === 'error' && errs.push('console: ' + m.text()));
  page.on('response', (r) => r.status() >= 400 && errs.push(`${r.status()} ${r.url()}`));
  page.gestures = 0;
  page.on('request', (r) => r.method() === 'POST' && r.url().includes('/gesto') && page.gestures++);
  await page.goto(`${BASE}/numero/${issue}/scrivania`);
  await page.waitForSelector('#strip .mini');
  await page.evaluate(() => document.fonts.ready);
  try { await fn(page); assert.deepEqual(errs.filter((e) => !(ignore && ignore.test(e))), [], 'errors in the page'); } catch (e) {
    await page.screenshot({ path: path.join(OUT, `fail-${Date.now()}.png`) }).catch(() => { }); // what the page looked like
    throw e;
  } finally { await ctx.close(); }
}
// What the page is saying: the library's short notice while there is one, otherwise the tip under the page.
const toastText = async (p) => ((await p.locator('.toast').count()) ? p.locator('.toast').innerText() : p.locator('#hint').innerText());
const saved = (page) => page.waitForFunction(() => !document.getElementById('app').dataset.busy);
const geo = (page) => page.evaluate(() => { const r = document.getElementById('stage').getBoundingClientRect(); return { l: r.left, t: r.top, k: r.width / 296 }; });
const center = async (page, sel) => { const b = await page.locator(sel).first().boundingBox(); return [b.x + b.width / 2, b.y + b.height / 2]; };
const tray = (page, file) => page.locator(`.tt[data-file="${file}"]`);
const field = (page, f) => page.locator(`[data-field=${f}]`);
const setField = async (page, f, v) => { await field(page, f).fill(String(v)); await field(page, f).press('Enter'); };
const sema = (page) => page.locator('#insp .sema').first().innerText();
const dom = (page) => page.evaluate(() => [...document.querySelectorAll('#objects .obj')].map((e) => [e.dataset.id, e.style.left, e.style.top, e.style.width, e.style.height].join(' ')));
const openSpread = async (page, pos) => { await page.click(`[data-spread="${pos}"]`); await page.waitForSelector(`[data-spread="${pos}"][aria-current]`); };
const lite = (o) => ({ id: o.id, spread: o.spread, kind: o.kind, x: o.x, y: o.y, w: o.w, h: o.h, z: o.z, file: o.file, body: o.body, font: o.font, size: o.size, fx: o.fx, fy: o.fy });
// Objects made through the API after the page opened are unknown to it: open it again, on the same spread.
const reopen = async (p) => { await p.reload(); await p.waitForSelector('#strip .mini[aria-current]'); };
const T = (name, fn) => test(name, { skip }, fn);

// ---- the screen ----
T('apre la doppia, la striscia e le scritte (criterio 3)', () => withPage(async (p) => {
  const labels = await p.locator('#strip .mini-l').allInnerTexts();
  assert.deepEqual(labels, ['Copertina', '2-3', '4-5', '6-7', '8-9', '10-11', '12-13', '14-15']);
  assert.deepEqual(await p.locator('#strip .mini').evaluateAll((l) => [l[0], l[4], l[7]].map((e) => e.title.split(', ').slice(0, 2).join(', '))), ['Copertina e retro', '8-9, centrale', '14-15, colophon']); // the whole name, for the pointer and for screen readers
  assert.equal(await p.locator('#bar .bar-title').innerText(), 'Numero di prova');
  assert.equal(await p.locator('#spread-name').innerText(), 'Copertina e retro');
  assert.equal(await p.locator('#objects .obj').count(), 5); // cover photo, title, back text, two page numbers
  assert.match(await p.locator('#tray-title').innerText(), /^Sul tavolo, [78] foto$/); // 8 with the 20 MP photo
  assert.equal(await p.locator('a[href="/numero/1/foto"]').count(), 1);
  assert.equal(await p.locator('a[href="/numero/1/esporta"]').count(), 2);
  assert.equal(await p.locator('#small').isVisible(), false);
  // the sheet is the largest 296:210 rectangle in the free space, and the overlay is as big as the sheet
  const s = await p.evaluate(() => { const r = (id) => document.getElementById(id).getBoundingClientRect(), f = document.getElementById('fit'), c = getComputedStyle(f), n = (k) => parseFloat(c[k]); return { stage: r('stage'), ov: r('ov'), fit: { width: f.offsetWidth - n('paddingLeft') - n('paddingRight'), height: f.offsetHeight - n('paddingTop') - n('paddingBottom') } }; });
  assert.ok(Math.abs(s.stage.width / s.stage.height - 296 / 210) < 0.002);
  assert.ok(Math.abs(s.ov.width - s.stage.width) < 0.5 && Math.abs(s.ov.height - s.stage.height) < 0.5);
  assert.ok(s.stage.width <= s.fit.width + 0.5 && s.stage.height <= s.fit.height + 0.5 && (s.stage.width > s.fit.width - 1 || s.stage.height > s.fit.height - 1));
}));

T('5: il semaforo e i ppi di una foto (1200 × 800 e 600 × 400)', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await tray(p, 'foto-1200.jpg').click();
  await p.waitForSelector('[data-field=w]');
  await setField(p, 'w', 148);
  await p.click('[data-act=whole]');
  assert.equal(await field(p, 'h').inputValue(), '98,7');
  assert.equal(await p.locator('.badge').innerText(), '206 ppi');
  assert.match(await sema(p), /Al limite\.\s*206 ppi/);
  assert.equal(await p.locator('#insp .sema.lim').count(), 1);
  assert.equal(await p.locator('.badge .dot.lim').count(), 1);
  await setField(p, 'w', 100);
  await p.click('[data-act=whole]');
  assert.equal(await p.locator('.badge').innerText(), '305 ppi');
  assert.match(await sema(p), /Si stampa bene\.\s*305 ppi/);
  assert.equal(await p.locator('#insp .sema.ok').count(), 1);
  await p.click('[data-act=remove]');
  await tray(p, 'foto-600.jpg').click();
  await p.waitForSelector('[data-field=w]');
  await setField(p, 'w', 148);
  await p.click('[data-act=whole]');
  assert.equal(await p.locator('.badge').innerText(), '103 ppi');
  assert.match(await sema(p), /Troppo grande per questa foto\.\s*103 ppi/);
  assert.equal(await p.locator('#insp .sema.no').count(), 1);
  // the strip warns about the spread, the inspector of the empty selection says so too
  await saved(p);
  assert.equal(await p.locator('[data-spread="5"] .flag.w').count(), 1);
  await p.keyboard.press('Escape');
  assert.match(await sema(p), /1 foto da sistemare/);
  const o = (await onSpread(5)).find((x) => x.kind === 'photo');
  assert.equal(o.w, 148); assert.ok(Math.abs(o.h - 98.67) < 0.01);
  await clear(5);
}));

for (const [w, h] of [[1280, 800], [1100, 650]]) {
  T(`7: la calamita a 6 pixel, linea viola «agganciata al margine», x = 158,0 e le frecce (${w}×${h})`, () => withPage(async (p) => {
    await clear(5);
    await openSpread(p, 5);
    await tray(p, 'orizzontale.png').click();
    await p.waitForSelector('[data-field=w]');
    for (const [f, v] of [['x', 170], ['y', 40], ['w', 40], ['h', 30]]) await setField(p, f, v);
    const g = await geo(p);
    const drag = async (px) => { // pull the frame by its middle so that its left edge ends px pixels from x = 158 mm
      const [cx, cy] = await center(p, '#objects .obj.photo');
      const x0 = parseFloat((await field(p, 'x').inputValue()).replace(',', '.'));
      await p.mouse.move(cx, cy); await p.mouse.down();
      await p.mouse.move(cx + (158 - x0) * g.k + px, cy, { steps: 8 });
      return async () => { await p.mouse.up(); await saved(p); };
    };
    // 8 pixels away: no snap
    let up = await drag(8);
    assert.equal(await p.locator('#ov .snap-y').count(), 0);
    assert.equal(await p.locator('#ov .snap-t').count(), 0);
    await up();
    assert.notEqual(await field(p, 'x').inputValue(), '158,0');
    await setField(p, 'x', 170);
    // 4 pixels away: the line and its words appear while dragging, and x is exactly 158,0 once let go
    up = await drag(4);
    assert.equal(await p.locator('#ov .snap-y').count(), 1);
    assert.equal(await p.locator('#ov .snap-t').innerText(), 'agganciata al margine');
    const line = await p.locator('#ov .snap-y').evaluate((e) => parseFloat(e.style.left));
    assert.ok(Math.abs(line - 158 * g.k) < 0.6, `line at ${line}px, margin at ${158 * g.k}`);
    assert.equal(await p.locator('#app.is-dragging').count(), 1);
    await up();
    assert.equal(await field(p, 'x').inputValue(), '158,0');
    assert.equal(await p.locator('#ov .snap-y').count(), 0);
    assert.equal((await onSpread(5)).find((o) => o.kind === 'photo').x, 158);
    // arrows: 1 mm, with shift 10 mm, no snapping, and pressed within 600 ms they are one gesture
    const before = p.gestures;
    await p.keyboard.press('ArrowRight');
    assert.equal(await field(p, 'x').inputValue(), '159,0');
    await p.keyboard.press('Shift+ArrowRight');
    assert.equal(await field(p, 'x').inputValue(), '169,0');
    await p.keyboard.press('ArrowDown');
    assert.equal(await field(p, 'y').inputValue(), '41,0');
    await p.waitForTimeout(800); await saved(p);
    assert.equal(p.gestures - before, 1);
    const o = (await onSpread(5)).find((o) => o.kind === 'photo');
    assert.deepEqual([o.x, o.y], [169, 41]);
    // one undo takes all three presses back
    await p.keyboard.press('Control+z'); await saved(p);
    assert.equal(await field(p, 'x').inputValue(), '158,0');
    await clear(5);
  }, { w, h }));
}

T('8: il modello «Due foto» con 20 foto sul tavolo mette le tre meno usate, ⌘Z riporta la doppia com\'era', async () => {
  const f = (i) => `f${String(i).padStart(2, '0')}.jpg`;
  await gesto(Array.from({ length: 17 }, (_, i) => ({ op: 'put', obj: photoObj(2 + (i % 2), f(i + 1), 10 + (i % 4) * 30, 10 + Math.floor(i / 4) * 20, 25, 16) })), 4);
  await gesto([{ op: 'put', obj: textObj(5, 'Questo sparisce col modello', 20, 20) }, { op: 'put', obj: photoObj(5, 'f01.jpg', 100, 100, 30, 20) }], 4);
  await withPage(async (p) => {
    const was = (await onSpread(5, 4)).map(lite);
    await openSpread(p, 5);
    assert.equal(await p.locator('#tray .tt').count(), 20);
    await p.click('[data-model=due]'); await saved(p);
    await p.waitForFunction(() => document.querySelectorAll('#objects .obj').length === 3);
    const now = await onSpread(5, 4);
    assert.deepEqual(now.map((o) => o.file), ['f18.jpg', 'f19.jpg', 'f20.jpg']);
    assert.ok(now.every((o) => o.kind === 'photo'));
    assert.match(await toastText(p), /Modello messo/);
    assert.equal(await tray(p, 'f18.jpg').getAttribute('aria-label'), 'Metti la foto f18.jpg sulla pagina, usata 1 volta');
    await p.keyboard.press('Control+z'); await saved(p);
    await p.waitForFunction(() => document.querySelectorAll('#objects .obj').length === 2);
    assert.deepEqual((await onSpread(5, 4)).map(lite), was);
    assert.equal(await tray(p, 'f18.jpg').getAttribute('aria-label'), 'Metti la foto f18.jpg sulla pagina');
  }, { issue: 4 });
});

T('9: il testo ha tre misure pronte e la misura libera da 7 a 120 pt, nero o bianco, titolo a peso 500, due caratteri; si scrive sulla pagina, con a capo ed emoji', () => withPage(async (p) => {
  await clear(6);
  await openSpread(p, 6); await reopen(p); // the page was opened before the spread was emptied
  await p.click('[data-act=add-text]');
  await p.waitForSelector('[data-field=body]');
  assert.deepEqual(await p.locator('[data-size]').evaluateAll((l) => l.map((e) => +e.dataset.size)), [9, 11, 30]);
  assert.deepEqual(await p.locator('[data-font]').evaluateAll((l) => l.map((e) => e.dataset.font)), ['serif', 'sans']);
  assert.equal(await p.locator('#insp input[data-field=size]').count(), 1);
  assert.equal(await p.locator('.selbox i').count(), 2); // a text has only its two sides
  await p.click('[data-size="30"]');
  assert.equal(await p.locator('#objects .obj.text').evaluate((e) => getComputedStyle(e).fontSize), '40px'); // 30 pt
  const look = () => p.locator('#objects .obj.text').evaluate((e) => { const c = getComputedStyle(e); return [parseFloat(c.fontSize).toFixed(2) + 'px', c.fontWeight, c.color]; });
  assert.deepEqual(await look(), ['40.00px', '500', 'rgb(29, 29, 31)']); // the title: weight 500
  await setField(p, 'size', 12.5); await saved(p);
  assert.deepEqual(await look(), ['16.67px', '400', 'rgb(29, 29, 31)']); // free size, not a title: weight 400
  assert.equal((await onSpread(6))[0].size, 12.5);
  await setField(p, 'size', 6); // under 7 pt: refused, the text stays
  assert.ok(await p.locator('#insp .err').count());
  assert.equal((await look())[0], '16.67px');
  await setField(p, 'size', 20); await saved(p);
  assert.equal((await look())[1], '500'); // from 20 pt it is a title
  await setField(p, 'size', 121);
  assert.ok(await p.locator('#insp .err').count());
  await p.click('[data-size="30"]'); await saved(p);
  await p.click('[data-color=white]'); await saved(p);
  assert.equal((await look())[2], 'rgb(255, 255, 255)');
  assert.equal((await onSpread(6))[0].color, 'white');
  await p.click('[data-font=sans]'); await saved(p);
  let o = (await onSpread(6))[0];
  assert.deepEqual([o.size, o.font], [30, 'sans']);
  // a size under 7 pt is refused by the server as well
  const bad = await api('POST', '/api/numero/1/gesto', { ops: [{ op: 'put', obj: { id: o.id, size: 6 } }] });
  assert.equal(bad.status, 400);
  // written on the page: the gesture counts when leaving the text
  const before = p.gestures;
  await p.locator('#objects .obj.text').dblclick();
  assert.equal(await p.locator('#objects .obj.text[contenteditable]:not([contenteditable=false])').count(), 1);
  assert.equal(await p.locator('.selbox').count(), 0);
  await p.keyboard.type('Ciao àèì 😀 tutti');
  await p.keyboard.press('Enter');
  await p.keyboard.type('Seconda riga');
  assert.equal(p.gestures, before); await p.waitForTimeout(200); assert.equal(p.gestures, before);
  await p.mouse.click(...(await (async () => { const b = await p.locator('#fit').boundingBox(); return [b.x + 8, b.y + 300]; })()));
  await saved(p);
  assert.equal(p.gestures, before + 1);
  o = (await onSpread(6))[0];
  assert.equal(o.body, 'Ciao àèì 😀 tutti\nSeconda riga');
  assert.equal(await p.locator('#objects .obj.text').innerText(), o.body);
  // the textarea of the inspector is the same text
  await p.locator('#objects .obj.text').click();
  await p.locator('[data-field=body]').fill('Da qui\ne basta');
  await p.locator('[data-field=body]').blur(); await saved(p);
  assert.equal((await onSpread(6))[0].body, 'Da qui\ne basta'); // stays on the spread: the Go test finds it in the PDF
}));

T('12: chiuso il browser a metà lavoro e riaperto, la doppia è com\'era all\'ultimo gesto', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await tray(p, 'verticale.jpg').click();
  await p.waitForSelector('[data-field=w]');
  await p.click('[data-act=add-text]');
  await p.waitForFunction(() => document.querySelectorAll('#objects .obj').length === 2);
  const [cx, cy] = await center(p, '#objects .obj.photo');
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + 60, cy - 30, { steps: 5 }); await p.mouse.up();
  await p.click('[data-act=finish]');
  await saved(p);
  const before = await dom(p), fin = await p.locator('[data-act=finish]').getAttribute('aria-pressed');
  await p.reload();
  await p.waitForSelector('#strip .mini[aria-current]');
  assert.equal(await p.locator('#strip .mini[aria-current]').getAttribute('data-spread'), '5');
  assert.deepEqual(await dom(p), before);
  assert.equal(await p.locator('[data-act=finish]').getAttribute('aria-pressed'), fin);
  await api('POST', '/api/numero/1/gesto', { ops: [{ op: 'finished', spread: 5, value: false }] });
  await clear(5);
}));

T('14: «Finita» su 4-5: l\'altra persona lo vede nella striscia e lo toglie', () => withPage(async (a) => {
  await openSpread(a, 2);
  assert.equal(await a.locator('[data-act=finish]').getAttribute('aria-pressed'), 'false');
  await a.click('[data-act=finish]'); await saved(a);
  assert.equal(await a.locator('[data-act=finish]').getAttribute('aria-pressed'), 'true');
  assert.equal(await a.locator('[data-spread="2"] .flag:not(.w)').count(), 1);
  await withPage(async (b) => {
    assert.equal(await b.locator('[data-spread="2"] .flag:not(.w)').count(), 1, 'the other person sees the mark');
    assert.match(await b.locator('[data-spread="2"]').getAttribute('aria-label'), /finita/);
    await openSpread(b, 2);
    assert.equal(await b.locator('[data-act=finish]').getAttribute('aria-pressed'), 'true');
    await b.click('[data-act=finish]'); await saved(b);
    assert.equal(await b.locator('[data-spread="2"] .flag:not(.w)').count(), 0);
  });
  await a.reload(); await a.waitForSelector('#strip .mini');
  assert.equal(await a.locator('[data-spread="2"] .flag:not(.w)').count(), 0);
  assert.equal((await state()).spreads[2].finished, false);
}));

T('15: le guide di stampa sono accese all\'apertura e l\'interruttore le spegne (il PDF lo controlla il test Go)', () => withPage(async (p) => {
  assert.equal(await p.locator('[data-act=guides]').getAttribute('aria-pressed'), 'true');
  assert.deepEqual(await p.locator('#ov .gd-l').allInnerTexts(), ['Abbondanza 3 mm', 'Piega', 'Margine sicuro']);
  assert.equal(await p.locator('#ov .gd').count(), 7);
  await p.click('[data-act=guides]');
  assert.equal(await p.locator('#ov .gd').count(), 0);
  assert.equal(await p.locator('[data-act=guides]').getAttribute('aria-pressed'), 'false');
  assert.equal(await p.locator('#sheet .gd, #objects .gd').count(), 0); // they live in the overlay only
  await p.click('[data-act=guides]');
  assert.equal(await p.locator('#ov .gd').count(), 7);
  await p.reload(); await p.waitForSelector('#strip .mini'); // and are on again at the next opening
  assert.equal(await p.locator('[data-act=guides]').getAttribute('aria-pressed'), 'true');
}));

T('23: un testo di cinque righe va a capo sulle stesse parole (le righe dello schermo; il PDF le confronta il test Go)', async () => {
  const body = 'Un testo di cinque righe: lo schermo e il PDF lo spezzano sulle stesse parole, riga per riga, e nessuna riga resta scoperta.';
  await gesto([{ op: 'put', obj: textObj(3, body, 20, 125, 52, 40) }]); // spread 3 = pages 6-7, the text is on page 6
  await withPage(async (p) => {
    await openSpread(p, 3);
    const lines = await p.evaluate((body) => {
      const el = [...document.querySelectorAll('#objects .obj.text')].find((e) => e.textContent === body);
      const tn = el.firstChild, r = document.createRange(), out = [];
      for (const m of el.textContent.matchAll(/\S+/g)) {
        r.setStart(tn, m.index); r.setEnd(tn, m.index + m[0].length);
        const top = Math.round(r.getClientRects()[0].top);
        if (out.length && Math.abs(out.at(-1).top - top) < 4) out.at(-1).w.push(m[0]); else out.push({ top, w: [m[0]] });
      }
      return out.map((l) => l.w.join(' '));
    }, body);
    assert.equal(lines.length, 5, lines.join(' | '));
    fs.writeFileSync(path.join(OUT, 'righe-23.json'), JSON.stringify({ page: 6, lines }));
  }, { pos: 3 });
});

// ---- the gestures ----
T('trascinare una foto dal tavolo: cade dove la si lascia, larga 70 mm se orizzontale e 50 se verticale', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  const g = await geo(p);
  for (const [file, w] of [['orizzontale.png', 70], ['verticale.jpg', 50]]) {
    const b = await tray(p, file).boundingBox(), n = (await onSpread(5)).length;
    await p.mouse.move(b.x + 20, b.y + 20); await p.mouse.down();
    await p.mouse.move(b.x + 100, b.y + 60, { steps: 4 });
    assert.equal(await p.locator('.drag-ph').count(), 1);
    assert.equal(await tray(p, file).evaluate((e) => e.classList.contains('is-dragging')), true);
    const [dx, dy] = file === 'verticale.jpg' ? [230, 110] : [70, 100];
    await p.mouse.move(g.l + dx * g.k, g.t + dy * g.k, { steps: 6 }); await p.mouse.up();
    await p.waitForFunction((n) => document.querySelectorAll('#objects .obj').length === n + 1, n);
    await saved(p);
    const o = (await onSpread(5)).find((x) => x.file === file);
    assert.equal(o.w, w);
    assert.ok(Math.abs(o.x + o.w / 2 - dx) < 0.3 && Math.abs(o.y + o.h / 2 - dy) < 0.3, JSON.stringify(o));
    assert.equal(await p.locator('.drag-ph').count(), 0);
  }
  // letting go outside the sheet puts nothing
  const b = await tray(p, 'foto-600.jpg').boundingBox();
  await p.mouse.move(b.x + 20, b.y + 20); await p.mouse.down(); await p.mouse.move(b.x + 40, b.y + 60, { steps: 4 }); await p.mouse.up();
  assert.match(await toastText(p), /Lasciala sopra la pagina/);
  assert.equal((await onSpread(5)).length, 2);
  await clear(5);
}));

T('scelta: clic, ⇧, rettangolo sul vuoto, più cose spostate insieme in un gesto solo e annullate tutte', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 20, 20, 50, 33), photoObj(5, 'verticale.jpg', 80, 20, 40, 60), textObj(5, 'Una didascalia', 20, 150, 60, 8, 9), photoObj(5, 'foto-600.jpg', 170, 20, 50, 33));
  await openSpread(p, 5); await reopen(p);
  const ids = (await onSpread(5)).map((o) => o.id);
  const [a] = await center(p, `[data-id="${ids[0]}"]`).then((c) => [c]);
  await p.mouse.click(...a);
  assert.equal(await p.locator('.selbox').count(), 1);
  assert.equal(await p.locator('.selbox i').count(), 8);
  await p.keyboard.down('Shift');
  await p.mouse.click(...(await center(p, `[data-id="${ids[1]}"]`)));
  await p.keyboard.up('Shift');
  assert.equal(await p.locator('.selbox.multi').count(), 2);
  assert.equal(await p.locator('.selbox i').count(), 0);
  assert.equal(await p.locator('#insp h2').innerText(), '2 cose scelte');
  assert.match(await toastText(p), /Spostale insieme/);
  // a rectangle on empty space
  const g = await geo(p);
  await p.mouse.click(g.l + 5, g.t + 100); // empty: deselects
  assert.equal(await p.locator('.selbox').count(), 0);
  await p.mouse.move(g.l + 10 * g.k, g.t + 10 * g.k); await p.mouse.down();
  await p.mouse.move(g.l + 125 * g.k, g.t + 90 * g.k, { steps: 6 });
  assert.equal(await p.locator('#ov .marq').count(), 1);
  await p.mouse.up();
  assert.equal(await p.locator('#ov .marq').count(), 0);
  assert.equal(await p.locator('.selbox.multi').count(), 2);
  // arrows move both, one gesture, one undo
  const before = (await onSpread(5)).map(lite), n = p.gestures;
  await p.keyboard.press('Shift+ArrowRight'); await p.keyboard.press('ArrowDown');
  await p.waitForTimeout(800); await saved(p);
  assert.equal(p.gestures - n, 1);
  const moved = await onSpread(5);
  assert.deepEqual(moved.slice(0, 2).map((o) => [o.x, o.y]), [[30, 21], [90, 21]]);
  assert.deepEqual(moved.slice(2).map(lite), before.slice(2));
  await p.keyboard.press('Control+z'); await saved(p);
  assert.deepEqual((await onSpread(5)).map(lite), before);
  await clear(5);
}));

T('doppio clic su una foto: si sposta dentro la cornice, la cornice non si muove', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 60));
  await openSpread(p, 5); await reopen(p);
  const [cx, cy] = await center(p, '#objects .obj.photo');
  await p.mouse.dblclick(cx, cy);
  assert.equal(await p.locator('#objects .obj.pan').count(), 1);
  assert.match(await toastText(p), /dentro la cornice/);
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + 30, cy + 10, { steps: 5 }); await p.mouse.up(); await saved(p);
  const o = (await onSpread(5))[0];
  assert.deepEqual([o.x, o.y, o.w, o.h], [30, 20, 60, 60]);
  assert.ok(o.fx < 0.5, `fx ${o.fx}: dragging right shows more of the left side`);
  assert.equal(o.fy, 0.5); // the photo has no room to move up or down in this frame
  await p.mouse.click(cx + 200, cy + 150); // a click outside ends it
  assert.equal(await p.locator('#objects .obj.pan').count(), 0);
  await clear(5);
}));

T('la foto nella cornice senza trascinare: Invio due volte e frecce, oppure i pulsanti', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 60));
  await openSpread(p, 5); await reopen(p);
  await p.locator('#objects .obj.photo').focus();
  await p.keyboard.press('Enter');
  assert.equal(await p.locator('#objects .obj.pan').count(), 0, 'the first Enter chooses it');
  await p.keyboard.press('Enter');
  assert.equal(await p.locator('#objects .obj.pan').count(), 1);
  const n = p.gestures;
  await p.keyboard.press('ArrowRight'); await p.keyboard.press('Shift+ArrowRight'); await p.waitForTimeout(700); await saved(p);
  assert.equal(p.gestures - n, 1, 'one gesture');
  let o = (await onSpread(5))[0];
  assert.deepEqual([o.x, o.y, o.w, o.h, o.fy], [30, 20, 60, 60, 0.5]);
  assert.ok(o.fx < 0.5, `fx ${o.fx}`);
  await p.keyboard.press('Escape'); // out of the photo, which stays chosen: now the arrows move the frame
  assert.equal(await p.locator('#objects .obj.pan').count(), 0);
  await p.keyboard.press('ArrowRight'); await p.waitForTimeout(700); await saved(p);
  const fx = (o = (await onSpread(5))[0]).fx;
  assert.equal(o.x, 31);
  const b = (d) => p.locator(`[data-act=pan][data-dir=${d}]`);
  assert.equal(await b('up').getAttribute('aria-disabled'), 'true', 'no room up or down in this frame');
  await b('left').click(); await saved(p);
  assert.ok((await onSpread(5))[0].fx > fx, 'the button moves the photo');
  await p.keyboard.press('Control+z'); await saved(p);
  assert.equal((await onSpread(5))[0].fx, fx);
  await clear(5);
}));

T('togliere con Canc: avviso con Annulla, l\'oggetto torna uguale (stesso id)', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40));
  await openSpread(p, 5); await reopen(p);
  const was = (await onSpread(5)).map(lite);
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  await p.keyboard.press('Delete'); await saved(p);
  assert.equal(await p.locator('#objects .obj').count(), 0);
  assert.equal((await onSpread(5)).length, 0);
  assert.match(await p.locator('.toast').innerText(), /^Foto tolta dalla pagina\.$/);
  assert.equal(await p.locator('.toast [data-act=toast-undo]').getAttribute('aria-label'), 'Annulla');
  await p.click('[data-act=toast-undo]'); await saved(p);
  assert.equal(await p.locator('#objects .obj').count(), 1);
  assert.deepEqual((await onSpread(5)).map(lite), was);
  assert.equal(await p.locator('[data-act=undo]').isDisabled(), true); // the undo of the removal used the only entry
  await clear(5);
}));

T('Porta al vivo e Rimetti la foto intera', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 170, 30, 100, 50));
  await openSpread(p, 5); await reopen(p);
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  await p.click('[data-act=bleed]'); await saved(p);
  let o = (await onSpread(5))[0];
  assert.deepEqual([o.x, o.y, o.w, o.h], [148, -3, 151, 216]);
  await p.click('[data-act=whole]'); await saved(p);
  o = (await onSpread(5))[0];
  const f = (await state()).tray.find((x) => x.file === 'orizzontale.png');
  assert.deepEqual([o.x, o.y, o.w], [148, -3, 151]);
  assert.ok(Math.abs(o.h - (151 * f.ph) / f.pw) < 0.01, `h ${o.h}`);
  await clear(5);
}));

T('Annulla con conflitto 409: se un altro ha cambiato l\'oggetto non annulla e dice chi', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await tray(p, 'orizzontale.png').click();
  await p.waitForSelector('[data-field=w]');
  const [cx, cy] = await center(p, '#objects .obj.photo');
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + 40, cy + 20, { steps: 5 }); await p.mouse.up(); await saved(p);
  const mine = (await onSpread(5))[0];
  // somebody else, outside the page, moves the same photo
  await gesto([{ op: 'put', obj: { id: mine.id, x: 100, y: 100 }, ifVersion: mine.version }]);
  await p.keyboard.press('Control+z'); await saved(p);
  await p.waitForFunction(() => /L'ha cambiata Anna\./.test((document.querySelector('.toast') ?? document.getElementById('hint')).innerText));
  assert.equal(await p.locator('.toast').count(), 1);
  const now = (await onSpread(5))[0];
  assert.deepEqual([now.x, now.y, now.by], [100, 100, 'Anna']); // nothing was undone
  const el = await p.locator('#objects .obj.photo').evaluate((e) => [e.style.left, e.style.top]);
  assert.deepEqual(el, ['100mm', '100mm']); // and the page shows what the server has
  await clear(5);
}, { ignore: /409|Failed to load resource/ }));

T('un errore del server: la pagina ricarica lo stato e avvisa', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40));
  await openSpread(p, 5); await reopen(p);
  await p.route('**/gesto', (r) => r.fulfill({ status: 500, contentType: 'application/json', body: '{"error":"server"}' }));
  const [cx, cy] = await center(p, '#objects .obj.photo');
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + 60, cy + 30, { steps: 5 }); await p.mouse.up(); await saved(p);
  await p.waitForFunction(() => /Non sono riuscito a salvare/.test((document.querySelector('.toast') ?? document.getElementById('hint')).innerText));
  assert.equal(await toastText(p), 'Non sono riuscito a salvare l\'ultimo gesto: ho ricaricato la pagina dal server.');
  assert.equal(await p.locator('#objects .obj.photo').evaluate((e) => e.style.left), '30mm'); // back where the server has it
  await p.unroute('**/gesto');
  await clear(5);
}, { ignore: /500|Failed to load resource/ }));

// ---- bad cases ----
T('foto mancante: segnaposto col nome del file, ispettore, tavolo e striscia', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'sparita.jpg', 20, 20, 80, 50));
  await openSpread(p, 5); await reopen(p);
  const m = p.locator('#objects .obj.photo.missing');
  assert.equal(await m.count(), 1);
  assert.equal(await m.locator('b').innerText(), 'Foto mancante');
  assert.equal(await m.locator('small').innerText(), 'sparita.jpg');
  assert.equal(await p.locator('.tt.missing').count(), 1);
  assert.equal(await p.locator('[data-spread="5"] .flag.w').count(), 1);
  await p.mouse.click(...(await center(p, '#objects .obj.missing')));
  assert.match(await sema(p), /Foto mancante\.\s*Non trovo sparita\.jpg/);
  assert.equal(await p.locator('.badge').count(), 0);
  assert.equal(await p.locator('[data-field=w]').count(), 0);
  await p.click('[data-act=remove]'); await saved(p);
  assert.equal((await onSpread(5)).length, 0);
}));

T('nomi lunghissimi e 24 pagine (numero 2)', () => withPage(async (p) => {
  const labels = await p.locator('#strip .mini-l').allInnerTexts();
  assert.equal(labels.length, 12);
  assert.equal(labels[6], '12-13'); assert.equal(labels[11], '22-23');
  const wide = await p.evaluate(() => ({ doc: document.documentElement.scrollWidth, win: innerWidth,
    ttl: (({ scrollWidth, clientWidth }) => [scrollWidth, clientWidth])(document.querySelector('#bar .bar-title')),
    title: document.querySelector('#bar .bar-title').title.length, exp: document.querySelector('#bar .btn.go').getBoundingClientRect().right,
    strip: (({ scrollWidth, clientWidth }) => [scrollWidth, clientWidth])(document.getElementById('strip')) }));
  assert.ok(wide.doc <= wide.win, 'the page does not scroll sideways');
  assert.ok(wide.ttl[0] > wide.ttl[1], 'the name is cut with dots');
  assert.ok(wide.title > 100 && wide.exp <= wide.win, 'whole name in title, Esporta still on screen');
  assert.ok(wide.strip[0] > wide.strip[1], 'the strip scrolls sideways');
  // the photo with a path of 100 characters: placed, chosen, its name wraps inside the inspector
  await tray(p, 'Uscita di notte con il gruppo al porto vecchio/IMG_20260111_223045_HDR_PANO_finale_versione_definitiva_2.jpg').click();
  await p.waitForSelector('[data-field=w]');
  await p.waitForFunction(() => document.querySelector('#objects .obj.photo img')?.complete);
  const insp = await p.evaluate(() => { const e = document.getElementById('insp'); return [e.scrollWidth, e.clientWidth]; });
  assert.ok(insp[0] <= insp[1], 'the inspector does not scroll sideways');
  // all twelve spreads open one after the other, the last one scrolls into view
  for (let i = 0; i < 12; i++) await openSpread(p, i);
  assert.ok(await p.locator('[data-spread="11"]').evaluate((e) => { const r = e.getBoundingClientRect(), s = document.getElementById('strip').getBoundingClientRect(); return r.right <= s.right + 1 && r.left >= s.left - 1; }));
  await openSpread(p, 0);
  await clear(0, 2);
}, { issue: 2, pos: 0 }));

T('doppia vuota e tavolo vuoto (numero 3): il suggerimento, l\'ispettore e i modelli dicono la stessa cosa', () => withPage(async (p) => {
  assert.equal(await p.locator('#objects .obj').count(), 0);
  assert.equal(await toastText(p), 'Prima metti qualche foto sul tavolo.');
  assert.match(await p.locator('#insp .note').first().innerText(), /Questa doppia è vuota\. Prima metti qualche foto sul tavolo/);
  assert.equal(await p.locator('#insp .sema:visible').count(), 0);
  assert.equal(await p.locator('.tpl:disabled').count(), 4);
  assert.equal(await p.locator('[data-act=undo]').isDisabled(), true);
  assert.match(await p.locator('#tray').innerText(), /Il tavolo è vuoto/);
  assert.equal(await p.locator('#tray-title').innerText(), 'Sul tavolo, 0 foto');
  await p.keyboard.press('Control+z');
  assert.match(await toastText(p), /Non c'è niente da annullare/);
  // a text can be added anyway, and taken back with undo
  await p.click('[data-act=add-text]');
  await p.waitForSelector('#objects .obj.text');
  assert.equal(await p.locator('#objects .obj.text').innerText(), 'Scrivi qui il testo.');
  await p.keyboard.press('Escape');
  await p.keyboard.press('Control+z'); await saved(p);
  assert.equal(await p.locator('#objects .obj').count(), 0);
  assert.equal((await onSpread(1, 3)).length, 0);
}, { issue: 3, pos: 1 }));

T('doppia con 30 oggetti, testi con emoji e a capo, foto da 20 MP', async () => {
  await clear(3, 3);
  const words = ['Notte 🌙', 'Riga uno\nriga due\nriga tre', 'Anna Maria Grazia Bellandi-Rossetti 日本語 العربية', '😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀😀', 'https://www.example.org/fotografia/mostre/2026/notte-in-citta-con-gli-amici', ''];
  const objs = [];
  for (let i = 0; i < 30; i++) {
    const x = 5 + (i % 6) * 47, y = 5 + Math.floor(i / 6) * 40;
    objs.push(i % 3 === 0 ? textObj(3, words[(i / 3) % 6] || 'Vuoto', x, y, 40, 10, [9, 11, 30][(i / 3) % 3]) : photoObj(3, ['orizzontale.png', 'verticale.jpg', 'foto-600.jpg'][i % 3], x, y, 40, 30));
  }
  await gesto(objs.map((obj) => ({ op: 'put', obj })), 3);
  await withPage(async (p) => {
    const t0 = Date.now();
    await openSpread(p, 3);
    await p.waitForFunction(() => document.querySelectorAll('#objects .obj').length === 30);
    assert.ok(Date.now() - t0 < 3000);
    await p.keyboard.press('Control+a');
    assert.equal(await p.locator('#insp h2').innerText(), '30 cose scelte');
    assert.equal(await p.locator('.selbox.multi').count(), 30);
    // every text object takes the height of its text, and no object leaves the sheet's bleed box
    const bad = await p.evaluate(() => [...document.querySelectorAll('#objects .obj.text')].filter((e) => e.scrollHeight - 1 > e.clientHeight + 1).map((e) => e.textContent));
    assert.deepEqual(bad, []);
    const emoji = await p.locator('#objects .obj.text', { hasText: '😀😀😀' }).first().evaluate((e) => [e.scrollWidth <= e.clientWidth + 1, e.getBoundingClientRect().height > 0]);
    assert.deepEqual(emoji, [true, true]);
    // the long word without spaces breaks inside its box
    assert.equal(await p.locator('#objects .obj.text', { hasText: 'https://www.example.org' }).evaluate((e) => e.scrollWidth <= e.clientWidth + 1), true);
    // taken off all together (one gesture) and back all together
    const before = (await onSpread(3, 3)).map(lite);
    await p.keyboard.press('Delete'); await saved(p);
    assert.equal((await onSpread(3, 3)).length, 0);
    assert.match(await toastText(p), /^Tolte dalla pagina\.$/);
    await p.keyboard.press('Control+z'); await saved(p);
    assert.deepEqual((await onSpread(3, 3)).map(lite), before);
  }, { issue: 3, pos: 3 });
  await clear(3, 3);
});

test('foto da 20 MP: l\'anteprima arriva e la foto si disegna', { skip: skip || !process.env.FOTOZINE_BIG }, () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  const t0 = Date.now();
  await tray(p, 'grande-20mp.jpg').click();
  await p.waitForSelector('[data-field=w]');
  await p.waitForFunction(() => { const i = document.querySelector('#objects .obj.photo img'); return i && i.complete && i.naturalWidth > 0; }, null, { timeout: 30000 });
  const w = await p.locator('#objects .obj.photo img').evaluate((i) => [i.naturalWidth, i.naturalHeight]);
  assert.equal(Math.max(...w), 2000);
  assert.ok(Date.now() - t0 < 20000, `first preview of 20 MP took ${Date.now() - t0} ms`);
  assert.match(await sema(p), /ppi/);
  await clear(5);
}));

// ---- the view: zoom and panels ----
const pct = (p) => p.locator('#zoom-now').innerText();
const scale = async (p) => (await geo(p)).k / (96 / 25.4);
const near = (a, b, tol, msg) => assert.ok(Math.abs(a - b) <= tol, `${msg || ''} ${a} vs ${b}`);

T('lo zoom: tasti, pulsanti e pizzico; il punto sotto il puntatore resta lì; a ogni scala un trascinamento vale gli stessi millimetri', () => withPage(async (p) => {
  await withPhoto(p);
  const whole = await scale(p);
  assert.equal(await p.locator('[data-z=fit]').getAttribute('aria-disabled'), 'true');
  await p.keyboard.press('Control+-'); assert.equal(await pct(p), '50%');
  await p.keyboard.press('Control+='); assert.equal(await p.locator('[data-z=fit]').getAttribute('aria-disabled'), 'true', 'the whole spread is one of the steps');
  await p.keyboard.press('Control+='); await p.keyboard.press('Control+='); assert.equal(await pct(p), '100%');
  near(await scale(p), 1, 0.001);
  for (let i = 0; i < 6; i++) await p.click('[data-z=in]');
  assert.equal(await pct(p), '400%');
  for (let i = 0; i < 9; i++) await p.click('[data-z=out]');
  assert.equal(await pct(p), '25%');
  assert.equal(await p.locator('#ov .gd-l').first().isVisible(), false, 'no room for the names of the guides');
  await p.keyboard.press('Control+0'); near(await scale(p), whole, 0.001);
  // the pinch, over a corner of the photo
  const o = (await only())[0], g = await geo(p), at = [g.l + o.x * g.k, g.t + o.y * g.k];
  await p.mouse.move(...at); await p.keyboard.down('Control'); await p.mouse.wheel(0, -150); await p.keyboard.up('Control');
  await p.waitForFunction((v) => document.getElementById('zoom-now').textContent !== v, Math.round(whole * 100) + '%');
  const g2 = await geo(p);
  assert.ok(g2.k > g.k * 1.5);
  near(g2.l + o.x * g2.k, at[0], 1.5, 'x'); near(g2.t + o.y * g2.k, at[1], 1.5, 'y');
  // a slow pinch from the whole spread moves too
  await p.keyboard.press('Control+0');
  await p.evaluate(() => { const f = document.getElementById('fit'); for (let i = 0; i < 60; i++) f.dispatchEvent(new WheelEvent('wheel', { deltaY: -1, ctrlKey: true, bubbles: true, cancelable: true, clientX: 600, clientY: 300 })); });
  near(await scale(p), whole * Math.exp(0.3), 0.01, 'slow pinch');
  await p.keyboard.press('Control+0'); await p.mouse.move(...at); await p.keyboard.down('Control'); await p.mouse.wheel(0, -150); await p.keyboard.up('Control');
  await p.waitForFunction((v) => document.getElementById('zoom-now').textContent !== v, Math.round(whole * 100) + '%');
  // the paper goes along with space and drag, and no gesture is made
  const before = p.gestures, [cx, cy] = await center(p, '#fit');
  await p.keyboard.down(' ');
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx - 40, cy - 30, { steps: 3 }); await p.mouse.up();
  await p.keyboard.up(' ');
  const g3 = await geo(p);
  near(g3.l, g2.l - 40, 1.5); near(g3.t, g2.t - 30, 1.5);
  assert.equal(p.gestures, before); assert.equal(await p.locator('.selbox').count(), 0);
  // at 100% 60 px are 15,9 mm
  await p.click('#zoom-now');
  const b = await p.locator('#objects .obj.photo').boundingBox(), f = await p.locator('#fit').boundingBox();
  const sx = Math.max(b.x, f.x) + 40, sy = Math.max(b.y, f.y) + 40;
  await p.mouse.move(sx, sy); await p.mouse.down(); await p.mouse.move(sx + 60, sy + 45, { steps: 6 }); await p.mouse.up(); await saved(p);
  const o2 = (await only())[0], k = 96 / 25.4;
  near(o2.x, o.x + 60 / k, 2.2, 'x, but for the snap'); near(o2.y, o.y + 45 / k, 2.2, 'y');
  await clear(5);
}));

T('ingrandita, la pagina continua sotto i pannelli: una foto lasciata lì non finisce sulla pagina', () => withPage(async (p) => {
  await clear(5); await openSpread(p, 5); await reopen(p);
  for (let i = 0; i < 4; i++) await p.click('[data-z=in]');
  const b = await tray(p, 'foto-1200.jpg').boundingBox(), m = await p.locator('#models').boundingBox();
  await p.mouse.move(b.x + 20, b.y + 20); await p.mouse.down(); await p.mouse.move(m.x + 60, m.y + 30, { steps: 5 }); await p.mouse.up();
  assert.match(await toastText(p), /Lasciala sopra la pagina/);
  assert.equal((await only()).length, 0);
}));

T('un testo piccolo si scrive da vicino, poi la vista torna; il clic che chiude la scrittura non sposta quello che tocca', () => withPage(async (p) => {
  await withPhoto(p);
  await create(textObj(5, 'Una didascalia piccola', 200, 180, 60, 5, 9));
  await reopen(p);
  const whole = await scale(p), txt = p.locator('#objects .obj.text');
  await txt.dblclick();
  assert.ok((await scale(p)) * 9 * 96 / 72 >= 16.9, 'at least 17 px on screen');
  const b = await txt.boundingBox(), f = await p.locator('#fit').boundingBox();
  assert.ok(b.x >= f.x && b.y >= f.y && b.y + b.height <= f.y + f.height, 'the text is in sight');
  await p.keyboard.type('Nuova'); await p.keyboard.press('Escape'); await saved(p);
  await p.waitForFunction((w) => Math.abs(document.getElementById('stage').offsetWidth - w) < 2, whole * 296 * 96 / 25.4);
  assert.equal((await only()).find((o) => o.kind === 'text').body, 'Nuova');
  // the press lands on the photo: chosen, not moved, and the view goes back after the release
  await txt.dblclick();
  await p.evaluate(() => { const r = document.querySelector('#objects .obj.photo').getBoundingClientRect(), f = document.getElementById('fit'), q = f.getBoundingClientRect(); f.scrollLeft += r.right - q.left - 80; f.scrollTop += r.top - q.top - 40; });
  const ph = await p.locator('#objects .obj.photo').boundingBox(), x = Math.max(ph.x, f.x) + 20, y = Math.max(ph.y, f.y) + 30, was = (await only()).find((o) => o.kind === 'photo');
  await p.mouse.move(x, y); await p.mouse.down(); await p.waitForTimeout(50); await p.mouse.move(x + 1, y + 1); await p.mouse.up();
  await p.waitForFunction((w) => Math.abs(document.getElementById('stage').offsetWidth - w) < 2, whole * 296 * 96 / 25.4);
  assert.equal(await p.locator('.selbox').count(), 1);
  await saved(p);
  const now = (await only()).find((o) => o.kind === 'photo');
  assert.deepEqual([now.x, now.y], [was.x, was.y]);
  // changed by hand while writing: the view stays as it was put
  await txt.dblclick(); await p.keyboard.press('Control+='); const mine = await pct(p);
  await p.keyboard.press('Escape'); await p.waitForTimeout(100);
  assert.equal(await pct(p), mine);
  // «+» pressed while writing: from the view of the writing, not from the one before
  await p.keyboard.press('Control+0'); await txt.dblclick(); const wr = await scale(p);
  await p.click('[data-z=in]', { delay: 80 }); await p.waitForTimeout(500);
  assert.ok(await scale(p) > wr, 'larger than while writing');
  // magnified and scrolled: it comes back to the same place; a double click on another text passes from one to the other
  await create(textObj(5, 'Altro testo', 200, 120, 60, 10, 30)); await reopen(p);
  await p.click('#zoom-now'); await p.evaluate(() => { const f = document.getElementById('fit'); f.scrollLeft = 330; f.scrollTop = 150; });
  await txt.first().dblclick(); await p.keyboard.press('Escape'); await p.waitForTimeout(100);
  assert.deepEqual(await p.evaluate(() => { const f = document.getElementById('fit'); return [f.scrollLeft, f.scrollTop]; }), [330, 150]);
  await p.keyboard.press('Control+0'); await txt.first().dblclick(); await txt.nth(1).dblclick();
  assert.equal(await txt.nth(1).getAttribute('contenteditable'), 'plaintext-only');
  await p.keyboard.press('Escape'); await p.waitForTimeout(100); near(await scale(p), whole, 0.001);
  await clear(5);
}));

T('i pannelli si chiudono e si riaprono, la pagina prende il posto, il focus passa da un pulsante all\'altro', () => withPage(async (p) => {
  const w0 = await scale(p);
  await p.click('#lib [data-act=panel]');
  assert.equal(await p.locator('#lib').isVisible(), false);
  assert.equal(await p.evaluate(() => document.activeElement.matches('.reopen[data-panel=lib]')), true);
  await p.click('#insp [data-act=panel]');
  assert.ok(await scale(p) > w0 * 1.2, 'the page is larger');
  await p.keyboard.press('Enter');
  assert.equal(await p.locator('#insp').isVisible(), true);
  assert.equal(await p.evaluate(() => !!document.activeElement.closest('#insp')), true);
  await p.click('.reopen[data-panel=lib]');
  near(await scale(p), w0, 0.001);
  // with the library shut, the last object removed: the focus goes to the button that opens it
  await withPhoto(p); await p.click('#lib [data-act=panel]');
  await p.locator('#objects .obj.photo').focus(); await p.keyboard.press('Enter'); await p.keyboard.press('Delete'); await saved(p);
  assert.equal(await p.evaluate(() => document.activeElement.matches('.reopen[data-panel=lib]')), true);
}));

T('la finestra di un browser ingrandito al 200% (720 × 450): la scrivania resta aperta, i pannelli uno alla volta', () => withPage(async (p) => {
  assert.equal(await p.locator('#small').isVisible(), false);
  const shown = () => p.evaluate(() => ['lib', 'insp'].filter((id) => !document.getElementById(id).hidden));
  assert.deepEqual(await shown(), []);
  const inside = () => p.evaluate(() => [...document.querySelectorAll('#bar .bar-l, #bar .acts, #bar .bar-stato, #strip, #tools, .reopen:not([hidden]), #lib:not([hidden]), #insp:not([hidden])')].filter((e) => e.offsetParent && e.checkVisibility()).every((e) => { const r = e.getBoundingClientRect(); return r.left >= 0 && r.right <= innerWidth && r.top >= 0 && r.bottom <= innerHeight; }));
  assert.equal(await inside(), true);
  await p.click('.reopen[data-panel=lib]'); assert.deepEqual(await shown(), ['lib']);
  assert.equal(await p.evaluate(() => { const l = document.getElementById('lib'); return l.scrollHeight > l.clientHeight; }), true, 'the library scrolls');
  assert.equal(await p.evaluate(() => { const r = document.getElementById('lib').getBoundingClientRect(); for (let x = r.left + 4; x < r.right; x += 12) for (let y = r.top + 20; y < r.bottom - 20; y += 12) if (!document.elementFromPoint(x, y).closest('#lib')) return `${x},${y}`; return true; }), true, 'nothing of the page over the library');
  await p.click('.reopen[data-panel=insp]'); assert.deepEqual(await shown(), ['insp']); assert.equal(await inside(), true);
  await p.setViewportSize({ width: 1280, height: 800 });
  await p.waitForFunction(() => !document.getElementById('lib').hidden && !document.getElementById('insp').hidden);
  // so low that the whole spread is under 25%: «meno» does not enlarge it
  await p.setViewportSize({ width: 700, height: 330 }); await p.waitForTimeout(100);
  const low = await scale(p); assert.ok(low < 0.25); await p.click('[data-z=out]'); near(await scale(p), low, 0.001);
}, { w: 720, h: 450 }));

T('nella Home sull\'Air (1340 × 689) il pannello del testo sta tutto in vista e la doppia prende almeno un terzo della finestra', () => withPage(async (p) => {
  await clear(5); await openSpread(p, 5); await reopen(p);
  await p.click('[data-act=add-text]'); await p.waitForSelector('[data-field=body]');
  assert.deepEqual(await p.evaluate(() => { const e = document.getElementById('insp'); return [e.scrollHeight <= e.clientHeight, e.scrollWidth <= e.clientWidth]; }), [true, true]);
  const area = await p.evaluate(() => { const r = document.getElementById('stage').getBoundingClientRect(); return r.width * r.height / innerWidth / innerHeight; });
  assert.ok(area > 0.33, area);
  // a photo has more buttons than a text: they fit too, and the arrow back to the issues is still an arrow
  await clear(5);
  await p.click('.tt:not(.missing)'); await p.waitForSelector('#insp [data-act=swap]');
  assert.equal(await p.evaluate(() => { const e = document.getElementById('insp'); return e.scrollHeight <= e.clientHeight; }), true);
  assert.match(await p.innerHTML('a.bar-back'), /icone\.svg#chevron-left/);
  await clear(5);
}, { w: 1340, h: 689 }));

T('la finestra sotto 600 × 320 mostra l\'avviso e non lascia fare gesti', () => withPage(async (p) => {
  assert.equal(await p.locator('#small').isVisible(), true);
  assert.equal(await p.locator('#small h2').innerText(), 'Serve una finestra più grande');
  assert.match(await p.locator('#small p').innerText(), /600 × 320/);
  const [cx, cy] = await center(p, '#objects .obj');
  await p.mouse.click(cx, cy, { force: true }).catch(() => { });
  assert.equal(await p.locator('.selbox').count(), 0);
  await p.setViewportSize({ width: 1280, height: 800 });
  assert.equal(await p.locator('#small').isVisible(), false);
}, { w: 590, h: 600 }));

T('numero che non c\'è: la pagina si apre e dice «Numero non trovato» (non il JSON)', async () => {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 }, locale: 'it-IT' }), p = await ctx.newPage();
  const r = await p.goto(`${BASE}/numero/999/scrivania`);
  assert.equal(r.status(), 200);
  await p.waitForSelector('#small.show');
  assert.equal(await p.locator('#small h2').innerText(), 'Numero non trovato');
  assert.equal((await api('GET', '/api/numero/999')).status, 404);
  await ctx.close();
});

// ---- what the reviewers found ----
const dragBy = async (p, sel, dx, dy) => { const [cx, cy] = await center(p, sel); await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + dx, cy + dy, { steps: 5 }); await p.mouse.up(); };
const only = async (pos = 5, kind) => (await onSpread(pos)).filter((o) => !kind || o.kind === kind);
// a photo on spread 5, put by the API, and the page opened on it
const withPhoto = async (p, x = 30, y = 20, w = 60, h = 40) => { await clear(5); await create(photoObj(5, 'orizzontale.png', x, y, w, h)); await openSpread(p, 5); await reopen(p); };

T('Annulla: le frecce e subito ⌘Z tolgono la spinta; il gesto di prima resta annullabile e non c\'è un finto conflitto', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await tray(p, 'orizzontale.png').click();
  await p.waitForSelector('[data-field=w]'); await saved(p);
  const x0 = (await only())[0].x;
  await dragBy(p, '#objects .obj.photo', 60, 20); await saved(p);
  const x1 = (await only())[0].x;
  assert.ok(x1 > x0 + 10);
  for (let i = 0; i < 3; i++) await p.keyboard.press('ArrowRight');
  await p.keyboard.press('Control+z'); // well within the 600 ms
  await saved(p);
  assert.equal((await only())[0].x, x1, 'the push is undone, the drag is not');
  assert.doesNotMatch(await toastText(p), /L'ha cambiata/);
  await p.keyboard.press('Control+z'); await saved(p);
  assert.equal((await only())[0].x, x0, 'and the drag was still on the stack');
  await clear(5);
}));

T('l\'avviso breve annulla il suo gesto e perde il pulsante quando ne parte un altro', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await p.click('[data-model=due]'); await saved(p);
  assert.equal(await p.locator('.toast [data-act=toast-undo]').count(), 1);
  await p.click('[data-act=toast-undo]'); await saved(p);
  assert.equal((await only()).length, 0, 'Annulla of the notice took the model off');
  await p.click('[data-model=due]'); await saved(p);
  await dragBy(p, '#objects .obj.photo', 40, 10); await saved(p);
  assert.equal(await p.locator('.toast [data-act=toast-undo]').count(), 0, 'the notice of the model does not offer to undo the move');
  assert.equal((await only()).length, 3);
  // the same after a removal
  await p.keyboard.press('Delete'); await saved(p);
  assert.equal(await p.locator('.toast [data-act=toast-undo]').count(), 1);
  await p.keyboard.press('Escape');
  await dragBy(p, '#objects .obj.photo >> nth=0', 20, 10); await saved(p);
  assert.equal(await p.locator('.toast [data-act=toast-undo]').count(), 0);
  await clear(5);
}));

T('due finestre sullo stesso oggetto: un gesto non manda la versione, vale l\'ultimo arrivato', () => withPage(async (p) => {
  await withPhoto(p);
  const mine = (await only())[0];
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  await gesto([{ op: 'put', obj: { id: mine.id, x: 100, y: 100 } }], 1, 'Bruno'); // somebody else moves it: the page follows
  await p.waitForFunction(() => document.querySelector('#objects .obj.photo').style.left === '100mm');
  await dragBy(p, '#objects .obj.photo', 50, 0); await saved(p);
  const now = (await only())[0];
  assert.equal(now.by, 'Tu');
  assert.ok(Math.abs(now.x - (100 + 50 / (await geo(p)).k)) < 1, `x ${now.x}: the drag started from where Bruno left the photo`);
  assert.doesNotMatch(await toastText(p), /L'ha cambiata/);
  await clear(5);
}, { ignore: /409/ }));

T('un testo lungo non si butta: 840 caratteri a 30 pt entrano; uno troppo alto resta com\'è scritto e il motivo si dice', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await p.click('[data-act=add-text]');
  await p.waitForSelector('[data-field=body]');
  await p.click('[data-size="30"]'); await saved(p);
  const long = Array(120).fill('Parola').join(' ');
  await p.locator('[data-field=body]').fill(long);
  await p.locator('[data-field=body]').blur(); await saved(p);
  const o = (await only())[0];
  assert.equal(o.body, long);
  assert.ok(o.h > 400 && o.h <= 2000, `h ${o.h}`);
  assert.doesNotMatch(await toastText(p), /Non sono riuscito/);
  // too tall for any server: not sent, not reloaded, still in the field, and the notice says why
  const huge = Array(700).fill('Parola').join(' ');
  await p.locator('[data-field=body]').fill(huge);
  await p.locator('[data-field=body]').blur();
  await p.waitForFunction(() => /troppo lungo/.test((document.querySelector('.toast') ?? document.getElementById('hint')).innerText));
  assert.equal(await p.locator('[data-field=body]').inputValue(), huge);
  assert.equal((await only())[0].body, long);
  await clear(5);
}));

T('scrivere sulla pagina: le righe in scrittura sono quelle salvate (Invio ripetuto), e un doppio clic su una parola non ricomincia', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await p.click('[data-act=add-text]');
  await p.waitForSelector('[data-field=body]');
  const el = p.locator('#objects .obj.text');
  await el.dblclick();
  await p.keyboard.type('a');
  await p.keyboard.press('Enter'); await p.keyboard.press('Enter');
  await p.keyboard.type('b');
  await p.keyboard.press('Enter'); await p.keyboard.press('Enter'); await p.keyboard.press('Enter');
  await p.keyboard.type('uno due tre');
  const editing = await el.evaluate((e) => Math.round(e.offsetHeight / parseFloat(getComputedStyle(e).lineHeight)));
  // a double click on a word selects the word, it does not start the writing again
  const [wx, wy] = await el.evaluate((e) => { const tn = e.lastChild, i = tn.data.indexOf('due'), r = document.createRange(); r.setStart(tn, i + 1); r.setEnd(tn, i + 2); const b = r.getBoundingClientRect(); return [b.x + b.width / 2, b.y + b.height / 2]; });
  await p.mouse.dblclick(wx, wy);
  assert.equal(await p.evaluate(() => getSelection().toString().trim()), 'due');
  await p.keyboard.press('Escape'); await saved(p);
  const o = (await only())[0];
  assert.equal(o.body, 'a\n\nb\n\n\nuno due tre');
  const saved_ = await el.evaluate((e) => Math.round(e.offsetHeight / parseFloat(getComputedStyle(e).lineHeight)));
  assert.equal(saved_, editing, 'as many lines saved as were written');
  assert.equal(saved_, 6);
  await clear(5);
}));

T('un doppio clic crea una cosa sola: una foto, un testo; e il secondo testo sta accanto o sotto, non sopra', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await p.route('**/gesto', async (r) => { await new Promise((ok) => setTimeout(ok, 300)); r.continue(); }); // the first answer is slow: the second click comes before it
  await tray(p, 'foto-600.jpg').click(); await tray(p, 'foto-600.jpg').click(); await saved(p);
  await p.click('[data-act=add-text]'); await p.click('[data-act=add-text]'); await saved(p);
  assert.equal((await only(5, 'photo')).length, 1);
  assert.equal((await only(5, 'text')).length, 1);
  await p.unroute('**/gesto');
  await p.click('[data-act=add-text]'); await saved(p);
  const [a, b] = await only(5, 'text');
  assert.equal((await only(5, 'text')).length, 2);
  const touch = a.x < b.x + b.w && a.x + a.w > b.x && a.y < b.y + b.h && a.y + a.h > b.y;
  assert.equal(touch, false, JSON.stringify([a, b].map(lite)));
  await clear(5);
}));

T('il pulsante Annulla della barra annulla l\'ultimo gesto (come ⌘Z)', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await p.click('[data-act=add-text]'); await saved(p);
  assert.equal((await only(5, 'text')).length, 1);
  await p.click('[data-act=undo]'); await saved(p);
  assert.equal((await only(5, 'text')).length, 0);
}));

T('Esc durante un trascinamento lo annulla: l\'oggetto torna dov\'era e non parte nessun gesto', () => withPage(async (p) => {
  await withPhoto(p);
  const before = await dom(p), n = p.gestures, v = (await only())[0].version;
  const [cx, cy] = await center(p, '#objects .obj.photo');
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + 80, cy + 30, { steps: 5 });
  assert.notDeepEqual(await dom(p), before);
  await p.keyboard.press('Escape');
  await p.mouse.move(cx + 120, cy + 30, { steps: 3 }); await p.mouse.up();
  assert.deepEqual(await dom(p), before);
  await p.waitForTimeout(200);
  assert.equal(p.gestures, n);
  assert.equal((await only())[0].version, v);
  assert.equal(await p.locator('#app.is-dragging').count(), 0);
  // a resize from a handle too
  await p.mouse.click(cx, cy);
  const h = await p.locator('.selbox i[data-h=se]').boundingBox();
  await p.mouse.move(h.x + 4, h.y + 4); await p.mouse.down(); await p.mouse.move(h.x + 60, h.y + 40, { steps: 4 }); await p.keyboard.press('Escape'); await p.mouse.up();
  assert.deepEqual(await dom(p), before);
  assert.equal(p.gestures, n);
  await clear(5);
}));

T('chiudere o nascondere la pagina: le frecce in attesa e il testo in scrittura partono subito', () => withPage(async (p) => {
  await withPhoto(p);
  const x0 = (await only())[0].x;
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  for (let i = 0; i < 3; i++) await p.keyboard.press('ArrowRight');
  const t0 = Date.now();
  await p.evaluate(() => dispatchEvent(new Event('pagehide')));
  await saved(p);
  assert.ok(Date.now() - t0 < 500, 'it did not wait for the 600 ms of the arrows');
  assert.equal((await only())[0].x, x0 + 3);
  // a text being written
  await clear(5); await create(textObj(5, 'Prima', 20, 20, 100, 8)); await reopen(p);
  await p.locator('#objects .obj.text').dblclick();
  await p.keyboard.type('Scritto e chiuso');
  await p.evaluate(() => dispatchEvent(new Event('pagehide')));
  await saved(p);
  assert.equal((await only())[0].body, 'Scritto e chiuso');
  await clear(5);
}));

T('rete caduta: avviso fisso, nessun gesto, e quando torna la pagina è quella del server', () => withPage(async (p) => {
  await withPhoto(p);
  const was = await dom(p);
  await p.route('**/api/**', (r) => r.abort());
  await dragBy(p, '#objects .obj.photo', 70, 30);
  await p.waitForSelector('#live:not([hidden])');
  assert.equal((await p.locator('#live').innerText()).trim(), 'Mi ricollego…');
  assert.equal(await p.locator('#app.offline').count(), 1);
  const n = p.gestures;
  await p.keyboard.press('Control+a'); await p.keyboard.press('Delete'); await p.keyboard.press('ArrowRight');
  await dragBy(p, '#objects .obj.photo', 20, 20).catch(() => { });
  await p.waitForTimeout(900);
  assert.equal(p.gestures, n, 'no gesture is sent while the server cannot be reached');
  assert.equal(await p.locator('#live:not([hidden])').count(), 1, 'the notice does not go away by itself');
  await p.unroute('**/api/**');
  await p.waitForSelector('#live[hidden]', { state: 'attached', timeout: 15000 });
  assert.deepEqual(await dom(p), was, 'the page is the server\'s again');
  assert.match(await toastText(p), /Un gesto non è stato confermato/); // said, never done again by itself
  assert.equal(await p.locator('#app.offline').count(), 0);
  assert.equal((await only()).length, 1);
  await clear(5);
}, { ignore: /Failed to load resource|ERR_/ }));

T('l\'anteprima non arriva ma la foto c\'è: un\'altra prova dopo qualche secondo, poi «Anteprima non disponibile»', () => withPage(async (p) => {
  await clear(5); await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40)); await openSpread(p, 5);
  let asked = 0;
  await p.route(/anteprima\?f=orizzontale\.png&n=2000/, (r) => { asked++; r.fulfill({ status: 500, body: '' }); });
  await reopen(p);
  const m = p.locator('#objects .obj.missing');
  await m.waitFor({ timeout: 10000 });
  assert.equal(await m.locator('b').innerText(), 'Anteprima non disponibile');
  assert.equal(await p.locator('#objects .obj.missing b', { hasText: 'Foto mancante' }).count(), 0);
  assert.equal(asked, 2, 'tried again once');
  assert.equal(await m.getAttribute('role'), 'button');
  // a hiccup that passes: the second try works and the photo is there
  await p.unroute(/anteprima\?f=orizzontale\.png&n=2000/);
  let n = 0;
  await p.route(/anteprima\?f=orizzontale\.png&n=2000/, (r) => (n++ ? r.continue() : r.fulfill({ status: 500, body: '' })));
  await reopen(p);
  await p.waitForFunction(() => { const i = document.querySelector('#objects .obj.photo img'); return i && i.complete && i.naturalWidth > 0; }, null, { timeout: 10000 });
  assert.equal(await p.locator('#objects .obj.missing').count(), 0);
  await clear(5);
}, { ignore: /500|Failed to load resource/ }));

T('la tessera «Mancante» del tavolo dice quante volte è usata e il clic dice che cosa fare', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'sparita.jpg', 20, 20, 80, 50), photoObj(5, 'sparita.jpg', 20, 80, 80, 50));
  await openSpread(p, 5); await reopen(p);
  const tt = p.locator('.tt.missing');
  assert.equal(await tt.locator('.cnt').innerText(), '2');
  assert.match(await tt.getAttribute('aria-label'), /Foto mancante: sparita\.jpg, usata 2 volte/);
  await tt.click();
  assert.match(await toastText(p), /«sparita\.jpg» non c'è più nella cartella degli album\. Rimettila al suo posto e ricarica/);
  assert.equal((await only()).length, 2, 'a click on it puts nothing on the page');
  await clear(5);
}));

T('tastiera: gli oggetti si raggiungono con Tab e hanno un nome; Invio sceglie e su un testo scrive; il fuoco resta sul posto', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 20, 20, 60, 40), textObj(5, 'Una didascalia', 20, 150, 60, 8, 9));
  await openSpread(p, 5); await reopen(p);
  const labels = await p.locator('#objects .obj').evaluateAll((l) => l.map((e) => [e.tabIndex, e.getAttribute('aria-label')]));
  assert.match(labels[0][1], /^Foto orizzontale\.png, pagina sinistra, \d+ ppi$/);
  assert.equal(labels[1][1], 'Testo «Una didascalia», pagina sinistra');
  assert.deepEqual(labels.map((l) => l[0]), [0, 0]);
  await p.locator('#objects .obj').first().focus();
  await p.keyboard.press('Tab');
  assert.equal(await p.evaluate(() => document.activeElement.classList.contains('text')), true, 'Tab goes on to the next object');
  await p.keyboard.press('Shift+Tab');
  await p.keyboard.press('Enter');
  assert.equal(await p.locator('#objects .obj.photo').getAttribute('aria-pressed'), 'true');
  assert.equal(await p.locator('.selbox').count(), 1);
  await p.keyboard.press('ArrowRight'); await p.waitForTimeout(800); await saved(p);
  assert.equal((await only(5, 'photo'))[0].x, 21);
  // Enter on a text starts the writing; leaving it keeps the focus on the text
  await p.locator('#objects .obj.text').focus();
  await p.keyboard.press('Enter');
  assert.equal(await p.locator('#objects .obj.text[contenteditable]:not([contenteditable=false])').count(), 1);
  await p.keyboard.type('Cambiata');
  await p.keyboard.press('Escape'); await saved(p);
  assert.equal((await only(5, 'text'))[0].body, 'Cambiata');
  assert.equal(await p.evaluate(() => document.activeElement.classList.contains('text')), true);
  // the strip: the focus stays on the button of the spread that was opened
  await p.locator('[data-spread="3"]').focus();
  await p.keyboard.press('Enter');
  await p.waitForSelector('[data-spread="3"][aria-current]');
  assert.equal(await p.evaluate(() => document.activeElement.dataset.spread), '3');
  await p.keyboard.press('Control+z');
  assert.equal(await p.evaluate(() => document.activeElement.dataset.spread), '3');
  // «Togli dalla pagina»: the focus goes to what is left, not to the page
  await openSpread(p, 5);
  await p.locator('#objects .obj.photo').focus(); await p.keyboard.press('Enter');
  await p.locator('[data-act=remove]').focus(); await p.keyboard.press('Enter'); await saved(p);
  assert.equal((await only(5, 'photo')).length, 0);
  assert.notEqual(await p.evaluate(() => document.activeElement.tagName), 'BODY');
  await clear(5);
}));

T('un campo sbagliato è aria-invalid="true", legato al suo messaggio; si scrive di nuovo e torna a posto', () => withPage(async (p) => {
  await withPhoto(p);
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  const x = field(p, 'x');
  await x.fill('abc'); await x.press('Enter');
  assert.equal(await x.getAttribute('aria-invalid'), 'true');
  const id = await x.getAttribute('aria-describedby');
  assert.equal(await p.locator('#' + id).innerText(), 'Scrivi un numero.');
  await x.fill('4');
  assert.equal(await x.getAttribute('aria-invalid'), null);
  assert.equal(await x.getAttribute('aria-describedby'), null);
  assert.equal(await p.locator('#insp .err').count(), 0);
  // an error left behind goes when the photo is moved and the field shows the page again
  await x.fill('abc'); await x.press('Enter'); await p.locator('#objects .obj.photo').focus(); // out of the field
  await p.mouse.move(0, 0);
  await p.keyboard.press('ArrowDown'); await p.waitForTimeout(800); await saved(p);
  assert.equal(await p.locator('#insp .err').count(), 0);
  assert.equal(await x.getAttribute('aria-invalid'), null);
  await clear(5);
}));

T('con la finestra troppo piccola la scrivania è chiusa anche alla tastiera (⌘A, Canc, frecce, Tab)', () => withPage(async (p) => {
  await withPhoto(p);
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  await p.keyboard.press('Control+a');
  await p.setViewportSize({ width: 1000, height: 300 });
  await p.waitForSelector('#small', { state: 'visible' });
  await p.waitForFunction(() => document.getElementById('desk').inert);
  await p.keyboard.press('Delete'); await p.keyboard.press('ArrowRight'); await p.keyboard.press('Control+a'); await p.keyboard.press('Tab');
  await p.waitForTimeout(800);
  assert.equal((await only()).length, 1, 'nothing was taken off');
  assert.equal((await only())[0].x, 30);
  assert.equal(await p.evaluate(() => ['bar', 'lib', 'desk', 'insp', 'foot'].every((id) => document.getElementById(id).inert)), true);
  assert.equal(await p.evaluate(() => !!document.activeElement.closest('#bar,#lib,#desk,#insp,#foot')), false, 'the focus cannot be under the card');
  await p.setViewportSize({ width: 1280, height: 800 });
  await p.waitForFunction(() => ['bar', 'lib', 'desk', 'insp', 'foot'].every((id) => !document.getElementById(id).inert));
  await clear(5);
}));

for (const [w, h] of [[1100, 650], [1280, 800]]) {
  T(`la barra con un nome lungo non si sovrappone (${w}×${h}): il nome si accorcia con i puntini`, () => withPage(async (p) => {
    const r = await p.evaluate(() => { const b = (s) => document.querySelector(s).getBoundingClientRect(); const l = b('#bar .bar-nav'), m = b('#bar .acts'), e = b('#bar .bar-stato'), sub = b('#spread-name'), ttl = document.querySelector('#bar .bar-title');
      return { l: [l.left, l.right], m: [m.left, m.right], e: [e.left, e.right], sub: sub.right, cut: ttl.scrollWidth > ttl.clientWidth, win: innerWidth }; });
    assert.ok(r.l[1] <= r.m[0], `name box ends at ${r.l[1]}, the steps start at ${r.m[0]}`);
    assert.ok(r.m[1] <= r.e[0], `steps end at ${r.m[1]}, the right box starts at ${r.e[0]}`);
    assert.ok(r.sub <= r.l[1] + 0.5 && r.e[1] <= r.win);
    assert.equal(r.cut, true);
  }, { issue: 2, pos: 0, w, h }));
}

T('oggetti piccoli: solo gli angoli e una presa piccola; un angolo si afferra anche a 12 × 8 mm e il corpo si sposta', () => withPage(async (p) => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 60, 60, 12, 8), photoObj(5, 'verticale.jpg', 120, 60, 60, 80));
  await openSpread(p, 5); await reopen(p);
  const tiny = p.locator('#objects .obj.photo >> nth=0');
  await p.mouse.click(...(await center(p, '#objects .obj.photo >> nth=0')));
  assert.equal(await p.locator('.selbox i').count(), 4);
  assert.deepEqual(await p.locator('.selbox i').evaluateAll((l) => l.map((e) => e.dataset.h).sort()), ['ne', 'nw', 'se', 'sw']);
  const hit = async (x, y) => p.evaluate(([x, y]) => { const e = document.elementFromPoint(x, y); return e.dataset.h || e.className; }, [x, y]);
  const [bx, by] = await center(p, '#objects .obj.photo >> nth=0');
  assert.match(await hit(bx, by), /obj photo/, 'the middle is the photo, not a handle');
  const se = await p.locator('.selbox i[data-h=se]').boundingBox();
  assert.equal(await hit(se.x + se.width / 2, se.y + se.height / 2), 'se');
  const nw = await p.locator('.selbox i[data-h=nw]').boundingBox();
  assert.equal(await hit(nw.x + nw.width / 2, nw.y + nw.height / 2), 'nw');
  // the corner is taken and pulled: the frame grows; the body moves it
  const g = await geo(p);
  await p.mouse.move(se.x + se.width / 2, se.y + se.height / 2); await p.mouse.down(); await p.mouse.move(se.x + 40, se.y + 30, { steps: 4 }); await p.mouse.up(); await saved(p);
  const grown = (await only())[0];
  assert.ok(grown.w > 20 && grown.x === 60, JSON.stringify(grown));
  const [mx, my] = await center(p, '#objects .obj.photo >> nth=0');
  await p.mouse.move(mx, my); await p.mouse.down(); await p.mouse.move(mx + 30, my, { steps: 4 }); await p.mouse.up(); await saved(p);
  assert.ok((await only())[0].x > grown.x + 5, 'pulling the body moves the photo');
  assert.equal((await only())[0].w, grown.w);
  void tiny; void g;
  await clear(5);
}));

T('i suggerimenti: «Spostala…» solo con una foto scelta; i tasti secondo la piattaforma; il testo ha x, y e larghezza', () => withPage(async (p) => {
  await withPhoto(p);
  assert.doesNotMatch(await toastText(p), /Spostala/);
  await p.mouse.click(...(await center(p, '#objects .obj.photo')));
  assert.match(await toastText(p), /^Spostala, o allargala dagli angoli/);
  const mod = await p.evaluate(() => (/Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl'));
  await p.keyboard.press('Escape');
  const keys = await p.locator('#insp .keys').innerText();
  assert.ok(keys.includes(mod === '⌘' ? '⌘Z' : 'Ctrl+Z') && keys.includes(`⇧ o ${mod} ne aggiungi`), keys);
  // the text: x, y and width, written like the photo's (no height: the words decide)
  await clear(5);
  await p.click('[data-act=add-text]');
  await p.waitForSelector('[data-field=body]');
  assert.deepEqual(await p.locator('#insp [data-field]:not([data-field=body])').evaluateAll((l) => l.map((e) => e.dataset.field)), ['size', 'x', 'y', 'w']);
  for (const [f, v] of [['x', 50], ['y', 60], ['w', 80]]) await setField(p, f, v);
  await saved(p);
  const o = (await only())[0];
  assert.deepEqual([o.x, o.y, o.w], [50, 60, 80]);
  await setField(p, 'w', 500);
  assert.equal(await p.locator('#insp .err').innerText(), 'Da 5 a 400 mm.');
  await clear(5);
}));

T('la foto che si toglie con Annulla non lascia «sposta dentro la cornice» sullo schermo', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await tray(p, 'orizzontale.png').click();
  await p.waitForSelector('[data-field=w]'); await saved(p);
  await p.locator('#objects .obj.photo').dblclick();
  assert.match(await toastText(p), /dentro la cornice/);
  await p.keyboard.press('Control+z'); await saved(p);
  assert.equal(await p.locator('#objects .obj').count(), 0);
  assert.doesNotMatch(await toastText(p), /dentro la cornice/);
}));

// ---- together (step 4): two people, two browsers ----
const two = (fn, opts = {}) => withPage((a) => withPage((b) => fn(a, b), { who: 'Bruno', pos: 5, ...opts }), { who: 'Anna', pos: 5, ...opts });
const soon = (page, fn, arg) => page.waitForFunction(fn, arg, { timeout: 1000 }); // «entro un secondo» (SPEC 7)
const shown = (p) => p.locator('#objects .obj.photo').evaluate((e) => e.style.left + ' ' + e.style.top);

T('11: chi c\'è, il cursore, la foto che si muove mentre la si trascina, e ⌘Z solo dei propri gesti', async () => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40));
  await two(async (a, b) => {
    await soon(b, () => document.querySelectorAll('#people .av').length === 2);
    assert.deepEqual(await b.locator('#people .av').evaluateAll((l) => l.map((e) => e.title)), ['Bruno', 'Anna']);
    await soon(b, () => document.querySelector('[data-spread="5"] .who')?.textContent === 'A');
    assert.match(await toastText(b), /Anna sta lavorando a queste pagine/);

    const [cx, cy] = await center(a, '#objects .obj.photo');
    await a.mouse.move(cx, cy);
    await soon(b, () => document.querySelector('#curs .cur b')?.textContent === 'A');
    const before = await shown(b);
    await a.mouse.down();
    await a.mouse.move(cx + 120, cy + 60, { steps: 8 }); // not released yet
    await soon(b, (was) => { const e = document.querySelector('#objects .obj.photo'); return e.style.left + ' ' + e.style.top !== was; }, before);
    assert.equal((await only())[0].x, 30, 'nothing is saved while it is still in the hand');
    await a.mouse.up();
    await saved(a);
    await soon(b, (want) => { const e = document.querySelector('#objects .obj.photo'); return e.style.left + ' ' + e.style.top === want; }, await shown(a));

    // Bruno moves it, Anna after him: Bruno's undo leaves it and says who
    await b.mouse.click(...(await center(b, '#objects .obj.photo')));
    await b.keyboard.press('ArrowDown'); await b.waitForTimeout(700); await saved(b);
    await soon(a, (want) => document.querySelector('#objects .obj.photo').style.top === want.split(' ')[1], await shown(b));
    await a.mouse.click(...(await center(a, '#objects .obj.photo')));
    await a.keyboard.press('ArrowRight'); await a.waitForTimeout(700); await saved(a);
    await soon(b, (want) => document.querySelector('#objects .obj.photo').style.left === want.split(' ')[0], await shown(a));
    const moved = (await only())[0];
    await b.keyboard.press('Control+z'); await saved(b);
    assert.match(await toastText(b), /L'ha cambiata Anna\./);
    assert.deepEqual((await only())[0], moved);
    await b.screenshot({ path: path.join(OUT, 'live-due.png') });
  }, { ignore: /409/ });
  await clear(5);
});

T('37: un testo lo scrive uno alla volta: l\'altro lo vede cambiare, legge chi scrive e non lo tocca', async () => {
  await clear(5);
  await create(textObj(5, 'Prima', 20, 40, 100), photoObj(5, 'orizzontale.png', 180, 100, 60, 40));
  await two(async (a, b) => {
    await a.locator('#objects .obj.text').dblclick();
    await a.keyboard.type('Sto ');
    // a change of Bruno's arrives while she writes: she goes on writing, where she was
    await b.mouse.click(...(await center(b, '#objects .obj.photo')));
    await b.keyboard.press('Shift+ArrowDown'); await b.waitForTimeout(700); await saved(b);
    await soon(a, () => document.querySelector('#objects .obj.photo').style.top === '110mm');
    await b.keyboard.press('Escape');
    await a.keyboard.type('scrivendo');
    await soon(b, () => document.querySelector('#objects .obj.text').textContent === 'Sto scrivendo');
    await soon(b, () => document.querySelector('#ov .held')?.textContent === 'Anna sta scrivendo');
    assert.equal((await only())[0].body, 'Prima', 'not saved until she leaves it');
    await b.screenshot({ path: path.join(OUT, 'live-testo.png') });
    await b.mouse.click(...(await center(b, '#objects .obj.text')));
    assert.match(await toastText(b), /Anna sta scrivendo questo testo/);
    await b.keyboard.press('Control+a'); await b.keyboard.press('Delete'); await b.keyboard.press('ArrowDown');
    await b.locator('#objects .obj.text').dblclick();
    assert.equal(await b.locator('#objects .obj.text[contenteditable="plaintext-only"]').count(), 0);
    const id = (await only())[0].id;
    assert.equal((await api('POST', '/api/numero/1/gesto', { ops: [{ op: 'del', id }] }, 'Bruno')).status, 409);
    await b.click('[data-model="due"]'); await saved(b); // a model leaves the text somebody is writing
    assert.ok((await only()).some((o) => o.id === id));
    await a.keyboard.press('Escape'); await saved(a);
    await soon(b, () => !document.querySelector('#ov .held'));
    assert.equal((await only()).find((o) => o.id === id).body, 'Sto scrivendo');
  });
  await clear(5);
});

T('37: chi chiude la finestra mentre scrive lascia libero il testo', async () => {
  await clear(5);
  await create(textObj(5, 'Libero', 20, 40, 100));
  await withPage(async (b) => {
    await withPage(async (a) => {
      await a.locator('#objects .obj.text').dblclick();
      await soon(b, () => !!document.querySelector('#ov .held'));
    }, { who: 'Anna', pos: 5 });
    await soon(b, () => !document.querySelector('#ov .held') && document.querySelectorAll('#people .av').length === 1);
  }, { who: 'Bruno', pos: 5 });
  await clear(5);
});

T('13: senza rete compare «Mi ricollego…»; intanto l\'altro sposta, e al ritorno le due doppie sono uguali', async () => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40));
  await two(async (a, b) => {
    await a.context().setOffline(true);
    await a.waitForSelector('#app.offline');
    await b.mouse.click(...(await center(b, '#objects .obj.photo')));
    await b.keyboard.press('Shift+ArrowRight'); await b.waitForTimeout(700); await saved(b);
    await a.context().setOffline(false);
    await a.waitForSelector('#live[hidden]', { state: 'attached', timeout: 20000 });
    assert.deepEqual(await dom(a), await dom(b));
  }, { ignore: /Failed to load resource|ERR_/ });
  await clear(5);
});

// ---- what the review of step 4 found: nothing in the hand or waiting is taken back by what arrives ----
const reload = (p) => p.evaluate(() => load()); // what a «reload», a reconnection or a missed change do

T('una ricarica non si porta via frecce in attesa, gesti in coda e la foto che si ha in mano', async () => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40), photoObj(5, 'orizzontale.png', 150, 100, 60, 40));
  await two(async (a) => {
    const two_ = () => only().then((l) => l.map((o) => o.x));
    await a.mouse.click(...(await center(a, '#objects .obj.photo')));
    for (let i = 0; i < 5; i++) await a.keyboard.press('ArrowRight');
    await reload(a); await a.waitForTimeout(700); await saved(a);
    assert.deepEqual(await two_(), [35, 150], 'arrows');

    await a.route('**/gesto', async (r) => { await new Promise((ok) => setTimeout(ok, 800)); r.continue(); });
    await a.keyboard.press('Shift+ArrowRight');
    await a.mouse.click(...(await center(a, '#objects .obj.photo >> nth=1'))); // sends the arrows of the first
    await a.keyboard.press('Shift+ArrowRight'); await a.waitForTimeout(650); // the second one waits its turn
    await reload(a); await saved(a);
    assert.deepEqual(await two_(), [45, 160], 'queued');
    await a.unroute('**/gesto');

    const [cx, cy] = await center(a, '#objects .obj.photo');
    await a.mouse.move(cx, cy); await a.mouse.down(); await a.mouse.move(cx + 100, cy, { steps: 5 });
    const first = () => a.locator('#objects .obj.photo').first().evaluate((e) => e.style.left);
    const held = await first();
    await reload(a);
    assert.equal(await first(), held, 'still in the hand');
    await a.mouse.up(); await saved(a);
    assert.ok((await only())[0].x > 60, 'where it was let go');
  });
  await clear(5);
});

T('chi sposta un testo non si porta via il colore che un altro gli ha cambiato intanto', async () => {
  await clear(5);
  await create(textObj(5, 'Insieme', 20, 40, 100));
  await two(async (a) => {
    await a.mouse.click(...(await center(a, '#objects .obj.text')));
    await a.keyboard.press('Shift+ArrowRight');
    const id = (await only())[0].id;
    await gesto([{ op: 'put', obj: { id, color: 'white' } }], 1, 'Bruno'); // while the arrows wait
    await a.waitForTimeout(700); await saved(a);
    const o = (await only())[0];
    assert.deepEqual([o.x, o.color], [30, 'white']);
  });
  await clear(5);
});

T('il testo scritto nell\'ispettore quando cade la rete è contato, e non resta tenuto; così se la scheda si nasconde', async () => {
  await clear(5);
  await create(textObj(5, 'Prima', 20, 40, 100));
  await two(async (a, b) => {
    const write = async (words) => {
      await a.mouse.click(...(await center(a, '#objects .obj.text')));
      await a.locator('[data-field=body]').click(); await a.keyboard.press('Control+a');
      await a.keyboard.type(words); // typed, not filled: nothing is saved until the field is left
      await soon(b, () => !!document.querySelector('#ov .held'));
    };
    await write('Persa');
    await a.evaluate(() => dispatchEvent(new Event('offline')));
    await a.waitForSelector('#live[hidden]', { state: 'attached', timeout: 10000 });
    assert.match(await toastText(a), /Un gesto non è stato confermato/);
    await soon(b, () => !document.querySelector('#ov .held'));

    await a.keyboard.press('Escape');
    await write('Lasciata qui');
    await a.evaluate(() => { Object.defineProperty(document, 'visibilityState', { value: 'hidden', configurable: true }); document.dispatchEvent(new Event('visibilitychange')); });
    await soon(b, () => !document.querySelector('#ov .held'));
    assert.equal((await only())[0].body, 'Lasciata qui');
  });
  await clear(5);
});

T('i gesti in coda persi in un\'interruzione breve sono contati', async () => {
  await clear(5);
  await create(photoObj(5, 'orizzontale.png', 30, 20, 60, 40), photoObj(5, 'orizzontale.png', 150, 100, 60, 40));
  await two(async (a) => {
    await a.route('**/gesto', async (r) => { await new Promise((ok) => setTimeout(ok, 4000)); r.continue(); });
    await a.mouse.click(...(await center(a, '#objects .obj.photo')));
    await a.keyboard.press('Shift+ArrowRight');
    await a.mouse.click(...(await center(a, '#objects .obj.photo >> nth=1')));
    await a.keyboard.press('Shift+ArrowRight'); await a.waitForTimeout(650);
    await a.evaluate(() => dispatchEvent(new Event('offline')));
    await a.waitForSelector('#live[hidden]', { state: 'attached', timeout: 10000 });
    assert.match(await toastText(a), /Un gesto non è stato confermato/);
    await saved(a);
    assert.deepEqual((await only()).map((o) => o.x), [40, 150]);
  }, { ignore: /ERR_|Failed to load/ });
  await clear(5);
});

T('50: la riga del colophon si scrive a destra: l\'altra finestra la vede, non la tocca intanto, e resta salvata', async () => {
  const col = '#objects .obj[data-kind=colophon]';
  const text = (p) => p.locator(col).textContent();
  await two(async (a, b) => {
    await a.locator(col).click();
    await a.locator('#f-free').pressSequentially('Stampato a casa');
    await soon(b, (sel) => document.querySelector(sel).textContent.endsWith('Stampato a casa'), col); // not saved yet
    await soon(b, () => /Anna sta scrivendo/.test(document.getElementById('app').textContent));
    assert.equal(a.gestures, 0);
    await a.locator('#f-free').blur();
    await saved(a);
    const saved_ = (await onSpread(7, 5))[0];
    assert.equal(saved_.free, 'Stampato a casa');
    assert.ok(saved_.h > 3, 'the box is as tall as the words: ' + saved_.h);
    await soon(b, () => !/Anna sta scrivendo/.test(document.getElementById('app').textContent));
    assert.equal(await text(b), await text(a));
    // the other one moves it: the line is not sent back with the move
    await b.locator(col).click();
    assert.equal(await b.locator('#f-free').inputValue(), 'Stampato a casa');
    await b.keyboard.press('ArrowDown'); await b.waitForTimeout(700); await saved(b);
    assert.equal((await onSpread(7, 5))[0].free, 'Stampato a casa');
    // the colophon cannot be duplicated: from the keyboard the menu starts on the first row that can be pressed
    await a.click('[data-act=add-text]'); await saved(a);
    await a.keyboard.press('Control+c');
    await a.locator(col).focus();
    await a.keyboard.press('Shift+F10');
    assert.equal(await a.evaluate(() => document.activeElement.dataset.act), 'paste');
  }, { issue: 5, pos: 7 });
});

T('menu: una pagina ripresa dalla memoria del browser (Indietro) si richiede di nuovo al server', () => withPage(async (p) => {
  await Promise.all([p.waitForEvent('load'), p.evaluate(() => dispatchEvent(new PageTransitionEvent('pageshow', { persisted: true })))]);
  await p.waitForSelector('#strip .mini');
}, { ignore: /404/ })); // the desk's test server has no "/", which menu.js asks

// Last on purpose: the circle stays on the sheet, so that the Go test finds it in the PDF.
T('6: allargando solo la larghezza un cerchio resta un cerchio (schermo; il PDF lo confronta il test Go)', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await tray(p, 'orizzontale.png').click();
  await p.waitForSelector('[data-field=w]');
  for (const [f, v] of [['x', 158], ['y', 20], ['w', 60], ['h', 60]]) await setField(p, f, v);
  await saved(p); // the overlay is drawn again when the answer comes
  const g = await geo(p), e = await p.locator('.selbox i[data-h=e]').boundingBox();
  const [ex, ey] = [e.x + e.width / 2, e.y + e.height / 2];
  await p.mouse.move(ex, ey); await p.mouse.down(); await p.mouse.move(ex + 20 * g.k, ey, { steps: 6 }); await p.mouse.up();
  await saved(p);
  const o = (await onSpread(5)).find((x) => x.kind === 'photo');
  assert.ok(Math.abs(o.w - 80) < 0.6 && o.h === 60 && o.x === 158, JSON.stringify(o)); // the handle's middle is a pixel off the edge
  // the picture inside keeps the proportions of the file whatever the frame
  const im = await p.locator('#objects .obj.photo img').evaluate((i) => { const r = i.getBoundingClientRect(); return [r.width / r.height, i.naturalWidth / i.naturalHeight]; });
  assert.ok(Math.abs(im[0] - im[1]) < 0.01, `image ${im[0]} vs file ${im[1]}`);
  await p.keyboard.press('Escape');
  await p.click('[data-act=guides]'); // the shot is of the page as it will be printed
  await p.locator('#objects .obj.photo').screenshot({ path: path.join(OUT, 'cerchio-6.png') });
  fs.writeFileSync(path.join(OUT, 'cerchio-6.json'), JSON.stringify({ spread: 5, x: o.x, y: o.y, w: o.w, h: o.h }));
  assert.ok(fs.statSync(path.join(OUT, 'cerchio-6.png')).size > 1000);
}, { dsf: 2 }));


// ---- ripeti, duplica, copia e incolla, sopra e sotto, sostituisci, menu (gesti mancanti, 23/12) ----
// On issue 4: the PDFs of issue 1 are compared afterwards with what the tests above left on its pages.
const kinds = async (pos) => (await onSpread(pos, 4)).filter((o) => o.kind === 'photo' || o.kind === 'text');
const choose = async (p, id) => { const [x, y] = await center(p, `#objects [data-id="${id}"]`); await p.mouse.click(x, y); };

T('Ripeti rimette quello che Annulla ha tolto, e un gesto nuovo lo chiude', () => withPage(async (p) => {
  await clear(5, 4); await openSpread(p, 5);
  const redo = p.locator('[data-act=redo]');
  assert.equal(await redo.isDisabled(), true);
  await tray(p, 'f01.jpg').click(); await p.waitForSelector('[data-field=x]'); await saved(p);
  await setField(p, 'x', 45); await saved(p);
  await p.locator('#objects .obj').focus();
  for (const [key, n, x] of [['Control+z', 1, 'start'], ['Control+z', 0], ['Control+Shift+z', 1, 'start'], ['Control+y', 1, 45]]) {
    await p.keyboard.press(key); await saved(p);
    const list = await kinds(5);
    assert.equal(list.length, n, key);
    if (x === 45) assert.equal(list[0].x, 45, key); else if (x) assert.notEqual(list[0].x, 45, key);
  }
  assert.equal(await redo.isDisabled(), true);
  await p.click('[data-act=undo]'); await saved(p);
  assert.equal(await redo.isDisabled(), false);
  await p.click('[data-act=add-text]'); await saved(p);
  assert.equal(await redo.isDisabled(), true, 'a new gesture ends what could be redone');
  await clear(5, 4);
}, { issue: 4 }));

T('Duplica, copia e incolla anche su un\'altra doppia, Pag su e Pag giù', () => withPage(async (p) => {
  await clear(5, 4); await clear(6, 4); await openSpread(p, 5);
  await tray(p, 'f01.jpg').click(); await p.waitForSelector('[data-field=x]'); await saved(p);
  await p.keyboard.press('Control+d'); await saved(p);
  let l = await kinds(5);
  assert.equal(l.length, 2);
  assert.deepEqual([l[1].x - l[0].x, l[1].y - l[0].y, l[1].w, l[1].file], [5, 5, l[0].w, l[0].file].map((v) => (typeof v === 'number' ? Math.round(v * 100) / 100 : v)));
  await p.keyboard.press('Control+c');
  await p.keyboard.press('PageDown');
  await p.waitForSelector('[data-spread="6"][aria-current]');
  await p.keyboard.press('Control+v'); await p.keyboard.press('Control+v'); await saved(p);
  const there = await kinds(6);
  assert.equal(there.length, 2);
  assert.deepEqual([there[0].x, there[0].y], [l[1].x, l[1].y], 'the same place on another spread');
  assert.deepEqual([there[1].x, there[1].y], [l[1].x + 5, l[1].y + 5], 'the second a little aside');
  assert.equal(await p.locator('.selbox').count(), 1);
  await p.keyboard.press('PageUp');
  await p.waitForSelector('[data-spread="5"][aria-current]');
  await clear(5, 4); await clear(6, 4);
}, { issue: 4 }));

T('Porta sopra e Porta sotto, con Annulla', () => withPage(async (p) => {
  await clear(5, 4);
  await gesto([photoObj(5, 'f01.jpg', 20, 20, 60, 40), textObj(5, 'Sopra la foto', 100, 120)].map((obj) => ({ op: 'put', obj })), 4);
  await openSpread(p, 5); await reopen(p);
  const order = async () => (await kinds(5)).map((o) => o.kind).join();
  await choose(p, (await kinds(5))[0].id);
  assert.equal(await p.locator('#insp [data-act=back]').getAttribute('aria-disabled'), 'true');
  await p.click('#insp [data-act=front]'); await saved(p);
  assert.equal(await order(), 'text,photo');
  assert.deepEqual(await p.locator('#objects .obj').evaluateAll((l) => l.map((e) => e.classList.contains('photo'))), [false, true]);
  assert.equal(await p.locator('#insp [data-act=front]').getAttribute('aria-disabled'), 'true');
  await p.click('[data-act=undo]'); await saved(p);
  assert.equal(await order(), 'photo,text');
  await clear(5, 4);
}, { issue: 4 }));

T('Sostituisci foto: la cornice resta, la foto cambia; Annulla la rimette; Esc lascia stare', () => withPage(async (p) => {
  await clear(5, 4); await openSpread(p, 5);
  await tray(p, 'f01.jpg').click(); await p.waitForSelector('[data-field=w]'); await saved(p);
  await setField(p, 'w', 90); await saved(p);
  const was = (await kinds(5))[0];
  await p.click('#insp [data-act=swap]');
  assert.equal(await p.locator('#insp [data-act=swap]').getAttribute('aria-pressed'), 'true');
  assert.match(await toastText(p), /foto nuova nel tavolo/);
  await p.keyboard.press('Escape');
  assert.equal(await p.locator('.lib.swapping').count(), 0);
  assert.equal(await p.locator('.selbox').count(), 1, 'Esc leaves the choice');
  await p.click('#insp [data-act=swap]');
  await tray(p, 'f02.jpg').click(); await saved(p);
  let l = await kinds(5);
  assert.equal(l.length, 1, 'no new photo');
  assert.deepEqual([l[0].id, l[0].file, l[0].x, l[0].y, l[0].w, l[0].h, l[0].fx], [was.id, 'f02.jpg', was.x, was.y, was.w, was.h, 0.5]);
  assert.match(await p.locator('#objects img').getAttribute('src'), /f02/);
  await p.click('.toast [data-act=toast-undo]'); await saved(p);
  assert.equal((await kinds(5))[0].file, 'f01.jpg');
  await p.click('[data-act=redo]'); await saved(p);
  assert.equal((await kinds(5))[0].file, 'f02.jpg');
  await clear(5, 4);
}, { issue: 4 }));

T('il tasto destro apre i comandi dell\'oggetto, anche da tastiera nel menu', () => withPage(async (p) => {
  await clear(5, 4);
  await gesto([photoObj(5, 'f01.jpg', 20, 20, 90, 60), textObj(5, 'Un testo', 180, 120)].map((obj) => ({ op: 'put', obj })), 4);
  await openSpread(p, 5); await reopen(p);
  const [x, y] = await center(p, '#objects .obj.photo'), items = () => p.locator('#menu [role=menuitem]').allInnerTexts().then((l) => l.map((s) => s.split('\n')[0]));
  await p.mouse.click(x, y, { button: 'right' });
  assert.deepEqual(await items(), ['Duplica', 'Copia', 'Incolla', 'Porta sopra', 'Porta sotto', 'Sostituisci foto', 'Porta al vivo', 'Rimetti la foto intera', 'Togli dalla pagina']);
  assert.equal(await p.locator('.selbox').count(), 1);
  await p.keyboard.press('ArrowDown'); // the arrows are the menu's, not the object's
  assert.equal((await kinds(5))[0].x, 20);
  await p.keyboard.press('Escape');
  assert.equal(await p.locator('#menu').isVisible(), false);
  assert.equal(await p.locator('.selbox').count(), 1, 'Esc closes the menu only');
  await p.mouse.click(x, y, { button: 'right' });
  await p.locator('#menu [data-act=front]').click(); await saved(p);
  assert.equal((await kinds(5)).map((o) => o.kind).join(), 'text,photo');
  await p.mouse.click(x, y, { button: 'right' });
  await p.locator('#menu [data-act=copy]').click();
  const g = await geo(p); // an empty corner of the page: only Incolla
  await p.mouse.click(g.l + 270 * g.k, g.t + 20 * g.k, { button: 'right' });
  assert.deepEqual(await items(), ['Incolla']);
  await p.locator('#menu [data-act=paste]').click(); await saved(p);
  assert.equal((await kinds(5)).length, 3);
  await p.mouse.click(x, y, { button: 'right' });
  await p.mouse.click(5, 400); // a press outside closes it
  assert.equal(await p.locator('#menu').isVisible(), false);
  await clear(5, 4);
}, { issue: 4 }));
