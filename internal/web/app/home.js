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
  let projectID = '', pending = null, version = 0;

  let diffVersion = 0;
  async function loadDiff(since) {
    const current = ++diffVersion;
    const valid = () => since === version && current === diffVersion;
    try {
      const r = await G().api('/api/diff?summary=1');
      const data = r.ok ? await r.json() : null;
      if (valid()) diff = data;
    } catch (e) { if (valid()) diff = null; }
    if (valid()) lastDiffAt = Date.now();
  }
  async function loadGoals(since) {
    try {
      const r = await G().api('/api/goal');
      const data = r.ok ? await r.json() : {};
      if (since === version) goals = (data.goals || []).filter(g => g.status !== 'fet');
    } catch (e) {}
    if (since === version) lastGoalsAt = Date.now();
  }
  const busySessions = () => ((P() && P().sessions && P().sessions._lastList) || []).filter(s => s.busy).length;

  function paintBadges() {
    const files = diff?.count ?? diff?.files?.length ?? 0;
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
    if (!h || (!window.gregalMode?.isSimple() && (G()?.state?.project || G()?.state?.cwd))) return;
    h.removeAttribute('title');
    // Mode simple: «Bona tarda, Aleix», amb el nom si se sap (app/mode-simple.js).
    const nom = window.gregalMode?.isSimple() ? window.gregalUserAvatar?.ownName?.() : '';
    h.textContent = window.gregalGreeting() + (nom ? ', ' + nom : '');
  }

  function workspace() {
    const st = G()?.state || {};
    const professional = !window.gregalMode?.isSimple();
    const meta = $('workspaceMeta'), preview = $('workspaceFiles'), subtitle = $('homeGreeting');
    const heading = $('heroTitle');
    if (!heading || !meta || !preview || !subtitle) return;
    const project = st.project || st.cwd?.split(/[\\/]/).filter(Boolean).pop();
    subtitle.hidden = !professional || !project;
    meta.hidden = !professional;
    if (!professional) {
      preview.hidden = true;
      return;
    }
    const hour = new Date().getHours();
    const day = hour > 5 && hour < 20;
    const icon = key => window.gregalIcon?.(key) || '';
    const action = (id, name, key, label) => `<button type="button" data-space="${id}" title="${esc(name)}">${icon(key)}<span>${esc(label)}</span></button>`;
    if (project) {
      subtitle.innerHTML = icon(day ? 'sun' : 'moon') + '<span>' + esc(window.gregalGreeting()) + '</span>';
      heading.textContent = project;
      heading.title = st.cwd || project;
    }
    const branch = diff?.branch || st.branch;
    const rows = [];
    if (branch) rows.push(`<span class="desk-branch" title="${esc(T('home.branch','Branch') + ' · ' + branch)}"><svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><circle cx="6" cy="5" r="2.6"/><circle cx="6" cy="19" r="2.6"/><circle cx="18" cy="6" r="2.6"/><path d="M6 8v8m12-7q0 6-10 7"/></svg><span>${esc(branch)}</span></span>`);
    rows.push(action('fitxers', T('home.files','Browse files'), 'files', T('nav.files','Files')));
    rows.push(action('terminal', T('home.terminal','Open terminal'), 'terminal', T('nav.terminal','Terminal')));
    if (diff?.available && !diff.count && !diff.partial) rows.push(`<span class="desk-clean">${icon('check')}${esc(T('home.clean','No local changes'))}</span>`);
    update(meta, rows.join(''));
    const files = Array.isArray(diff?.files) ? diff.files : [];
    preview.hidden = !files.length;
    if (preview.hidden) return;
    const n = diff.count ?? files.length;
    const summary = `<div class="desk-filehead"><div>${esc(T('home.working','Local changes'))}<span>${n}${diff.partial ? '+' : ''}</span></div>
      ${diff.conflicts ? `<span class="desk-alert">${esc(T('home.conflicts','Conflicts'))} · ${diff.conflicts}</span>` : ''}
      <button type="button" data-space="canvis">${esc(T('home.allChanges','All changes'))}${icon('external')}</button></div>`;
    const changes = files.slice(0, 3).map((f,i)=>{
      const short = f.path.split('/').pop();
      const folder = f.path.slice(0, -short.length);
      const tag = T('home.status.'+f.status, f.status);
      return `<button class="desk-file" type="button" data-file-index="${i}" title="${esc(f.path)}">
        ${icon('office')}<strong>${esc(short)}</strong><span>${esc(folder)}</span>
        <small data-status="${esc(f.status)}">${esc(tag)}</small></button>`;
    }).join('');
    update(preview, summary + changes);
  }

  function update(box, html) {
    if (box.dataset.rendered === html) return;
    box.innerHTML = html;
    box.dataset.rendered = html;
  }

  function render() {
    paintBadges();
    syncMore();
    greet();
    const box = $('homeContext');
    if (!box || !heroVisible()) return;
    workspace();
    const pills = [];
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
  }

  async function refresh(force) {
    if (!G()?.api || document.hidden || window.gregalProduct !== 'codi') return;
    const next = G().state?.cwd || '';
    if (projectID !== next) {
      projectID = next;
      version++;
      diff = null; goals = [];
      lastDiffAt = lastGoalsAt = 0;
      pending = null;
      render();
    }
    if (pending) return pending;
    if (window.gregalMode?.isSimple()) { render(); return; }
    const req = [], since = version;
    const elapsed = Date.now() - lastDiffAt;
    if (force || elapsed > (heroVisible() ? 20000 : 60000)) req.push(loadDiff(since));
    if (heroVisible() && (force || Date.now() - lastGoalsAt > 30000)) req.push(loadGoals(since));
    if (!req.length) return;
    pending = Promise.all(req);
    await pending;
    if (since !== version) return;
    pending = null;
    render();
  }
  function setupHome() {
    window.gregalDesk?.horizon();
    for (const id of ['workspaceMeta', 'workspaceFiles']) {
      $(id)?.addEventListener('click', e => {
        const a = e.target.closest('button');
        if (a?.dataset.space) G().setView(a.dataset.space);
        else if (a?.hasAttribute('data-file-index')) {
          const f = diff?.files?.[Number(a.dataset.fileIndex)];
          if (f) G().openFileRef(f.path,{diff:true});
        }
      });
    }
    document.addEventListener('gregal:state', () => {
      if (G()?.state?.cwd !== projectID) refresh(true);
      else if (heroVisible()) render();
    });
    document.addEventListener('visibilitychange', () => { if (!document.hidden) refresh(false); });
    document.addEventListener('gregal:changes-loaded', () => {
      // The review can be newer than the post-turn overview (e.g. local
      // memory written in the background). Keep only its light metadata.
      const review = P()?.changes?.data;
      if (!review || review.partial || diff?.conflicts || G()?.state?.cwd !== projectID) return;
      const files = review.files || [];
      diffVersion++;
      diff = {
        available: !!(review.branch || files.length || G().state.git),
        branch: review.branch, count: files.length,
        files: files.slice(0, 4).map(f => ({path:f.path, status:f.untracked ? 'untracked' : f.status})),
      };
      lastDiffAt = Date.now();
      render();
    });
    document.addEventListener('gregal:project-edited', () => {
      if (document.hidden || window.gregalProduct !== 'codi') { lastDiffAt = 0; return; }
      // An older status read in flight must not overwrite a completed edit.
      if (G()?.state?.cwd !== projectID) refresh(true);
      else loadDiff(version).then(render);
    });
  }
  function wire() {
    setupHome();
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
    document.addEventListener('gregal:perfil', render);
    document.addEventListener('gregal:live-sessions', render);
    setInterval(() => refresh(false), 10000);
    refresh(true);
  }

  function start() {
    if (G() && G().api && P()) { wire(); return; }
    setTimeout(start, 200);
  }
  start();
})();
