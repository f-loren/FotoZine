// In the Home's frame: log in through a small window, then reload when it says it is done.
// BroadcastChannel can be split by the top page's origin (Safari): so, after the click, we also ask
// every 2 s whether '/' answers without a redirect to the login, for at most 5 minutes.
const ch = new BroadcastChannel('frameclub-accesso');
const back = document.getElementById('entra').dataset.torna; // checked by the server (backPage)
ch.onmessage = e => { if (e.data === 'entrato') location.replace(back); };
document.getElementById('entra').addEventListener('click', () => {
  window.open('/accesso?finestra=1', 'frameclub-accesso', 'popup,width=480,height=680');
  const stop = Date.now() + 5 * 60 * 1000;
  const timer = setInterval(async () => {
    if (Date.now() > stop) return clearInterval(timer);
    try {
      const r = await fetch('/', { redirect: 'manual', credentials: 'same-origin' });
      if (r.type !== 'opaqueredirect' && r.ok) { clearInterval(timer); location.replace(back); }
    } catch (e) { /* offline for a moment: next turn */ }
  }, 2000);
});
// Tell the Home that the page is here; without it the Home asks «Non si vede?» after 4 s.
if (parent !== window) parent.postMessage({ frameclub: 'pronto' }, '*');
