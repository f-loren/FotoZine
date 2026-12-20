// The small login window is done: tell the frame, close.
new BroadcastChannel('frameclub-accesso').postMessage('entrato');
window.close();
