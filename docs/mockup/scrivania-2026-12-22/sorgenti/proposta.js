// The proposal over today's desk: zoom, panels that close, one row for pages and tools, a shorter text panel.
'use strict';
(() => {
  Object.assign(IC, { meno: '<path d="M6 12h12"/>', piu: '<path d="M6 12h12M12 6v12"/>', sin: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M9 4v16M16 10l-2 2 2 2"/>', des: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M15 4v16M8 10l2 2-2 2"/>',
    foto: '<rect x="3" y="4" width="18" height="16" rx="3"/><path d="M3 16l5-5 5 5 3-3 5 5"/>', misure: '<path d="M4 7h9M17 7h3M4 17h3M11 17h9"/><circle cx="15" cy="7" r="2"/><circle cx="9" cy="17" r="2"/>', guide: '<path d="M8 3v18M16 3v18M3 8h18M3 16h18" stroke-dasharray="2.5 2.5"/>' });
  let nuova = true, z = 0; // z: 0 = fit, otherwise 1 = as large as on paper
  const fitEl = $('#fit'), stage = $('#stage'), chiuso = { lib: false, insp: false };
  const stretta = () => app.clientWidth < 1100;
  const PASSI = [.5, .75, 1, 1.5, 2, 3];

  // ---- zoom ----
  const base = { layout, drawTools, drawStrip, drawInsp, drawHint, startEdit, initTools };
  let intera = 1;
  layout = function () {
    if (!nuova) { ['--sin', '--des'].forEach((v) => app.style.removeProperty(v)); return base.layout(); }
    const over = app.clientWidth < 800; // so narrow that a panel lies over the page
    app.style.setProperty('--sin', chiuso.lib || over ? '0px' : '242px');
    app.style.setProperty('--des', chiuso.insp || over ? '0px' : '280px');
    intera = D.fitStage(fitEl.offsetWidth - 56, fitEl.offsetHeight - 66).s;
    const s = z || intera, sw = s * 296 * 96 / 25.4;
    stage.style.setProperty('--sw', sw.toFixed(2) + 'px'); stage.style.setProperty('--sh', (sw * 210 / 296).toFixed(2) + 'px'); stage.style.setProperty('--s', s.toFixed(5));
    S.k = sw / 296;
    app.classList.toggle('piccina', s < .3);
    const pc = $('.zoom .pc'); if (pc) { pc.textContent = Math.round(s * 100) + '%'; $('.zoom .ad').disabled = !z; $('.zoom .ad').style.opacity = z ? 1 : .45; }
  };
  const ridisegna = () => { layout(); drawObjects(); drawOv(); };
  // keeps under (cx, cy) the point of the page that is there now
  function zoom(v, cx, cy) {
    const r = stage.getBoundingClientRect(), f = fitEl.getBoundingClientRect();
    cx ??= f.left + f.width / 2; cy ??= f.top + f.height / 2;
    const px = (cx - r.left) / r.width, py = (cy - r.top) / r.height;
    z = v && Math.min(4, Math.max(.25, v)); if (z && Math.abs(z - intera) < .01) z = 0;
    ridisegna();
    const n = stage.getBoundingClientRect();
    fitEl.scrollLeft += n.left + px * n.width - cx; fitEl.scrollTop += n.top + py * n.height - cy;
  }
  const passo = (d) => { const s = z || intera; zoom(d > 0 ? PASSI.find((p) => p > s * 1.02) ?? 4 : PASSI.findLast((p) => p < s * .98) ?? .25); };
  fitEl.addEventListener('wheel', (e) => { if (!nuova || !(e.ctrlKey || e.metaKey)) return; e.preventDefault(); zoom((z || intera) * Math.exp(-e.deltaY / 200), e.clientX, e.clientY); }, { passive: false });
  addEventListener('keydown', (e) => {
    if (!nuova) return;
    if (e.metaKey || e.ctrlKey) { const f = { '+': () => passo(1), '=': () => passo(1), '-': () => passo(-1), 0: () => zoom(0) }[e.key]; if (f) { e.preventDefault(); e.stopPropagation(); f(); } }
    else if (e.key === ' ' && !e.target.closest(EDIT + ',button,a,.obj')) { e.preventDefault(); fitEl.classList.add('mano'); }
  }, true);
  addEventListener('keyup', (e) => e.key === ' ' && fitEl.classList.remove('mano'));
  fitEl.addEventListener('pointerdown', (e) => { // space and drag moves the view
    if (!fitEl.classList.contains('mano')) return;
    e.stopPropagation(); e.preventDefault(); const { scrollLeft: l, scrollTop: tp } = fitEl, x = e.clientX, y = e.clientY;
    const mv = (m) => { fitEl.scrollLeft = l - m.clientX + x; fitEl.scrollTop = tp - m.clientY + y; };
    addEventListener('pointermove', mv); addEventListener('pointerup', () => removeEventListener('pointermove', mv), { once: true });
  }, true);
  // writing a small text: the view comes close, and goes back when it is over
  startEdit = function (o, el) {
    const prima = z, serve = 17 / (o.size * 96 / 72);
    if (nuova && (z || intera) < serve) { const r = el.getBoundingClientRect(); zoom(serve, r.left, r.top + r.height / 2); el = elOf(o.id); requestAnimationFrame(() => el.scrollIntoView({ block: 'center', inline: 'center' }));
      el.addEventListener('blur', () => setTimeout(() => { if (nuova) zoom(prima); }), { once: true }); }
    base.startEdit(o, el);
  };

  // ---- panels ----
  const apri = document.createElement('div');
  apri.innerHTML = `<button class="apri l n" type="button" data-pan="lib" hidden>${ic('foto')}Foto e modelli</button><button class="apri r n" type="button" data-pan="insp" hidden>Misure${ic('misure')}</button>`;
  app.append(...apri.children);
  function pannello(id, giu) {
    chiuso[id] = giu; if (!giu && stretta()) chiuso[id === 'lib' ? 'insp' : 'lib'] = true;
    pannelli(); ridisegna();
  }
  function pannelli() { for (const k of ['lib', 'insp']) { $('#' + k).classList.toggle('chiuso', nuova && chiuso[k]); $(`.apri[data-pan=${k}]`).hidden = !nuova || !chiuso[k]; } }
  app.addEventListener('click', (e) => { const b = e.target.closest('[data-pan]'); if (b) { const giu = b.dataset.giu === '1'; pannello(b.dataset.pan, giu); (giu ? $(`.apri[data-pan=${b.dataset.pan}]`) : $(`#${b.dataset.pan} [data-pan]`))?.focus(); } });
  const chiudi = (id, nome) => `<button class="round n" type="button" data-pan="${id}" data-giu="1" aria-label="${nome}" title="${nome}">${ic(id === 'lib' ? 'sin' : 'des')}</button>`;
  drawInsp = function () {
    base.drawInsp();
    if (!nuova) return;
    const box = $('#insp'), h = $('h2', box);
    if (!$('.testa', box)) { const d = document.createElement('div'); d.className = 'testa'; h.before(d); d.append(h); d.insertAdjacentHTML('beforeend', chiudi('insp', 'Chiudi le misure')); }
    const body = $('#f-body', box);
    if (!body || $('.sotto', box)) return;
    // text: words, type, size, colour, place
    const fld = (n) => $(n, box).closest('.fld'), riga = (l, el) => { const r = document.createElement('div'); r.className = 'riga'; r.append(l, el); return r; };
    const sotto = document.createElement('div'); sotto.className = 'sotto';
    const size = fld('[data-size]'), libera = fld('#f-size'), col = fld('[data-color]'), dims = $('.dims', box), font = fld('[data-font]');
    const m = document.createElement('div'); m.className = 'fld'; const pair = document.createElement('div'); pair.className = 'pair';
    $$('[data-size]', size).forEach((b) => { b.title = b.lastChild.textContent; b.lastChild.remove(); pair.append(b); });
    const lab = $('.lbl', libera); lab.textContent = 'Misura'; $('#f-size').title = 'Da 7 a 120 punti';
    m.append(riga(lab, $('.unit', libera)), pair);
    $$('[data-font]', font).forEach((b) => b.classList.add(b.dataset.font));
    body.rows = 2; $('.lbl', fld('#f-body')).textContent = 'Parole';
    sotto.append(fld('#f-body'), font, m, riga($('.lbl', col), $('.pair', col)), dims);
    [size, libera, col].forEach((e) => e.remove());
    $('.testa', box).after(sotto);
  };

  // ---- one row at the bottom ----
  const attrezzi = () => {
    const u = $('[data-act=undo]'), g = $('[data-act=guides]'), f = $('[data-act=finish]');
    const btn = $('#lib .btn.pri'), t2 = document.createElement('div'); t2.className = 'testa'; btn.before(t2); t2.append(btn); t2.insertAdjacentHTML('beforeend', chiudi('lib', 'Chiudi foto e modelli'));
    g.insertAdjacentHTML('afterbegin', `<span class="n" style="display:grid">${ic('guide')}</span>`);
    for (const b of [u, g]) { b.setAttribute('aria-label', b.textContent.trim()); b.title = b.textContent.trim(); }
    f.before(Object.assign(document.createElement('div'), { className: 'zoom n', role: 'group', ariaLabel: 'Ingrandimento', innerHTML: `<button type="button" data-z="-1" aria-label="Riduci" title="Riduci (⌘−)">${ic('meno')}</button><button type="button" class="pc" data-z="1:1" title="Grande come sulla carta">100%</button><button type="button" data-z="1" aria-label="Ingrandisci" title="Ingrandisci (⌘+)">${ic('piu')}</button><button type="button" class="ad" data-z="0" title="Tutta la doppia pagina (⌘0)">Adatta</button>` }));
    f.classList.add('fine');
  };
  if ($('#tools').children.length) attrezzi(); else initTools = () => { base.initTools(); attrezzi(); };
  app.addEventListener('click', (e) => { const b = e.target.closest('[data-z]'); if (b) ({ '-1': () => passo(-1), 1: () => passo(1), 0: () => zoom(0), '1:1': () => zoom(1) })[b.dataset.z](); });
  drawStrip = function () {
    base.drawStrip();
    if (!nuova) return;
    $$('#strip .mini').forEach((m) => { const l = $('.mini-l', m); m.title = m.getAttribute('aria-label'); l.textContent = +m.dataset.spread ? l.textContent.split(',')[0] : 'Copertina'; });
  };
  let tHint; new MutationObserver(() => { const h = $('#hint'); h.classList.remove('via'); clearTimeout(tHint); tHint = setTimeout(() => h.classList.add('via'), 7000); }).observe($('#hint'), { childList: true, subtree: true });

  // ---- today / proposal ----
  function versione(v) {
    nuova = v; app.classList.toggle('nuova', v); z = 0;
    $$('.mock button').forEach((b) => b.setAttribute('aria-pressed', (b.dataset.v === 'n') === v));
    [$('[data-act=undo]'), $('[data-act=guides]')].forEach((b) => b?.classList.toggle('sq', v));
    if (v && $('#tools').offsetWidth) app.style.setProperty('--attrezzi', $('#tools').offsetWidth + 'px');
    chiuso.lib = chiuso.insp = stretta(); pannelli();
    S.inspKey = ''; stripHtml = ''; S.toast = null;
    if (S.loaded) { redraw(); ridisegna(); }
  }
  $('.mock').addEventListener('click', (e) => { const b = e.target.closest('button'); if (b) versione(b.dataset.v === 'n'); });
  let era = stretta(); addEventListener('resize', () => { if (!nuova) return; const s = stretta(); if (s !== era) { era = s; chiuso.lib = chiuso.insp = s; pannelli(); } app.style.setProperty('--attrezzi', $('#tools').offsetWidth + 'px'); ridisegna(); });
  window.MOCK = { versione, zoom, pannello };
  const parti = setInterval(() => { if (S.loaded) { clearInterval(parti); versione(true); const o = cur().find(isText); if (o) { const big = cur().filter(isText).at(-1); S.sel = [big.id]; selChanged(); } } }, 30);
})();
