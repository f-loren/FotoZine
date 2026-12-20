// In the Home's frame: log in through a small window, then reload when it says it is done.
// BroadcastChannel, not window.opener: the window goes through the club's login on another origin.
const ch = new BroadcastChannel('frameclub-accesso');
ch.onmessage = e => { if (e.data === 'entrato') location.replace('/'); };
document.getElementById('entra').addEventListener('click', () =>
  window.open('/accesso?finestra=1', 'frameclub-accesso', 'popup,width=480,height=680'));
