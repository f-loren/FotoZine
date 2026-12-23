// The desk: where the spreads of an issue are laid out, alone or together. The DOM is the one of test/desk-states.html.
// All state lives in S; every change, ours or somebody else's (live.js), goes through apply().
// Words are in i18n/<lang>.json (through i18n.js), arithmetic in deskmath.js, how an object looks in page.js (the PDF uses the same).
'use strict';
const D = DeskMath;
const LANG = fz.lang; // the server writes it in <html lang>
const MOD = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl'; // the key that adds to a choice
const UNDO = MOD === '⌘' ? '⌘Z' : 'Ctrl+Z';
const KEYS = (k) => (MOD === '⌘' ? '⌘' : 'Ctrl+') + k; // how a shortcut is written
const t = (key, ...args) => fz.t(key, args); // {0}, {1}… are the arguments
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const r2 = (v) => Math.round(v * 100) / 100;
const IC = { back: '<path d="M15 18l-6-6 6-6"/>', check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>', undo: '<path d="M9 14L4 9l5-5"/><path d="M4 9h10a6 6 0 0 1 0 12h-3"/>',
  redo: '<path d="M15 14l5-5-5-5"/><path d="M20 9H10a6 6 0 0 0 0 12h3"/>', dup: '<rect x="9" y="9" width="11" height="11" rx="2"/><path d="M15 5H7a2 2 0 0 0-2 2v8"/>',
  raise: '<path d="M12 3l8 4.5-8 4.5-8-4.5z" fill="currentColor"/><path d="M4 12l8 4.5 8-4.5M4 16.5l8 4.5 8-4.5"/>', lower: '<path d="M4 7.5L12 3l8 4.5M4 12l8 4.5 8-4.5"/><path d="M12 12l8 4.5-8 4.5-8-4.5z" fill="currentColor"/>',
  text: '<path d="M5 7V5h14v2M12 5v14M9 19h6"/>', arrow: '<path d="M5 12h14M13 6l6 6-6 6"/>', settings: '<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>',
  warn: '<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17h.01"/>', info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>', noimg: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 4l18 16"/>',
  minus: '<path d="M6 12h12"/>', plus: '<path d="M6 12h12M12 6v12"/>', guides: '<path d="M8 3v18M16 3v18M3 8h18M3 16h18" stroke-dasharray="2.5 2.5"/>', photos: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M3 16l5-5 5 5 3-3 5 5"/>',
  shutL: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M9 4v16M16 10l-2 2 2 2"/>', shutR: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M15 4v16M8 10l2 2-2 2"/>' };
const ic = (n) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${IC[n]}</svg>`;

const ID = +(location.pathname.match(/\/numero\/(\d+)/) || [])[1];
const KEY = 'fotozine.desk.' + ID;
const URL_G = `/api/numero/${ID}/gesto`;
const app = $('#app');
const S = { name: '', pages: 16, me: '', objs: new Map(), fin: [], tray: [], pos: 0, sel: [], guides: true, edit: null, pan: null,
  undo: [], redo: [], clip: [], swap: null, moved: false, toast: null, epoch: 0, pending: 0, q: Promise.resolve(), k: 1, inspKey: '', offline: false, loaded: false, hiding: false,
  z: 0, fit: 1, shut: {}, // the view: z = 0 the whole spread (then the scale is fit), otherwise the scale, 1 = as large as on paper; shut = the panels put away
  rev: 0, client: '', you: '', peers: [], ghost: new Map(), holding: 0, lost: 0, queued: 0, // live.js
  ahead: new Set() }; // {ids, keys} changed here and not saved yet: what arrives must not take them back
const EDIT = 'input,textarea,[contenteditable]:not([contenteditable=false])';
const small = () => $('#small').offsetParent !== null; // the window is too small: the desk is shut, for the keyboard too

// ---- small helpers ----
const src = (file, n) => `/anteprima?f=${encodeURIComponent(file).replace(/'/g, '%27')}&n=${n}`;
const cur = () => [...S.objs.values()].filter((o) => o.spread === S.pos).sort((a, b) => a.z - b.z || a.id - b.id);
const selObjs = () => S.sel.map((id) => S.objs.get(id)).filter((o) => o && o.spread === S.pos && !heldBy(o.id)); // a text somebody is writing is not mine to move
const isPhoto = (o) => o.kind === 'photo';
const isText = (o) => o.kind === 'text';
const isMissing = (o) => isPhoto(o) && (o.missing || !o.pw);
const deletable = (o) => isPhoto(o) || isText(o); // anything else (the colophon) is FotoZine's
const used = (file) => [...S.objs.values()].filter((o) => isPhoto(o) && o.file === file).length;
const trayOf = (file) => S.tray.find((f) => f.file === file);
const ppiOf = (o) => (isMissing(o) ? null : D.ppi(o));
const elOf = (id) => $(`#objects [data-id="${id}"]`);
const px = (o) => ({ left: o.x * S.k, top: o.y * S.k, width: o.w * S.k, height: o.h * S.k });
const css = (b) => `left:${b.left.toFixed(1)}px;top:${b.top.toFixed(1)}px;width:${b.width.toFixed(1)}px;height:${b.height.toFixed(1)}px`;
function spreadLabel(pos) {
  const l = D.label(pos, S.pages);
  return l.cover ? t('spread.cover') : t('strip.pages', l.a, l.b) + (l.centre ? t('strip.centre') : '') + (l.colophon ? t('strip.colophon') : '');
}
const needsFix = (pos) => [...S.objs.values()].some((o) => o.spread === pos && isPhoto(o) && (isMissing(o) || D.level(D.ppi(o)) !== 'ok'));

async function api(method, url, body, pages) { // pages: how many the issue had when the gesture was made
  const r = await fetch(url, { method, headers: body ? { 'Content-Type': 'application/json', 'X-Client': S.client, ...(pages && { 'X-Pages': pages }) } : {}, body: body && JSON.stringify(body), keepalive: S.hiding,
    signal: AbortSignal.timeout(30000) }); // a request that hangs would hold back every gesture after it
  const j = await r.json().catch(() => ({}));
  if (r.status === 401) location.assign('/accesso?torna=' + encodeURIComponent(location.pathname + location.search)); // the session ended: log in again
  if (!r.ok) throw Object.assign(new Error(j.message || r.status), { status: r.status, body: j });
  return j;
}

// ---- objects on the sheet ----
// gone = the file is not there; otherwise it is there but its preview does not come (said apart: the fix is not the same)
function missingEl(o, gone = true) {
  const el = document.createElement('div');
  el.className = 'obj photo missing';
  mm(el, o.x, o.y, o.w, o.h);
  el.innerHTML = `<b>${esc(t(gone ? 'obj.missing' : 'obj.noPreview'))}</b><small>${esc(o.file)}</small>`;
  return el;
}
const side = (o) => t(o.x + o.w / 2 < D.PAGE_W ? 'obj.left' : 'obj.right');
const objName = (o) => (isPhoto(o) ? (isMissing(o) ? t('obj.missingLabel', o.file, side(o)) : t('obj.photo', o.file, side(o), ppiOf(o)))
  : t('obj.text', Array.from(o.body ?? '').slice(0, 40).join('').replace(/\s+/g, ' '), side(o)));
// every object can be reached with Tab and chosen with Enter (a text then starts to be written)
function decorate(el, o) {
  el.dataset.id = o.id;
  if (isPhoto(o)) el.dataset.file = o.file;
  if (!deletable(o)) el.dataset.kind = o.kind;
  el.tabIndex = 0;
  el.setAttribute('role', 'button');
  el.setAttribute('aria-pressed', S.sel.includes(o.id));
  el.setAttribute('aria-label', objName(o));
}
// An unknown kind that has a body (the colophon) is drawn as text; it is never deletable.
function make(o) {
  let el;
  if (isMissing(o)) el = missingEl(o);
  else if (isPhoto(o)) {
    el = drawObject({ ...o, src: src(o.file, 2000) });
    const img = el.firstChild;
    img.onerror = () => { // it is there, so it is a hiccup of the server: one more try after a few seconds, then say so
      if (!img.dataset.again) { img.dataset.again = 1; setTimeout(() => el.isConnected && (img.src = src(o.file, 2000) + '&again=1'), 3000); return; }
      const m = missingEl(o, false);
      decorate(m, o);
      m._sig = el._sig;
      el.replaceWith(m);
    };
  } else el = drawObject({ ...o, kind: 'text', font: o.font || 'serif', size: o.size || 11, body: o.body ?? '' });
  decorate(el, o);
  el._sig = sig(o);
  return el;
}
// What decides how an object looks; a text's own height is not in it (the text decides that).
const sig = (o) => JSON.stringify(isPhoto(o) ? [o.file, o.x, o.y, o.w, o.h, o.fx, o.fy, o.pw, o.missing] : [o.kind, o.x, o.y, o.w, o.body, o.font, o.size, o.color]);
// The text sets its own height: measure it on screen (the page is the only one that knows how it wraps).
// shortcut: the measured height is kept locally and saved with the next change of the text, not on its own.
function fit(o, el) {
  el.style.height = 'auto';
  const h = el.getBoundingClientRect().height / S.k;
  if (h > 0) o.h = r2(h);
  el.style.height = o.h + 'mm';
}
function measureText(o) {
  const el = make({ ...o, id: 0 });
  el.style.visibility = 'hidden';
  $('#objects').append(el);
  fit(o, el);
  el.remove();
  return o.h;
}
function drawObjects() {
  const box = $('#objects'), list = cur(), old = new Map($$('.obj', box).map((el) => [+el.dataset.id, el]));
  const fresh = [], held = document.activeElement?.closest?.('#objects .obj')?.dataset.id; // a rebuilt object keeps the focus
  const els = list.map((o) => {
    const el = old.get(o.id);
    old.delete(o.id);
    const { client, ...g } = S.ghost.get(o.id) || {}, v = client ? { ...o, ...g } : o; // as somebody else is moving it
    if (el) { if (el._sig === sig(v) || S.edit === o.id) return el; el.remove(); } // changed: drawn again, the old one goes
    const n = make(v);
    if (!isPhoto(o)) fresh.push([v, n]);
    return n;
  });
  old.forEach((el) => el.remove());
  let ref = box.firstChild;
  for (const el of els) { if (ref === el) ref = ref.nextSibling; else box.insertBefore(el, ref); }
  fresh.forEach(([o, el]) => fit(o, el)); // measured once attached
  $$('.obj', box).forEach((el) => { el.classList.toggle('pan', +el.dataset.id === S.pan); el.setAttribute('aria-pressed', S.sel.includes(+el.dataset.id)); });
  if (held && document.activeElement !== elOf(held)) elOf(held)?.focus({ preventScroll: true });
}
// A fast update while dragging: no rebuild.
function place(o) {
  const el = elOf(o.id);
  if (!el) return;
  mm(el, o.x, o.y, o.w, o.h);
  if (isText(o)) fit(o, el);
  else if (!isMissing(o) && el.firstChild.tagName === 'IMG') { const c = coverPhoto(o), im = el.firstChild; mm(im, c.x, c.y, c.w, c.h); }
  el._sig = sig(o);
  el.setAttribute('aria-label', objName(o));
}

// ---- layout of the stage ----
const fitEl = $('#fit');
function layout() {
  const c = getComputedStyle(fitEl), pad = (a, b) => parseFloat(c[a]) + parseFloat(c[b]); // offset sizes: scroll bars must not change the scale
  S.fit = D.fitStage(fitEl.offsetWidth - pad('paddingLeft', 'paddingRight'), fitEl.offsetHeight - pad('paddingTop', 'paddingBottom')).s;
  const st = $('#stage'), s = S.z || S.fit, sw = s * D.SPREAD_W * D.MM_PX;
  st.style.setProperty('--sw', sw.toFixed(2) + 'px');
  st.style.setProperty('--sh', ((sw * D.PAGE_H) / D.SPREAD_W).toFixed(2) + 'px');
  st.style.setProperty('--s', s.toFixed(5));
  S.k = sw / D.SPREAD_W || 1;
  fitEl.classList.toggle('scrolls', !!S.z);
  st.classList.toggle('far', s < 0.3); // no room for the names of the guides
  $('#zoom-now').textContent = Math.round(s * 100) + '%';
  $('[data-act=zoom][data-z=fit]').setAttribute('aria-disabled', !S.z);
}
const relayout = () => { layout(); drawOv(); drawCursors(); };

// ---- the view: zoom, moving, panels ----
const STEPS = [0.5, 0.75, 1, 1.5, 2, 3], Z_MIN = 0.25, Z_MAX = 4;
// v = 0: the whole spread. What is under (cx, cy), or in the middle, stays there. snap = false in a pinch: its steps are so small that they would never leave the whole spread.
function zoom(v, cx, cy, snap = true) {
  if (app.classList.contains('is-dragging')) return; // what is in the hand would jump
  const st = $('#stage'), r = st.getBoundingClientRect(), f = fitEl.getBoundingClientRect();
  cx ??= f.left + f.width / 2;
  cy ??= f.top + f.height / 2;
  const fx = (cx - r.left) / r.width, fy = (cy - r.top) / r.height;
  S.z = v && D.clamp(v, Math.min(Z_MIN, S.fit), Z_MAX); // in a low window the whole spread is smaller than Z_MIN
  if (snap && Math.abs(S.z - S.fit) < 0.01) S.z = 0;
  relayout();
  const n = st.getBoundingClientRect();
  fitEl.scrollLeft += n.left + fx * n.width - cx;
  fitEl.scrollTop += n.top + fy * n.height - cy;
}
function zoomTo(step) {
  const s = S.z || S.fit, all = [Z_MIN, ...STEPS, Z_MAX, S.fit].sort((a, b) => a - b);
  if (step === 'in') zoom(all.find((p) => p > s * 1.02) ?? s);
  else if (step === 'out') zoom(all.reverse().find((p) => p < s * 0.98) ?? s);
  else zoom(step === 'full' ? 1 : 0);
}
// A text too small to be read on screen: the view comes close while it is written, then goes back where it was.
let from = null, goBack, pressed = false; // from = the view before; mine = the scale given here: changed by hand meanwhile, it stays
addEventListener('pointerdown', () => { pressed = true; }, true);
for (const up of ['pointerup', 'pointercancel']) addEventListener(up, () => { pressed = false; }, true);
function back() {
  if (S.edit) return;
  // a press ended the writing: first what it does (a drag, a button, a double click on another text), then the view
  if (pressed) return addEventListener('pointerup', () => { clearTimeout(goBack); goBack = setTimeout(back, 400); }, { once: true });
  if (from && S.z === from.mine) { S.z = from.z; relayout(); fitEl.scrollLeft = from.left; fitEl.scrollTop = from.top; }
  from = null;
}
function closeUp(o, el) {
  const need = 17 / ((o.size * 96) / 72);
  clearTimeout(goBack);
  if (from && S.z !== from.mine) from = null;
  if ((S.z || S.fit) < need) {
    from ??= { z: S.z, left: fitEl.scrollLeft, top: fitEl.scrollTop };
    zoom(need);
    from.mine = S.z;
    const r = el.getBoundingClientRect(), f = fitEl.getBoundingClientRect();
    fitEl.scrollLeft += Math.min(r.left + r.width / 2 - f.left - f.width / 2, r.left - f.left - 20);
    fitEl.scrollTop += Math.min(r.top + r.height / 2 - f.top - f.height / 2, r.top - f.top - 40);
  }
  if (from) el.addEventListener('blur', () => { goBack = setTimeout(back); }, { once: true });
}
function startView(e) { // space and drag
  e.preventDefault();
  const { scrollLeft, scrollTop } = fitEl;
  track((ev) => { fitEl.scrollLeft = scrollLeft - ev.clientX + e.clientX; fitEl.scrollTop = scrollTop - ev.clientY + e.clientY; }, () => { });
}
fitEl.addEventListener('wheel', (e) => { // a pinch on the trackpad arrives as a wheel with Ctrl
  if (!e.ctrlKey && !e.metaKey) return;
  e.preventDefault();
  zoom((S.z || S.fit) * Math.exp(-e.deltaY / 200), e.clientX, e.clientY, false);
}, { passive: false });
let pinch = 1; // Safari has its own events for it
fitEl.addEventListener('gesturestart', (e) => { e.preventDefault(); pinch = S.z || S.fit; });
fitEl.addEventListener('gesturechange', (e) => { e.preventDefault(); zoom(pinch * e.scale, e.clientX, e.clientY, false); });

const narrow = matchMedia('(max-width: 1099px)'); // little room: the panels start shut, and one at a time
function setPanels(shut) {
  Object.assign(S.shut, shut);
  for (const id of ['lib', 'insp']) {
    $('#' + id).hidden = !!S.shut[id];
    $(`.reopen[data-panel=${id}]`).hidden = !S.shut[id];
    app.classList.toggle('no-' + id, !!S.shut[id]);
  }
  relayout();
}
const shutBtn = (id) => `<button class="round" type="button" data-act="panel" data-panel="${id}" aria-label="${esc(t(`panel.${id}Shut`))}" title="${esc(t(`panel.${id}Shut`))}">${ic(id === 'lib' ? 'shutL' : 'shutR')}</button>`;

// ---- overlay: pixels, never scaled ----
const GUIDES = () => `<i class="gd gd-bleed"></i><i class="gd gd-safe l"></i><i class="gd gd-safe r"></i><i class="gd gd-fold"></i><span class="gd gd-l b">${esc(t('guide.bleed'))}</span><span class="gd gd-l f">${esc(t('guide.fold'))}</span><span class="gd gd-l s">${esc(t('guide.safe'))}</span>`;
function drawOv(hits = [], marq = null) {
  const sel = S.edit ? [] : selObjs(), k = S.k, W = D.SPREAD_W * k;
  let h = S.guides ? GUIDES() : '';
  if (marq) h += `<span class="marq" style="${css({ left: marq.x * k, top: marq.y * k, width: marq.w * k, height: marq.h * k })}"></span>`;
  if (sel.length === 1) {
    const o = sel[0], b = px(o), tiny = Math.min(b.width, b.height) < 50; // little room: only the corners, with a smaller grip
    const hd = isPhoto(o) ? ['nw', 'ne', 'sw', 'se', ...(tiny ? [] : ['n', 's', 'w', 'e'])] : isText(o) ? ['w', 'e'] : [];
    h += `<span class="selbox${tiny ? ' tiny' : ''}" data-id="${o.id}" style="${css(b)}">${hd.map((d) => `<i data-h="${d}"></i>`).join('')}</span>`;
    const p = ppiOf(o);
    // inside the top right corner; a narrow object would be hidden by it, so then it sits beside it (on the side with room)
    const beside = b.width < 110, x = !beside ? `right:${(W - b.left - b.width + 10).toFixed(1)}px` : b.left + b.width + 110 < W ? `left:${(b.left + b.width + 10).toFixed(1)}px` : `right:${(W - b.left + 10).toFixed(1)}px`;
    if (p) h += `<span class="badge" style="${x};top:${(b.top + (beside ? 0 : 10)).toFixed(1)}px"><i class="dot ${D.level(p)}"></i>${p} ppi</span>`;
  } else sel.forEach((o) => { h += `<span class="selbox multi" data-id="${o.id}" style="${css(px(o))}"></span>`; });
  for (const p of S.peers) {
    const o = p.edit && p.client !== S.client && S.objs.get(p.edit);
    const n = [...p.name], who = n.length > 22 ? n.slice(0, 20).join('').trim() + '…' : p.name; // a long name must not push the verb out of the tag
    if (o && o.spread === S.pos) h += `<span class="held p${p.color}" style="${css(px(o))}"><b><span>${esc(t('live.writing', who))}</span></b></span>`;
  }
  const b = sel.length ? px(D.bbox(sel)) : null;
  for (const s of hits) {
    const label = esc(t('snap.' + s.key));
    if (s.axis === 'x') h += `<i class="snap-y" style="left:${(s.v * k).toFixed(1)}px"></i><span class="snap-t" style="left:${(s.v * k + 8).toFixed(1)}px;top:${Math.max(4, (b ? b.top : 40) - 28).toFixed(1)}px">${label}</span>`;
    else h += `<i class="snap-x" style="top:${(s.v * k).toFixed(1)}px"></i><span class="snap-t" style="left:${((b ? b.left : 40) + 13).toFixed(1)}px;top:${(s.v * k + 8).toFixed(1)}px">${label}</span>`;
  }
  $('#ov').innerHTML = h;
}

// ---- bar, tools, library ----
function drawBar() {
  const l = D.label(S.pos, S.pages);
  const here = others(), more = here.length - 3;
  const html = `<div class="grp"><a class="back" href="/" aria-label="${esc(t('bar.back'))}">${ic('back')}</a><span class="ttl" title="${esc(S.name)}">${esc(S.name)}</span><span class="sub" id="spread-name">${esc(l.cover ? t('spread.cover') : t('spread.pages', l.a, l.b))}</span><a class="round" href="/numero/${ID}/impostazioni?da=scrivania" aria-label="${esc(t('settings.title'))}" title="${esc(t('settings.title'))}">${ic('settings')}</a></div>
<nav class="grp mid" aria-label="${esc(t('bar.steps'))}"><ol class="steps"><li class="done"><a href="/numero/${ID}/foto"><b>${ic('check')}</b>${esc(t('bar.photos'))}</a></li><li class="sep"></li><li class="now"><a href="/numero/${ID}/scrivania" aria-current="step"><b>2</b>${esc(t('bar.layout'))}</a></li><li class="sep"></li><li><a href="/numero/${ID}/esporta"><b>3</b>${esc(t('bar.export'))}</a></li></ol></nav>
<div class="grp end"><span class="people" id="people"><button type="button" class="av p0" popovertarget="io" data-name="${esc(S.me)}" title="${esc(S.me)}" aria-label="${esc(t('menu.open').replace('{name}', () => S.me))}">${esc(D.initials(S.me))}</button>${here.slice(0, 3).map((p) => avatar(p)).join('')}${more > 0 ? `<span class="av more">+${more}</span>` : ''}</span><a class="btn" href="/numero/${ID}/esporta">${esc(t('bar.export'))}${ic('arrow')}</a></div>`;
  document.title = `${S.name} · ${t('bar.layout')} · FotoZine`;
  if (html !== barHtml) $('#bar').innerHTML = barHtml = html; // the others' changes must not take the focus off the bar
}
let barHtml = '';
function initTools() {
  const named = (s, key) => `aria-label="${esc(s)}" title="${esc(s)}${key ? ` (${key})` : ''}"`, mod = MOD === '⌘' ? '⌘' : 'Ctrl+';
  $('#tools').innerHTML = `<button class="btn sq" type="button" data-act="undo" ${named(t('tools.undo'), UNDO)}>${ic('undo')}</button><button class="btn sq" type="button" data-act="redo" ${named(t('tools.redo'), MOD === '⌘' ? '⇧⌘Z' : 'Ctrl+Y')}>${ic('redo')}</button><button class="btn sq" type="button" role="switch" aria-checked="true" data-act="guides" ${named(t('tools.guides'))}>${ic('guides')}</button>
<div class="zoom" role="group" aria-label="${esc(t('zoom.label'))}"><button type="button" data-act="zoom" data-z="out" ${named(t('zoom.out'), mod + '−')}>${ic('minus')}</button><button type="button" id="zoom-now" data-act="zoom" data-z="full" title="${esc(t('zoom.full'))}"></button><button type="button" data-act="zoom" data-z="in" ${named(t('zoom.in'), mod + '+')}>${ic('plus')}</button><button type="button" data-act="zoom" data-z="fit" title="${esc(t('zoom.fitHelp'))} (${mod}0)">${esc(t('zoom.fit'))}</button></div>
<button class="btn" type="button" data-act="finish" aria-pressed="false" title="${esc(t('tools.finish'))}">${ic('check')}<span class="tx">${esc(t('tools.finish'))}</span></button>`;
  $('#strip').setAttribute('aria-label', t('strip.title'));
  $('#desk').insertAdjacentHTML('beforeend', `<button class="reopen" type="button" data-act="panel" data-panel="lib" hidden>${ic('photos')}${esc(t('panel.lib'))}</button><button class="reopen" type="button" data-act="panel" data-panel="insp" hidden>${esc(t('panel.insp'))}${ic('settings')}</button>`);
  const slots = { margine: [[12, 10, 26, 66], [62, 10, 26, 66]], vivo: [[50, 0, 50, 100], [6, 76, 30, 4, 't']], due: [[5, 8, 40, 41], [5, 51, 40, 41], [62, 10, 26, 66]], testo: [[7, 12, 36, 6], [7, 28, 36, 30, 't'], [62, 10, 26, 66]] };
  $('#lib').innerHTML = `<div class="head"><button class="btn pri" type="button" data-act="add-text">${ic('text')}${esc(t('lib.addText'))}</button>${shutBtn('lib')}</div><h2 class="h3" id="tray-title"></h2><p class="note small">${esc(t('lib.trayHelp'))}</p><div class="lib-g" id="tray"></div><h2 class="h3">${esc(t('lib.models'))}</h2>
<div class="models" id="models">${Object.entries(slots).map(([m, l]) => `<button class="tpl" type="button" data-act="model" data-model="${m}" aria-label="${esc(t('model.' + m + 'L'))}"><span class="sp2">${l.map(([x, y, w, h, c]) => `<i${c ? ` class="${c}"` : ''} style="left:${x}%;top:${y}%;width:${w}%;height:${h}%"></i>`).join('')}</span>${esc(t('model.' + m))}</button>`).join('')}</div>`;
  $('#lib').setAttribute('aria-label', t('lib.label'));
  $('#small h2').textContent = t('small.title');
  $('#small p').textContent = t('small.text');
}
function drawTools() {
  $('[data-act=undo]').disabled = !S.undo.length && !S.pending; // a gesture on its way is on the stack by the time Annulla's turn comes
  $('[data-act=redo]').disabled = !S.redo.length;
  $('[data-act=guides]').setAttribute('aria-checked', S.guides);
  $('[data-act=finish]').setAttribute('aria-pressed', !!S.fin[S.pos]);
}
let trayKey = '';
function drawTray() {
  $('#tray-title').textContent = S.tray.length === 1 ? t('lib.tray1') : t('lib.tray', S.tray.length);
  $$('#models .tpl').forEach((b) => (b.disabled = !S.tray.length));
  const box = $('#tray'), k = JSON.stringify(S.tray.map((f) => [f.file, f.missing]));
  if (k !== trayKey) {
    trayKey = k;
    box.innerHTML = S.tray.length ? S.tray.map((f) => f.missing
      ? `<button class="tt missing" type="button" data-file="${esc(f.file)}">${ic('noimg')}${esc(t('tray.missing'))}</button>`
      : `<button class="tt" type="button" data-file="${esc(f.file)}"><img src="${esc(src(f.file, 400))}" alt="" draggable="false" loading="lazy" decoding="async"></button>`).join('')
      : `<p class="note small" style="grid-column:1/-1">${esc(t('lib.empty'))}</p>`;
  }
  $$('.tt', box).forEach((b) => { // counts change with every gesture: update in place
    const f = b.dataset.file, n = used(f), gone = b.classList.contains('missing');
    let c = $('.cnt', b);
    if (n && !c) { c = document.createElement('span'); c.className = 'cnt'; b.append(c); }
    if (c) n ? (c.textContent = n) : c.remove();
    b.setAttribute('aria-label', t(gone ? 'tray.missingLabel' : S.swap ? 'tray.swap' : 'tray.photo', f) + (n ? t(n === 1 ? 'tray.used1' : 'tray.usedN', n) : ''));
  });
}

// ---- inspector ----
const DIRS = { left: [-1, 0, 180], up: [0, -1, -90], down: [0, 1, 90], right: [1, 0, 0] };
const panTo = (o, dir) => D.panPhoto(o, 2 * DIRS[dir][0], 2 * DIRS[dir][1]);
const canPan = (o, dir) => { const p = panTo(o, dir), now = D.panPhoto(o, 0, 0); return Math.abs(p.fx - now.fx) + Math.abs(p.fy - now.fy) > 1e-4; }; // now: what is seen, whatever fx says
const field = (f, label) => `<div class="fld"><label class="lbl" for="f-${f}">${esc(label)}</label><span class="unit"><input class="inp" id="f-${f}" data-field="${f}" inputmode="decimal" autocomplete="off"><em>${esc(t('insp.mm'))}</em></span></div>`;
// Duplica, Porta sopra and Porta sotto sit beside the title (no height added); the colophon can only change place in the pile.
const iconBtn = (act, key, icon = act) => `<button class="round" type="button" data-act="${act}" aria-label="${esc(t(key))}" title="${esc(t(key))}${act === 'dup' ? ` (${KEYS('D')})` : ''}">${ic(icon)}</button>`;
const pile = (copy = true) => `<span class="pile">${copy ? iconBtn('dup', 'insp.dup') : ''}${iconBtn('front', 'insp.front', 'raise')}${iconBtn('back', 'insp.back', 'lower')}</span>`;
const swapBtn = () => `<button class="btn" type="button" data-act="swap" aria-pressed="false">${esc(t('insp.swap'))}</button>`;
const removeBtn = (ghost) => `<button class="btn${ghost ? ' ghost' : ''}" type="button" data-act="remove">${esc(t('insp.remove'))}</button>`;
const head = (attrs, title = '', tools = '') => `<div class="head"><h2 class="h3"${attrs}>${esc(title)}</h2>${tools}${shutBtn('insp')}</div>`;
function inspHtml(mode, o) {
  if (mode === 'many') return `${head(' id="i-h"', '', pile())}<p class="note">${esc(t('insp.manyHelp'))}</p><div class="acts col">${removeBtn()}</div>`;
  if (mode === 'photo' || mode === 'missing') return `${head('', t('insp.photo'), mode === 'missing' ? '' : pile())}<div class="sema" id="semaforo"></div>${mode === 'missing' ? '' :
    `<div class="dims">${field('x', t('insp.x'))}${field('y', t('insp.y'))}${field('w', t('insp.w'))}${field('h', t('insp.h'))}</div><div class="fld"><span class="lbl" id="pan-l">${esc(t('insp.pan'))}</span><div class="pair pan-b" role="group" aria-labelledby="pan-l">${Object.keys(DIRS).map((d) => `<button class="btn" type="button" data-act="pan" data-dir="${d}" aria-label="${esc(t('insp.pan.' + d))}" title="${esc(t('insp.pan.' + d))}" style="--giro:${DIRS[d][2]}deg">${ic('arrow')}</button>`).join('')}</div></div><div class="acts col">${swapBtn()}<button class="btn" type="button" data-act="bleed">${esc(t('insp.bleed'))}</button><button class="btn" type="button" data-act="whole">${esc(t('insp.whole'))}</button>${removeBtn(true)}</div>`}${mode === 'missing' ? `<div class="acts col">${swapBtn()}${removeBtn(true)}</div>` : ''}<p class="note small"><span class="fname" id="i-file"></span></p>`;
  if (mode === 'text') return `${head('', t('insp.text'), pile())}<div class="fld"><label class="lbl" for="f-body">${esc(t('insp.body'))}</label><textarea id="f-body" data-field="body" rows="2" maxlength="5000"></textarea></div>
<div class="fld"><span class="lbl" id="l-font">${esc(t('insp.font'))}</span><div class="pair" role="group" aria-labelledby="l-font"><button class="chip serif" type="button" data-act="font" data-font="serif">${esc(t('insp.fontSerif'))}</button><button class="chip sans" type="button" data-act="font" data-font="sans">${esc(t('insp.fontSans'))}</button></div></div>
<div class="fld"><div class="row"><label class="lbl" for="f-size" id="l-size">${esc(t('insp.size'))}</label><span class="unit" title="${esc(t('insp.sizeFree', D.MIN_PT, D.MAX_PT))}"><input class="inp" id="f-size" data-field="size" inputmode="decimal" autocomplete="off"><em>${esc(t('insp.ptUnit'))}</em></span></div><div class="pair" role="group" aria-labelledby="l-size">${[9, 11, 30].map((n) => `<button class="chip" type="button" data-act="size" data-size="${n}" title="${esc(t('insp.pt', n))}">${esc(t('insp.size' + n))}</button>`).join('')}</div></div>
<div class="row"><span class="lbl" id="l-color">${esc(t('insp.color'))}</span><div class="pair" role="group" aria-labelledby="l-color"><button class="chip" type="button" data-act="color" data-color="black">${esc(t('insp.colorBlack'))}</button><button class="chip" type="button" data-act="color" data-color="white">${esc(t('insp.colorWhite'))}</button></div></div>
<div class="dims three">${field('x', t('insp.x'))}${field('y', t('insp.y'))}${field('w', t('insp.w'))}</div><div class="acts col">${removeBtn(true)}</div>`;
  if (mode === 'other') return `${head('', t('insp.colophon'), pile(false))}<p class="note">${esc(t('insp.colophonHelp'))}</p><div class="fld"><label class="lbl" for="f-free">${esc(t('insp.free'))}</label><textarea id="f-free" data-field="free" rows="3" maxlength="200"></textarea></div>`;
  const keys = ['click', 'drag', 'arrows', 'undo', 'dup', 'menu', 'pages', 'del'].map((n) => `<dt>${esc(t('keys.' + n, MOD, UNDO, '', '', KEYS('D')))}</dt><dd>${esc(t('keys.' + n + 'D', MOD, UNDO, KEYS('C'), KEYS('V')))}</dd>`).join('');
  return `${head(' id="i-h"')}<p class="note" id="i-note"></p><div class="sema" id="semaforo" hidden></div><dl class="keys">${keys}</dl>`;
}
const semaHtml = (lv, b, d) => `<i class="dot ${lv}"></i><span><b>${esc(b)}</b> ${esc(d)}</span>`;
function drawInsp() {
  const sel = selObjs(), all = cur(), o = sel[0];
  const mode = sel.length > 1 ? 'many' : !o ? 'none' : isMissing(o) ? 'missing' : isPhoto(o) ? 'photo' : isText(o) ? 'text' : 'other';
  const key = mode + (mode === 'none' ? !!all.length : '') + (o ? o.id : '');
  const box = $('#insp');
  if (key !== S.inspKey) { S.inspKey = key; box.innerHTML = inspHtml(mode, o); }
  const set = (sel2, v) => { const e = $(sel2, box); if (e && e !== document.activeElement) { e.value = v; clearErr(e); } };
  if (mode === 'many') $('#i-h').textContent = t('insp.many', sel.length);
  else if (mode === 'none') {
    $('#i-h').textContent = S.pos ? t('spread.pages', ...[2 * S.pos, 2 * S.pos + 1]) : t('spread.cover');
    $('#i-note').textContent = all.length ? t('insp.emptyHelp') : S.tray.length ? t('insp.blank') : t('insp.blankNoTray');
    const photos = all.filter(isPhoto), bad = photos.filter((p) => isMissing(p) || D.level(D.ppi(p)) !== 'ok'), sm = $('#semaforo', box);
    sm.hidden = !photos.length;
    const worst = bad.some((p) => isMissing(p) || D.level(D.ppi(p)) === 'no') ? 'no' : bad.length ? 'lim' : 'ok';
    sm.className = 'sema ' + worst;
    sm.innerHTML = bad.length ? semaHtml(worst === 'no' ? 'no' : 'lim', t('insp.fix', bad.length), t('insp.fixHelp')) : `<i class="dot ok"></i><span>${esc(t('insp.allOk'))}</span>`;
  } else if (mode === 'photo' || mode === 'missing') {
    const sm = $('#semaforo', box), p = ppiOf(o), lv = p ? D.level(p) : 'no';
    sm.className = 'sema ' + lv;
    sm.innerHTML = p ? semaHtml(lv, t('sema.' + lv), t('sema.' + lv + 'D', p)) : semaHtml('no', t('sema.missing'), t('sema.missingD', o.file));
    if (mode === 'photo') {
      ['x', 'y', 'w', 'h'].forEach((f) => set(`[data-field=${f}]`, D.fmt(o[f])));
      $$('[data-act=pan]', box).forEach((b) => b.setAttribute('aria-disabled', !canPan(o, b.dataset.dir))); // not disabled: the keyboard keeps its place
    }
    $('#i-file').textContent = t('insp.file', o.file);
  } else if (mode === 'text') {
    $$('[data-font]', box).forEach((b) => b.setAttribute('aria-pressed', b.dataset.font === o.font));
    $$('[data-size]', box).forEach((b) => b.setAttribute('aria-pressed', +b.dataset.size === o.size));
    $$('[data-color]', box).forEach((b) => b.setAttribute('aria-pressed', b.dataset.color === (o.color || 'black')));
    ['x', 'y', 'w'].forEach((f) => set(`[data-field=${f}]`, D.fmt(o[f])));
    set('#f-size', String(Math.round(o.size * 10) / 10).replace('.', ','));
    set('#f-body', o.body);
  } else set('#f-free', o.free);
  for (const front of [true, false]) $(`[data-act=${front ? 'front' : 'back'}]`, box)?.setAttribute('aria-disabled', !restacked(front));
  $('[data-act=swap]', box)?.setAttribute('aria-pressed', !!S.swap);
}

// ---- strip of all spreads ----
let stripHtml = '';
function drawStrip() {
  const lay = (pos) => [...S.objs.values()].filter((o) => o.spread === pos).sort((a, b) => a.z - b.z || a.id - b.id).map((o) => {
    const pos2 = `left:${(o.x / 2.96).toFixed(2)}%;top:${(o.y / 2.1).toFixed(2)}%;width:${(o.w / 2.96).toFixed(2)}%;height:${(o.h / 2.1).toFixed(2)}%`;
    return isPhoto(o) ? `<span class="mp" style="${pos2}${isMissing(o) ? '' : `;background:url('${src(o.file, 400)}') ${(o.fx * 100).toFixed(0)}% ${(o.fy * 100).toFixed(0)}%/cover`}"></span>` : `<span class="mt" style="${pos2}"></span>`;
  }).join('');
  let h = '';
  for (let i = 0; i < S.pages / 2; i++) {
    const fin = !!S.fin[i], fix = needsFix(i), there = others(i), l = D.label(i, S.pages);
    const name = esc(spreadLabel(i) + (fin ? t('strip.done') : '') + (fix ? t('strip.fix') : '') + there.map((p) => ', ' + p.name).join(''));
    h += `<button class="mini${i === S.pos ? ' on' : ''}" type="button" data-act="spread" data-spread="${i}" aria-label="${name}" title="${name}"${i === S.pos ? ' aria-current="true"' : ''}><span class="pp"><span class="pg"></span><span class="pg"></span><span class="lay">${lay(i)}</span><i class="fold"></i>${there.length ? `<span class="who">${there.slice(0, 3).map((p) => avatar(p, 'sm ')).join('')}</span>` : ''}${fin || fix ? `<span class="ics">${fin ? `<span class="ic" title="${esc(t('strip.finished'))}">${ic('check')}</span>` : ''}${fix ? `<span class="ic w" title="${esc(t('strip.warn'))}">${ic('warn')}</span>` : ''}</span>` : ''}</span><span class="mini-l">${esc(l.cover ? t('strip.cover') : t('strip.pages', l.a, l.b))}</span></button>`;
  }
  const strip = $('#strip'), left = strip.scrollLeft, had = strip.contains(document.activeElement) && document.activeElement.dataset.spread;
  if (h !== stripHtml) strip.innerHTML = stripHtml = h; // others' changes must not replace a button under the pointer
  strip.scrollLeft = left;
  if (had) $(`[data-spread="${had}"]`, strip)?.focus({ preventScroll: true }); // it was rebuilt under the keyboard
  const on = $('.mini.on', strip);
  if (on && (on.offsetLeft < strip.scrollLeft || on.offsetLeft + on.offsetWidth > strip.scrollLeft + strip.clientWidth)) strip.scrollLeft = on.offsetLeft - strip.clientWidth / 2;
}

// ---- hint and short notices ----
let toastTimer, hintTimer, hintHtml = '';
// entry = the gesture the notice talks about: its Annulla undoes that one, and goes away when another gesture starts.
function toast(msg, entry) {
  S.toast = { msg, entry };
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { S.toast = null; drawHint(); }, entry ? 6000 : 4000);
  drawHint();
}
function hintText() {
  const sel = selObjs(), all = cur();
  if (S.edit) return t('hint.editing');
  if (S.swap) return t('hint.swap');
  if (S.pan && sel.some((o) => o.id === S.pan)) return t('hint.pan');
  if (sel.length > 1) return t('hint.many');
  if (sel.length) return isPhoto(sel[0]) ? t(S.moved ? 'hint.arrows' : 'hint.move') : t(isText(sel[0]) ? 'hint.textSel' : 'hint.colophon');
  const here = others(S.pos).map((p) => p.name);
  if (here.length > 2) return t('hint.hereN', here.length);
  if (here.length) return here.length === 2 ? t('hint.here2', ...here) : t('hint.here1', ...here);
  if (!all.some(isPhoto)) return S.tray.length ? t('hint.drag') : t('hint.noTray');
  return all.some(isText) ? t('hint.done') : t('hint.addText');
}
function drawHint() {
  const h = $('#hint'), m = S.toast;
  h.classList.toggle('toast', !!m);
  const html = `${ic('info')}<span>${esc(m ? m.msg : hintText())}</span>${m && m.entry ? `<button class="btn" type="button" data-act="toast-undo">${esc(t('toast.undo'))}</button>` : ''}`;
  if (html === hintHtml) return;
  h.innerHTML = hintHtml = html;
  h.classList.remove('gone'); // read, it leaves the page free
  clearTimeout(hintTimer);
  hintTimer = setTimeout(() => h.classList.add('gone'), 7000);
}

function checkSwap() {
  if (S.swap && (S.sel.join() !== String(S.swap) || S.objs.get(S.swap)?.spread !== S.pos)) S.swap = null;
  $('#lib').classList.toggle('swapping', !!S.swap);
}
function redraw() {
  checkSwap(); drawBar(); drawTools(); drawTray(); drawObjects(); drawOv(); drawInsp(); drawStrip(); drawHint();
}
// While dragging only what moves is redrawn.
const redrawLight = () => { checkSwap(); drawTray(); drawOv(); drawInsp(); drawHint(); };
const selChanged = () => { drawObjects(); redrawLight(); }; // the pan mode lives on the objects

// ---- state in, state out ----
const claim = (objs, keys) => { const c = { ids: objs.map((o) => o.id), keys }; S.ahead.add(c); return c; };
// What arrives from the server goes into an object, except what is in my hand, waiting to be sent, or being written.
function merge(o, from) {
  const f = { ...from };
  for (const c of S.ahead) if (c.ids.includes(o.id)) c.keys.forEach((k) => delete f[k]);
  if (o.id === S.holding) { delete f.body; delete f.free; }
  return Object.assign(o, f);
}
// Objects already here are changed in place, not replaced: a drag under way keeps hold of them.
async function load(again) {
  const j = await api('GET', `/api/numero/${ID}`);
  if (j.rev < S.rev && !again) return load(true); // a change got here while this answer was on the road
  const first = !S.loaded, was = S.objs;
  if (!first && j.pages !== S.pages) { // from the settings: the last spread (the colophon's) has moved, and an undo would write where a spread was
    S.undo = [];
    S.redo = [];
    S.pos = S.pos === S.pages / 2 - 1 ? j.pages / 2 - 1 : Math.min(S.pos, j.pages / 2 - 2);
  }
  S.name = j.name; S.pages = j.pages; S.me = j.me.name; S.tray = j.tray; S.objs = new Map(); S.fin = []; S.rev = j.rev;
  j.spreads.forEach((sp) => {
    S.fin[sp.pos] = sp.finished;
    sp.objects.forEach((o) => {
      const c = was.get(o.id);
      S.objs.set(o.id, c?.kind === o.kind ? merge(c, o) : o);
    });
  });
  if (first) {
    // «Vai alla pagina» from Esporta: ?spread=&object=; otherwise the spread left last time
    const q = new URLSearchParams(location.search), asked = q.has('spread') ? +q.get('spread') : NaN;
    const p = Number.isInteger(asked) ? asked : +localStorage.getItem(KEY);
    S.pos = Number.isInteger(p) && p >= 0 && p < S.pages / 2 ? p : 0;
    const o = S.objs.get(+q.get('object'));
    if (o && o.spread === S.pos) S.sel = [o.id];
  }
  S.sel = S.sel.filter((id) => S.objs.has(id));
  if (!S.objs.has(S.pan)) S.pan = null;
  if (!S.objs.has(S.edit)) S.edit = null;
  S.loaded = true;
  redraw();
  drain();
}

// One place where a change from the server lands: our own answer (own) or somebody else's change.
function apply(r, own) {
  for (const { before, after } of r.changes) {
    const c = S.objs.get((after || before).id);
    if (!own) S.ghost.delete((after || before).id); // what was being moved is saved now
    if (!after) S.objs.delete(before.id);
    else if (c) merge(c, after);
    else S.objs.set(after.id, { ...after });
  }
  for (const f of r.finished || []) S.fin[f.spread] = f.value;
  S.sel = S.sel.filter((id) => S.objs.has(id));
  if (!S.objs.has(S.pan)) S.pan = null;
  redraw();
}

// Gestures are sent one at a time, in order; build() runs when its turn comes, so it sees the versions
// the earlier answers brought (and the stack of Annulla holds the earlier gestures). Any failure reloads the
// state and drops what was still waiting; if the server cannot be reached either, goOffline() says so.
// Returns the gesture's entry for the stack of Annulla, filled when the answer comes. done() runs at the end, whatever happened.
function save(build, { undo = true, then, url = URL_G, done, claim } = {}) {
  const free = () => S.ahead.delete(claim);
  if (S.offline) { S.lost++; free(); done?.(); return {}; }
  const ep = S.epoch, pages = S.pages, entry = {};
  if (S.toast?.entry) { S.toast = null; drawHint(); } // another gesture starts: the notice's Annulla is not about the last one any more
  S.pending++;
  S.queued++;
  app.dataset.busy = 1;
  S.q = S.q.then(async () => {
    try {
      S.queued--;
      if (ep !== S.epoch) return;
      const body = build();
      if (!body) return;
      const r = await api('POST', url, body, pages);
      // in its place among the others' changes (live.js)
      await new Promise((ok) => land(r.rev, (stale) => {
        free();
        if (stale) load().catch(() => { }); else apply(r, true); // stale: a state loaded meanwhile may have kept mine over a newer one
        ok();
      }));
      if (undo && r.changes.length) { entry.changes = r.changes; S.undo.push(entry); S.undo = S.undo.slice(-50); S.redo = []; }
      if (ep === S.epoch) then?.(r, entry);
    } catch (e) {
      if (ep !== S.epoch) { // sent before the connection was cut, or before another gesture failed
        if (!e.status && S.offline) S.lost++; else if (!e.status) toast(t('toast.lost1'));
        return;
      }
      if (!e.status) S.lost++; // never confirmed: said when the connection is back
      S.epoch++;
      S.ahead.clear(); // what was waiting is dropped with it: the server's state is the truth again
      try {
        await load();
        // a conflict says who, in the language of the page; the page is the server's again
        if (!e.status) S.lost--;
        toast(e.status === 409 ? e.body.message : t('toast.saveFail'));
      } catch { goOffline(); }
    } finally {
      free();
      done?.();
      if (!--S.pending) { delete app.dataset.busy; }
      drawTools();
    }
  });
  return entry;
}
// A gesture is sent without ifVersion: the last one to reach the server wins (SPEC 7). Only Annulla checks the version.
// Only what the gesture changes is sent, so that it does not take back what somebody else changed meanwhile.
const put = (o, keys) => ({ op: 'put', obj: { id: o.id, ...Object.fromEntries(keys.map((k) => [k, o[k]])), ...(isText(o) && { h: o.h }) } });
// The objects were already changed on screen; send them, as they are now, as one gesture. A text taller than the server takes
// is not sent: it stays as written, on the page and in its field, and the notice says why.
function commit(objs, keys) {
  flushArrows();
  objs.forEach((o) => ['x', 'y', 'w', 'h'].forEach((f) => (o[f] = r2(o[f]))));
  if (objs.some((o) => isText(o) && o.h > D.MAX_TEXT_H)) { redraw(); return toast(t('toast.textTooTall')); }
  const ops = objs.map((o) => put(o, keys));
  const entry = save(() => { const left = ops.filter((p) => S.objs.has(p.obj.id)); return left.length && { ops: left }; }, { claim: claim(objs, keys) });
  redraw();
  return entry;
}
// Creating waits for the server (it gives the id); the new object is chosen when it arrives.
// The same creation asked again while the first is on its way (a double click) is ignored.
const making = new Set();
function create(o, key) {
  if (making.has(key)) return;
  making.add(key);
  const spread = S.pos;
  save(() => ({ ops: [{ op: 'put', obj: { ...o, spread } }] }), { then: (r) => { S.sel = [r.changes[0].after.id]; redraw(); }, done: () => making.delete(key) });
}
// What Annulla takes off the stack is decided when its turn in the queue comes, so a gesture still on its way
// (arrows just pressed, a drag not answered yet) is already on it. `entry`: only that gesture, and only if it is still the last.
// Annulla takes a gesture off one stack and puts what it did on the other; Ripeti is the same the other way round.
function step(from, to, empty, entry) {
  flushArrows();
  save(() => {
    const e = S[from].at(-1);
    if (!e || (entry && e !== entry)) return void toast(t(empty));
    S[from].pop();
    return { ops: D.inverse(e.changes) };
  }, { undo: false, then: (r) => {
    D.patchVersions(S.undo, r.changes);
    D.patchVersions(S.redo, r.changes);
    if (r.changes.length) S[to].push({ changes: r.changes });
  } });
}
const undoLast = (entry) => step('undo', 'redo', 'toast.nothing', entry);
const redoLast = () => step('redo', 'undo', 'toast.nothingRedo');

// ---- copy, paste, duplicate ----
const CLIP = ['kind', 'file', 'fx', 'fy', 'x', 'y', 'w', 'h', 'body', 'font', 'size', 'color'];
const copyable = () => selObjs().filter((o) => deletable(o) && !isMissing(o)).sort((a, b) => a.z - b.z || a.id - b.id)
  .map((o) => Object.fromEntries(CLIP.filter((k) => o[k] !== undefined).map((k) => [k, o[k]])));
function copy() {
  const list = copyable();
  if (!list.length) return;
  S.clip = list;
  toast(t('toast.copied', KEYS('V')));
}
// On the spread on screen, on top of everything: in the same place, or a little aside where the original is.
function paste(list) {
  flushArrows();
  const spread = S.pos, ok = list.filter((o) => !isPhoto(o) || trayOf(o.file)); // a photo taken off the tray does not come back
  if (ok.length < list.length) toast(t('toast.notOnTray'));
  if (!ok.length) return;
  const held = $('#insp').contains(document.activeElement) || document.activeElement.closest?.('#objects');
  save(() => { // worked out when its turn comes: two pastes in a row do not land one on the other
    const d = D.pasteShift(ok, [...S.objs.values()].filter((o) => o.spread === spread));
    return { ops: ok.map((o) => ({ op: 'put', obj: { ...o, x: r2(o.x + d.dx), y: r2(o.y + d.dy), spread } })) };
  }, { then: (r) => {
    if (S.pos !== spread) return;
    S.sel = r.changes.map((c) => c.after.id);
    S.pan = null;
    redraw();
    if (held) elOf(S.sel[0])?.focus({ preventScroll: true }); // the button it came from has been rebuilt
  } });
}
// ---- Porta sopra / sotto ----
const restacked = (front) => D.restack(cur(), selObjs().map((o) => o.id), front);
function restack(front) {
  const to = restacked(front);
  if (!to) return;
  commit(to.map(({ id, z }) => Object.assign(S.objs.get(id), { z })), ['z']);
}
// ---- Sostituisci ----
// The button, then a click on the tray: the frame stays where and as it is. Dragging from the tray adds, as always.
function startSwap() {
  const o = selObjs()[0];
  if (S.swap || !o || !isPhoto(o)) { S.swap = null; return redrawLight(); }
  S.swap = o.id;
  S.pan = null;
  if (S.shut.lib) setPanels({ lib: false, ...(narrow.matches && { insp: true }) });
  redrawLight();
  $('#tray .tt:not(.missing)')?.focus();
}
function swapWith(f) {
  const o = S.objs.get(S.swap);
  S.swap = null;
  if (narrow.matches) setPanels({ lib: true, insp: false });
  if (!o || o.file === f.file) return redrawLight();
  if (heldBy(o.id)) return;
  Object.assign(o, { file: f.file, fx: 0.5, fy: 0.5, pw: f.pw, ph: f.ph, missing: false });
  const entry = commit([o], ['file', 'fx', 'fy']);
  elOf(o.id)?.focus({ preventScroll: true });
  toast(t('toast.replaced'), entry);
}
function removeSel() {
  const objs = selObjs().filter(deletable);
  if (!objs.length) return;
  flushArrows();
  const held = $('#insp').contains(document.activeElement) || document.activeElement.closest?.('#objects');
  objs.forEach((o) => S.objs.delete(o.id));
  S.sel = [];
  S.pan = null;
  const entry = save(() => ({ ops: objs.map((o) => ({ op: 'del', id: o.id })) }));
  redraw();
  if (held) (cur().length ? elOf(cur().at(-1).id) : $(S.shut.lib ? '.reopen[data-panel=lib]' : '[data-act=add-text]')).focus(); // the focus was on what has gone
  toast(objs.length > 1 ? t('toast.removedN') : t(isPhoto(objs[0]) ? 'toast.removedPhoto' : 'toast.removedText'), entry);
}

// ---- arrows: pressed within 600 ms of each other they are one gesture ----
const arrow = { t: 0, objs: [], keys: ['x', 'y'], claim: null };
function flushArrows() {
  if (!arrow.t) return;
  clearTimeout(arrow.t);
  arrow.t = 0;
  commit(arrow.objs, arrow.keys);
  S.ahead.delete(arrow.claim);
  arrow.claim = null;
  settle();
}

// ---- pointer ----
const pt = (e) => { const r = $('#stage').getBoundingClientRect(), k = r.width / D.SPREAD_W; return { x: (e.clientX - r.left) / k, y: (e.clientY - r.top) / k }; };
// Esc while dragging ends it with up(e, true): everything goes back where it was and no gesture is made.
function track(move, up) {
  const end = (e, cancelled) => {
    removeEventListener('pointermove', move); removeEventListener('pointerup', end); removeEventListener('pointercancel', end); removeEventListener('keydown', esc);
    app.classList.remove('is-dragging');
    up(e, cancelled === true);
  };
  const esc = (e) => e.key === 'Escape' && end(e, true);
  app.classList.add('is-dragging');
  addEventListener('pointermove', move);
  addEventListener('pointerup', end);
  addEventListener('pointercancel', end);
  addEventListener('keydown', esc);
}
const far = (a, b, n) => Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) >= n;

function startMove(e, o) {
  e.preventDefault();
  const s = pt(e), sel = selObjs(), o0 = sel.map((i) => [i.x, i.y]), b0 = D.bbox(sel), ls = D.snapLines(cur().filter((i) => !S.sel.includes(i.id)));
  let moved = false, hand;
  track((ev) => {
    if (!moved && !far(ev, e, 3)) return;
    moved = true;
    hand ||= claim(sel, ['x', 'y']);
    const p = pt(ev);
    let dx = p.x - s.x, dy = p.y - s.y;
    const sn = D.snapBox({ ...b0, x: b0.x + dx, y: b0.y + dy }, ls, S.k);
    ({ dx, dy } = D.clampMove(b0, dx + sn.dx, dy + sn.dy));
    sel.forEach((i, n) => { i.x = o0[n][0] + dx; i.y = o0[n][1] + dy; place(i); });
    drawOv(sn.hits); drawInsp(); moving(sel);
  }, (_, cancelled) => {
    if (cancelled) { sel.forEach((i, n) => { i.x = o0[n][0]; i.y = o0[n][1]; place(i); }); drawOv(); drawInsp(); } else if (moved) { S.moved = true; commit(sel, ['x', 'y']); } else if (S.sel.length > 1 && !(e.shiftKey || e.metaKey || e.ctrlKey)) { S.sel = [o.id]; selChanged(); } else drawOv();
    if (moved) letGo(hand, cancelled);
  });
}
// The drag is over. Cancelled: what arrived while the object was in the hand is fetched.
function letGo(hand, cancelled) {
  S.ahead.delete(hand);
  if (cancelled) load().catch(goOffline);
  settle();
}
function startResize(e, handle) {
  e.preventDefault();
  const o = selObjs()[0], o0 = { x: o.x, y: o.y, w: o.w, h: o.h }, ls = D.snapLines(cur().filter((i) => i !== o));
  let moved = false, hand;
  track((ev) => {
    moved = true;
    hand ||= claim([o], ['x', 'y', 'w', 'h']);
    const r = D.resizeBox(o0, handle, pt(ev), ls, S.k, o.kind);
    Object.assign(o, r.box);
    place(o);
    drawOv(r.hits); drawInsp(); moving([o]);
  }, (_, cancelled) => { if (cancelled) { Object.assign(o, o0); place(o); drawOv(); drawInsp(); } else if (moved) { S.moved = true; commit([o], ['x', 'y', 'w', 'h']); } else drawOv(); if (moved) letGo(hand, cancelled); });
}
function startPan(e, o) {
  e.preventDefault();
  const s = pt(e), o0 = { ...o };
  let moved = false, hand;
  track((ev) => { const p = pt(ev); moved = true; hand ||= claim([o], ['fx', 'fy']); Object.assign(o, D.panPhoto(o0, p.x - s.x, p.y - s.y)); place(o); moving([o]); },
    (_, cancelled) => { if (cancelled) { Object.assign(o, { fx: o0.fx, fy: o0.fy }); place(o); } else if (moved) commit([o], ['fx', 'fy']); if (moved) letGo(hand, cancelled); });
}
function startMarq(e) {
  e.preventDefault();
  const s = pt(e), add = e.shiftKey || e.metaKey || e.ctrlKey, base = add ? S.sel : [], all = cur();
  let m = null;
  S.pan = null;
  track((ev) => {
    if (!m && !far(ev, e, 3)) return;
    const p = pt(ev);
    m = { x: Math.min(s.x, p.x), y: Math.min(s.y, p.y), w: Math.abs(s.x - p.x), h: Math.abs(s.y - p.y) };
    S.sel = [...new Set([...base, ...all.filter((o) => D.touches(m, o)).map((o) => o.id)])];
    drawOv([], m); drawInsp();
  }, (_, cancelled) => { if (!m || cancelled) S.sel = base; selChanged(); });
}
let justDragged = false;
function startTray(e, tt) {
  e.preventDefault();
  const f = trayOf(tt.dataset.file);
  if (!f || f.missing) return;
  let g = null;
  track((ev) => {
    if (!g && !far(ev, e, 4)) return;
    if (!g) { if (S.swap) { S.swap = null; redrawLight(); } g = document.createElement('div'); g.className = 'drag-ph'; g.innerHTML = `<img src="${esc(src(f.file, 400))}" alt="">`; document.body.append(g); tt.classList.add('is-dragging'); }
    g.style.left = ev.clientX - 48 + 'px';
    g.style.top = ev.clientY - 32 + 'px';
  }, (ev, cancelled) => {
    if (!g) return;
    g.remove();
    tt.classList.remove('is-dragging');
    justDragged = true;
    setTimeout(() => (justDragged = false));
    if (cancelled) return;
    const r = $('#stage').getBoundingClientRect(); // magnified, it goes on under the panels: those are not the page
    if (ev.clientX < r.left || ev.clientX > r.right || ev.clientY < r.top || ev.clientY > r.bottom || !document.elementFromPoint(ev.clientX, ev.clientY)?.closest('#desk')) return toast(t('toast.dropHere'));
    const p = pt(ev);
    addPhoto(f, p.x, p.y, f.pw >= f.ph ? 70 : 50);
  });
}
// The frame has the photo's proportions and its centre at (cx, cy); the centre stays on the sheet.
// A very tall photo is made narrower, so that its frame is never taller than the server takes.
function addPhoto(f, cx, cy, w) {
  let h = (w * f.ph) / f.pw;
  if (h > D.MAX) { h = D.MAX; w = (h * f.pw) / f.ph; }
  create({ kind: 'photo', file: f.file, x: r2(D.clamp(cx, 0, D.SPREAD_W) - w / 2), y: r2(D.clamp(cy, 0, D.PAGE_H) - h / 2), w: r2(w), h: r2(h), fx: 0.5, fy: 0.5 }, f.file);
}

app.addEventListener('pointerdown', (e) => {
  if (e.button || small() || (MOD === '⌘' && e.ctrlKey)) return; // ctrl+click on a Mac is the right button
  if (e.target.closest('#menu')) return;
  const g = e.target, f = fitEl.getBoundingClientRect();
  if (g === fitEl && (e.clientX - f.left >= fitEl.clientWidth || e.clientY - f.top >= fitEl.clientHeight)) return; // its scroll bars
  if (fitEl.classList.contains('hand') && fitEl.contains(g)) return startView(e);
  if (S.offline) return;
  flushArrows();
  if (!g.closest(EDIT) && document.activeElement !== document.body) document.activeElement.blur();
  if (g.closest('.tt')) return startTray(e, g.closest('.tt'));
  if (g.closest('.selbox i')) return startResize(e, g.closest('.selbox i').dataset.h);
  if (g.closest('.dtools,.hint,.live,button,a')) return;
  const el = g.closest('#objects .obj');
  if (el) {
    const o = S.objs.get(+el.dataset.id);
    if (!o || el.isContentEditable) return;
    if (heldBy(o.id)) return toast(fz.t('conflict.writing', { by: heldBy(o.id) }));
    if (S.pan === o.id) return startPan(e, o);
    S.pan = null;
    if (e.shiftKey || e.metaKey || e.ctrlKey) { S.sel = S.sel.includes(o.id) ? S.sel.filter((i) => i !== o.id) : [...S.sel, o.id]; return selChanged(); }
    if (!S.sel.includes(o.id)) S.sel = [o.id];
    selChanged();
    return startMove(e, o);
  }
  if (g.closest('#desk')) startMarq(e);
});
// Double click: a photo moves inside its frame, a text is written on the page.
app.addEventListener('dblclick', (e) => {
  const el = e.target.closest('#objects .obj'), o = el && S.objs.get(+el.dataset.id);
  if (!o || el.isContentEditable || heldBy(o.id)) return; // already writing in it: the double click selects a word, as anywhere
  if (isPhoto(o) && !isMissing(o)) { S.pan = S.pan === o.id ? null : o.id; S.sel = [o.id]; drawObjects(); redrawLight(); }
  else if (isText(o)) startEdit(o, el);
});
function startEdit(o, el) {
  S.edit = o.id; S.sel = [o.id]; S.pan = null;
  closeUp(o, el);
  try { el.contentEditable = 'plaintext-only'; } catch { el.contentEditable = 'true'; } // shortcut: older Firefox types <div>s and Enter counts double; fine from Firefox 136
  el.spellcheck = false;
  el.style.height = 'auto';
  el.focus();
  getSelection().selectAllChildren(el);
  redrawLight();
  hold(o.id);
  const typed = () => say({ objs: [{ id: o.id, body: el.textContent.slice(0, 5000) }] }); // the others see it as it is written
  el.addEventListener('input', typed);
  el.addEventListener('blur', () => {
    el.removeEventListener('input', typed);
    const raw = el.contentEditable === 'plaintext-only' ? el.textContent : el.innerText; // the last \n is the one the caret needs
    const body = Array.from(raw.replace(/\n$/, '') || t('text.placeholder')).slice(0, 5000).join('');
    S.edit = null;
    el.contentEditable = 'false';
    const changed = body !== o.body;
    o.body = body;
    if (changed) { drawObjects(); commit([o], ['body']); } else { fit(o, el); redrawLight(); }
    release();
  }, { once: true });
}
app.addEventListener('paste', (e) => {
  if (!e.target.isContentEditable) return;
  e.preventDefault();
  document.execCommand('insertText', false, e.clipboardData.getData('text/plain'));
});

// ---- buttons ----
const ACT = {
  undo: () => undoLast(),
  'toast-undo': () => { const e = S.toast?.entry; S.toast = null; undoLast(e); },
  guides: () => { S.guides = !S.guides; drawTools(); drawOv(); },
  finish: () => { const spread = S.pos, value = !S.fin[spread]; S.fin[spread] = value; save(() => ({ ops: [{ op: 'finished', spread, value }] }), { undo: false }); drawTools(); drawStrip(); },
  'add-text': () => {
    const o = { kind: 'text', x: 20, y: 168, w: 108, h: 5, body: t('text.placeholder'), font: 'serif', size: 11 };
    o.h = measureText(o);
    // below or beside what is already there: the first place, from the bottom of the left page, where it touches nothing
    const spots = [168, 178, 188, 198].flatMap((y) => [20, 168].map((x) => ({ x, y })));
    Object.assign(o, spots.find((p) => !cur().some((i) => D.touches({ ...o, ...p }, i))) ?? spots[0]);
    create(o, 'text');
  },
  remove: removeSel,
  redo: redoLast,
  dup: () => paste(copyable()),
  copy,
  paste: () => paste(S.clip),
  front: () => restack(true),
  back: () => restack(false),
  swap: startSwap,
  bleed: () => { const o = selObjs()[0]; Object.assign(o, D.bleedBox(o)); place(o); commit([o], ['x', 'y', 'w', 'h']); },
  whole: () => { const o = selObjs()[0]; Object.assign(o, D.wholeBox(o), { fx: 0.5, fy: 0.5 }); place(o); commit([o], ['x', 'y', 'w', 'h', 'fx', 'fy']); },
  // the photo inside its frame without dragging (WCAG 2.5.7): a click is 2 mm, the arrows of the keyboard are finer
  pan: (b) => {
    const o = selObjs()[0], to = panTo(o, b.dataset.dir);
    if (!canPan(o, b.dataset.dir)) return;
    Object.assign(o, to); place(o); commit([o], ['fx', 'fy']);
  },
  size: (b) => { const o = selObjs()[0]; o.size = +b.dataset.size; drawObjects(); commit([o], ['size']); },
  color: (b) => { const o = selObjs()[0]; o.color = b.dataset.color; drawObjects(); commit([o], ['color']); },
  font: (b) => { const o = selObjs()[0]; o.font = b.dataset.font; drawObjects(); commit([o], ['font']); },
  model: (b) => { const spread = S.pos; S.sel = []; save(() => ({ spread, model: b.dataset.model, lang: LANG }), { url: `/api/numero/${ID}/modello`, then: (_, e) => toast(t('toast.model'), S.pending > 1 ? null : e) }); },
  spread: (b) => openSpread(+b.dataset.spread),
  zoom: (b) => zoomTo(b.dataset.z),
  panel: (b) => { // in the panel: put it away; the floating button: bring it back. The focus goes to the other of the two
    const id = b.dataset.panel, shut = !S.shut[id];
    setPanels({ [id]: shut, ...(!shut && narrow.matches && { [id === 'lib' ? 'insp' : 'lib']: true }) });
    $(shut ? `.reopen[data-panel=${id}]` : `#${id} [data-act=panel]`).focus();
  },
};
function openSpread(pos) {
  flushArrows();
  closeMenu();
  S.pos = pos; S.sel = []; S.pan = null;
  localStorage.setItem(KEY, pos);
  redraw();
  drawCursors();
  say({ x: null, y: null });
}
app.addEventListener('click', (e) => {
  const b = e.target.closest('[data-act]');
  if (S.offline && !['zoom', 'panel'].includes(b?.dataset.act)) return; // looking is always possible
  if (b?.closest('#menu')) { if (b.getAttribute('aria-disabled') === 'true') return; closeMenu(true); }
  if (b && !b.disabled) { flushArrows(); return ACT[b.dataset.act]?.(b); }
  const tt = e.target.closest('.tt');
  if (!tt || justDragged) return;
  if (tt.classList.contains('missing')) return toast(t('toast.missingTray', tt.dataset.file));
  if (S.swap) return swapWith(trayOf(tt.dataset.file));
  const f = trayOf(tt.dataset.file), n = cur().filter(isPhoto).length; // a click puts the photo in the middle of the left or right page
  addPhoto(f, n % 2 ? 222 : 74, 105, f.pw >= f.ph ? 88 : 65);
});

// ---- inspector fields ----
$('#insp').addEventListener('change', (e) => {
  const f = e.target.dataset.field, o = selObjs()[0];
  if (!f || !o) return;
  if (f === 'body' || f === 'free') { if (e.target.dataset.dirty) { delete e.target.dataset.dirty; commit([o], f === 'free' ? ['free', 'h'] : ['body']); } return; }
  const v = D.parse(e.target.value), pt = f === 'size', box = { x: o.x, y: o.y, w: o.w, h: o.h, [f]: v };
  const bad = Number.isNaN(v) ? 'num' : pt ? (v < D.MIN_PT || v > D.MAX_PT ? 'pt' : '') : D.checkBox(isText(o) ? { ...box, h: 10 } : box, o.kind); // a text's height is measured again by place()
  clearErr(e.target);
  if (bad) {
    const m = document.createElement('span');
    m.className = 'err';
    m.id = 'err-' + f;
    m.textContent = t({ num: 'insp.errNum', size: 'insp.errSize', out: 'insp.errOut', pt: 'insp.errPt' }[bad]);
    e.target.closest('.fld').append(m);
    e.target.setAttribute('aria-invalid', 'true');
    e.target.setAttribute('aria-describedby', m.id);
    return;
  }
  if (v === o[f]) return drawInsp();
  if (pt) { o.size = Math.round(v * 10) / 10; drawObjects(); return commit([o], ['size']); }
  Object.assign(o, box);
  S.moved = true;
  place(o);
  commit([o], isText(o) ? ['x', 'y', 'w'] : ['x', 'y', 'w', 'h']);
});
// The text written in the inspector (the colophon's free line too) is held like the one written on the page.
const writing = (el) => el.id === 'f-body' || el.id === 'f-free';
$('#insp').addEventListener('focusin', (e) => { const o = selObjs()[0]; if (writing(e.target) && o) hold(o.id); });
$('#insp').addEventListener('focusout', (e) => { if (writing(e.target)) release(); });
function clearErr(inp) { // a field that is written again, or shown again from the page, is not wrong any more
  inp.removeAttribute('aria-invalid');
  inp.removeAttribute('aria-describedby');
  inp.closest('.fld')?.querySelector('.err')?.remove();
}
$('#insp').addEventListener('input', (e) => {
  const o = selObjs()[0];
  const f = e.target.dataset.field;
  if (f && f !== 'body' && f !== 'free') clearErr(e.target);
  if ((f !== 'body' && f !== 'free') || !o) return;
  if (f === 'body') o.body = e.target.value;
  else {
    const line = e.target.value.replace(/\s+/g, ' ').trim(); // one line, as the server keeps it
    o.body = D.withFree(o.body, o.free, line);
    o.free = line;
  }
  e.target.dataset.dirty = 1;
  say({ objs: [{ id: o.id, body: o.body }] });
  drawObjects(); drawOv(); drawStrip();
});

// ---- keyboard ----
// Words chosen with the mouse somewhere in the panels: ⌘C is for them. (A text just written stays highlighted: that is not it.)
const wordsChosen = () => !!String(getSelection()) && !$('#objects').contains(getSelection().anchorNode);
const ARROWS = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
const ZOOM_KEYS = { '+': 'in', '=': 'in', '-': 'out', 0: 'fit' };
let tabbed = false; // the focus is where Tab put it, not where the mouse clicked
addEventListener('pointerdown', () => { tabbed = false; }, true);
addEventListener('keydown', (e) => { if (e.key === 'Tab') tabbed = true; }, true);
addEventListener('keyup', (e) => { if (e.key === ' ') fitEl.classList.remove('hand'); });
addEventListener('blur', () => fitEl.classList.remove('hand'));
addEventListener('keydown', (e) => {
  if (small() || e.target.closest?.('#io')) return; // the keys of the menu are its own
  if ((e.metaKey || e.ctrlKey) && !e.altKey && ZOOM_KEYS[e.key]) { e.preventDefault(); return zoomTo(ZOOM_KEYS[e.key]); }
  if (e.key === ' ' && !e.target.closest(EDIT) && !(tabbed && e.target.closest('button,a,.obj'))) { // on a button reached with Tab the space bar presses it
    e.preventDefault();
    document.activeElement.blur(); // a button just clicked would be pressed again
    return fitEl.classList.add('hand');
  }
  if (S.offline) return;
  if (e.target.closest(EDIT)) {
    if (e.key === 'Escape' && e.target.isContentEditable) { const id = +e.target.dataset.id; e.target.blur(); elOf(id)?.focus({ preventScroll: true }); } // done writing: the focus stays on the text
    return;
  }
  if (e.key === 'Escape' && app.classList.contains('is-dragging')) return; // track() takes it: the drag is cancelled
  if ((e.key === 'PageDown' || e.key === 'PageUp') && !(e.ctrlKey || e.metaKey || e.altKey)) { // with those it changes tab
    e.preventDefault();
    const p = D.clamp(S.pos + (e.key === 'PageDown' ? 1 : -1), 0, S.pages / 2 - 1);
    if (p !== S.pos && !app.classList.contains('is-dragging')) openSpread(p);
    return;
  }
  const mod = e.metaKey || e.ctrlKey, key = e.key.toLowerCase();
  const at = (e.key === 'Enter' || e.key === ' ') && !mod && e.target.closest?.('#objects .obj'), under = at && S.objs.get(+at.dataset.id);
  if (under && heldBy(under.id)) { e.preventDefault(); return toast(fz.t('conflict.writing', { by: heldBy(under.id) })); }
  if (under) { // Enter: choose it; a text is then written, a photo already chosen moves inside its frame
    e.preventDefault();
    if (isText(under)) { S.pan = null; return startEdit(under, at); }
    S.pan = isPhoto(under) && !isMissing(under) && S.pan !== under.id && S.sel.join() === String(under.id) ? under.id : null;
    S.sel = [under.id];
    return selChanged();
  }
  if (mod && !e.altKey && (key === 'z' || (key === 'y' && MOD !== '⌘'))) { e.preventDefault(); return key === 'y' || e.shiftKey ? redoLast() : undoLast(); }
  if (mod && !e.altKey && !e.shiftKey) {
    if (key === 'd') { e.preventDefault(); if (!e.repeat) paste(copyable()); return; } // never the browser's bookmark
    if (key === 'c' && copyable().length && !wordsChosen()) { e.preventDefault(); return copy(); }
    if (key === 'v' && S.clip.length) { e.preventDefault(); if (!e.repeat) paste(S.clip); return; }
  }
  if (mod && key === 'a') { e.preventDefault(); S.sel = cur().map((o) => o.id); S.pan = null; return selChanged(); }
  if (e.key === 'Escape') { if (S.swap) S.swap = null; else if (S.pan) S.pan = null; else S.sel = []; return selChanged(); } // first out of «Sostituisci» or of the photo, then nothing chosen
  const sel = selObjs();
  if (!sel.length) return;
  if (e.key === 'Backspace' || e.key === 'Delete') { e.preventDefault(); return removeSel(); }
  const d = ARROWS[e.key];
  if (!d) return;
  e.preventDefault();
  const n = (e.shiftKey ? 10 : 1), inside = S.pan && sel[0].id === S.pan, keys = inside ? ['fx', 'fy'] : ['x', 'y'];
  if (arrow.objs.map((o) => o.id).join() !== S.sel.join() || arrow.keys[0] !== keys[0]) flushArrows();
  if (inside) { Object.assign(sel[0], D.panPhoto(sel[0], d[0] * n, d[1] * n)); place(sel[0]); }
  else {
    const c = D.clampMove(D.bbox(sel), d[0] * n, d[1] * n); // arrows never snap
    sel.forEach((o) => { o.x += c.dx; o.y += c.dy; place(o); });
  }
  arrow.objs = sel;
  arrow.keys = keys;
  arrow.claim ||= claim(sel, keys);
  moving(sel);
  clearTimeout(arrow.t);
  arrow.t = setTimeout(flushArrows, 600);
  S.moved ||= !inside;
  redrawLight();
});

// ---- menu of the right button (two fingers or ctrl+click on a Mac) ----
// The same commands as the panel, on the object under the pointer; on the empty page only Incolla.
const menu = Object.assign(document.createElement('div'), { id: 'menu', className: 'menu', hidden: true });
menu.setAttribute('role', 'menu');
app.append(menu);
function menuItems() {
  const sel = selObjs(), o = sel.length === 1 ? sel[0] : null, can = copyable().length;
  const item = (act, label, on = true, key = '') => `<button type="button" role="menuitem" data-act="${act}" aria-disabled="${!on}">${esc(label)}${key ? `<kbd>${key}</kbd>` : ''}</button>`;
  const paste_ = item('paste', t('menu.paste'), !!S.clip.length, KEYS('V'));
  if (!sel.length) return paste_;
  const rule = '<hr>';
  return item('dup', t('insp.dup'), !!can, KEYS('D')) + item('copy', t('menu.copy'), !!can, KEYS('C')) + paste_ + rule
    + item('front', t('insp.front'), !!restacked(true)) + item('back', t('insp.back'), !!restacked(false))
    + (o && isPhoto(o) ? rule + item('swap', t('insp.swap')) + (isMissing(o) ? '' : item('bleed', t('insp.bleed')) + item('whole', t('insp.whole'))) : '')
    + (sel.some(deletable) ? rule + item('remove', t('insp.remove'), true, t('menu.del')) : '');
}
let menuFrom = null; // where the focus goes back
function openMenu(x, y) {
  menuFrom = document.activeElement;
  menu.setAttribute('aria-label', t('menu.label'));
  menu.innerHTML = menuItems();
  menu.hidden = false;
  // 2 px off the pointer: the press that opened it must not end on a command
  menu.style.left = Math.max(8, Math.min(x + 2, innerWidth - menu.offsetWidth - 8)) + 'px';
  menu.style.top = Math.max(8, Math.min(y + 2, innerHeight - menu.offsetHeight - 8)) + 'px';
  ($('[aria-disabled=false]', menu) || $('button', menu)).focus();
}
function closeMenu(refocus) {
  if (menu.hidden) return;
  menu.hidden = true;
  if (refocus && menuFrom?.isConnected) menuFrom.focus({ preventScroll: true });
}
$('#desk').addEventListener('contextmenu', (e) => {
  // while a text is written, and on the bars, the browser's own menu stays
  if (S.offline || small() || app.classList.contains('is-dragging') || e.target.closest('[contenteditable]:not([contenteditable=false]),.dtools,.hint,.live,.reopen')) return;
  e.preventDefault();
  stopWriting();
  const hit = e.target.closest('#objects .obj,.selbox'), id = hit && +hit.dataset.id;
  if (id && heldBy(id)) return toast(fz.t('conflict.writing', { by: heldBy(id) }));
  flushArrows();
  if (!id) S.sel = []; else if (!S.sel.includes(id)) S.sel = [id];
  S.pan = null;
  selChanged();
  const el = id ? elOf(id) : null;
  el?.focus({ preventScroll: true });
  const r = el?.getBoundingClientRect(); // from the keyboard the event has no pointer
  openMenu(e.clientX || r?.left || 0, e.clientY || r?.top || 0);
});
menu.addEventListener('keydown', (e) => {
  if (e.metaKey || e.ctrlKey) return;
  e.stopPropagation(); // the arrows move in the menu, not the objects
  if (e.key === 'Escape' || e.key === 'Tab') { e.preventDefault(); return closeMenu(true); }
  const all = $$('button', menu), at = all.indexOf(document.activeElement);
  const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: all.length - 1 }[e.key];
  if (to === undefined) return;
  e.preventDefault();
  all[(to + all.length) % all.length].focus();
});
addEventListener('pointerdown', (e) => { if (!menu.contains(e.target)) closeMenu(); }, true);
addEventListener('wheel', () => closeMenu(), { capture: true, passive: true });
addEventListener('resize', () => closeMenu());
addEventListener('blur', () => closeMenu());

// ---- start ----
// The issue is gone (deleted by someone, or never there): say so, and a way back to the list.
function showGone() {
  hangup();
  showSmall(t('notfound.title'), t('notfound.text'));
  if (!$('#small a')) $('#small .card').append(Object.assign(document.createElement('a'), { className: 'btn pri', href: '/', textContent: t('common.home') }));
}
function showSmall(title, text) { $('#small h2').textContent = title; $('#small p').textContent = text; $('#small').classList.add('show'); syncInert(); }
// Under the "window too small" card nothing behind it can be reached, with the mouse or the keyboard.
const syncInert = () => ['bar', 'lib', 'desk', 'insp', 'foot'].forEach((id) => ($('#' + id).inert = small()));
// Leaving (tab closed or hidden): what waits for its 600 ms or is being written goes now, by a request that survives the page.
function leaving() {
  S.hiding = true;
  flushArrows();
  stopWriting();
}
// On the page or in the inspector: what was written is saved (or counted as lost) and the text is given back.
function stopWriting() {
  if (S.edit) elOf(S.edit)?.blur();
  if (document.activeElement && writing(document.activeElement)) document.activeElement.blur();
}
addEventListener('pagehide', leaving);
document.addEventListener('visibilitychange', () => { if (document.visibilityState === 'hidden') leaving(); else S.hiding = false; });
fz.ready.then(() => { // the words first: everything below writes them
  $('#desk').setAttribute('aria-label', t('spread.label'));
  initTools();
  const room = () => setPanels({ lib: narrow.matches, insp: narrow.matches });
  room();
  narrow.addEventListener('change', room);
  syncInert();
  addEventListener('resize', syncInert);
  new ResizeObserver(() => { relayout(); syncInert(); }).observe(fitEl);
  document.fonts.addEventListener('loadingdone', () => { cur().filter((o) => !isPhoto(o)).forEach((o) => { const el = elOf(o.id); el && fit(o, el); }); drawOv(); });
  return load().then(startLive);
}).catch((e) => (e.status === 404 ? showGone() : (startLive(), goOffline())));
