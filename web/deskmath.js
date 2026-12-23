// The desk's arithmetic, with no DOM so that `node --test test/` can check it.
// Millimetres from the top-left corner of the spread (296 x 210, fold at 148, bleed 3, safe margin 10),
// except where a name says "px". Loaded as a plain script (DeskMath) and as a CommonJS module.
(function (root) {
  const SPREAD_W = 296, PAGE_W = 148, PAGE_H = 210, BLEED = 3, SAFE = 10, MM_PX = 96 / 25.4;
  const SNAP_PX = 6, MIN = 5, MAX = 400, MAX_TEXT_H = 2000; // a text is as tall as its words: the server allows 2000 mm
  const MIN_PT = 7, MAX_PT = 120; // the sizes of a text in points; the server has the same two numbers (decision 45)
  const clamp = (v, lo, hi) => Math.min(hi, Math.max(lo, v));

  // Print resolution of a photo frame: the photo is enlarged until it covers the frame.
  const ppi = (o) => Math.round(25.4 / Math.max(o.w / o.pw, o.h / o.ph));
  const level = (p) => (p >= 240 ? 'ok' : p >= 150 ? 'lim' : 'no');

  // Snap lines: [position, key]; the key names the message. Page lines come first, so they win a tie.
  function snapLines(others) {
    const xs = [[0, 'edge'], [SAFE, 'margin'], [PAGE_W / 2, 'center'], [PAGE_W - SAFE, 'margin'], [PAGE_W, 'fold'],
      [PAGE_W + SAFE, 'margin'], [1.5 * PAGE_W, 'center'], [SPREAD_W - SAFE, 'margin'], [SPREAD_W, 'edge']];
    const ys = [[0, 'edge'], [SAFE, 'margin'], [PAGE_H / 2, 'center'], [PAGE_H - SAFE, 'margin'], [PAGE_H, 'edge']];
    for (const o of others) {
      xs.push([o.x, 'align'], [o.x + o.w / 2, 'align'], [o.x + o.w, 'align']);
      ys.push([o.y, 'align'], [o.y + o.h / 2, 'align'], [o.y + o.h, 'align']);
    }
    return { xs, ys };
  }

  // The closest line within 6 screen pixels (k = px per mm) of any candidate: {d, v, key} or null.
  function snapAxis(cands, lines, k) {
    let best = null;
    for (const c of cands) for (const [v, key] of lines) {
      const d = v - c;
      if (Math.abs(d) <= SNAP_PX / k && (!best || Math.abs(d) < Math.abs(best.d))) best = { d, v, key };
    }
    return best;
  }

  // Edges and centre of a box against the lines: how far to move, and which lines caught it.
  function snapBox(b, lines, k) {
    const sx = snapAxis([b.x, b.x + b.w / 2, b.x + b.w], lines.xs, k);
    const sy = snapAxis([b.y, b.y + b.h / 2, b.y + b.h], lines.ys, k);
    return { dx: sx ? sx.d : 0, dy: sy ? sy.d : 0,
      hits: [sx && { axis: 'x', v: sx.v, key: sx.key }, sy && { axis: 'y', v: sy.v, key: sy.key }].filter(Boolean) };
  }

  // Keep the centre of the box on the spread, so the object always touches it (the server asks for that).
  function clampMove(b, dx, dy) {
    return { dx: clamp(b.x + dx + b.w / 2, 0, SPREAD_W) - b.x - b.w / 2, dy: clamp(b.y + dy + b.h / 2, 0, PAGE_H) - b.y - b.h / 2 };
  }

  // Resize from a handle ('nw'...'e') with the pointer p (mm). Corners of a photo keep the frame's
  // proportions, sides change them; text only has w and e (its height follows the text).
  function resizeBox(o, handle, p, lines, k, kind) {
    const L = handle.includes('w'), R = handle.includes('e'), T = handle.includes('n'), B = handle.includes('s');
    const photo = kind === 'photo';
    p = { x: clamp(p.x, -BLEED, SPREAD_W + BLEED), y: clamp(p.y, -BLEED, PAGE_H + BLEED) };
    const sx = L || R ? snapAxis([p.x], lines.xs, k) : null;
    const sy = photo && (T || B) ? snapAxis([p.y], lines.ys, k) : null;
    const px = p.x + (sx ? sx.d : 0), py = p.y + (sy ? sy.d : 0);
    let x0 = o.x, x1 = o.x + o.w, y0 = o.y, y1 = o.y + o.h, hits = [];
    if (L) x0 = Math.min(px, x1 - MIN);
    if (R) x1 = Math.max(px, x0 + MIN);
    if (photo && T) y0 = Math.min(py, y1 - MIN);
    if (photo && B) y1 = Math.max(py, y0 + MIN);
    if (photo && (L || R) && (T || B)) { // corner: the axis that changed more decides, the other follows
      const fw = (x1 - x0) / o.w, fh = (y1 - y0) / o.h, byX = Math.abs(fw - 1) >= Math.abs(fh - 1);
      const w = Math.min(MAX, byX ? x1 - x0 : (y1 - y0) * o.w / o.h), h = w * o.h / o.w;
      if (L) x0 = o.x + o.w - w; else x1 = o.x + w;
      if (T) y0 = o.y + o.h - h; else y1 = o.y + h;
      if (byX ? sx : sy) hits = [byX ? { axis: 'x', v: sx.v, key: sx.key } : { axis: 'y', v: sy.v, key: sy.key }];
    } else {
      if (sx && (L || R)) hits.push({ axis: 'x', v: sx.v, key: sx.key });
      if (sy && (T || B)) hits.push({ axis: 'y', v: sy.v, key: sy.key });
    }
    return { box: { x: x0, y: y0, w: Math.min(MAX, x1 - x0), h: photo ? Math.min(MAX, y1 - y0) : o.h }, hits };
  }

  // "Porta al vivo": the frame grows to the bleed of its own page.
  const bleedBox = (o) => ({ x: o.x + o.w / 2 >= PAGE_W ? PAGE_W : -BLEED, y: -BLEED, w: PAGE_W + BLEED, h: PAGE_H + 2 * BLEED });

  // "Rimetti la foto intera": the frame takes the photo's proportions, same width (smaller if it would not fit).
  function wholeBox(o) {
    let w = o.w, h = (o.w * o.ph) / o.pw;
    if (h > PAGE_H + 2 * BLEED) { h = PAGE_H + 2 * BLEED; w = (h * o.pw) / o.ph; }
    return { x: o.x, y: o.y, w, h };
  }

  // Double-click mode: drag the photo inside its frame by (dx, dy) mm; the result is the new centre point.
  function panPhoto(o, dx, dy) {
    const s = Math.max(o.w / o.pw, o.h / o.ph), W = o.pw * s, H = o.ph * s;
    const at = (frame, size, f, d) => {
      const lo = frame - size, cur = clamp(frame / 2 - f * size, lo, 0); // same clamp as coverPhoto in page.js
      return (frame / 2 - clamp(cur + d, lo, 0)) / size;
    };
    return { fx: at(o.w, W, o.fx, dx), fy: at(o.h, H, o.fy, dy) };
  }

  // The largest 296:210 rectangle inside w x h px, and its CSS scale (the sheet is 296 mm wide).
  function fitStage(w, h) {
    const sw = Math.max(0, Math.min(w, (h * SPREAD_W) / PAGE_H));
    return { sw, sh: (sw * PAGE_H) / SPREAD_W, s: sw / (SPREAD_W * MM_PX) };
  }

  const fmt = (v) => (Math.round(v * 10) / 10 + 0).toFixed(1).replace('.', ',');
  const parse = (s) => (/^\s*-?\d+([.,]\d+)?\s*$/.test(s) ? parseFloat(s.replace(',', '.')) : NaN);
  // null when a frame is fine, otherwise which rule it breaks.
  function checkBox(b, kind) {
    if (![b.x, b.y, b.w, b.h].every(Number.isFinite)) return 'num';
    if (b.w < MIN || b.w > MAX || b.h < MIN || b.h > (kind === 'text' ? MAX_TEXT_H : MAX)) return 'size';
    return b.x + b.w > -BLEED && b.x < SPREAD_W + BLEED && b.y + b.h > -BLEED && b.y < PAGE_H + BLEED ? null : 'out';
  }

  const label = (pos, pages) => (pos === 0 ? { cover: true } :
    { a: 2 * pos, b: 2 * pos + 1, centre: 2 * pos === pages / 2, colophon: pos === pages / 2 - 1 });

  const bbox = (l) => {
    const x = Math.min(...l.map((o) => o.x)), y = Math.min(...l.map((o) => o.y));
    return { x, y, w: Math.max(...l.map((o) => o.x + o.w)) - x, h: Math.max(...l.map((o) => o.y + o.h)) - y };
  };
  const touches = (r, o) => o.x < r.x + r.w && o.x + o.w > r.x && o.y < r.y + r.h && o.y + o.h > r.y;

  // The operations that put back what a gesture's server answer says it changed (all or nothing, see desk.js).
  // A change that created an object is undone by removing it, one that removed an object by restoring it,
  // one that edited an object by writing the old values back; the version guards against other people's edits.
  const fields = (o) => (o.kind === 'photo' ? { id: o.id, x: o.x, y: o.y, w: o.w, h: o.h, fx: o.fx, fy: o.fy, file: o.file }
    : o.kind === 'colophon' ? { id: o.id, x: o.x, y: o.y, w: o.w, h: o.h, free: o.free }
    : { id: o.id, x: o.x, y: o.y, w: o.w, h: o.h, body: o.body, font: o.font, size: o.size, color: o.color });
  // Only what the gesture changed goes back: what another person changed on the same object since stays.
  const changed = (before, after) => {
    const was = { ...fields(before), z: before.z }, now = { ...fields(after), z: after.z };
    return Object.fromEntries(Object.entries(was).filter(([k, v]) => k === 'id' || v !== now[k]));
  };
  // The colophon's text ends with its free line (colophon.go): the old one swapped for the new, to show it while it is written.
  const withFree = (body, old, line) => [old ? body.slice(0, -old.length).replace(/\n$/, '') : body, line].filter(Boolean).join('\n');
  // Removals first: a model removes an object and makes a new one, and the database may give the new one the
  // old id, so the new one must be gone before the old one comes back.
  const inverse = (changes) => changes.map(({ before, after }) =>
    !before ? { op: 'del', id: after.id, ifVersion: after.version }
      : !after ? { op: 'put', restore: true, obj: before }
        : { op: 'put', obj: changed(before, after), ifVersion: after.version })
    .sort((a, b) => (b.op === 'del') - (a.op === 'del'));

  // After a gesture is undone, older stack entries must expect the versions the undo produced.
  function patchVersions(stack, changes) {
    for (const { after } of changes) {
      if (!after) continue;
      for (const e of stack) for (const c of e.changes) if (c.after && c.after.id === after.id) c.after.version = after.version;
    }
  }

  // «Porta sopra» / «Porta sotto»: the new z of the chosen objects, above or below all the others, in their own order.
  // all = the objects of the spread from the bottom up. null when they are there already.
  function restack(all, ids, front) {
    const sel = all.filter((o) => ids.includes(o.id)), rest = all.filter((o) => !ids.includes(o.id));
    const order = front ? [...rest, ...sel] : [...sel, ...rest];
    if (!sel.length || order.every((o, i) => o === all[i])) return null;
    const edge = front ? Math.max(...rest.map((o) => o.z)) + 1 : Math.min(...rest.map((o) => o.z)) - sel.length;
    return sel.map((o, i) => ({ id: o.id, z: edge + i }));
  }

  // How far copies of `list` are moved from their originals so that none lands exactly on an object already there:
  // 0 on another spread, else 5 mm more each time, turning another way where the sheet ends.
  function pasteShift(list, there) {
    const box = bbox(list), free = ({ dx, dy }) => !list.some((o) => there.some((i) => Math.abs(i.x - o.x - dx) < 0.5 && Math.abs(i.y - o.y - dy) < 0.5));
    for (const [sx, sy] of [[1, 1], [-1, -1], [1, -1], [-1, 1]]) {
      for (let d = 0; d <= SPREAD_W; d += 5) {
        const m = clampMove(box, sx * d, sy * d);
        if (free(m)) return m;
      }
    }
    return { dx: 0, dy: 0 };
  }

  const initials = (name) => {
    const w = name.trim().split(/\s+/).filter(Boolean);
    return w.length > 1 ? (w[0][0] + w[1][0]).toUpperCase() : w[0] && w[0].length <= 2 ? w[0] : (w[0] || '?')[0].toUpperCase();
  };

  const M = { SPREAD_W, PAGE_W, PAGE_H, BLEED, SAFE, MM_PX, SNAP_PX, MIN, MAX, MAX_TEXT_H, MIN_PT, MAX_PT, clamp, ppi, level, snapLines, snapAxis, snapBox,
    clampMove, resizeBox, bleedBox, wholeBox, panPhoto, fitStage, fmt, parse, checkBox, label, bbox, touches, fields, withFree, inverse,
    patchVersions, restack, pasteShift, initials };
  if (typeof module !== 'undefined') module.exports = M; else root.DeskMath = M;
})(this);
