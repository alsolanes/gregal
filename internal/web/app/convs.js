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

// Converses que han acabat la feina mentre miraves una altra cosa: un punt
// fins que les obres (com un correu sense llegir). Es recorden entre
// recàrregues.
const unreadKey = 'gregal_unread_conversations';
function unreadConversations() {
  try {
    const value = JSON.parse(localStorage.getItem(unreadKey) || '[]');
    return new Set(Array.isArray(value) ? value : []);
  } catch (e) { return new Set(); }
}
function saveUnread(set) {
  try { localStorage.setItem(unreadKey, JSON.stringify([...set].slice(-200))); } catch (e) {}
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

const normPath = p => String(p || '').replace(/[\\/]+$/, '').toLowerCase();
const baseName = p => String(p || '').replace(/[\\/]+$/, '').split(/[\\/]/).pop() || String(p || '');

// --- La icona real del projecte (/api/project-icon, projecticon.go) ---
// El servidor llegeix la icona de l'app Android o el favicon del web de
// dins del projecte (només lectura, només dins d'un projecte autoritzat).
// La llista es repinta cada pocs segons: un sol demanament per projecte,
// amb la cau recordant també els que no en tenen, per no demanar res dues
// vegades ni reescanejar res al servidor.
const projectIconCache = new Map();   // ruta normalitzada -> URL d'objecte
const projectIconPending = new Set(); // demanats (també els sense icona)

// El blob d'una icona viu un URL d'objecte: quan la cau el descarta (clear
// o una icona nova del mateix projecte) cal revocar-lo, que no quedi penjat.
function revocaObjecte(url) {
  try { URL.revokeObjectURL?.(url); } catch (e) { /* ja era fora */ }
}

async function demanaIconaProjecte(path) {
  try {
    const gregal = typeof window !== 'undefined' ? window.gregal : null;
    const url = '/api/project-icon?path=' + encodeURIComponent(path);
    // window.gregal.api és un fetch amb sessió i token (main.js): retorna
    // una Response de debò (ok, blob). Un pont que no ho sigui cau al fetch.
    const r = gregal && typeof gregal.api === 'function' ? await gregal.api(url) : await fetch(url);
    if (!r || !r.ok) return;
    const blob = await r.blob();
    if (!blob || !String(blob.type).startsWith('image/')) return;
    projectIcons.receive(path, URL.createObjectURL(blob));
  } catch (e) { /* sense icona: es queda la carpeta */ }
}

// El requadre de la icona: la carpeta de sempre com a fallback i, quan la
// cau ja en té, la imatge a sobre. Mida fixa: pintar o llevar la icona no
// mou ni una lletra del nom.
export const projectIcons = {
  span(path) {
    const src = projectIconCache.get(normPath(path)) || '';
    // Sense te-icona al markup: el classList el posen els events load/error,
    // també per als repintats. Una URL del cau que ja no es pugui carregar
    // (blob revocat, per exemple) torna a ensenyar la carpeta, mai un
    // requadre buit amb una imatge trencada.
    return '<span class="project-ico" data-pico="' + esc(path || '') + '" aria-hidden="true">' +
      '<svg class="project-folder-ico" viewBox="0 0 16 16" aria-hidden="true" focusable="false"><path d="M1.75 4.5a1 1 0 0 1 1-1h3.1l1.45 1.55h5.95a1 1 0 0 1 1 1v5.45a1 1 0 0 1-1 1h-10.5a1 1 0 0 1-1-1z" fill="none" stroke="currentColor" stroke-width="1.2" stroke-linejoin="round"/></svg>' +
      (src ? '<img src="' + esc(src) + '" alt="" draggable="false">' : '') + '</span>';
  },
  // Quan arriba la icona: a les nodes que ja són al document s'hi afegeix
  // la imatge i només amaga la carpeta quan la imatge ha carregat, que no
  // hi quedi mai un requadre buit mig pintat.
  receive(path, src) {
    const key = normPath(path);
    if (!key || !src) return;
    const abans = projectIconCache.get(key);
    if (abans === src) return;
    projectIconCache.set(key, src);
    if (abans) revocaObjecte(abans);
    projectIconPending.delete(key);
    document.querySelectorAll?.('.project-ico[data-pico]').forEach(el => {
      if (normPath(el.dataset.pico) !== key || el.querySelector('img')) return;
      const img = document.createElement('img');
      img.alt = '';
      img.draggable = false;
      img.onload = () => el.classList.add('te-icona');
      img.onerror = () => { img.remove(); el.classList.remove('te-icona'); };
      img.src = src;
      el.appendChild(img);
    });
  },
  clear() {
    for (const url of projectIconCache.values()) revocaObjecte(url);
    projectIconCache.clear();
    projectIconPending.clear();
  },
  // El demanament amb cau (un per projecte i pàgina), per als altres
  // llocs que llisten projectes: el selector de workspaces de panels.js.
  request(path) { demanaIconaSiCal(path); },
};

// Els repintats (la llista es torna a pintar cada pocs segons) creen <img>
// nous amb el markup de span(): els events de load i error de les imatges
// del requadre es senten amb captura al document, que és qui decideix si
// es veu la icona o la carpeta de sempre. Una vegada instal·lat, ja és.
function instalaEventsIcona() {
  const doc = typeof document !== 'undefined' ? document : null;
  if (!doc || typeof doc.addEventListener !== 'function') return;
  doc.addEventListener('load', e => {
    if (e.target?.tagName !== 'IMG') return;
    const el = e.target.closest?.('.project-ico');
    if (el) el.classList.add('te-icona');
  }, true);
  doc.addEventListener('error', e => {
    if (e.target?.tagName !== 'IMG') return;
    const el = e.target.closest?.('.project-ico');
    e.target.remove();
    if (el) el.classList.remove('te-icona');
  }, true);
}
instalaEventsIcona();

function demanaIconaSiCal(path) {
  const key = normPath(path);
  if (!key || projectIconCache.has(key) || projectIconPending.has(key)) return;
  projectIconPending.add(key);
  void demanaIconaProjecte(path);
}
const worktreeRe = /^(.*)[\\/]\.gregal[\\/]worktrees[\\/]([A-Za-z0-9._-]+)(?:[\\/].*)?$/;

// worktreeOf diu el repo i el nom d'un worktree de Gregal a partir de la
// ruta (com tools.WorktreeRepoOf), o null si no n'és cap.
export function worktreeOf(path) {
  const m = worktreeRe.exec(String(path || '').replace(/[\\/]+$/, ''));
  return m && m[1] ? { repo: m[1], name: m[2] } : null;
}

// projectOf diu a quin projecte va una conversa a la barra lateral. Mana el
// servidor (`project_dir`, buit si no és de cap); amb un servidor antic que
// no el porta, el projecte és la carpeta (o el repo, si és un worktree).
export function projectOf(c) {
  if (!c || typeof c !== 'object') return '';
  if (typeof c.project_dir === 'string') return c.project_dir;
  const ws = String(c.workspace || c.path || '');
  return worktreeOf(ws)?.repo || ws;
}

// xipProjecte marca una conversa que viu en un lloc que no és el seu
// projecte (una filla d'un altre repo sota la seva mare) o que treballa en
// un worktree: obrir-la canvia de carpeta i s'ha de saber cap a on.
function xipProjecte(c, place) {
  const ws = c.workspace || '';
  if (!ws) return '';
  const wt = worktreeOf(ws);
  // Només la marca: el nom sencer del worktree es menjava el títol de les subsessions.
  if (wt) return '<span class="conv-wt" title="' + esc('⎇ ' + wt.name + ' · ' + ws) + '" aria-label="' + esc('⎇ ' + wt.name) + '">' +
    '<svg viewBox="0 0 16 16" aria-hidden="true" focusable="false"><path d="M5 3v7m0 0a2 2 0 1 0 0 4 2 2 0 0 0 0-4zm6-5a2 2 0 1 0 0-4 2 2 0 0 0 0 4zm0 0c0 3-6 2-6 5" fill="none" stroke="currentColor" stroke-width="1.3" stroke-linecap="round"/></svg></span>';
  const proj = projectOf(c);
  if (!proj || normPath(proj) === normPath(place)) return '';
  return '<span class="conv-p" title="' + esc(ws) + '">' + esc(baseName(proj)) + '</span>';
}

// sidebarTree reparteix les converses de la barra lateral perquè cada una
// surti en un sol lloc: les d'un projecte sota el projecte, les altres a la
// llista general (les fixades a part) i les filles sota la seva mare, a
// qualsevol nivell. Una filla la mare de la qual no hi és (esborrada, o que
// la cerca no troba) es queda al seu lloc com una més. L'ordre d'entrada
// (el del servidor, recents primer) es manté a cada nivell.
//
// Torna { projects: Map<clau, {path, nodes}>, pinned, general, missing },
// on cada node és {c, children}. Els projectes surten en ordre de la seva
// conversa més recent. Amb pinnedFirst (la barra neta de Codi) les fixades
// van totes a dalt, també les d'un projecte.
export function sidebarTree(items, { filter = '', pinnedFirst = false } = {}) {
  const list = (Array.isArray(items) ? items : []).filter(c => c && typeof c === 'object' && c.name);
  const shown = filter ? list.filter(c => matchesConversation(c, filter)) : list;
  const missing = shown.filter(c => c.missing);
  const byName = new Map();
  shown.forEach(c => { if (!c.missing && !byName.has(c.name)) byName.set(c.name, { c, children: [] }); });
  const parentOf = c => (c.parent && c.parent !== c.name && byName.has(c.parent) ? c.parent : '');
  // Dues converses que es diuen mare l'una de l'altra (dades fetes a mà, o
  // un fitxer copiat) no poden desaparèixer: les del cicle van a dalt.
  const inCycle = c => {
    const seen = new Set();
    for (let p = parentOf(c); p && !seen.has(p); p = parentOf(byName.get(p).c)) {
      if (p === c.name) return true;
      seen.add(p);
    }
    return false;
  };
  const roots = [];
  for (const node of byName.values()) {
    const p = parentOf(node.c);
    if (p && !inCycle(node.c)) byName.get(p).children.push(node);
    else roots.push(node);
  }
  const projects = new Map(), pinned = [], general = [];
  for (const node of roots) {
    const dir = projectOf(node.c);
    if (pinnedFirst && node.c.pinned) pinned.push(node);
    else if (dir) {
      const key = normPath(dir);
      if (!projects.has(key)) projects.set(key, { path: dir, nodes: [] });
      projects.get(key).nodes.push(node);
    } else if (node.c.pinned) pinned.push(node);
    else general.push(node);
  }
  return { projects, pinned, general, missing };
}

// Mode simple: una sola llista de converses, sense carpetes. Les dels
// projectes s'ajunten amb les de «Altres» per ordre de data (les fixades ja
// van a part, a dalt). Es canvia l'arbre al lloc.
export function aplanaArbre(tree) {
  const nodes = [...tree.general];
  for (const p of tree.projects.values()) nodes.push(...p.nodes);
  const quan = n => { const t = Date.parse(n.c.at); return Number.isFinite(t) ? t : 0; };
  tree.general = nodes.map((n, i) => [n, i]).sort((a, b) => quan(b[0]) - quan(a[0]) || a[1] - b[1]).map(x => x[0]);
  tree.projects = new Map();
  return tree;
}

// treeNames llista els noms d'un arbre (mare i subsessions, a tots els nivells).
export function treeNames(nodes, out = []) {
  for (const n of nodes || []) { out.push(n.c.name); treeNames(n.children, out); }
  return out;
}

// ancestorsOf torna la cadena de mares d'una conversa (de dalt a baix), per
// desplegar el que cal quan s'obre des d'un altre lloc.
export function ancestorsOf(items, name) {
  const byName = new Map((items || []).filter(c => c && c.name).map(c => [c.name, c]));
  const out = [];
  const seen = new Set([name]);
  for (let p = byName.get(name)?.parent; p && byName.has(p) && !seen.has(p); p = byName.get(p).parent) {
    out.unshift(p);
    seen.add(p);
  }
  return out;
}

// Desplegats de la barra lateral (projectes i grups de subsessions), recordats
// entre obertures. Les claus són la ruta normalitzada o el nom de conversa.
const openKey = 'gregal_sidebar_open';
function loadOpen() {
  try {
    const v = JSON.parse(localStorage.getItem(openKey) || '{}');
    return { p: v && typeof v.p === 'object' && v.p ? v.p : {}, c: v && typeof v.c === 'object' && v.c ? v.c : {} };
  } catch (e) { return { p: {}, c: {} }; }
}
function saveOpen(state) {
  try { localStorage.setItem(openKey, JSON.stringify(state)); } catch (e) {}
}

export function titolVisible(c) {
  // Primera línia amb text: un títol en blanc o que comença per un salt de línia deixava la fila buida.
  const title = String(c.title || '').split('\n').map(l => l.trim()).find(Boolean) || String(c.name || '');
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
  return [c.title, c.name, c.project, c.project_dir, c.workspace]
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
  _open: null,
  setActiveName(name) {
    const changed = (name || '') !== this._activeName;
    this._activeName = name || '';
    this.items.forEach(c => { c.current = !!this._activeName && c.name === this._activeName; });
    // Oberta des d'un altre lloc (la pestanya, la paleta): es despleguen el
    // projecte i les mares perquè es vegi on és.
    if (changed && this._activeName) this.reveal(this._activeName);
    this.draw();
  },
  setActiveBySession(sessionId, liveList) {
    const list = Array.isArray(liveList) ? liveList : this._liveSessions;
    const hit = list.find(s => s && s.id === sessionId);
    if (hit && hit.conversation) { this.setActiveName(hit.conversation); return; }
    const fromItem = this.items.find(c => c.live_session === sessionId);
    this.setActiveName(fromItem?.name || '');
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
    // Les converses de Codi d'abans s'obren des de la llista dels Vents
    // (code-in-vents.js) amb /?conv=<nom>: es reprenen aquí i el paràmetre se'n va.
    const conv = new URLSearchParams(location.search).get('conv');
    this.load().then(() => {
      if (!conv) return;
      history.replaceState(null, '', location.pathname + location.hash);
      G().setView?.('agent');
      return this.obre(conv);
    }).catch(() => {});
  },
  async load() {
    this.loading = true;
    this.loadError = false;
    this.draw();
    const asked = window.gregalSession || 'default';
    try {
      const [r, projects] = await Promise.all([G().api('/api/sessions'), G().api('/api/workspaces').then(async r => r.ok ? (await r.json()).workspaces || [] : []).catch(() => [])]);
      this.projects = projects;
      if (r.ok) {
        this.items = (await r.json()) || [];
        // «current» és la conversa de la sessió que hi havia quan ha sortit
        // la petició: si mentrestant s'ha canviat de pestanya, és d'una altra
        // i marcaria com a oberta la que no ho és (i no tindria punt de no
        // llegida). Llavors mana la sessió d'ara.
        if ((window.gregalSession || 'default') === asked) {
          const cur = this.items.find(c => c.current);
          this._activeName = cur?.name || '';
        } else {
          this.items.forEach(c => { c.current = !!this._activeName && c.name === this._activeName; });
          this.setActiveBySession(window.gregalSession || 'default');
        }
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
    // A summary may arrive just after the end-of-turn refresh. Use the
    // existing session poll without replacing titles with a tab's custom label.
    let renamed = false;
    for (const live of this._liveSessions) {
      if (!live.conversation || !live.conversation_title) continue;
      const item = this.items.find(c => c.name === live.conversation);
      if (item && item.title !== live.conversation_title) {
        item.title = live.conversation_title;
        renamed = true;
      }
    }
    const first = !this._liveReceived;
    this._liveReceived = true;
    const signature = this._liveSessions.map(s => s.id + ':' + (s.conversation || '') + ':' + (s.busy ? 1 : 0) + ':' + (s.waiting || window.gregalPendingInteractions?.has(s.id) ? 1 : 0)).join('|');
    if (renamed || first || signature !== this._liveSignature) { this._liveSignature = signature; this.draw(); }
  },
  // Els desplegats es recorden entre obertures (localStorage) i entre
  // redibuixos (canvi d'idioma, recàrrega de la llista, un torn que acaba...).
  openState() {
    if (!this._open) this._open = loadOpen();
    return this._open;
  },
  // currentProject és el projecte de la carpeta d'ara: el que diu el
  // servidor per a aquesta carpeta i, si no la llista, el repo del worktree
  // o la carpeta mateixa.
  currentProject() {
    const cwd = G().state?.cwd || window.gregalCwd || '';
    if (!cwd) return '';
    const entry = this.projects.find(p => p && normPath(p.path) === normPath(cwd));
    return entry ? projectOf(entry) : projectOf({ workspace: cwd });
  },
  // Un projecte que no s'ha tocat mai surt desplegat si és el d'ara, i
  // plegat si no. La ruta es compara normalitzada perquè la mateixa carpeta
  // pot arribar amb o sense barra final.
  projectExpanded(path) {
    const key = normPath(path);
    const st = this.openState().p;
    if (Object.prototype.hasOwnProperty.call(st, key)) return !!st[key];
    return !!key && key === normPath(this.currentProject());
  },
  toggleProject(path) {
    const st = this.openState();
    st.p[normPath(path)] = !this.projectExpanded(path);
    saveOpen(st);
    this.draw();
  },
  // Les subsessions surten desplegades fins que algú plega la mare: només
  // es desa el que s'ha plegat.
  groupExpanded(name) {
    return !Object.prototype.hasOwnProperty.call(this.openState().c, name);
  },
  toggleGroup(name) {
    const st = this.openState();
    if (this.groupExpanded(name)) st.c[name] = 0; else delete st.c[name];
    saveOpen(st);
    this.draw();
  },
  reveal(name) {
    const c = this.items.find(x => x.name === name);
    if (!c) return;
    const st = this.openState();
    const chain = ancestorsOf(this.items, name);
    let touched = false;
    chain.forEach(n => { if (Object.prototype.hasOwnProperty.call(st.c, n)) { delete st.c[n]; touched = true; } });
    const top = chain.length ? this.items.find(x => x.name === chain[0]) : c;
    const dir = projectOf(top);
    if (dir && !this.projectExpanded(dir)) { st.p[normPath(dir)] = true; touched = true; }
    if (touched) saveOpen(st);
  },
  forgetSession(id) {
    const map = resumedSessions();
    let changed = false;
    Object.keys(map).forEach(name => { if (map[name] === id) { delete map[name]; changed = true; } });
    if (changed) { try { localStorage.setItem(resumedSessionsKey, JSON.stringify(map)); } catch (e) {} }
    this.draw();
  },
  // Unsent sessions have no saved conversation yet. Keep them reachable
  // without duplicating a conversation as soon as the server assigns a name.
  drawDrafts() {
    const box = $('sessionDrafts'), tabs = window.gregalPanels?.sessions;
    if (!box || !tabs) return;
    const live = this._liveSessions, drafts = tabs.drafts();
    const groups = new Map(Array.from(document.querySelectorAll?.('.project-drafts') || [], el => [el.dataset.folder,el]));
    const targets = new Map([box, ...groups.values()].map(el => [el, []]));
    const rows = live.filter(s => live.length > 1 && !s.conversation && !this.items.some(c => c.live_session === s.id) &&
      (tabs.hasUnsent(s.id) || s.busy || s.id === tabs.current));
    rows.forEach(s => {
      const current = s.id === tabs.current;
      const title = s.title || drafts[s.id]?.trim().slice(0,100) || gregalT('sessions.untitled');
      const project = s.project || s.cwd?.split(/[\\/]/).filter(Boolean).pop() || '';
      const state = s.waiting ? gregalT('sessions.needsInputLabel') : s.busy ? gregalT('sessions.workingLabel') :
        gregalT('sessions.draftLabel');
      if (this.filtre && !(title + ' ' + project + ' ' + state).toLowerCase().includes(this.filtre)) return;
      const target = groups.get(normPath(worktreeOf(s.cwd)?.repo || s.cwd)) || box;
      const detail = target === box ? project : s.worktree;
      targets.get(target).push('<div class="session-draft"><button type="button" class="open-draft" data-session="' + esc(s.id) +
        '" aria-current="' + current + '" title="' + esc(title) + '">' +
        '<span>' + esc(title) + '</span><small>' + esc([state,detail].filter(Boolean).join(' · ')) + '</small></button>' +
        (s.id === 'default' ? '' : '<button type="button" class="close-draft" aria-label="' +
          esc(gregalT('sessions.closeDraft') + ' ' + title) + '">×</button>') + '</div>');
    });
    for (const [target, lines] of targets) {
      const markup = lines.join('');
      if (target._rendered === markup) continue;
      target._rendered = markup;
      target.hidden = !markup;
      target.innerHTML = markup;
      target.onclick = e => {
        const row = e.target.closest('.session-draft');
        if (!row) return;
        const id = row.querySelector('.open-draft').dataset.session;
        if (e.target.closest('.close-draft')) tabs.close(id);
        else tabs.switchTo(id).then(() => { if (tabs.current === id) $('in')?.focus(); });
      };
    }
  },
  draw() {
    const box = $('convs');
    if (!box) { this.drawDrafts(); return; }
    if (this.loading && !this.items.length) {
      box.innerHTML = '<div class="conv-empty">' + esc(gregalT('conv.loading') || 'Loading conversations…') + '</div>';
      return;
    }
    if (this.loadError && !this.items.length) {
      box.innerHTML = '<div class="conv-empty">' + esc(gregalT('conv.error.load') || 'Could not load conversations.') +
        ' <button type="button" class="conv-empty-act" data-conv-retry>' + esc(gregalT('ui.offline.retry') || 'Try again') + '</button></div>';
      const retry = box.querySelectorAll?.('[data-conv-retry]')[0]; if (retry) retry.onclick = () => this.load();
      return;
    }
    const q = this.filtre;
    // Cada conversa en un sol lloc: projectes a dalt (amb les subsessions
    // niuades a sota de la mare), la resta a la llista general per dates, i
    // les de carpetes que ja no existeixen apartades amb l'opció d'esborrar-les.
    // A la barra neta (Codi) les fixades van a dalt de tot, abans dels projectes.
    const pinBox = $('pinnedConvs');
    const tree = sidebarTree(this.items, { filter: q, pinnedFirst: !!pinBox });
    if (window.gregalMode?.isSimple?.()) aplanaArbre(tree);
    const msgsWord = gregalT('conv.messages') || 'messages';
    const delTitle = gregalT('conv.delete.title') || 'Delete this conversation';
    const delAria = gregalT('conv.delete.aria') || 'Delete';
    const pinLabel = gregalT('conv.pin') || 'Pin', unpinLabel = gregalT('conv.unpin') || 'Unpin';
    const expLabel = gregalT('conv.export') || 'Export or share';
    const subLabel = gregalT('conv.subsessions') || 'Subsessions';
    const liveById = new Map(this._liveSessions.map(s => [s.id, s]));
    // Una conversa pot estar oberta en una sessió viva que no és la que
    // recordem (una pestanya nova, el mòbil): també la busquem pel nom.
    const liveByConversation = new Map();
    this._liveSessions.forEach(s => {
      if (s && s.conversation && (!liveByConversation.has(s.conversation) || s.busy)) liveByConversation.set(s.conversation, s);
    });
    const resumed = resumedSessions();
    const liveState = c => {
      const sessionId = c.live_session || resumed[c.name] || (c.current ? window.gregalSession : '');
      // Una sessió que ara té oberta una altra conversa no és d'aquesta: totes
      // les represes a «default» n'heretaven el «Treballant» (F5).
      const byId = sessionId ? liveById.get(sessionId) : null;
      const live = (byId && (!byId.conversation || byId.conversation === c.name) ? byId : null) || liveByConversation.get(c.name) || null;
      // `live_busy` és una foto de quan es va carregar la llista desada. Un
      // cop tenim la llista viva (cada 5 s), mana ella: una sessió que ja no
      // hi és (acabada, tancada, servidor reiniciat) no està treballant.
      const busy = live ? !!live.busy : (this._liveReceived ? false : !!c.live_busy);
      const pending = !!((live && live.waiting) || (sessionId && window.gregalPendingInteractions?.has(sessionId)));
      return { busy, pending };
    };
    // Una fila plegada (mare o projecte) no diu «Treballant»: només un punt
    // discret, perquè no es perdi de vista la feina que hi ha a dins.
    const byName = new Map(this.items.map(c => [c.name, c]));
    const isCurrentConv = c => (this._activeName ? c.name === this._activeName : !!c.current);
    // Sense llegir: una conversa que treballava i ja no, i que no és la que
    // tens oberta. Obrir-la ho treu.
    const unread = unreadConversations();
    let unreadChanged = false;
    if (!this._wasBusy) this._wasBusy = new Map();
    this.items.forEach(c => {
      const { busy, pending } = liveState(c);
      const was = this._wasBusy.get(c.name);
      this._wasBusy.set(c.name, busy);
      if (isCurrentConv(c)) { if (unread.delete(c.name)) unreadChanged = true; }
      else if (was && !busy && !pending && !unread.has(c.name)) { unread.add(c.name); unreadChanged = true; }
    });
    if (unreadChanged) saveUnread(unread);
    const workingLabel = gregalT('sessions.workingLabel') || 'Working';
    const unreadLabel = gregalT('conv.unread') || 'Finished: not opened yet';
    const innerDot = names => {
      const states = names.map(n => byName.get(n)).filter(Boolean).map(liveState);
      const pending = states.some(s => s.pending), busy = states.some(s => s.busy);
      const nou = names.some(n => unread.has(n));
      if (!pending && !busy && !nou) return '';
      const label = pending ? (gregalT('conv.inner.waiting') || 'A conversation inside needs input')
        : busy ? (gregalT('conv.inner.busy') || 'A conversation inside is working') : unreadLabel;
      return '<span class="conv-inner-dot' + (pending ? ' waiting' : busy ? '' : ' unread') + '" title="' + esc(label) + '" aria-label="' + esc(label) + '"></span>';
    };
    this._innerDot = innerDot;
    const fila = (c, place, { depth = 0, kids = 0, open = false, inner = '' } = {}) => {
      // kids compta totes les subsessions (també les filles de les filles).
      const { busy, pending } = liveState(c);
      // Treballant: tres punts que fan onada, sense text (el diu el títol).
      const status = pending ? '<span class="conv-live-state waiting">' + esc(gregalT('sessions.needsInputLabel') || 'Needs input') + '</span>'
        : busy ? '<span class="conv-live-state busy" role="img" title="' + esc(workingLabel) + '" aria-label="' + esc(workingLabel) + '"><i></i><i></i><i></i></span>'
          : unread.has(c.name) ? '<span class="conv-unread" role="img" title="' + esc(unreadLabel) + '" aria-label="' + esc(unreadLabel) + '"></span>' : '';
      const isCurrent = isCurrentConv(c);
      const twist = kids ? '<button class="conv-twist" aria-expanded="' + open + '" title="' + esc(subLabel + ' · ' + kids) + '" aria-label="' + esc(subLabel + ' · ' + titolVisible(c)) + '">' +
        '<svg viewBox="0 0 16 16" aria-hidden="true" focusable="false"><path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg></button>' : '';
      return '<div class="conv' + (isCurrent ? ' current' : '') + (kids ? ' has-kids' : '') + (depth ? ' sub' : '') + '" data-name="' + esc(c.name) + '" title="' +
      esc(titolVisible(c) + ' · ' + c.msgs + ' ' + msgsWord + (c.when ? ' · ' + c.when : '')) + '">' +
      '<span class="conv-t">' + esc(titolVisible(c)) + '</span>' + twist + status + (kids && !open ? inner + '<span class="conv-kids">' + kids + '</span>' : '') + xipProjecte(c, place) +
      '<button class="conv-pin' + (c.pinned ? ' pinned' : '') + '" title="' + esc(c.pinned ? unpinLabel : pinLabel) + '" aria-label="' + esc(c.pinned ? unpinLabel : pinLabel) + '">★</button>' +
      '<button class="conv-exp" title="' + esc(expLabel) + '" aria-label="' + esc(expLabel) + '" aria-haspopup="menu">⤓</button>' +
      '<button class="conv-x" title="' + esc(delTitle) + '" aria-label="' + esc(delAria) + '">×</button></div>';
    };
    // Una mare i les seves subsessions, niuades i plegables. Amb la cerca
    // tot surt desplegat perquè es vegi el que troba.
    const node = (n, place, depth = 0) => {
      const names = treeNames(n.children);
      const kids = names.length;
      const open = kids > 0 && (!!q || this.groupExpanded(n.c.name));
      let html = fila(n.c, place, { depth, kids, open, inner: open ? '' : innerDot(names) });
      if (open) html += '<div class="conv-children" role="group">' + n.children.map(k => node(k, place, depth + 1)).join('') + '</div>';
      return html;
    };
    this.drawProjects(tree.projects, node, tree.missing);
    this.drawDrafts();
    let html = '';
    const pinnedHtml = tree.pinned.length ? '<div class="conv-grup">' + esc(gregalT('conv.pinned') || 'Pinned') + '</div>' + tree.pinned.map(n => node(n, '')).join('') : '';
    if (pinBox) pinBox.innerHTML = pinnedHtml; else html += pinnedHtml;
    // «Altres» sense res no diu res: s'amaga, també quan la cerca troba coses en
    // un altre lloc. Si no en troba enlloc, s'hi queda el «Cap conversa» i l'esborrar.
    const elsewhere = tree.pinned.length > 0 || [...tree.projects.values()].some(p => p.nodes.length);
    $('conversationNav')?.classList.toggle('sense-altres', !!pinBox && !tree.general.length && this.items.length > 0 && (!q || elsewhere));
    if (tree.general.length) {
      const grups = new Map();
      tree.general.forEach(n => { const g = grup(n.c.at); if (!grups.has(g.nom)) grups.set(g.nom, []); grups.get(g.nom).push(n); });
      for (const [nom, nodes] of grups) html += '<div class="conv-grup">' + esc(nom) + '</div>' + nodes.map(n => node(n, '')).join('');
    }
    const redundant = !q && !html && !this.items.length && !!$('projectList')?.querySelector?.('.conv-empty');
    const other = $('convToggle')?.closest?.('.conv-head');
    if(other) other.hidden=redundant;
    if (!html && !redundant) {
      const empty = q ? (gregalT('conv.empty.search') || 'No conversations match.')
        : this.items.length ? (gregalT('conv.empty.general') || 'Conversations outside any project show up here.')
          : (gregalT('conv.empty.none') || 'No conversations yet.');
      // Una cerca sense resultats es pot desfer d'un clic (abans calia esborrar el text a mà).
      html = '<div class="conv-empty">' + esc(empty) + (q ? ' <button type="button" class="conv-empty-act" data-conv-clear>' + esc(gregalT('conv.search.clear') || 'Clear search') + '</button>' : '') + '</div>';
    }
    box.innerHTML = html;
    const clear = box.querySelectorAll('[data-conv-clear]')[0];
    if (clear) clear.onclick = () => { const i = $('convSearch'); if (i) { i.value = ''; i.focus(); } this.filtre = ''; this.draw(); };
    [...box.querySelectorAll('.conv-more'), ...($('projectList')?.querySelectorAll('.conv-more') || [])].forEach(el => {
      el.onclick = e => {
        e.stopPropagation();
        const path = el.dataset.projectMore;
        if (this.allRows.has(path)) this.allRows.delete(path); else this.allRows.add(path);
        this.draw();
      };
    });
    [...box.querySelectorAll('.conv'), ...($('projectList')?.querySelectorAll('.conv') || []), ...(pinBox?.querySelectorAll('.conv') || [])].forEach(el => {
      el.onclick = e => {
        if (e.target.closest('.conv-twist')) { e.stopPropagation(); this.toggleGroup(el.dataset.name); return; }
        if (e.target.classList.contains('conv-x')) { this.esborra(el.dataset.name); return; }
        if (e.target.classList.contains('conv-exp')) { window.gregalExport?.openMenu(e.target, el.dataset.name); return; }
        if (e.target.classList.contains('conv-pin')) { this.fixa(el.dataset.name, !e.target.classList.contains('pinned')); return; }
        this.obre(el.dataset.name);
      };
    });
  },
  // Una carpeta amb moltes converses en mostra les més recents: la resta,
  // a un clic. Sense això, un projecte amb 40 sessions omple tota la barra.
  // El límit compta converses de primer nivell: les subsessions van amb la mare.
  allRows: new Set(),
  projectRows(path, nodes, node) {
    const limit = 6;
    const all = this.allRows.has(path) || nodes.length <= limit + 1;
    const shown = all ? nodes : nodes.slice(0, limit);
    let html = shown.map(n => node(n, path)).join('');
    if (nodes.length > limit + 1) {
      const label = all ? (gregalT('conv.less') || 'Show fewer')
        : (gregalT('conv.more') || 'Show {n} more').replace('{n}', nodes.length - limit);
      html += '<button class="conv-more" data-project-more="' + esc(path) + '">' + esc(label) + '</button>';
    }
    return html;
  },
  drawProjects(grouped = new Map(), node = () => '', missing = []) {
    const box = $('projectList');
    if (!box) return;
    // Els projectes amb converses, en ordre de la més recent, i després les
    // carpetes registrades que encara no en tenen. Una carpeta que no és cap
    // projecte (la d'usuari) o un worktree (va amb el seu repo) no hi surt sola.
    const projects = new Map();
    for (const [key, g] of grouped) projects.set(key, { path: g.path, nodes: g.nodes });
    const goneFolders = [];
    for (const p of this.projects) {
      if (!p || !p.path) continue;
      const dir = projectOf(p);
      if (!dir) continue;
      const key = normPath(dir);
      if (p.missing) { if (!projects.has(key) && normPath(p.path) === key) goneFolders.push(p); continue; }
      if (!projects.has(key)) projects.set(key, { path: dir, nodes: [] });
      if (normPath(p.path) === key && p.name) projects.get(key).name = p.name;
    }
    const cur = normPath(this.currentProject());
    // El projecte d'ara surt obert la primera vegada i es queda així: canviar
    // a una conversa d'un altre projecte no ha de plegar el d'abans.
    const st = this.openState();
    if (cur && !Object.prototype.hasOwnProperty.call(st.p, cur)) { st.p[cur] = true; saveOpen(st); }
    const nameOf = p => p.name || baseName(p.path);
    const sameName = new Map();
    for (const p of projects.values()) { const n = nameOf(p).toLowerCase(); sameName.set(n, (sameName.get(n) || 0) + 1); }
    // Carpetes temporals (sandboxes, proves): fora de la llista si no són
    // la carpeta actual; la cerca les continua trobant.
    const temp = path => /[\\/]AppData[\\/]Local[\\/]Temp[\\/]|^\/tmp\//i.test(path);
    let visible = [...projects.entries()].filter(([key, p]) => this.filtre
      ? (p.nodes.length > 0 || matchesConversation({ workspace: p.path, title: p.name }, this.filtre))
      : (!temp(p.path) || key === cur));
    // El projecte d'ara primer; els altres, per activitat recent.
    visible.sort((a, b) => (b[0] === cur) - (a[0] === cur));
    const limit = 5, hidden = this.filtre || this.allRows.has(':projects') ? 0 : Math.max(0, visible.length - limit);
    const total = visible.length;
    if (hidden) visible = visible.slice(0, limit);
    box.innerHTML = visible.map(([key, p]) => {
      const name = nameOf(p);
      // Dues carpetes amb el mateix nom (tres «ws»): la carpeta de sobre les distingeix.
      const parent = sameName.get(name.toLowerCase()) > 1 ? p.path.replace(/[\\/]+$/, '').split(/[\\/]/).slice(-2, -1)[0] || '' : '';
      const expanded = (!!this.filtre && p.nodes.length > 0) || this.projectExpanded(p.path);
      const rows = expanded ? '<div class="project-conversations" role="group"><div class="project-folder" title="'+esc(gregalT('shell.projectFolder'))+'">'+esc(p.path)+'</div>' +
        '<div class="project-drafts" data-folder="' + esc(key) + '" hidden></div>' +
        (p.nodes.length ? this.projectRows(p.path, p.nodes, node) : '<div class="conv-empty">'+esc(gregalT('conv.empty.none') || 'No conversations yet.')+'</div>') + '</div>' : '';
      const count = !expanded && p.nodes.length ? (this._innerDot?.(treeNames(p.nodes)) || '') + '<span class="project-count">' + treeNames(p.nodes).length + '</span>' : '';
      // La icona real si el projecte en té (cau + un sol demanament).
      demanaIconaSiCal(p.path);
      return '<section class="sidebar-project' + (key === cur ? ' selected' : '') + '"><div class="sidebar-project-row"><button class="project-open" data-path="'+esc(p.path)+'" aria-expanded="'+expanded+'" title="'+esc(p.path)+'"><span class="project-chevron" aria-hidden="true">'+(expanded?'⌄':'›')+'</span>'+projectIcons.span(p.path)+'<span class="project-name">'+esc(name)+'</span>'+(parent?'<span class="project-parent">'+esc(parent)+'</span>':'')+count+'</button><button class="project-new" data-path="'+esc(p.path)+'" title="'+esc(gregalT('shell.newProjectChat'))+'" aria-label="'+esc(gregalT('shell.newProjectChat')+' · '+name)+'">＋</button></div>' +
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
      const st = this.openState();
      st.p[normPath(path)] = true;
      saveOpen(st);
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
    if (!await (globalThis.gregalConfirm||confirm)(tpl.replace('{n}', list.length), { danger: true })) return;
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
    if (!await (globalThis.gregalConfirm||confirm)(confirmTpl.replace('{title}', title), { danger: true })) return;
    try {
      const r = await G().api('/api/sessions?name=' + encodeURIComponent(name), { method: 'DELETE' });
      if (!r.ok) { G().sys((gregalT('conv.delete.error') || 'Could not delete: ') + await r.text()); return; }
    } catch (e) { G().sys(String(e.message || e)); return; }
    await this.load();
  },
};
// Canviar de mode repinta la llista: plana en simple, per projectes en desenvolupador.
if (typeof document !== 'undefined' && document.addEventListener) document.addEventListener('gregal:mode', () => { try { convs.draw(); } catch (e) {} });
