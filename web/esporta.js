'use strict';
// The Esporta screen (SPEC, section 8): what to fix, where to print, the PDF.
// Every word comes from web/i18n/<lang>.json, the files the server reads too;
// data from the server goes in with textContent, never as HTML.
// shortcut: the small t() and the language menu below stand in until the shared web/i18n.js (fz.t) is merged; then use that and delete these.

const LANGS = ['it', 'en'];
// Where the other screens live. shortcut: guessed paths, align them with the routes of the other screens when they are merged.
const ROUTES = {
  issues: '/',
  photos: id => `/issues/${id}/photos`,
  desk: (id, spread, object) => `/issues/${id}/desk?spread=${spread}` + (object ? `&object=${object}` : ''),
};

const $ = id => document.getElementById(id);
const issueId = location.pathname.match(/\/issues\/(\d+)\//)?.[1];
let lang, strings = {}, data = null, kind = 'home', busy = false, result = null, loadError = null;
const typed = new Map(); // author names typed but not saved yet, by file: a redraw must not lose them

function pickLang() {
  const c = document.cookie.match(/(?:^|; )lang=(it|en)(?:;|$)/);
  if (c) return c[1];
  for (const l of navigator.languages || []) {
    const short = l.slice(0, 2).toLowerCase();
    if (LANGS.includes(short)) return short;
  }
  return 'it';
}

const t = (key, vars = {}) =>
  (strings[key] ?? key).replace(/\{(\w+)\}/g, (m, k) => (k in vars ? vars[k] : m));

async function setLang(l, chosen) {
  lang = l;
  if (chosen) document.cookie = `lang=${l}; path=/; max-age=31536000; samesite=lax`; // the server answers in the same language; only a choice is kept, so a later change of browser language still counts
  strings = await (await fetch(`/web/i18n/${l}.json`)).json();
  document.documentElement.lang = l;
  for (const b of document.querySelectorAll('.lang')) b.setAttribute('aria-pressed', b.dataset.lang === l);
  for (const e of document.querySelectorAll('[data-i18n]')) e.textContent = t(e.dataset.i18n);
  for (const e of document.querySelectorAll('[data-i18n-label]')) e.setAttribute('aria-label', t(e.dataset.i18nLabel));
  render();
}

function el(tag, cls, text) {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  if (text != null) e.textContent = text;
  return e;
}

const ICON_ARROW = '<path d="M5 12h14M13 6l6 6-6 6"/>';
const ICON_CHECK = '<path d="M5 12.5l4.5 4.5L19 7.5"/>';
function icon(paths) {
  const s = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
  s.setAttribute('viewBox', '0 0 24 24');
  s.setAttribute('aria-hidden', 'true');
  s.innerHTML = paths; // a constant of this file
  return s;
}

// The pages of the booklet, as the server puts them on the A4 faces: with 16
// pages sheet 1 is 16 | 1 and 2 | 15 (the same rule as bookletOrder in export.go).
function sheets(n) {
  const out = [];
  for (let s = 0; s < n / 4; s++) out.push({ front: [n - 2 * s, 1 + 2 * s], back: [2 + 2 * s, n - 1 - 2 * s] });
  return out;
}

function render() {
  if (!data) return renderLoadError();
  const { issue, problems } = data;
  document.title = `${t('esporta.title')} · ${issue.name}`;
  $('issue-name').textContent = issue.name;
  $('issue-name').title = issue.name;
  $('back').href = ROUTES.issues;
  $('step-photos').href = ROUTES.photos(issue.id);
  $('step-desk').href = ROUTES.desk(issue.id, 0);
  $('note-home').textContent = t('esporta.opt.home.note', { sheets: issue.pages / 4 });
  $('note-shop').textContent = t('esporta.opt.shop.note', { pages: issue.pages });
  renderList(problems);
  renderSide();
}

// What depends on the kind and on the export: it can change without redrawing the list, which holds what the person is typing.
function renderSide() {
  renderImposition(data.issue.pages);
  renderResult();
  setGo();
}

function renderLoadError() {
  const list = $('fix-list');
  if (loadError === 'notfound') return list.replaceChildren(el('p', 'li err', t('error.issue_not_found')));
  if (loadError !== 'failed') return;
  const li = el('div', 'li');
  const retry = el('button', 'btn', t('esporta.retry'));
  retry.addEventListener('click', load);
  li.append(el('span', 'what err', t('esporta.load_failed')), retry);
  list.replaceChildren(li);
}

function problemText(p) {
  const k = 'esporta.problem.' + p.kind;
  return t(k, { ppi: p.ppi, file: p.file });
}

function renderList(problems) {
  const list = $('fix-list');
  list.replaceChildren();
  $('fix-count').hidden = problems.length === 0;
  $('fix-count').textContent = problems.length;
  if (problems.length === 0) {
    const li = el('div', 'li');
    li.append(el('i', 'dot ok'), el('span', 'what', t('esporta.fix.none')));
    list.append(li);
    return;
  }
  const names = el('datalist');
  names.id = 'authors';
  for (const n of data.authors) names.append(Object.assign(el('option'), { value: n }));
  list.append(names);
  for (const p of problems) {
    const li = el('div', 'li');
    const what = el('span', 'what');
    what.append(el('b', null, t('esporta.page', { n: p.page })), ': ' + problemText(p));
    if (p.file && (p.kind === 'photo_limit' || p.kind === 'photo_no' || p.kind === 'damaged')) what.append(el('span', 'file', p.file));
    const acts = el('span', 'acts');
    if (p.kind === 'no_author') acts.append(authorForm(p));
    const go = el('a', 'btn ghost', t('esporta.go_to_page'));
    go.href = ROUTES.desk(data.issue.id, p.spread, p.object);
    go.append(icon(ICON_ARROW));
    acts.append(go);
    li.append(el('i', 'dot ' + p.level), what, acts);
    list.append(li);
  }
}

function authorForm(p) {
  const form = el('form', 'author');
  const input = el('input');
  Object.assign(input, { type: 'text', maxLength: 80, placeholder: t('esporta.author.placeholder'), autocomplete: 'off' });
  input.value = typed.get(p.file) || '';
  input.addEventListener('input', () => typed.set(p.file, input.value));
  input.setAttribute('list', 'authors');
  input.setAttribute('aria-label', t('esporta.author.label', { file: p.file }));
  const save = el('button', 'btn', t('esporta.author.save'));
  save.type = 'submit';
  const err = el('span', 'err');
  err.hidden = true;
  form.append(input, save, err);
  form.addEventListener('submit', async e => {
    e.preventDefault();
    if (!input.value.trim()) return input.focus();
    save.disabled = true;
    try {
      const r = await fetch(`/api/issues/${issueId}/authors`, {
        method: 'PUT', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ file: p.file, name: input.value }),
      });
      if (!r.ok) throw new Error((await r.json().catch(() => ({}))).error || '');
      typed.delete(p.file);
      await load();
      ($('fix-list').querySelector('.author input') || $('go')).focus();
    } catch (e) {
      err.hidden = false;
      err.textContent = e.message || t('error.save_failed');
      save.disabled = false;
    }
  });
  return form;
}

function renderImposition(n) {
  const card = $('imp');
  card.replaceChildren();
  const h = el('h2', null, t(kind === 'home' ? 'esporta.imp.title' : 'esporta.shop.title'));
  h.id = 'imp-title';
  card.append(h);
  if (kind === 'shop') {
    card.append(el('p', 'note', t('esporta.shop.note')));
    const ol = el('ol', 'tiles');
    for (let p = 1; p <= n; p++) ol.append(el('li', 'tile tn' + (p === 1 ? ' cover' : ''), p));
    card.append(ol);
    return;
  }
  card.append(el('p', 'note', t('esporta.imp.note')));
  const head = el('div', 'imp-r');
  head.append(el('span'), el('span', null, t('esporta.imp.front')), el('span', null, t('esporta.imp.back')));
  card.append(head);
  const face = (pair, name) => {
    const a4 = el('span', 'a4');
    a4.setAttribute('role', 'img');
    a4.setAttribute('aria-label', `${name}: ${pair.join(', ')}`);
    for (const p of pair) a4.append(el('b', p === 1 ? 'cover' : '', p));
    return a4;
  };
  sheets(n).forEach((s, i) => {
    const row = el('div', 'imp-r');
    row.append(el('span', null, t('esporta.imp.sheet', { n: i + 1 })), face(s.front, t('esporta.imp.front')), face(s.back, t('esporta.imp.back')));
    card.append(row);
  });
  card.append(el('p', 'note', t('esporta.imp.staple', { n: n / 4 })));
}

function renderResult() {
  const box = $('result');
  box.replaceChildren();
  if (busy) {
    const card = el('div', 'card res');
    card.append(el('span', 'what', t('esporta.progress')));
    return box.append(card);
  }
  if (!result) return;
  const card = el('div', 'card res' + (result.ok ? '' : ' fail'));
  if (result.ok) {
    const what = el('span', 'what');
    what.append(el('b', null, t('esporta.done')), el('span', 'file', result.name));
    const dl = el('a', 'btn', t('esporta.download'));
    dl.href = result.url;
    dl.setAttribute('download', result.name);
    card.append(icon(ICON_CHECK), what, dl);
  } else {
    card.append(el('span', 'what', result.message || t('error.export_failed')));
  }
  box.append(card);
}

function setGo() {
  const go = $('go');
  go.disabled = !data;
  go.setAttribute('aria-disabled', busy); // not disabled while busy: it keeps the keyboard focus
  go.classList.toggle('busy', busy);
  $('go-text').textContent = t(busy ? 'esporta.progress' : 'esporta.action');
}

async function load() {
  try {
    const r = await fetch(`/api/issues/${issueId}/export/checks`);
    if (r.status === 404) {
      loadError = 'notfound';
      return renderLoadError();
    }
    if (!r.ok) throw new Error();
    data = await r.json();
    loadError = null;
    render();
  } catch {
    loadError = 'failed';
    renderLoadError();
  }
}

async function doExport() {
  if (busy) return;
  busy = true;
  result = null;
  renderSide();
  try {
    const r = await fetch(`/api/issues/${issueId}/export`, {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ kind }),
    });
    const j = await r.json().catch(() => ({}));
    result = r.ok ? { ok: true, ...j } : { ok: false, message: j.error }; // the server's reason comes in the language of the request
  } catch {
    result = { ok: false };
  }
  busy = false;
  renderSide();
}

for (const b of document.querySelectorAll('.lang')) b.addEventListener('click', () => setLang(b.dataset.lang, true));
for (const r of document.querySelectorAll('input[name=kind]')) {
  r.addEventListener('change', () => {
    kind = r.value;
    result = null;
    if (data) renderSide();
  });
}
$('go').addEventListener('click', doExport);
setLang(pickLang(), false).then(load);
