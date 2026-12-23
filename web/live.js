// Live work (step 4, SPEC 7), the page side of live.go: the stream of what the others do, telling them
// where I am and what I am moving, and drawing who is here. State and drawing are desk.js's (loaded after
// this file): nothing here runs before startLive().
'use strict';
const QUIET = 30000; // nothing from the server for this long: the connection is lost

let es = null, heard = 0, retryTimer, tries = 0;
const liveURL = () => `/api/numero/${ID}/dal-vivo`;

function startLive() {
  setInterval(() => { if (es && Date.now() - heard > QUIET) goOffline(); }, 2000);
  addEventListener('offline', goOffline);
  addEventListener('pointermove', point);
  document.documentElement.addEventListener('pointerleave', () => mine.x !== null && say({ x: null, y: null }));
  addEventListener('pageshow', (e) => e.persisted && connect()); // back from the browser's own history
  connect();
}

function connect() {
  hangup();
  clearTimeout(retryTimer);
  const src = (es = new EventSource(liveURL()));
  heard = Date.now();
  const on = (name, fn) => src.addEventListener(name, (e) => { if (es !== src) return; heard = Date.now(); fn(JSON.parse(e.data)); });
  on('hello', (d) => { S.client = d.client; S.you = d.you; flush(); load().then(online, goOffline); }); // what was missed while not connected
  on('people', (d) => { S.peers = d; forget(); drawPeople(); });
  on('at', at);
  on('change', (d) => land(d.rev, (stale) => { if (!stale) apply(d, false); }));
  on('reload', () => load().catch(goOffline));
  on('gone', () => { hangup(); showGone(); });
  on('ping', () => flush());
  src.onerror = () => { // while it says «connecting» the browser tries again by itself
    if (es !== src || src.readyState !== EventSource.CLOSED) return;
    api('GET', `/api/numero/${ID}`).then(goOffline, (e) => (e.status === 404 ? (hangup(), showGone()) : goOffline()));
  };
}

// Closes the stream. What was waiting for a change that will not come now is let go: load() brings it all.
function hangup() {
  es?.close();
  es = null;
  S.client = '';
  S.peers = []; // with no name of mine I would take my own window for somebody else's
  clearTimeout(gapTimer);
  const left = [...waiting.values()].flat();
  waiting.clear();
  left.forEach((fn) => fn(true));
}

// The network or the server is gone: the screen may differ from the server, so say it, take no gesture
// and connect again, less and less often.
function goOffline() {
  hangup();
  if (!S.offline) {
    S.offline = true;
    S.epoch++;
    S.lost += S.queued; // waiting their turn: they will not leave
    flushArrows(); // not sent: counted as lost by save()
    stopWriting();
    S.ahead.clear();
    S.holding = 0;
    Object.assign(mine, { x: null, y: null, edit: 0 });
    delete mine.objs;
    forget();
    drawPeople();
    app.classList.add('offline');
    const l = $('#live');
    l.innerHTML = `${ic('warn')}<span>${esc(t('live.offline'))}</span>`;
    l.hidden = false;
  }
  clearTimeout(retryTimer);
  retryTimer = setTimeout(connect, Math.min(QUIET, 2000 * 2 ** tries++));
}
function online() {
  tries = 0;
  if (!S.offline) return;
  S.offline = false;
  app.classList.remove('offline');
  $('#live').hidden = true;
  const lost = S.lost;
  S.lost = 0;
  if (lost) toast(lost === 1 ? t('toast.lost1') : t('toast.lostN', lost)); // never done again by themselves (SPEC 7)
}

// ---- changes, in the order the server made them ----
// My own answers and the others' changes come by two roads; rev puts them back in one line.
const waiting = new Map(); // rev -> what to do when its turn comes; my own change may come by both roads
let gapTimer;
function land(rev, fn) {
  waiting.set(rev, [...(waiting.get(rev) || []), fn]);
  drain();
}
function drain() {
  for (const rev of [...waiting.keys()].sort((a, b) => a - b)) {
    if (rev > S.rev + 1) break;
    const fns = waiting.get(rev);
    waiting.delete(rev);
    for (const fn of fns) {
      const stale = rev <= S.rev; // already here: in the state that was loaded, or by the other road
      S.rev = Math.max(S.rev, rev);
      fn(stale);
    }
  }
  clearTimeout(gapTimer);
  if (waiting.size) gapTimer = setTimeout(() => load().catch(goOffline), 3000); // a change went missing
}

// ---- where I am ----
const mine = { x: null, y: null, edit: 0 }; // and objs, only when it changed
let sayTimer = 0, saying = false;
function say(patch) {
  Object.assign(mine, patch);
  sayTimer ||= setTimeout(flush, 100); // at most 10 times a second
}
async function flush() {
  clearTimeout(sayTimer);
  sayTimer = 0;
  if (!S.client || S.offline) return;
  if (saying) return say(); // one at a time, so they arrive in order
  saying = true;
  const body = { client: S.client, spread: S.pos, ...mine };
  delete mine.objs;
  try { await api('POST', liveURL(), body); } catch (e) {
    if (e.status === 409) { toast(e.body.message); document.activeElement?.blur(); } // somebody was quicker on that text
    else if (e.status === 404) connect(); // the server had given up on this window
  } finally { saying = false; }
}
function point(e) {
  if (!S.client || S.offline || S.peers.every((p) => p.client === S.client)) return; // alone: nobody to tell
  const p = pt(e), on = p.x > -10 && p.x < D.SPREAD_W + 10 && p.y > -10 && p.y < D.PAGE_H + 10;
  if (on) say({ x: r2(p.x), y: r2(p.y) });
  else if (mine.x !== null) say({ x: null, y: null });
}
// The objects being dragged, as the others should see them until the gesture is saved.
const moving = (objs) => say({ objs: objs.map(D.fields) });
// The gesture is over: once what it saved has left, the others show what is saved.
const settle = () => { S.q = S.q.then(() => say({ objs: [] })); };
function hold(id) {
  S.holding = id;
  say({ edit: id });
}
function release() {
  S.holding = 0;
  S.q = S.q.then(() => { if (!S.holding) { say({ edit: 0, objs: [] }); flush(); } }); // after the words are saved, at once
}

// ---- the others ----
const cursors = new Map(); // client -> {x, y} in mm
function at(d) {
  if (d.objs) {
    const were = [...S.ghost].filter(([, g]) => g.client === d.client).map(([id]) => id);
    were.forEach((id) => S.ghost.delete(id));
    d.objs.forEach((o) => S.ghost.set(o.id, { ...o, client: d.client }));
    new Set([...were, ...d.objs.map((o) => o.id)]).forEach(paintGhost);
    drawOv();
  }
  if (d.x === null) cursors.delete(d.client); else cursors.set(d.client, { x: d.x, y: d.y });
  drawCursors();
}
// An object as somebody else is moving or writing it: drawn so, not changed in S.
function paintGhost(id) {
  const o = S.objs.get(id), el = elOf(id);
  if (!o || !el || o.spread !== S.pos || S.edit === id || (app.classList.contains('is-dragging') && S.sel.includes(id))) return;
  const { client, ...g } = S.ghost.get(id) || {};
  const v = client ? { ...o, ...g } : o;
  if (!isPhoto(v)) el.textContent = v.body; // a text, or the colophon while its free line is written
  place(v);
}
const heldBy = (id) => S.peers.find((p) => p.edit === id && p.client !== S.client)?.name;
// Each other person once; my own other windows are not «others» (their cursors still show).
const others = (pos) => [...new Map(S.peers.filter((p) => p.who !== S.you && (pos === undefined || p.spread === pos)).map((p) => [p.who, p])).values()];
const avatar = (p, cls = '') => `<span class="av ${cls}p${p.color}" title="${esc(p.name)}">${esc(D.initials(p.name))}</span>`;
// Those who left take their cursor and what they were moving with them.
function forget() {
  const here = new Set(S.peers.map((p) => p.client));
  for (const id of cursors.keys()) if (!here.has(id)) cursors.delete(id);
  for (const [id, g] of S.ghost) if (!here.has(g.client)) { S.ghost.delete(id); paintGhost(id); }
}
function drawPeople() {
  drawBar(); drawObjects(); drawOv(); drawInsp(); drawStrip(); drawHint(); drawCursors();
}
// The elements stay from one move to the next, so that the style can glide them.
function drawCursors() {
  const box = $('#curs'), old = new Map($$('.cur', box).map((el) => [el.dataset.client, el]));
  for (const p of S.peers) {
    const c = cursors.get(p.client);
    if (!c || p.client === S.client || p.spread !== S.pos) continue;
    let el = old.get(p.client);
    old.delete(p.client);
    if (!el) {
      el = document.createElement('span');
      el.className = `cur p${p.color}`;
      el.dataset.client = p.client;
      el.innerHTML = `<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 1l11 6-5 1.5L5.5 14z" fill="currentColor" stroke="var(--colore-carta)" stroke-width="1"/></svg><b><span>${esc(D.initials(p.name))}</span></b>`;
      box.append(el);
    }
    el.style.left = (c.x * S.k).toFixed(1) + 'px';
    el.style.top = (c.y * S.k).toFixed(1) + 'px';
  }
  old.forEach((el) => el.remove());
}
