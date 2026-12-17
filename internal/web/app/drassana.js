// Drassana (internal/drassana, /api/drassana): seguir el recorregut d'un pla
// peça a peça, aturar-lo, respondre una peça bloquejada i triar quines issues
// del repo ataca. Tota la feina la fa el servidor; aquí només es mira i es
// decideix. Es refresca cada pocs segons mentre la vista és oberta.
const $ = id => document.getElementById(id);
const T = (key, vars) => {
  let s = (window.gregalT ? window.gregalT(key) : '') || key;
  if (vars) for (const k in vars) s = s.replace('{' + k + '}', vars[k]);
  return s;
};
const esc = v => String(v == null ? '' : v).replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;').replace(/"/g, '&quot;');
const api = (path, opts) => window.api(path, opts).then(async r => {
  const j = await r.json().catch(() => ({}));
  if (!r.ok) throw new Error(j.error || ('HTTP ' + r.status));
  return j;
});
const post = body => api('/api/drassana', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });

// Grup visual de cada fase: en curs, esperant, fet, bloquejat o a la cua.
export function phaseGroup(phase) {
  if (phase === 'done') return 'done';
  if (phase === 'blocked') return 'blocked';
  if (phase === 'skipped' || phase === 'queued') return 'queued';
  if (phase === 'ci' || phase === 'merge') return 'wait';
  return 'work';
}

// Quines peces es mostren primer: la que es treballa, les bloquejades, la
// cua i al final les fetes.
export function sortPieces(state) {
  const ps = (state && state.pieces) || [];
  const cur = state && state.current >= 0 ? ps[state.current] : null;
  const rank = p => p === cur ? 0 : ({ blocked: 1, work: 2, wait: 2, queued: 3, done: 4 })[phaseGroup(p.phase)];
  return ps.map((p, i) => ({ p, i })).sort((a, b) => rank(a.p) - rank(b.p) || a.i - b.i).map(x => x.p);
}

const DRAFT = 'gregal_drassana_plan';
const ui = { tab: 'pieces', data: null, issues: null, error: '', timer: null, busy: false };

function draft(v) {
  try {
    if (v === undefined) return localStorage.getItem(DRAFT) || '';
    localStorage.setItem(DRAFT, v);
  } catch (e) { /* sense emmagatzematge: no es recorda */ }
  return '';
}

async function load() {
  try {
    ui.data = await api('/api/drassana');
    ui.error = '';
  } catch (e) {
    ui.error = e.message;
  }
  if (ui.tab === 'issues' && ui.issues === null) await loadIssues();
  render();
  clearTimeout(ui.timer);
  ui.timer = setTimeout(() => { if (!$('drassanaPage')?.hidden) load(); }, 5000);
}

async function loadIssues() {
  try {
    ui.issues = (await api('/api/drassana?issues=1')).issues || [];
  } catch (e) {
    ui.issues = [];
    ui.error = e.message;
  }
}

async function act(body, confirmText) {
  if (confirmText && !await (globalThis.gregalConfirm||confirm)(confirmText)) return;
  ui.busy = true;
  render();
  try {
    await post(body);
    ui.error = '';
    if (body.action === 'attack' || body.action === 'dismiss') ui.issues = null;
  } catch (e) {
    ui.error = e.message;
  }
  ui.busy = false;
  load();
}

function statusBar(st, running) {
  const reason = st.reason ? `<span class="dr-muted">${esc(st.reason)}</span>` : '';
  const btns = [];
  if (st.status === 'running' || st.status === 'waiting') btns.push(`<button class="dr-btn" data-act="pause">${T('drassana.pause')}</button>`);
  if (st.status === 'paused' || st.status === 'waiting' || (st.status === 'running' && !running)) btns.push(`<button class="dr-btn primary" data-act="resume">${T('drassana.resume')}</button>`);
  if (st.status !== 'stopped') btns.push(`<button class="dr-btn danger" data-act="stop">${T('drassana.stop')}</button>`);
  const done = st.pieces.filter(p => p.phase === 'done').length;
  return `<div class="dr-status"><span class="dr-chip" data-s="${esc(st.status)}">${T('drassana.s.' + st.status)}</span>
    <b>${esc(st.plan_title)}</b><span class="dr-muted">${T('drassana.progress', { done, n: st.pieces.length, base: esc(st.base) })}${st.dry_run ? ' · ' + T('drassana.dry') : ''}</span>
    ${reason}<span style="flex:1"></span><div class="dr-btns">${btns.join('')}</div></div>`;
}

function pieceRow(p) {
  const g = phaseGroup(p.phase);
  const meta = [];
  if (p.issue) meta.push(`${T('drassana.issue')} #${p.issue}`);
  if (p.pr) meta.push(p.pr_url ? `<a href="${esc(p.pr_url)}" target="_blank" rel="noopener">PR #${p.pr}</a>` : `PR #${p.pr}`);
  if (p.branch) meta.push(`<code>${esc(p.branch)}</code>`);
  const att = Object.entries(p.attempts || {}).map(([k, v]) => `${k} ${v}`).join(', ');
  if (att) meta.push(T('drassana.attempts', { a: esc(att) }));
  if (p.tolerated && p.tolerated.length) meta.push(T('drassana.tolerated', { t: esc(p.tolerated.join(', ')) }));
  let blocked = '';
  if (p.phase === 'blocked') {
    blocked = `<div class="dr-blocked"><div>${esc(p.blocked)}</div>
      <textarea data-note="${esc(p.piece.key)}" placeholder="${esc(T('drassana.answerPh'))}"></textarea>
      <div class="dr-btns"><button class="dr-btn primary" data-answer="${esc(p.piece.key)}">${T('drassana.answer')}</button>
      <button class="dr-btn" data-skip="${esc(p.piece.key)}">${T('drassana.skip')}</button></div></div>`;
  } else if (g === 'queued' && p.phase !== 'skipped') {
    meta.push(`<button class="dr-btn" data-skip="${esc(p.piece.key)}">${T('drassana.skip')}</button>`);
  }
  return `<div class="dr-row"><span class="dr-key">${esc(p.piece.key)}</span><span class="dr-title">${esc(p.piece.title)}</span>
    <span class="dr-chip" data-p="${g}">${esc(T('drassana.p.' + p.phase))}</span>
    ${meta.length ? `<div class="dr-meta">${meta.join('<span>·</span>')}</div>` : ''}${blocked}</div>`;
}

function issuesView() {
  if (ui.issues === null) return `<p class="dr-muted">${T('drassana.loading')}</p>`;
  if (!ui.issues.length) return `<p class="dr-muted">${T('drassana.noIssues')}</p>`;
  return `<p class="dr-muted">${T('drassana.issuesLead')}</p><div class="dr-list">` + ui.issues.map(is => {
    const labels = (is.labels || []).map(l => `<span class="dr-label">${esc(l)}</span>`).join('');
    const queued = (is.labels || []).includes('drassana:ready');
    const known = is.piece ? `<span class="dr-chip" data-p="${phaseGroup(is.phase)}">${esc(is.piece)} · ${esc(T('drassana.p.' + is.phase))}</span>` : '';
    const btns = is.piece && is.phase !== 'blocked' && is.phase !== 'skipped' ? known
      : `<div class="dr-btns">${queued ? `<span class="dr-muted">${T('drassana.inQueue')}</span>` : `<button class="dr-btn primary" data-attack="${is.number}">${T('drassana.attack')}</button>`}
         <button class="dr-btn" data-dismiss="${is.number}">${T('drassana.dismiss')}</button></div>`;
    return `<div class="dr-row"><span class="dr-key">#${is.number}</span><span class="dr-title">${esc(is.title)}</span>${btns}
      <div class="dr-meta"><div class="dr-labels">${labels}</div></div></div>`;
  }).join('') + '</div>';
}

function planForm(st) {
  return `<div class="dr-plan"><p class="dr-muted">${st ? T('drassana.newPlanLead') : T('drassana.lead')}</p>
    <textarea id="drPlan" spellcheck="false" placeholder="${esc(T('drassana.planPh'))}">${esc(draft())}</textarea>
    <label><input type="checkbox" id="drDry"> ${T('drassana.dryRun')}</label>
    <div class="dr-btns"><button class="dr-btn" id="drValidate">${T('drassana.validate')}</button>
    <button class="dr-btn primary" id="drStart">${T('drassana.start')}</button></div><div id="drPlanMsg"></div></div>`;
}

function render() {
  const page = $('drassanaPage');
  if (!page) return;
  const focus = document.activeElement && page.contains(document.activeElement) && document.activeElement.tagName === 'TEXTAREA';
  if (focus && ui.data) return; // no esborris el que s'escriu
  const d = ui.data || {};
  const st = d.state;
  const open = st && st.status !== 'stopped' && st.pieces.some(p => !['done', 'blocked', 'skipped'].includes(p.phase));
  const tabs = ['pieces', 'issues', 'log', 'plan'];
  let body = '';
  if (ui.tab === 'issues') body = issuesView();
  else if (ui.tab === 'log') body = `<pre class="dr-log">${(d.log || []).map(e => esc(`${new Date(e.at).toLocaleString()}  ${e.piece || ''} ${e.phase || ''}  ${e.text}`)).join('\n') || T('drassana.noLog')}</pre>`;
  else if (ui.tab === 'plan' || !st) body = open ? `<p class="dr-muted">${T('drassana.busy')}</p>` : planForm(st);
  else body = `<div class="dr-list">${sortPieces(st).map(pieceRow).join('')}</div>`;
  page.innerHTML = `<div class="dr">
    <div class="dr-head"><div><h1>${T('drassana.title')}</h1><p class="dr-muted">${esc(d.project || '')} · ${esc(d.forge || '')}</p></div></div>
    ${ui.error ? `<div class="dr-error">${esc(ui.error)}</div>` : ''}
    ${st ? statusBar(st, d.running) : ''}
    <div class="dr-tabs">${tabs.map(t => `<button class="dr-tab${ui.tab === t || (!st && t === 'plan' && ui.tab === 'pieces') ? ' on' : ''}" data-tab="${t}">${T('drassana.tab.' + t)}</button>`).join('')}</div>
    ${body}</div>`;
  wire(page);
}

function wire(page) {
  page.querySelectorAll('[data-tab]').forEach(b => b.onclick = () => {
    ui.tab = b.dataset.tab;
    if (ui.tab === 'issues') { ui.issues = null; loadIssues().then(render); }
    render();
  });
  page.querySelectorAll('[data-act]').forEach(b => b.onclick = () => act({ action: b.dataset.act }, b.dataset.act === 'stop' ? T('drassana.stopConfirm') : ''));
  page.querySelectorAll('[data-answer]').forEach(b => b.onclick = () => {
    const note = page.querySelector(`[data-note="${CSS.escape(b.dataset.answer)}"]`)?.value || '';
    act({ action: 'answer', piece: b.dataset.answer, note });
  });
  page.querySelectorAll('[data-skip]').forEach(b => b.onclick = () => act({ action: 'skip', piece: b.dataset.skip }, T('drassana.skipConfirm')));
  page.querySelectorAll('[data-attack]').forEach(b => b.onclick = () => act({ action: 'attack', issue: Number(b.dataset.attack) }));
  page.querySelectorAll('[data-dismiss]').forEach(b => b.onclick = () => act({ action: 'dismiss', issue: Number(b.dataset.dismiss) }));
  page.querySelectorAll('button').forEach(b => { if (ui.busy && !b.dataset.tab) b.disabled = true; });
  const plan = $('drPlan');
  if (!plan) return;
  plan.oninput = () => draft(plan.value);
  const msg = $('drPlanMsg');
  $('drValidate').onclick = async () => {
    try {
      const r = await post({ action: 'validate', plan: plan.value });
      msg.className = 'dr-muted';
      msg.textContent = T('drassana.valid', { n: r.plan.pieces.length, base: r.plan.base, from: r.plan.from });
    } catch (e) { msg.className = 'dr-error'; msg.textContent = e.message; }
  };
  $('drStart').onclick = async () => {
    try {
      await post({ action: 'start', plan: plan.value, dry_run: $('drDry').checked });
      ui.tab = 'pieces';
      load();
    } catch (e) { msg.className = 'dr-error'; msg.textContent = e.message; }
  };
}

window.gregalDrassana = { load };
