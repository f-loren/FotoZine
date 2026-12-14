// The desk: one person lays out the spreads of an issue. The DOM is the one of test/desk-states.html.
// All state lives in S; every change, ours or (later, step 4) the server's, goes through apply().
// Words are in desk-it.js, arithmetic in deskmath.js, how an object looks in page.js (the PDF uses the same).
'use strict';
const D = DeskMath;
const $ = (s, r = document) => r.querySelector(s);
const $$ = (s, r = document) => [...r.querySelectorAll(s)];
const esc = (s) => String(s).replace(/[&<>"']/g, (c) => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const r2 = (v) => Math.round(v * 100) / 100;
const IC = { back: '<path d="M15 18l-6-6 6-6"/>', check: '<path d="M5 12.5l4.5 4.5L19 7.5"/>', undo: '<path d="M9 14L4 9l5-5"/><path d="M4 9h10a6 6 0 0 1 0 12h-3"/>',
  text: '<path d="M5 7V5h14v2M12 5v14M9 19h6"/>', arrow: '<path d="M5 12h14M13 6l6 6-6 6"/>', lock: '<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
  warn: '<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17h.01"/>', info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>', noimg: '<rect x="3" y="4" width="18" height="16" rx="2"/><path d="M3 4l18 16"/>' };
const ic = (n) => `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${IC[n]}</svg>`;

const ID = +(location.pathname.match(/\/numero\/(\d+)/) || [])[1];
const KEY = 'fotozine.desk.' + ID;
const URL_G = `/api/numero/${ID}/gesto`;
const app = $('#app');
const S = { name: '', pages: 16, me: '', objs: new Map(), fin: [], tray: [], others: [], pos: 0, sel: [], guides: true, edit: null, pan: null,
  undo: [], popped: [], moved: false, toast: null, epoch: 0, pending: 0, q: Promise.resolve(), k: 1, inspKey: '' };

// ---- small helpers ----
const src = (file, n) => `/anteprima?f=${encodeURIComponent(file).replace(/'/g, '%27')}&n=${n}`;
const cur = () => [...S.objs.values()].filter((o) => o.spread === S.pos).sort((a, b) => a.z - b.z || a.id - b.id);
const selObjs = () => S.sel.map((id) => S.objs.get(id)).filter((o) => o && o.spread === S.pos);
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

async function api(method, url, body) {
  const r = await fetch(url, { method, headers: body ? { 'Content-Type': 'application/json' } : {}, body: body && JSON.stringify(body) });
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw Object.assign(new Error(j.message || r.status), { status: r.status, body: j });
  return j;
}

// ---- objects on the sheet ----
function missingEl(o) {
  const el = document.createElement('div');
  el.className = 'obj photo missing';
  mm(el, o.x, o.y, o.w, o.h);
  el.setAttribute('role', 'img');
  el.setAttribute('aria-label', t('obj.missingLabel', o.file));
  el.innerHTML = `<b>${esc(t('obj.missing'))}</b><small>${esc(o.file)}</small>`;
  return el;
}
// An unknown kind that has a body (the colophon) is drawn as text; it is never deletable.
function make(o) {
  let el;
  if (isMissing(o)) el = missingEl(o);
  else if (isPhoto(o)) {
    el = drawObject({ ...o, src: src(o.file, 2000) });
    el.setAttribute('role', 'img');
    el.setAttribute('aria-label', t('obj.photo', o.file));
    el.firstChild.onerror = () => { const m = missingEl(o); m.dataset.id = o.id; m.dataset.file = o.file; m._sig = el._sig; el.replaceWith(m); };
  } else el = drawObject({ ...o, kind: 'text', font: o.font || 'serif', size: o.size || 11, body: o.body ?? '' });
  el.dataset.id = o.id;
  if (isPhoto(o)) el.dataset.file = o.file;
  if (!deletable(o)) el.dataset.kind = o.kind;
  el._sig = sig(o);
  return el;
}
// What decides how an object looks; a text's own height is not in it (the text decides that).
const sig = (o) => JSON.stringify(isPhoto(o) ? [o.file, o.x, o.y, o.w, o.h, o.fx, o.fy, o.pw, o.missing] : [o.kind, o.x, o.y, o.w, o.body, o.font, o.size]);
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
  const fresh = [];
  const els = list.map((o) => {
    const el = old.get(o.id);
    old.delete(o.id);
    if (el) { if (el._sig === sig(o)) return el; el.remove(); } // changed: drawn again, the old one goes
    const n = make(o);
    if (!isPhoto(o)) fresh.push([o, n]);
    return n;
  });
  old.forEach((el) => el.remove());
  let ref = box.firstChild;
  for (const el of els) { if (ref === el) ref = ref.nextSibling; else box.insertBefore(el, ref); }
  fresh.forEach(([o, el]) => fit(o, el)); // measured once attached
  $$('.obj', box).forEach((el) => el.classList.toggle('pan', +el.dataset.id === S.pan));
}
// A fast update while dragging: no rebuild.
function place(o) {
  const el = elOf(o.id);
  if (!el) return;
  mm(el, o.x, o.y, o.w, o.h);
  if (isText(o)) fit(o, el);
  else if (!isMissing(o)) { const c = coverPhoto(o), im = el.firstChild; mm(im, c.x, c.y, c.w, c.h); }
  el._sig = sig(o);
}

// ---- layout of the stage ----
function layout() {
  const f = $('#fit'), { sw, sh, s } = D.fitStage(f.clientWidth, f.clientHeight), st = $('#stage');
  st.style.setProperty('--sw', sw.toFixed(2) + 'px');
  st.style.setProperty('--sh', sh.toFixed(2) + 'px');
  st.style.setProperty('--s', s.toFixed(5));
  S.k = sw / D.SPREAD_W || 1;
}

// ---- overlay: pixels, never scaled ----
const GUIDES = () => `<i class="gd gd-bleed"></i><i class="gd gd-safe l"></i><i class="gd gd-safe r"></i><i class="gd gd-fold"></i><span class="gd gd-l b">${esc(t('guide.bleed'))}</span><span class="gd gd-l f">${esc(t('guide.fold'))}</span><span class="gd gd-l s">${esc(t('guide.safe'))}</span>`;
function drawOv(hits = [], marq = null) {
  const sel = S.edit ? [] : selObjs(), k = S.k, W = D.SPREAD_W * k;
  let h = S.guides ? GUIDES() : '';
  if (marq) h += `<span class="marq" style="${css({ left: marq.x * k, top: marq.y * k, width: marq.w * k, height: marq.h * k })}"></span>`;
  if (sel.length === 1) {
    const o = sel[0], b = px(o), hd = isPhoto(o) ? ['nw', 'ne', 'sw', 'se', 'n', 's', 'w', 'e'] : isText(o) ? ['w', 'e'] : [];
    h += `<span class="selbox" data-id="${o.id}" style="${css(b)}">${hd.map((d) => `<i data-h="${d}"></i>`).join('')}</span>`;
    const p = ppiOf(o);
    if (p) h += `<span class="badge" style="right:${(W - b.left - b.width + 10).toFixed(1)}px;top:${(b.top + 10).toFixed(1)}px"><i class="dot ${D.level(p)}"></i>${p} ppi</span>`;
  } else sel.forEach((o) => { h += `<span class="selbox multi" data-id="${o.id}" style="${css(px(o))}"></span>`; });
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
  const l = D.label(S.pos, S.pages), people = [S.me, ...S.others].slice(0, 4);
  $('#bar').innerHTML = `<div class="grp"><a class="back" href="/" aria-label="${esc(t('bar.back'))}">${ic('back')}</a><span class="ttl" title="${esc(S.name)}">${esc(S.name)}</span><span class="sub" id="spread-name">${esc(l.cover ? t('spread.cover') : t('spread.pages', l.a, l.b))}</span></div>
<nav class="grp mid" aria-label="${esc(t('bar.steps'))}"><ol class="steps"><li class="done"><a href="/numero/${ID}/foto"><b>${ic('check')}</b>${esc(t('bar.photos'))}</a></li><li class="sep"></li><li class="now"><a href="/numero/${ID}/scrivania" aria-current="step"><b>2</b>${esc(t('bar.layout'))}</a></li><li class="sep"></li><li><a href="/numero/${ID}/esporta"><b>3</b>${esc(t('bar.export'))}</a></li></ol></nav>
<div class="grp end"><span class="people" id="people">${people.map((n, i) => `<span class="av p${i ? 1 + ((i - 1) % 2) : 0}" title="${esc(n)}">${esc(D.initials(n))}</span>`).join('')}${S.others.length > 3 ? `<span class="av more">+${S.others.length - 3}</span>` : ''}</span><a class="btn" href="/numero/${ID}/esporta">${esc(t('bar.export'))}${ic('arrow')}</a></div>`;
}
function initTools() {
  $('#tools').innerHTML = `<button class="btn" type="button" data-act="undo">${ic('undo')}${esc(t('tools.undo'))}</button><button class="sw" type="button" role="switch" aria-checked="true" data-act="guides">${esc(t('tools.guides'))}<i></i></button><button class="btn end" type="button" data-act="finish" aria-pressed="false">${ic('lock')}${esc(t('tools.finish'))}</button>`;
  const slots = { margine: [[12, 10, 26, 66], [62, 10, 26, 66]], vivo: [[50, 0, 50, 100], [6, 76, 30, 4, 't']], due: [[5, 8, 40, 41], [5, 51, 40, 41], [62, 10, 26, 66]], testo: [[7, 12, 36, 6], [7, 28, 36, 30, 't'], [62, 10, 26, 66]] };
  $('#lib').innerHTML = `<button class="btn pri wide" type="button" data-act="add-text">${ic('text')}${esc(t('lib.addText'))}</button><h2 class="h3" id="tray-title"></h2><p class="note small">${esc(t('lib.trayHelp'))}</p><div class="lib-g" id="tray"></div><h2 class="h3">${esc(t('lib.models'))}</h2>
<div class="models" id="models">${Object.entries(slots).map(([m, l]) => `<button class="tpl" type="button" data-act="model" data-model="${m}" aria-label="${esc(t('model.' + m + 'L'))}"><span class="sp2">${l.map(([x, y, w, h, c]) => `<i${c ? ` class="${c}"` : ''} style="left:${x}%;top:${y}%;width:${w}%;height:${h}%"></i>`).join('')}</span>${esc(t('model.' + m))}</button>`).join('')}</div>`;
  $('#lib').setAttribute('aria-label', t('lib.label'));
  $('#small h2').textContent = t('small.title');
  $('#small p').textContent = t('small.text');
}
function drawTools() {
  $('[data-act=undo]').disabled = !S.undo.length;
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
      ? `<button class="tt missing" type="button" data-file="${esc(f.file)}" aria-label="${esc(t('tray.missingLabel', f.file))}">${ic('noimg')}${esc(t('tray.missing'))}</button>`
      : `<button class="tt" type="button" data-file="${esc(f.file)}"><img src="${esc(src(f.file, 400))}" alt="" draggable="false" loading="lazy" decoding="async"></button>`).join('')
      : `<p class="note small" style="grid-column:1/-1">${esc(t('lib.empty'))}</p>`;
  }
  $$('.tt', box).forEach((b) => { // counts change with every gesture: update in place
    const f = b.dataset.file, n = b.classList.contains('missing') ? 0 : used(f); // the count would sit on the label of a missing one
    let c = $('.cnt', b);
    if (n && !c) { c = document.createElement('span'); c.className = 'cnt'; b.append(c); }
    if (c) n ? (c.textContent = n) : c.remove();
    if (!b.classList.contains('missing')) b.setAttribute('aria-label', n ? t(n === 1 ? 'tray.used1' : 'tray.usedN', f, n) : t('tray.photo', f));
  });
}

// ---- inspector ----
const field = (f, label) => `<div class="fld"><label class="lbl" for="f-${f}">${esc(label)}</label><span class="unit"><input class="inp" id="f-${f}" data-field="${f}" inputmode="decimal" autocomplete="off"><em>${esc(t('insp.mm'))}</em></span></div>`;
const removeBtn = (ghost) => `<button class="btn${ghost ? ' ghost' : ''}" type="button" data-act="remove">${esc(t('insp.remove'))}</button>`;
function inspHtml(mode, o) {
  if (mode === 'many') return `<h2 class="h3" id="i-h"></h2><p class="note">${esc(t('insp.manyHelp'))}</p><div class="acts col">${removeBtn()}</div>`;
  if (mode === 'photo' || mode === 'missing') return `<h2 class="h3">${esc(t('insp.photo'))}</h2><div class="sema" id="semaforo"></div>${mode === 'missing' ? '' :
    `<div class="dims">${field('x', t('insp.x'))}${field('y', t('insp.y'))}${field('w', t('insp.w'))}${field('h', t('insp.h'))}</div><div class="acts col"><button class="btn" type="button" data-act="bleed">${esc(t('insp.bleed'))}</button><button class="btn" type="button" data-act="whole">${esc(t('insp.whole'))}</button>${removeBtn(true)}</div>`}${mode === 'missing' ? `<div class="acts col">${removeBtn(true)}</div>` : ''}<p class="note small"><span class="fname" id="i-file"></span></p>`;
  if (mode === 'text') return `<h2 class="h3">${esc(t('insp.text'))}</h2><div class="fld"><span class="lbl">${esc(t('insp.font'))}</span><div class="pair"><button class="chip" type="button" data-act="font" data-font="serif">${esc(t('insp.fontSerif'))}</button><button class="chip" type="button" data-act="font" data-font="sans">${esc(t('insp.fontSans'))}</button></div></div>
<div class="fld"><span class="lbl">${esc(t('insp.size'))}</span><div class="opts">${[9, 11, 30].map((n) => `<button class="chip" type="button" data-act="size" data-size="${n}"><span>${esc(t('insp.size' + n))}</span><span>${esc(t('insp.pt', n))}</span></button>`).join('')}</div></div>
<div class="fld"><label class="lbl" for="f-body">${esc(t('insp.body'))}</label><textarea id="f-body" data-field="body" rows="4" maxlength="5000"></textarea></div><div class="acts col">${removeBtn(true)}</div>`;
  if (mode === 'other') return `<h2 class="h3">${esc(t('insp.colophon'))}</h2><p class="note">${esc(t('insp.colophonHelp'))}</p>`;
  const keys = ['click', 'drag', 'arrows', 'undo', 'del'].map((n) => `<dt>${esc(t('keys.' + n))}</dt><dd>${esc(t('keys.' + n + 'D'))}</dd>`).join('');
  return `<h2 class="h3" id="i-h"></h2><p class="note" id="i-note"></p><div class="sema" id="semaforo" hidden></div><dl class="keys">${keys}</dl>`;
}
const semaHtml = (lv, b, d) => `<i class="dot ${lv}"></i><span><b>${esc(b)}</b> ${esc(d)}</span>`;
function drawInsp() {
  const sel = selObjs(), all = cur(), o = sel[0];
  const mode = sel.length > 1 ? 'many' : !o ? 'none' : isMissing(o) ? 'missing' : isPhoto(o) ? 'photo' : isText(o) ? 'text' : 'other';
  const key = mode + (mode === 'none' ? !!all.length : '') + (o ? o.id : '');
  const box = $('#insp');
  if (key !== S.inspKey) { S.inspKey = key; box.innerHTML = inspHtml(mode, o); }
  const set = (sel2, v) => { const e = $(sel2, box); if (e && e !== document.activeElement) e.value = v; };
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
    if (mode === 'photo') ['x', 'y', 'w', 'h'].forEach((f) => set(`[data-field=${f}]`, D.fmt(o[f])));
    $('#i-file').textContent = t('insp.file', o.file);
  } else if (mode === 'text') {
    $$('[data-font]', box).forEach((b) => b.setAttribute('aria-pressed', b.dataset.font === o.font));
    $$('[data-size]', box).forEach((b) => b.setAttribute('aria-pressed', +b.dataset.size === o.size));
    set('#f-body', o.body);
  }
}

// ---- strip of all spreads ----
function drawStrip() {
  const lay = (pos) => [...S.objs.values()].filter((o) => o.spread === pos).sort((a, b) => a.z - b.z || a.id - b.id).map((o) => {
    const pos2 = `left:${(o.x / 2.96).toFixed(2)}%;top:${(o.y / 2.1).toFixed(2)}%;width:${(o.w / 2.96).toFixed(2)}%;height:${(o.h / 2.1).toFixed(2)}%`;
    return isPhoto(o) ? `<span class="mp" style="${pos2}${isMissing(o) ? '' : `;background:url('${src(o.file, 400)}') ${(o.fx * 100).toFixed(0)}% ${(o.fy * 100).toFixed(0)}%/cover`}"></span>` : `<span class="mt" style="${pos2}"></span>`;
  }).join('');
  let h = `<span class="strip-h"><b>${esc(t('strip.title'))}</b>${esc(t('strip.sub', S.pages))}</span>`;
  for (let i = 0; i < S.pages / 2; i++) {
    const fin = !!S.fin[i], fix = needsFix(i), who = S.others.filter((p) => p.pos === i);
    h += `<button class="mini${i === S.pos ? ' on' : ''}" type="button" data-act="spread" data-spread="${i}" aria-label="${esc(spreadLabel(i) + (fin ? t('strip.done') : '') + (fix ? t('strip.fix') : ''))}"${i === S.pos ? ' aria-current="true"' : ''}><span class="pp"><span class="pg"></span><span class="pg"></span><span class="lay">${lay(i)}</span><i class="fold"></i>${who.length ? `<span class="who">${who.map((p) => `<span class="av sm p1" title="${esc(p.name)}">${esc(D.initials(p.name))}</span>`).join('')}</span>` : ''}${fin || fix ? `<span class="ics">${fin ? `<span class="ic" title="${esc(t('strip.finished'))}">${ic('lock')}</span>` : ''}${fix ? `<span class="ic w" title="${esc(t('strip.warn'))}">${ic('warn')}</span>` : ''}</span>` : ''}</span><span class="mini-l">${esc(spreadLabel(i))}</span></button>`;
  }
  const strip = $('#strip'), left = strip.scrollLeft;
  strip.innerHTML = h;
  strip.scrollLeft = left;
  const on = $('.mini.on', strip);
  if (on && (on.offsetLeft < strip.scrollLeft || on.offsetLeft + on.offsetWidth > strip.scrollLeft + strip.clientWidth)) strip.scrollLeft = on.offsetLeft - strip.clientWidth / 2;
}

// ---- hint and short notices ----
let toastTimer;
function toast(msg, undo) {
  S.toast = { msg, undo };
  clearTimeout(toastTimer);
  toastTimer = setTimeout(() => { S.toast = null; drawHint(); }, undo ? 6000 : 4000);
  drawHint();
}
function hintText() {
  const sel = selObjs(), all = cur();
  if (S.edit) return t('hint.editing');
  if (S.pan) return t('hint.pan');
  if (sel.length > 1) return t('hint.many');
  if (sel.length) return isPhoto(sel[0]) ? t('hint.arrows') : t('hint.textSel');
  if (!all.some(isPhoto)) return S.tray.length ? t('hint.drag') : t('hint.noTray');
  if (!S.moved) return t('hint.move');
  return all.some(isText) ? t('hint.done') : t('hint.addText');
}
function drawHint() {
  const h = $('#hint'), m = S.toast;
  h.className = m ? 'hint toast' : 'hint';
  h.innerHTML = `${ic('info')}<span>${esc(m ? m.msg : hintText())}</span>${m && m.undo ? `<button class="btn" type="button" data-act="toast-undo">${esc(t('toast.undo'))}</button>` : ''}`;
}

function redraw() {
  drawBar(); drawTools(); drawTray(); drawObjects(); drawOv(); drawInsp(); drawStrip(); drawHint();
}
// While dragging only what moves is redrawn.
const redrawLight = () => { drawOv(); drawInsp(); drawHint(); };
const selChanged = () => { drawObjects(); redrawLight(); }; // the pan mode lives on the objects

// ---- state in, state out ----
async function load(first) {
  const j = await api('GET', `/api/numero/${ID}`);
  S.name = j.name; S.pages = j.pages; S.me = j.me.name; S.tray = j.tray; S.objs = new Map(); S.fin = [];
  j.spreads.forEach((sp) => { S.fin[sp.pos] = sp.finished; sp.objects.forEach((o) => S.objs.set(o.id, o)); });
  if (first) { const p = +localStorage.getItem(KEY); S.pos = Number.isInteger(p) && p >= 0 && p < S.pages / 2 ? p : 0; }
  S.sel = S.sel.filter((id) => S.objs.has(id));
  S.edit = null;
  redraw();
}

// One place where a change from the server lands (our own answer now; other people's changes in step 4).
// own = the answer to our gesture: if more of our gestures are still waiting, their drawing is ahead of this
// answer, so only the version is taken from it.
function apply(r, own) {
  const ahead = own && S.pending > 1;
  for (const { before, after } of r.changes) {
    const c = S.objs.get((after || before).id);
    if (!after) S.objs.delete(before.id);
    else if (c && ahead) Object.assign(c, { version: after.version, by: after.by });
    else if (c) Object.assign(c, after);
    else S.objs.set(after.id, { ...after });
  }
  for (const f of r.finished || []) S.fin[f.spread] = f.value;
  S.sel = S.sel.filter((id) => S.objs.has(id));
  redraw();
}

// Gestures are sent one at a time, in order; build() runs when its turn comes, so it sees the versions
// the earlier answers brought. Any failure reloads the state and drops what was still waiting.
function save(build, { undo = true, then, url = URL_G } = {}) {
  const ep = S.epoch;
  S.pending++;
  app.dataset.busy = 1;
  S.q = S.q.then(async () => {
    try {
      if (ep !== S.epoch) return;
      const body = build();
      if (!body) return;
      const r = await api('POST', url, body);
      if (ep !== S.epoch) return;
      apply(r, true);
      if (undo && r.changes.length) { S.undo.push({ changes: r.changes }); S.undo = S.undo.slice(-50); drawTools(); }
      then?.(r);
    } catch (e) {
      S.epoch++;
      S.popped = [];
      try { await load(); toast(e.status === 409 ? e.body.message : t('toast.saveFail')); } catch { toast(t('toast.loadFail')); }
    } finally {
      if (!--S.pending) delete app.dataset.busy;
    }
  });
}
const put = (o) => ({ op: 'put', obj: D.fields(o), ifVersion: o.version });
// The objects were already changed on screen; send them as one gesture.
function commit(objs) {
  flushArrows();
  objs.forEach((o) => ['x', 'y', 'w', 'h'].forEach((f) => (o[f] = r2(o[f]))));
  save(() => { const ops = objs.filter((o) => S.objs.get(o.id) === o).map(put); return ops.length && { ops }; });
  redraw();
}
// Creating waits for the server (it gives the id); the new object is chosen when it arrives.
function create(o) {
  const spread = S.pos;
  save(() => ({ ops: [{ op: 'put', obj: { ...o, spread } }] }), { then: (r) => { S.sel = [r.changes[0].after.id]; redraw(); } });
}
function undoLast() {
  flushArrows();
  const e = S.undo.pop();
  if (!e) return toast(t('toast.nothing'));
  S.popped.push(e);
  save(() => ({ ops: D.inverse(e.changes) }), { undo: false, then: (r) => { S.popped = S.popped.filter((x) => x !== e); D.patchVersions([...S.undo, ...S.popped], r.changes); } });
  drawTools();
}
function removeSel() {
  const objs = selObjs().filter(deletable);
  if (!objs.length) return;
  flushArrows();
  objs.forEach((o) => S.objs.delete(o.id));
  S.sel = [];
  S.pan = null;
  save(() => ({ ops: objs.map((o) => ({ op: 'del', id: o.id, ifVersion: o.version })) }));
  redraw();
  toast(objs.length > 1 ? t('toast.removedN') : t(isPhoto(objs[0]) ? 'toast.removedPhoto' : 'toast.removedText'), true);
}

// ---- arrows: pressed within 600 ms of each other they are one gesture ----
const arrow = { t: 0, objs: [] };
function flushArrows() {
  if (!arrow.t) return;
  clearTimeout(arrow.t);
  arrow.t = 0;
  commit(arrow.objs);
}

// ---- pointer ----
const pt = (e) => { const r = $('#stage').getBoundingClientRect(), k = r.width / D.SPREAD_W; return { x: (e.clientX - r.left) / k, y: (e.clientY - r.top) / k }; };
function track(move, up) {
  const end = (e) => { removeEventListener('pointermove', move); removeEventListener('pointerup', end); removeEventListener('pointercancel', end); app.classList.remove('is-dragging'); up(e); };
  app.classList.add('is-dragging');
  addEventListener('pointermove', move);
  addEventListener('pointerup', end);
  addEventListener('pointercancel', end);
}
const far = (a, b, n) => Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) >= n;

function startMove(e, o) {
  e.preventDefault();
  const s = pt(e), sel = selObjs(), o0 = sel.map((i) => [i.x, i.y]), b0 = D.bbox(sel), ls = D.snapLines(cur().filter((i) => !S.sel.includes(i.id)));
  let moved = false;
  track((ev) => {
    if (!moved && !far(ev, e, 3)) return;
    moved = true;
    const p = pt(ev);
    let dx = p.x - s.x, dy = p.y - s.y;
    const sn = D.snapBox({ ...b0, x: b0.x + dx, y: b0.y + dy }, ls, S.k);
    ({ dx, dy } = D.clampMove(b0, dx + sn.dx, dy + sn.dy));
    sel.forEach((i, n) => { i.x = o0[n][0] + dx; i.y = o0[n][1] + dy; place(i); });
    drawOv(sn.hits); drawInsp();
  }, () => {
    if (moved) { S.moved = true; commit(sel); } else if (S.sel.length > 1 && !(e.shiftKey || e.metaKey || e.ctrlKey)) { S.sel = [o.id]; selChanged(); } else drawOv();
  });
}
function startResize(e, handle) {
  e.preventDefault();
  const o = selObjs()[0], o0 = { x: o.x, y: o.y, w: o.w, h: o.h }, ls = D.snapLines(cur().filter((i) => i !== o));
  let moved = false;
  track((ev) => {
    moved = true;
    const r = D.resizeBox(o0, handle, pt(ev), ls, S.k, o.kind);
    Object.assign(o, r.box);
    place(o);
    drawOv(r.hits); drawInsp();
  }, () => { if (moved) { S.moved = true; commit([o]); } else drawOv(); });
}
function startPan(e, o) {
  e.preventDefault();
  const s = pt(e), o0 = { ...o };
  let moved = false;
  track((ev) => { const p = pt(ev); moved = true; Object.assign(o, D.panPhoto(o0, p.x - s.x, p.y - s.y)); place(o); }, () => moved && commit([o]));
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
  }, () => { if (!m) S.sel = base; selChanged(); });
}
let justDragged = false;
function startTray(e, tt) {
  e.preventDefault();
  const f = trayOf(tt.dataset.file);
  if (!f || f.missing) return;
  let g = null;
  track((ev) => {
    if (!g && !far(ev, e, 4)) return;
    if (!g) { g = document.createElement('div'); g.className = 'drag-ph'; g.innerHTML = `<img src="${esc(src(f.file, 400))}" alt="">`; document.body.append(g); tt.classList.add('is-dragging'); }
    g.style.left = ev.clientX - 48 + 'px';
    g.style.top = ev.clientY - 32 + 'px';
  }, (ev) => {
    if (!g) return;
    g.remove();
    tt.classList.remove('is-dragging');
    justDragged = true;
    setTimeout(() => (justDragged = false));
    const r = $('#stage').getBoundingClientRect();
    if (ev.clientX < r.left || ev.clientX > r.right || ev.clientY < r.top || ev.clientY > r.bottom) return toast(t('toast.dropHere'));
    const p = pt(ev);
    addPhoto(f, p.x, p.y, f.pw >= f.ph ? 70 : 50);
  });
}
// The frame has the photo's proportions and its centre at (cx, cy); the centre stays on the sheet.
function addPhoto(f, cx, cy, w) {
  const h = (w * f.ph) / f.pw;
  create({ kind: 'photo', file: f.file, x: r2(D.clamp(cx, 0, D.SPREAD_W) - w / 2), y: r2(D.clamp(cy, 0, D.PAGE_H) - h / 2), w, h: r2(h), fx: 0.5, fy: 0.5 });
}

app.addEventListener('pointerdown', (e) => {
  if (e.button || $('#small').offsetParent) return;
  flushArrows();
  const g = e.target;
  if (!g.closest('input,textarea,[contenteditable=true]') && document.activeElement !== document.body) document.activeElement.blur();
  if (g.closest('.tt')) return startTray(e, g.closest('.tt'));
  if (g.closest('.selbox i')) return startResize(e, g.closest('.selbox i').dataset.h);
  if (g.closest('.dtools,.hint,.live,button,a')) return;
  const el = g.closest('#objects .obj');
  if (el) {
    const o = S.objs.get(+el.dataset.id);
    if (!o || el.isContentEditable) return;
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
  if (!o) return;
  if (isPhoto(o) && !isMissing(o)) { S.pan = S.pan === o.id ? null : o.id; S.sel = [o.id]; drawObjects(); redrawLight(); }
  else if (isText(o)) startEdit(o, el);
});
function startEdit(o, el) {
  S.edit = o.id; S.sel = [o.id]; S.pan = null;
  el.contentEditable = 'true';
  el.spellcheck = false;
  el.style.height = 'auto';
  el.focus();
  getSelection().selectAllChildren(el);
  redrawLight();
  el.addEventListener('blur', () => {
    const body = Array.from(el.innerText.replace(/\n$/, '') || t('text.placeholder')).slice(0, 5000).join('');
    S.edit = null;
    el.contentEditable = 'false';
    const changed = body !== o.body;
    o.body = body;
    if (changed) { drawObjects(); commit([o]); } else { fit(o, el); redrawLight(); }
  }, { once: true });
}
app.addEventListener('paste', (e) => {
  if (!e.target.isContentEditable) return;
  e.preventDefault();
  document.execCommand('insertText', false, e.clipboardData.getData('text/plain'));
});

// ---- buttons ----
const ACT = {
  undo: undoLast,
  'toast-undo': () => { S.toast = null; undoLast(); },
  guides: () => { S.guides = !S.guides; drawTools(); drawOv(); },
  finish: () => { const spread = S.pos, value = !S.fin[spread]; S.fin[spread] = value; save(() => ({ ops: [{ op: 'finished', spread, value }] }), { undo: false }); drawTools(); drawStrip(); },
  'add-text': () => {
    const o = { kind: 'text', x: 20, y: 168, w: 108, h: 5, body: t('text.placeholder'), font: 'serif', size: 11 };
    o.h = measureText(o);
    create(o);
  },
  remove: removeSel,
  bleed: () => { const o = selObjs()[0]; Object.assign(o, D.bleedBox(o)); place(o); commit([o]); },
  whole: () => { const o = selObjs()[0]; Object.assign(o, D.wholeBox(o), { fx: 0.5, fy: 0.5 }); place(o); commit([o]); },
  size: (b) => { const o = selObjs()[0]; o.size = +b.dataset.size; drawObjects(); commit([o]); },
  font: (b) => { const o = selObjs()[0]; o.font = b.dataset.font; drawObjects(); commit([o]); },
  model: (b) => { const spread = S.pos; S.sel = []; save(() => ({ spread, model: b.dataset.model, lang: LANG }), { url: `/api/numero/${ID}/modello`, then: () => toast(t('toast.model'), true) }); },
  spread: (b) => openSpread(+b.dataset.spread),
};
function openSpread(pos) {
  flushArrows();
  if (document.activeElement !== document.body) document.activeElement.blur();
  S.pos = pos; S.sel = []; S.pan = null;
  localStorage.setItem(KEY, pos);
  redraw();
}
app.addEventListener('click', (e) => {
  const b = e.target.closest('[data-act]');
  if (b && !b.disabled) { flushArrows(); return ACT[b.dataset.act]?.(b); }
  const tt = e.target.closest('.tt');
  if (tt && !justDragged && !tt.classList.contains('missing')) { // a click puts the photo in the middle of the left or right page
    const f = trayOf(tt.dataset.file), n = cur().filter(isPhoto).length;
    addPhoto(f, n % 2 ? 222 : 74, 105, f.pw >= f.ph ? 88 : 65);
  }
});

// ---- inspector fields ----
$('#insp').addEventListener('change', (e) => {
  const f = e.target.dataset.field, o = selObjs()[0];
  if (!f || !o) return;
  if (f === 'body') { if (e.target.dataset.dirty) { delete e.target.dataset.dirty; commit([o]); } return; }
  const v = D.parse(e.target.value), box = { x: o.x, y: o.y, w: o.w, h: o.h, [f]: v };
  const bad = Number.isNaN(v) ? 'num' : D.checkBox(box);
  e.target.toggleAttribute('aria-invalid', !!bad);
  e.target.closest('.fld').querySelector('.err')?.remove();
  if (bad) { const m = document.createElement('span'); m.className = 'err'; m.textContent = t({ num: 'insp.errNum', size: 'insp.errSize', out: 'insp.errOut' }[bad]); e.target.closest('.fld').append(m); return; }
  if (v === o[f]) return drawInsp();
  Object.assign(o, box);
  S.moved = true;
  place(o);
  commit([o]);
});
$('#insp').addEventListener('input', (e) => {
  const o = selObjs()[0];
  if (e.target.dataset.field !== 'body' || !o) return;
  o.body = e.target.value;
  e.target.dataset.dirty = 1;
  drawObjects(); drawOv(); drawStrip();
});

// ---- keyboard ----
const ARROWS = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] };
addEventListener('keydown', (e) => {
  if (e.target.closest('input,textarea,[contenteditable=true]')) { if (e.key === 'Escape' && e.target.isContentEditable) e.target.blur(); return; }
  const mod = e.metaKey || e.ctrlKey, key = e.key.toLowerCase();
  if (mod && key === 'z' && !e.shiftKey) { e.preventDefault(); return undoLast(); }
  if (mod && key === 'a') { e.preventDefault(); S.sel = cur().map((o) => o.id); return selChanged(); }
  if (e.key === 'Escape') { S.sel = []; S.pan = null; return selChanged(); }
  const sel = selObjs();
  if (!sel.length) return;
  if (e.key === 'Backspace' || e.key === 'Delete') { e.preventDefault(); return removeSel(); }
  const d = ARROWS[e.key];
  if (!d) return;
  e.preventDefault();
  if (arrow.objs.map((o) => o.id).join() !== S.sel.join()) flushArrows();
  const n = (e.shiftKey ? 10 : 1), b = D.bbox(sel), c = D.clampMove(b, d[0] * n, d[1] * n); // arrows never snap
  sel.forEach((o) => { o.x += c.dx; o.y += c.dy; place(o); });
  arrow.objs = sel;
  clearTimeout(arrow.t);
  arrow.t = setTimeout(flushArrows, 600);
  S.moved = true;
  redrawLight();
});

// ---- start ----
function showSmall(title, text) { $('#small h2').textContent = title; $('#small p').textContent = text; $('#small').classList.add('show'); }
initTools();
layout();
new ResizeObserver(() => { layout(); drawOv(); }).observe($('#fit'));
document.fonts.addEventListener('loadingdone', () => { cur().filter((o) => !isPhoto(o)).forEach((o) => { const el = elOf(o.id); el && fit(o, el); }); drawOv(); });
load(true).catch((e) => (e.status === 404 ? showSmall(t('notfound.title'), t('notfound.text')) : toast(t('toast.loadFail'))));
