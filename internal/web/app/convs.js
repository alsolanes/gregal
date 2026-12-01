// convs: la llista de converses de l'esquerra, com la de ChatGPT o Claude.
//
// Abans era una filera de botons amb el nom del fitxer («sessio-20260915…»)
// i només hi apareixia el que s'havia desat clicant «Nova sessió». Ara el
// servidor desa cada conversa sola en acabar el torn i li posa títol, i
// aquí es veuen agrupades per data, es poden cercar, obrir i esborrar.
const $ = id => document.getElementById(id);
const G = () => window.gregal;
const esc = s => String(s == null ? '' : s)
  .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');

const gregalT = k => (typeof window.gregalT === 'function' ? window.gregalT(k) : '');
const resumedSessionsKey = 'gregal_resumed_conversations';

function resumedSessions() {
  try {
    const value = JSON.parse(localStorage.getItem(resumedSessionsKey) || '{}');
    return value && typeof value === 'object' && !Array.isArray(value) ? value : {};
  } catch (e) { return {}; }
}

function saveResumedSession(name, id) {
  try {
    const map = resumedSessions();
    map[name] = id;
    localStorage.setItem(resumedSessionsKey, JSON.stringify(map));
  } catch (e) {}
}

// grup diu a quin bloc va una conversa segons quan es va tocar per últim
// cop. Els mateixos trams que fan servir les altres apps: el que importa és
// trobar de seguida la d'aquest matí.
function grup(at) {
  const d = new Date(at);
  if (isNaN(d)) return { ordre: 9, nom: gregalT('conv.group.older') || 'Older' };
  const avui = new Date(); avui.setHours(0, 0, 0, 0);
  const dies = Math.floor((avui - new Date(d).setHours(0, 0, 0, 0)) / 86400000);
  if (dies <= 0) return { ordre: 0, nom: gregalT('conv.group.today') || 'Today' };
  if (dies === 1) return { ordre: 1, nom: gregalT('conv.group.yesterday') || 'Yesterday' };
  if (dies < 7) return { ordre: 2, nom: gregalT('conv.group.thisWeek') || 'This week' };
  if (dies < 30) return { ordre: 3, nom: gregalT('conv.group.thisMonth') || 'This month' };
  return { ordre: 4, nom: gregalT('conv.group.older') || 'Older' };
}

// xipProjecte diu de quin projecte és la conversa quan no és el d'ara:
// la mateixa llista barreja feina de repositoris diferents i, sense això,
// obrir-ne una canviava el workspace sense que se sabés cap a on.
function xipProjecte(c) {
  const ws = c.workspace || '';
  if (!ws) return '';
  const nom = ws.replace(/[\\/]+$/, '').split(/[\\/]/).pop() || ws;
  const actual = (window.gregalCwd || '').replace(/[\\/]+$/, '');
  if (actual && actual.toLowerCase() === ws.replace(/[\\/]+$/, '').toLowerCase()) return '';
  return '<span class="conv-p" title="' + esc(ws) + '">' + esc(nom) + '</span>';
}

function titolVisible(c) {
  const title = String(c.title || c.name || '');
  if (!/^sessio-\d{8}/i.test(title)) return title;
  const d = new Date(c.at);
  if (isNaN(d)) return gregalT('conv.previousSession') || 'Previous session';
  return (gregalT('inspector.session') || 'Session') + ' · ' + new Intl.DateTimeFormat(undefined, {
    day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit'
  }).format(d);
}

// Cerca local als camps que ja proporciona /api/sessions, inclosa la ruta
// completa per distingir projectes amb noms de carpeta iguals.
export function matchesConversation(c, query) {
  const q = String(query == null ? '' : query).trim().toLowerCase();
  if (!q) return true;
  if (!c || typeof c !== 'object') return false;
  return [c.title, c.name, c.project, c.workspace]
    .some(value => typeof value === 'string' && value.toLowerCase().includes(q));
}
// Com es pinta una conversa desada perquè es llegeixi com en directe: un sol
// bloc de feina per torn (la narració i les eines a dins) i la resposta final
// a fora. Abans cada text sense eines tancava el bloc i un torn sortia en
// tres «Passos de treball». Torna els índexs que van dins del bloc, les
// respostes finals i els torns que han acabat sense resposta (aturats o
// tallats: el bloc es queda obert, com quan s'atura en directe).
export function transcriptTurns(transcript) {
  const list = Array.isArray(transcript) ? transcript : [];
  const inGroup = new Set(), finals = new Set(), unfinished = new Set();
  const calls = m => Array.isArray(m.tool_calls) && m.tool_calls.length > 0;
  let start = 0;
  const turn = end => {
    const idx = [];
    for (let i = start; i < end; i++) {
      const m = list[i];
      if (m && typeof m === 'object' && (m.role === 'assistant' || m.role === 'tool')) idx.push(i);
    }
    if (!idx.length) return;
    const last = list[idx[idx.length - 1]];
    const final = last.role === 'assistant' && !calls(last) && String(last.content || '').trim() ? idx[idx.length - 1] : -1;
    if (final >= 0) finals.add(final);
    if (!idx.some(i => list[i].role === 'assistant' && calls(list[i]))) return;
    idx.forEach(i => { if (i !== final) inGroup.add(i); });
    if (final < 0) unfinished.add(idx[idx.length - 1]);
  };
  list.forEach((m, i) => { if (m && m.role === 'user') { turn(i); start = i + 1; } });
  turn(list.length);
  return { inGroup, finals, unfinished };
}
export const convs = {
  items: [],
  projects: [],
  _liveSessions: [],
  _liveSignature: '',
  _liveReceived: false,
  _activeName: '',
  expandedProjects: new Set(),
  collapsedProjects: new Set(),
  setActiveName(name) {
    this._activeName = name || '';
    this.items.forEach(c => { c.current = !!this._activeName && c.name === this._activeName; });
    this.draw();
  },
  setActiveBySession(sessionId, liveList) {
    const list = Array.isArray(liveList) ? liveList : this._liveSessions;
    const hit = list.find(s => s && s.id === sessionId);
    if (hit && hit.conversation) { this.setActiveName(hit.conversation); return; }
    const fromItem = this.items.find(c => c.live_session === sessionId);
    if (fromItem) this.setActiveName(fromItem.name);
  },
  filtre: '',
  loading: false,
  loadError: false,
  init() {
    const cerca = $('convSearch');
    if (cerca) {
      cerca.addEventListener('input', () => { this.filtre = cerca.value.trim().toLowerCase(); this.draw(); });
      cerca.addEventListener('keydown', e => {
        if (e.key === 'Escape') { cerca.value = ''; this.filtre = ''; this.draw(); cerca.blur(); }
      });
    }
    // La llista es construeix aquí: en canviar d'idioma es torna a pintar.
    document.addEventListener('gregal:idioma', () => this.draw());
    this.load();
  },
  async load() {
    this.loading = true;
    this.loadError = false;
    this.draw();
    try {
      const [r, projects] = await Promise.all([G().api('/api/sessions'), G().api('/api/workspaces').then(async r => r.ok ? (await r.json()).workspaces || [] : []).catch(() => [])]);
      this.projects = projects;
      if (r.ok) {
        this.items = (await r.json()) || [];
        const cur = this.items.find(c => c.current);
        if (cur) this._activeName = cur.name;
      } else {
        this.items = [];
        this.loadError = true;
      }
    } catch (e) {
      this.items = [];
      this.loadError = true;
    } finally {
      this.loading = false;
      this.draw();
    }
  },
  updateLiveSessions(list) {
    this._liveSessions = Array.isArray(list) ? list : [];
    const first = !this._liveReceived;
    this._liveReceived = true;
    const signature = this._liveSessions.map(s => s.id + ':' + (s.conversation || '') + ':' + (s.busy ? 1 : 0) + ':' + (window.gregalPendingInteractions?.has(s.id) ? 1 : 0)).join('|');
    if (first || signature !== this._liveSignature) { this._liveSignature = signature; this.draw(); }
  },
  // Un projecte desplegat recorda l'estat entre redibuixos (canvi d'idioma,
  // recàrrega de la llista, un torn que acaba...). La ruta es compara
  // normalitzada perquè la mateixa carpeta pot arribar amb o sense barra final.
  projectExpanded(path) {
    const norm = p => String(p || '').replace(/[\\/]+$/, '').toLowerCase();
    const key = norm(path);
    const has = set => { for (const p of set) if (norm(p) === key) return true; return false; };
    return has(this.expandedProjects) && !has(this.collapsedProjects);
  },
  toggleProject(path) {
    const open = this.projectExpanded(path);
    const norm = p => String(p || '').replace(/[\\/]+$/, '').toLowerCase();
    const key = norm(path);
    for (const set of [this.expandedProjects, this.collapsedProjects]) {
      for (const p of [...set]) if (norm(p) === key) set.delete(p);
    }
    (open ? this.collapsedProjects : this.expandedProjects).add(path);
    this.draw();
  },
  forgetSession(id) {
    const map = resumedSessions();
    let changed = false;
    Object.keys(map).forEach(name => { if (map[name] === id) { delete map[name]; changed = true; } });
    if (changed) { try { localStorage.setItem(resumedSessionsKey, JSON.stringify(map)); } catch (e) {} }
    this.draw();
  },
  draw() {
    const box = $('convs');
    if (!box) return;
    if (this.loading && !this.items.length) {
      box.innerHTML = '<div class="conv-empty">' + esc(gregalT('conv.loading') || 'Loading conversations…') + '</div>';
      return;
    }
    if (this.loadError && !this.items.length) {
      box.innerHTML = '<div class="conv-empty">' + esc(gregalT('conv.error.load') || 'Could not load conversations.') + '</div>';
      return;
    }
    const q = this.filtre;
    const llista = q ? this.items.filter(c => matchesConversation(c, q)) : this.items;
    if (!llista.length) {
      box.innerHTML = '<div class="conv-empty">' +
        esc(q ? (gregalT('conv.empty.search') || 'No conversations match.') : (gregalT('conv.empty.none') || 'No conversations yet.')) + '</div>';
      this.drawProjects(new Map());
      return;
    }
    // Projects have their own section; general conversations stay grouped by date.
    const pins = llista.filter(c => c.pinned && !c.workspace);
    const projectes = new Map();
    const recents = [];
    // Converses d'una carpeta que ja no existeix: no es poden obrir, així que
    // van a un sol grup apartat amb l'opció d'esborrar-les.
    const missing = llista.filter(c => c.missing);
    // Calma: una sola llista per dies amb les converses generals i les del
    // projecte actual plegat (o totes les que troba la cerca); en desplegar
    // un projecte, les seves converses passen a viure sota seu.
    const normPath = path => String(path || '').replace(/[\\/]+$/, '').toLowerCase();
    const cwd = G().state?.cwd || window.gregalCwd || '';
    const cwdN = normPath(cwd);
    const inCurrent = c => !!c.workspace && normPath(c.workspace) === cwdN;
    // Amb el projecte actual desplegat, les seves converses viuen sota el
    // projecte i no es repeteixen a la llista per dates.
    const currentOpen = this.projectExpanded(cwd);
    llista.filter(c => (!c.pinned || c.workspace) && !c.missing).forEach(c => {
      const ws = c.workspace || '';
      if (!ws || !inCurrent(c) || !currentOpen) recents.push(c);
      if (!ws) return;
      // La ruta completa és la clau: dos repositoris poden acabar amb el
      // mateix nom de carpeta (C:\\a\\app i C:\\b\\app).
      if (!projectes.has(ws)) projectes.set(ws, []);
      projectes.get(ws).push(c);
    });
    const msgsWord = gregalT('conv.messages') || 'messages';
    const delTitle = gregalT('conv.delete.title') || 'Delete this conversation';
    const delAria = gregalT('conv.delete.aria') || 'Delete';
    const pinLabel = gregalT('conv.pin') || 'Pin', unpinLabel = gregalT('conv.unpin') || 'Unpin';
    const expLabel = gregalT('conv.export') || 'Export or share';
    const liveById = new Map(this._liveSessions.map(s => [s.id, s]));
    // Una conversa pot estar oberta en una sessió viva que no és la que
    // recordem (una pestanya nova, el mòbil): també la busquem pel nom.
    const liveByConversation = new Map();
    this._liveSessions.forEach(s => {
      if (s && s.conversation && (!liveByConversation.has(s.conversation) || s.busy)) liveByConversation.set(s.conversation, s);
    });
    const resumed = resumedSessions();
    const fila = (c, inProject = false) => {
      const sessionId = c.live_session || resumed[c.name] || (c.current ? window.gregalSession : '');
      // Una sessió que ara té oberta una altra conversa no és d'aquesta: totes
      // les represes a «default» n'heretaven el «Treballant» (F5).
      const byId = sessionId ? liveById.get(sessionId) : null;
      const live = (byId && (!byId.conversation || byId.conversation === c.name) ? byId : null) || liveByConversation.get(c.name) || null;
      // `live_busy` és una foto de quan es va carregar la llista desada. Un
      // cop tenim la llista viva (cada 5 s), mana ella: una sessió que ja no
      // hi és (acabada, tancada, servidor reiniciat) no està treballant.
      const busy = live ? !!live.busy : (this._liveReceived ? false : !!c.live_busy);
      const pending = !!(sessionId && window.gregalPendingInteractions?.has(sessionId));
      const status = pending ? '<span class="conv-live-state waiting">' + esc(gregalT('sessions.needsInputLabel') || 'Needs input') + '</span>'
        : busy ? '<span class="conv-live-state busy">' + esc(gregalT('sessions.workingLabel') || 'Working') + '</span>' : '';
      const isCurrent = this._activeName ? c.name === this._activeName : !!c.current;
      return '<div class="conv' + (isCurrent ? ' current' : '') + '" data-name="' + esc(c.name) + '" title="' +
      esc(titolVisible(c) + ' · ' + c.msgs + ' ' + msgsWord + (c.when ? ' · ' + c.when : '')) + '">' +
      '<span class="conv-t">' + esc(titolVisible(c)) + '</span>' + status + (inProject ? '' : xipProjecte(c)) +
      '<button class="conv-pin' + (c.pinned ? ' pinned' : '') + '" title="' + esc(c.pinned ? unpinLabel : pinLabel) + '" aria-label="' + esc(c.pinned ? unpinLabel : pinLabel) + '">★</button>' +
      '<button class="conv-exp" title="' + esc(expLabel) + '" aria-label="' + esc(expLabel) + '" aria-haspopup="menu">⤓</button>' +
      '<button class="conv-x" title="' + esc(delTitle) + '" aria-label="' + esc(delAria) + '">×</button></div>';
    };
    let html = '';
    if (pins.length) html += '<div class="conv-grup">' + esc(gregalT('conv.pinned') || 'Pinned') + '</div>' + pins.map(fila).join('');
    this.drawProjects(projectes, fila, missing);
    if (recents.length) {
      const grups = new Map();
      recents.forEach(c => { const g = grup(c.at); if (!grups.has(g.nom)) grups.set(g.nom, []); grups.get(g.nom).push(c); });
      for (const [nom, files] of grups) html += '<div class="conv-grup">' + esc(nom) + '</div>' + files.map(c => fila(c, inCurrent(c))).join('');
    }
    box.innerHTML = html;
    [...box.querySelectorAll('.conv-more'), ...($('projectList')?.querySelectorAll('.conv-more') || [])].forEach(el => {
      el.onclick = e => {
        e.stopPropagation();
        const path = el.dataset.projectMore;
        if (this.allRows.has(path)) this.allRows.delete(path); else this.allRows.add(path);
        this.draw();
      };
    });
    [...box.querySelectorAll('.conv'), ...($('projectList')?.querySelectorAll('.conv') || [])].forEach(el => {
      el.onclick = e => {
        if (e.target.classList.contains('conv-x')) { this.esborra(el.dataset.name); return; }
        if (e.target.classList.contains('conv-exp')) { window.gregalExport?.openMenu(e.target, el.dataset.name); return; }
        if (e.target.classList.contains('conv-pin')) { this.fixa(el.dataset.name, !e.target.classList.contains('pinned')); return; }
        this.obre(el.dataset.name);
      };
    });
  },
  // Una carpeta amb moltes converses en mostra les més recents: la resta,
  // a un clic. Sense això, un projecte amb 40 sessions omple tota la barra.
  allRows: new Set(),
  projectRows(path, files, row) {
    const limit = 6;
    const all = this.allRows.has(path) || files.length <= limit + 1;
    const shown = all ? files : files.slice(0, limit);
    let html = shown.map(c => row(c, true)).join('');
    if (files.length > limit + 1) {
      const label = all ? (gregalT('conv.less') || 'Show fewer')
        : (gregalT('conv.more') || 'Show {n} more').replace('{n}', files.length - limit);
      html += '<button class="conv-more" data-project-more="' + esc(path) + '">' + esc(label) + '</button>';
    }
    return html;
  },
  drawProjects(grouped, row = () => '', missing = []) {
    const box = $('projectList');
    if (!box) return;
    // Carpetes registrades que ja no existeixen: van amb les converses perdudes.
    const goneFolders = this.projects.filter(p => p.missing && !grouped.has(p.path));
    const projects = new Map(this.projects.filter(p => !p.missing || grouped.has(p.path)).map(p => [p.path, p]));
    for (const path of grouped.keys()) if (!projects.has(path)) projects.set(path, {path});
    const cwd = G().state?.cwd || window.gregalCwd || '';
    const norm = path => path.replace(/[\\/]+$/, '').toLowerCase();
    const sameName = new Map();
    for (const p of projects.values()) { const n = (p.name || p.path.replace(/[\\/]+$/, '').split(/[\\/]/).pop()).toLowerCase(); sameName.set(n, (sameName.get(n) || 0) + 1); }
    // Carpetes temporals (sandboxes, proves): fora de la llista si no són
    // la carpeta actual; la cerca les continua trobant.
    const temp = path => /[\\/]AppData[\\/]Local[\\/]Temp[\\/]|^\/tmp\//i.test(path);
    let visible = [...projects.values()].filter(p => this.filtre ? (matchesConversation({workspace:p.path, title:p.name}, this.filtre) || grouped.has(p.path)) : (!temp(p.path) || norm(cwd) === norm(p.path)));
    // Com un selector: només el projecte actual; els altres, a un clic.
    visible.sort((a, b) => (norm(b.path) === norm(cwd)) - (norm(a.path) === norm(cwd)));
    const limit = 1, hidden = this.filtre || this.allRows.has(':projects') ? 0 : Math.max(0, visible.length - limit);
    const total = visible.length;
    if (hidden) visible = visible.slice(0, limit);
    box.innerHTML = visible.map(p => {
      const name = p.name || p.path.replace(/[\\/]+$/, '').split(/[\\/]/).pop();
      // Dues carpetes amb el mateix nom (tres «ws»): la carpeta de sobre les distingeix.
      const parent = sameName.get(name.toLowerCase()) > 1 ? p.path.replace(/[\\/]+$/, '').split(/[\\/]/).slice(-2, -1)[0] || '' : '';
      const expanded = this.projectExpanded(p.path);
      const files = grouped.get(p.path) || [];
      const rows = expanded ? '<div class="project-conversations"><div class="project-folder" title="'+esc(gregalT('shell.projectFolder'))+'">'+esc(p.path)+'</div>' +
        (files.length ? this.projectRows(p.path, files, row) : '<div class="conv-empty">'+esc(gregalT('conv.empty.none') || 'No conversations yet.')+'</div>') + '</div>' : '';
      return '<section class="sidebar-project' + (norm(cwd) === norm(p.path) ? ' selected' : '') + '"><div class="sidebar-project-row"><button class="project-open" data-path="'+esc(p.path)+'" aria-expanded="'+expanded+'" title="'+esc(p.path)+'"><span class="project-chevron" aria-hidden="true">'+(expanded?'⌄':'›')+'</span><svg class="project-folder-ico" viewBox="0 0 16 16" aria-hidden="true" focusable="false"><path d="M1.75 4.5a1 1 0 0 1 1-1h3.1l1.45 1.55h5.95a1 1 0 0 1 1 1v5.45a1 1 0 0 1-1 1h-10.5a1 1 0 0 1-1-1z" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg><span>'+esc(name)+'</span>'+(parent?'<span class="project-parent">'+esc(parent)+'</span>':'')+'</button><button class="project-new" data-path="'+esc(p.path)+'" title="'+esc(gregalT('shell.newProjectChat'))+'" aria-label="'+esc(gregalT('shell.newProjectChat')+' · '+name)+'">＋</button></div>' +
        rows+'</section>';
    }).join('') || '<div class="conv-empty">'+esc(gregalT('shell.noProjects'))+'</div>';
    if (total > limit && !this.filtre) {
      const all = this.allRows.has(':projects');
      box.insertAdjacentHTML('beforeend', '<button class="conv-more" data-project-more=":projects">' + esc(all ? (gregalT('conv.less') || 'Show fewer')
        : (gregalT('conv.more') || 'Show {n} more').replace('{n}', total - limit)) + '</button>');
    }
    if (missing.length || goneFolders.length) {
      const open = this.allRows.has(':missing');
      box.insertAdjacentHTML('beforeend', '<section class="sidebar-missing"><button class="conv-more missing-toggle" data-project-more=":missing" aria-expanded="' + open + '">' +
        esc((gregalT('conv.missing.title') || 'Folders that no longer exist · {n}').replace('{n}', missing.length + goneFolders.length)) + '</button>' +
        (open ? '<p class="missing-help">' + esc(gregalT('conv.missing.help') || 'These conversations belong to folders that are gone, so they cannot be opened.') + '</p>' +
          '<button class="missing-clean">' + esc(gregalT('conv.missing.clean') || 'Delete them') + '</button>' +
          goneFolders.map(p => '<div class="conv missing folder" title="' + esc(p.path) + '"><span class="conv-t">' + esc(p.name || p.path) + '</span></div>').join('') +
          missing.map(c => '<div class="conv missing" data-name="' + esc(c.name) + '" title="' + esc(c.workspace || '') + '"><span class="conv-t">' + esc(titolVisible(c)) + '</span><span class="conv-ws">' + esc((c.workspace || '').split(/[\\/]/).pop()) + '</span><button class="conv-x" title="' + esc(gregalT('conv.delete.title') || 'Delete this conversation') + '" aria-label="' + esc(gregalT('conv.delete.aria') || 'Delete') + '">×</button></div>').join('') : '') +
        '</section>');
      const clean = box.querySelector('.missing-clean');
      if (clean) clean.onclick = () => this.esborraMissing(missing, goneFolders);
    }
    // El projecte és el desplegable: mostra o amaga les seves converses sota
    // sense canviar de workspace ni obrir res tot sol.
    box.querySelectorAll('.project-open').forEach(b => b.onclick = () => this.toggleProject(b.dataset.path));
    box.querySelectorAll('.project-new').forEach(b => b.onclick = () => this.newProjectConversation(b.dataset.path));
  },
  async newProjectConversation(path) {
    try {
      await window.gregalPanels.sessions.open(path);
      this.expandedProjects.add(path);
      this.collapsedProjects.delete(path);
      G().setView('agent');
      await this.load();
      $('in')?.focus();
    } catch (e) { G().sys(String(e.message || e)); }
  },
  async fixa(name, pinned) {
    try {
      const r = await G().api('/api/sessions/pin', { method: 'POST', body: JSON.stringify({ name, pinned }) });
      if (!r.ok) throw new Error(await r.text());
      await this.load();
    } catch (e) { G().sys((gregalT('conv.pin.error') || 'Could not update the pin: ') + (e.message || e)); }
  },
  _openVersion: 0,
  async obre(name) {
    const version = ++this._openVersion;
    const target = this.items.find(item => item.name === name);
    if (target?.missing) {
      G().sys((gregalT('conv.missing.open') || 'The folder of this conversation no longer exists: {path}').replace('{path}', target.workspace || ''));
      return;
    }
    try {
      this.setActiveName(name);
      const tabs = window.gregalPanels?.sessions;
      const cached = this.items.find(item => item.name === name);
      const known = cached?.live_session || resumedSessions()[name];
      const tab = tabs?._lastList?.find(item => item.id === known && (cached?.live_session === known || !Object.prototype.hasOwnProperty.call(item, 'conversation') || item.conversation === name));
      if (tab) {
        await tabs.switchTo(tab.id);
        return;
      }
      if (!this.items.length) {
        await this.load();
        if (version !== this._openVersion) return;
      }
      const sessions = window.gregalPanels?.sessions;
      const reopened = resumedSessions();
      const previous = Object.prototype.hasOwnProperty.call(reopened, name) ? reopened[name] : '';
      if (sessions && typeof sessions.list === 'function' && typeof sessions.switchTo === 'function') {
        const live = await sessions.list();
        if (version !== this._openVersion) return;
        // The backend owns this association, so conversations started in a
        // live tab return to that exact tab even before the user has reopened
        // them from the saved list once.
        const linked = this.items.find(item => item.name === name)?.live_session;
        const linkedSession = linked && live.find(s => s && s.id === linked);
        const previousSession = previous && live.find(s => s && s.id === previous);
        const target = linkedSession ? linked
          : previousSession && (!Object.prototype.hasOwnProperty.call(previousSession, 'conversation') || previousSession.conversation === name) ? previous : '';
        if (target) {
          saveResumedSession(name, target);
          await sessions.switchTo(target);
          G().setView('agent');
          return;
        }
        if (previous) {
          delete reopened[name];
          try { localStorage.setItem(resumedSessionsKey, JSON.stringify(reopened)); } catch (e) {}
        }
      }
      // Reprendre sobre una sessió ocupada canviaria el context del worker;
      // si la sessió actual és lliure, la reutilitzem sense multiplicar pestanyes.
      if (G().isBusy?.()) {
        await sessions.open(G().state.cwd);
        if (version !== this._openVersion) return;
      }
      const targetSession = window.gregalSession || 'default';
      const r = await G().api('/api/resume', { method: 'POST', body: JSON.stringify({ name }), headers: { 'X-Gregal-Session': targetSession } });
      if (version !== this._openVersion) return;
      if (!r.ok) { G().sys((gregalT('conv.open.error') || 'Could not open: ') + await r.text()); return; }
      const d = await r.json();
      if (version !== this._openVersion) return;
      saveResumedSession(name, window.gregalSession || 'default');
      // El títol de la capçalera, ja: abans esperava el sondeig de sessions (~3 s, F9).
      const titol = $('topSessionTitle');
      if (titol && d.title) { titol.textContent = d.title; titol.hidden = false; }
      const main = $('main');
      if (main) main.innerHTML = '';
      // Tool calls come back as compact, already finished rows (paired with
      // their result by id), so a resumed conversation reads like it did
      // live instead of jumping from the question to the final answer.
      // Each turn's intermediate work folds into one closed group, as live.
      const cards = new Map();
      let grouped = false, groupTools = 0;
      const closeGroup = stopped => { if (grouped) G().endWorkGroup({ tools: groupTools, stopped: !!stopped }); grouped = false; groupTools = 0; };
      const plan = transcriptTurns(d.transcript);
      (d.transcript || []).forEach((m, i) => {
        if (!m || typeof m !== 'object') return;
        if (m.role === 'user') { closeGroup(); G().add('u', '', G().md(m.content)); return; }
        if (m.role === 'assistant') {
          const calls = Array.isArray(m.tool_calls) ? m.tool_calls : [];
          if (plan.inGroup.has(i) && G().beginWorkGroup && !grouped) { G().beginWorkGroup(); grouped = true; }
          if (!plan.inGroup.has(i)) closeGroup();
          if ((m.content || '').trim()) {
            const el = G().add('a', '', G().md(m.content));
            if (grouped && el) { el.classList.add('working'); G().intoWorkGroup?.(el); }
          }
          groupTools += calls.filter(c => !['todowrite', 'todoread'].includes((c.function || {}).name)).length;
          if (G().toolCard) calls.forEach(c => {
            const fn = c.function || {};
            if (fn.name === 'todowrite' || fn.name === 'todoread') return;
            cards.set(c.id, { card: G().toolCard(fn.name || '', fn.arguments || ''), name: fn.name || '' });
          });
          if (plan.unfinished.has(i)) closeGroup(true);
          return;
        }
        if (m.role === 'tool' && G().toolCardDone) {
          const hit = cards.get(m.tool_call_id);
          if (hit) { G().toolCardDone(hit.card, hit.name, m.content || ''); cards.delete(m.tool_call_id); }
        }
        // Un torn acabat sense resposta (aturat): el bloc es queda obert.
        if (plan.unfinished.has(i)) closeGroup(true);
      });
      closeGroup();
      // A call without a stored result (turn stopped mid-tool) must not keep spinning.
      cards.forEach(({ card }) => {
        card.classList.remove('pending'); card.classList.add('interrupted');
        const mark = card.querySelector('.tspin'); if (mark) mark.textContent = '■';
        G().stepChips(card);
      });
      const msgsWord = gregalT('conv.messages') || 'messages';
      // Abans s'escrivia «títol · N missatges» a la conversa: repetia el que ja
      // diuen la pestanya i la barra lateral, i quedava com un missatge més.
      // Es queda només al registre d'activitat.
      if (d.recovered) G().sys(gregalT('sessions.recoveredRun'));
      G().activityItem('conversa', d.title || name, d.msgs + ' ' + msgsWord, 'ok');
      G().setView('agent');
      await this.load();
      G().refresh();
    } catch (e) { G().sys(String(e.message || e)); }
  },
  async esborraMissing(list, folders = []) {
    const tpl = gregalT('conv.missing.confirm') || 'Delete {n} conversations whose folders no longer exist? This cannot be undone.';
    if (!confirm(tpl.replace('{n}', list.length))) return;
    const failed = [];
    // Les carpetes només s'obliden de la llista (el servidor ho refusa si encara existeixen).
    for (const p of folders) {
      try { await G().api('/api/workspaces?path=' + encodeURIComponent(p.path), { method: 'DELETE' }); } catch (e) {}
    }
    for (const c of list) {
      try {
        const r = await G().api('/api/sessions?name=' + encodeURIComponent(c.name), { method: 'DELETE' });
        if (!r.ok) failed.push(c.name);
      } catch (e) { failed.push(c.name); }
    }
    if (failed.length) G().sys((gregalT('conv.delete.error') || 'Could not delete: ') + failed.length);
    await this.load();
  },
  async esborra(name) {
    const c = this.items.find(x => x.name === name);
    const title = c ? (c.title || c.name) : name;
    const confirmTpl = gregalT('conv.delete.confirm') || 'Delete “{title}”? This cannot be undone.';
    if (!confirm(confirmTpl.replace('{title}', title))) return;
    try {
      const r = await G().api('/api/sessions?name=' + encodeURIComponent(name), { method: 'DELETE' });
      if (!r.ok) { G().sys((gregalT('conv.delete.error') || 'Could not delete: ') + await r.text()); return; }
    } catch (e) { G().sys(String(e.message || e)); return; }
    await this.load();
  },
};
