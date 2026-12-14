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
const skip = BASE ? false : 'FOTOZINE_BASE is not set (desk_e2e_test.go starts the server)';
let browser;
before(async () => {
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
  if (ids.length) await gesto(ids, issue, 'Setup');
}
const photoObj = (spread, file, x, y, w, h) => ({ spread, kind: 'photo', file, fx: 0.5, fy: 0.5, x, y, w, h });
const textObj = (spread, body, x = 20, y = 20, w = 100, h = 10, size = 11) => ({ spread, kind: 'text', body, font: 'serif', size, x, y, w, h });
const create = (...objs) => gesto(objs.map((obj) => ({ op: 'put', obj })));

// A page with its own context; every error of the page is collected and the test fails on any of them.
async function withPage(fn, { issue = 1, w = 1280, h = 800, dsf = 1, pos, ignore } = {}) {
  const ctx = await browser.newContext({ viewport: { width: w, height: h }, deviceScaleFactor: dsf });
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
  assert.deepEqual(labels, ['Copertina e retro', '2-3', '4-5', '6-7', '8-9, centrale', '10-11', '12-13', '14-15, colophon']);
  assert.equal(await p.locator('#bar .ttl').innerText(), 'Numero di prova');
  assert.equal(await p.locator('#spread-name').innerText(), 'Copertina e retro');
  assert.equal(await p.locator('#objects .obj').count(), 5); // cover photo, title, back text, two page numbers
  assert.match(await p.locator('#tray-title').innerText(), /^Sul tavolo, [78] foto$/); // 8 with the 20 MP photo
  assert.equal(await p.locator('a[href="/numero/1/foto"]').count(), 1);
  assert.equal(await p.locator('a[href="/numero/1/esporta"]').count(), 2);
  assert.equal(await p.locator('#small').isVisible(), false);
  // the sheet is the largest 296:210 rectangle in the free space, and the overlay is as big as the sheet
  const s = await p.evaluate(() => { const r = (id) => document.getElementById(id).getBoundingClientRect(); return { stage: r('stage'), ov: r('ov'), fit: r('fit') }; });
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
  assert.equal(await p.locator('[data-spread="5"] .ic.w').count(), 1);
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
    assert.match(await p.locator('#hint').innerText(), /Modello messo/);
    assert.equal(await tray(p, 'f18.jpg').getAttribute('aria-label'), 'Foto f18.jpg, usata 1 volta');
    await p.keyboard.press('Control+z'); await saved(p);
    await p.waitForFunction(() => document.querySelectorAll('#objects .obj').length === 2);
    assert.deepEqual((await onSpread(5, 4)).map(lite), was);
    assert.equal(await tray(p, 'f18.jpg').getAttribute('aria-label'), 'Foto f18.jpg');
  }, { issue: 4 });
});

T('9: il testo ha solo 9, 11 e 30 pt e due caratteri; si scrive sulla pagina, con a capo ed emoji', () => withPage(async (p) => {
  await clear(5);
  await openSpread(p, 5);
  await p.click('[data-act=add-text]');
  await p.waitForSelector('[data-field=body]');
  assert.deepEqual(await p.locator('[data-size]').evaluateAll((l) => l.map((e) => +e.dataset.size)), [9, 11, 30]);
  assert.deepEqual(await p.locator('[data-font]').evaluateAll((l) => l.map((e) => e.dataset.font)), ['serif', 'sans']);
  assert.equal(await p.locator('#insp input[type=range], #insp input[data-field=size]').count(), 0);
  assert.equal(await p.locator('.selbox i').count(), 2); // a text has only its two sides
  await p.click('[data-size="30"]');
  assert.equal(await p.locator('#objects .obj.text').evaluate((e) => getComputedStyle(e).fontSize), '40px'); // 30 pt
  assert.ok(await p.locator('#objects .obj.text.s30').count());
  await p.click('[data-font=sans]'); await saved(p);
  let o = (await onSpread(5))[0];
  assert.deepEqual([o.size, o.font], [30, 'sans']);
  // a size that is not on the list is refused by the server as well
  const bad = await api('POST', '/api/numero/1/gesto', { ops: [{ op: 'put', obj: { id: o.id, size: 10 } }] });
  assert.equal(bad.status, 400);
  // written on the page: the gesture counts when leaving the text
  const before = p.gestures;
  await p.locator('#objects .obj.text').dblclick();
  assert.equal(await p.locator('#objects .obj.text[contenteditable=true]').count(), 1);
  assert.equal(await p.locator('.selbox').count(), 0);
  await p.keyboard.type('Ciao àèì 😀 tutti');
  await p.keyboard.press('Enter');
  await p.keyboard.type('Seconda riga');
  assert.equal(p.gestures, before); await p.waitForTimeout(200); assert.equal(p.gestures, before);
  await p.mouse.click(...(await (async () => { const b = await p.locator('#desk').boundingBox(); return [b.x + 8, b.y + 300]; })()));
  await saved(p);
  assert.equal(p.gestures, before + 1);
  o = (await onSpread(5))[0];
  assert.equal(o.body, 'Ciao àèì 😀 tutti\nSeconda riga');
  assert.equal(await p.locator('#objects .obj.text').innerText(), o.body);
  // the textarea of the inspector is the same text
  await p.locator('#objects .obj.text').click();
  await p.locator('[data-field=body]').fill('Da qui\ne basta');
  await p.locator('[data-field=body]').blur(); await saved(p);
  assert.equal((await onSpread(5))[0].body, 'Da qui\ne basta');
  await clear(5);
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
  assert.equal(await a.locator('[data-spread="2"] .ic:not(.w)').count(), 1);
  await withPage(async (b) => {
    assert.equal(await b.locator('[data-spread="2"] .ic:not(.w)').count(), 1, 'the other person sees the padlock');
    assert.match(await b.locator('[data-spread="2"]').getAttribute('aria-label'), /finita/);
    await openSpread(b, 2);
    assert.equal(await b.locator('[data-act=finish]').getAttribute('aria-pressed'), 'true');
    await b.click('[data-act=finish]'); await saved(b);
    assert.equal(await b.locator('[data-spread="2"] .ic:not(.w)').count(), 0);
  });
  await a.reload(); await a.waitForSelector('#strip .mini');
  assert.equal(await a.locator('[data-spread="2"] .ic:not(.w)').count(), 0);
  assert.equal((await state()).spreads[2].finished, false);
}));

T('15: le guide di stampa sono accese all\'apertura e l\'interruttore le spegne (il PDF lo controlla il test Go)', () => withPage(async (p) => {
  assert.equal(await p.locator('[data-act=guides]').getAttribute('aria-checked'), 'true');
  assert.deepEqual(await p.locator('#ov .gd-l').allInnerTexts(), ['Abbondanza 3 mm', 'Piega', 'Margine sicuro']);
  assert.equal(await p.locator('#ov .gd').count(), 7);
  await p.click('[data-act=guides]');
  assert.equal(await p.locator('#ov .gd').count(), 0);
  assert.equal(await p.locator('[data-act=guides]').getAttribute('aria-checked'), 'false');
  assert.equal(await p.locator('#sheet .gd, #objects .gd').count(), 0); // they live in the overlay only
  await p.click('[data-act=guides]');
  assert.equal(await p.locator('#ov .gd').count(), 7);
  await p.reload(); await p.waitForSelector('#strip .mini'); // and are on again at the next opening
  assert.equal(await p.locator('[data-act=guides]').getAttribute('aria-checked'), 'true');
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
  assert.match(await p.locator('#hint').innerText(), /Lasciala sopra la pagina/);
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
  assert.match(await p.locator('#hint').innerText(), /Spostale insieme/);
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
  assert.match(await p.locator('#hint').innerText(), /dentro la cornice/);
  await p.mouse.move(cx, cy); await p.mouse.down(); await p.mouse.move(cx + 30, cy + 10, { steps: 5 }); await p.mouse.up(); await saved(p);
  const o = (await onSpread(5))[0];
  assert.deepEqual([o.x, o.y, o.w, o.h], [30, 20, 60, 60]);
  assert.ok(o.fx < 0.5, `fx ${o.fx}: dragging right shows more of the left side`);
  assert.equal(o.fy, 0.5); // the photo has no room to move up or down in this frame
  await p.mouse.click(cx + 200, cy + 150); // a click outside ends it
  assert.equal(await p.locator('#objects .obj.pan').count(), 0);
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
  assert.match(await p.locator('#hint.toast').innerText(), /^Foto tolta dalla pagina\.\s*Annulla$/);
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
  await p.waitForFunction(() => /L'ha cambiata Anna\./.test(document.getElementById('hint').innerText));
  assert.equal(await p.locator('#hint.toast').count(), 1);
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
  await p.waitForFunction(() => /Non sono riuscito a salvare/.test(document.getElementById('hint').innerText));
  assert.equal(await p.locator('#hint').innerText(), 'Non sono riuscito a salvare l\'ultimo gesto: ho ricaricato la pagina dal server.');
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
  assert.equal(await p.locator('[data-spread="5"] .ic.w').count(), 1);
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
  assert.equal(labels[6], '12-13, centrale'); assert.equal(labels[11], '22-23, colophon');
  const wide = await p.evaluate(() => ({ doc: document.documentElement.scrollWidth, win: innerWidth,
    ttl: (({ scrollWidth, clientWidth }) => [scrollWidth, clientWidth])(document.querySelector('#bar .ttl')),
    title: document.querySelector('#bar .ttl').title.length, exp: document.querySelector('#bar .grp.end .btn').getBoundingClientRect().right,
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
  assert.equal(await p.locator('#hint').innerText(), 'Prima metti qualche foto sul tavolo.');
  assert.match(await p.locator('#insp .note').first().innerText(), /Questa doppia è vuota\. Prima metti qualche foto sul tavolo/);
  assert.equal(await p.locator('#insp .sema:visible').count(), 0);
  assert.equal(await p.locator('.tpl:disabled').count(), 4);
  assert.equal(await p.locator('[data-act=undo]').isDisabled(), true);
  assert.match(await p.locator('#tray').innerText(), /Il tavolo è vuoto/);
  assert.equal(await p.locator('#tray-title').innerText(), 'Sul tavolo, 0 foto');
  await p.keyboard.press('Control+z');
  assert.match(await p.locator('#hint').innerText(), /Non c'è niente da annullare/);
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
    assert.match(await p.locator('#hint').innerText(), /^Tolte dalla pagina\.\s*Annulla$/);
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

T('la finestra sotto 1100 × 650 mostra l\'avviso e non lascia fare gesti', () => withPage(async (p) => {
  assert.equal(await p.locator('#small').isVisible(), true);
  assert.equal(await p.locator('#small h2').innerText(), 'Serve una finestra più grande');
  assert.match(await p.locator('#small p').innerText(), /1100 × 650/);
  const [cx, cy] = await center(p, '#objects .obj');
  await p.mouse.click(cx, cy, { force: true }).catch(() => { });
  assert.equal(await p.locator('.selbox').count(), 0);
  await p.setViewportSize({ width: 1280, height: 800 });
  assert.equal(await p.locator('#small').isVisible(), false);
}, { w: 1000, h: 600 }));

T('numero che non c\'è: «Numero non trovato»', async () => {
  const ctx = await browser.newContext({ viewport: { width: 1280, height: 800 } }), p = await ctx.newPage();
  const r = await p.goto(`${BASE}/numero/999/scrivania`);
  if (r.status() === 200) {
    await p.waitForSelector('#small.show');
    assert.equal(await p.locator('#small h2').innerText(), 'Numero non trovato');
  } else assert.equal(r.status(), 404);
  assert.equal((await api('GET', '/api/numero/999')).status, 404);
  await ctx.close();
});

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

