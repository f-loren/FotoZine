// node --test test/  : the pure arithmetic of the desk (web/deskmath.js).
import test from 'node:test';
import assert from 'node:assert/strict';
import { createRequire } from 'node:module';
const D = createRequire(import.meta.url)('../web/deskmath.js');
const near = (a, b, e = 1e-6) => assert.ok(Math.abs(a - b) <= e, `${a} is not ${b}`);

test('ppi: criterion 5', () => {
  const photo = (pw, ph, w) => ({ pw, ph, w, h: (w * ph) / pw });
  assert.equal(D.ppi(photo(1200, 800, 148)), 206);
  assert.equal(D.ppi(photo(1200, 800, 100)), 305);
  assert.equal(D.ppi(photo(600, 400, 148)), 103);
  // a frame with other proportions: the photo is cropped, the smaller of the two ratios decides
  assert.equal(D.ppi({ pw: 3000, ph: 2000, w: 60, h: 60 }), Math.round(25.4 / 0.03));
  assert.equal(D.ppi({ pw: 2000, ph: 3000, w: 128, h: 160 }), Math.round(25.4 / Math.max(128 / 2000, 160 / 3000)));
});

test('the traffic light thresholds', () => {
  for (const [p, l] of [[240, 'ok'], [239, 'lim'], [150, 'lim'], [149, 'no'], [330, 'ok'], [103, 'no']]) assert.equal(D.level(p), l, String(p));
});

test('snap: 6 screen pixels, whatever the scale', () => {
  const ls = D.snapLines([]);
  // criterion 7: the left edge 4 px from the safe margin of the right page (x = 158 mm) snaps to it
  for (const k of [1, 2.18, 4]) {
    const near4 = 158 + 4 / k, far8 = 158 + 8 / k;
    const s = D.snapBox({ x: near4, y: 30, w: 40, h: 100 }, ls, k);
    near(near4 + s.dx, 158);
    assert.deepEqual(s.hits.find((h) => h.axis === 'x'), { axis: 'x', v: 158, key: 'margin' });
    assert.equal(D.snapBox({ x: far8, y: 30, w: 40, h: 100 }, ls, k).dx, 0, `8 px away at k=${k}`);
  }
  // the right edge catches the margin too, the centre the centre of the page
  const s = D.snapBox({ x: 12.5, y: 20, w: 125, h: 50 }, ls, 2);
  near(s.dx, 0.5);
  assert.equal(D.snapBox({ x: 74 - 20 + 0.5, y: 20, w: 40, h: 50 }, ls, 2).hits[0].key, 'center');
  assert.equal(D.snapBox({ x: 148 - 0.5, y: 20, w: 40, h: 50 }, ls, 2).hits[0].key, 'fold');
});

test('snap: other objects, edges and centres', () => {
  const ls = D.snapLines([{ x: 30, y: 40, w: 50, h: 20 }]);
  const s = D.snapBox({ x: 55 - 10 + 1, y: 41, w: 20, h: 10 }, ls, 3); // centre x near 55 (the other's centre), top near 40
  assert.deepEqual(s.hits.map((h) => [h.axis, h.v, h.key]), [['x', 55, 'align'], ['y', 40, 'align']]);
  near(s.dx, -1); near(s.dy, -1);
  assert.equal(D.snapAxis([100], ls.xs, 3), null);
});

test('snap picks the closest line, page lines win a tie', () => {
  const ls = { xs: [[10, 'margin'], [10, 'align'], [11, 'align']], ys: [] };
  assert.equal(D.snapAxis([10.2], ls.xs, 4).key, 'margin');
  assert.equal(D.snapAxis([10.9], ls.xs, 4).v, 11);
});

test('resize: sides change the proportions, corners keep them', () => {
  const o = { x: 20, y: 20, w: 60, h: 60 }, ls = { xs: [], ys: [] };
  let r = D.resizeBox(o, 'e', { x: 100, y: 999 }, ls, 2, 'photo');
  assert.deepEqual(r.box, { x: 20, y: 20, w: 80, h: 60 });
  r = D.resizeBox(o, 'w', { x: 10, y: 0 }, ls, 2, 'photo');
  assert.deepEqual(r.box, { x: 10, y: 20, w: 70, h: 60 });
  r = D.resizeBox({ x: 20, y: 20, w: 90, h: 60 }, 'se', { x: 20 + 135, y: 20 + 61 }, ls, 2, 'photo'); // x asks for 1.5x, y for 1.02x
  near(r.box.w, 135); near(r.box.h, 90);
  r = D.resizeBox({ x: 20, y: 20, w: 90, h: 60 }, 'nw', { x: 20 + 60, y: 20 + 40 }, ls, 2, 'photo'); // shrinking from the top left keeps the corner at (110, 80)
  near(r.box.x + r.box.w, 110); near(r.box.y + r.box.h, 80); near(r.box.w / r.box.h, 1.5);
  r = D.resizeBox(o, 's', { x: 0, y: 120 }, ls, 2, 'photo');
  assert.deepEqual(r.box, { x: 20, y: 20, w: 60, h: 100 });
  // text: only the sides, the height stays what the text says
  r = D.resizeBox({ x: 20, y: 20, w: 60, h: 12 }, 'e', { x: 100, y: 500 }, ls, 2, 'text');
  assert.deepEqual(r.box, { x: 20, y: 20, w: 80, h: 12 });
  // never inside out, never huge
  assert.equal(D.resizeBox(o, 'e', { x: 0, y: 0 }, ls, 2, 'photo').box.w, D.MIN);
  assert.ok(D.resizeBox(o, 'e', { x: 9999, y: 0 }, ls, 2, 'photo').box.w <= D.MAX);
});

test('resize snaps the edge being pulled, and says which line', () => {
  const ls = D.snapLines([{ x: 0, y: 20, w: 10, h: 100 }]); // bottom edge at 120
  const r = D.resizeBox({ x: 20, y: 20, w: 60, h: 60 }, 's', { x: 0, y: 120 - 1.5 }, ls, 2, 'photo');
  near(r.box.h, 100);
  assert.deepEqual(r.hits, [{ axis: 'y', v: 120, key: 'align' }]);
});

test('bleed and whole', () => {
  assert.deepEqual(D.bleedBox({ x: 158, y: 30, w: 128, h: 85 }), { x: 148, y: -3, w: 151, h: 216 });
  assert.deepEqual(D.bleedBox({ x: 10, y: 30, w: 100, h: 85 }), { x: -3, y: -3, w: 151, h: 216 });
  const w = D.wholeBox({ x: 10, y: 10, w: 100, h: 20, pw: 3000, ph: 2000 });
  near(w.h, 66.6666667); assert.equal(w.w, 100);
  const tall = D.wholeBox({ x: 10, y: 10, w: 200, h: 20, pw: 1000, ph: 3000 }); // would be 600 mm high
  near(tall.h, 216); near(tall.w / tall.h, 1 / 3);
});

test('pan moves the photo inside its frame and never past its edges', () => {
  const o = { w: 60, h: 60, pw: 3000, ph: 2000, fx: 0.5, fy: 0.5 }; // the photo is 90 x 60 mm: 15 mm of slack on each side
  let p = D.panPhoto(o, 10, 5);
  near(p.fx, (30 - (-15 + 10)) / 90); // dragging right shows more of the left: the centre moves left? no: offset grows
  near(p.fy, 0.5); // no slack in y
  p = D.panPhoto(o, 1000, 0);
  near(p.fx, 30 / 90); // offset stopped at 0
  p = D.panPhoto(o, -1000, 0);
  near(p.fx, 60 / 90);
  p = D.panPhoto(o, -5, 0); // 5 mm to the left from the middle: the picture's offset goes -15 -> -20
  near(p.fx, 50 / 90);
  // starting from a centre that was past the edge (the frame clamps it to offset 0), the first move starts from the clamped value
  p = D.panPhoto({ ...o, fx: 0 }, -5, 0);
  near(p.fx, 35 / 90);
});

test('clampMove keeps the centre on the sheet', () => {
  assert.deepEqual(D.clampMove({ x: 10, y: 10, w: 100, h: 100 }, 5, 5), { dx: 5, dy: 5 });
  const c = D.clampMove({ x: 10, y: 10, w: 100, h: 100 }, 1000, 1000);
  assert.equal(10 + c.dx + 50, 296); assert.equal(10 + c.dy + 50, 210);
});

test('the stage is the largest 296:210 rectangle that fits', () => {
  let f = D.fitStage(1000, 1000);
  near(f.sw, 1000); near(f.sh, 1000 * 210 / 296);
  f = D.fitStage(1000, 300);
  near(f.sh, 300); near(f.sw, 300 * 296 / 210);
  near(D.fitStage(645.5, 460).s, 645.5 / (296 * 96 / 25.4), 1e-9);
  assert.equal(D.fitStage(0, 0).sw, 0);
});

test('millimetres in the inspector', () => {
  assert.equal(D.fmt(158), '158,0'); assert.equal(D.fmt(-0.04), '0,0'); assert.equal(D.fmt(20.25), '20,3'); assert.equal(D.fmt(98.66666), '98,7');
  assert.equal(D.parse('158,5'), 158.5); assert.equal(D.parse(' 12.25 '), 12.25); assert.equal(D.parse('-3'), -3);
  for (const bad of ['', 'abc', '1,2,3', '12 mm', '1e3', '--1']) assert.ok(Number.isNaN(D.parse(bad)), bad);
  assert.equal(D.checkBox({ x: 10, y: 10, w: 100, h: 100 }), null);
  assert.equal(D.checkBox({ x: 10, y: 10, w: 2, h: 100 }), 'size');
  assert.equal(D.checkBox({ x: 10, y: 10, w: 500, h: 100 }), 'size');
  assert.equal(D.checkBox({ x: 300, y: 10, w: 100, h: 100 }), 'out');
  assert.equal(D.checkBox({ x: -200, y: 10, w: 100, h: 100 }), 'out');
  assert.equal(D.checkBox({ x: NaN, y: 10, w: 100, h: 100 }), 'num');
  // a text is as tall as its words, up to 2000 mm; its width is bounded like a photo's
  assert.equal(D.checkBox({ x: 10, y: 10, w: 100, h: 1500 }, 'text'), null);
  assert.equal(D.checkBox({ x: 10, y: 10, w: 100, h: 2001 }, 'text'), 'size');
  assert.equal(D.checkBox({ x: 10, y: 10, w: 100, h: 1500 }, 'photo'), 'size');
  assert.equal(D.checkBox({ x: 10, y: 10, w: 401, h: 10 }, 'text'), 'size');
});

test('labels of the spreads', () => {
  assert.deepEqual(D.label(0, 16), { cover: true });
  assert.deepEqual(D.label(4, 16), { a: 8, b: 9, centre: true, colophon: false });
  assert.deepEqual(D.label(7, 16), { a: 14, b: 15, centre: false, colophon: true });
  assert.equal(D.label(2, 16).centre, false);
  assert.equal(D.label(6, 24).centre, true); assert.equal(D.label(11, 24).colophon, true);
});

const obj = (id, v, x) => ({ id, spread: 2, kind: 'photo', x, y: 10, w: 50, h: 50, z: id, version: v, by: 'Tu', auto: false, file: 'a.jpg', fx: 0.5, fy: 0.5, pw: 10, ph: 10, missing: false });

test('inverse: create, remove and edit are undone by remove, restore and write-back', () => {
  const ops = D.inverse([{ before: null, after: obj(5, 1, 10) }, { before: obj(6, 3, 10), after: null }, { before: obj(7, 2, 10), after: obj(7, 3, 40) }]);
  assert.deepEqual(ops[0], { op: 'del', id: 5, ifVersion: 1 });
  assert.equal(ops[1].op, 'put'); assert.equal(ops[1].restore, true); assert.equal(ops[1].obj.id, 6); assert.equal(ops[1].obj.version, 3);
  assert.deepEqual(ops[2], { op: 'put', ifVersion: 3, obj: { id: 7, x: 10 } }); // only what changed: another person's photo swap stays
  const text = { id: 8, kind: 'text', x: 1, y: 2, w: 3, h: 4, z: 0, body: 'a', font: 'serif', size: 11, color: 'black' };
  assert.deepEqual(D.inverse([{ before: text, after: { ...text, version: 2, body: 'b' } }])[0].obj, { id: 8, body: 'a' });
});

test('inverse: a new object that took the id of a removed one is removed before the old one comes back', () => {
  const ops = D.inverse([{ before: obj(30, 1, 0), after: null }, { before: null, after: obj(30, 1, 5) }]);
  assert.deepEqual(ops.map((o) => o.op + (o.restore ? ':restore' : '')), ['del', 'put:restore']);
  assert.equal(ops[0].id, 30);
});

test('patchVersions: after an undo the older gestures expect the new version', () => {
  const stack = [{ changes: [{ before: obj(7, 1, 0), after: obj(7, 2, 10) }, { before: null, after: obj(9, 1, 0) }] }];
  D.patchVersions(stack, [{ before: obj(7, 4, 99), after: obj(7, 5, 10) }, { before: obj(6, 1, 1), after: null }]);
  assert.equal(stack[0].changes[0].after.version, 5);
  assert.equal(stack[0].changes[1].after.version, 1);
});

test('bbox, touches, initials', () => {
  assert.deepEqual(D.bbox([{ x: 10, y: 20, w: 5, h: 5 }, { x: 30, y: 10, w: 10, h: 10 }]), { x: 10, y: 10, w: 30, h: 15 });
  assert.ok(D.touches({ x: 0, y: 0, w: 10, h: 10 }, { x: 9, y: 9, w: 5, h: 5 }));
  assert.ok(!D.touches({ x: 0, y: 0, w: 10, h: 10 }, { x: 10, y: 0, w: 5, h: 5 }));
  assert.equal(D.initials('Tu'), 'Tu'); assert.equal(D.initials('Anna'), 'A'); assert.equal(D.initials('Anna Rossi'), 'AR');
});

test('colophon: the free line is swapped at the end of the text, and it is all that a gesture sends', () => {
  assert.equal(D.withFree('Foto di Anna.', '', 'Grazie'), 'Foto di Anna.\nGrazie');
  assert.equal(D.withFree('Foto di Anna.\nGrazie', 'Grazie', 'A casa'), 'Foto di Anna.\nA casa');
  assert.equal(D.withFree('Foto di Anna.\nA casa', 'A casa', ''), 'Foto di Anna.');
  assert.equal(D.withFree('A casa', 'A casa', 'B'), 'B');
  assert.deepEqual(D.fields({ id: 1, kind: 'colophon', x: 1, y: 2, w: 3, h: 4, body: 'Foto', free: 'x', font: 'serif' }), { id: 1, x: 1, y: 2, w: 3, h: 4, free: 'x' });
});

test('porta sopra and porta sotto: the chosen ones pass all the others, keeping their order', () => {
  const all = [{ id: 1, z: 0 }, { id: 2, z: 1 }, { id: 3, z: 2 }];
  assert.deepEqual(D.restack(all, [1], true), [{ id: 1, z: 3 }]);
  assert.deepEqual(D.restack(all, [3], false), [{ id: 3, z: -1 }]);
  assert.deepEqual(D.restack(all, [1, 2], true), [{ id: 1, z: 3 }, { id: 2, z: 4 }]);
  assert.deepEqual(D.restack(all, [2, 3], false), [{ id: 2, z: -2 }, { id: 3, z: -1 }]);
  assert.equal(D.restack(all, [3], true), null); // already on top
  assert.equal(D.restack(all, [1], false), null);
  assert.equal(D.restack(all, [1, 2, 3], true), null); // nothing to pass
  assert.equal(D.restack(all, [], true), null);
});

test('paste: in the same place on another spread, 5 mm further for each copy already there', () => {
  const o = { x: 20, y: 30, w: 40, h: 50 };
  assert.deepEqual(D.pasteShift([o], []), { dx: 0, dy: 0 });
  assert.deepEqual(D.pasteShift([o], [o]), { dx: 5, dy: 5 });
  assert.deepEqual(D.pasteShift([o], [o, { x: 25, y: 35, w: 40, h: 50 }]), { dx: 10, dy: 10 });
  const edge = { x: 270, y: 180, w: 40, h: 50 }, s = D.pasteShift([edge], [edge]); // the centre stays on the sheet
  assert.ok(edge.x + s.dx + 20 <= D.SPREAD_W && edge.y + s.dy + 25 <= D.PAGE_H);
  // at the bottom edge the sheet stops the copies from going on: the next ones still do not pile up
  const low = { x: 50, y: 185, w: 40, h: 30 }, there = [low];
  for (let i = 0; i < 8; i++) {
    const m = D.pasteShift([low], there), at = { ...low, x: low.x + m.dx, y: low.y + m.dy };
    assert.ok(there.every((o) => Math.abs(o.x - at.x) >= 0.5 || Math.abs(o.y - at.y) >= 0.5), `copy ${i} lands on another`);
    there.push(at);
  }
});
