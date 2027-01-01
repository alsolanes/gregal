// El cor de la interfície: estat, torn, transcripció i controls. Era un <script> dins
// d'index.html; es carrega al mateix punt i de la mateixa manera (clàssic, sense defer),
// de manera que les seves constants i funcions continuen sent globals de la pàgina.
const $ = id => document.getElementById(id);
const main = $('main'), hero = $('hero'), input = $('in');
let state = {}, agentMode = false, goalMode = false, sending = false;
// Una tirada pertany a la seva pestanya. La UI pot mostrar una altra sessió
// mentre el worker i el registre d'esdeveniments continuen al servidor.
const runningAgentSessions = new Set();
const stoppedVisualSessions = new Set();
const runVisualTokens = new Map();
const runEventHandlers = new Map();
window.gregalRunEventHandlers = runEventHandlers;
const activeTurnSummaryCancel = new Map();
const pendingInteractions = new Map();
window.gregalPendingInteractions = pendingInteractions;
// El títol compta qui espera resposta, com a agent-office: sense mirar la
// pestanya ja se sap si cal tornar. Sense estat previ: es deriva del títol
// actual traient un prefix "(N)" antic, així sobreviu al canvi d'idioma.
function paintPendingTitle() {
  const clean = document.title.replace(/^\(\d+\) /, '');
  const n = pendingInteractions.size;
  const want = n > 0 ? '(' + n + ') ' + clean : clean;
  if (document.title !== want) document.title = want;
}
let currentView = 'agent';
// Dos productes sobre la mateixa web (serve.go): Gregal Codi a / i Gregal
// Vents a /vents/. Cadascun ensenya només les seves vistes; demanar una vista
// de l'altre porta a la portada pròpia (el xat o els vents).
// Tres productes: Gregal Codi (/), Gregal Vents (/vents/) i Gregal Jocs
// (/jocs/: l'Arena i la lliga), cadascun amb les seves vistes.
const PRODUCT = ['vents', 'jocs'].includes(document.documentElement.dataset.product) ? document.documentElement.dataset.product : 'codi';
const PRODUCT_VIEWS = {
  codi: ['agent', 'backlog', 'drassana', 'equip', 'kanban', 'programat', 'mcp', 'activitat', 'github', 'office', 'team', 'canvis', 'fitxers', 'knowledge', 'memoria', 'publicacions', 'terminal', 'navegador', 'grafs', 'workshop'],
  vents: ['vents', 'raco', 'automatitzacions', 'memoria', 'publicacions'],
  jocs: ['arena', 'partits'],
};
const PRODUCT_HOME = { codi: 'agent', vents: 'vents', jocs: 'arena' };
const productAllows = v => PRODUCT_VIEWS[PRODUCT].includes(v);
const productHome = () => PRODUCT_HOME[PRODUCT];
window.gregalProduct = PRODUCT;
currentView = productHome();
// Mantén la llista base estable per als clients antics; el mode autònom
// s'afegeix al cicle de la UI sense trencar els integradors que llegeixen la
// declaració inicial.
const MODES = ['code', 'chat', 'goal'];
MODES.push('autonomous', 'plan');
// uiMode és el botó que es veu (agent/access.go): Pregunta (chat), Planifica
// (plan) o Actua (act). inspect es mostra com a Pregunta; goal com a
// Planifica; autonomous i debug com a Actua.
const uiMode = m => (m === 'chat' || m === 'inspect') ? 'chat' : (m === 'plan' || m === 'goal') ? 'plan' : 'act';
// Funció, no taula: una taula es congela en carregar el mòdul, quan
// gregalT encara no existeix, i tampoc seguiria un canvi d'idioma. És
// exactament el que ja va passar amb la paleta d'ordres del TUI.
const modeBadge = m => ({code:'◆ ' + gregalT('mode.codi'), chat:'◇ ' + gregalT('mode.xat'), goal:'◆ ' + gregalT('mode.objectiu'), autonomous:'≋ ' + gregalT('mode.autonom'), debug:'⌕ ' + gregalT('mode.debug'), plan:'◇ ' + gregalT('mode.plan')})[m];
// El text del camp depèn del mode; les claus es tradueixen a i18n.js.
const MODE_PLACE = { code:'composer.ph', chat:'composer.ph.chat', goal:'composer.ph.goal', autonomous:'composer.ph', debug:'composer.ph.debug', plan:'composer.ph.plan' };
// gregalT és el pont cap a i18n.js per al codi d'aquesta pàgina, que no és
// un mòdul i per tant no pot importar. panels.js el posa en arrencar; fins
// llavors, la clau tal qual (dura mil·lisegons i no es veu).
const gregalT = k => (window.gregalT ? window.gregalT(k) : '');
const SIMPLE_MODES = ['chat', 'plan', 'act'];
const nextMode = () => window.gregalModeCycle.next(uiMode(state.mode || 'code'), SIMPLE_MODES);
// Icones del botó d'enviar: fletxa amunt per enviar, quadrat per aturar.
// Amb textContent el botó perdia l'SVG i tornava a un caràcter solt.
const ICONA_ENVIA = '<svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 19V5M5 12l7-7 7 7"/></svg>';
const ICONA_ATURA = '<svg viewBox="0 0 24 24" width="15" height="15" fill="currentColor" aria-hidden="true"><rect x="6" y="6" width="12" height="12" rx="2"/></svg>';
const sendLabel = () => sending && !input.value.trim() ? ICONA_ATURA : ICONA_ENVIA;
const mobile = matchMedia('(max-width:760px)');
const escapeHTML = s => String(s || '').replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;');
function setView(view, loadedChanges = null) {
  // Accions dins dels vents han de conservar el seu espai de treball. Una
  // crida accidental a «agent» des d'un botó intern no les envia al xat.
  if (view === 'agent' && currentView === 'vents' && window.gregalWindClickActive) return;
  const previousView = currentView;
  // Els Objectius ara són tasques del backlog: qui demana la vista vella hi va a parar.
  if (view === 'objectius') view = 'backlog';
  // Les vistes dels plugins apagats (app/plugins.js) no s'obren.
  if (window.gregalPlugins && !window.gregalPlugins.viewAllowed(view)) view = 'agent';
  currentView = ['agent','backlog','drassana','equip','vents','raco','partits','arena','kanban','programat','automatitzacions','mcp','activitat','github','office','team','canvis','fitxers','knowledge','memoria','publicacions','terminal','navegador','grafs','workshop'].includes(view) ? view : productHome();
  if (!productAllows(currentView)) currentView = productHome();
  // Fora del Codi, les vistes que no són la dels vents no porten res del codi
  // (sessió nova, projectes, converses de l'agent, carpeta del projecte).
  document.body.classList.toggle('product-bare', PRODUCT !== 'codi' && currentView !== 'vents');
  const dockTool = !!window.gregalShell?.isTool(currentView);
  const agent = currentView === 'agent' || dockTool;
  window.gregalShell?.sync(currentView);
  hero.hidden = !agent || main.classList.contains('on'); main.hidden = !agent; $('composer').hidden = !agent;
  $('ventsPage').hidden = currentView !== 'vents';
  $('programatPage').hidden = currentView !== 'programat';
  $('automatitzacionsPage').hidden = currentView !== 'automatitzacions';
  $('racoPage').hidden = currentView !== 'raco';
  $('partitsPage').hidden = currentView !== 'partits';
  $('arenaPage').hidden = currentView !== 'arena';
  $('kanbanPage').hidden = currentView !== 'kanban';
  $('backlogPage').hidden = currentView !== 'backlog';
  $('drassanaPage').hidden = currentView !== 'drassana';
  $('equipPage').hidden = currentView !== 'equip';
  $('mcpPage').hidden = currentView !== 'mcp';
  $('activitatPage').hidden = currentView !== 'activitat';
  $('githubPage').hidden = currentView !== 'github';
  $('officePage').hidden = currentView !== 'office';
  $('canvisPage').hidden = currentView !== 'canvis';
  $('fitxersPage').hidden = currentView !== 'fitxers';
  $('knowledgePage').hidden = currentView !== 'knowledge';
  $('memoriaPage').hidden = currentView !== 'memoria';
  $('publicacionsPage').hidden = currentView !== 'publicacions';
  $('terminalPage').hidden = currentView !== 'terminal';
  $('navegadorPage').hidden = currentView !== 'navegador';
  $('grafsPage').hidden = currentView !== 'grafs';
  $('teamPage').hidden = currentView !== 'team';
  $('workshopPage').hidden = currentView !== 'workshop';
  // A Grafs l'espai és el producte: el llenç necessita amplada i
  // l'inspector de sessió no diu res que ajudi a dibuixar un graf.
  $('inspector').hidden = dockTool || currentView === 'grafs' || currentView === 'team' || currentView === 'workshop';
  document.body.classList.toggle('sense-inspector', !inspectorObert());
  const P = window.gregalPanels;
  if (P) {
    if (previousView === 'workshop' && currentView !== 'workshop') P.workshop?.hide();
    if (currentView === 'workshop' && previousView !== 'workshop') P.workshop?.show();
    if (currentView === 'canvis' && (!loadedChanges || loadedChanges !== P.changes.data)) P.changes.load();
    if (currentView === 'fitxers') P.files.load();
    if (currentView === 'terminal') P.term.load();
    if (currentView === 'grafs') { P.flows.load(); $('grafsPage').focus(); }
  }
  if (currentView === 'workshop') $('workshopPage').focus();
  // Les permisos i preguntes també poden arribar mentre l'usuari mira una
  // altra vista. Torna'ls a obrir quan el fil sigui visible.
  if (agent) {
    resumePendingInteraction(window.gregalSession || 'default', state);
    if (!sending) scheduleQueue(cua);
  }
  if (currentView === 'programat') loadJobsPage();
  if (currentView === 'automatitzacions') window.gregalAutomations?.load();
  if (currentView === 'raco') window.gregalCorner?.load();
  if (currentView === 'partits') window.gregalGames?.load();
  if (currentView === 'arena') window.gregalArena?.load();
  if (currentView === 'kanban') window.gregalKanban?.load();
  if (currentView === 'backlog') window.gregalBacklog?.load();
  if (currentView === 'drassana') window.gregalDrassana?.load();
  if (currentView === 'equip') window.gregalEquip?.load();
  if (currentView === 'vents') window.loadWindsPage?.();
  if (currentView === 'mcp') loadMcpPage();
  if (currentView === 'knowledge' && window.gregalKnowledge) window.gregalKnowledge.load();
  if (currentView === 'memoria') window.gregalExtras?.loadMemory();
  if (currentView === 'publicacions') window.gregalPublications?.load(previousView);
  document.querySelectorAll('[data-view]').forEach(b => {
    // «Agents» agrupa dues vistes (sala en directe i equip): el botó de la
    // barra queda marcat a totes dues.
    const active = b.dataset.view === currentView || (b.dataset.also || '').split(' ').includes(currentView);
    b.classList.toggle('active', active);
    if (b.getAttribute('role') === 'tab') { b.setAttribute('aria-selected', String(active)); return; }
    if (active) b.setAttribute('aria-current','page'); else b.removeAttribute('aria-current');
  });
  document.querySelectorAll('[data-inspector]').forEach(b => b.classList.toggle('active', b.dataset.inspector === currentView));
  $('sideMore').open = false;
  if (mobile.matches) setSide(false);
}
async function loadJobsPage() {
  const box = $('jobsPage');
  if (!box) return;
  const notice = $('jobNotice');
  const showJobNotice = (message, bad = true) => { if (!notice) return; notice.hidden = !message; notice.textContent = message || ''; notice.style.color = bad ? 'var(--red)' : 'var(--muted)'; };
  const jobWhen = () => { $('jobTime').hidden = $('jobKind').value !== 'daily'; $('jobInterval').hidden = $('jobKind').value !== 'interval'; };
  if (!box.dataset.bound) {
    box.dataset.bound = '1';
    $('jobReset').onclick = () => { ['jobName','jobTime','jobInterval','jobPrompt'].forEach(id => $(id).value=''); $('jobKind').value='daily'; $('jobTime').value='09:00'; $('jobEnabled').checked=true; $('jobNotify').checked=false; delete $('jobSave').dataset.id; $('jobForm').firstElementChild.textContent=gregalT('jobs.new'); jobWhen(); };
    $('jobKind').onchange = jobWhen;
    $('jobSave').onclick = async () => {
      try {
        const body = {id:$('jobSave').dataset.id || '', name:$('jobName').value.trim(), kind:$('jobKind').value, time:$('jobTime').value.trim(), interval_h:Number($('jobInterval').value || 0), prompt:$('jobPrompt').value.trim(), enabled:$('jobEnabled').checked, notify:$('jobNotify').checked};
        await jobAction('/api/jobs/save', body); showJobNotice(gregalT('jobs.saved'), false); $('jobReset').click(); $('jobForm').open = false; await loadJobsPage();
      } catch (e) { showJobNotice(gregalT('jobs.saveFailed') + (e.message || e)); }
    };
  }
  try {
    const r = await api('/api/jobs');
    if (!r.ok) throw new Error(await r.text());
    const d = await r.json();
    const jobs = d.jobs || [];
    box.innerHTML = jobs.length ? jobs.map(j => '<div class="job-row"><div class="status-line"><span><b>' + escapeHTML(j.name || j.id) + '</b><small style="display:block;color:var(--muted)">' + escapeHTML(j.prompt || '') + '</small></span><span class="spacer"></span><span class="job-state' + (j.enabled ? ' on' : '') + '">' + escapeHTML(gregalT(j.enabled ? 'jobs.active' : 'jobs.paused')) + (j.next_due ? ' · ' + escapeHTML(j.next_due) : '') + '</span><button class="ghost tiny" data-job-run="' + escapeHTML(j.id) + '">' + escapeHTML(gregalT('jobs.run')) + '</button><button class="ghost tiny" data-job-edit="' + escapeHTML(j.id) + '">' + escapeHTML(gregalT('jobs.edit')) + '</button><button class="ghost tiny" data-job-history="' + escapeHTML(j.id) + '">' + escapeHTML(gregalT('jobs.history')) + '</button><button class="ghost tiny" data-job-delete="' + escapeHTML(j.id) + '">' + escapeHTML(gregalT('jobs.delete')) + '</button></div><div data-job-runs-body hidden style="padding:0 10px 10px;color:var(--muted)"></div></div>').join('') : '<div class="activity-empty">' + escapeHTML(gregalT('jobs.empty')) + '</div>';
    box.querySelectorAll('[data-job-run]').forEach(b => b.onclick = async () => {
      try { await jobAction('/api/jobs/run', {id:b.dataset.jobRun}); await loadJobsPage(); }
      catch (e) { showJobNotice(gregalT('jobs.runFailed') + (e.message || e)); }
    });
    box.querySelectorAll('[data-job-delete]').forEach(b => b.onclick = async () => {
      if (!await (globalThis.gregalConfirm||confirm)(gregalT('jobs.confirmDelete'), { danger: true })) return;
      try { await jobAction('/api/jobs/delete', {id:b.dataset.jobDelete}); await loadJobsPage(); }
      catch (e) { showJobNotice(gregalT('jobs.deleteFailed') + (e.message || e)); }
    });
    box.querySelectorAll('[data-job-history]').forEach(b => b.onclick = async () => {
      const target = b.closest('.job-row').querySelector('[data-job-runs-body]');
      target.hidden = !target.hidden;
      if (target.hidden || target.dataset.loaded) return;
      target.textContent = gregalT('jobs.historyLoading');
      try {
        const r = await api('/api/jobs/runs?job=' + encodeURIComponent(b.dataset.jobHistory));
        if (!r.ok) throw new Error(await r.text());
        const d = await r.json();
        const runs = d.runs || [];
        target.dataset.loaded = '1';
        target.innerHTML = runs.length ? runs.map(x => '<div style="padding:5px 0;border-top:1px solid var(--line)"><b>' + escapeHTML(x.status || '—') + '</b> · ' + escapeHTML(x.started_at || '') + (x.error ? ' · ' + escapeHTML(x.error) : '') + (x.output ? '<small style="display:block;white-space:pre-wrap">' + escapeHTML(String(x.output).slice(0, 240)) + '</small>' : '') + '</div>').join('') : escapeHTML(gregalT('jobs.noRuns'));
      } catch (e) { target.textContent = gregalT('jobs.historyFailed') + (e.message || e); }
    });
    box.querySelectorAll('[data-job-edit]').forEach(b => b.onclick = () => { const j = jobs.find(x => x.id === b.dataset.jobEdit); if (j) { $('jobName').value=j.name||''; $('jobKind').value=j.kind||'manual'; $('jobTime').value=j.time||'09:00'; $('jobInterval').value=j.interval_h||''; $('jobPrompt').value=j.prompt||''; $('jobEnabled').checked=!!j.enabled; $('jobNotify').checked=!!j.notify; $('jobSave').dataset.id=j.id; $('jobForm').firstElementChild.textContent=gregalT('jobs.edit'); jobWhen(); $('jobForm').open = true; $('jobPrompt').focus(); } });
  } catch (e) { box.innerHTML = '<div class="activity-empty">' + escapeHTML(gregalT('jobs.loadFailed')) + escapeHTML(e.message || e) + '</div>'; }
}
async function jobAction(path, body) {
  const r = await api(path, {method:'POST', body:JSON.stringify(body)});
  if (!r.ok) { const msg = await r.text(); throw new Error(msg || ('HTTP ' + r.status)); }
  return r.json();
}
async function loadMcpPage() {
  const box = $('mcpPageBody'); if (!box) return;
  // Connectar (OAuth), afegir i treure servidors: app/connectors.js.
  if (typeof window !== 'undefined' && window.gregalConnectors) return window.gregalConnectors.load(box, { api, T: gregalT, esc: escapeHTML });

  try {
    const r = await api('/api/mcp'); if (!r.ok) throw new Error(await r.text());
    const d = await r.json();
    // L'estat (connected/error) és un codi del servidor; el resum «inactiu»
    // també, i surt en l'idioma de la UI. La resta del resum ja ve traduït.
    const statusLabel = st => (st === 'connected' || st === 'error') ? gregalT('mcp.status.' + st) : st;
    const servers = (d.servers || []).map(s => '<div class="status-line" style="padding:10px 0;border-bottom:1px solid var(--line)"><b>' + escapeHTML(s.name) + '</b><span class="spacer"></span><span class="' + (s.status === 'connected' ? 'ok' : 'bad') + '">' + escapeHTML(statusLabel(s.status)) + '</span>' + (s.error ? '<small style="display:block;color:var(--red)">' + escapeHTML(s.error) + '</small>' : '') + '</div>').join('');
    const tools = (d.tools || []).map(escapeHTML).join(' · ');
    const summary = !d.summary || d.summary === 'inactiu' || d.summary === 'inactive' ? gregalT('mcp.inactive') : d.summary;
    box.innerHTML = '<div class="status-line"><b>' + escapeHTML(summary) + '</b></div>' + (servers || '<div class="activity-empty">' + escapeHTML(gregalT('mcp.empty')) + '</div>') + (tools ? '<p class="page-copy" style="margin-top:12px"><b>' + escapeHTML(gregalT('mcp.tools')) + '</b> ' + tools + '</p>' : '');
  } catch (e) { box.innerHTML = '<div class="activity-empty">' + escapeHTML(gregalT('mcp.loadFailed')) + escapeHTML(e.message || e) + '</div>'; }
}
function setSide(open) {
  if (mobile.matches) $('side').classList.remove('compact');
  $('side').classList.toggle('closed', !open);
  $('sideShade').classList.toggle('on', open && mobile.matches);
  $('menu').setAttribute('aria-expanded', String(open));
  try { localStorage.setItem('gregal_side', open ? 'open' : 'closed'); } catch (e) {}
}
function sideCompacta() {
  try { return localStorage.getItem('gregal_side_compact') === '1'; } catch (e) { return false; }
}
function setSideCompact(compact) {
  const side = $('side');
  if (!side || mobile.matches) return;
  side.classList.toggle('compact', compact);
  const b = $('sideCompact');
  if (b) {
    // La fletxa (SVG) gira amb aria-pressed (refine.css): no s'hi escriu cap glif.
    b.dataset.i18nTitle = compact ? 'ui.sidebarExpand' : 'ui.sidebarCompact';
    b.title = gregalT(b.dataset.i18nTitle);
    b.setAttribute('aria-pressed', compact ? 'true' : 'false');
  }
  try { localStorage.setItem('gregal_side_compact', compact ? '1' : '0'); } catch (e) {}
}
if (mobile.matches) setSide(false);
else {
  // Escriptori: respecta l'última preferència (oberta per defecte).
  try { if (localStorage.getItem('gregal_side') === 'closed') setSide(false); } catch (e) {}
  setSideCompact(sideCompacta());
}
// Menú ⋯: accions secundàries fora de la capçalera. Es tanca sol en triar,
// clicant fora o amb Esc.
function setMore(open) {
  const m = $('moreMenu');
  m.hidden = !open;
  $('moreBtn').setAttribute('aria-expanded', String(open));
  if (open) {
    const r = $('moreBtn').getBoundingClientRect();
    m.style.maxHeight = Math.max(80, innerHeight - r.bottom - 14) + 'px';
    m.style.top = (r.bottom + 6) + 'px';
    m.style.right = Math.max(8, innerWidth - r.right) + 'px';
  }
}
$('moreBtn').onclick = e => { e.stopPropagation(); setMore($('moreMenu').hidden);
  if (!e.detail && !$('moreMenu').hidden) moreItems()[0]?.focus();
};
function moreItems() {
  return [...$('moreMenu').querySelectorAll('button:enabled')].filter(b => b.getClientRects().length);
}
$('moreMenu').addEventListener('keydown', e => {
  const items = moreItems(), n = items.length, i = items.indexOf(e.target);
  const next = {ArrowDown:(i+1)%n, ArrowUp:(i+n-1)%n, Home:0, End:n-1}[e.key];
  if (typeof next === 'number' && n) { e.preventDefault(); e.stopPropagation(); items[next].focus(); }
});
document.addEventListener('click', e => {
  if (!$('moreMenu').hidden && !$('moreWrap').contains(e.target)) setMore(false);
});
document.addEventListener('keydown', e => {
  // Si el menú és obert, l'Esc el tanca i prou (no ha d'aturar el torn:
  // el stopTurn global escolta en fase bubble i arribaria igual).
  if (e.key === 'Escape' && !$('moreMenu').hidden) { e.stopPropagation(); setMore(false); $('moreBtn').focus(); }
}, true);
$('moreMenu').addEventListener('click', e => {
  if (e.target.closest('.ghost')) setMore(false);
});
mobile.addEventListener?.('change', e => { setSide(!e.matches); if(!e.matches) setSideCompact(sideCompacta()); });
// Dades de demo: connecta la base de dades de demostració (si cal) i
// demana el dashboard de vendes. També la fa servir el buit de Plots.
window.gregalDemoDashboard = async () => {
  try {
    await window.gregalConnectors.ensureDemo(api);
  } catch (e) {
    sys(gregalT('mcp.loadFailed') + (e.message || e));
    return;
  }
  setView('agent');
  input.value = gregalT('sugg.demo.p');
  sendByMode();
};
// md renderitza el markdown del model amb /app/md.js (títols, llistes,
// cites, taules, enllaços, èmfasi, codi). El d'abans només feia codi,
// negreta i salts de línia i les respostes sortien amb els "##" en cru. Si
// el mòdul no ha carregat, cau al mínim d'abans en comptes de no pintar res.
// mdBo demana el markdown al servidor (goldmark + chroma amb la paleta
// de Gregal) i el posa a l'element ja pintat. El client en té un de
// propi per al text que arriba en directe, que no pot fer un viatge per
// cada fragment, pero no cobreix tot el que els models escriuen: una
// taula en sortia com un paragraf en negreta i el codi mai no ha tingut
// color. Si el servidor no respon, es queda el que ja hi havia.
async function mdBo(text, el) {
  if (!el || !text) return;
  try {
    const r = await api('/api/md', { method: 'POST', body: JSON.stringify({ text, tema: temaActual() }) });
    const j = await r.json();
    if (j && j.html) {
      const cos = el.classList && el.classList.contains('body') ? el : el.querySelector('.body');
      if (cos) cos.innerHTML = j.html;
    }
  } catch (e) { /* el que ja hi ha pintat val */ }
}
// temaActual: el que mira el CSS (data-theme) o el del sistema. Torna el
// nom del tema perquè /api/md pinti el codi amb la seva sintaxi.
function temaActual() {
  const t = document.documentElement.getAttribute('data-theme');
  if (t === 'light') return 'clar';
  if (t === 'dark') return 'fosc';
  if (t === 'negre') return t;
  return window.matchMedia && window.matchMedia('(prefers-color-scheme: light)').matches ? 'clar' : 'fosc';
}
// Text que encara arriba: només es refà el bloc que creix (app/md.js).
function mdLive(body, t) {
  if (window.gregalMD) window.gregalMD.paintLive(body, t); else body.innerHTML = md(t);
}
function md(t) {
  if (window.gregalMD) return window.gregalMD.render(t);
  t = escapeHTML(t);
  t = t.replace(/`([^`\n]+)`/g, '<code>$1</code>');
  t = t.replace(/\*\*([^*]+)\*\*/g, '<b>$1</b>');
  return t.split('\n').join('<br>');
}
main.addEventListener('click', e => {
  if (!e.target.classList.contains('copybtn')) return;
  const code = e.target.closest('.codeblock').querySelector('code').innerText;
  navigator.clipboard.writeText(code);
  e.target.textContent = gregalT('md.copied');
  setTimeout(() => e.target.textContent = gregalT('md.copy'), 1300);
});
// Inici → conversa: mentre escrius, la portada (salutació, lluïssor) i el
// compositor es queden quiets; és en enviar quan el compositor baixa fins al
// lloc de sempre i hi surt el primer missatge. Qualsevol cosa que es pinti a
// la conversa (add, beginWorkGroup) deixa la portada, també un torn que no
// has escrit tu (una conversa que obres, un torn que es reprèn en carregar),
// però només s'anima si acabes d'enviar (marcaSortida): obrir una conversa
// ha d'ensenyar-la al seu lloc, no fer lliscar el camp cada vegada.
function showMain(anima) {
  const fes = () => { hero.hidden = true; hero.style.display = 'none'; main.classList.add('on'); };
  const enviant = sortidaCompositor && Date.now() - sortidaCompositor.t < 1500;
  if (anima && enviant && !hero.hidden && hero.style.display !== 'none') animaSaltCompositor(fes);
  else fes();
}
// Es mesura on era el compositor i on va (FLIP) i el salt es desfà amb un
// transform que s'esvaeix, així el camp no parpelleja ni perd el focus.
// L'origen es pren en prémer Enviar (marcaSortida): entre la tecla i el
// primer missatge, buidar el camp i encendre la barra del torn ja mouen el
// bloc centrat de la portada, i el compositor saltava amunt abans de baixar.
let sortidaCompositor = null;
function marcaSortida() {
  sortidaCompositor = !hero.hidden && hero.style.display !== 'none'
    ? { top: $('composer').getBoundingClientRect().top, t: Date.now() } : null;
}
function animaSaltCompositor(canvi) {
  const comp = $('composer');
  // Un canvi ràpid no ha de mesurar sobre una animació a mig fer: es
  // cancel·la i es parteix de la posició de debò.
  comp.getAnimations().forEach(a => a.cancel());
  const sortida = sortidaCompositor && Date.now() - sortidaCompositor.t < 1500 ? sortidaCompositor.top : null;
  sortidaCompositor = null;
  const abans = sortida ?? comp.getBoundingClientRect().top;
  canvi();
  const salt = abans - comp.getBoundingClientRect().top;
  if (!salt || !comp.animate) return;
  if (window.matchMedia && matchMedia('(prefers-reduced-motion: reduce)').matches) return;
  comp.animate([{ transform: 'translateY(' + salt + 'px)' }, { transform: 'none' }],
    { duration: 340, easing: 'cubic-bezier(.22,.61,.36,1)' });
}
function nearBottom() { return main.scrollHeight - main.scrollTop - main.clientHeight < 140; }
// Seguir el final. Quan ets a baix (o prems «Ves al final») la conversa hi
// queda enganxada i hi torna cada cop que el contingut creix: el text en viu,
// una imatge que acaba de carregar, un bloc que es pinta tard. Abans el botó
// feia un scroll suau fins a l'alçada que hi havia en clicar: la resposta
// continuava creixent i es quedava a mig camí, i el pintat en viu tallava
// l'animació a mitges (el salt). Només et deixa anar que la vista pugi (un
// gest teu, o el scroll mateix) o obrir alguna cosa de la conversa, mai un
// canvi del contingut.
let seguintFinal = true;
// On era la vista i fins on arribava el scroll l'últim cop que es va mirar
// (a cada scroll i cada cop que es fixa el final).
let finalTop = 0, finalMax = 0;
function alFinal() { return main.scrollHeight - main.scrollTop - main.clientHeight < 2; }
function anotaFinal() {
  finalTop = main.scrollTop; finalMax = main.scrollHeight - main.clientHeight;
  // Seguint el final, l'ancoratge de scroll del navegador sobra i enganya:
  // quan s'encongeix alguna cosa més amunt (la línia d'estat d'un grup de
  // feina) baixa scrollTop per no moure el text, i semblava que pugessis tu.
  // Quan llegeixes més amunt torna a fer falta, i es deixa com és.
  main.style.overflowAnchor = seguintFinal ? 'none' : '';
}
function fixaFinal() { if (seguintFinal) main.scrollTop = main.scrollHeight; anotaFinal(); }
// Anar al final a posta (el botó, enviar un missatge). Si hi havia un scroll
// suau en marxa (el navegador de prompts, una tecla), després del salt encara
// n'arriba algun pas cap amunt: durant un moment no compta com a gest teu i
// es torna a fixar.
let finalFins = 0;
function segueixFinal() { seguintFinal = true; finalFins = Date.now() + 200; }
function vesAlFinal() { segueixFinal(); fixaFinal(); paintScrollDown(); }
function deixaFinal() { seguintFinal = false; }
// Si la vista ha pujat i ja no és al final, s'ha deixat de seguir, sigui quin
// sigui el gest: PageUp amb el focus fora de #main, la barra superposada del
// Mac, Ctrl+F o arrossegar una selecció no passen per cap dels gestos de
// sota. Fixar el final només fa créixer scrollTop. Sense ancoratge, l'únic
// que el fa baixar sense tu és que el contingut s'encongeixi (una eina que es
// plega, una conversa més curta) i el navegador retalli la vista: llavors
// queda al final, o el scroll arriba menys lluny que a l'última anotació, i
// no compta.
main.addEventListener('scroll', () => {
  if (alFinal()) seguintFinal = true;
  else if (seguintFinal && Date.now() < finalFins) { fixaFinal(); return; }
  else if (main.scrollTop < finalTop - 1 && main.scrollHeight - main.clientHeight >= finalMax) deixaFinal();
  anotaFinal();
}, { passive: true });
main.addEventListener('wheel', e => { if (e.deltaY < 0) deixaFinal(); }, { passive: true });
let ditFinalY = 0;
main.addEventListener('touchstart', e => { ditFinalY = e.touches[0] ? e.touches[0].clientY : 0; }, { passive: true });
main.addEventListener('touchmove', e => { if (e.touches[0] && e.touches[0].clientY > ditFinalY + 4) deixaFinal(); }, { passive: true });
main.addEventListener('keydown', e => { if (/^(ArrowUp|PageUp|Home)$/.test(e.key) || (e.key === ' ' && e.shiftKey)) deixaFinal(); });
main.addEventListener('gregal:puja', deixaFinal); // el navegador de prompts (app/prompt-nav.js), abans del seu scroll suau
main.addEventListener('pointerdown', e => {
  // La barra de scroll (el clic cau a #main, més enllà de l'amplada útil) o
  // desplegar un bloc (una eina, «Mostra'n més», els detalls d'una targeta):
  // el que s'obre s'ha de quedar on és. Els altres botons no: després de
  // «Permet» o de triar una resposta, la sortida que arriba s'ha de seguir.
  if ((e.target === main && e.offsetX >= main.clientWidth) || (e.target.closest && e.target.closest('summary, [aria-expanded]'))) deixaFinal();
});
const finalRO = typeof ResizeObserver === 'function' ? new ResizeObserver(() => fixaFinal()) : null;
if (finalRO) finalRO.observe(main); // la finestra o el compositor canvien d'alçada
main.addEventListener('load', fixaFinal, true); // imatges i marcs: no fan bombolla
// Icones dels missatges. Dibuixades, no emoji: l'emoji canvia de forma i
// de color a cada sistema, i un botó d'acció ha de ser el mateix a tot
// arreu. Hereten el color del botó (currentColor).
const ICONA = {
  copia: '<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linejoin="round"><rect x="5.5" y="5.5" width="8" height="9" rx="1.5"/><path d="M10.5 3.5v-1a1 1 0 0 0-1-1h-6a1 1 0 0 0-1 1v7a1 1 0 0 0 1 1h1"/></svg>',
  fet: '<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 8.5l3.2 3.2L13 5"/></svg>',
  reintenta: '<svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M13.5 8a5.5 5.5 0 1 1-1.9-4.16"/><path d="M13.5 1.5v3.2h-3.2"/></svg>',
};

// L'inspector (context, objectius, activitat) és útil quan es vol mirar,
// no sempre: plegat per defecte deixa una sola columna de lectura, com a
// Claude i ChatGPT. El botó ▥ el commuta i es recorda.
function inspectorObert() {
  try { return localStorage.getItem('gregal_inspector') === '1'; } catch (e) { return false; }
}
(function () {
  const b = document.getElementById('inspToggle');
  const aplica = () => {
    const on = inspectorObert();
    document.body.classList.toggle('sense-inspector', !on);
    if (b) b.setAttribute('aria-pressed', on ? 'true' : 'false');
  };
  if (b) b.onclick = () => {
    try { localStorage.setItem('gregal_inspector', inspectorObert() ? '0' : '1'); } catch (e) {}
    aplica();
  };
  aplica();
})();

function add(cls, who, html) {
  // El missatge que acabes d'enviar sempre es veu, encara que miressis més amunt
  // (com a Claude i ChatGPT): abans calia «Ves al final» per veure el torn nou.
  // La resta només baixa si seguies el final: mirar si hi eres a prop desfeia
  // un sol pas de roda cap amunt a la targeta següent.
  if (cls === 'u' || !main.classList.contains('on')) segueixFinal();
  showMain(true);
  const d = document.createElement('div'); d.className = 'msg ' + cls;
  // Accions al passar-hi per sobre, com a ChatGPT i Claude: copiar sempre,
  // i tornar-ho a demanar a la resposta (reenvia el que vas escriure tu).
  const acts = c => '<div class="msg-acts">' + c + '</div>';
  // data-i18n-title/aria: aplica() els torna a traduir si es canvia
  // d'idioma amb la conversa ja pintada.
  const copyLabel = escapeHTML(gregalT('btn.copy')), retryLabel = escapeHTML(gregalT('btn.retry'));
  const copiar = '<button class="msg-act" data-act="copy" data-i18n-title="btn.copy" data-i18n-aria="btn.copy" title="' + copyLabel + '" aria-label="' + copyLabel + '">' + ICONA.copia + '</button>';
  if (cls === 'u') d.innerHTML = '<div class="msg-inner"><div class="body">' + html + '</div>' + acts(copiar) + '</div>';
  else if (cls === 'a') d.innerHTML = '<div class="msg-inner"><span class="agent-glyph">≋</span><div class="body">' + html + '</div>' +
    acts(copiar + '<button class="msg-act" data-act="retry" data-i18n-title="btn.retry" data-i18n-aria="btn.retry" title="' + retryLabel + '" aria-label="' + retryLabel + '">' + ICONA.reintenta + '</button>') + '</div>';
  else d.innerHTML = '<div class="body">' + html + '</div>';
  (cls === 't' && workGroupBody() || main).appendChild(d);
  if (cls === 'u') plegaLlarg(d);
  requestAnimationFrame(fixaFinal);
  return d;
}
// Un missatge teu molt llarg (un pla aprovat, un log enganxat) es plega com a
// Claude: se'n veu el començament i «Mostra'n més» el desplega.
function plegaLlarg(d) {
  const cos = d.querySelector('.body');
  if (!cos || cos.scrollHeight <= 360) return;
  cos.classList.add('plegat');
  const b = document.createElement('button');
  b.type = 'button'; b.className = 'plega-btn';
  const pinta = () => { const p = cos.classList.contains('plegat'); b.textContent = gregalT(p ? 'conv.showMore' : 'conv.less'); b.setAttribute('aria-expanded', String(!p)); };
  b.onclick = () => { cos.classList.toggle('plegat'); pinta(); };
  pinta();
  cos.after(b);
}
function sys(t) { return add('sys', '', escapeHTML(t)); }
// Un error del torn: títol curt i el text sencer a «Detalls» (app/error-card.js).
function errSys(m) { const el = window.gregalErrorCard ? add('sys', '', window.gregalErrorCard.errorHTML(m, gregalT)) : sys(gregalT('ui.agent.error') + m); el.classList.add('err'); return el; }

// Grup de feina d'un torn: la narració entre passos, les crides d'eina, el
// pensament i els permisos ja resolts van plegats en un sol desplegable, i
// a sota només queda la resposta final. Obert mentre treballa (es veu el
// progrés), plegat en acabar; si falla, es queda obert per veure on.
let turnGroup = null;
// Si la conversa s'ha repintat (canvi de sessió), el grup ja no és a la
// pàgina: el que arribi va directe a #main en comptes de perdre's.
function workGroupBody() { return turnGroup && turnGroup.isConnected ? turnGroup.querySelector('.wg-body') : null; }
function beginWorkGroup() {
  if (turnGroup) endWorkGroup({});
  showMain(true);
  const g = document.createElement('details');
  g.className = 'msg work-group running';
  // Obert mentre treballa, com Claude Code: la feina es llegeix al fil
  // (text, eines en línies grises i, a baix, la línia viva). En acabar es
  // plega en «Ha treballat…», com Codex.
  g.open = true;
  // La marca de Gregal treballant (tools/characters/logo_work.py) al costat
  // de «Treballant»: només mentre el torn corre (refine.css).
  g.innerHTML = '<summary><img class="wg-logo" src="/app/brand/gregal-working.webp" alt="" aria-hidden="true" width="28" height="28"><span class="wg-dot" aria-hidden="true"></span><span class="wg-label"></span><span class="wg-time"></span><span class="wg-meta"></span></summary><div class="wg-body"></div>';
  main.appendChild(g);
  turnGroup = g;
  paintWorkGroup(g, { running: true });
  return g;
}
// Mou un missatge ja pintat (narració, targeta de permís) dins el grup.
function intoWorkGroup(el) {
  const body = workGroupBody();
  if (body && el && el.parentNode !== body) body.appendChild(el);
}
function paintWorkGroup(g, o) {
  if (!g) return;
  g.dataset.wg = JSON.stringify(o);
  g.classList.toggle("has-wait", o.waitMs >= 1000);
  const tools = +o.tools || 0;
  const label = o.running ? gregalT('work.running')
    : o.ms > 0 || o.waitMs > 0 ? gregalT(o.failed || o.stopped ? 'work.stopped' : 'work.done').replace('{t}', o.ms > 0 && o.ms < 500 ? '<1s' : durada(o.ms))
    : gregalT('work.steps');
  g.querySelector('.wg-label').textContent = label;
  // El temps en marxa (pintaTurnBar el posa al dia cada segon); acabat, ja el
  // diu l'etiqueta («Ha treballat 16s»).
  const temps = g.querySelector('.wg-time');
  if (temps && !o.running) temps.textContent = '';
  const meta = g.querySelector('.wg-meta');
  // Resum del torn plegat. Només compta les crides originals, sense les
  // pastilles que les representen ni els contenidors de lectures agrupades.
  const calls = [...g.querySelectorAll('.msg.t[data-call] > .body > details.tool')];
  if (!o.running && calls.length) {
    let trace = g.querySelector('.wg-trace');
    if (!trace) {
      trace = document.createElement('span');
      trace.className = 'wg-trace';
      meta.after(trace);
    }
    trace.replaceChildren();
    const errors = calls.filter(c => c.classList.contains('failed')).length;
    for (const card of calls.slice(-18)) {
      const mark = document.createElement('i');
      mark.className = ['failed','done','interrupted','quiet'].find(k => card.classList.contains(k)) || 'pending';
      mark.title = card.querySelector('summary')?.textContent || '';
      trace.append(mark);
    }
    if (errors) trace.append(' ×' + errors);
    trace.title = calls.length + (document.documentElement.lang === 'en' ? ' calls · ' : ' crides · ') + errors + ' errors';
    trace.setAttribute('aria-label',trace.title);
  }
  // La velocitat (PP/TG) ja surt al peu del compositor: aquí només en passar-hi.
  meta.textContent = tools ? (tools === 1 ? gregalT('ui.toolsCountOne') : gregalT('ui.toolsCount').replace('{n}', tools)) : '';
  if (o.waitMs >= 1000) meta.textContent = [gregalT('work.waited').replace('{t}', durada(o.waitMs)), meta.textContent].filter(Boolean).join(' · ');
  meta.title = o.speed ? gregalT('ui.speed.average').replace('{v}', o.speed).replace('{n}', o.calls || 0) + '\n' + gregalT('ui.speed.help') : '';
}
document.addEventListener('gregal:idioma', () => {
  document.querySelectorAll('#main .work-group').forEach(g => { try { paintWorkGroup(g, JSON.parse(g.dataset.wg || '{}')); } catch (e) {} });
});
// Què fa el torn ara mateix i des de quan. És el que respon «està penjat o
// treballa?»: cada esdeveniment el posa al dia (model, eines, permís,
// revisió) i, si el servidor envia «progress», també sap si del model ja
// arriben dades o encara no n'ha arribat cap.
let turnActivity = null;
function setActivity(key, text, since) {
  if (!key) { turnActivity = null; paintActivity(); return; }
  if (turnActivity && turnActivity.key === key && !since) { turnActivity.text = text; paintActivity(); return; }
  turnActivity = { key, text, since: since || Date.now(), progress: turnActivity ? turnActivity.progress : false };
  paintActivity();
}
function activityLine(senseTemps) {
  if (!turnActivity) return '';
  const ms = Math.max(0, Date.now() - turnActivity.since);
  // Mentre el model pensa el següent pas, el que diu el bloc és el pas de la
  // llista en curs («Passar els tests»), no «Esperant el model»: és el que
  // vols saber. Si l'espera s'allarga (15 s), sí que es diu.
  const ara = typeof todoActual !== 'undefined' && todoActual.find(t => t.marca === '◌');
  if (ara && /^(model|start|thinking|writing)$/.test(turnActivity.key) && ms < 15000) return ara.text;
  let line = turnActivity.text + (ms >= 5000 && !senseTemps ? ' · ' + durada(ms) : '');
  // Només amb «progress» del servidor sabem del cert que no arriba res.
  if (turnActivity.key === 'model' && turnActivity.progress && ms >= 90000) line += ' — ' + gregalT('act.now.stalled');
  return line;
}
// La línia viva d'un grup: dins el seu cos o, si la resposta ja s'escriu a
// sota del bloc, al final de #main.
function liveLineOf(g) {
  return g.querySelector('.wg-body > .wg-live') || [...main.querySelectorAll(':scope > .wg-live')].find(v => v.wgOwner === g) || null;
}
function paintActivity() {
  const g = turnGroup && turnGroup.isConnected ? turnGroup : null;
  if (!g || !g.classList.contains('running')) return;
  let now = g.querySelector('.wg-now');
  if (!now) { now = document.createElement('span'); now.className = 'wg-now'; g.querySelector('summary').appendChild(now); }
  // Si el pas va començar amb el torn, el temps ja és a la capçalera (.wg-time).
  now.textContent = activityLine(!!(turnActivity && turnT0 && Math.abs(turnActivity.since - turnT0) < 1500));
  // La línia viva al peu del bloc: la marca de Gregal i el que fa ara. Sempre
  // l'última de la conversa: mentre la resposta s'escriu fora del bloc, la
  // segueix a sota (abans quedava per sobre del text que creixia).
  const cos = g.querySelector('.wg-body');
  if (cos) {
    let viu = liveLineOf(g);
    if (!viu) {
      viu = document.createElement('div'); viu.className = 'wg-live'; viu.setAttribute('aria-live', 'polite');
      viu.innerHTML = '<img src="/app/brand/gregal-working.webp" alt="" aria-hidden="true" width="22" height="22"><span class="wg-live-txt"></span><span class="wg-live-t"></span>';
    }
    let n = g.nextElementSibling;
    while (n && n === viu) n = n.nextElementSibling;
    // Dins el cos va de primer fill (el CSS el posa al final amb order): si
    // anés entremig, les crides que arriben després no trobarien la frase
    // que les precedeix i sortirien «Ha passat els tests» de més.
    if (n) { if (viu.parentNode !== main || viu.nextElementSibling) main.appendChild(viu); }
    else if (viu.parentNode !== cos) cos.prepend(viu);
    viu.wgOwner = g;
    // Només el temps del torn: el del pas («· 7s») al costat del total feia
    // «Esperant la teva aprovació · 7s 14s».
    viu.querySelector('.wg-live-txt').textContent = activityLine(true) || gregalT('act.now.thinking');
    viu.querySelector('.wg-live-t').textContent = turnT0 ? durada(Date.now() - turnT0) : '';
  }
  g.classList.toggle('stalled', !!(turnActivity && turnActivity.key === 'model' && turnActivity.progress && Date.now() - turnActivity.since >= 90000));
}
// El final del raonament del model, en viu, dins el grup de feina mentre la
// crida encara només pensa. Buit (o en acabar el grup) l'esborra. Com a Claude,
// és un desplegable plegat («Pensant…»): obert, s'hi queda mentre s'actualitza.
function paintThinkTail(text) {
  const g = turnGroup && turnGroup.isConnected ? turnGroup : null;
  const body = g && g.querySelector('.wg-body');
  if (!body) return;
  let el = body.querySelector(':scope > .wg-think');
  if (!text) { if (el) el.remove(); return; }
  if (!el) {
    el = document.createElement('details');
    el.className = 'wg-think';
    el.innerHTML = '<summary class="wg-think-head"><span class="wg-think-ico" aria-hidden="true"></span><span></span></summary><div class="wg-think-body"></div>';
  }
  el.querySelector('.wg-think-head span:last-child').textContent = gregalT('act.now.thinking');
  el.querySelector('.wg-think-body').textContent = text.trim();
  body.appendChild(el); // sempre l'últim, per sota de les eines ja fetes
}
function endWorkGroup(o = {}) {
  paintThinkTail('');
  const g = turnGroup;
  turnGroup = null;
  if (!g) return;
  liveLineOf(g)?.remove();
  const cos = g.querySelector('.wg-body');
  if (!cos.children.length) { g.remove(); return; }
  // Un grup que només embolica text (la frase d'entrada, sense cap eina ni
  // targeta) no és feina: era una fila «Passos de feina» buida. Es desfà.
  if (!o.failed && [...cos.children].every(c => c.matches('.msg.a') && !c.querySelector('.tool, .approve, .qcard'))) {
    cos.querySelectorAll('.msg.a.working').forEach(c => c.classList.remove('working'));
    g.replaceWith(...cos.children);
    return;
  }
  g.classList.remove('running');
  g.classList.toggle('failed', !!o.failed);
  // Aturat amb ■: plegat com els altres, en una línia que ja diu «Aturat
  // després de…»; només un error es queda obert per veure on ha petat (D-11).
  if (g.dataset.stopped === '1') o = { ...o, stopped: true };
  g.classList.toggle('stopped', !!o.stopped);
  g.open = !!o.failed;
  // La mitjana de velocitat del torn (PP/TG) va amb el resum del grup.
  if (!o.speed && typeof speedAverage === 'function' && speedAverage()) o = { ...o, speed: speedAverage(), calls: turnSpeed.calls };
  paintWorkGroup(g, o);
}

// Accions dels missatges, per delegació (els missatges es creen sense
// parar). «Torna-ho a provar» reenvia l'últim missatge teu tal qual.
main.addEventListener('click', e => {
  const b = e.target.closest('.msg-act');
  if (!b) return;
  const msg = b.closest('.msg');
  if (b.dataset.act === 'copy') {
    const txt = msg.querySelector('.body').innerText;
    navigator.clipboard.writeText(txt).then(() => {
      // El vist confirma sense moure res de lloc: canviar el text feia
      // créixer el botó i ballava tota la fila d'accions.
      b.innerHTML = ICONA.fet;
      b.classList.add('fet');
      setTimeout(() => { b.innerHTML = ICONA.copia; b.classList.remove('fet'); }, 1300);
    });
    return;
  }
  if (b.dataset.act === 'retry') {
    if (sending) { sys(gregalT('ui.espera.reintent')); return; }
    const meus = [...main.querySelectorAll('.msg.u .body')];
    const ultim = meus[meus.length - 1];
    if (!ultim) return;
    input.value = ultim.innerText;
    input.dispatchEvent(new Event('input')); // ajusta l'alçada del camp
    $('send').click();
  }
});

// Referències a fitxers clicables: es marquen quan canvia la conversa (la
// bombolla viva es repinta sovint: un sol pas per frame) i s'obren per delegació.
let frefFrame = 0;
// Cada missatge es vigila d'alçada (seguir el final): una eina que es plega
// sola o un gràfic que es pinta tard no fan cap mutació a #main.
new MutationObserver(() => { if (!frefFrame) frefFrame = requestAnimationFrame(() => {
  frefFrame = 0; linkFileRefs(main);
  if (finalRO) for (const c of main.children) finalRO.observe(c);
  fixaFinal(); paintScrollDown();
}); })
  .observe(main, { childList: true, subtree: true });
main.addEventListener('click', e => {
  const c = e.target.closest('code.fref');
  if (c && !getSelection().toString()) openFileRef(c.textContent);
});
main.addEventListener('keydown', e => {
  const c = e.target.closest && e.target.closest('code.fref');
  if (c && e.key === 'Enter') { e.preventDefault(); openFileRef(c.textContent); }
});
// Botó per tornar al final quan has pujat a llegir: el tenen totes dues
// apps, i sense ell has de rodar fins baix a mà cada cop. També es torna a
// calcular quan canvia el contingut (l'observador de més amunt): en obrir una
// conversa curta des d'una de llarga no hi ha cap scroll i es quedava a la vista.
function paintScrollDown() {
  const b = $('toBottom');
  if (b) b.hidden = seguintFinal || nearBottom() || !hero.hidden;
}
main.addEventListener('scroll', paintScrollDown);
// Un salt directe i quedar-s'hi (vesAlFinal): el scroll suau anava cap a un
// final que es movia i el text en viu el tallava a mig camí.
$('toBottom').onclick = vesAlFinal;

// toolCard pinta una crida d'eina en curs. Torna el node perquè
// toolCardDone hi enganxi el resultat: una sola targeta per crida, plegada,
// com fan ChatGPT i Claude amb les seves eines.
// La capçalera diu què fa l'eina en llenguatge pla («Read src/app.py ·
// lines 10–40», app/tool-summary.js); el JSON cru queda al title.
function toolSummaryHTML(name, args) {
  const raw = String(args || '');
  const s = window.gregalToolSummary
    ? window.gregalToolSummary.summarize(name, raw, document.documentElement.lang)
    : { label: name, target: raw.slice(0, 160), meta: '' };
  return '<b title="' + escapeHTML(name) + '">' + escapeHTML(s.label) + '</b>' +
    '<span class="targs" title="' + escapeHTML(raw.slice(0, 2000)) + '">' + escapeHTML(toolTarget(s.target)) + '</span>' +
    (s.meta ? '<span class="tmeta">' + escapeHTML(s.meta) + '</span>' : '');
}
// Una ruta del projecte es llegeix relativa («app.py», no «C:\Users\…\proj\app.py»);
// les ordres i el que és de fora es queden tal qual.
function toolTarget(t) {
  t = String(t || '');
  return /^([A-Za-z]:)?[\\/][^\s]*$/.test(t) && typeof relPath === 'function' ? relPath(t) : t;
}
// En obrir la targeta es veu la crida sencera (l'ordre de bash completa,
// o els arguments), a sobre del resultat: la capçalera la retalla.
function toolArgsHTML(name, args) {
  const text = window.gregalToolSummary && window.gregalToolSummary.detail
    ? window.gregalToolSummary.detail(name, String(args || '')) : String(args || '');
  if (!text) return '';
  return '<div class="tool-args"><pre><code>' + escapeHTML(text) + '</code></pre>' +
    '<button type="button" class="tool-copy" title="' + escapeHTML(gregalT('ui.copyCall')) + '">' + escapeHTML(gregalT('ui.copy')) + '</button></div>';
}
function toolCard(name, args) {
  const el = add('t', '',
    '<details class="tool pending"><summary><span class="tspin">◍</span>' +
    toolSummaryHTML(name, args) + '</summary>' +
    toolArgsHTML(name, args) + '<div class="out"></div></details>');
  const detail = el.querySelector('.tool-args');
  if (detail) {
    const reveal=document.createElement('button');
    reveal.type='button';reveal.className='call-details';
    reveal.textContent='Arguments';
    reveal.setAttribute('aria-expanded','false');
    reveal.onclick=()=> {
      const shown=detail.classList.toggle('show-call');
      reveal.setAttribute('aria-expanded',String(shown));
    };
    detail.before(reveal);
  }
  const copy = el.querySelector('.tool-copy');
  if (copy) copy.onclick = e => {
    e.preventDefault();
    const code = el.querySelector('.tool-args code');
    navigator.clipboard?.writeText(code ? code.textContent : '').then(() => { copy.textContent = gregalT('ui.copied'); setTimeout(() => { copy.textContent = gregalT('ui.copy'); }, 1500); });
  };
  el.dataset.call = JSON.stringify({ name, args: String(args || '') });
  el.querySelector('details').dataset.startedAt = String(performance.now());
  foldExplore(el, name, args);
  stepChips(el);
  return el.querySelector('details');
}
// Les eines dins de frases: cada crida és una pastilla al final de la frase
// que la precedeix («Busco on es valida la contrasenya. [login.go]»), i la
// fila de la crida només es veu oberta, en clicar la pastilla. Si el model no
// ha dit res abans, Gregal hi posa una frase seva en gris («Ha consultat el
// calendari»). Les files continuen al DOM, en ordre: les pastilles en són un
// reflex que es repinta sencer quan una crida comença o acaba.
// Només les files de toolCard (data-call) i les files «Explorat»: el pensament o
// un resultat sense crida no tenen pastilla i es queden a la vista.
const isToolUnit = n => !!n && n.matches('.msg.t[data-call], .msg.t.explore-fold');
function stepChips(node) {
  const ts = window.gregalToolSummary;
  const unit = node && (node.closest('.explore-fold') || node.closest('.msg.t'));
  if (!ts || !ts.chip || !isToolUnit(unit)) return;
  let first = unit;
  while (isToolUnit(first.previousElementSibling)) first = first.previousElementSibling;
  let owner = first.previousElementSibling;
  if (owner && owner.matches('.wg-think')) owner = null;
  if (!owner || !owner.matches('.msg.a:not(:has(.approve, .qcard)), .step-auto')) {
    owner = document.createElement('div');
    owner.className = 'msg t step-auto';
    owner.innerHTML = '<div class="body"><p><span class="step-text"></span></p></div>';
    first.before(owner);
  }
  const units = [];
  for (let n = owner.nextElementSibling; isToolUnit(n); n = n.nextElementSibling) units.push(n);
  const lang = document.documentElement.lang;
  const callsOf = u => (u.matches('.explore-fold') ? [...u.querySelectorAll('.explore-list > .msg.t')] : [u])
    .map(i => { try { return JSON.parse(i.dataset.call || '{}'); } catch (e) { return {}; } });
  // En gerundi mentre alguna crida del grup corre; en passat quan han acabat
  // (stepChips es torna a cridar quan cada crida acaba).
  const corrent = units.some(u => u.querySelector('.tool.pending'));
  if (owner.matches('.step-auto')) owner.querySelector('.step-text').textContent = ts.sentence(units.flatMap(callsOf), lang, corrent);
  let box = owner.querySelector('.step-chips');
  if (!box) {
    const body = owner.querySelector('.body');
    box = document.createElement('div');
    box.className = 'step-chips';
    body.appendChild(box);
  }
  // Una pastilla per fila d'eina, però la mateixa crida repetida (un script
  // rellançat sis cops seguits) es compta en una sola pastilla, i les menys
  // recents queden darrere d'un «+N»: vint pastilles seguides tapen la
  // conversa més que explicar-la.
  const MAX = 6;
  const desc = units.filter(u => !u.querySelector('.tool.awaiting-permission')).map(u => {
    const d = u.querySelector(':scope > .body > details.tool');
    const fold = u.matches('.explore-fold');
    let c;
    if (fold) c = { icon: 'search', text: u.querySelector('summary .targs').textContent };
    else { const k = callsOf(u)[0]; c = ts.chip(k.name, k.args, lang); }
    // L'estat d'una fila «Explorat» és el de les crides de dins.
    const state = ['failed', 'pending', 'interrupted', 'quiet'].find(k => fold ? u.querySelector('.explore-list .tool.' + k) : d.classList.contains(k)) || 'done';
    // L'aposta de confiança («95%») va a la pastilla: abans mantenia a la
    // vista tota la fila de la crida i l'ordre sortia dues vegades.
    const bet = !fold && d.querySelector(':scope > summary .bet-chip');
    return {
      unit: u, icon: c.icon, state, duration: d.dataset.elapsed, bet: bet ? { text: bet.textContent, cls: bet.className, title: bet.title } : null,
      text: c.text + (d.dataset.note ? ' · ' + d.dataset.note : ''),
      title: u.querySelector(':scope > .body > details.tool > summary')?.textContent || c.text,
    };
  });
  const groups = [], byKey = new Map();
  for (const it of desc) {
    const key = it.icon + '\u0000' + it.text + '\u0000' + it.state;
    let g = byKey.get(key);
    if (!g) { g = { ...it, units: [], reps: 0 }; byKey.set(key, g); groups.push(g); }
    g.units.push(it.unit); g.reps++;
  }
  box.first = units[0];
  const more = box.dataset.more === '1';
  const shown = more ? groups : groups.slice(-MAX);
  const hidden = groups.length - shown.length;
  box.replaceChildren(...shown.map(g => {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'step-chip ' + g.state;
    b.dataset.icon = g.icon;
    const txt = document.createElement('span');
    txt.className = 'chip-txt';
    txt.textContent = g.text;
    b.appendChild(txt);
    const status = document.createElement('span');
    status.className = 'chip-state';
    const en = lang === 'en';
    status.textContent = ({
      pending: en ? 'Running' : 'En curs', failed: en ? 'Failed' : 'Error',
      interrupted: en ? 'Stopped' : 'Aturat', quiet: en ? 'No matches' : 'Cap resultat',
      done: '✓'
    })[g.state];
    if (g.duration && g.reps === 1) status.textContent += '  ' + g.duration;
    if (g.state === 'done') status.setAttribute('aria-label', (en ? 'Done ' : 'Fet ') + (g.duration || ''));
    b.appendChild(status);
    if (g.bet) {
      const bet = document.createElement('span');
      bet.className = g.bet.cls; bet.textContent = g.bet.text; bet.title = g.bet.title;
      b.appendChild(bet);
    }
    if (g.reps > 1) {
      const rep = document.createElement('span');
      rep.className = 'chip-rep';
      rep.textContent = '×' + g.reps;
      b.appendChild(rep);
    }
    b.title = g.title + (g.reps > 1 ? ' ×' + g.reps : '');
    b.setAttribute('aria-expanded', String(g.units.some(u => u.querySelector(':scope > .body > details.tool')?.open)));
    b.units = g.units;
    return b;
  }));
  if (hidden > 0 || (more && groups.length > MAX)) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'step-chip more';
    b.dataset.more = '1';
    b.textContent = hidden > 0 ? '+' + hidden : '−';
    const label = gregalT('ui.toolsCount').replace('{n}', hidden || groups.length);
    b.title = label;
    b.setAttribute('aria-label', label);
    box.appendChild(b);
  }
}
main.addEventListener('toggle', e => {
  const d = e.target;
  if (!d || !d.matches || !d.matches('details.tool')) return;
  const unit = d.closest('.explore-fold') || d.closest('.msg.t');
  if (!unit) return;
  let owner = unit.previousElementSibling;
  while (owner && isToolUnit(owner)) owner = owner.previousElementSibling;
  if (!owner) return;
  owner.querySelectorAll('.step-chip[aria-expanded]').forEach(b => {
    if (Array.isArray(b.units) && b.units.includes(unit)) {
      b.setAttribute('aria-expanded', String(b.units.some(u => u.querySelector(':scope > .body > details.tool')?.open)));
    }
  });
}, true);
main.addEventListener('click', e => {
  const b = e.target.closest('.step-chip');
  if (!b) return;
  if (b.dataset.more) {
    const box = b.parentElement;
    box.dataset.more = box.dataset.more === '1' ? '' : '1';
    if (box.first) stepChips(box.first);
    return;
  }
  const units = b.units || (b.unit ? [b.unit] : []);
  const ds = units.map(u => u.querySelector(':scope > .body > details.tool')).filter(Boolean);
  if (!ds.length) return;
  const open = !ds.every(d => d.open);
  ds.forEach(d => { d.open = open; });
  b.setAttribute('aria-expanded', String(open));
});
// Les crides d'exploració seguides (llegir, cercar, llistar) es pleguen en
// una sola fila «Explorat · 3 fitxers · 2 cerques», com fa Codex: una
// paret d'«Executa ls…» no diu res, i el que canvia coses es veu d'una en
// una. L'estat de la fila (en curs, fallada) el treu el CSS de les de dins.
function foldExplore(el, name, args) {
  const ts = window.gregalToolSummary;
  const acts = ts && ts.explore(name, String(args || ''));
  if (!acts) return;
  el.dataset.explore = JSON.stringify(acts);
  const prev = el.previousElementSibling;
  let fold = prev && prev.classList.contains('explore-fold') ? prev : null;
  if (!fold) {
    if (!prev || !prev.dataset.explore) return;
    fold = document.createElement('div');
    fold.className = 'msg t explore-fold';
    fold.innerHTML = '<div class="body"><details class="tool"><summary><span class="tspin"></span><b></b><span class="targs"></span></summary><div class="explore-list"></div></details></div>';
    prev.replaceWith(fold);
    fold.querySelector('.explore-list').appendChild(prev);
  }
  fold.querySelector('.explore-list').appendChild(el);
  const items = [...fold.querySelectorAll('.explore-list > .msg.t')];
  const s = ts.exploreSummary(items.map(i => JSON.parse(i.dataset.explore)), document.documentElement.lang);
  fold.querySelector('summary b').textContent = s.label;
  fold.querySelector('summary .targs').textContent = s.target;
  // Una crida que ja havia fallat no es plega fora de la vista.
  if (fold.querySelector('.explore-list .tool.failed')) fold.querySelector('details').open = true;
}

// toolShotOK accepta només captures en data URL (browser screenshot): mai
// una adreça externa que la pàgina carregaria sola.
const toolShotOK = src => typeof src === 'string' && /^data:image\/(png|jpeg|webp);base64,[A-Za-z0-9+/=]+$/.test(src);
function toolShot(out, image) {
  if (!out || !toolShotOK(image)) return;
  const img = document.createElement('img');
  img.className = 'tool-shot';
  img.alt = gregalT('ui.toolScreenshot');
  img.src = image;
  img.onclick = () => img.classList.toggle('gran');
  out.appendChild(img);
}
function toolCardDone(card, name, output, image, exitCode) {
  const txt = String(output == null ? '' : output);
  const call = card && card.closest('.msg.t')?.dataset.call;
  const res = window.gregalToolSummary.outcome(name, call ? JSON.parse(call).args : '', txt, document.documentElement.lang);
  if (name === 'bash' && /^-?\d+$/.test(String(exitCode))) {
    res.state = Number(exitCode) === 0 ? 'done' : 'failed';
    res.note = 'exit ' + exitCode;
  }
  const failed = res.state === 'failed';
  if (!card) { // resultat sense crida (no hauria de passar): targeta sencera
    const solt = add('t', '', '<details class="tool ' + (failed ? 'failed' : 'done') + '"><summary><span class="tspin">' +
      (failed ? '✗' : '✓') + '</span><b>' + escapeHTML(name) + '</b></summary><div class="out">' + md(txt.slice(0, 3000)) + '</div></details>');
    toolShot(solt && solt.querySelector('.out'), image);
    return;
  }
  const elapsed = performance.now() - Number(card.dataset.startedAt);
  if (elapsed >= 100) card.dataset.elapsed = (elapsed / 1000).toFixed(1) + ' s';
  card.classList.remove('pending');
  card.classList.add(res.state === 'quiet' ? 'quiet' : failed ? 'failed' : 'done');
  if (res.note) card.dataset.note = res.note;
  const mark = card.querySelector('.tspin');
  if (mark) mark.textContent = failed ? '✗' : res.state === 'quiet' ? '–' : '✓';
  const out = card.querySelector('.out');
  // La sortida d'una ordre es llegeix com al terminal, no com a markdown
  // (un «> tsc» no és una cita); el codi de sortida ja el diu la pastilla.
  const term = (name === 'bash' || name === 'bash_background') && txt.replace(/^ERROR: (?:exit: )?exit status \d+\n?/, '').slice(0, 3000);
  if (out) out.innerHTML = (term ? '<pre class="tool-term">' + escapeHTML(term) + '</pre>' : md(txt.slice(0, 3000))) || '<span class="faint">' + escapeHTML(gregalT('ui.noOutput')) + '</span>';
  toolShot(out, image);
  if (toolShotOK(image)) card.open = true; // la captura és el resultat: es veu
  if (failed) { // els errors no s'amaguen, tampoc dins una fila «Explorat»
    card.open = true;
    const fold = card.parentElement.closest('details.tool');
    if (fold) fold.open = true;
  }
  stepChips(card);
  // Gràfics desats al dashboard de l'app: comptador a la barra lateral i un
  // botó per obrir aquell tauler.
  if (!failed && name === 'dashboard_save' && window.gregalPlots) {
    const m = /dashboard "([^"]+)"/.exec(txt), n = /(\d+) chart/.exec(txt);
    window.gregalPlots.bump(n ? +n[1] : 1);
    const go = document.createElement('button');
    go.type = 'button'; go.className = 'tool-open-dashboard';
    go.textContent = gregalT('plots.openDashboard') + (m ? ' · ' + m[1] : '');
    go.onclick = e => { e.preventDefault(); e.stopPropagation(); window.gregalPlots.open(m ? m[1] : ''); };
    card.querySelector('summary')?.appendChild(go);
  }
}
// Els tipus d'activitat són noms interns en català (alguns ja en anglès);
// a la pantalla surten en l'idioma de la UI.
const ACT_KINDS = {
  cua: 'actk.queue', permissiu: 'actk.permissions', xat: 'actk.chat', revisor: 'actk.reviewer',
  'paral·lel': 'actk.parallel', 'revisió': 'actk.review', eina: 'actk.tool', 'permís': 'actk.permission',
  pregunta: 'actk.question', 'autònom': 'actk.autonomous', pla: 'actk.plan', objectiu: 'actk.goal',
  canvis: 'actk.changes', 'procés': 'actk.process', conversa: 'actk.conversation',
};
function activityItem(kind, title, detail, status) {
  const box = $('activity');
  const empty = box.querySelector('.activity-empty'); if (empty) empty.remove();
  const d = document.createElement('div'); d.className = 'activity-item ' + (status || '');
  d.innerHTML = '<span class="activity-dot"></span><div class="activity-name"></div><div class="activity-detail"></div>';
  const kindLabel = ACT_KINDS[kind] ? (gregalT(ACT_KINDS[kind]) || kind) : kind;
  d.querySelector('.activity-name').textContent = (kindLabel ? kindLabel + ' · ' : '') + title;
  d.querySelector('.activity-detail').textContent = detail || '';
  box.prepend(d);
  while (box.children.length > 14) box.lastElementChild.remove();
  const page = $('activityPage');
  if (page) {
    const pageEmpty = page.querySelector('.activity-empty'); if (pageEmpty) pageEmpty.remove();
    page.prepend(d.cloneNode(true));
    while (page.children.length > 30) page.lastElementChild.remove();
  }
  return d;
}
function updateInspector(r) {
  $('workspacePath').textContent = r.cwd || '—'; $('workspacePath').title = r.cwd || '';
  window.gregalCwd = r.cwd || '';
  $('branchSide').textContent = r.branch || '—';
  $('modelSide').textContent = r.provider + '/' + r.model;
  // El valor del config (off, both…) no és per llegir-lo: cada mode té el seu nom.
  const revKey = 'inspector.reviewer.' + (r.verify || 'off'), revNom = gregalT(revKey);
  $('reviewerState').textContent = revNom && revNom !== revKey ? revNom : (r.verify || 'off');
  const active = visualWorking(r);
  const completed = !active && turnPhase === 'completed' && Date.now() < turnCompletedUntil;
  const waiting = active && turnPhase === 'waiting';
  const working = active && !waiting;
  $('runState').textContent = gregalT(waiting ? 'estat.esperant' : completed ? 'estat.completat' : working ? 'estat.treballant' : ((r.mode === 'code' || r.mode === 'autonomous' || r.mode === 'debug') ? 'estat.pot' : 'estat.lectura'));
  $('runState').setAttribute('aria-live', waiting || completed ? 'assertive' : 'off');
  $('statusMini').classList.toggle('busy', working || waiting);
  $('runStatePage').textContent = $('runState').textContent;
  $('statusPage').classList.toggle('busy', working || waiting);
  // Una sola classe governa les tres animacions de la marea (docs/identitat.md):
  // l'onada a la capçalera, la cresta sobre "Agent treballant" i el batec del
  // mesurador. Regla: es mou només mentre hi ha feina.
  document.body.classList.toggle('working', working);
  updateCtxGauge(r);
}
function visualWorking(r) {
  return !stoppedVisualSessions.has(window.gregalSession || 'default') && (sending || !!r.agent_busy);
}
function stopToolAnimation(card) {
  if (!card || !card.classList.contains('pending')) return;
  card.classList.remove('pending');
  card.classList.add('interrupted');
  const mark = card.querySelector('.tspin');
  if (mark) { mark.textContent = '■'; mark.title = gregalT('ui.aturat'); }
  const out = card.querySelector('.out');
  if (out && !out.textContent.trim()) out.textContent = document.documentElement.lang === 'ca' ? 'No s’ha rebut el resultat de l’eina.' : 'No tool result was received.';
  stepChips(card);
}
function stopRunVisuals(session) {
  stoppedVisualSessions.add(session);
  if (session !== (window.gregalSession || 'default')) return;
  document.querySelectorAll('#main .tool.pending').forEach(stopToolAnimation);
  document.body.classList.remove('working');
  clearInterval(turnTick); turnTick = null; turnT0 = 0; turnNote = '';
  pintaTurnBar();
  updateInspector(state);
  for (const id of ['statusDot','statusMini','statusPage']) $(id)?.classList.remove('busy');
}
// updateCtxGauge pinta el context ocupat com al TUI: barra + llindars 50/80%.
// Sense context_window (rol que no el declara) no s'inventa res: s'amaga.
let ctxGaugeWin = 0;
function updateCtxGauge(r) {
  const g = $('ctxGauge'); if (!g) return;
  const win = +r.context_window || 0, used = +r.used_tokens || 0;
  ctxGaugeWin = win;
  if (!win) { g.hidden = true; return; }
  const pct = Math.min(100, Math.round(used * 100 / win));
  // Com Claude Code: només avisa quan comença a omplir-se. Una barra gairebé
  // buida al peu del compositor es llegia com una píndola sense contingut.
  g.hidden = pct < 40;
  g.firstElementChild.style.width = pct + '%';
  g.classList.toggle('warn', pct >= 50 && pct < 80);
  g.classList.toggle('hot', pct >= 80);
  const detail = (document.documentElement.lang === 'ca' ? 'Context utilitzat: ' : 'Context used: ') + pct + '% · ' + used.toLocaleString() + ' / ' + win.toLocaleString() + ' tokens';
  g.dataset.tooltip = detail;
  g.setAttribute('aria-valuetext', detail);
  g.setAttribute('aria-valuenow', pct);
}
// --- Temps del torn i cua de missatges ---
//
// Dues coses que faltaven i que es noten cada dia: saber quant fa que dura
// això, i poder escriure el següent sense esperar-te. Abans, escriure amb
// un torn en marxa et deixava bloquejat mirant «espero el meu torn».
let turnT0 = 0, turnTick = null, turnNote = '';
// Velocitat del model al torn (events "speed"): l'última crida es veu en
// viu a la barra del torn i, en acabar, la mitjana ponderada (tokens totals
// entre temps total) va amb el «Ha trigat».
let turnSpeed = null;
function speedReset() { turnSpeed = { calls: 0, pTok: 0, pSec: 0, gTok: 0, gSec: 0, last: null, est: false }; const readout = $('speedReadout'); if (readout) readout.hidden = true; }
function speedAdd(d) {
  if (!turnSpeed) speedReset();
  const s = turnSpeed;
  s.calls++; s.last = d; s.est = s.est || !!d.estimated;
  // Cada crida porta el que el model ha rebut de debò (amb el que han llegit les eines): el mesurador el segueix en viu.
  if (d.prompt > 0 && ctxGaugeWin) updateCtxGauge({ context_window: ctxGaugeWin, used_tokens: d.prompt });
  if (d.pp > 0) { s.pTok += (d.prompt || 0) - (d.cached || 0); s.pSec += (d.ttft_ms || 0) / 1000; }
  if (d.tg > 0) { s.gTok += d.completion || 0; s.gSec += (d.gen_ms || 0) / 1000; }
  const readout = $('speedReadout');
  if (readout) { readout.textContent = '⚡ ' + speedAverage(); readout.title = gregalT('ui.speed.average').replace('{v}', speedAverage()).replace('{n}', s.calls) + '\n' + gregalT('ui.speed.help'); readout.hidden = !sending; }
}
function speedRate(v) { return !(v > 0) ? '–' : v >= 1000 ? (v / 1000).toFixed(1) + 'k' : v >= 100 ? String(Math.round(v)) : v.toFixed(1); }
function speedText(pp, tg, est) {
  const t = (est ? '~' : '') + 't/s';
  // Només la velocitat d'escriure (la que es nota); la de llegir (PP) va al títol.
  return tg > 0 ? speedRate(tg) + ' ' + t : pp > 0 ? speedRate(pp) + ' ' + t : '';
}
function speedAverage() {
  const s = turnSpeed;
  if (!s || !s.calls) return '';
  return speedText(s.pSec ? s.pTok / s.pSec : 0, s.gSec ? s.gTok / s.gSec : 0, s.est);
}
let turnPhase = 'idle', turnCompletedUntil = 0;
// Each session retains its own queue, including while a steer request is in flight.
let cua = [];
const stoppingSessions = new Set();
const currentSession = () => window.gregalSession || 'default';

function durada(ms) {
  const s = Math.round(ms / 1000);
  return s < 60 ? s + 's' : Math.floor(s / 60) + 'm ' + String(s % 60).padStart(2, '0') + 's';
}
function pintaTurnBar() {
  const bar = $('turnBar'), t = $('turnTimer');
  if (!bar) return;
  const visiblePhase = turnT0 ? turnPhase : (turnPhase === 'completed' && Date.now() < turnCompletedUntil ? 'completed' : 'idle');
  const phaseLabel = visiblePhase === 'waiting' ? gregalT('estat.esperant') : visiblePhase === 'completed' ? gregalT('estat.completat') : visiblePhase === 'reconnecting' ? gregalT('estat.reconnectant') : gregalT('ui.turn.treballant');
  // typeof: els tests carreguen aquesta funció sola, sense la resta.
  const live = typeof turnActivity !== 'undefined' && turnActivity;
  // Si el pas va començar amb el torn, el seu temps és el del torn: dir-lo
  // dues vegades («treballant · 9s · Preparant una eina · 9s») és soroll.
  const nowText = turnT0 && live ? activityLine(Math.abs(turnActivity.since - turnT0) < 1500) : turnNote;
  const activeAction = nowText ? ' · <span class="turn-note" title="' + escapeHTML(nowText) + '">' + escapeHTML(nowText) + '</span>' : '';
  if (typeof paintActivity === 'function') paintActivity();
  // El pas en curs ja es veu a la capçalera del grup de feina i la velocitat al peu:
  // aquí només l'estat i el temps (una sola línia de «treballant»). Sense grup
  // (p. ex. un torn reprès), el pas sí que surt aquí.
  const groupShows = typeof document !== 'undefined' && document.querySelector && document.querySelector('#main .work-group.running');
  // La targeta de feina és l'únic «treballant» de la sessió que mires: el
  // temps hi va a la capçalera, i la franja de sobre el compositor s'amaga
  // mentre no escrius (refine.css).
  const tempsGrup = groupShows && groupShows.querySelector('.wg-time');
  if (tempsGrup) tempsGrup.textContent = turnT0 ? durada(Date.now() - turnT0) : '';
  t.innerHTML = visiblePhase === 'idle' ? '' : (visiblePhase === 'working' ? '<span class="spin">◌</span> ' : '') + phaseLabel + (turnT0 ? ' · <b>' + durada(Date.now() - turnT0) + '</b>' : '') + (groupShows ? '' : activeAction);
  // Mentre treballa, com dir-li alguna cosa sense esperar (steerNow).
  if (visiblePhase === 'working' && !groupShows && typeof gregalT === 'function') t.innerHTML += ' <span class="turn-hint">' + escapeHTML(gregalT('steer.hint')) + '</span>';
  t.dataset.phase = visiblePhase;
  t.setAttribute('aria-live', 'off');
  const totBuit = visiblePhase === 'idle' && !cua.length && !todoActual.length;
  const llista = $('queueList');
  if (cua.length || llista.firstChild) paintQueue(llista);
  bar.hidden = totBuit;
}
// Dir-li ara (POST /api/steer): el torn el llegeix al següent punt segur i
// continua tenint-lo en compte; amb interrupt, talla la crida al model en
// curs. Si ja no hi ha torn (acabava just ara), passa a la cua.
async function steerNow(text, interrupt) {
  const row = steerRow(text, interrupt);
  const queue = cua, item = queueItem(text), generation = queue.generation;
  try {
    const r = await api('/api/steer', { method: 'POST', body: JSON.stringify({ text, interrupt: !!interrupt }) });
    if (r.status === 409) {
      row.remove();
      if (generation === queue.generation) encua(text, queue, item);
      return;
    }
    if (queue !== cua) return;
    if (!r.ok) throw new Error(await r.text());
    activityItem('steer', gregalT(interrupt ? 'steer.interrupted' : 'steer.sent'), text.slice(0, 70), 'warn');
  } catch (e) {
    row.classList.add('steer-failed');
    row.querySelector('.steer-state').textContent = gregalT('steer.failed');
  }
}
// La fila del missatge dins el treball del torn (o al final, si no n'hi ha).
function steerRow(text, interrupt) {
  const row = document.createElement('div');
  row.className = 'msg u steer' + (interrupt ? ' steer-interrupt' : '');
  row.dataset.steer = text;
  row.innerHTML = '<div class="msg-inner"><div class="steer-head"><span class="steer-tag">' + escapeHTML(gregalT(interrupt ? 'steer.tagInterrupt' : 'steer.tag')) +
    '</span><span class="steer-state">' + escapeHTML(gregalT('steer.pending')) + '</span></div><div class="body">' + md(text) + '</div></div>';
  const body = turnGroup && turnGroup.isConnected ? turnGroup.querySelector('.wg-body') : null;
  (body || main).appendChild(row);
  if (turnGroup && turnGroup.isConnected) turnGroup.open = true;
  row.scrollIntoView({ block: 'end' });
  return row;
}
// El resum de l'explorador (agent/scout.go, ScoutNote) arriba pel mateix
// canal que els teus missatges a mitja feina: no és teu ni s'ha de llegir en
// cru (abans sortia «Mentre treballava · RESEARCHER BRIEF — …» en anglès).
// Es pinta com una línia grisa plegada, com una eina més.
function scoutBriefRow(text) {
  const row = document.createElement('div');
  row.className = 'msg t scout-brief';
  row.innerHTML = '<details><summary>' + escapeHTML(gregalT('scout.briefReady')) + '</summary><div class="body"></div></details>';
  row.querySelector('.body').textContent = text.replace(/^RESEARCHER BRIEF[^\n]*\n?/, '').trim();
  const body = turnGroup && turnGroup.isConnected ? turnGroup.querySelector('.wg-body') : null;
  (body || main).appendChild(row);
}
function steerDelivered(text) {
  if (/^RESEARCHER BRIEF/.test(String(text || ''))) { scoutBriefRow(text); return; }
  // Si no hi és, l'ha enviat un altre client (el mòbil): es pinta igual.
  const row = [...document.querySelectorAll('.msg.steer:not(.steer-ok)')].find(r => r.dataset.steer === text) || steerRow(text, false);
  row.classList.add('steer-ok');
  row.querySelector('.steer-state').textContent = gregalT('steer.read');
}
function steerUndelivered(text) {
  const row = [...document.querySelectorAll('.msg.steer:not(.steer-ok)')].find(r => r.dataset.steer === text);
  if (row) row.remove();
}
function queueItem(text, images = []) {
  const session = currentSession();
  return { text, images, session, mode: state.mode, cwd: state.cwd,
    persistent: !!window.gregalPersistentChat?.active?.('code:' + session) };
}

function canRunHere(item) {
  return item.session === currentSession() && state.mode === item.mode && state.cwd === item.cwd;
}

function paintQueue(list) {
  // The timer ticks every second. Leave focus on the same control while typing or tabbing.
  const head = cua[0], blocked = head && !canRunHere(head);
  if (list.queue === cua && list.head === head && list.count === cua.length &&
      list.paused === cua.paused && list.blocked === blocked) return;
  Object.assign(list, { queue: cua, head, count: cua.length, paused: cua.paused, blocked });
  const button = (key, action, label) => {
    const title = escapeHTML(gregalT('ui.cua.' + key));
    return '<button type="button" data-action="' + action + '" title="' + title +
      '" aria-label="' + title + '">' + (label || title) + '</button>';
  };
  list.innerHTML = cua.map((item, i) => {
    const text = escapeHTML(item.text);
    const label = i === 0 && cua.paused ? gregalT('ui.cua.paused') : gregalT('ui.cua.etiqueta') + ' ' + (i + 1);
    return '<div class="q-item"><b>' + label + '</b>' +
      '<span title="' + text + '">' + text + '</span>' +
      (item.images.length ? '<small>+' + item.images.length + ' ' + gregalT('ui.cua.img') + '</small>' : '') +
      (i ? button('first', 'first', '↑') : blocked ? '<small>' + gregalT('ui.cua.blocked') + '</small>' :
         button(cua.paused ? 'resume' : 'pause', 'toggle')) +
      button('recover', 'recover') + button('treu', 'remove', '×') + '</div>';
  }).join('');
  list.onclick = e => {
    const btn = e.target.closest('button[data-action]');
    if (!btn || list.queue !== cua) return;
    const i = Array.from(list.children).indexOf(btn.closest('.q-item'));
    if (!cua[i]) return;
    const action = btn.dataset.action;
    if (action === 'toggle') cua.paused = !cua.paused;
    else if (action === 'first') cua.unshift(cua.splice(i, 1)[0]);
    else if (action === 'recover') {
      if (input.value || pendingImgs.length) { sys(gregalT('ui.cua.draft')); input.focus(); return; }
      const item = cua.splice(i, 1)[0];
      pendingImgs = item.images; renderImgs();
      input.value = item.text; input.dispatchEvent(new Event('input')); input.focus();
    } else cua.splice(i, 1);
    if (!cua.length) cua.paused = false;
    pintaTurnBar();
    scheduleQueue(cua);
  };
}

function encua(text, queue = cua, item = queueItem(text)) {
  queue.push(item);
  if (queue !== cua) return;
  pintaTurnBar();
  activityItem('cua', gregalT('act.encuat'), text.slice(0, 70), 'warn');
  if (!sending) scheduleQueue(queue);
}

function scheduleQueue(queue) {
  if (!queue.length || queue.paused || queue !== cua) return;
  clearTimeout(queue.timer);
  queue.timer = setTimeout(() => buidaCua(queue), 120);
}

// Dispatch the immutable request directly. The user may already be drafting
// a different message, or looking at a different conversation.
function buidaCua(queue) {
  if (queue !== cua || !queue.length || queue.paused || sending || !chatVisible()) return;
  const item = queue[0];
  if (!canRunHere(item) || stoppingSessions.has(item.session) ||
      window.gregalPanels?.sessions.isLoading?.(item.session)) return;
  queue.shift();
  pintaTurnBar();
  marcaSortida();
  if (item.mode === 'plan') return doPlan(false, item);
  if (!(agentMode || goalMode)) return doChat(item);
  return doAgent(item);
}

function imagesPending() {
  return pendingImgs.some(image => typeof image !== 'string');
}

function sendDuringTurn(text, later, interrupt) {
  if (imagesPending() || persistentInput()) return;
  // Steering only transports text. Attachments belong to the next full task.
  if (pendingImgs.length && !(agentMode || goalMode)) { sys(gregalT('ui.cua.imgMode')); return; }
  if (later || pendingImgs.length || !(agentMode || goalMode)) {
    encua(text, cua, queueItem(text, pendingImgs));
    pendingImgs = []; renderImgs();
  } else steerNow(text, interrupt);
  input.value = ''; input.dispatchEvent(new Event('input')); input.style.height = 'auto';
}

function setSending(active, quiet = false) {
  const abans = sending;
  sending = active;
  if (active && !abans) stoppedVisualSessions.delete(window.gregalSession || 'default');
  if (active && !abans) {
    turnT0 = Date.now(); if (typeof speedReset === 'function') speedReset();
    turnPhase = 'working'; turnCompletedUntil = 0;
    turnTick = setInterval(pintaTurnBar, 1000);
  } else if (!active && abans) {
    const ms = turnT0 ? Date.now() - turnT0 : 0;
    clearInterval(turnTick); turnTick = null; turnT0 = 0; turnNote = '';
    // La velocitat és per mentre treballa; acabat, la mitjana queda al títol del resum del torn.
    { const readout = $('speedReadout'); if (readout) readout.hidden = true; }
    if (turnPhase !== 'completed') turnPhase = 'idle';
    else { turnCompletedUntil = Date.now() + 3500; setTimeout(() => { if (!turnT0 && Date.now() >= turnCompletedUntil) { turnPhase = 'idle'; pintaTurnBar(); updateInspector(state); } }, 3600); }
    if (!quiet) {
      if (ms > 4000) sys(gregalT('ui.trigat').replace('{n}', durada(ms)));
      todoAlTranscript();
      scheduleQueue(cua);
    }
  }
  pintaTurnBar();
  const btn = $('send');
  // Abans el botó es deshabilitava durant el torn: el label canviava a ■
  // però no es podia prémer i /atura no alliberava sending. Ara ■ atura.
  btn.disabled = false;
  paintSendControls();
  $('statusDot').classList.toggle('busy', visualWorking(state));
  updateInspector(state);
}
function paintSendControls() {
  const button = $('send'), actions = $('turnActions');
  const writing = !!input.value.trim();
  const stopping = sending && !writing;
  const key = stopping ? 'ui.stopTurn' : sending ?
    (pendingImgs.length || !(agentMode || goalMode) ? 'ui.cua.later' : 'steer.sendNow') : 'ui.send';
  const label = gregalT(key);
  if (button.dataset.action !== key) {
    button.dataset.action = key;
    button.innerHTML = sendLabel();
  }
  button.setAttribute('aria-label', label);
  button.title = label;
  button.classList.toggle('stop', stopping);
  // Never disable Stop simply because the next draft is still loading.
  button.disabled = !stopping && imagesPending();
  if (actions) {
    $('queueNext').disabled = imagesPending();
    actions.hidden = !sending || !writing;
    actions.querySelector('span').hidden = !!pendingImgs.length || !(agentMode || goalMode);
  }
}
function resumePendingInteraction(id, st) {
  if (window.gregalPanels?.sessions.isLoading?.(id)) return;
  const pending = pendingInteractions.get(id);
  const busy = !!(st && st.agent_busy) || runningAgentSessions.has(id);
  if (pending && busy && chatVisible() && runEventHandlers.has(id)) {
    pendingInteractions.delete(id);
    paintPendingTitle();
    runEventHandlers.get(id)(pending.event, pending.value);
  } else if (st && !busy) {
    pendingInteractions.delete(id);
    paintPendingTitle();
  }
}
// Files, changes and terminal share a split pane with the live chat.
function chatVisible() {
  return currentView === 'agent' || !!window.gregalShell?.isTool?.(currentView);
}
// Keep the actual nodes: streamed bubbles, expanded work groups and scroll
// positions belong to their session, including while another tab is visible.
const sessionViews = new Map();
function saveSessionView(id) {
  sessionViews.set(id, { nodes: Array.from(main.childNodes), state, turnGroup, turnActivity,
    turnNote, turnPhase, turnT0, todo: todoActual, queue: cua, images: pendingImgs, scrollTop: main.scrollTop, alFinal: seguintFinal });
}
function restoreSessionView(id) {
  const saved = sessionViews.get(id);
  setSending(false, true);
  main.replaceChildren(...(saved ? saved.nodes : []));
  state = saved?.state || {};
  turnGroup = saved?.turnGroup || null;
  turnActivity = saved?.turnActivity || null;
  turnNote = saved?.turnNote || '';
  turnPhase = saved?.turnPhase || 'idle';
  todoActual = saved?.todo || [];
  cua = saved?.queue || [];
  pendingImgs = saved?.images || []; renderImgs();
  if (saved?.nodes.length) showMain();
  else { hero.style.display = ''; hero.hidden = currentView !== 'agent'; main.classList.remove('on'); }
  setSending(!stoppedVisualSessions.has(id) && (runningAgentSessions.has(id) || !!state.agent_busy), true);
  if (sending && saved?.turnT0) turnT0 = saved.turnT0;
  // Si hi eres al final, s'hi torna encara que hagi crescut mentre miraves
  // una altra pestanya; si no, al lloc on llegies.
  seguintFinal = !saved || saved.alFinal !== false;
  main.scrollTop = seguintFinal ? main.scrollHeight : (saved.scrollTop || 0);
  finalTop = main.scrollTop; // l'anotació era de l'altra conversa
  agentMode = state.mode === 'code' || state.mode === 'autonomous' || state.mode === 'debug';
  goalMode = state.mode === 'goal';
  pintaTodo();
  pintaTurnBar();
  return saved || null;
}
function forgetSessionView(id) {
  document.dispatchEvent(new CustomEvent('gregal:session-closed', { detail: { id } }));
  sessionViews.delete(id);
  if (!runningAgentSessions.has(id)) runEventHandlers.delete(id);
}
function onSessionSwitch(id, st) {
  document.dispatchEvent(new CustomEvent('gregal:session', { detail: { id } }));
  // Canviar de pestanya canvia només el compositor visible; no cancel·la cap
  // execució. L'estat del servidor cobreix també tirades d'altres finestres.
  setSending(!stoppedVisualSessions.has(id) && (runningAgentSessions.has(id) || !!(st && st.agent_busy)), true);
  if (st) resumePendingInteraction(id, st);
  if (st && !sending && !window.gregalPanels?.sessions.isLoading?.(id)) scheduleQueue(cua);
}
// El lector SSE viu mentre dura el torn per poder-lo avortar amb ■ o Esc.
const streamControllers = new Map();
// Mentre s'espera la resposta d'una aturada, una segona premuda no en llança una altra.
async function stopTurn() {
  const sessio = currentSession(), queue = cua;
  if (stoppingSessions.has(sessio)) return;
  stoppingSessions.add(sessio);
  const controller = streamControllers.get(sessio);
  const token = runVisualTokens.get(sessio);
  const control = window.gregalRunControls?.get(sessio);
  // Pause before contacting the server. Completion or a late steering
  // response can arrive while the user is still waiting for Stop.
  clearTimeout(queue.timer);
  if (queue.length) queue.paused = true;
  queue.generation = (queue.generation || 0) + 1;
  pintaTurnBar();
  const grup = turnGroup && turnGroup.isConnected ? turnGroup : null;
  let aturat = null;
  try {
    if (control) aturat = await control.cancel();
    else {
      const resposta = await api('/api/agent/cancel', {method:'POST', body:'{}',
        headers:{'X-Gregal-Session':sessio},signal:globalThis.AbortSignal?.timeout?.(10000)});
      const cos = resposta && resposta.ok ? await resposta.json().catch(() => null) : null;
      aturat = typeof cos?.cancelled === 'boolean' ? cos.cancelled : null;
    }
  } catch (e) { aturat = null; }
  finally { stoppingSessions.delete(sessio); }
  if (runVisualTokens.has(sessio) && runVisualTokens.get(sessio) !== token) return;
  if (aturat !== true) {
    // "Already finished" can race the last event. Let the original reader
    // deliver the reply and its receipt instead of relabelling it cancelled.
    if (queue === cua && sending) {
      if (aturat == null) sys(gregalT('ui.noAturat'));
      else if (!token && !control && !controller) setSending(false);
    }
    return;
  }
  if (grup) grup.dataset.stopped = '1';
  for (const [stop, owner] of pendingApprovals) if (owner === sessio) stop();
  activeTurnSummaryCancel.get(sessio)?.();
  stopRunVisuals(sessio);
  if (!control) controller?.abort();
  try { if (control) control.abort(); } catch (e) {}
  const encuats = queue.length;
  if (encuats) queue.paused = true;
  if (queue !== cua) return;
  sys(gregalT('ui.aturat') + (encuats ? gregalT('ui.cua.stopped') : '')).classList.add('stopped');
  activityItem('agent', gregalT('act.aturat'), gregalT('act.aturat.sub'), 'warn');
  setSending(false);
}
// Punt del peu de la barra: verd només si el model pot respondre. Un
// proveïdor remot sense clau (instal·lació nova) es veu com un anell ambre
// amb el motiu al títol; és la regla de keylessHint al servidor.
let clauProveidor = { nom: '', t: 0, sense: false };
function urlLocal(url) {
  try {
    const h = new URL(url).hostname.toLowerCase().replace(/^\[|\]$/g, '');
    if (h === 'localhost' || h === '::1' || h.startsWith('127.') || h.endsWith('.local') || h.endsWith('.localhost') ||
        h === 'host.docker.internal' || h.startsWith('10.') || h.startsWith('192.168.')) return true;
    const m = h.match(/^172\.(\d+)\./);
    return !!(m && +m[1] >= 16 && +m[1] <= 31);
  } catch (e) { return false; }
}
async function pintaClau(nom) {
  const dot = $('statusDot');
  if (!dot || !nom) return;
  if (nom !== clauProveidor.nom || Date.now() - clauProveidor.t > 30000) {
    const abans = clauProveidor.nom === nom && clauProveidor.sense;
    clauProveidor = { nom, t: Date.now(), sense: abans };
    try {
      const d = await api('/api/providers').then(x => x.ok ? x.json() : null);
      const p = d && (d.providers || []).find(x => x.name === nom);
      clauProveidor.sense = !!(p && p.url && !urlLocal(p.url) && !p.has_api_key);
    } catch (e) {}
  }
  dot.classList.toggle('sense-clau', clauProveidor.sense);
  const motiu = clauProveidor.sense ? gregalT('ui.noKey').replace('{p}', nom) : '';
  dot.title = motiu;
  window.gregalUserAvatar?.paint();
}
let stateRefreshVersion = 0;
async function refresh(options = {}) {
  const version = ++stateRefreshVersion;
  const session = window.gregalSession || 'default';
  let r = await api('/api/state' + (options.conversation ? '?conversation=1' : ''), {headers:{'X-Gregal-Session':session}}).then(async r => {
    if (!r.ok) throw new Error(await r.text() || ('HTTP ' + r.status));
    return r.json();
  });
  if (version !== stateRefreshVersion || session !== (window.gregalSession || 'default')) return r;
  r = Object.assign({}, state.cwd === r.cwd ? state : {}, r);
  state = r;
  // Els mòduls que pinten dades de l'estat (p. ex. el model a Team run)
  // s'actualitzen quan arriba, no només en carregar.
  document.dispatchEvent(new CustomEvent('gregal:state', { detail: r }));
  if (!r.agent_busy && !runningAgentSessions.has(session)) stoppedVisualSessions.delete(session);
  // L'idioma, abans de pintar res: si el config diu anglès i ho dèiem al
  // final, tot el que aquesta passada pinta amb gregalT sortia en l'idioma
  // vell. Els data-i18n es refeien després, però el que no en porta —el
  // títol de la benvinguda— es quedava en català per sempre.
  if (window.gregalLang) window.gregalLang(r.lang);
  const fullModel = r.provider + '/' + r.model;
  $('model').textContent = r.model_name || (window.gregalModelName && window.gregalModelName(r.model)) || r.model; $('modelPill').title = gregalT('ui.chooseModel') + ' · ' + fullModel;
  $('branch').textContent = r.branch || 'workspace';
  $('project').textContent = r.project || gregalT('ui.project'); $('project').title = r.cwd || '';
  $('activeWorkspacePath').textContent = r.cwd || '';
  $('activeWorkspace').title = gregalT('ui.changeWorkspace') + (r.cwd ? ': ' + r.cwd : '');
  $('activeWorkspace').disabled = !!r.agent_busy;
  $('sideProject').textContent = r.project || gregalT('nav.project');
  $('statusDot').classList.toggle('busy', visualWorking(r));
  pintaClau(r.provider);
  $('hmode').textContent = r.mode; $('hrole').textContent = (window.gregalModelName && window.gregalModelName(r.model)) || r.model || r.current_role;
  agentMode = r.mode === 'code' || r.mode === 'autonomous' || r.mode === 'debug'; goalMode = r.mode === 'goal';
  paintMode(r.mode);
  paintSendControls();
  // Mode simple: «Pregunta o encarrega qualsevol cosa…» en lloc de «Descriu el canvi…».
  const simple = window.gregalMode?.isSimple() && (MODE_PLACE[r.mode] || MODE_PLACE.chat) === MODE_PLACE.code;
  input.placeholder = gregalT(simple ? 'composer.ph.simple' : (MODE_PLACE[r.mode] || MODE_PLACE.chat));
  // Qui respon viu a la píndola del model (app/panels.js): és la mateixa
  // pregunta i ara té un sol lloc.
  // El permís d'Actua viu al servidor (/api/access, permissions.access).
  if (r.access) permMode = r.access;
  paintPerm();
  updateInspector(state); if (!options.conversation) loadGoals();
  // La llista de converses viu a app/convs.js; es refresca sola en acabar
  // cada torn (el servidor desa la conversa i el títol pot haver canviat).
  if (!options.conversation && window.gregalPanels?.convs) window.gregalPanels.convs.load();
  // Torna l'estat: qui el necessiti (canviar de pestanya) ja el té i no
  // ha de tornar a demanar /api/state.
  return r;
}
// El permís d'Actua (agent/access.go), el mateix a totes les interfícies:
// Demana abans de canviar · Aprova les edicions del projecte (per defecte)
// · Autonomia total (mode autònom). Viu al servidor (/api/access): el
// config el recorda. El revisor automàtic és a Preferències.
let permMode = 'edits';
// Els menús antics (manual, accept, auto, review) es guardaven aquí; ara
// mana el servidor.
try { localStorage.removeItem('gregal_perm'); } catch (e) {}
// Els tres permisos, amb el que expliquen. El menú i el title en surten
// tots dos: si el text viu en dos llocs, un dels dos queda vell.
const PERMS = [
  ['ask', 'perm.ask', 'perm.askHelp'],
  ['edits', 'perm.edits', 'perm.editsHelp'],
  ['full', 'perm.full', 'perm.fullHelp'],
];
// sandboxText resumeix /api/state.sandbox per al menú de permisos.
function sandboxText(sb) {
  if (!sb || sb.mode === 'off' || !sb.mode) return gregalT('sandbox.off');
  if (sb.refuses) return gregalT('sandbox.refuses');
  if (!sb.active) return gregalT('sandbox.unsandboxed');
  return gregalT('sandbox.on').replace('{mode}', sb.mode).replace('{backend}', sb.backend).replace('{net}', sb.network_isolated && sb.network === 'off' ? 'off' : 'on');
}
// Cadenat tancat i obert: la icona sola ja diu si l'agent demana permís.
const ICONA_PANY = {
  tancat: '<svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="7" width="10" height="7" rx="1.5"/><path d="M5.5 7V4.8a2.5 2.5 0 0 1 5 0V7"/></svg>',
  obert: '<svg viewBox="0 0 16 16" width="14" height="14" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="7" width="10" height="7" rx="1.5"/><path d="M5.5 7V4.8a2.5 2.5 0 0 1 4.9-.6"/></svg>',
};
function paintPerm() {
  const pb = $('permBtn');
  if (!pb) return;
  const p = PERMS.find(x => x[0] === permMode) || PERMS[1];
  // Cadenat obert = sense aprovació manual de les accions permeses.
  const obert = permMode === 'full';
  const icon = pb.querySelector('.perm-icon');
  if (icon) icon.innerHTML = obert ? ICONA_PANY.obert : ICONA_PANY.tancat;
  const lectura = !!state && uiMode(state.mode) === 'chat';
  const nom = gregalT(lectura ? 'perm.readonly' : p[1]);
  const label = $('permLabel');
  if (label) label.textContent = gregalT(lectura ? 'perm.readonlyShort' : p[1] + 'Short');
  pb.classList.toggle('obert', obert);
  // Al pla no es toca res fins que l'aproves: el permís compta després.
  const actua = !state || uiMode(state.mode) === 'act';
  pb.classList.toggle('inactiu', uiMode(state?.mode) === 'plan');
  pb.classList.toggle('lectura', lectura);
  // A Actua amb autonomia total, la vora també indica que les accions
  // permeses s'executen sense aprovació manual.
  const box = $('box');
  if (box) box.classList.toggle('perm-risc', obert && actua);
  // «Edicions automàtiques» mentia si el config força edit: ask (cada edició
  // preguntava igualment). Si /api/state ho exposa (tool_perms), es diu.
  const tp = state && state.tool_perms;
  const forcat = permMode === 'edits' && tp && ['edit', 'write', 'patch'].some(t => tp[t] === 'ask');
  pb.classList.toggle('perm-forcat', !!forcat);
  if (label && forcat) label.textContent += ' *';
  // El detall al hover, que és on el vas a buscar quan dubtes.
  pb.title = gregalT(p[1]) + ' - ' + gregalT(p[2]) + (forcat ? '\n' + gregalT('access.editForcedAsk') : '');
  pb.setAttribute('aria-label', gregalT('ui.permissions') + ': ' + nom);
}
document.addEventListener('gregal:idioma', () => {
  setSideCompact(sideCompacta());
  paintPerm();
  paintView();
  // aplica() posa el text per defecte als data-i18n; el que depèn de
  // l'estat es torna a pintar a sobre.
  if (state && state.provider) {
    $('sideProject').textContent = state.project || gregalT('nav.project');
    $('modelPill').title = gregalT('ui.chooseModel') + ' · ' + state.provider + '/' + state.model;
    updateInspector(state);
  }
  pintaTodo();
  loadGoals();
  if ($('permMenu') && !$('permMenu').hidden) togglePermMenu(true);
  if (currentView === 'programat') loadJobsPage();
  if (currentView === 'automatitzacions') window.gregalAutomations?.load();
  // The winds workspace already repaints its local state on gregal:idioma.
  if (currentView === 'mcp') loadMcpPage();
});
// paintMode marca el mode actiu al commutador. Un sol lloc: abans el
// pintaven tres.
function paintMode(mode) {
  const picker = $('modePicker');
  const value = uiMode(mode);
  picker.value = value;
  picker.title = gregalT(value === 'chat' ? 'mode.askHelp' : value === 'plan' ? 'mode.planHelp' : 'mode.actHelp');
  const planFirst = $('planFirst');
  if (planFirst) { planFirst.setAttribute('aria-pressed', String(value === 'plan')); planFirst.hidden = value === 'chat'; }
  const chip = $('modeChip');
  if (chip) {
    const special = mode === 'goal' || mode === 'debug';
    chip.hidden = !special;
    chip.dataset.mode = special ? mode : '';
    const label = $('modeChipLabel');
    if (label && special) label.textContent = gregalT(mode === 'goal' ? 'mode.objectiu' : mode === 'debug' ? 'mode.debug' : 'mode.autonom');
  }
  if (typeof paintPerm === 'function') paintPerm();
}
// El menú de permisos: tot visible i amb l'explicació al costat, en comptes
// d'un botó que anava rodant entre tres estats sense dir quins eren.
function togglePermMenu(obre) {
  let menu = $('permMenu');
  if (!menu) {
    menu = document.createElement('div');
    menu.id = 'permMenu';
    menu.className = 'perm-menu';
    menu.setAttribute('role', 'menu');
    // Neix amagat: si no, el primer clic el troba obert i el tanca, i
    // semblava que el botó no fes res.
    menu.hidden = true;
    $('permBtn').parentElement.appendChild(menu);
  }
  const mostra = obre == null ? menu.hidden : obre;
  if (!mostra) {
    menu.hidden = true;
    $('permBtn').setAttribute('aria-expanded', 'false');
    return;
  }
  // «Només lectura» és un permís més: el primer de la llista, el més prudent.
  const lectura = uiMode(state.mode) === 'chat';
  const item = (v, nom, ajuda, on) => '<button role="menuitemradio" aria-checked="' + on + '" class="' + (on ? 'on' : '') +
    '" data-p="' + v + '"><b>' + gregalT(nom) + '</b><span>' + gregalT(ajuda) + '</span></button>';
  menu.innerHTML = item('readonly', 'perm.readonly', 'perm.readonlyHelp', lectura) +
    PERMS.map(([v, nom, ajuda]) => item(v, nom, ajuda, !lectura && v === permMode)).join('') +
    '<div class="perm-sandbox faint" title="' + escapeHTML((state.sandbox && (state.sandbox.warning || state.sandbox.guarantee)) || '') + '">' +
    escapeHTML(sandboxText(state.sandbox)) + '</div>';
  menu.querySelectorAll('[data-p]').forEach(b => b.onclick = async () => {
    togglePermMenu(false);
    if (b.dataset.p === 'readonly') { await setMode('chat'); paintPerm(); return; }
    // Sortir de només lectura torna al mode de sempre (o al pla, si hi era).
    if (uiMode(state.mode) === 'chat') await setMode('act');
    setPermMode(b.dataset.p);
  });
  menu.hidden = false;
  $('permBtn').setAttribute('aria-expanded', 'true');
}
document.addEventListener('click', e => {
  const m = $('permMenu');
  if (m && !m.hidden && !e.target.closest('#permMenu') && !e.target.closest('#permBtn')) togglePermMenu(false);
});
document.addEventListener('keydown', e => {
  const m = $('permMenu');
  if (e.key === 'Escape' && m && !m.hidden) { e.preventDefault(); e.stopPropagation(); togglePermMenu(false); $('permBtn').focus(); }
}, true);
async function setPermMode(next, confirmed = false) {
  // Els noms dels menús antics (preferències desades, integradors).
  next = ({manual:'edits', accept:'edits', review:'edits', auto:'full'})[next] || next;
  const permName = mode => gregalT((PERMS.find(x => x[0] === mode) || PERMS[1])[1]);
  const owner = currentSession();
  if (next === 'full' && state.mode !== 'autonomous' && !confirmed && !await (globalThis.gregalConfirm||confirm)(gregalT('perm.confirmFull'))) return false;
  try {
    if (owner !== currentSession()) return false;
    const r = await api('/api/access', {method:'POST', body:JSON.stringify({access: next}), headers:{'X-Gregal-Session':owner}});
    if (owner !== currentSession()) return false;
    if (!r.ok) throw new Error(await r.text());
    permMode = next;
    activityItem('permís', permName(permMode), gregalT('perm.detail.' + permMode), permMode === 'full' ? 'warn' : 'ok');
  } catch (e) {
    activityItem('permissiu', 'Error', String(e.message || e), 'err');
    return false;
  }
  paintPerm(); await refresh();
  // Accés complet = mode autònom (itera sol fins a l'objectiu).
  if (next === 'full') autonomyModelHint();
  return true;
}
// Planifica: el missatge proposa un pla (doPlan) i no s'executa res fins
// que l'aproves des de la targeta del pla, que passa a Actua.
// («Primer el pla» era un interruptor a part; ara és el mode.)
try { localStorage.removeItem('gregal_plan_first'); } catch (e) {}
function persistentInput(){
  return window.gregalPersistentChat?.send(input,'code:'+(window.gregalSession||'default'),'code',!!pendingImgs.length);
}
function sendByMode() {
  if (stoppingSessions.has(currentSession()) || imagesPending() || persistentInput()) return;
  if (pendingImgs.length && !(agentMode || goalMode)) { sys(gregalT('ui.cua.imgMode')); return; }
  if(!pendingImgs.length && window.gregalNews?.command(input.value)){
    input.value='';input.dispatchEvent(new Event('input'));return;
  }
  marcaSortida();
  if (state.mode === 'plan') return doPlan();
  if (!(agentMode || goalMode)) return doChat();
  return doAgent();
}
async function setMode(next) {
  try {
    const response = await api('/api/mode', {method:'POST', body:JSON.stringify({mode:next})});
    if (!response.ok) throw new Error(await response.text());
  } catch (e) {
    activityItem('mode', 'Error', String(e.message || e), 'err');
    return false;
  }
  await refresh();
  const ara = state.mode || next;
  const detall = ['code', 'chat', 'goal', 'autonomous', 'debug', 'plan'].includes(ara) ? gregalT('mode.detail.' + ara) : '';
  activityItem('mode', modeBadge(ara) || ara, detall, 'ok');
  if (ara === 'autonomous') autonomyModelHint();
}
// El mode autònom itera sol fins a l'objectiu i pot fer centenars de crides:
// amb un model que es paga per crida, val més un de local o sense límits
// (el servidor els diu a /api/models «unlimited»: locals, llama-server/Ollama
// propis o marcats unlimited: true). Si el model actual no ho és i n'hi ha
// algun, ho diu amb un botó per canviar-hi d'un clic.
async function autonomyModelHint() {
  try {
    const m = await (await api('/api/models')).json();
    const tria = window.gregalModelFilters.suggestUnlimited(m);
    if (!tria) return;
    const nom = (m.names && m.names[tria]) || tria.split('/').pop();
    const box = add('a', '', '<div class="autonomy-hint"><b>' + escapeHTML(gregalT('autonomy.hintTitle')) + '</b><p>' + escapeHTML(gregalT('autonomy.hintBody')) + '</p>'
      + '<div class="goal-row"><button class="primary" data-use></button><button data-skip>' + escapeHTML(gregalT('autonomy.keep')) + '</button></div></div>');
    box.querySelector('[data-use]').textContent = gregalT('autonomy.use').replace('{m}', nom);
    box.querySelector('[data-use]').onclick = async () => {
      const r = await api('/api/model', { method: 'POST', body: JSON.stringify({ model: tria }) });
      box.querySelector('.goal-row').textContent = r.ok ? gregalT('autonomy.switched').replace('{m}', nom) : gregalT('autonomy.failed');
      refresh();
    };
    box.querySelector('[data-skip]').onclick = () => box.remove();
  } catch (e) {}
}
$('modePicker').onchange = async e => {
  if (await setMode(e.target.value) === false) paintMode(state.mode);
};
$('modeChipExit').onclick = () => setMode('act');
$('planFirst').onclick = () => setMode(uiMode(state.mode) === 'plan' ? 'act' : 'plan');
document.querySelectorAll('[data-special-mode]').forEach(b => { b.onclick = () => setMode(b.dataset.specialMode); });
$('parallelBtn').onclick = () => doParallel();
$('rewindBtn').onclick = async () => {
  if (!await (globalThis.gregalConfirm||confirm)(gregalT('rewind.confirm'))) return;
  try {
    const r = await api('/api/rewind', {method:'POST', body:'{}'}).then(r => r.json());
    activityItem('rewind', gregalT('act.desfets'), rewindSummary(r.summary), 'ok');
  } catch (e) {
    activityItem('rewind', gregalT('rewind.failed'), String(e.message || e), 'err');
  }
  await refresh();
};
// rewindSummary: el resum ve del journal compartit (internal/tools), que el
// redacta en català perquè també el llegeixen el TUI i Telegram.
function rewindSummary(s) {
  const txt = String(s || '').trim();
  if (!txt || txt === 'res a desfer') return gregalT('act.resadesfer');
  return txt.replace(/(^|· )restaurats: /g, '$1' + gregalT('rewind.restored')).replace(/(^|· )esborrats: /g, '$1' + gregalT('rewind.deleted'));
}
$('menu').onclick = () => {
  const split = document.body.classList.contains('dock-focus');
  if (split) setView('agent');
  const reopen = split || $('side').classList.contains('closed') || $('side').classList.contains('compact');
  if (reopen) setSideCompact(false);
  setSide(reopen);
};
$('permBtn').onclick = e => { e.stopPropagation(); togglePermMenu(); };
// Vista del transcript: Normal (eines plegades) · Detallada (tot) · Resum (només respostes).
let viewMode = 'normal';
try { viewMode = localStorage.getItem('gregal_view') || 'normal'; } catch (e) {}
function paintView() {
  const labels = {normal:'menu.transcript', verbose:'prefs.detail.verbose', summary:'prefs.detail.summary'};
  // Ull dibuixat (no emoji) i «Vista: …»: només «Normal» no deia de què.
  $('viewBtn').innerHTML = '<span class="calma-ico"><svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6"/></svg></span> <span>' +
    escapeHTML(gregalT('menu.view') + ': ' + (gregalT(labels[viewMode] || labels.normal) || 'Normal')) + '</span>';
  document.body.classList.remove('view-normal', 'view-verbose', 'view-summary');
  document.body.classList.add('view-' + viewMode);
}
$('viewBtn').onclick = () => {
  const order = ['normal', 'verbose', 'summary'];
  viewMode = order[(order.indexOf(viewMode) + 1) % order.length];
  try { localStorage.setItem('gregal_view', viewMode); } catch (e) {}
  paintView();
};
paintView();
// Modal de dreceres.
$('keysBtn').onclick = () => $('keysModal').classList.add('on');
$('keysClose').onclick = () => { $('keysModal').classList.remove('on'); input.focus(); };
$('keysModal').onclick = e => { if (e.target.id === 'keysModal') $('keysModal').classList.remove('on'); };
$('sideClose').onclick = () => setSide(false);
$('sideShade').onclick = () => setSide(false);
document.querySelectorAll('[data-view]').forEach(button => button.addEventListener('click', () => setView(button.dataset.view)));
// Cada producte, el seu rail: el que és de l'altre no hi surt (display, no
// hidden, perquè els plugins fan servir hidden per encendre i apagar-los).
document.querySelectorAll('.side-view[data-view]').forEach(b => { if (!productAllows(b.dataset.view)) b.style.display = 'none'; });
// Damunt de «Nova sessió», dues pestanyes —Vents i Codi— per canviar de
// producte al mateix servidor. Els Vents són la portada; Codi és l'espai de
// programar (canvis, fitxers, terminal, GitHub). Jocs és una altra app i no hi surt.
(() => {
  const box = $('productSwitch');
  if (!box) return;
  // L'instal·lador de Jocs no mostra cap pestanya: és una app a part.
  if (window.gregalDesktop?.edition === 'jocs') return;
  const all = [['vents', '/vents/', 'product.vents', 'Vents'], ['codi', '/', 'product.codi', 'Codi']];
  if (!window.gregalDesktop) {
    all[1][1] = '/codi/';
    all.unshift(['general', '/', 'product.general', 'General']);
  }
  box.hidden = false;
  const label = () => gregalT('product.switch') || 'Gregal';
  const tabs = () => {
    box.textContent = '';
    box.title = label(); box.setAttribute('aria-label', label());
    all.forEach(([p, href, key, fallback]) => {
      const t = document.createElement('button');
      t.type = 'button';
      t.dataset.product = p;
      t.setAttribute('role', 'tab');
      t.setAttribute('aria-selected', String(p === PRODUCT));
      t.tabIndex = p === PRODUCT ? 0 : -1;
      t.textContent = gregalT(key) || fallback;
      if (p === PRODUCT) t.classList.add('active'); else t.onclick = () => { location.href = href; };
      box.append(t);
    });
  };
  tabs();
  // Les fletxes mouen el focus entre les dues pestanyes, com un tablist.
  box.addEventListener('keydown', e => {
    if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
    const items = [...box.querySelectorAll('[role="tab"]')];
    const i = items.indexOf(document.activeElement);
    if (i < 0) return;
    e.preventDefault();
    items[(i + (e.key === 'ArrowRight' ? 1 : items.length - 1)) % items.length].focus();
  });
  document.addEventListener('gregal:idioma', tabs);
})();
// El menú «Més» és de les eines de codi (coneixement, agents, GitHub, Retro…).
if (PRODUCT !== 'codi') { const more = $('sideMore'); if (more) more.style.display = 'none'; }
// Quan els mòduls (vents, Arena) ja hi són: s'executen abans de DOMContentLoaded.
if (PRODUCT !== 'codi') {
  const home = () => setView(productHome());
  if (document.readyState === 'loading') addEventListener('DOMContentLoaded', home, { once: true }); else setTimeout(home, 0);
}
// novaConversa tanca la d'ara (que ja s'ha desat sola a cada torn) i buida
// la pantalla. Hi arriben el botó i Ctrl+N.
async function novaConversa() {
  if (sending || state.agent_busy) {
    // Una conversa nova té sessió pròpia si l'actual encara treballa.
    await window.gregalPanels?.sessions.open(state.cwd);
    input.value = ''; input.dispatchEvent(new Event('input')); input.focus();
    return;
  }
  await api('/api/new', {method:'POST', body:'{}'});
  // Des de Backlog, Docs o qualsevol altra vista, «Nova conversa» porta al xat:
  // a la barra ja no hi ha l'entrada «Xat» (app/shell-layout.js).
  if (currentView !== 'agent' && productAllows('agent')) setView('agent');
  main.innerHTML = ''; seguintFinal = true; finalTop = 0; main.classList.remove('on'); hero.hidden = currentView !== 'agent'; hero.style.display = 'flex'; input.value = '';
  $('toBottom').hidden = true; // sense conversa no hi ha final on anar (tapava la salutació)
  input.dispatchEvent(new Event('input'));
  $('activity').innerHTML = '<div class="activity-empty" data-i18n="inspector.activityHint">' + escapeHTML(gregalT('inspector.activityHint')) + '</div>';
  // La conversa que acabem de tancar ja té títol: refresquem la llista.
  if (window.gregalPanels && window.gregalPanels.convs) window.gregalPanels.convs.load();
  if (mobile.matches) setSide(false); refresh(); input.focus();
}
$('newchat').onclick = novaConversa;
// El ⚙ obre Preferències (app/prefs.js); els proveïdors són una secció de
// dins. Exposem el que el panell necessita cridar.
window.toggleProv = toggleProv;
window.gregalSetView = v => { viewMode = v; try { localStorage.setItem('gregal_view', v); } catch (e) {} paintView(); };
window.gregalSetPerm = v => setPermMode(v);
const GH_ACTIONS = {
  gh_issue: [['list','gh.listIssues'],['view','gh.viewIssue']],
  gh_pr: [['list','gh.listPRs'],['view','gh.viewPR'],['diff','gh.viewDiff'],['checks','gh.viewChecks']]
};
function refreshGitHubActions() {
  const tool = $('ghTool').value, select = $('ghAction');
  select.innerHTML = '';
  // data-i18n: aplica() les torna a traduir quan es canvia d'idioma.
  (GH_ACTIONS[tool] || []).forEach(([value, key]) => {
    const o = document.createElement('option'); o.value = value; o.dataset.i18n = key; o.textContent = gregalT(key) || value; select.appendChild(o);
  });
  $('ghNumber').disabled = select.value === 'list';
}
async function runGitHub() {
  const tool = $('ghTool').value, action = $('ghAction').value;
  const output = $('ghOutput');
  output.textContent = gregalT('gh.loading'); $('ghRun').disabled = true;
  try {
    const r = await api('/api/github', {method:'POST', body:JSON.stringify({
      tool, action, number:Number($('ghNumber').value || 0), query:$('ghQuery').value.trim(), repo:$('ghRepo').value.trim()
    })});
    const body = await r.text();
    if (!r.ok) throw new Error(body);
    const data = JSON.parse(body); output.textContent = data.output || gregalT('gh.noResults');
    activityItem('github', tool + ' · ' + action, gregalT('gh.done'), 'ok');
  } catch (e) {
    output.textContent = 'Error: ' + e; activityItem('github', gregalT('gh.failed'), String(e), 'bad');
  } finally { $('ghRun').disabled = false; }
}
$('ghTool').onchange = refreshGitHubActions;
$('ghAction').onchange = () => { $('ghNumber').disabled = $('ghAction').value === 'list'; };
$('ghRun').onclick = runGitHub;
refreshGitHubActions();
const desktopToken = window.gregalDesktop?.apiToken;
const desktopAuth = typeof desktopToken === 'string';
let apiToken = desktopAuth ? desktopToken : '';
if (!desktopAuth) {
  try { apiToken = localStorage.getItem('gregal_token') || ''; } catch (e) {}
}
try {
  // Legacy browser URLs are supported; desktop credentials stay in memory.
  const qt = new URLSearchParams(location.search).get('token');
  if (qt && qt.trim()) {
    if (!desktopAuth) {
      apiToken = qt.trim();
      try { localStorage.setItem('gregal_token', apiToken); } catch (e) {}
    }
    history.replaceState(null, '', location.pathname);
  }
} catch (e) {}
// demanaCredencials mostra la porta d'entrada del servidor: usuari i
// contrasenya (que el backend bescanvia per un token de sessió). Torna el
// token, o null si l'usuari tanca el diàleg. Com el prompt antic, només
// surt quan una petició rep 401: si ja tens sessió, mai el veus.
let loginPendent = null;
let loginChanged = false;
// Dues peticions amb 401 alhora: el guard es pren abans del primer await; si no,
// sortien dues portes i, en entrar, una es quedava oberta a sobre de l'app.
function demanaCredencials() {
  if (!loginPendent) loginPendent = obreCredencials();
  return loginPendent;
}
async function obreCredencials() {
  // panels.js (defer) defineix window.gregalT a l'arrencada; si el 401 ha
  // arribat abans, espera que hi sigui perquè el diàleg no surti amb claus
  // sense traduir.
  await new Promise(res => {
    let n = 0;
    const tick = () => {
      if (typeof window.gregalT === 'function' || n++ > 30) res();
      else setTimeout(tick, 100);
    };
    tick();
  });
  // Les cadenes viuen aquí mateix, no a i18n.js: la pantalla d'entrada ha
  // de sortir ben pintada encara que el navegador tingui un i18n.js vell a
  // la cache. Si gregalT hi és, mana (manté l'idioma triat a la web).
  const CA = { title: 'Entra a Gregal', subtitle: 'Usuari i contrasenya del teu compte.', user: 'Usuari', password: 'Contrasenya', enter: 'Entra', bad: 'Usuari o contrasenya incorrectes.', offline: 'No hi ha connexió amb el servidor.' };
  const EN = { title: 'Sign in to Gregal', subtitle: 'Your account user and password.', user: 'User', password: 'Password', enter: 'Sign in', bad: 'Wrong user or password.', offline: 'No connection to the server.' };
  const t = k => {
    // k arriba amb el prefix complet ('auth.title'); dic, sense prefix.
    const curt = k.startsWith('auth.') ? k.slice(5) : k;
    if (typeof window.gregalT === 'function') { const v = window.gregalT(k); if (v && v !== k) return v; }
    const L = (document.documentElement.lang || 'ca').toLowerCase().startsWith('en') ? EN : CA;
    return L[curt] || CA[curt] || k;
  };
  const porta = new Promise(resolve => {
    const back = document.createElement('div');
    back.id = 'gregalLogin';
    back.style.cssText = 'position:fixed;inset:0;background:rgba(0,0,0,.55);display:flex;align-items:center;justify-content:center;z-index:9999';
    const card = document.createElement('div');
    card.style.cssText = 'background:var(--panel,#fff);color:var(--ink);border-radius:var(--r-lg);padding:28px 26px;width:min(92vw,340px);box-shadow:0 18px 50px rgba(0,0,0,.35);font:inherit';
    card.innerHTML =
      '<h2 style="margin:0 0 4px;font-size:var(--t4);font-weight:700">' + t('auth.title') + '</h2>' +
      '<p style="margin:0 0 18px;color:var(--muted);font-size:var(--t2)">' + t('auth.subtitle') + '</p>' +
      '<form id="gregalLoginForm" style="display:flex;flex-direction:column;gap:10px">' +
      '<input name="user" type="text" autocomplete="username" placeholder="' + t('auth.user') + '" aria-label="' + t('auth.user') + '" style="padding:11px 12px;border:1px solid var(--line);border-radius:var(--r-lg);font:inherit;background:transparent;color:inherit">' +
      '<input name="password" type="password" autocomplete="current-password" placeholder="' + t('auth.password') + '" aria-label="' + t('auth.password') + '" style="padding:11px 12px;border:1px solid var(--line);border-radius:var(--r-lg);font:inherit;background:transparent;color:inherit">' +
      '<p id="gregalLoginError" role="alert" style="margin:0;color:var(--red);font-size:var(--t2);min-height:1em"></p>' +
      '<button type="submit" style="padding:11px 12px;border:0;border-radius:var(--r-lg);background:var(--accent);color:var(--bg);font:inherit;font-weight:600;cursor:pointer">' + t('auth.enter') + '</button>' +
      '</form>';
    back.append(card);
    document.body.append(back);
    const tanca = tok => { back.remove(); loginPendent = null; resolve(tok); };
    card.querySelector('form').addEventListener('submit', async ev => {
      ev.preventDefault();
      const f = ev.target;
      const err = card.querySelector('#gregalLoginError');
      err.textContent = '';
      try {
        const r = await fetch('/api/login', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ user: f.user.value.trim(), password: f.password.value }) });
        if (!r.ok) { err.textContent = t('auth.bad'); f.password.value = ''; return; }
        const d = await r.json();
        try { localStorage.setItem('gregal_token', d.token); } catch (e) {}
        // A pending Vents request (including an upload or an approval) belongs
        // to the account that prepared it. Never replay it as another user.
        if (window.gregalWindWorkspace?.accountChanged?.(d.draftScope)) {
          loginChanged = true;
          tanca(null);
          window.location.reload();
          return;
        }
        tanca(d.token);
        // Les preferències del compte (profile-sync.js) s'apliquen ara, no al proper inici.
        document.dispatchEvent(new CustomEvent('gregal:login'));
      } catch (e) { err.textContent = t('auth.offline'); }
    });
    const f_user = card.querySelector('input[name=user]');
    if (f_user && !f_user.value) f_user.focus();
  });
  return porta;
}

// Several independent surfaces mount in the same frame. Only share the
// in-flight request, never a cached result. Every consumer gets its own body.
// File contents, run/event streams and requests with custom options are out.
const activeReads = new Map();
const sharedRead = /^\/api\/(?:state|backlog|plugins|providers|models|sessions(?:\/live)?|workspaces|agents\/defined|winds(?:\/(?:threads|squads|rotllanes|tasks|meta|pending|shelf|import-skills))?)(?:\?|$)/;
async function fetchForView(url, options) {
  if ((options.method || 'GET').toUpperCase() !== 'GET') {
    activeReads.clear();
    try { return await fetch(url,options); }
    finally { activeReads.clear(); }
  }
  if (!sharedRead.test(url) || Object.keys(options).some(k => k !== 'method' && k !== 'headers') ||
      Object.keys(options.headers).some(k => k !== 'Authorization' && k !== 'X-Gregal-Session')) return fetch(url,options);
  const scope = JSON.stringify([url,options.headers['X-Gregal-Session'] || '']);
  const auth = options.headers.Authorization;
  const existing = activeReads.get(scope);
  if (existing && existing.auth === auth) {
    const response = await existing.request;
    return response.clone();
  }
  const task = {auth,request:fetch(url,options)};
  activeReads.set(scope,task);
  try { return await task.request; }
  finally { if (activeReads.get(scope) === task) activeReads.delete(scope); }
}

// Fora de línia: quan el backend no respon (mort, reiniciant-se, port
// canviat) la pàgina deia «Failed to fetch» dins d'una bombolla i els
// sondejos continuaven picant cada segon en silenci. Ara una franja a
// dalt ho diu, els sondejos s'espaien, i en tornar la connexió tot es
// refresca sol.
let offlineDes = 0;
function marcaOffline(on) {
  const era = !!offlineDes;
  if (on && !era) offlineDes = Date.now();
  if (!on) offlineDes = 0;
  window.gregalOffline = !!on;
  document.body.classList.toggle('offline', !!on);
  const bar = document.getElementById('offlineBar');
  if (bar) bar.hidden = !on;
  if (era && !on) refresh().catch(() => {});
}
async function api(url, opts, authRetried = false) {
  if (loginChanged) throw new Error(window.gregalT('auth.required'));
  const attempted = apiToken;
  opts = opts || {};
  opts.headers = Object.assign({}, opts.headers);
  if (apiToken) opts.headers['Authorization'] = 'Bearer ' + apiToken;
  // G1: cada pestanya és una sessió del backend.
  if (window.gregalSession && !opts.headers['X-Gregal-Session']) opts.headers['X-Gregal-Session'] = window.gregalSession;
  let r;
  try { r = await fetchForView(url, opts); }
  catch (e) {
    if (opts.signal && opts.signal.aborted) throw e;
    marcaOffline(true);
    // El text del navegador («Failed to fetch», «NetworkError when…») no diu
    // res a qui el llegeix i acabava enganxat als avisos de mitja app.
    const off = new Error(window.gregalT('auth.offline'));
    off.cause = e; off.offline = true;
    throw off;
  }
  marcaOffline(false);
  if (r.status === 401) {
    if (desktopAuth) {
      // L'escriptori connectat a un servidor amb un token caducat o revocat:
      // la finestra «Connexió» és on es torna a entrar (una sola vegada).
      const d = window.gregalDesktop;
      if (d?.connection?.mode === 'server' && !d.connection.locked && typeof d.openConnection === 'function' && !window.__gregalConnAsked) {
        window.__gregalConnAsked = true;
        d.openConnection('server');
      }
      throw new Error(window.gregalT('auth.required'));
    }
    if (authRetried || loginChanged) throw new Error(window.gregalT('auth.required'));
    if (apiToken && attempted !== apiToken) return api(url, opts, true);
    // La porta d'entrada són ara usuari i contrasenya, no el token:
    // el login els bescanvia per un token de sessió que viu al localStorage.
    apiToken = await demanaCredencials();
    if (apiToken) return api(url, opts, true);
    throw new Error(window.gregalT('auth.required'));
  }
  return r;
}
async function stream(url, payload, onEvent, onLegacyEvent) {
  const streamSession = window.gregalSession || 'default';
  // La cua v2 és durable, però només s'usa quan el servidor anuncia events
  // d'interacció estructurats; així approve/question continuen tenint key i
  // opcions. Amb servidors actuals cau al lector SSE legacy sense duplicar el
  // torn ni perdre aprovacions.
  if (url === '/api/agent' && window.gregalRuns) {
    const used = await window.gregalRuns.run(payload.task, payload.images || [], payload.mode || state.mode || '', onEvent, payload.persistent);
    if (used) return;
  }
  return new Promise((resolve, reject) => {
    const ctrl = new AbortController();
    streamControllers.set(streamSession, ctrl);
    let settled = false;
    const finish = fn => {
      if (settled) return;
      settled = true;
      if (streamControllers.get(streamSession) === ctrl) streamControllers.delete(streamSession);
      fn();
    };
    // Si la connexió mor en silenci, la bombolla "Analitzant…" es quedava
    // oberta per sempre i calia recarregar. Heartbeat: sense dades en 180s,
    // avorta i ho diu en clar.
    let lastData = Date.now();
    const watchdog = setInterval(() => {
      if (Date.now() - lastData > 180000) {
        clearInterval(watchdog);
        try { ctrl.abort(); } catch (e) {}
        finish(() => reject(new Error(gregalT('ui.streamStalled'))));
      }
    }, 5000);
    api(url, {method:'POST', body:JSON.stringify(payload), signal:ctrl.signal, headers:{'X-Gregal-Session':streamSession}}).then(resp => {
      if (!resp.ok) {
        clearInterval(watchdog);
        resp.text().then(t => finish(() => reject(new Error(t || ('HTTP ' + resp.status)))));
        return;
      }
      const rd = resp.body.getReader(), dec = new TextDecoder(); let buf = '';
      const pump = () => rd.read().then(({done,value}) => {
        if (done) { clearInterval(watchdog); finish(resolve); return; }
        lastData = Date.now();
        buf += dec.decode(value, {stream:true}); let i;
        while ((i = buf.indexOf('\n\n')) >= 0) {
          const frame = buf.slice(0,i); buf = buf.slice(i+2); let data = '', ev = '';
          frame.split('\n').forEach(l => { if (l.startsWith('event:')) ev=l.slice(6).trim(); else if (l.startsWith('data:')) data+=l.slice(5).trim(); });
          if (ev && data) {
            try { const parsed = JSON.parse(data); if (onLegacyEvent) onLegacyEvent(ev, parsed); onEvent(ev, parsed); }
            catch (e) { activityItem('error', gregalT('ui.eventMalformed'), String(e && e.message || e), 'bad'); }
          }
        }
        pump();
      }, err => {
        clearInterval(watchdog);
        if (err && err.name === 'AbortError') finish(() => resolve());
        else finish(() => reject(err instanceof Error ? err : new Error(String(err))));
      });
      pump();
    }).catch(err => {
      clearInterval(watchdog);
      if (err && err.name === 'AbortError') finish(() => resolve());
      else finish(() => reject(err instanceof Error ? err : new Error(String(err))));
    });
  });
}
// open: què obre l'avís si es toca ("session:<id>"). Sense, només porta a l'app.
function notify(title, body, open) {
  try { if (window.gregalDesktop && window.gregalDesktop.notify) { window.gregalDesktop.notify(title, body, open || ''); return; } } catch (e) {}
  try {
    if (window.Notification && Notification.permission === 'granted') {
      const n = new Notification(title, {body, tag: open || undefined});
      n.onclick = () => { try { window.focus(); n.close(); openFromNotification(open); } catch (e) {} };
    }
  } catch (e) {}
}
// El que diu l'avís d'una feina acabada: el títol de la conversa i el
// començament de la resposta, en text pla. Abans deia «Tasca completada
// (pas 0)», que no explicava res.
function notifyPlain(text, max = 180) {
  const t = String(text || '')
    .replace(/```[\s\S]*?```/g, ' ')
    .replace(/!\[[^\]]*\]\([^)]*\)/g, ' ')
    .replace(/\[([^\]]+)\]\([^)]*\)/g, '$1')
    .replace(/<[^>]+>/g, ' ')
    .replace(/^\s*(#{1,6}|>|[-*+]|\d+[.)])\s+/gm, '')
    .replace(/[*_`~|]+/g, '')
    .replace(/\s+/g, ' ').trim();
  return t.length > max ? t.slice(0, max - 1).replace(/\s+\S*$/, '') + '…' : t;
}
function notifyTitle(session, fallback) {
  const s = window.gregalPanels?.sessions?._lastList?.find?.(x => x.id === session);
  const title = s && s.title ? String(s.title).trim() : '';
  return title ? title.slice(0, 120) : (fallback || 'Gregal');
}
function notifyDone(session, reply, fallback) {
  notify(notifyTitle(session, 'Gregal'), notifyPlain(reply) || fallback, 'session:' + session);
}
async function openFromNotification(open) {
  const m = /^session:(.+)$/.exec(String(open || ''));
  if (!m) return;
  try { await window.gregalPanels?.sessions?.switchTo?.(m[1]); setView('agent'); } catch (e) {}
}
try { window.gregalDesktop?.onNotificationOpen?.(open => { if (String(open).startsWith('session:')) openFromNotification(open); }); } catch (e) {}
// Chat and plan can also outlive their tab. Keep their completion and any
// outstanding cancel bound to that tab, as for a durable agent run.
function beginSimpleTurn() {
  const session = currentSession(), queue = cua, token = {};
  runVisualTokens.set(session, token);
  runningAgentSessions.add(session);
  setSending(true);
  return completed => {
    if (runVisualTokens.get(session) !== token) return;
    runVisualTokens.delete(session);
    runningAgentSessions.delete(session);
    if (!completed && queue.length) queue.paused = true;
    if (queue !== cua) return;
    setSending(false); refresh();
    if (document.activeElement === document.body) input.focus();
  };
}

async function doChat(queued) {
  if (sending) return;
  const text = queued ? queued.text : input.value.trim(); if (!text) return;
  const persistent = queued ? queued.persistent : window.gregalPersistentChat?.active?.('code:' + currentSession());
  const finish = beginSimpleTurn();
  let completed = false;
  if (!queued) { input.value=''; input.dispatchEvent(new Event('input')); input.style.height='auto'; }
  add('u','',md(text));
  // .answering / .failed: l'estat del torn per al navegador de prompts.
  const box=add('a answering','', '<span class="spin">' + escapeHTML(gregalT('ui.analyzing')) + '</span>'); let acc='', paintTimer=null, lastPaintAt=0;
  activityItem('xat',gregalT('act.consulta'),text.slice(0,70),'warn');
  const paint=()=>{ if(paintTimer)return; paintTimer=setTimeout(()=>{paintTimer=null;mdLive(box.querySelector('.body'),acc);lastPaintAt=Date.now();fixaFinal();},Math.max(0,120-(Date.now()-lastPaintAt))); };
  try {
    await stream('/api/chat',{message:text,...(persistent?{persistent:true}:{})},(ev,d)=>{
      if(ev==='token'){acc+=d.text;paint();}
      else if(ev==='done'){completed=true;if(paintTimer){clearTimeout(paintTimer);paintTimer=null;}acc=d.reply;box.querySelector('.body').innerHTML=md(d.reply);mdBo(d.reply,box);activityItem('xat',gregalT('act.resposta'),'', 'ok');}
      else if(ev==='verify_start')activityItem('revisor',gregalT('act.revisant.resp'),'', 'warn');
      else if(ev==='verify')verdict(d);
      else if(ev==='error'){box.classList.add('failed');box.querySelector('.body').innerHTML='<span style="color:var(--red)">Error: '+escapeHTML(d.message)+'</span>';activityItem('error',gregalT('ui.chatFailed'),d.message,'bad');}
    });
  } catch(e) { const msg=(e&&e.message)?e.message:String(e); box.classList.add('failed'); box.querySelector('.body').textContent='Error: '+msg; activityItem('error',gregalT('act.connexio'),msg,'bad'); notify('Gregal · error', msg); }
  finally { clearTimeout(paintTimer); box.classList.remove('answering'); finish(completed); }
}
async function doParallel() {
  if (sending) return;
  const text = input.value.trim(); if (!text) { sys(gregalT('ui.compara.buit')); return; }
  setSending(true); input.value=''; input.dispatchEvent(new Event('input')); input.style.height='auto'; add('u','',md(text));
  activityItem('paral·lel',gregalT('ui.comparisonStarted'),text.slice(0,70),'warn'); refresh();
  try {
    const r = await api('/api/parallel',{method:'POST',body:JSON.stringify({message:text})});
    if (!r.ok) throw new Error(await r.text());
    const d = await r.json();
    (d.results || []).forEach(x => {
      const label = '◆ ' + x.role + ' · ' + x.provider + '/' + x.model;
      if (x.error) add('t','', '<div class="tool blocked"><b>'+escapeHTML(label)+'</b><br>'+escapeHTML(x.error)+'</div>');
      else add('a','', '<div class="goal-head"><b>'+escapeHTML(label)+'</b></div>'+md(x.reply || gregalT('ui.noReply')));
      activityItem('model',x.role,x.error || gregalT('ui.replyReceived'),x.error ? 'bad' : 'ok');
    });
    activityItem('paral·lel',gregalT('ui.comparisonCompleted'),(d.results || []).length+' models','ok');
  } catch(e) { sys(gregalT('ui.compara.error') + e); activityItem('error',gregalT('ui.comparisonFailed'),String(e),'bad'); }
  finally { setSending(false); refresh(); input.focus(); }
}
let pendingImgs = []; // data URLs (màxim 3, 8MB/cadascuna)
function hasUnsentExtras() {
  if (cua.length || pendingImgs.length) return true;
  for (const [id, view] of sessionViews) {
    if (id !== currentSession() && (view.queue?.length || view.images?.length)) return true;
  }
  return false;
}
// Queued requests and file data never enter persistent browser storage.
window.addEventListener('beforeunload', e => {
  if (hasUnsentExtras()) { e.preventDefault(); e.returnValue = true; }
});
function renderImgs() {
  paintSendControls();
  let chip = $('imgChip');
  if (!pendingImgs.length) { if (chip) chip.remove(); return; }
  if (!chip) {
    chip = document.createElement('div'); chip.id = 'imgChip';
    chip.style.cssText = 'display:flex;gap:6px;padding:0 2px 8px;flex-wrap:wrap;align-items:flex-start';
    // A sobre del camp, com ChatGPT i Claude: la imatge és el que adjuntes,
    // no una nota al peu de la barra d'eines.
    $('in').before(chip);
  }
  chip.innerHTML = '';
  pendingImgs.forEach((u, i) => {
    const t = document.createElement('div');
    t.style.cssText = 'position:relative';
    if (typeof u === 'string') {
      const im = document.createElement('img');
      im.src = u; im.style.cssText = 'max-height:56px;border-radius:var(--r-sm);border:1px solid var(--line)';
      t.appendChild(im);
    } else {
      const info = document.createElement('span');
      info.className = 'img-preparing' + (u.failed ? ' failed' : '');
      info.setAttribute('role',u.failed ? 'alert' : 'status');
      info.textContent = gregalT(u.failed ? 'ui.img.failed' : 'ui.img.loading').replace('{n}', u.name);
      t.appendChild(info);
    }
    const x = document.createElement('button');
    x.textContent = '×'; x.className = 'icon-btn'; x.setAttribute('aria-label', gregalT('ui.imageRemove')); x.title = gregalT('ui.imageRemove');
    x.style.cssText = 'position:absolute;top:-8px;right:-8px';
    x.onclick = () => {
      pendingImgs.splice(i, 1);
      if (typeof u !== 'string') u.cancel();
      renderImgs();
    };
    t.appendChild(x); chip.appendChild(t);
  });
}
// El clip obre un menú (app/attach.js): imatges, carpeta com a context,
// o canviar de projecte. Si el mòdul no ha carregat, cau al selector d'imatges.
$('attach').onclick = () => { if (!window.gregalPanels || !window.gregalPanels.attach) $('imgPick').click(); };
$('imgPick').onchange = () => {
  const images = pendingImgs, session = currentSession();
  for (const f of $('imgPick').files) {
    if (images.length >= 3) { sys(gregalT('ui.img.max')); break; }
    if (f.size > 8 * 1024 * 1024) { sys(gregalT('ui.img.gran').replace('{n}', f.name)); continue; }
    // Reserve a slot synchronously. Reads and HEIC conversion can finish in
    // any order, even after switching tabs or removing an attachment.
    const reader = new FileReader(), controller = new AbortController();
    const slot = { name:f.name, cancel:() => { reader.abort(); controller.abort(); } };
    images.push(slot);
    const settle = image => {
      const i = images.indexOf(slot);
      if (i < 0) return;
      if (typeof image === 'string' && image) images[i] = image;
      else slot.failed = true;
      if (images === pendingImgs) renderImgs();
    };
    reader.onerror = () => settle(null);
    reader.onload = async () => {
      if (!images.includes(slot)) return;
      let image = reader.result;
      if (/hei[cf]/i.test(f.type) || /\.hei[cf]$/i.test(f.name)) {
        try {
          const res = await api('/api/image/normalize', { method:'POST', headers:{'X-Gregal-Session':session},
            signal:controller.signal, body:JSON.stringify({ image }) });
          if (!res.ok) throw new Error('normalize');
          image = (await res.json()).image;
        } catch { settle(null); return; }
      }
      settle(image);
    };
    reader.readAsDataURL(f);
  }
  renderImgs();
  $('imgPick').value = '';
};
// Les imatges del missatge, a sobre del text (app/msg-imgs.js): són el que
// has adjuntat, i el text n'és el comentari.
function imgsHTML(list) {
  return window.gregalMsgImgs ? window.gregalMsgImgs.html(list) : '';
}
function showGateBtns(){
  if ($('gateBtn')) return;
  const mk = (id, label, approve) => {
    const b = document.createElement('button');
    b.id = id; b.textContent = label;
    b.onclick = async () => {
      const r = await api('/api/verify-approve', {method:'POST', body:JSON.stringify({approve})});
      const j = await r.json();
      sys(gregalT('ui.revisio.prefix') + (j.note || gregalT('ui.revisio.lliure')));
      activityItem('revisió', gregalT(approve ? 'review.approvedAct' : 'review.liftedAct'), j.note || '', approve ? 'ok' : 'warn');
      $('gateBtn')?.remove(); $('gateBtn2')?.remove();
    };
    document.querySelector('.composer-row').appendChild(b);
  };
  mk('gateBtn', gregalT('review.approveContinue'), true);
  mk('gateBtn2', gregalT('review.liftWithout'), false);
}
async function doAgent(task, resumed) {
  if (sending && !resumed) return;
  const runSession = window.gregalSession || 'default';
  const queued = typeof task === 'object' && task;
  const queue = cua;
  const persistent = queued ? queued.persistent : window.gregalPersistentChat?.active?.('code:' + runSession);
  const visualToken = {};
  const text = (task === undefined ? input.value : queued ? queued.text : task).trim(); if (!text) return;
  if (!resumed) window.gregalPreview?.begin(runSession);
  const fromComposer = task === undefined && !resumed;
  const imgs = queued ? queued.images : fromComposer && (agentMode || goalMode) ? pendingImgs.slice(0, 3) : [];
  if (fromComposer) { pendingImgs = []; renderImgs(); }
  let legacySummary = null, legacySummaryActive = false, legacySummaryDone = false, legacySummaryOutcome = 'interrupted';
  activeTurnSummaryCancel.set(runSession, () => { legacySummaryOutcome = 'cancelled'; });
  runVisualTokens.set(runSession, visualToken);
  runningAgentSessions.add(runSession);
  setSending(true);
  if (task === undefined) { input.value=''; input.dispatchEvent(new Event('input')); input.style.height='auto'; }
  if (!resumed) add('u','', imgsHTML(imgs) + md(text));
  const turnStart = Date.now();
  const clock = resumed?.restored?.clock || window.gregalRuns?.createRunClock?.(resumed?.active);
  let workGroup = resumed?.restored?.workGroup || beginWorkGroup();
  const closeWorkGroup = failed => {
    if (runSession === (window.gregalSession || 'default') && chatVisible()) setActivity(null);
    const elapsed = clock?.summary();
    if (turnGroup === workGroup) {
      endWorkGroup({ ...(elapsed || { ms: resumed ? 0 : Date.now() - turnStart }), tools, failed });
    } else if (elapsed && workGroup?.dataset.wg) {
      // The reply can precede the terminal record. Refresh just this receipt.
      const prior = JSON.parse(workGroup.dataset.wg);
      if (!prior.running && (prior.ms !== elapsed.ms || prior.waitMs !== elapsed.waitMs || (failed && !prior.failed))) {
        paintWorkGroup(workGroup, { ...prior, ...elapsed, failed: prior.failed || failed });
      }
    }
  };
  setActivity('model', gregalT('act.now.model'));
  if (!resumed) {
    activityItem('agent', gregalT(goalMode ? 'act.objectiu.fent' : 'act.tasca.fent'), text.slice(0,70),'warn'); refresh();
  }
  let lastAssistantText='';
  // Text en directe (H0): els tokens d'un pas van a una bombolla viva; quan
  // arriba el text final del pas (assistant/done) es pinta a la mateixa
  // bombolla en comptes d'afegir-ne una altra. Cada crida d'eina tanca la
  // bombolla: el pas següent n'obre una de nova.
  let live=null, acc='', steps=0, tools=0, approvals=0, offeredAuto=false, livePaintTimer=null, lastLivePaint=0;
  // Crides d'eina esperant el seu resultat, en ordre d'arribada.
  const pendents=[]; let lastDoneCard=null;
  function takeTool(id) {
    const index = id ? pendents.findIndex(card => card?.dataset?.callId === id) : -1;
    return index < 0 ? pendents.shift() : pendents.splice(index,1)[0];
  }
  const deferredEvents = [];
  let runFinished = false, replayingEvents = false, completed = false, pendingSummary;
  const finishSummary = render => {
    if (runSession !== currentSession() || window.gregalPanels?.sessions.isLoading?.(runSession)) pendingSummary = render;
    else render();
  };
  // El text en viu s'escriu a ritme (stream-reveal.js), no a les tandes en què
  // arriba; paintLiveNow ho mostra tot de cop quan la bombolla es tanca.
  const liveReveal={};
  const paintLiveNow=()=>{if(livePaintTimer){clearTimeout(livePaintTimer);livePaintTimer=null;}if(live){liveReveal.shown=acc.length;mdLive(live.querySelector('.body'),acc);lastLivePaint=Date.now();}};
  const liveTick=()=>{livePaintTimer=null;if(!live)return;const vis=window.gregalReveal?window.gregalReveal(liveReveal,acc):acc;mdLive(live.querySelector('.body'),vis);lastLivePaint=Date.now();if(liveReveal.more)livePaintTimer=setTimeout(liveTick,33);};
  const paintLive=()=>{if(!live){live=add('a','','');liveReveal.shown=0;liveReveal.at=0;}if(livePaintTimer)return;livePaintTimer=setTimeout(liveTick,Math.max(0,33-(Date.now()-lastLivePaint)));};
  // settleLiveEl tanca la bombolla en viu i la torna, perque mdBo hi
  // pugui escriure el markdown bo a sobre.
  const settleLiveEl=(html)=>{ if(livePaintTimer){clearTimeout(livePaintTimer);livePaintTimer=null;}if(!live) return null; const el=live; el.querySelector('.body').innerHTML=html; live=null; acc=''; return el; };
  const stepLine=()=> gregalT('ui.step').replace('{n}', steps) + (tools ? ' · ' + (tools === 1 ? gregalT('ui.toolsCountOne') : gregalT('ui.toolsCount').replace('{n}', tools)) : '');
  try {
    const onRunEvent = async(ev,d)=>{
      if (runVisualTokens.get(runSession) !== visualToken && !(runFinished && !runVisualTokens.has(runSession))) return;
      if (!replayingEvents && stoppedVisualSessions.has(runSession) && ev !== 'done' && ev !== 'error') return;
      if (!replayingEvents && (ev === 'done' || ev === 'error')) completed = ev === 'done';
      if (ev === 'tool_result' && !replayingEvents) {
        if (d.name === 'preview' && window.gregalPreview) { try { window.gregalPreview.request(JSON.parse(d.output), true, runSession); } catch (e) {} }
        const previewMatch = String(d.output || '').match(/https?:\/\/(?:localhost|127\.0\.0\.1|\[::1\]):\d+(?:\/[^\s<>"']*)?/);
        if (previewMatch) window.gregalPreview?.offer(previewMatch[0], runSession);
      }
      const interactive = ev === 'approve_request' || ev === 'question_request';
      if (/^(approve|question)_(resolved|timeout)$/.test(ev)) {
        settleRunPrompts(runSession, ev, d);
        if (ev.endsWith('_resolved')) return;
      }
      if (runSession !== currentSession() || window.gregalPanels?.sessions.isLoading?.(runSession) || (interactive && !chatVisible())) {
        if (ev !== 'approve_request' && ev !== 'question_request') {
          const last = deferredEvents[deferredEvents.length - 1];
          if (ev === 'token' && last?.[0] === 'token') last[1].text += d.text;
          else if (ev === 'progress' && last?.[0] === 'progress') last[1] = d;
          else deferredEvents.push([ev, Object.assign({}, d)]);
        }
        if (ev === 'approve_request' || ev === 'question_request') {
          pendingInteractions.set(runSession, {event: ev, value: d});
          paintPendingTitle();
          window.gregalPanels?.sessions.render();
          notify(notifyTitle(runSession, gregalT('notify.needsAnswer')), (notifyTitle(runSession, '') ? gregalT('notify.needsAnswer') + ' · ' : '') + (d.query || d.name || ''), 'session:' + runSession);
        }
        if (ev === 'done') notifyDone(runSession, d.reply, gregalT('act.tasca.fet'));
        if (ev === 'error') notify(notifyTitle(runSession, 'Gregal') + ' · error', d.message || gregalT('notify.taskInterrupted'), 'session:' + runSession);
        return;
      }
      if (interactive && currentView !== 'agent' && !main.getClientRects().length) setView('agent');
      if (ev === 'done' || ev === 'error') {
        stopRunVisuals(runSession);
        pendents.splice(0).forEach(stopToolAnimation);
        closeWorkGroup(ev === 'error');
      }
      if (turnPhase === 'reconnecting' && ev !== 'status') turnPhase = 'working';
      if(ev==='status' && d.message){
        if (d.reconnecting) turnPhase = 'reconnecting';
        turnNote = d.reconnecting ? '' : d.message; pintaTurnBar();
      }
      // El torn ha llegit un missatge escrit mentre treballava.
      else if(ev==='steer'){ steerDelivered(d.text); setActivity('model', gregalT('steer.applying')); }
      // Una crida al model tallada per «interromp»: el text a mig escriure ja no val.
      else if(ev==='steer_restart'){ if(livePaintTimer){clearTimeout(livePaintTimer);livePaintTimer=null;} if(live){live.remove();live=null;} acc=''; setActivity('model', gregalT('steer.applying')); }
      // No han arribat a entrar (el torn ha acabat abans): es tornen a la cua.
      else if(ev==='steer_unread'){ (d.texts||[]).forEach(t => { steerUndelivered(t); encua(t); }); }
      else if(ev==='token'){turnPhase='working';acc+=d.text; if(turnNote){turnNote=''; pintaTurnBar();} if(!turnActivity||turnActivity.key!=='writing') setActivity('writing', gregalT('act.now.writing')); paintLive();}
      else if(ev==='assistant' && d.text.trim()){turnPhase='working';turnNote=''; lastAssistantText=d.text.trim(); const bombolla=settleLiveEl(md(d.text)) || add('a','',md(d.text)); mdBo(d.text,bombolla);}
      else if(ev==='backlog_item')backlogChatCard(d);
      else if(ev==='doc_changed'){ if(!replayingEvents) window.gregalDocs?.changed(d); }
      else if(ev==='tool_call' && (d.name === 'todowrite' || d.name === 'todoread')){
        // La llista de tasques no és cap eina que hagis de veure: només
        // actualitza la checklist. Abans en quedava una fila «todowrite» al
        // bloc de feina i l'estat deia «Actualitza el pla». Un lloc buit a la
        // cua perquè el resultat sàpiga que és seu.
        paintThinkTail(''); paintLiveNow(); if(live){ live.classList.add('working'); intoWorkGroup(live); } live=null; acc='';
        pendents.push(null);
      }
      else if(ev==='tool_call'){
        paintThinkTail('');
        turnPhase='working'; turnNote=d.name || ''; pintaTurnBar(); paintLiveNow(); if(live){ live.classList.add('working'); intoWorkGroup(live); } live=null; acc=''; steps++; tools++; // el text de treball d'aquest pas ja és a la seva bombolla
        paintWorkGroup(turnGroup === workGroup ? workGroup : null, { running: true, tools });
        { const sm = window.gregalToolSummary ? window.gregalToolSummary.summarize(d.name, d.args, document.documentElement.lang) : { label: d.name, target: '' };
          setActivity('tool:' + pendents.length, (sm.label + ' ' + (sm.target || '')).trim().slice(0, 90)); }
        activityItem('eina',d.name,stepLine() + ' · ' + d.args.slice(0,110),'warn');
        // Una sola targeta per crida, que evoluciona quan arriba el
        // resultat. Abans n'hi havia dues (la crida i el «Fet ·») i la
        // primera duia «pas 1 · 1 eines», que es repetia sol i no deia res
        // que no digués ja la pestanya d'Activitat.
        const card = toolCard(d.name,d.args);
        if (card && d.id) card.dataset.callId = d.id;
        pendents.push(card);
      } else if(ev==='visual_checkpoint'){
        window.gregalVisual?.(workGroup, d);
      } else if(ev==='tool_result'){
        turnPhase='working'; turnNote=''; pintaTurnBar();
        const failed = d.exit_code != null ? Number(d.exit_code) !== 0 : /^ERROR:/.test(d.output || '');
        activityItem('eina',d.name,gregalT(failed ? 'run.summary.failed' : 'act.toolDone') + stepLine(),failed ? 'bad' : 'ok');
        const card = takeTool(d.id);
        if (d.name === 'todowrite' || d.name === 'todoread') { card?.closest?.('.msg')?.remove(); todoCard(d.output); }
        else {
          lastDoneCard = card;
          toolCardDone(card, d.name, d.output, d.image, d.exit_code);
          window.gregalVisual?.(workGroup, d);
        }
        if (!pendents.length) setActivity('model', gregalT('act.now.model'));
      } else if(ev==='bet'){
        // Aposta de confiança resolta: xip a la fila de l'eina (app/caps.js).
        window.gregalCaps?.betChip(lastDoneCard, d);
      } else if(ev==='progress'){
        // Senyal de vida del servidor: fase actual i, per al model, si ja
        // n'arriben dades (raonament, text o una crida d'eina en construcció).
        const since = Date.parse(d.since || '') || Date.now();
        const same = k => turnActivity && turnActivity.key === k ? 0 : since;
        if (d.phase === 'model') {
          const p = window.gregalModelProgress.modelProgress(d, gregalT);
          setActivity(p.key, p.text, same(p.key));
          paintThinkTail(p.tail);
        } else if (d.phase === 'tools') {
          paintThinkTail('');
          // tool_call ja ha posat una descripció millor («Write notes/a.md»).
          if (!(turnActivity && String(turnActivity.key).startsWith('tool:'))) setActivity('tools', gregalT('act.now.tools').replace('{tools}', (d.tools || '').split(',').join(', ')), since);
        }
        else if (d.phase === 'review') setActivity('review', gregalT('act.now.review'), since);
        else if (d.phase === 'compact') setActivity('compact', gregalT('act.now.compact'), since);
        if (turnActivity) turnActivity.progress = true;
        pintaTurnBar();
      } else if(ev==='thinking' && d.text.trim()){
        // El text de treball que acompanya una crida ja s'ha vist créixer a la
        // bombolla viva: no es repeteix plegat; la bombolla queda apagada per
        // dir que no és la resposta final. Només si no s'ha vist, targeta.
        // paintLiveNow: el pintat diferit (120ms) no s'executa un cop tancada
        // la bombolla, i en perdia la cua.
        if(live && acc.trim()===d.text.trim()){ paintLiveNow(); live.classList.add('working'); intoWorkGroup(live); live=null; acc=''; }
        else add('t','', '<details class="tool thinking"><summary><span class="tspin" aria-hidden="true"></span><b>'+escapeHTML(gregalT('ui.thinking'))+'</b></summary><div class="out">'+md(d.text.slice(0,2000))+'</div></details>');
      } else if(ev==='speed'){
        speedAdd(d); pintaTurnBar();
      } else if(ev==='budget'){
        sys(gregalT('ui.pressupost') + d.message);
        if(window.gregalPanels) window.gregalPanels.hud.set(d.total||'');
        activityItem('cost',d.total,gregalT('act.limit')+d.limit,'warn');
      } else if(ev==='gated'){
        sys(gregalT('ui.revisio.bloqueja').replace('{n}', d.message));
        activityItem('revisió',gregalT('act.calrevisar'),gregalT('act.calrevisar.sub'),'bad');
        notify(gregalT('notify.needsReview'), d.message || gregalT('notify.reviewerBlocked'), 'session:' + runSession);
        showGateBtns();
      } else if(ev==='escalate'){
        sys(gregalT('ui.escalat') + d.message);
        activityItem('model',d.from+' → '+d.to,gregalT('act.autoEscalated'),'warn'); refresh();
      } else if(ev==='approve_timeout'){
        sys(gregalT('ui.permis.timeout').replace('{n}', d.name || gregalT('actk.tool')));
        activityItem('permís',d.name,gregalT('act.timeoutDenied'),'bad');
        notify(gregalT('notify.permDenied'), d.name + gregalT('notify.noAnswerInTime'), 'session:' + runSession);
      } else if(ev==='review'){
        // Decisió del revisor automàtic (mode auto-review): fila compacta a
        // la feina i entrada d'activitat. Un «ask» es pinta a la targeta de
        // permís que arriba just després (askApprove).
        REVIEWS[d.id] = d;
        const rkey = d.decision === 'allow' ? 'review.allowed' : d.decision === 'deny' ? 'review.denied' : 'review.asked';
        activityItem('revisor', d.name || '', gregalT(rkey) + ': ' + (d.reason || ''), d.decision === 'allow' ? 'ok' : d.decision === 'deny' ? 'bad' : 'warn');
        if (d.decision === 'allow') {
          const row = add('t', '', '<div class="review-row review-allow"><b>' + escapeHTML(gregalT(rkey)) + ':</b> ' + escapeHTML(d.reason || '') + '</div>');
          if (row) intoWorkGroup(row);
        }
      } else if(ev==='blocked'){
        // La crida bloquejada (denegada, caducada o prohibida) tanca la seva
        // targeta: sense això quedava a la cua de pendents, cada resultat
        // posterior tancava la targeta d'abans i l'última girava per sempre.
        activityItem('eina',gregalT('act.bloquejada'),d.reason,'bad');
        toolCardDone(takeTool(d.id), d.name || gregalT('actk.tool'), gregalT('ui.toolBlocked')+(d.reason||''));
        notify(gregalT('notify.toolBlocked'), d.reason || d.name, 'session:' + runSession);
      } else if(ev==='approve_request'){
        turnPhase='waiting'; turnNote=d.name || ''; pintaTurnBar(); updateInspector(state);
        // La targeta de permís tanca la bombolla viva: si no, els tokens
        // del pas següent i la resposta final hi anaven a parar, per sobre
        // de les targetes, i a baix només quedava «Ha trigat…».
        turnNote=''; paintLiveNow(); if(live){ live.classList.add('working'); intoWorkGroup(live); } live=null; acc='';
        if (turnGroup) turnGroup.open = true;
        activityItem('permís',d.name,gregalT('act.awaitingApproval'),'warn');
        setActivity('approval', gregalT('act.now.approval'));
        notify(gregalT('notify.confirmTool'), d.name, 'session:' + runSession);
        approvals++;
        const autoAllowed = d.auto_approve_allowed === true;
        const offerAuto = autoAllowed && !d.forced && !offeredAuto && permMode !== 'full' && (text.length >= 300 || approvals >= 3);
        if (offerAuto) offeredAuto = true;
        const tool = pendents.find(card => d.call_id && card?.dataset?.callId === d.call_id);
        if (tool) { tool.classList.add('awaiting-permission'); stepChips(tool); }
        const ok = await askApprove(d, offerAuto);
        if (tool) { tool.classList.remove('awaiting-permission'); stepChips(tool); }
        if (runSession !== currentSession() || runVisualTokens.get(runSession) !== visualToken || turnPhase !== 'waiting' || stoppedVisualSessions.has(runSession)) return;
        setActivity(ok ? 'tool:approved' : 'model', ok ? gregalT('act.now.tools').replace('{tools}', d.name || '') : gregalT('act.now.model'));
        turnPhase='working'; turnNote=''; pintaTurnBar(); updateInspector(state);
      } else if(ev==='question_request'){
        turnPhase='waiting'; turnNote=(d.query || '').slice(0, 90); pintaTurnBar(); updateInspector(state);
        paintLiveNow(); if(live){ live.classList.add('working'); intoWorkGroup(live); } live=null; acc=''; // com al permís
        if (turnGroup) turnGroup.open = true;
        activityItem('pregunta',(d.query || '').slice(0, 60),gregalT('act.awaitingChoice'),'warn');
        setActivity('answer', gregalT('act.now.answer'));
        notify(gregalT('notify.question'), d.query || '', 'session:' + runSession);
        await askQuestion(d);
        if (runSession !== currentSession() || runVisualTokens.get(runSession) !== visualToken || turnPhase !== 'waiting' || stoppedVisualSessions.has(runSession)) return;
        setActivity('model', gregalT('act.now.model'));
        turnPhase='working'; turnNote=''; pintaTurnBar(); updateInspector(state);
      } else if(ev==='steps_exhausted'){
        // Una feina tallada a mig fer no pot semblar una feina acabada.
        const en = document.documentElement.lang === 'en';
        const stopped = d.reason === 'repeated'
          ? (en ? 'Repeated actions' : 'Accions repetides')
          : (en ? 'Turn incomplete' : 'Torn inacabat');
        const detail = d.reason === 'steps' && d.max ? gregalT('ui.passos').replace('{n}', d.max)
          : stopped + (d.steps ? ' · ' + d.steps + '/' + d.max + (en ? ' steps' : ' passos') : '');
        sys(detail);
        activityItem('agent',stopped,detail,'warn');
      } else if(ev==='autonomous_checkpoint'){
        const checks = Array.isArray(d.checks) ? d.checks : [];
        const failed = checks.some(c => c && Number.isFinite(c.code) && c.code !== 0);
        const unknown = checks.some(c => !c || !Number.isFinite(c.code));
        const detail = checks.length
          ? checks.map(c => (!c || !Number.isFinite(c.code) ? '? ' : c.code === 0 ? '✓ ' : '✗ ') + String(c && c.command || '') + (!c || !Number.isFinite(c.code) ? ' (' + gregalT('run.summary.unknown') + ')' : '')).join(' · ')
          : gregalT('act.noChecks');
        const review = d.review ? ' · ' + d.review : '';
        activityItem('autònom', 'Checkpoint #' + (d.number || '?'), detail + review, failed ? 'bad' : unknown ? 'warn' : 'ok');
        // Un checkpoint sense comprovacions ni revisió no diu res a la
        // persona: abans sortia «checkpoint #1» sol i semblava que s'aturava.
        const rv = String(d.review || '').trim();
        if (checks.length || rv) {
          const verdictTxt = /^(APROVAT|APPROVED)/i.test(rv) ? gregalT('ckpt.approved') : /REVISAR|REVISION/i.test(rv) ? gregalT('ckpt.revise') : rv;
          const bits = checks.map(c => (!c || !Number.isFinite(c.code) ? '? ' : c.code === 0 ? '✓ ' : '✗ ') + String(c && c.command || ''));
          if (verdictTxt) bits.push(verdictTxt);
          add('t', '', '<div class="tool checkpoint' + (failed ? ' failed' : '') + '"><b>' + escapeHTML(gregalT('ckpt.title').replace('{n}', d.number || '?')) + '</b> <span class="targs">' + escapeHTML(bits.join(' · ')) + '</span></div>');
        }
        setActivity('model', gregalT('act.now.model'));
      } else if(ev==='tool_text'){
        // El model ha escrit la crida al text. No s'executa, i cal dir-ho:
        // sense avís, el torn sembla que s'ha acabat bé i no ha fet res.
        sys(d.message);
        activityItem('eina',gregalT('act.einaText'),'',' bad'.trim());
      } else if(ev==='compact'){
        // Compactar és perdre detall: si passa en silenci, després no
        // s'entén per què l'agent ha oblidat una cosa dita fa estona.
        sys(gregalT('ev.compact')+' ('+d.abans+' → '+d.despres+')');
        activityItem('context',gregalT('ev.compact.act'),d.abans+' → '+d.despres,'warn');
      } else if(ev==='question_timeout'){
        sys(gregalT('ui.pregunta.timeout'));
        activityItem('pregunta',gregalT('act.temps'),gregalT('act.temps.sub'),'warn');
      } else if(ev==='verify_start')activityItem('revisor',gregalT('act.revisant.canvis'),'', 'warn');
 else if(ev==='fallback'){activityItem('model',gregalT('act.primari'),'via '+d.model,'warn');add('t','','<div class="tool">↪ '+escapeHTML(gregalT('ui.primaryFailed'))+escapeHTML(d.model)+'</div>');}
 else if(ev==='verify')verdict(d);
 else if(ev==='done'){
   turnPhase='completed'; turnCompletedUntil=Date.now()+3500; turnNote=''; pintaTurnBar(); updateInspector(state);
   if(d.reply.trim() && d.reply.trim()!==lastAssistantText){ const bombolla=settleLiveEl(md(d.reply)) || add('a','',md(d.reply)); mdBo(d.reply,bombolla); }
   else if(live){ live=null; acc=''; }
   activityItem('agent', gregalT(goalMode ? 'act.objectiu.fet' : 'act.tasca.fet'), stepLine(),'ok');
   if (legacySummaryActive) { legacySummary?.render?.({status:'completed'}); legacySummaryDone = true; legacySummaryOutcome = 'completed'; }
   if (tools) document.dispatchEvent(new CustomEvent('gregal:project-edited'));
   if(window.gregalPanels){if(currentView==='canvis')window.gregalPanels.changes.load();window.gregalPanels.sessions.render(); if(window.gregalPanels.office) window.gregalPanels.office.refresh();}
   if (goalMode) notify(notifyTitle(runSession, 'Gregal'), gregalT('goal.proposed'), 'session:' + runSession); else notifyDone(runSession, d.reply, gregalT('act.tasca.fet'));
 }
      else if(ev==='error'){turnPhase='idle';turnNote='';pintaTurnBar();updateInspector(state);if(legacySummaryActive){legacySummary?.render?.({status:'interrupted'});legacySummaryDone=true;}errSys(d.message);activityItem('error',gregalT('act.interromput'),d.message,'bad');notify(notifyTitle(runSession,'Gregal')+' · error',d.message||gregalT('act.interromput'),'session:'+runSession);}
    };
    onRunEvent.finishSummary = finishSummary;
    onRunEvent.summaryEvents = resumed?.restored?.summaryEvents;
    onRunEvent.clock = clock;
    onRunEvent.flushPending = () => {
      const events = deferredEvents.splice(0);
      replayingEvents = true;
      try { events.forEach(([event, data]) => onRunEvent(event, data)); }
      finally { replayingEvents = false; }
      if (pendingSummary && runSession === currentSession()) {
        const render = pendingSummary; pendingSummary = null; render();
      }
      if (runFinished) {
        closeWorkGroup(false);
        if (runEventHandlers.get(runSession) === onRunEvent) runEventHandlers.delete(runSession);
      }
    };
    onRunEvent.hasPending = () => deferredEvents.length > 0;
    onRunEvent.restoreTranscript = snapshot => {
      if (livePaintTimer) { clearTimeout(livePaintTimer); livePaintTimer = null; }
      live = snapshot?.liveElement || null; acc = snapshot?.liveText || '';
      pendents.splice(0, pendents.length, ...((snapshot && snapshot.pendingCards) || []));
      lastAssistantText = snapshot && snapshot.lastAssistantText || '';
      steps = Number(snapshot && snapshot.steps) || 0;
      tools = Number(snapshot && snapshot.tools) || 0;
      if (snapshot && snapshot.workGroup) workGroup = snapshot.workGroup;
    };
    runEventHandlers.set(runSession, onRunEvent);
    if (resumed) {
      onRunEvent.restoreTranscript(resumed.restored);
      if (resumed.active.progress) onRunEvent('progress', resumed.active.progress);
      (resumed.pending || []).forEach(({event,value}) => onRunEvent(event,value));
    }
    if (resumed) await window.gregalRuns.attach(resumed.active.id, resumed.after, onRunEvent, runSession);
    else await stream('/api/agent',{task:text,images:imgs,...(persistent?{persistent:true}:{})},onRunEvent,(ev,d)=>{
      if (!legacySummary) legacySummary = window.gregalRuns?.createSummary?.(runSession);
      legacySummaryActive = true;
      legacySummary?.record?.(ev,d);
      if(ev==='status'&&/cancel·lat|cancelled/i.test(String(d?.message||'')))legacySummaryOutcome='cancelled';
    });
  } catch(e) {
    if (runSession !== (window.gregalSession || 'default')) {
      notify('Gregal · error', e && e.message || String(e));
      return;
    }
    const msg = (e && e.message) ? e.message : String(e);
    errSys(msg);
    if (legacySummaryActive) { legacySummary?.render?.({status:'interrupted'}); legacySummaryDone = true; }
    activityItem('error',gregalT('act.connexio'),msg,'bad');
    notify(gregalT('notify.connectionFailed'), msg);
    closeWorkGroup(true);
    if (msg.includes('gated')) showGateBtns();
  }
  finally {
    if (legacySummaryActive && !legacySummaryDone) finishSummary(() => legacySummary?.render?.({status:legacySummaryOutcome}));
    activeTurnSummaryCancel.delete(runSession);
    const ownsVisuals = runVisualTokens.get(runSession) === visualToken;
    if (ownsVisuals) {
      for (const decision of decisions) if (decision.session === runSession) decision.resolve('expired');
      stopRunVisuals(runSession);
    }
    if (!deferredEvents.length) pendents.splice(0).forEach(stopToolAnimation);
    paintLiveNow();
    closeWorkGroup(false);
    if (ownsVisuals) {
      runVisualTokens.delete(runSession);
      runningAgentSessions.delete(runSession);
      runFinished = true;
      if (!completed && queue.length) queue.paused = true;
      if (!deferredEvents.length && !pendingSummary) runEventHandlers.delete(runSession);
      pendingInteractions.delete(runSession);
      paintPendingTitle();
    }
    if (ownsVisuals && runSession === (window.gregalSession || 'default')) {
      setSending(false); refresh();
      if (document.activeElement === document.body) input.focus();
    }
    window.gregalPanels?.sessions.render();
  }
}
// --- pla ---
async function doPlan(cont, queued) {
  if (sending) return;
  // Un Enter amb el camp buit a la portada no se n'ha d'anar per dir-te que escriguis.
  const text = cont ? '' : queued ? queued.text : input.value.trim(); if (!cont && !text) { if (hero.hidden) sys(gregalT('ui.pla.buit')); input.focus(); return; }
  const session = currentSession(), finish = beginSimpleTurn();
  let completed = false;
  if (!cont && !queued) { input.value=''; input.dispatchEvent(new Event('input')); input.style.height='auto'; }
  if (!cont) add('u','',md(text));
  // «Explorant (sense actuar)» es desplega: a dins, cada lectura que fa
  // (/api/plan/progress, consultat cada segon mentre /api/plan espera), i a
  // la línia plegada el temps, quants passos porta i l'últim.
  const box=add('a','', '<details class="explore"><summary><img class="ex-logo" src="/app/brand/gregal-working.webp" alt="" aria-hidden="true" width="28" height="28"><span class="spin">' + escapeHTML(gregalT('ui.exploring')) + '</span>'
    + '<span class="ex-last"></span><span class="ex-chev" aria-hidden="true">›</span></summary><ol class="ex-steps"><li class="ex-empty">' + escapeHTML(gregalT('ui.exploreWaiting')) + '</li></ol></details>');
  const exStep = st => {
    const k = 'ui.exploreStep.' + st.tool, label = gregalT(k);
    return (label && label !== k ? label : st.tool) + (st.target ? ' ' + st.target : '');
  };
  let exSeen = 0, exBusy = false;
  const exPoll = async () => {
    if (exBusy) return; exBusy = true;
    try {
      const pr = await api('/api/plan/progress', { headers: { 'X-Gregal-Session': session } }); if (!pr.ok) return;
      const steps = ((await pr.json()).steps) || [];
      const ol = box.querySelector('.ex-steps'); if (!ol || steps.length === exSeen) return;
      if (!exSeen) ol.innerHTML = '';
      steps.slice(exSeen).forEach(st => {
        const li = document.createElement('li');
        li.innerHTML = '<span class="ex-t">' + durada(st.ms || 0) + '</span><span class="ex-what"></span>';
        li.querySelector('.ex-what').textContent = exStep(st);
        ol.appendChild(li);
      });
      exSeen = steps.length;
      const last = box.querySelector('.ex-last');
      if (last) last.textContent = gregalT('ui.exploreSteps').replace('{n}', exSeen) + ' · ' + exStep(steps[steps.length - 1]);
    } catch (e) {} finally { exBusy = false; }
  };
  // Explorar pot trigar un minut: el temps diu que no està penjat.
  const planT0 = Date.now(), planTick = setInterval(() => { const sp = box.querySelector('.spin'); if (sp) { sp.textContent = gregalT('ui.exploring') + ' · ' + durada(Date.now() - planT0); exPoll(); } else clearInterval(planTick); }, 1000);
  activityItem('pla',gregalT('ui.planStarted'),text.slice(0,70),'warn'); refresh();
  try {
    const r = await api('/api/plan',{method:'POST',body:JSON.stringify(cont ? {continue:true} : {task:text})});
    if (!r.ok) { box.querySelector('.body').textContent=gregalT('ui.planError')+await r.text(); activityItem('pla',gregalT('ui.planFailed'),String(r.status),'bad'); return; }
    const d = await r.json();
    completed = !d.partial;
    planCard(d.plan, d.critic, d.partial ? d : null, d.task || (cont ? '' : text), box);
    activityItem('pla',gregalT(d.partial ? 'ui.planPartialAct' : 'ui.planProposed'),'',d.partial ? 'warn' : 'ok');
  } catch(e) { box.querySelector('.body').textContent=gregalT('ui.planError')+e; activityItem('error',gregalT('act.connexio'),String(e),'bad'); }
  finally { clearInterval(planTick); finish(completed); }
}
// planParts separa el cos del pla de la verificació final («VERIFICATION:» o
// «VERIFICACIÓ:», amb o sense negreta) i treu la línia «PLA:»/«PLAN:» sola.
function planParts(plan) {
  const lines = String(plan || '').split(/\r?\n/);
  const steps = [];
  let verify = null;
  for (const l of lines) {
    if (verify !== null) { verify.push(l); continue; }
    const m = l.match(/^\s*[#>*_\s]*(VERIFICATION|VERIFICACI[OÓ])[*_\s]*:[*_\s]*(.*)$/i);
    if (m) { verify = [m[2]]; continue; }
    if (/^\s*[#*_\s]*(PLA|PLAN|PASSOS|STEPS)[*_\s]*:?[*_\s]*$/i.test(l)) { steps.push(''); continue; }
    steps.push(l);
  }
  return { steps: steps.join('\n').trim(), verify: verify ? verify.join('\n').trim() : '' };
}
function planCard(plan, critic, partial, task, target) {
  // Parcial: el pressupost de passos (o el model) s'ha acabat abans del pla.
  // Es diu clarament i es pot continuar amb la conversa intacta.
  const partialNote = partial
    ? '<div class="goal-partial">⚠ ' + escapeHTML(partial.partial_reason === 'steps'
        ? gregalT('ui.planPartialSteps').replace('{n}', partial.max_steps || '')
        : gregalT('ui.planPartialError') + (partial.partial_reason || '')) + '</div>'
    : '';
  // La línia «VERIFICATION:» (i el que la segueix) va a un bloc a part al
  // peu, i el «PLA:» solt que alguns models posen davant dels passos es treu:
  // la capçalera ja diu que és un pla.
  const parts = planParts(plan);
  const html = '<div class="goal plan-card"><div class="goal-head plan-head">'
    + '<span class="plan-badge"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M9 6h11M9 12h11M9 18h11"/><path d="M4 6h.01M4 12h.01M4 18h.01"/></svg>'
    + escapeHTML(gregalT('ui.planLabel')) + (partial ? ' · ' + escapeHTML(gregalT('ui.planPartialTag')) : '') + '</span>'
    + '<span class="plan-meta">' + escapeHTML(gregalT('ui.planReadOnly')) + '</span></div>'
    + partialNote
    + '<div class="body plan-body">'+md(parts.steps)+'</div>'
    + (parts.verify ? '<div class="plan-verify"><div class="plan-verify-k">' + escapeHTML(gregalT('ui.planVerify')) + '</div><div class="body">' + md(parts.verify) + '</div></div>' : '')
    + (window.gregalCaps ? window.gregalCaps.criticHTML(critic) : '')
    + '<div class="goal-row">'
    + (partial ? '<button class="primary" data-cont>↻ ' + escapeHTML(gregalT('ui.continuePlan')) + '</button>' : '')
    + '<button' + (partial ? '' : ' class="primary"') + ' data-run>' + escapeHTML(gregalT('ui.runPlan')) + '</button>'
    + '<button data-del>' + escapeHTML(gregalT('ui.discardPlan')) + '</button></div></div>';
  const box = target || add('a', '', html);
  if (target) target.querySelector('.body').innerHTML = html;
  const cont = box.querySelector('[data-cont]');
  if (cont) cont.onclick = () => { box.querySelector('.goal-row').textContent = gregalT('ui.planContinuing'); doPlan(true); };
  box.querySelector('[data-run]').onclick = async () => {
    box.querySelector('.goal-row').textContent = gregalT('ui.planRunning');
    // Executar el pla és cosa d'Actua: hi torna amb el permís que tenia.
    // En autònom el pla es revisa una vegada amb la crítica abans d'executar.
    const session = currentSession();
    if (uiMode(state.mode) !== 'act' && await setMode('act') === false) return;
    if (session !== currentSession() || sending) return;
    const auto = state.mode === 'autonomous';
    const concerns = window.gregalCaps ? window.gregalCaps.criticPrompt(critic, auto) : '';
    // La tasca original va amb el pla: sense, l'agent seguia passos sense saber per a què.
    // Va primer perquè el títol de la conversa surt de la primera línia del
    // primer missatge (session.TitleFrom): així es diu com la tasca, no «Executa aquest pla…».
    const goal = task ? task.trim() + '\n\n' : '';
    await doAgent(goal + gregalT(task ? 'ui.runPlanTask' : 'ui.runPlanPrompt') + '\n' + plan + concerns);
  };
  box.querySelector('[data-del]').onclick = () => {
    box.querySelector('.goal-row').textContent = gregalT('ui.planDiscarded');
  };
  return box;
}
// --- backlog al xat i a l'inspector ---
// El mode objectiu desa cada bloc ```goal com a tasca del backlog: el
// servidor envia «backlog_item» i aquí se'n pinta la targeta, amb el camí per
// obrir-la o posar-s'hi. L'inspector mostra les tasques obertes del projecte.
function backlogChatCard(d) {
  const it = d.item || {};
  activityItem('objectiu', it.title || gregalT('mode.objectiu'), '#' + it.id + ' · ' + (it.status || ''), 'ok');
  const crit = (it.criteria || []).map(c => '<li>' + escapeHTML(c.text) + '</li>').join('');
  const box = add('a', '', '<div class="goal"><div class="goal-head"><b>◆ Backlog #' + escapeHTML(String(it.id || '')) + '</b>'
    + '<span>' + escapeHTML(it.type || '') + ' · ' + escapeHTML(it.status || '') + (d.created ? '' : ' · ' + escapeHTML(gregalT('backlog.updated'))) + '</span></div>'
    + '<div class="body"><p><b>' + escapeHTML(it.title || '') + '</b></p>' + (crit ? '<ul>' + crit + '</ul>' : '') + '</div>'
    + '<div class="goal-row"><button class="primary" data-run>▶ ' + escapeHTML(gregalT('backlog.work')) + '</button>'
    + '<button data-open>' + escapeHTML(gregalT('backlog.open')) + '</button></div></div>');
  box.querySelector('[data-open]').onclick = () => window.gregalBacklog?.open(it.id);
  box.querySelector('[data-run]').onclick = () => window.gregalBacklog?.work(it.id);
  loadGoals();
  return box;
}
async function loadGoals() {
  const box = $('goals'); if (!box || PRODUCT !== 'codi') return;
  let r = { items: [] };
  try { const res = await api('/api/backlog'); if (!res.ok) return; r = await res.json(); } catch (e) { return; }
  const order = ['in_progress', 'in_review', 'ready', 'blocked', 'proposed'];
  const open = (r.items || []).filter(it => order.includes(it.status))
    .sort((a, b) => order.indexOf(a.status) - order.indexOf(b.status) || b.id - a.id);
  box.innerHTML = '';
  if (!open.length) { box.innerHTML = '<div class="goal-empty">' + escapeHTML(gregalT('backlog.inspectorEmpty')) + '</div>'; return; }
  open.slice(0, 6).forEach(it => {
    const row = document.createElement('button');
    row.type = 'button';
    row.className = 'goal-item';
    row.innerHTML = '<span class="goal-status">#' + escapeHTML(String(it.id)) + '</span><span class="goal-title">' + escapeHTML(it.title) + '</span>';
    row.title = it.status;
    row.onclick = () => window.gregalBacklog?.open(it.id);
    box.appendChild(row);
  });
}
// approveArgsHTML fa llegibles els arguments d'una eina per aprovar: el JSON
// en cru duia els \n i \t escapats i un edit no s'entenia. Per a edit/patch,
// ruta i línies −/+; per a write, ruta i cos; la resta, clau i valor.
// relPath escurça una ruta absoluta del projecte (state.cwd) a relativa; la
// resta (fora del projecte, o ja relatives) es queden com venien.
function relPath(p) {
  p = String(p || '').replace(/\\/g, '/');
  const cwd = String(state.cwd || '').replace(/\\/g, '/').replace(/\/+$/, '');
  if (!cwd) return p;
  const igual = (a, b) => /^[a-z]:/i.test(cwd) ? a.toLowerCase() === b.toLowerCase() : a === b;
  if (igual(p, cwd)) return '.';
  if (p.length > cwd.length && p[cwd.length] === '/' && igual(p.slice(0, cwd.length), cwd)) return p.slice(cwd.length + 1);
  return p;
}
// Referències a fitxers a les respostes (`inventory/store.py`,
// `histcompact.go:237-249`): el `code` inline que sembla una ruta del
// projecte es pot clicar i obre el fitxer a la subfinestra, a la línia.
const FILE_REF = /^(?:[A-Za-z]:)?[\w.\-\/\\@]*[\w\-@]\.(?:go|py|js|mjs|cjs|ts|tsx|jsx|json|md|ya?ml|toml|html?|css|scss|kt|kts|java|rs|c|h|cc|cpp|hpp|cs|rb|php|sh|ps1|sql|txt|xml|gradle|swift|vue|svelte|mod|sum|cfg|ini|csv|tsv|lock|proto|dart|lua)(?::\d+(?:[-–]\d+)?)?$/;
function linkFileRefs(root) {
  root.querySelectorAll('.msg.a .body code:not(.fref)').forEach(c => {
    if (c.closest('pre') || c.dataset.frefNo) return;
    const t = c.textContent.trim();
    const ruta = t.replace(/:\d+(?:[-–]\d+)?$/, '');
    // Una ruta absoluta només si és dins del projecte (la resta no s'obre).
    if (!FILE_REF.test(t) || (/^([A-Za-z]:)?[\/\\]/.test(ruta) && relPath(ruta) === ruta.replace(/\\/g, '/'))) { c.dataset.frefNo = '1'; return; }
    c.classList.add('fref'); c.tabIndex = 0; c.setAttribute('role', 'link');
    c.title = gregalT('ui.openFileRef');
  });
}
async function openFileRef(ref, opts = {}) {
  const m = String(ref || '').trim().match(/^(.*?)(?::(\d+)(?:[-–](\d+))?)?$/);
  let p = relPath(m[1]); const line = +m[2] || 0, fins = +m[3] || line;
  const P = window.gregalPanels;
  // Des del resum del torn: el diff d'aquell fitxer a Canvis, si n'hi ha.
  if (opts.diff && P?.changes?.load) {
    const session = window.gregalSession, cwd = state.cwd;
    try { await P.changes.load(); } catch (e) {}
    if (session !== window.gregalSession || cwd !== state.cwd) return;
    const card = P.changes.reveal?.(p);
    if (card) { setView('canvis', P.changes.data); card.open = true; requestAnimationFrame(() => card.scrollIntoView({ block: 'start' })); return; }
  }
  // Una ruta sense carpeta (histcompact.go) es busca a l'arbre del projecte.
  if (!p.includes('/') && P?.files?.paths) {
    const hits = (await P.files.paths()).filter(x => x === p || x.endsWith('/' + p));
    if (hits.length) p = hits.sort((a, b) => a.length - b.length)[0];
  }
  if (!P?.files?.view) return;
  await P.files.view(p,line,fins);
  if (!line || window.gregalCode) return;
  // A la línia: es selecciona el tram (es veu ressaltat) i s'hi fa scroll.
  // El codi ara va acolorit (nodes de text dins de <span>): es compta sobre
  // els nodes de text en ordre, sense el canal dels números de línia.
  const box = $('docText');
  if (!box) return;
  const nodes = [];
  const walker = document.createTreeWalker(box, NodeFilter.SHOW_TEXT, { acceptNode: n => n.parentElement && n.parentElement.closest('.doc-gutter') ? NodeFilter.FILTER_REJECT : NodeFilter.FILTER_ACCEPT });
  for (let n = walker.nextNode(); n; n = walker.nextNode()) nodes.push(n);
  if (!nodes.length) return;
  const txt = nodes.map(n => n.data).join(''), inici = n => { let o = 0; for (let i = 1; i < n && o >= 0; i++) o = txt.indexOf('\n', o) + 1 || -1; return o; };
  const a = inici(line); if (a < 0) return;
  let b = inici(fins + 1); if (b <= 0) b = txt.length;
  // Offset global → (node, offset dins el node).
  const punt = off => { for (const n of nodes) { if (off <= n.data.length) return [n, off]; off -= n.data.length; } const l = nodes[nodes.length - 1]; return [l, l.data.length]; };
  const r = document.createRange(); r.setStart(...punt(a)); r.setEnd(...punt(Math.max(a, b - 1)));
  const sel = getSelection(); sel.removeAllRanges(); sel.addRange(r);
  let sc = box; while (sc && sc !== document.body && !(sc.scrollHeight > sc.clientHeight + 4 && /auto|scroll/.test(getComputedStyle(sc).overflowY))) sc = sc.parentElement;
  if (sc && sc !== document.body) sc.scrollTop += r.getBoundingClientRect().top - sc.getBoundingClientRect().top - 60;
}
// Show the changed lines with context and a gap between distant edits.
function diffLinesHTML(vell, nou, ctx = 2) {
  const {ops} = window.gregalToolSummary.editLines(vell, nou);
  const prop = ops.map((op, k) => op[0] !== ' ' || ops.slice(Math.max(0, k - ctx), k + ctx + 1).some(o => o[0] !== ' '));
  const out = [];
  ops.forEach((op, k) => {
    if (!prop[k]) { if (out.length && out[out.length - 1] !== null) out.push(null); return; }
    out.push('<span class="' + (op[0] === '+' ? 'add' : op[0] === '-' ? 'del' : 'ctx') + '">' + (op[0] === '-' ? '−' : op[0]) + ' ' + escapeHTML(op[1]) + '</span>');
  });
  while (out.length && out[out.length - 1] === null) out.pop();
  if (out[0] === null) out.shift();
  return out.map(l => l === null ? '<span class="gap">⋯</span>' : l).join('\n');
}
function approveArgsHTML(args, hidePath = false) {
  const cru = String(args == null ? '' : args);
  let o;
  try { o = JSON.parse(cru); } catch (e) { o = null; }
  if (!o || typeof o !== 'object' || Array.isArray(o)) return escapeHTML(cru.slice(0, 1200));
  const talla = s => { s = String(s); return s.length > 4000 ? s.slice(0, 4000) + '…' : s; };
  const linies = (s, signe, cls) => talla(s).split('\n').map(l => '<span class="' + cls + '">' + signe + escapeHTML(l) + '</span>').join('\n');
  // Només les línies que canvien, amb dues de context, com el diff de Claude
  // Code: abans es pintava tot l'old_string en vermell i tot el new_string en
  // verd, i afegir una funció semblava reescriure'n dues.
  const diff = (vell, nou) => diffLinesHTML(talla(vell || ''), talla(nou || ''));
  const parts = [];
  if (!hidePath && typeof o.path === 'string') parts.push('<span class="apath" title="' + escapeHTML(o.path) + '">' + escapeHTML(relPath(o.path)) + '</span>');
  const fet = new Set(['path']);
  // Una ordre es llegeix com al terminal («$ python -m unittest»), no com a «command: …».
  if (typeof o.command === 'string') { parts.push('<span class="acmd">$ ' + escapeHTML(talla(o.command)) + '</span>'); fet.add('command'); }
  if (typeof o.old_string === 'string' || typeof o.new_string === 'string') {
    parts.push(diff(o.old_string, o.new_string)); fet.add('old_string'); fet.add('new_string');
  } else if (Array.isArray(o.edits)) {
    o.edits.forEach(e => parts.push(diff(e && e.old, e && e.new))); fet.add('edits');
  } else if (typeof o.content === 'string') {
    parts.push(linies(o.content, '+ ', 'add')); fet.add('content');
  }
  // Camps interns de l'agent (l'aposta de confiança «bet», claus _privades):
  // no diuen res a qui ha de decidir si deixa fer l'eina.
  Object.keys(o).filter(k => !fet.has(k) && k !== 'bet' && k[0] !== '_').forEach(k => {
    const v = o[k];
    parts.push('<span class="faint">' + escapeHTML(k) + ':</span> ' + escapeHTML(talla(typeof v === 'string' ? v : JSON.stringify(v))));
  });
  return parts.join('\n');
}
// REVIEWS guarda la decisió del revisor per id de crida: la targeta de permís
// hi mostra el motiu quan el revisor ha preferit preguntar.
const REVIEWS = {};
function reviewRowHTML(d) {
  const rv = d && (REVIEWS[d.call_id] || REVIEWS[d.id]);
  if (!rv || rv.decision !== 'ask') return '';
  return '<div class="review-row review-ask"><b>' + escapeHTML(gregalT('review.asked')) + ':</b> ' + escapeHTML(rv.reason || '') + '</div>';
}
// El títol de la targeta de permís diu què farà, en paraules («Edita calc.py»,
// «Executa una ordre»), no el nom intern de l'eina («Confirma · edit»).
function approveTitleHTML(d, fullPath) {
  const ts = window.gregalToolSummary;
  const sm = ts && ts.summarize ? ts.summarize(d.name, d.args || '', document.documentElement.lang) : null;
  const cmd = d.name === 'bash' || d.name === 'bash_background';
  const label = cmd ? gregalT('approve.cmd') : (sm && sm.label) || d.name;
  const path = fullPath || (!cmd && sm && sm.target);
  const target = path ? ' <span class="approve-target">' + escapeHTML(path) + '</span>' : '';
  return '<b class="approve-title" title="' + escapeHTML(d.name) + '">' + escapeHTML(label) + target + '</b>';
}
// alwaysLabel diu què cobrirà «sempre»: el mateix abast que agent.Sig.
function alwaysLabel(d) {
  let o = null; try { o = JSON.parse(d.args || ''); } catch (e) {}
  const p = o && typeof o.path === 'string' ? o.path.replace(/\\/g, '/') : '';
  if (d.name === 'bash') return gregalT('approve.alwaysCmd');
  if (['edit', 'write', 'read'].includes(d.name) && p) {
    const dir = p.includes('/') ? p.slice(0, p.lastIndexOf('/')) : '.';
    const rel = relPath(dir || '/') || '.';
    // «Permet sempre a .» no es llegia: l'arrel és «aquest projecte».
    return rel === '.' ? gregalT('approve.alwaysProject') : gregalT('approve.alwaysDir').replace('{dir}', rel);
  }
  return gregalT('approve.alwaysTool');
}
// Les aprovacions que esperen resposta: stopTurn les resol en aturar.
const pendingApprovals = new Map();
const decisions = new Set();

function matchesRunPrompt(event, data, kind, key, call) {
  if (!event.startsWith(kind + '_')) return false;
  if (data.key && key) return data.key === key;
  if (data.call_id && call) return data.call_id === call;
  // Older servers omitted both IDs on timeouts. Never infer an approval.
  return event.endsWith('_timeout') && !data.key && !data.call_id;
}
function settleRunPrompts(session, event, data) {
  const pending = pendingInteractions.get(session);
  if (pending && matchesRunPrompt(event, data, pending.event.split('_')[0], pending.value.key, pending.value.call_id)) {
    pendingInteractions.delete(session);
    paintPendingTitle();
    window.gregalPanels?.sessions.render();
  }
  settleDecision(session, event, data);
}
function settleDecision(session, event, data) {
  for (const q of decisions) {
    if (q.session !== session || !matchesRunPrompt(event, data, q.kind, q.key, q.call)) continue;
    q.resolve(event.endsWith('timeout') ? 'expired' : 'confirmed', data);
  }
}

// Wait for either the HTTP acknowledgement or the matching durable event.
// A lost response must not be shown as an approval. Only an explicit user
// action may retry an unanswered decision, always with the same one-use key.
function bindDecision(kind, d, box, finish) {
  const session = currentSession(), root = box.querySelector(kind === 'approve' ? '.approve' : '.qcard');
  let done = false, inFlight = false, choice, request;
  const entry = { session, kind, key:d.key, call:d.call_id, resolve };
  const stop = () => resolve('stopped');
  decisions.add(entry);
  pendingApprovals.set(stop,session);
  function resolve(state, data = {}) {
    if (done) return;
    done = true;
    decisions.delete(entry); pendingApprovals.delete(stop);
    request?.abort();
    root.removeAttribute('aria-busy');
    root.querySelector('.decision-notice')?.remove();
    finish(state, choice, data);
  }
  async function send(payload) {
    if (done || inFlight || session !== currentSession()) return;
    inFlight = true; choice = payload;
    root.setAttribute('aria-busy','true');
    const buttons = Array.from(root.querySelectorAll('button, input')).filter(el => !el.disabled);
    buttons.forEach(el => { el.disabled = true; });
    root.querySelector('.decision-notice')?.remove();
    request = new AbortController();
    const timer = setTimeout(() => request.abort(), 12000);
    try {
      const r = await api('/api/' + kind, {method:'POST',headers:{'X-Gregal-Session':session},
        signal:request.signal,body:JSON.stringify({key:d.key,...payload})});
      if (r.status === 404) return resolve('expired');
      if (!r.ok || (await r.json()).ok !== true) throw Error();
      resolve('confirmed');
    } catch (e) {
      if (done) return;
      root.removeAttribute('aria-busy');
      inFlight = false;
      buttons.forEach(el => { el.disabled = false; });
      const notice = document.createElement('p');
      notice.className = 'decision-notice'; notice.setAttribute('role','alert');
      notice.textContent = gregalT('approve.unconfirmed');
      root.appendChild(notice);
      if (root.isConnected) notice.scrollIntoView({block:'nearest'});
    } finally { clearTimeout(timer); }
  }
  return { send, expire:() => resolve('expired') };
}

function askApprove(d, offerAuto = false) {
  return new Promise(res=>{
    const L = k => escapeHTML(gregalT(k));
    // «Sempre en aquesta sessió»: el servidor ja ho recorda (/api/approve
    // remember, agent.Sig): per ordre de bash, per carpeta en edit/write/read.
    // Les preguntes forçades (accions irreversibles) no es poden recordar.
    const sempre = d.forced ? '' : '<button class="ghost always-approve" title="'+L('approve.alwaysHint')+'">'+escapeHTML(alwaysLabel(d))+'</button>';
    let path = '';
    try { const args=JSON.parse(d.args); if (args.path) path=relPath(args.path); } catch (e) {}
    const raw = String(d.args || '');
    const full = raw.length > 4000 ? '<details class="approve-full"><summary>' + L('approve.full') +
      '</summary><pre>' + escapeHTML(raw) + '</pre></details>' : '';
    const box=add('a','', '<div class="approve" role="group" aria-label="'+L('approve.dialog')+escapeHTML(d.name)+'">'+
      approveTitleHTML(d,path)+reviewRowHTML(d)+(d.reason?'<p class="approve-why'+(d.forced?' forced':'')+'">'+escapeHTML(d.reason)+'</p>':'')+
      '<div class="args">'+approveArgsHTML(d.args,!!path)+'</div>'+full+(offerAuto?'<p>'+L('approve.longTask')+'</p>':'')+
      '<div class="row"><button class="primary" title="Enter">'+L('approve.allow')+'</button>'+
      '<button class="danger" title="Esc">'+L('approve.deny')+'</button>'+sempre+
      (offerAuto?'<button class="ghost auto-approve">'+L('approve.continue')+'</button>':'')+'<span class="count faint"></span></div></div>');
    intoWorkGroup(box); if (turnGroup) turnGroup.open = true;
    // La targeta sempre es veu: si una sortida gran d'abans havia deixat la
    // conversa lluny del final, arribava fora de la vista (proves amb Qwen, F1).
    requestAnimationFrame(()=>box.scrollIntoView({block:'nearest'}));
    const yes=box.querySelector('.row .primary'), no=box.querySelector('.row .danger');
    let settled=false;
    const decision = bindDecision('approve', d, box, (state, choice, reply) => {
      settled = true; clearInterval(tick);
      const ok = state === 'confirmed' && (reply.approved ?? choice?.approve) === true;
      const remember = ok && !!choice?.remember;
      const label = state === 'stopped' ? 'approve.stopped' : state === 'expired' ? 'approve.expired' :
        remember ? 'approve.remembered' : ok ? 'approve.allowed' : 'approve.denied';
      const verdict = gregalT(label);
      box.querySelector('.row').textContent = verdict;
      box.querySelector('.approve').classList.add('resolved',ok?'is-allowed':'is-denied');
      if (remember) box.querySelector('.approve').classList.add('is-remembered');
      if (box.isConnected) activityItem('permís',d.name,verdict,ok?'ok':'bad');
      res(ok);
    });
    const tick = compteEnrere(box.querySelector('.count'), d, gregalT('approve.timeout'), decision.expire);
    const finish=(ok, remember=false)=>decision.send({approve:ok,remember});
    yes.onclick=()=>finish(true); no.onclick=()=>finish(false);
    const always=box.querySelector('.always-approve');
    if(always) always.onclick=()=>finish(true, true);
    const auto=box.querySelector('.auto-approve');
    if(auto) auto.onclick=async()=>{ auto.disabled=true; const changed=await setPermMode('full', true); if(changed) finish(true); else auto.disabled=false; };
    // Teclat: Esc denega; Enter permet, tret que el focus sigui en un altre
    // botó (llavors Enter fa el clic natiu d'aquell botó).
    box.onkeydown=e=>{
      if(settled) return;
      if(e.key==='Escape'){e.preventDefault();e.stopPropagation();finish(false);return;}
      const btn=document.activeElement&&document.activeElement.closest&&document.activeElement.closest('button');
      if(e.key==='Enter'&&!e.shiftKey&&(!btn||btn===yes)){e.preventDefault();finish(true);}
    };
    requestAnimationFrame(()=>{
      if (yes.isConnected && document.activeElement === document.body) yes.focus({preventScroll:true});
    });
  });
}
// compteEnrere pinta el temps que queda per respondre. El límit el posa el
// servidor (timeout_s, config agent.approval_timeout_s): 0 vol dir sense
// límit, i un servidor antic que no l'envia són els 120 s d'abans. Torna
// l'interval perquè qui el crida el pugui parar.
function compteEnrere(el, d, sufix, onFi) {
  let left = (d && d.timeout_s !== undefined && d.timeout_s !== '') ? parseInt(d.timeout_s, 10) : 120;
  if (!Number.isFinite(left)) left = 120;
  const fmt = s => s > 90 ? Math.floor(s / 60) + ' min ' + String(s % 60).padStart(2, '0') + ' s' : s + 's';
  if (left <= 0) { if (el) el.title = gregalT('approve.noLimit'); return null; }
  // Discret: amb mitja hora per davant, «29 min 57 s → denegat» només posava
  // pressa. El temps va al tooltip i el text surt l'últim minut.
  const pinta = () => {
    if (!el) return;
    const t = fmt(left) + ' → ' + sufix;
    el.title = t; el.textContent = left <= 60 ? t : '';
    el.classList.toggle('urgent', left <= 60);
  };
  pinta();
  const tick = setInterval(() => {
    left--;
    pinta();
    if (left <= 0) { clearInterval(tick); onFi(); }
  }, 1000);
  return tick;
}
// Pregunta seleccionable (AskUserQuestion): targeta amb opcions numerades +
// text lliure. El servidor espera a /api/question (el mateix límit).
function askQuestion(d) {
  return new Promise(res=>{
    const opts = (d.options || []).slice(0, 4);
    let html = '<div class="qcard" role="group" aria-label="' + escapeHTML(gregalT('question.dialog')) + '"><div class="qhead"><svg viewBox="0 0 24 24" aria-hidden="true"><circle cx="12" cy="12" r="9"/><path d="M9.6 9.3a2.5 2.5 0 0 1 4.8.9c0 1.7-2.4 2.1-2.4 3.6M12 17h.01"/></svg>' + escapeHTML(gregalT('question.dialog')) + '</div><b class="q">' + escapeHTML(d.query) + '</b>'
      + '<div class="qhow">' + escapeHTML(gregalT(opts.length ? 'question.pick' : 'question.write')) + '</div>';
    opts.forEach((o, i) => {
      html += '<button class="qopt" data-i="' + i + '"><span class="n">' + (i + 1) + '</span><span class="qtxt"><b>' + escapeHTML(o.label) + '</b>' +
        (o.description ? '<small>' + escapeHTML(o.description) + '</small>' : '') + '</span></button>';
    });
    if (opts.length) html += '<div class="qor"><span>' + escapeHTML(gregalT('question.or')) + '</span></div>';
    html += '<div class="qfree"><input placeholder="' + escapeHTML(gregalT('question.freePlaceholder')) + '" aria-label="' + escapeHTML(gregalT('question.freeLabel')) + '"><button aria-label="' + escapeHTML(gregalT('question.send')) + '" title="' + escapeHTML(gregalT('question.send')) + '"><svg viewBox="0 0 24 24" aria-hidden="true"><path d="M12 19V5M5 12l7-7 7 7"/></svg></button></div><div class="qcount faint"></div></div>';
    const box = add('a', '', html);
    intoWorkGroup(box); if (turnGroup) turnGroup.open = true;
    requestAnimationFrame(() => box.scrollIntoView({ block: 'nearest' }));
    const decision = bindDecision('question', d, box, (state, choice) => {
      clearInterval(tick);
      const ans = state === 'confirmed' ? choice?.answer || '' : '';
      const response = state === 'expired' ? gregalT('approve.expired') : state === 'stopped' ? gregalT('approve.stopped') :
        ans || gregalT('question.noAnswer');
      box.querySelector('.qcard').innerHTML = '<b>' + escapeHTML(gregalT('question.answer')) + '</b> ' + escapeHTML(response);
      if (box.isConnected) activityItem('pregunta', (d.query || '').slice(0, 60), response, ans ? 'ok' : 'warn');
      res(ans);
    });
    const tick = compteEnrere(box.querySelector('.qcount'), d, gregalT('question.agentContinues'), decision.expire);
    const finish = answer => decision.send({answer});
    box.querySelectorAll('.qopt').forEach(b => b.onclick = () => finish(opts[+b.dataset.i].label));
    const inp = box.querySelector('.qfree input');
    const sendFree = () => { const v = inp.value.trim(); if (v) finish('text:' + v); };
    box.querySelector('.qfree button').onclick = sendFree;
    inp.onkeydown = e => { if (e.key === 'Enter') sendFree(); if (e.key === 'Escape') finish(''); e.stopPropagation(); };
    box.onkeydown = e => { if (e.key === 'Escape') finish(''); };
    requestAnimationFrame(() => { const f = box.querySelector('.qopt'); if (f?.isConnected && document.activeElement === document.body) f.focus(); });
  });
}
// Checklist de la tasca (todowrite/todoread): ✓ feta · ◌ en curs · ☐ pendent.
//
// Viu en un desplegable just sobre el camp, no a la conversa. L'agent la
// reescriu a cada pas, i cada reescriptura hi deixava una targeta nova:
// acabaves amb sis llistes gairebé iguals escampades i la bona era la
// que havia quedat més amunt. Aquí n'hi ha una i és sempre l'última.
let todoActual = [];
let todoObert = false;
try { todoObert = localStorage.getItem('gregal_todo_obert') === '1'; } catch (e) {}

function todoCard(text) {
  todoActual = [];
  String(text || '').split('\n').forEach(l => {
    const m = l.match(/^\s*([✓◌☐])\s+(.*)$/);
    if (m) todoActual.push({ marca: m[1], text: m[2] });
  });
  pintaTodo();
}
// La llista del torn en curs viu al fil, just sota el bloc de feina (com a
// Claude Code): és on passa la feina. Abans anava enganxada al compositor,
// separada del fil per un gran buit. Sense bloc de feina (un torn reprès)
// es queda al desplegable de sempre.
function pintaTodoAlFil() {
  const viu = $('turnTodo');
  const grup = typeof turnGroup !== 'undefined' && turnGroup && turnGroup.isConnected ? turnGroup : null;
  if (!grup || !todoActual.length) { if (viu) viu.remove(); return false; }
  const fetes = todoActual.filter(t => t.marca === '✓').length;
  let el = viu;
  if (!el) { el = document.createElement('div'); el.id = 'turnTodo'; el.className = 'msg t todo-live'; }
  if (el.previousElementSibling !== grup) grup.after(el);
  el.innerHTML = '<div class="todo todo-viu"><div class="todo-viu-cap"><b>' + escapeHTML(gregalT('todo.title')) + '</b><span class="todo-comptador">' + fetes + '/' + todoActual.length + '</span>'
    + '<span class="todo-bar" aria-hidden="true"><i style="width:' + Math.round(fetes * 100 / todoActual.length) + '%"></i></span></div>'
    + todoActual.map(t => {
      const cls = t.marca === '✓' ? 'done' : (t.marca === '◌' ? 'working' : '');
      return '<div class="trow ' + cls + '"><span class="tmark ' + cls + '">' + t.marca + '</span><span>' + escapeHTML(t.text) + '</span></div>';
    }).join('') + '</div>';
  return true;
}
function pintaTodo() {
  const box = $('todoBox');
  if (!box) return;
  if (pintaTodoAlFil()) { box.hidden = true; box.innerHTML = ''; pintaTurnBar(); return; }
  if (!todoActual.length) { box.hidden = true; box.innerHTML = ''; pintaTurnBar(); return; }
  const fetes = todoActual.filter(t => t.marca === '✓').length;
  const encurs = todoActual.find(t => t.marca === '◌');
  box.hidden = false;
  box.innerHTML =
    '<button class="todo-cap" id="todoCap" aria-expanded="' + todoObert + '">' +
    '<span class="todo-fletxa" aria-hidden="true">' + (todoObert ? '▾' : '▸') + '</span>' +
    '<b>' + escapeHTML(gregalT('todo.title')) + '</b><span class="todo-comptador">' + fetes + '/' + todoActual.length + '</span>' +
    '<span class="todo-bar" aria-hidden="true"><i style="width:' + Math.round(fetes * 100 / todoActual.length) + '%"></i></span>' +
    // Plegat ensenya el pas en curs: és l'única línia que vols veure
    // mentre treballa, i evita haver-lo d'obrir cada dos per tres.
    (todoObert ? '' : '<span class="todo-ara">' + escapeHTML(encurs ? encurs.text : (fetes === todoActual.length ? gregalT('todo.allDone') : '')) + '</span>') +
    '</button>' +
    (todoObert ? '<div class="todo-llista">' + todoActual.map(t => {
      const cls = t.marca === '✓' ? 'done' : (t.marca === '◌' ? 'working' : '');
      return '<div class="trow ' + cls + '"><span class="tmark ' + cls + '">' + t.marca + '</span><span>' + escapeHTML(t.text) + '</span></div>';
    }).join('') + '</div>' : '');
  $('todoCap').onclick = () => {
    todoObert = !todoObert;
    try { localStorage.setItem('gregal_todo_obert', todoObert ? '1' : '0'); } catch (e) {}
    pintaTodo();
  };
  pintaTurnBar();
}
// En acabar el torn, la llista final queda a la conversa: allà és història
// i s'hi pot tornar; el desplegable és per al que passa ara.
function todoAlTranscript() {
  if (!todoActual.length) return;
  // Plegada i dins del bloc de feina del torn, a dalt: és la llista
  // d'aquella feina. Abans s'afegia al final del fil, darrere la resposta,
  // i el compositor la tapava a mitges.
  const fetes = todoActual.filter(t => t.marca === '✓').length;
  const html = '<details class="todo todo-final"><summary><span class="tmark done">✓</span><b>' + escapeHTML(gregalT('todo.title')) + '</b><span class="todo-comptador">' + fetes + '/' + todoActual.length + '</span></summary>' + todoActual.map(t => {
    const cls = t.marca === '✓' ? 'done' : (t.marca === '◌' ? 'working' : '');
    return '<div class="trow ' + cls + '"><span class="tmark ' + cls + '">' + t.marca + '</span><span>' + escapeHTML(t.text) + '</span></div>';
  }).join('') + '</details>';
  const grups = document.querySelectorAll('#main .work-group');
  const cos = grups.length ? grups[grups.length - 1].querySelector('.wg-body') : null;
  if (cos) { const el = document.createElement('div'); el.className = 'msg t'; el.innerHTML = html; cos.prepend(el); }
  else add('t', '', html);
  todoActual = [];
  pintaTodo();
}
function verdict(d) {
  const ok=/APROVAT/.test(d.verdict);
  add('a','', '<div class="verdict '+(ok?'ok':'no')+'">'+escapeHTML(gregalT(ok?'verdict.approved':'verdict.review'))+(d.detail?'<div class="body">'+md(d.detail.slice(0,1800))+'</div>':'')+'</div>');
  activityItem('revisor',gregalT(ok?'review.approved':'verdict.review'),d.detail||'',ok?'ok':'bad');
}
if ($('turnActions')) {
  $('stopActive').onclick = stopTurn;
  $('queueNext').onclick = () => {
    const text = input.value.trim();
    if (sending && text) { histApunta(text); sendDuringTurn(text, true, false); input.focus(); }
  };
}
$('send').onclick = () => {
  if (!sending) return sendByMode();
  const text = input.value.trim();
  if (!text) return stopTurn();
  histApunta(text); sendDuringTurn(text, false, false);
};
// Historial d'entrada del composer.
//
// El TUI el té des de sempre; la finestra no en tenia gens, i per repetir
// un missatge o corregir-ne un de llarg l'havies de tornar a escriure. Viu
// al navegador (no al servidor): és el que has escrit TU en aquesta
// màquina, i no té sentit que viatgi amb la conversa.
const HIST_CLAU = 'gregal_historial';
const HIST_MAX = 100;
let histEntrades = [];
try { histEntrades = JSON.parse(localStorage.getItem(HIST_CLAU) || '[]'); } catch (e) { histEntrades = []; }
if (!Array.isArray(histEntrades)) histEntrades = [];
let histIdx = -1, histEsborrany = '';

function histApunta(text) {
  const t = (text || '').trim();
  if (!t || histEntrades[histEntrades.length - 1] === t) { histIdx = -1; return; }
  histEntrades.push(t);
  if (histEntrades.length > HIST_MAX) histEntrades = histEntrades.slice(-HIST_MAX);
  histIdx = -1;
  try { localStorage.setItem(HIST_CLAU, JSON.stringify(histEntrades)); } catch (e) {}
}

// Només si el cursor és a la primera línia (amunt) o a l'última (avall):
// dins d'un missatge de tres línies, les fletxes han de moure el cursor.
function histPotNavegar(amunt) {
  if (!histEntrades.length) return false;
  // Un cop navegues, continues navegant fins que escrius: si no, en
  // recuperar un missatge de dues línies el cursor queda a la segona i la
  // fletxa següent ja no és de l'historial. És com es comporta la shell.
  if (histIdx >= 0) return true;
  const v = input.value, p = input.selectionStart;
  if (p !== input.selectionEnd) return false;
  return amunt ? v.lastIndexOf('\n', Math.max(p - 1, 0)) < 0 || p === 0
               : v.indexOf('\n', p) < 0;
}

function histNavega(amunt) {
  if (histIdx < 0) {
    if (!amunt) return;
    histEsborrany = input.value;
    histIdx = histEntrades.length - 1;
  } else if (amunt) {
    if (histIdx > 0) histIdx--;
  } else {
    histIdx++;
    if (histIdx >= histEntrades.length) {
      histIdx = -1;
      input.value = histEsborrany;
      input.dispatchEvent(new Event('input'));
      return;
    }
  }
  input.value = histEntrades[histIdx];
  input.dispatchEvent(new Event('input'));
  input.setSelectionRange(input.value.length, input.value.length);
}

input.addEventListener('keydown',e=>{
  if(e.key==='Tab'&&!e.shiftKey&&!e.ctrlKey&&!e.metaKey&&!e.altKey){e.preventDefault();setMode(nextMode());return;}
  // Les fletxes recuperen el que has escrit abans. El desplegable d'ordres
  // i el de mencions se les queden quan són oberts: allà serveixen per
  // triar de la llista.
  if((e.key==='ArrowUp'||e.key==='ArrowDown') && !e.shiftKey && !e.ctrlKey && !e.metaKey && !e.altKey
     && !document.querySelector('#suggest:not([hidden])')
     && histPotNavegar(e.key==='ArrowUp')){
    e.preventDefault(); histNavega(e.key==='ArrowUp'); return;
  }
  if(e.key==='Enter'&&!e.shiftKey){
    e.preventDefault();
    // Amb un torn en marxa, Enter encua en comptes de bloquejar-te: pots
    // seguir pensant mentre l'agent treballa.
    const txt = input.value.trim();
    histApunta(txt);
    // Amb un torn en marxa: Enter li diu ara, Ctrl/⌘+Enter l'interromp i
    // li diu, Alt+Enter ho deixa a la cua per després (com abans).
    if (sending && txt) {
      sendDuringTurn(txt, e.altKey, e.ctrlKey || e.metaKey);
      return;
    }
    sendByMode();
  }
  if(e.key==='Escape'&&sending&&!capaOberta()){e.preventDefault();stopTurn();}
});
// Escriure o esborrar no mou res: la portada només se'n va en enviar (showMain).
function fitInput() {
  input.style.height = 'auto';
  if (input.value) input.style.height = Math.min(input.scrollHeight,180) + 'px';
}
input.addEventListener('input',e=>{
  if(e.isTrusted)histIdx=-1;
  fitInput(); paintSendControls();
});
// Reflow a long draft after changing the split, including on a second screen.
let composerWidth = 0;
if (typeof ResizeObserver === 'function') new ResizeObserver(([entry]) => {
  const width = Math.round(entry.contentRect.width);
  if (width && width !== composerWidth) { composerWidth = width; fitInput(); }
}).observe(input);
// Hi ha una capa per sobre (diàleg, full de notes, paleta, menú)? Llavors
// l'Esc és seu. I el torn només l'atura l'Esc fet des del xat.
function capaOberta() {
  return !!document.querySelector('#prefsModal.on, #keysModal.on, #qnPanel:not([hidden]), #palette:not([hidden]), dialog[open], ' +
    '.pr-mode-menu, #moreMenu:not([hidden]), #mpick:not([hidden]), #thinkMenu:not([hidden]), .perm-menu:not([hidden]), .folder-menu, #suggest:not([hidden])');
}
// D'on ve la tecla (e.target, no activeElement: el cercador de converses
// es desenfoca amb el seu Esc abans que arribi aquí).
function focusAlXat(el) {
  const a = el && el.nodeType === 1 ? el : document.activeElement;
  return !a || a === document.body || a === document.documentElement || !!a.closest('#conversationPane');
}
document.addEventListener('keydown',e=>{
  const cmd = e.ctrlKey || e.metaKey;
  // Dreceres de les dues apps de referència. Es miren abans de res perquè
  // funcionin també amb el cursor dins del camp de text.
  if (cmd && e.key.toLowerCase() === 'k') { e.preventDefault(); input.focus(); input.select(); return; }
  if (cmd && e.key.toLowerCase() === 'n') { e.preventDefault(); novaConversa(); return; }
  if (cmd && e.key.toLowerCase() === 'f') { e.preventDefault(); const c = $('convSearch'); if (c) { setSide(true); c.focus(); c.select(); } return; }
  if (e.key === 'Escape') {
    // Escape atura el torn amb el focus a la conversa o al compositor, però
    // si hi ha una finestra o un menú obert l'Esc és per tancar-lo: abans,
    // tancar les Preferències o les notes també aturava la feina.
    if (sending && !capaOberta() && focusAlXat(e.target)) { e.preventDefault(); stopTurn(); return; }
    $('prov').close(); if(mobile.matches)setSide(false);
  }
});
async function toggleProv(force) {
  const en=document.documentElement.lang!=='ca';
  const box=$('prov'); if(box.open&&!force){box.close();return;}
  let data;
  try {
    const response=await api('/api/providers');
    if(!response.ok)throw new Error(await response.text());
    data=await response.json();
  } catch(err){sys(err.message);return;}
  // Els models de cada provider, per triar-los en comptes d'escriure'ls.
  // Si un provider no respon, el formulari ho diu i deixa escriure a mà.
  let mdata={models:{},errors:{}};
  box.innerHTML='<div class="prov-head"><span id="provTitle">'+(en?'Models & connections':'Models i connexions')+'</span><span class="spacer"></span><button class="icon-btn" id="provClose" aria-label="'+(en?'Close providers':'Tanca proveïdors')+'">×</button></div>';
  $('provClose').onclick=()=>box.close();
  const presetForm=document.createElement('div');presetForm.className='frm preset-form';
  const presetHint=document.createElement('h3');presetHint.id='providerPresetHint';presetHint.textContent=en?'Add a connection':'Afegeix una connexió';
  const presetSelect=document.createElement('select');presetSelect.id='providerPreset';presetSelect.setAttribute('aria-label',document.documentElement.lang==='ca'?'Proveidor':'Provider');
  const choosePreset=document.createElement('option');choosePreset.value='';choosePreset.disabled=true;choosePreset.selected=true;choosePreset.textContent=en?'Choose a provider…':'Tria un proveïdor…';presetSelect.append(choosePreset);
  (data.catalog||[]).filter(p=>!p.local&&p.default_model).forEach(p=>{const o=document.createElement('option');o.value=p.name;o.textContent=p.label;presetSelect.append(o);});
  const customPreset=document.createElement('option');customPreset.value='__custom';customPreset.textContent=en?'Custom endpoint':'Endpoint personalitzat';presetSelect.append(customPreset);
  const presetKey=document.createElement('input');presetKey.id='presetAPIKey';presetKey.type='password';presetKey.autocomplete='new-password';presetKey.placeholder=en?'API key or ${VARIABLE}':'API key o ${VARIABLE}';presetKey.setAttribute('aria-label','API key');
  const presetButton=document.createElement('button');presetButton.className='primary';presetButton.disabled=true;presetButton.textContent=en?'Connect':'Connecta';
  const field=(caption,control)=>{const label=document.createElement('label');label.className='prov-field';const text=document.createElement('span');text.textContent=caption;label.append(text,control);return label;};
  const recommended=document.createElement('div');recommended.className='prov-feedback';recommended.setAttribute('role','status');
  presetButton.onclick=async()=>{presetButton.disabled=true;try{
    const response=await api('/api/providers',{method:'POST',body:JSON.stringify({action:'preset',name:presetSelect.value})});
    if(!response.ok)throw new Error(await response.text());
    sys((await response.json()).msg);
    if(presetKey.value.trim()){const result=await pact('key',{name:presetSelect.value,key:presetKey.value.trim()});if(result.startsWith('error:'))throw new Error(result);sys(result);}
    presetKey.value='';await toggleProv(true);await refresh();
  }catch(error){recommended.textContent=error.message||String(error);recommended.setAttribute('role','alert');}finally{presetButton.disabled=false;}};
  const keyField=field(en?'API key':'Clau API',presetKey);
  presetForm.append(presetHint,field(en?'Provider':'Proveïdor',presetSelect),keyField,presetButton,recommended);box.append(presetForm);
  const connections=document.createElement('section');connections.className='prov-connections';
  const connectionsTitle=document.createElement('h3');connectionsTitle.textContent=en?'Your connections':'Les teves connexions';connections.append(connectionsTitle);box.append(connections);
  (data.providers||[]).forEach(p=>{
    const row=document.createElement('div');row.className='prow';
    row.innerHTML='<div class="prov-identity"><b>'+escapeHTML(p.name)+'</b><span class="url">'+escapeHTML(p.url)+'</span><span class="prov-key-state">'+(p.key==='(buida)'?(en?'No API key':'Sense clau API'):(en?'API key configured':'Clau API configurada'))+'</span></div>';
    const assigned=Object.values(data.roles||{}).filter(r=>r.provider===p.name);
    if(assigned.length){const models=document.createElement('span');models.className='prov-key-state';models.textContent=Array.from(new Set(assigned.map(r=>r.model))).join(', ');row.querySelector('.prov-identity').append(models);}
    const feedback=document.createElement('span');feedback.className='prov-result';feedback.setAttribute('role','status');
    row.querySelector('.prov-identity').append(feedback);
    const tb=document.createElement('button');tb.textContent=en?'Test':'Prova';
    tb.onclick=async()=>{
      tb.disabled=true;feedback.dataset.state='pending';feedback.textContent=en?'Testing…':'Provant…';
      try {
        const msg=await pact('test',{name:p.name});
        feedback.dataset.state=msg.startsWith('error')?'bad':'ok';
        feedback.textContent=msg;sys(msg);activityItem('provider',p.name,msg,feedback.dataset.state);
      } catch(err){feedback.dataset.state='bad';feedback.textContent=err.message;}
      finally{tb.disabled=false;}
    };
    const kb=document.createElement('button');kb.textContent=en?'API key':'Clau';kb.onclick=()=>{
      if(row.nextElementSibling && row.nextElementSibling.classList.contains('prov-key-editor')) return;
      const ed=document.createElement('div'); ed.className='frm prov-key-editor';
      ed.innerHTML='<input type="password" autocomplete="new-password" placeholder="'+(en?'API key or ${VARIABLE}':'API key o ${NOM_VARIABLE}')+'" size="30">'
        +'<button class="primary">'+(en?'Save':'Desa')+'</button><button>'+(en?'Cancel':'Cancel·la')+'</button>'
        +'<span class="faint">'+(en?'Leave empty to clear.':'Deixa-ho buit per esborrar-la.')+'</span>';
      const ki=ed.querySelector('input'), save=ed.querySelector('.primary'), cancel=ed.querySelector('button:not(.primary)');
      cancel.onclick=()=>ed.remove();
      save.onclick=async()=>{save.disabled=true;const msg=await pact('key',{name:p.name,key:ki.value.trim()});if(msg.startsWith('error:')){feedback.dataset.state='bad';feedback.textContent=msg;save.disabled=false;return;}sys(msg);ed.remove();toggleProv(true);refresh();};
      row.after(ed); ki.focus();
    };
    const rb=document.createElement('button');rb.textContent=en?'Delete':'Esborra';rb.className='danger';rb.onclick=async()=>{if(await (globalThis.gregalConfirm||confirm)((en?'Delete ':'Esborrar ')+p.name+'?', {danger:true})){sys(await pact('rm',{name:p.name}));toggleProv(true);}};
    const badge=document.createElement('span');badge.className='prov-badge';badge.setAttribute('aria-hidden','true');
    badge.textContent=p.name.slice(0,1).toUpperCase();
    badge.style.setProperty('--tone',[...p.name].reduce((n,c)=>(n*31+c.charCodeAt(0))%360,7));
    row.prepend(badge);row.append(tb,kb,rb);connections.appendChild(row);
  });
  const f=document.createElement('div');f.className='frm';f.innerHTML='<input id="pn" size="10"><input id="pu" placeholder="http://host:port/v1" size="26" style="flex:1"><input id="pk" type="password" autocomplete="new-password" size="18">';
  const ab=document.createElement('button');ab.textContent=en?'Add provider':'Afegeix provider';ab.className='primary';ab.onclick=async()=>{
    ab.disabled=true;
    try{
      const msg=await pact('add',{name:$('pn').value.trim(),url:$('pu').value.trim(),key:$('pk').value.trim()});
      if(msg.startsWith('error:'))throw new Error(msg);
      sys(msg);await toggleProv(true);refresh();
    }catch(err){recommended.textContent=err.message;recommended.setAttribute('role','alert');}
    finally{ab.disabled=false;}
  };
  f.appendChild(ab);presetForm.after(f);
  f.hidden=true;
  $('pn').placeholder=en?'Connection name':'Nom de la connexió';$('pn').setAttribute('aria-label',$('pn').placeholder);
  $('pu').setAttribute('aria-label',en?'API endpoint':'Endpoint API');$('pk').placeholder=en?'API key or ${VARIABLE}':'Clau API o ${VARIABLE}';$('pk').setAttribute('aria-label',en?'API key':'Clau API');
  presetSelect.onchange=()=>{const custom=presetSelect.value==='__custom';f.hidden=!custom;keyField.hidden=custom;presetButton.hidden=custom;presetButton.disabled=!custom&&!presetSelect.value;const preset=(data.catalog||[]).find(p=>p.name===presetSelect.value);recommended.textContent=preset?(en?'Model: ':'Model: ')+preset.default_model:'';if(custom)$('pn').focus();};
  if(data.providers?.length){
    const add=document.createElement('details');add.className='prov-add';
    const title=document.createElement('summary');title.textContent=presetHint.textContent;
    presetHint.remove();
    add.append(title,presetForm,f);box.append(add);
    connectionsTitle.textContent+=' · '+data.providers.length;
  }else connections.hidden=true;
  const advanced=document.createElement('details');advanced.className='prov-advanced';const summary=document.createElement('summary');summary.textContent=en?'Advanced settings':'Configuració avançada';advanced.append(summary);box.append(advanced);
  const group=(title,node)=>{const section=document.createElement('section');section.className='prov-group';const heading=document.createElement('h3');heading.textContent=title;section.append(heading,node);advanced.append(section);};
  const r2=document.createElement('div');r2.className='frm';const rs=document.createElement('select'),ps=document.createElement('select');
  Object.keys(data.roles||{}).forEach(r=>{const o=document.createElement('option');o.value=r;o.textContent=r;rs.appendChild(o);});
  (data.providers||[]).forEach(p=>{const o=document.createElement('option');o.value=p.name;o.textContent=p.name;ps.appendChild(o);});
  // El model es tria d'una llista (el que el provider anuncia ara), no
  // s'escriu: «altre…» deixa el camp de text per als casos que no hi surten.
  const mi=document.createElement('input');mi.placeholder=en?'Model ID':'Identificador del model';mi.size=18;mi.hidden=true;
  const ms=document.createElement('select');ms.setAttribute('aria-label','model');
  const mnote=document.createElement('span');mnote.className='faint';
  const fillModels=(pre)=>{
    const prov=ps.value; const list=(mdata.models||{})[prov]||[]; const err=(mdata.errors||{})[prov];
    ms.innerHTML='';
    list.forEach(m=>{const o=document.createElement('option');o.value=m;o.textContent=m;ms.appendChild(o);});
    const alt=document.createElement('option');alt.value='__altre';alt.textContent=en?'Custom model…':'Model personalitzat…';ms.appendChild(alt);
    if(pre&&list.includes(pre))ms.value=pre;else if(pre||!list.length)ms.value='__altre';
    mnote.textContent=err?(en?'Models unavailable. Enter a model ID.':'Models no disponibles. Introdueix un identificador.'):(list.length?'':(en?'Enter a model ID.':'Introdueix un identificador.'));
    mi.hidden=ms.value!=='__altre'; mi.value=mi.hidden?ms.value:(pre&&!list.includes(pre)?pre:'');
  };
  ms.onchange=()=>{mi.hidden=ms.value!=='__altre';mi.value=mi.hidden?ms.value:'';if(!mi.hidden)mi.focus();};
  ps.onchange=()=>fillModels();
  const llLabel=document.createElement('label');llLabel.style.cssText='display:flex;align-items:center;gap:6px';
  const llCheck=document.createElement('input');llCheck.type='checkbox';llCheck.style.width='auto';
  const llText=document.createElement('span');llText.textContent=en?'Suitable for long tasks':'Apte per a tasques llargues';
  llLabel.append(llCheck,llText);
  rs.onchange=()=>{const r=(data.roles||{})[rs.value];if(r){ps.value=r.provider;fillModels(r.model);llCheck.checked=!!r.long_run;}};
  let modelsRequested=false;
  advanced.addEventListener('toggle',async()=>{if(!advanced.open||modelsRequested)return;modelsRequested=true;mdata=await api('/api/models').then(r=>r.json()).catch(()=>({models:{},errors:{}}));if(box.contains(advanced))fillModels(mi.value);});
  setTimeout(()=>{if(mi.parentNode&&!ms.parentNode){mi.before(ms,mnote);}rs.onchange();},0);
  const sb=document.createElement('button');sb.textContent=en?'Save model':'Desa el model';sb.onclick=async()=>{sys(await pact('rol',{role:rs.value,provider:ps.value,model:mi.value.trim()}));toggleProv(true);refresh();};
  const lb=document.createElement('button');lb.title=en?'Declare whether this role/model can run long tasks in autonomous mode':'Declara si aquest rol/model pot fer tasques llargues en mode autònom';lb.onclick=async()=>{sys(await pact('long_run',{role:rs.value,long_run:llCheck.checked}));toggleProv(true);refresh();};
  lb.textContent=en?'Save capability':'Desa la capacitat';
  r2.append(field(en?'Role':'Rol',rs),field(en?'Provider':'Proveïdor',ps),mi,llLabel,sb,lb);group(en?'Models by role':'Models per rol',r2);
  const limits=document.createElement('div');limits.className='frm';
  const minutes=document.createElement('input');minutes.type='number';minutes.min='1';minutes.max='10080';minutes.value=String(data.autonomous?.max_minutes||600);minutes.title=en?'Maximum duration in minutes':'Durada màxima en minuts';minutes.setAttribute('aria-label',en?'Maximum autonomous duration in minutes':'Durada màxima autònoma en minuts');
  const toolSteps=document.createElement('input');toolSteps.type='number';toolSteps.min='1';toolSteps.max='10000';toolSteps.value=String(data.autonomous?.max_tool_steps||2000);toolSteps.title=en?'Maximum tool calls per task':'Eines màximes per tasca';toolSteps.setAttribute('aria-label',en?'Maximum tool calls per autonomous task':'Eines màximes per tasca autònoma');
  const limitsSave=document.createElement('button');limitsSave.onclick=async()=>{sys(await pact('autonomous_limits',{max_minutes:Number(minutes.value),max_tool_steps:Number(toolSteps.value)}));toggleProv(true);};
  limitsSave.textContent=en?'Save limits':'Desa els límits';
  limits.append(field(en?'Maximum minutes':'Minuts màxims',minutes),field(en?'Maximum tool calls':'Crides a eines màximes',toolSteps),limitsSave);group(en?'Autonomous limits':'Límits autònoms',limits);
  const rv=document.createElement('div');rv.className='frm';const vs=document.createElement('select');
  ['off','manual','auto','both','strict'].forEach(v=>{const o=document.createElement('option');o.value=v;o.textContent=v;if(v===state.verify)o.selected=true;vs.appendChild(o);});
  const vb=document.createElement('button');vb.textContent=en?'Save':'Desa';vb.onclick=async()=>{const r=await api('/api/verify',{method:'POST',body:JSON.stringify({mode:vs.value})});sys(r.ok?(en?'Reviewer: ':'Revisor: ')+vs.value:'Error: '+await r.text());refresh();};rv.append(field(en?'Review policy':'Política de revisió',vs),vb);group(en?'Review':'Revisió',rv);
  if(!box.open)box.showModal();
}
async function pact(action,extra){const r=await api('/api/providers',{method:'POST',body:JSON.stringify(Object.assign({action},extra))});return r.ok?(await r.json()).msg:('error: '+await r.text());}
// Pont amb els mòduls de app/: la pàgina exposa el mínim que necessiten.
// Dins l'Electron la finestra no té barra de títol del sistema: la capçalera
// fa de barra (arrossegable) i deixa lloc als botons natius (dreta a
// Windows/Linux, esquerra al Mac). Al navegador no canvia res.
if (window.gregalDesktop && window.gregalDesktop.frameless) {
  document.body.classList.add('desktop');
  if (window.gregalDesktop.platform === 'darwin') document.body.classList.add('mac');
}
window.gregal = {
  configureProviders: () => toggleProv(true),
  api, refresh, marcaOffline, sys, activityItem, setView, setMode, nextMode, md, add, onSessionSwitch,
  saveSessionView, restoreSessionView, forgetSessionView,
  attachActiveRun: (active, restored, after, pending) => { if (window.gregalRuns?.attach) doAgent(active.task, { active, restored, after, pending }); },
  toolCard, toolCardDone, stepChips, beginWorkGroup, endWorkGroup, intoWorkGroup, relPath, openFileRef,
  isBusy: () => sending || !!state.agent_busy,
  isSending: () => sending,
  hasOpenLayer: capaOberta,
  ownsTurn: id => runningAgentSessions.has(id),
  hasDraftExtras: id => id === currentSession() ? !!(pendingImgs.length || cua.length) :
    !!(sessionViews.get(id)?.images?.length || sessionViews.get(id)?.queue?.length),
  newChat: novaConversa,
  // Engega l'agent en Actua amb una tasca preparada (el backlog, per exemple).
  async runTask(task) { setView('agent'); await setMode('act'); return doAgent(task); },
  // Quina vista es mira ara: perquè els panells cars (diff, arbre) només
  // es carreguin si els estàs veient.
  viewActual: () => currentView,
  get state() { return state; },
  setComposer(text) { input.value = text || ''; input.dispatchEvent(new Event('input')); setView('agent'); input.focus(); },
  mention(path) { input.value = (input.value ? input.value.replace(/\s*$/, ' ') : '') + '@' + path + ' '; setView('agent'); input.focus(); },
};
refresh();
