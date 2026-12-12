// Primera pàgina d'un projecte: què hi ha pendent ara mateix (canvis sense
// desar, agents treballant, objectius oberts) i les converses recents per
// continuar-les. Els suggeriments genèrics només surten en un projecte que
// encara no té historial. També manté els comptadors de la barra lateral.
(function () {
  if (document.documentElement.classList.contains('general-web')) return;
  const $ = id => document.getElementById(id);
  const G = () => window.gregal;
  const P = () => window.gregalPanels;
  const T = (key, fallback) => {
    try { const v = window.gregalT && window.gregalT(key); if (v && v !== key) return v; } catch (e) {}
    return fallback;
  };
  const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
  const count = (n, one, many) => (n === 1 ? T(one, '') : T(many, '').replace('{n}', n));

  let diff = null, goals = [], lastDiffAt = 0, lastGoalsAt = 0;

  async function loadDiff() {
    try {
      const r = await G().api('/api/diff');
      if (r.ok) diff = await r.json();
    } catch (e) {}
    lastDiffAt = Date.now();
  }
  async function loadGoals() {
    try {
      const r = await G().api('/api/goal');
      if (r.ok) goals = ((await r.json()).goals || []).filter(g => g.status !== 'fet');
    } catch (e) {}
    lastGoalsAt = Date.now();
  }
  const busySessions = () => ((P() && P().sessions && P().sessions._lastList) || []).filter(s => s.busy).length;

  function paintBadges() {
    const files = diff && Array.isArray(diff.files) ? diff.files.length : 0;
    const cb = $('navChangesBadge');
    if (cb) { cb.hidden = !files; cb.textContent = files; }
    const busy = busySessions();
    const ab = $('navAgentsBadge');
    if (ab) { ab.hidden = !busy; ab.textContent = busy; }
  }

  function heroVisible() {
    const hero = $('hero');
    return !!hero && !hero.hidden && hero.style.display !== 'none';
  }

  // Les converses i els suggeriments viuen sota el compositor, fora del
  // #hero: es mostren i s'amaguen amb ell.
  function syncMore() {
    const more = $('heroMore');
    if (more) more.hidden = !heroVisible();
  }

  // Inici: una salutació segons l'hora en comptes de «Què vols fer?»; la
  // mateixa que Vents (i18n-boot.js la posa a window.gregalGreeting).
  function greet() {
    const h = $('heroTitle');
    if (!h) return;
    // Mode simple: «Bona tarda, Aleix», amb el nom si se sap (app/mode-simple.js).
    const nom = window.gregalMode?.isSimple() ? window.gregalUserAvatar?.ownName?.() : '';
    h.textContent = window.gregalGreeting() + (nom ? ', ' + nom : '');
  }

  function render() {
    paintBadges();
    syncMore();
    greet();
    const box = $('homeContext');
    if (!box || !heroVisible()) return;
    const pills = [];
    const files = diff && Array.isArray(diff.files) ? diff.files.length : 0;
    if (files) {
      const stat = (diff.added || diff.removed) ? ' · +' + (diff.added || 0) + ' −' + (diff.removed || 0) : '';
      pills.push('<button type="button" class="home-pill" data-go="canvis"><span class="home-pill-dot changes"></span>' +
        esc(count(files, 'home.changesOne', 'home.changes')) + esc(stat) + '</button>');
    }
    const busy = busySessions();
    if (busy) pills.push('<button type="button" class="home-pill" data-go="workshop"><span class="home-pill-dot busy"></span>' +
      esc(count(busy, 'home.agentsOne', 'home.agents')) + '</button>');
    if (goals.length) pills.push('<button type="button" class="home-pill" data-go="backlog"><span class="home-pill-dot goals"></span>' +
      esc(count(goals.length, 'home.goalsOne', 'home.goals')) + '</button>');

    // Res de «Continua a…» ni converses recents a l'inici: la pàgina queda
    // neta i només hi ha els comptadors d'allò que està obert ara mateix.
    let html = '';
    if (pills.length) html += '<div class="home-pills">' + pills.join('') + '</div>';
    // No destrueixis el botó que té el focus cada cop que arriba el sondeig.
    if (box.dataset.rendered !== html) {
      box.innerHTML = html;
      box.dataset.rendered = html;
    }
    box.hidden = !html;
    const chips = $('chips');
    if (chips) chips.hidden = !!$('homeActions');
  }

  async function refresh(force) {
    if (!G() || !G().api) return;
    const tasks = [];
    if (force || Date.now() - lastDiffAt > 15000) tasks.push(loadDiff());
    if (heroVisible() && (force || Date.now() - lastGoalsAt > 15000)) tasks.push(loadGoals());
    await Promise.all(tasks);
    render();
  }

  function wire() {
    const field = $('in');
    $('homeActions')?.addEventListener('click', e => {
      const action = e.target.closest('[data-draft]');
      if (!action || !field) return;
      const draft = T(action.dataset.draft, action.textContent);
      field.value = field.value ? field.value + '\n' + draft : draft;
      field.dispatchEvent(new Event('input', { bubbles: true }));
      field.focus();
      field.setSelectionRange(field.value.length, field.value.length);
    });
    const box = $('homeContext');
    if (box) box.addEventListener('click', e => {
      const go = e.target.closest('[data-go]');
      if (go) G().setView(go.dataset.go);
    });
    const hero = $('hero');
    if (hero) new MutationObserver(() => { syncMore(); if (heroVisible()) refresh(true); }).observe(hero, { attributes: true, attributeFilter: ['style', 'hidden'] });
    document.addEventListener('gregal:idioma', render);
    document.addEventListener('gregal:mode', render);
    document.addEventListener('gregal:perfil', greet);
    setInterval(() => refresh(false), 5000);
    refresh(true);
  }

  function start() {
    if (G() && G().api && P()) { wire(); return; }
    setTimeout(start, 200);
  }
  start();
})();
