// The words of the interface in the browser: the same files as the server (web/i18n/<lang>.json).
//   await fz.ready;  fz.t('key', {name: value})  fz.n('key', count)   (a count has key.one and key.other with {n})
// The language is the one of the page (<html lang>). A key nobody wrote shows as itself.
window.fz = (() => {
  const lang = document.documentElement.lang || 'it';
  let words = {};
  const fill = (text, vars) => text.replace(/\{(\w+)\}/g, (m, k) => (k in vars ? vars[k] : m));
  const t = (key, vars = {}) => fill(words[key] ?? key, vars);
  const n = (key, count) => t(key + (count === 1 ? '.one' : '.other'), { n: count });
  const ready = fetch(`/web/i18n/${lang}.json`).then(r => r.json()).then(w => { words = w; });
  return { lang, t, n, ready };
})();
