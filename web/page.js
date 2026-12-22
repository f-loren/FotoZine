// Draws FotoZine pages. Shared by the desk and the PDF export (decision 40):
// the same code lays out text and photos on screen and on paper.
// Units are mm; object positions start at the top-left corner of the spread,
// with the fold at PAGE_W.
const PAGE_W = 148, PAGE_H = 210;
const TITLE_PT = 20; // from this size a text is a title (decision 45)

// Where a photo sits inside its frame: it covers the frame at the smallest
// size that fills it, never stretched, with the chosen point (fx, fy, 0..1)
// as close to the frame centre as the edges allow.
function coverPhoto(o) {
  const s = Math.max(o.w / o.pw, o.h / o.ph);
  const W = o.pw * s, H = o.ph * s;
  const clamp = (v, lo) => Math.min(0, Math.max(lo, v));
  return { w: W, h: H, x: clamp(o.w / 2 - o.fx * W, o.w - W), y: clamp(o.h / 2 - o.fy * H, o.h - H) };
}

function mm(el, x, y, w, h) {
  Object.assign(el.style, { left: x + 'mm', top: y + 'mm', width: w + 'mm', height: h + 'mm' });
}

function drawObject(o) {
  const el = document.createElement('div');
  el.className = 'obj ' + o.kind;
  mm(el, o.x, o.y, o.w, o.h);
  if (o.kind === 'photo' && o.missing) {
    // The file left the album folder: a placeholder with its name stands in (SPEC, section 4).
    el.classList.add('missing');
    el.textContent = o.label;
  } else if (o.kind === 'photo') {
    const img = new Image();
    img.src = o.src;
    img.alt = '';
    const c = coverPhoto(o);
    mm(img, c.x, c.y, c.w, c.h);
    el.append(img);
  } else {
    el.classList.add(o.font);
    if (o.size >= TITLE_PT) el.classList.add('title'); // a title: weight 500 and the large-size letterforms
    if (o.color === 'white') el.classList.add('white');
    el.style.fontSize = o.size + 'pt';
    el.textContent = o.body;
  }
  return el;
}

// One page of a spread (side 0 = left, 1 = right), with `bleed` mm around
// the trim. Only objects that touch the page itself are drawn, so on the
// fold side the bleed stays white unless an object crosses the fold.
function drawPage(objects, side, bleed) {
  const clip = document.createElement('div');
  clip.className = 'page';
  mm(clip, 0, 0, PAGE_W + 2 * bleed, PAGE_H + 2 * bleed);
  const spread = document.createElement('div');
  spread.className = 'spread';
  mm(spread, bleed - side * PAGE_W, bleed, 2 * PAGE_W, PAGE_H);
  const x0 = side * PAGE_W, x1 = x0 + PAGE_W;
  for (const o of objects) {
    if (o.x < x1 && o.x + o.w > x0) spread.append(drawObject(o));
  }
  clip.append(spread);
  return clip;
}
