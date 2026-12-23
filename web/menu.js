// The menu under one's initials, the same on every screen: name, language, «Esci» (decision 54).
// Any <button popovertarget="io" data-name="…"> opens it, also one drawn later (the desk's bar).
(() => {
  const menu = document.createElement('div');
  menu.id = 'io';
  menu.className = 'menu';
  menu.popover = 'auto';
  menu.innerHTML = `<p class="who"></p>
<form method="post" action="/lingua"><div class="menu-lang" role="group"><button name="lang" value="it" lang="it">Italiano</button><button name="lang" value="en" lang="en">English</button></div></form>
<form method="post" action="/esci"><button class="menu-out"></button></form>`;
  menu.querySelector(`[value="${fz.lang}"]`)?.setAttribute('aria-current', 'true');
  fz.ready.then(() => {
    menu.querySelector('.menu-lang').setAttribute('aria-label', fz.t('lang.menu'));
    menu.querySelector('.menu-out').textContent = fz.t('common.logout');
  });
  document.body.append(menu);
  // Under the button that opens it: placed on the way down, before the browser shows it.
  addEventListener('click', (e) => {
    const b = e.target.closest?.('[popovertarget=io]');
    if (!b) return;
    const r = b.getBoundingClientRect();
    menu.style.top = `${r.bottom + 10}px`;
    menu.style.right = `${Math.max(8, document.documentElement.clientWidth - r.right - 6)}px`;
    menu.querySelector('.who').textContent = b.dataset.name;
  }, true);
})();
