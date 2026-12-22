// FotoZine pages: Nuovo numero (summary line), Scegli le foto (tray, author, confirm).
// In the Home's frame: tell the Home that the page is here (as cornice.js does for the login).
if (parent !== window) parent.postMessage({ frameclub: 'pronto' }, '*');
const one = (sel, root = document) => root.querySelector(sel);
const all = (sel, root = document) => [...root.querySelectorAll(sel)];

// Nuovo numero: «16 pagine A5, 2 album, 42 foto».
const form = one('#nuovo');
if (form) {
  const summary = () => {
    const albums = all('input[name=album]:checked', form);
    const photos = albums.reduce((n, a) => n + Number(a.dataset.count), 0);
    one('#riepilogo').textContent = fz.t('new.summary', { pages: form.elements.pages.value, albums: fz.n('album_n', albums.length), photos: fz.n('photo_n', photos) });
  };
  form.addEventListener('change', summary);
  fz.ready.then(summary);
}

// A form that deletes is sent once: a second click would only show «not found» for what is already gone.
document.addEventListener('submit', e => { if (e.target.matches('[data-once]')) one('[type=submit]', e.target).disabled = true; });

// I tuoi numeri: «Elimina» asks in a dialog what is lost. Without scripts the link opens the same question as a page.
const del = one('#elimina');
if (del) {
  const f = one('form', del);
  document.addEventListener('click', async e => {
    const a = e.target.closest('[data-elimina]');
    if (!a || e.button || e.metaKey || e.ctrlKey || e.shiftKey) return;
    e.preventDefault();
    await fz.ready;
    const d = a.dataset;
    one('#elimina-t').textContent = fz.t(d.mine === 'true' ? 'delete.text.mine' : 'delete.text.group',
      { name: d.name, pages: fz.n('pages_n', +d.pages), tray: fz.n('choose.tray', +d.tray) });
    f.action = a.href;
    one('[type=submit]', f).disabled = false; // it was sent once and the page came back from the cache
    del.showModal();
  });
  one('[data-close]', del).addEventListener('click', () => del.close());
}

// Scegli le foto: a click puts a photo on the tray or takes it off without leaving the page.
const main = one('main[data-issue]');
if (main) {
  const post = (f, extra = {}) => {
    const body = new URLSearchParams(new FormData(f));
    for (const k in extra) body.set(k, extra[k]);
    return fetch(f.action, { method: 'POST', body, headers: { Accept: 'application/json' } });
  };
  const tray = one('#tavolo');
  const confirmDialog = one('#togli');
  const apply = (f, n) => {
    const turnedOn = f.elements.on.value === '1';
    f.closest('.tw').classList.toggle('on', turnedOn);
    one('.th', f).setAttribute('aria-pressed', turnedOn);
    f.elements.on.value = turnedOn ? '0' : '1';
    if (!turnedOn) one('.cnt', f)?.remove();
    tray.textContent = fz.n('choose.tray', n);
  };
  main.addEventListener('submit', async e => {
    const f = e.target;
    if (!f.matches('.tw form')) return;
    e.preventDefault();
    const btn = one('.th', f);
    if (btn.getAttribute('aria-busy')) return; // a disabled button would drop keyboard focus
    btn.setAttribute('aria-busy', 'true');
    try {
      let res = await post(f);
      if (res.status === 409) { // the photo is in the pages: ask before taking it off them too
        const { used } = await res.json();
        await fz.ready;
        one('#togli-t').textContent = fz.n('remove.text', used);
        confirmDialog.returnValue = '';
        confirmDialog.showModal();
        await new Promise(done => confirmDialog.addEventListener('close', done, { once: true }));
        if (confirmDialog.returnValue !== 'si') return;
        res = await post(f, { confirm: '1' });
      }
      if (res.status === 401) return location.reload(); // the session ended: the page sends to the login and back
      if (!res.ok) throw new Error(res.status);
      apply(f, (await res.json()).tray);
    } catch {
      f.submit(); // the server answers with a whole page
    } finally {
      btn.removeAttribute('aria-busy');
      btn.focus({ preventScroll: true });
    }
  });

  // Photos that do not say who took them: one name, once per file.
  const dialog = one('#autore');
  const authorForm = one('form', dialog);
  main.addEventListener('click', e => {
    const b = e.target.closest('[data-author]');
    if (!b) return;
    authorForm.elements.file.value = b.dataset.author;
    authorForm.elements.name.value = '';
    dialog.showModal();
    authorForm.elements.name.focus();
  });
  one('[data-close]', dialog)?.addEventListener('click', () => dialog.close());
}
