// Equip: el que l'equip d'agents necessita de tu i el que fa.
//   - Crides obertes (/api/v2/calls): decisions, revisions, preguntes i
//     mencions; es responen aquí (una decisió demana una raó).
//   - Objectius de l'equip (/api/v2/equip/*): cada rol a la seva branca.
//   - Ownership (/api/v2/ownership/*): preguntes de defensa per repassar,
//     decisions registrades i el mapa de qui ha escrit cada part.
//   - L'interruptor i la despesa d'avui (/api/v2/team/stop).
// Tot el text que ve del servidor (que pot venir de GitHub) va per
// textContent, mai com a HTML.
import { idioma } from './i18n.js';

const $ = id => document.getElementById(id);
const tx = (ca, en) => (idioma() === 'en' ? en : ca);
const G = () => window.gregal;
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const btn = (label, fn, cls = 'eq-btn') => { const b = el('button', cls, label); b.type = 'button'; b.onclick = fn; return b; };

async function api(path, method = 'GET', body) {
  const opts = { method };
  if (body !== undefined) { opts.headers = { 'Content-Type': 'application/json' }; opts.body = JSON.stringify(body); }
  const r = await G().api(path, opts);
  const text = await r.text();
  let j = {};
  try { j = text ? JSON.parse(text) : {}; } catch (e) { j = { error: text.trim() }; }
  if (!r.ok) throw new Error(j.error || text.trim() || ('HTTP ' + r.status));
  return j;
}

export const STATUS = {
  planning: ['Pactant el contracte', 'Agreeing the contract'], working: ['Treballant', 'Working'],
  waiting: ['T’espera', 'Waiting for you'], done: ['Fet', 'Done'], failed: ['Ha fallat', 'Failed'], stopped: ['Aturat', 'Stopped'],
  idle: ['Pendent', 'Pending'], ready: ['Llest', 'Ready'],
};
export const KIND = {
  decision: ['Decisió', 'Decision'], review: ['Revisió', 'Review'], question: ['Pregunta', 'Question'], mention: ['Menció', 'Mention'],
};
const lab = (map, k) => (map[k] ? tx(map[k][0], map[k][1]) : k);

// safeHref només deixa passar enllaços web; la resta (fitxer:línia,
// equip:<id>…) es mostra com a text.
export function safeHref(link) {
  const s = String(link || '').trim();
  return /^https?:\/\//i.test(s) ? s : '';
}

// needsReason: una decisió es respon amb una raó en una línia.
export const needsReason = call => call && call.kind === 'decision';

// money formata dòlars.
export const money = v => '$' + (Number(v) || 0).toFixed(2);

let pollTimer = null;
let openGoal = '';
let flash = null;

export async function load() {
  const box = $('equipInner');
  if (!box) return;
  if (!box.firstChild) box.replaceChildren(el('p', 'eq-muted', tx('Carregant…', 'Loading…')));
  const [calls, team, goals, due, map] = await Promise.all([
    api('/api/v2/calls').catch(e => ({ error: e.message })),
    api('/api/v2/team/stop').catch(e => ({ error: e.message })),
    api('/api/v2/equip/status').catch(e => ({ error: e.message })),
    api('/api/v2/ownership/questions?due=1').catch(e => ({ error: e.message })),
    api('/api/v2/ownership/map').catch(e => ({ error: e.message })),
  ]);
  render(box, { calls, team, goals, due, map });
  clearTimeout(pollTimer);
  const busy = (goals.running || []).length > 0;
  if (busy) pollTimer = setTimeout(() => { if (G().viewActual() === 'equip') load(); }, 4000);
}

async function act(fn, ok) {
  try { await fn(); flash = ok ? { text: ok } : null; }
  catch (e) { flash = { text: e.message, error: true }; }
  await load();
}

function section(title, lead) {
  const s = el('section', 'eq-section');
  s.append(el('h2', 'eq-h2', title));
  if (lead) s.append(el('p', 'eq-muted', lead));
  return s;
}

function render(box, d) {
  const out = [];
  const head = el('div', 'eq-head');
  const titles = el('div');
  titles.append(el('h1', 'eq-h1', tx('Equip', 'Team')),
    el('p', 'eq-muted', tx('El que l’equip d’agents necessita de tu, el que fa i el que has de poder defensar del projecte.',
      'What the agent team needs from you, what it is doing and what you should be able to defend about the project.')));
  head.append(titles, teamSwitch(d.team));
  out.push(head);
  if (flash) out.push(el('p', flash.error ? 'eq-error' : 'eq-ok', flash.text));
  out.push(callsSection(d.calls), goalsSection(d.goals), ownershipSection(d.due, d.map));
  box.replaceChildren(...out);
}

function teamSwitch(t) {
  const w = el('div', 'eq-switch');
  if (!t || t.error) { w.append(el('span', 'eq-muted', t && t.error)); return w; }
  const b = t.budget || {};
  const limit = b.daily_usd ? ' / ' + money(b.daily_usd) : '';
  if (b.daily_usd || t.spent_today_usd) w.append(el('span', 'eq-spent', tx('Avui ', 'Today ') + money(t.spent_today_usd) + limit));
  if (t.stopped) {
    w.append(el('span', 'eq-badge', tx('Aturat', 'Stopped') + (t.why ? ': ' + t.why : '')),
      btn(tx('Reprèn l’equip', 'Resume the team'), () => act(() => api('/api/v2/team/stop', 'POST', { on: false, why: '' }))));
  } else {
    // L'app d'escriptori (Electron) no té prompt(): el motiu va en un camp.
    const why = el('input', 'eq-input eq-why-input');
    why.placeholder = tx('Per què l’atures? (opcional)', 'Why stop it? (optional)');
    const stop = el('details', 'eq-stop');
    stop.append(el('summary', 'eq-btn', tx('Atura tot l’equip', 'Stop the whole team')), why, btn(tx('Atura', 'Stop'),
      () => act(() => api('/api/v2/team/stop', 'POST', { on: true, why: why.value.trim() }))));
    w.append(stop);
  }
  return w;
}

// --- crides ---
function callsSection(d) {
  const calls = (d && d.calls) || [];
  const s = section(tx('Et necessiten', 'They need you') + (calls.length ? ' · ' + calls.length : ''));
  if (d && d.error) { s.append(el('p', 'eq-error', d.error)); return s; }
  if (!calls.length) { s.append(el('p', 'eq-muted', tx('Cap crida oberta.', 'No open calls.'))); return s; }
  for (const c of calls) s.append(callCard(c));
  return s;
}

function callCard(c) {
  const card = el('article', 'eq-card');
  card.dataset.kind = c.kind || '';
  const top = el('div', 'eq-card-top');
  top.append(el('span', 'eq-kind', lab(KIND, c.kind)), el('span', 'eq-muted', (c.from || '') + (c.to ? ' → ' + c.to : '')));
  if (c.urgent) top.append(el('span', 'eq-badge', tx('urgent', 'urgent')));
  card.append(top, el('p', 'eq-why', c.why || ''));
  if (c.link) {
    const href = safeHref(c.link);
    if (href) { const a = el('a', 'eq-link', c.link); a.href = href; a.target = '_blank'; a.rel = 'noopener noreferrer'; card.append(a); }
    else card.append(el('code', 'eq-ref', c.link));
  }
  const reason = el('input', 'eq-input');
  reason.placeholder = needsReason(c) ? tx('Per què? (una línia, cal)', 'Why? (one line, required)') : tx('Per què? (opcional)', 'Why? (optional)');
  const err = el('p', 'eq-error'); err.hidden = true;
  const send = answer => {
    if (needsReason(c) && !reason.value.trim()) { err.textContent = tx('Una decisió necessita una raó.', 'A decision needs a reason.'); err.hidden = false; reason.focus(); return; }
    act(() => api('/api/v2/calls/answer', 'POST', { id: c.id, answer, reason: reason.value.trim() }), tx('Resposta enviada.', 'Answer sent.'));
  };
  const opts = el('div', 'eq-opts');
  for (const o of c.options || []) {
    const b = btn(o.label, () => send(o.label), 'eq-btn primary');
    if (o.tradeoff) b.title = o.tradeoff;
    opts.append(b);
  }
  const free = el('input', 'eq-input');
  free.placeholder = (c.options || []).length ? tx('O una altra resposta…', 'Or another answer…') : tx('La teva resposta…', 'Your answer…');
  free.onkeydown = e => { if (e.key === 'Enter' && free.value.trim()) send(free.value.trim()); };
  opts.append(free, btn(tx('Envia', 'Send'), () => { if (free.value.trim()) send(free.value.trim()); }),
    btn(tx('Descarta', 'Dismiss'), () => act(() => api('/api/v2/calls/answer', 'POST', { id: c.id, dismiss: true }))));
  card.append(opts, reason, err);
  for (const o of c.options || []) if (o.tradeoff) card.append(el('p', 'eq-muted eq-tradeoff', o.label + ': ' + o.tradeoff));
  return card;
}

// --- objectius de l'equip ---
function goalsSection(d) {
  const s = section(tx('Objectius de l’equip', 'Team goals'),
    tx('Cada rol treballa a la seva branca (gregal/eq-…) i el resultat queda a la branca de l’objectiu; la teva branca no es toca.',
      'Each role works on its own branch (gregal/eq-…) and the result lands on the goal branch; your branch is never touched.'));
  const form = el('div', 'eq-new');
  const goal = el('textarea', 'eq-input');
  goal.rows = 2;
  goal.placeholder = tx('Què ha d’aconseguir l’equip?', 'What should the team achieve?');
  form.append(goal, btn(tx('Posa l’equip a treballar', 'Put the team to work'), () => {
    const g = goal.value.trim();
    if (!g) return;
    act(() => api('/api/v2/equip/start', 'POST', { goal: g }), tx('L’equip està pactant el contracte.', 'The team is agreeing the contract.'));
  }, 'eq-btn primary'));
  s.append(form);
  if (d && d.error) { s.append(el('p', 'eq-error', d.error)); return s; }
  const goals = (d && d.goals) || [];
  const running = new Set((d && d.running) || []);
  if (!goals.length) s.append(el('p', 'eq-muted', tx('Encara cap objectiu en aquest projecte.', 'No goals in this project yet.')));
  for (const g of goals) s.append(goalRow(g, running.has(g.id)));
  return s;
}

function goalRow(g, running) {
  const row = el('article', 'eq-card eq-goal');
  row.dataset.status = g.status;
  const top = el('button', 'eq-goal-top');
  top.type = 'button';
  const crit = (g.contract && g.contract.criteria) || [];
  top.append(el('span', 'eq-status', lab(STATUS, g.status) + (running ? ' ·' : '')), el('span', 'eq-goal-title', firstLine(g.goal)),
    el('span', 'eq-muted', tx('volta ', 'round ') + (g.round || 0) + ' · ' + (g.met || []).length + '/' + crit.length + ' · ' + money(g.cost_usd)));
  top.onclick = () => { openGoal = openGoal === g.id ? '' : g.id; load(); };
  row.append(top);
  if (openGoal === g.id) row.append(goalDetail(g, running));
  return row;
}

export function firstLine(s) {
  const l = String(s || '').trim().split('\n')[0];
  return l.length > 110 ? l.slice(0, 110) + '…' : l;
}

function goalDetail(g, running) {
  const box = el('div', 'eq-detail');
  box.append(el('p', 'eq-muted', tx('Branca: ', 'Branch: ') + g.branch + (g.why ? ' · ' + g.why : '')));
  const crit = (g.contract && g.contract.criteria) || [];
  const met = new Set(g.met || []);
  if (crit.length) {
    const ul = el('ul', 'eq-crit');
    crit.forEach((c, i) => { const li = el('li', met.has(i) ? 'met' : '', (met.has(i) ? '✓ ' : '○ ') + c); ul.append(li); });
    box.append(el('h3', 'eq-h3', tx('Criteris', 'Criteria')), ul);
  }
  if ((g.lots || []).length) {
    box.append(el('h3', 'eq-h3', tx('Rols', 'Roles')));
    for (const l of g.lots) {
      const lot = (g.contract.lots || []).find(x => x.role === l.role) || {};
      const c = el('div', 'eq-lot');
      c.dataset.status = l.status;
      c.append(el('b', '', l.role), el('span', 'eq-status', lab(STATUS, l.status)), el('span', 'eq-muted', (lot.zone || []).join(', ')));
      if (lot.task) c.append(el('p', '', lot.task));
      if (l.summary) c.append(el('p', 'eq-muted eq-pre', l.summary));
      for (const o of l.open || []) c.append(el('p', 'eq-open', '• ' + o));
      box.append(c);
    }
  }
  if ((g.checks || []).length) {
    box.append(el('h3', 'eq-h3', tx('Comprovacions', 'Checks')));
    for (const c of g.checks) box.append(el('p', c.ok ? 'eq-ok' : 'eq-error', (c.ok ? '✓ ' : '✗ ') + c.command));
  }
  const acts = el('div', 'eq-opts');
  if (running) acts.append(btn(tx('Atura', 'Stop'), () => act(() => api('/api/v2/equip/stop', 'POST', { id: g.id }))));
  else if (g.status !== 'done') acts.append(btn(tx('Reprèn', 'Resume'), () => act(() => api('/api/v2/equip/resume', 'POST', { id: g.id }), tx('L’equip continua.', 'The team continues.')), 'eq-btn primary'));
  box.append(acts);
  api('/api/v2/equip/status?id=' + encodeURIComponent(g.id)).then(j => {
    const log = ((j.goal && j.goal.log) || []).slice(-20);
    if (!log.length) return;
    const pre = el('div', 'eq-log');
    for (const ev of log) pre.append(el('div', '', '[' + ev.who + '] ' + ev.text));
    box.append(el('h3', 'eq-h3', tx('Darrers passos', 'Latest steps')), pre);
  }).catch(() => {});
  return box;
}

// --- ownership ---
function ownershipSection(due, map) {
  const s = section(tx('El projecte és teu', 'You own the project'),
    tx('Preguntes per poder explicar per què cada part és com és, les decisions que has pres i quina part del codi has escrit tu.',
      'Questions so you can explain why each part is the way it is, the decisions you took and which part of the code you wrote.'));
  const qs = (due && due.questions) || [];
  const gen = btn(tx('Pregunta’m sobre els canvis sense commit', 'Quiz me on the uncommitted changes'),
    () => act(() => api('/api/v2/ownership/questions', 'POST', {}), tx('Preguntes noves a punt.', 'New questions ready.')));
  s.append(el('h3', 'eq-h3', tx('Per repassar', 'To review') + (qs.length ? ' · ' + qs.length : '')));
  if (due && due.error) s.append(el('p', 'eq-error', due.error));
  else if (!qs.length) s.append(el('p', 'eq-muted', tx('Res per repassar avui.', 'Nothing to review today.')));
  for (const q of qs) s.append(questionCard(q));
  s.append(gen);
  if (map && !map.error) s.append(...theoryMap(map));
  return s;
}

function questionCard(q) {
  const c = el('article', 'eq-card');
  c.append(el('p', 'eq-why', q.text), el('p', 'eq-muted', [q.file, q.adr].filter(Boolean).join(' · ')));
  const a = el('textarea', 'eq-input');
  a.rows = 2;
  a.placeholder = tx('Respon amb les teves paraules…', 'Answer in your own words…');
  const res = el('p', 'eq-muted');
  c.append(a, btn(tx('Comprova', 'Check'), async () => {
    if (!a.value.trim()) return;
    try {
      const g = await api('/api/v2/ownership/answer', 'POST', { id: q.id, answer: a.value.trim() });
      res.className = g.correct ? 'eq-ok' : 'eq-error';
      res.textContent = (g.correct ? '✓ ' : '✗ ') + (g.feedback || '') + (g.expected ? ' — ' + g.expected : '');
    } catch (e) { res.className = 'eq-error'; res.textContent = e.message; }
  }, 'eq-btn primary'), res);
  return c;
}

export function sharePct(v) { return Math.round((Number(v) || 0) * 100) + '%'; }

function theoryMap(d) {
  const out = [];
  const mods = ((d.map && d.map.modules) || []).filter(m => m.lines > 0);
  if (mods.length) {
    out.push(el('h3', 'eq-h3', tx('Qui ha escrit cada part', 'Who wrote each part')));
    const t = el('table', 'eq-table');
    const hr = el('tr');
    for (const h of [tx('Mòdul', 'Module'), tx('Teu', 'Yours'), tx('Agent', 'Agent'), tx('Decisions', 'Decisions'), tx('Preguntes', 'Questions')]) hr.append(el('th', '', h));
    t.append(hr);
    for (const m of mods) {
      const tr = el('tr');
      tr.append(el('td', '', m.name === '.' ? tx('Arrel del projecte', 'Project root') : m.name), el('td', '', sharePct(m.user_share)), el('td', '', sharePct(m.agent_share)),
        el('td', '', String((m.adrs || []).length)), el('td', '', m.questions ? m.due_questions + '/' + m.questions : '—'));
      t.append(tr);
    }
    out.push(t);
  }
  if (d.map && d.map.note) out.push(el('p', 'eq-muted', d.map.note));
  const adrs = d.decisions || [];
  if (adrs.length) {
    out.push(el('h3', 'eq-h3', tx('Decisions registrades', 'Recorded decisions')));
    for (const a of adrs.slice(-12).reverse()) {
      const p = el('p', a.provisional ? 'eq-open' : '');
      p.textContent = a.title + ' → ' + a.chosen + (a.reason ? ' (' + a.reason + ')' : '') + (a.provisional ? tx(' · provisional', ' · provisional') : '');
      out.push(p);
    }
  }
  return out;
}

window.gregalEquip = { load };
