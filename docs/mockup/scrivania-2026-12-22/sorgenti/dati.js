// The mockup's own server: drawn photos, one invented issue, changes kept in memory only.
const FOTO = {};
(() => {
  const rnd = (s) => () => (s = (s * 16807) % 2147483647) / 2147483647;
  const draw = (w, h, seed, fn) => { const c = document.createElement('canvas'); c.width = w; c.height = h; const g = c.getContext('2d'), r = rnd(seed); fn(g, w, h, r);
    const d = g.getImageData(0, 0, w, h); for (let i = 0; i < d.data.length; i += 4) { const n = (r() - .5) * 16; d.data[i] += n; d.data[i + 1] += n; d.data[i + 2] += n; } g.putImageData(d, 0, 0); return c.toDataURL('image/jpeg', .8); };
  const sky = (g, w, h, ...cs) => { const l = g.createLinearGradient(0, 0, 0, h); cs.forEach((c, i) => l.addColorStop(i / (cs.length - 1), c)); g.fillStyle = l; g.fillRect(0, 0, w, h); };
  const glow = (g, x, y, r, c) => { const l = g.createRadialGradient(x, y, 0, x, y, r); l.addColorStop(0, c); l.addColorStop(1, 'transparent'); g.fillStyle = l; g.fillRect(x - r, y - r, 2 * r, 2 * r); };
  const hills = (g, w, h, y, a, c, r) => { const p = r() * 9; g.fillStyle = c; g.beginPath(); g.moveTo(0, h); for (let x = 0; x <= w; x += 8) g.lineTo(x, y + Math.sin(x / w * 5 + p) * a + Math.sin(x / w * 13 + p) * a * .35); g.lineTo(w, h); g.fill(); };
  const houses = (g, w, h, base, r, dark, lit) => { for (let x = -20; x < w;) { const bw = 70 + r() * 120, bh = 160 + r() * 330; g.fillStyle = dark; g.fillRect(x, base - bh, bw, bh + h); for (let wy = base - bh + 22; wy < base - 24; wy += 44) for (let wx = x + 14; wx < x + bw - 22; wx += 32) { g.fillStyle = r() < .32 ? lit : 'rgba(255,255,255,.05)'; g.fillRect(wx, wy, 14, 22); } x += bw + 3; } };
  const S = {
    'Lungarno': [1200, 800, (g, w, h, r) => { sky(g, w, h, '#0b1530', '#26365f', '#c9744a'); houses(g, w, h, 500, r, '#10131f', '#ffd07a'); g.fillStyle = '#16203c'; g.fillRect(0, 500, w, 300); for (let i = 0; i < 90; i++) { g.fillStyle = `rgba(255,${180 + r() * 50 | 0},110,${r() * .45})`; g.fillRect(r() * w, 510 + r() * 270, 14 + r() * 60, 3); } }],
    'Lampione': [800, 1200, (g, w, h, r) => { sky(g, w, h, '#0c1322', '#1b2740', '#0d1018'); glow(g, 470, 330, 520, 'rgba(255,190,90,.75)'); g.fillStyle = '#05070c'; g.fillRect(462, 340, 16, 900); g.beginPath(); g.arc(470, 330, 34, 0, 7); g.fillStyle = '#fff0c8'; g.fill(); hills(g, w, h, 1060, 18, '#0a0d14', r); }],
    'Finestre': [1200, 800, (g, w, h, r) => { sky(g, w, h, '#b98a5e', '#8c5f41'); for (let y = 60; y < h; y += 250) for (let x = 90; x < w; x += 280) { g.fillStyle = '#e9d9bd'; g.fillRect(x - 12, y - 12, 164, 204); g.fillStyle = r() < .4 ? '#f7c766' : '#2f3c46'; g.fillRect(x, y, 140, 180); g.fillStyle = '#e9d9bd'; g.fillRect(x + 66, y, 8, 180); g.fillStyle = '#48604c'; g.fillRect(x - 62, y - 6, 46, 192); g.fillRect(x + 156, y - 6, 46, 192); } }],
    'Mare': [1200, 800, (g, w, h, r) => { sky(g, w, h, '#8fb8c9', '#f3d9b8', '#f0c39a'); glow(g, 820, 390, 260, 'rgba(255,240,200,.9)'); g.fillStyle = '#3d7288'; g.fillRect(0, 420, w, 400); for (let i = 0; i < 160; i++) { g.fillStyle = `rgba(255,244,220,${r() * .35})`; g.fillRect(r() * w, 425 + r() * 370, 20 + r() * 80, 3); } g.fillStyle = '#23323a'; g.fillRect(300, 392, 90, 26); g.fillRect(338, 320, 5, 76); }],
    'Colline': [1200, 800, (g, w, h, r) => { sky(g, w, h, '#dfe7e4', '#f4e6cf'); hills(g, w, h, 360, 60, '#a9b9a8', r); hills(g, w, h, 470, 60, '#7d9479', r); hills(g, w, h, 610, 50, '#4e6a4c', r); for (let i = 0; i < 9; i++) { const x = 120 + i * 118; g.fillStyle = '#2c4230'; g.beginPath(); g.ellipse(x, 580 + r() * 40, 15, 70, 0, 0, 7); g.fill(); } }],
    'Scala': [800, 1200, (g, w, h) => { sky(g, w, h, '#d8d3c8', '#a89f90'); for (let i = 0; i < 13; i++) { const y = 260 + i * 78, l = 250 - i * 20, W = 300 + i * 40; g.fillStyle = `hsl(38 12% ${74 - i * 2}%)`; g.fillRect(l, y, W, 46); g.fillStyle = `hsl(34 14% ${48 - i * 2}%)`; g.fillRect(l, y + 46, W, 32); } glow(g, 400, 160, 340, 'rgba(255,255,240,.9)'); }],
    'Tram': [1200, 800, (g, w, h, r) => { sky(g, w, h, '#141a2b', '#2d2f47', '#191b27'); for (let i = 0; i < 26; i++) { glow(g, r() * w, 180 + r() * 260, 26 + r() * 60, ['rgba(255,120,80,.6)', 'rgba(255,205,110,.7)', 'rgba(110,190,255,.5)'][i % 3]); } g.fillStyle = '#d9dcd8'; g.fillRect(180, 330, 860, 270); g.fillStyle = '#b8402f'; g.fillRect(180, 520, 860, 50); for (let x = 214; x < 1000; x += 136) { g.fillStyle = '#ffdf9a'; g.fillRect(x, 366, 112, 110); } g.fillStyle = '#0c0e16'; g.fillRect(0, 604, w, 200); }],
    'Luna': [1200, 800, (g, w, h, r) => { sky(g, w, h, '#0a1024', '#1e2c4d', '#40506e'); glow(g, 330, 230, 230, 'rgba(230,236,255,.5)'); g.fillStyle = '#eef0f4'; g.beginPath(); g.arc(330, 230, 58, 0, 7); g.fill(); hills(g, w, h, 560, 70, '#131c30', r); hills(g, w, h, 680, 40, '#0a0f1c', r); }],
  };
  const dims = {}; let n = 0;
  for (const [k, [w, h, fn]] of Object.entries(S)) { const f = k + '.jpg'; FOTO[f] = draw(w, h, 77 + 31 * n++, fn); dims[f] = [w * 2.4, h * 2.4]; }
  dims['Tram.jpg'] = [1100, 733]; // one at the limit, one too small: the light has something to say

  let id = 0, rev = 1;
  const ph = (f, x, y, w, h, fx = .5, fy = .5) => ({ kind: 'photo', file: f + '.jpg', x, y, w, h, fx, fy, pw: dims[f + '.jpg'][0], ph: dims[f + '.jpg'][1] });
  const tx = (body, x, y, w, size, font = 'serif', color = 'black') => ({ kind: 'text', body, x, y, w, h: 10, size, font, color });
  const P = [
    [ph('Luna', 148, 0, 148, 210, .3), tx('Di notte', 160, 150, 110, 44, 'serif', 'white')],
    [tx('Una città che resta accesa', 14, 24, 120, 24), tx('Siamo usciti in sei, a gennaio, con due gradi e un cavalletto solo. Queste sono le strade che abbiamo fatto a piedi, dal fiume alla collina, prima che spegnessero le vetrine.', 14, 62, 104, 11), ph('Lampione', 166, 22, 112, 166)],
    [ph('Lungarno', 14, 20, 120, 80), tx('Il lungarno, poco prima delle otto.', 14, 104, 100, 9), ph('Tram', 162, 20, 120, 80), tx('Le finestre\nsi contano', 162, 122, 118, 30), tx('Chi rientra tardi lascia acceso in cucina. Da sotto si vede un pezzo di soffitto, a volte una mano.', 162, 158, 96, 11)],
    [ph('Finestre', 10, 24, 128, 160), ph('Scala', 158, 10, 128, 190)], [ph('Mare', -3, -3, 302, 216)], [ph('Colline', 14, 20, 120, 80), ph('Luna', 14, 108, 120, 80)], [],
    [{ kind: 'colophon', body: 'Foto di Anna, Bruno e Carla\nUscita di notte, gennaio 2026', free: '', x: 158, y: 160, w: 128, h: 20, size: 9, font: 'sans', color: 'black' }]];
  const obj = new Map();
  P.forEach((l, s) => l.forEach((o, z) => { obj.set(++id, { id, spread: s, z, version: 1, ...o }); }));
  const fin = [true, true, false, false, false, false, false, false];
  const tray = Object.keys(FOTO).map((file) => ({ file, pw: dims[file][0], ph: dims[file][1] }));
  const put = (o) => { const before = o.id && obj.get(o.id) ? { ...obj.get(o.id) } : null, d = o.file && dims[o.file];
    const a = { fx: .5, fy: .5, color: 'black', ...before, ...o, ...(d && { pw: d[0], ph: d[1] }), id: o.id || ++id, version: (before?.version || 0) + 1 };
    if (!before) a.z = o.z ?? Math.max(0, ...[...obj.values()].filter((x) => x.spread === a.spread).map((x) => x.z)) + 1;
    obj.set(a.id, a); return { before, after: { ...a } }; };
  const del = (i) => { const before = obj.get(i); obj.delete(i); return { before, after: null }; };
  const right = [.12, .1, .76, .66, 1];
  const M = { margine: [[[.12, .1, .76, .66, 0], right], []], vivo: [['bleed'], [['Didascalia', .12, .78, .76, 9]]], due: [[[.1, .08, .8, .41, 0], [.1, .51, .8, .41, 0], right], []], testo: [[right], [['Titolo', .14, .12, .72, 30], ['Scrivi qui', .14, .32, .72, 11]]] };
  const model = ({ spread, model }) => {
    const ch = [...obj.values()].filter((o) => o.spread === spread && (o.kind === 'photo' || o.kind === 'text')).map((o) => del(o.id));
    const n = (f) => [...obj.values()].filter((o) => o.file === f).length, fs = tray.map((f) => f.file).sort((a, b) => n(a) - n(b));
    M[model][0].forEach((s, i) => { const f = fs[i]; ch.push(put({ kind: 'photo', file: f, spread, ...(s === 'bleed' ? { x: 148, y: -3, w: 151, h: 216 } : { x: 148 * (s[4] + s[0]), y: 210 * s[1], w: 148 * s[2], h: 210 * s[3] }) })); });
    M[model][1].forEach(([body, x, y, w, size]) => ch.push(put({ kind: 'text', body, spread, x: 148 * x, y: 210 * y, w: 148 * w, h: 10, size, font: 'serif' })));
    return ch;
  };
  const state = () => ({ name: 'Numero 1 · Di notte', pages: 16, rev, me: { name: 'Anna Rossi' }, tray, spreads: fin.map((finished, pos) => ({ pos, finished, objects: [...obj.values()].filter((o) => o.spread === pos).map((o) => ({ ...o })) })) });
  window.fetch = async (url, { method = 'GET', body } = {}) => {
    const b = body && JSON.parse(body); let r = {};
    if (url.includes('i18n')) r = PAROLE;
    else if (url.endsWith('/gesto')) { const changes = [], finished = []; for (const o of b.ops) { if (o.op === 'put') changes.push(put(o.obj)); else if (o.op === 'del') { if (obj.has(o.id)) changes.push(del(o.id)); } else { fin[o.spread] = o.value; finished.push({ spread: o.spread, value: o.value }); } } r = { rev: ++rev, changes, finished }; }
    else if (url.endsWith('/modello')) r = { changes: model(b), rev: ++rev };
    else if (method === 'GET') r = state();
    return { ok: true, status: 200, json: async () => structuredClone(r) };
  };
  window.EventSource = class { static CLOSED = 2; readyState = 1; close() { clearInterval(this.i); } addEventListener(n, fn) { if (n === 'hello') setTimeout(() => fn({ data: '{"client":"m","you":"m"}' })); if (n === 'ping') this.i = setInterval(() => fn({ data: '{}' }), 8000); } };
  try { localStorage.getItem('x'); } catch { Object.defineProperty(window, 'localStorage', { value: { getItem: () => null, setItem() {} } }); }
})();
