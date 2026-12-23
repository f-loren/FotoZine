// «Scegli le foto» in a real browser: the magnifier and the space bar open a photo in grande; from there it goes on the tray.
// Run by `go test -run TestChooseBrowser .`; without FOTOZINE_PAGE it is skipped.
import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';

const PAGE = process.env.FOTOZINE_PAGE;

test('la foto in grande: lente, barra spaziatrice, frecce, tavolo', { skip: !PAGE && 'FOTOZINE_PAGE is not set' }, async () => {
  const { chromium } = createRequire(import.meta.url)('playwright');
  const browser = await chromium.launch({ executablePath: process.env.FOTOZINE_CHROME || undefined });
  try {
    const ctx = await browser.newContext({ locale: 'it-IT' });
    await ctx.addCookies(process.env.FOTOZINE_COOKIE.split('; ').map((c) => ({ name: c.slice(0, c.indexOf('=')), value: c.slice(c.indexOf('=') + 1), domain: new URL(PAGE).hostname, path: '/' })));
    const p = await ctx.newPage(), errs = [];
    p.on('pageerror', (e) => errs.push(e.message));
    p.on('console', (m) => m.type() === 'error' && !m.location().url.endsWith('/favicon.ico') && errs.push(m.text() + ' ' + m.location().url));
    await p.goto(PAGE);
    const tiles = p.locator('.tw'), n = await tiles.count(), big = p.locator('#grande'), take = p.locator('#grande-scegli');
    assert.ok(n >= 2, 'the album has photos');
    const onTray = () => p.locator('#tavolo').getAttribute('data-n').then(() => p.locator('.tw.on').count());
    const open = () => big.evaluate((d) => d.open);

    // the magnifier: the photo opens and nothing goes on the tray by itself
    await p.locator('.lens').first().click();
    assert.equal(await open(), true);
    assert.equal(await onTray(), 0);
    assert.equal(await p.locator('#grande-n').innerText(), `1 di ${n}`);
    assert.match(await p.locator('#grande-img').getAttribute('src'), /n=2000/);
    await p.waitForFunction(() => document.querySelector('#grande-img').naturalWidth > 0);
    // arrows pass to the next and stop at the first
    await p.keyboard.press('ArrowRight');
    assert.equal(await p.locator('#grande-n').innerText(), `2 di ${n}`);
    await p.keyboard.press('ArrowLeft');
    await p.keyboard.press('ArrowLeft');
    assert.equal(await p.locator('#grande-n').innerText(), `1 di ${n}`);
    // its button puts it on the tray and takes it off
    await take.click();
    await p.waitForFunction(() => document.querySelectorAll('.tw.on').length === 1);
    await p.waitForFunction(() => document.querySelector('#grande-scegli').textContent === 'Togli dal tavolo');
    assert.match(await p.locator('#grande-cap').innerText(), /sul tavolo/);
    await take.click();
    await p.waitForFunction(() => document.querySelectorAll('.tw.on').length === 0);
    // the space bar closes it, without pressing the button
    await p.keyboard.press(' ');
    assert.equal(await open(), false);
    assert.equal(await onTray(), 0);
    // and opens the photo under the pointer, or reached with Tab, without taking it
    await tiles.nth(1).hover();
    await p.keyboard.press(' ');
    assert.equal(await open(), true);
    assert.equal(await p.locator('#grande-n').innerText(), `2 di ${n}`);
    await p.keyboard.press('Escape');
    assert.equal(await open(), false);
    await p.mouse.move(0, 0);
    await p.locator('.tw .th').first().focus();
    await p.keyboard.press(' ');
    assert.equal(await open(), true);
    await p.keyboard.press('Escape');
    assert.equal(await onTray(), 0);
    // on a button reached with Tab the space bar presses it, it does not close the window
    await p.locator('.lens').first().click();
    await p.keyboard.press('Tab');
    while (!(await p.evaluate(() => document.activeElement.matches('#grande .next')))) await p.keyboard.press('Tab');
    await p.keyboard.press(' ');
    assert.equal(await open(), true);
    assert.equal(await p.locator('#grande-n').innerText(), `2 di ${n}`);
    await p.keyboard.press('Escape');
    // Enter and the click still take it, as before
    await p.locator('.tw .th').first().press('Enter');
    await p.waitForFunction(() => document.querySelectorAll('.tw.on').length === 1);
    await p.locator('.tw .th').first().click();
    await p.waitForFunction(() => document.querySelectorAll('.tw.on').length === 0);
    assert.deepEqual(errs, []);
  } finally {
    await browser.close();
  }
});
