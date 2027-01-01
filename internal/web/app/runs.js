// Client de la cua v2. El camí només s'activa quan el servidor anuncia
// interaccions estructurades: els events durables antics conserven el text de
// approve/question, però no la clau ni les opcions que calen per respondre.
const G = () => window.gregal;

const html = value => String(value == null ? '' : value)
  .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  .replace(/"/g, '&quot;').replace(/'/g, '&#39;');

function commandFromArgs(args) {
  if (args && typeof args === 'object') return args;
  if (typeof args !== 'string') return {};
  try { return JSON.parse(args); } catch (e) { return {}; }
}

// Label only direct checks. Pipelines, compound commands and detached
// processes can succeed independently of the test/build step. Never decide
// success from output text, and don't copy arbitrary shell arguments here.
function directCheck(args) {
  const cmd = String(commandFromArgs(args).command || '').trim();
  if (/[;&|\x60<>\r\n]|\$\(/.test(cmd)) return '';
  const match = /^(?:go (?:test|build|vet)|node --test|(?:npm|pnpm|yarn|bun) (?:run )?(?:test|build|lint|check|typecheck)|cargo (?:test|build|check|clippy)|(?:uv run |python3? -m )?(?:pytest|unittest|ruff check)|(?:npx )?(?:vitest|jest|eslint|tsc|playwright test)|dotnet (?:test|build)|(?:\.\/)?gradlew? (?:test|build|check)|mvn (?:test|verify)|make (?:test|check))(?=\s|$)/i.exec(cmd);
  return match ? match[0] : '';
}

function processExit(value) {
  return typeof value === 'number' && Number.isSafeInteger(value) ? value :
    typeof value === 'string' && /^-?\d+$/.test(value) ? Number(value) : null;
}

// Les eines que creen o editen documents (Word, Excel, PowerPoint, PDF):
// el fitxer també és un lliurable del torn i surt com a targeta.
const DOC_TOOLS = ['office_create', 'office_edit', 'pdf_create', 'pdf_edit'];
export function createSummary(session = window.gregalSession || 'default') {
  const writes = new Set(), pendingWrites = [], commands = [];
  const checks = [], checkpoints = [];
  const seenCheckpoints = new Set();
  let status = 'completed', rendered = false;
  function record(ev, data) {
    const d = data || {};
    if (ev === 'tool_call') {
      const name = String(d.name || '').toLowerCase();
      if (name === 'bash') commands.push({ id:d.id, label:directCheck(d.args) });
      if (['write', 'edit', 'patch', 'local_art', ...DOC_TOOLS].includes(name)) {
        const args = commandFromArgs(d.args);
        const paths = [args.path, args.file, ...(Array.isArray(args.paths) ? args.paths : [])]
          .filter(p => typeof p === 'string' && p.trim());
        pendingWrites.push({ id:d.id, name, paths });
      }
    } else if (ev === 'tool_result') {
      const name = String(d.name || '').toLowerCase();
      const sameCall = p => !d.id || !p.id || p.id === d.id;
      if (name === 'bash') {
        const index = commands.findIndex(sameCall);
        const command = index < 0 ? null : commands.splice(index,1)[0].label;
        const code = processExit(d.exit_code);
        if (command && code !== null) checks.push({ command, code, ok:code === 0, failed:code !== 0, output:String(d.output || '') });
      }
      const pending = pendingWrites.findIndex(p => p.name === name && sameCall(p));
      if (pending >= 0) {
        const [entry] = pendingWrites.splice(pending, 1);
        const output = String(d.output || '').trim();
        const succeeded = entry.name === 'local_art' ? /^Local artwork saved to /.test(output)
          : entry.name === 'write' ? /^escrit\s/i.test(output)
          : entry.name === 'edit' ? /^edit aplicat a\s/i.test(output)
            : DOC_TOOLS.includes(entry.name) ? !!output && !/^(error|err:|no s'ha|no es pot)/i.test(output)
              : /^patch aplicat a\s/i.test(output);
        if (succeeded) entry.paths.forEach(p => writes.add(p));
      }
    } else if (ev === 'autonomous_checkpoint') {
      // SSE reconnexions i fallback a polling poden tornar a lliurar el mateix
      // event; l'id durable evita comptar-lo dues vegades al resum.
      const eventId = d._eventId;
      if (eventId != null && seenCheckpoints.has(String(eventId))) return;
      if (eventId != null) seenCheckpoints.add(String(eventId));
      const list = Array.isArray(d.checks) ? d.checks : [];
      list.forEach(c => {
        const validCode = c && typeof c.code === 'number' && Number.isFinite(c.code);
        checks.push({ command: String(c && c.command || ''), ok: validCode && c.code === 0, failed: validCode && c.code !== 0 });
      });
      checkpoints.push({ number: d.number, review: String(d.review || '') });
    } else if (ev === 'error') status = 'interrupted';
    else if (ev === 'status' && /cancel·lat|cancelled/i.test(String(d.message || ''))) status = 'cancelled';
  }
  function render(options) {
    if (rendered || typeof window === 'undefined' || session !== (window.gregalSession || 'default')) return null;
    if (!writes.size && !checks.length && !checkpoints.length) return null;
    rendered = true;
    const opts = options || {};
    if (opts.status) status = opts.status === 'failed' ? 'interrupted' : opts.status;
    if (status === 'completed' && checks.some(c => c.failed)) status = 'needsReview';
    if (status === 'completed' && checks.some(c => !c.ok)) status = 'unverified';
    const files = Array.from(writes).sort();
    const rows = [];
    if (files.length) {
      rows.push('<div class="run-summary-section">' + T('run.summary.files') + ' <span class="run-summary-pill">' + files.length + '</span></div>');
      // Ruta relativa al projecte (la sencera al tooltip); clic: el seu diff
      // a Canvis o, si no n'hi ha (fora de git), el fitxer a la subfinestra.
      const rel = p => (G()?.relPath ? G().relPath(p) : p);
      // Cada fitxer és una targeta (tipus, nom i carpeta), com un lliurable.
      const card = p => {
        const r = String(rel(p)), cut = r.lastIndexOf('/'), name = r.slice(cut + 1), dir = cut > 0 ? r.slice(0, cut) : '';
        const ext = ((/\.([a-z0-9]+)$/i.exec(name) || [])[1] || '').toLowerCase().slice(0, 4);
        return '<button type="button" class="run-summary-file" data-path="' + html(p) + '" title="' + html(p) + '"><span class="rsf-ext" data-ext="' + html(ext) + '">' + html(ext || '·') +
          '</span><span class="rsf-name">' + html(name) + '</span>' + (dir ? '<span class="rsf-dir">' + html(dir) + '</span>' : '') + '</button>';
      };
      files.slice(0, 8).forEach(p => rows.push('<div class="run-summary-row">' + card(p) + '</div>'));
    }
    if (checks.length) {
      rows.push('<div class="run-summary-section">' + T('run.summary.checks') + '</div>');
      checks.slice(-8).forEach(c => {
        const state = c.ok ? 'ok' : c.failed ? 'failed' : 'unknown';
        const cls = c.ok ? 'is-ok' : c.failed ? 'is-failed' : 'is-muted';
        const command = '<code>' + html(c.command || T('run.summary.checks')) + '</code>';
        const result = '<span class="run-summary-pill ' + cls + '">' + html(T('run.summary.' + state)) + '</span>';
        const exit = c.code == null ? '' : '<small>exit ' + c.code + '</small>';
        const body = command + exit + result;
        rows.push(c.output
          ? '<details class="run-check"><summary>' + body + '</summary><pre>' + html(c.output.slice(0,3001)) + '</pre></details>'
          : '<div class="run-summary-row run-check">' + body + '</div>');
      });
    }
    if (checkpoints.length) {
      const latest = checkpoints[checkpoints.length - 1];
      rows.push('<div class="run-summary-row"><span>' + T('run.summary.checkpoints') + '</span><span class="run-summary-pill">' + checkpoints.length + '</span></div>');
      if (latest.review) rows.push('<div class="run-summary-row run-summary-muted">' + T('run.summary.review') + ': ' + html(latest.review) + '</div>');
    }
    const actionMarkup = files.length ? '<div class="run-summary-actions"><button type="button" class="run-summary-action">' + html(T('run.summary.changes')) + '</button></div>' : '';
    const card = G()?.add?.('t', '', '<section class="run-summary" data-outcome="' + html(status) + '" aria-label="' + html(T('run.summary.title')) + '"><div class="run-summary-title">' + html(T('run.summary.' + status)) + '</div>' + rows.join('') + actionMarkup + '</section>');
    const root = card && (card.querySelector ? card : card.el || card.node);
    root?.querySelectorAll?.('details.run-check').forEach(check => {
      check.addEventListener('toggle', () => {
        if (check.open && check.isConnected) check.scrollIntoView({block:'nearest'});
      });
    });
    const actionBar = root?.querySelector?.('.run-summary-actions');
    const buttons = actionBar?.querySelectorAll?.('button');
    if (buttons && buttons[0]) buttons[0].onclick = () => G()?.setView?.('canvis');
    root?.querySelectorAll?.('.run-summary-file').forEach(b => {
      // Un document o una imatge s'obre a la subfinestra (el diff d'un binari
      // no diu res); el codi, al seu diff a Canvis.
      const visual = /\.(docx|xlsx|xlsm|pptx|png|jpe?g|gif|webp|svg)$/i.test(b.dataset.path || '');
      b.onclick = () => (G()?.openFileRef ? G().openFileRef(b.dataset.path, { diff: !visual }) : G()?.setView?.('canvis'));
    });
    return card;
  }
  return { record, render };
}

function T(key, fallback) {
  try { return window.gregalT?.(key) || fallback || key; } catch (e) { return fallback || key; }
}

let healthPromise = null;

function routeUnavailable(status) {
  return status === 404 || status === 405 || status === 501;
}

function errorFor(resp, body) {
  const e = new Error(body || ('HTTP ' + resp.status));
  e.status = resp.status;
  e.routeUnavailable = routeUnavailable(resp.status);
  return e;
}

function key() {
  try { if (crypto.randomUUID) return crypto.randomUUID(); } catch (e) {}
  return 'web-' + Date.now().toString(36) + '-' + Math.random().toString(36).slice(2);
}

async function capabilities() {
  if (!healthPromise) {
    healthPromise = G().api('/api/health').then(async r => {
      if (!r.ok) throw errorFor(r, await r.text());
      const d = await r.json();
      return d && d.capabilities || {};
    }).catch(e => {
      healthPromise = null;
      return {};
    });
  }
  return healthPromise;
}

export function canUseV2(caps) {
  return !!(caps.runs && caps.durable_events && (caps.event_stream || caps.events) && caps.interactive_events);
}

function sessionHeaders(session) {
  return { 'X-Gregal-Session': session };
}

// true: stopped. false: already inactive. null: no confirmation.
export async function cancelOutcome(response) {
  if (!response || !response.ok) return null;
  const body = await response.json().catch(() => null);
  return typeof body?.cancelled === 'boolean' ? body.cancelled : null;
}

async function sendCancel(id, session) {
  if (!id) return false;
  const request = deadline(new AbortController().signal, 10000);
  try {
    return await cancelOutcome(await G().api('/api/v2/runs/' + encodeURIComponent(id) + '/cancel', {
      method: 'POST', body: '{}', headers: sessionHeaders(session), signal:request.signal,
    }));
  } catch (e) { return null; }
  finally { request.close(); }
}

export function parseFrame(frame) {
  let name = '', data = '';
  frame.split('\n').forEach(line => {
    if (line.startsWith('event:')) name = line.slice(6).trim();
    else if (line.startsWith('data:')) data += line.slice(5).trim();
  });
  if (!data) return null;
  try { return { name, data: JSON.parse(data) }; } catch (e) { return null; }
}

// El backend pot transportar el payload en un camp específic (payload/data),
// com a objecte d'interacció, o dins de text per compatibilitat. Acceptem les
// tres formes perquè una reconnexió no faci perdre un diàleg pendent.
export function structuredPayload(e) {
  const candidates = [e && e.payload, e && e.data, e && e.details, e && e.interaction, e && e.meta];
  for (const candidate of candidates) {
    let value = candidate;
    if (typeof value === 'string') { try { value = JSON.parse(value); } catch (x) { continue; } }
    if (value && typeof value === 'object') {
      const nested = value.payload || value.interaction || value.data;
      if (nested && typeof nested === 'object' && nested.key) value = nested;
      const key = value.key || value.approval_key || value.question_key;
      if (key) {
        const out = Object.assign({}, value, { key });
        if (!out.options && out.choices) out.options = out.choices;
        if (!out.query && out.question) out.query = out.question;
        return out;
      }
    }
  }
  if (e && (e.key || e.approval_key || e.question_key)) {
    return Object.assign({}, e, { key: e.key || e.approval_key || e.question_key });
  }
  if (typeof (e && e.text) === 'string') {
    try {
      const parsed = JSON.parse(e.text);
      if (parsed) return structuredPayload(parsed);
    } catch (x) {}
  }
  return null;
}

// fields torna el payload estructurat d'un event (objecte o JSON en text), o
// {} si no n'hi ha: els events antics només duien text.
function fields(e) {
  let p = e && e.payload;
  if (typeof p === 'string') { try { p = JSON.parse(p); } catch (x) { p = null; } }
  return p && typeof p === 'object' ? p : {};
}

function checkpointFields(e) {
  const payload = fields(e);
  if (Object.keys(payload).length) return payload;
  // Compatibilitat amb events antics: només fem servir text si és un objecte
  // JSON complet, mai un text de presentació potencialment retallat.
  if (typeof e?.text === 'string') {
    try {
      const parsed = JSON.parse(e.text);
      if (parsed && typeof parsed === 'object' && !Array.isArray(parsed)) return parsed;
    } catch (x) {}
  }
  return {};
}

// Measure work with server dates. Replaying a turn after a disconnected night
// should show exactly the same duration as watching it live.
export function createRunClock(active, events = []) {
  let start = Date.parse(active?.started_at || ''), end = 0, waiting = 0, waited = 0, last = 0;
  function observe(e) {
    if (!e || (active?.id && Number(e.run_id) !== Number(active.id))) return;
    if (e.id > 0 && e.id <= last) return;
    if (e.id > last) last = Number(e.id);
    if (!e.at || !/^(?:run_|approve_|question_|done$|error$)/.test(e.kind)) return;
    const at = Date.parse(e.at);
    if (!(at > 0)) return;
    switch (e.kind) {
      case 'run_started': start = at; break;
      case 'question_request': case 'approve_request':
        if (!waiting) waiting = at;
        break;
      case 'question_timeout': case 'approve_timeout': case 'approve_resolved': case 'question_resolved':
        if (waiting >= start && start > 0 && at >= waiting) waited += at - waiting;
        waiting = 0;
        break;
      case 'done': case 'error': case 'run_completed': case 'run_cancelled': case 'run_failed':
        end = at;
        break;
    }
  }
  events.forEach(observe);
  return {
    observe,
    summary() {
      if (!(start > 0 && end >= start)) return null;
      const waitMs = Math.min(end - start, waited + (waiting >= start && waiting <= end ? end - waiting : 0));
      return { ms: end - start - waitMs, waitMs };
    },
  };
}

export function durableToAgent(e, onEvent) {
  if (!e || !e.kind) return false;
  onEvent.clock?.observe(e);
  const d = e;
  // La versió actual pot posar el payload en camps nous o dins de text JSON;
  // acceptem les dues formes perquè també funcioni després d'una reconnexió.
  if (e.kind === 'approve_request' || e.kind === 'question_request') {
    const payload = structuredPayload(e);
    if (!payload || !payload.key) {
      const err = new Error(T('run.err.payload', 'The server sent no structured data for this interaction'));
      err.code = 'INTERACTION_PAYLOAD_MISSING';
      throw err;
    }
    onEvent(e.kind, payload);
    return false;
  }
  if (['approve_resolved','question_resolved','approve_timeout','question_timeout'].includes(e.kind)) {
    onEvent(e.kind, checkpointFields(e));
    return false;
  }
  if (e.kind === 'text') onEvent('assistant', { text: e.text || '' });
  else if (e.kind === 'token') onEvent('token', { text: e.text || '' });
  else if (e.kind === 'done') onEvent('done', { reply: e.text || '' });
  else if (e.kind === 'error') onEvent('error', { message: e.text || 'Error' });
  else if (e.kind === 'verify') onEvent('verify', { verdict: e.text || '' });
  else if (e.kind === 'visual_checkpoint') {
    const {visual, visual_kind} = fields(e);
    if (visual && visual_kind) onEvent(e.kind, {visual, visual_kind});
  }
  else if (e.kind === 'tool_call' || e.kind === 'tool_result') {
    const data = fields(e);
    const tool = { name:data.name || e.text || T('actk.tool', 'tool'), ...(data.id ? {id:data.id} : {}) };
    if (e.kind === 'tool_call') tool.args = data.args || '';
    else {
      tool.output = data.output || '';
      if (data.visual && data.visual_kind) {
        tool.visual = data.visual;
        tool.visual_kind = data.visual_kind;
        if (data.visual_kind === 'art' && data.name === 'local_art' && data.visual_asset) tool.visual_asset = data.visual_asset;
        if (['page','browser','android'].includes(data.visual_kind) && data.visual_second) tool.visual_second = data.visual_second;
      }
      const code = processExit(data.exit_code);
      if (code !== null) tool.exit_code = code;
    }
    onEvent(e.kind, tool);
  }
  else if (e.kind === 'autonomous_checkpoint') {
    const payload = checkpointFields(e);
    const validNumber = typeof payload.number === 'number' && Number.isFinite(payload.number);
    const validChecks = Array.isArray(payload.checks) && payload.checks.length > 0;
    const validReview = typeof payload.review === 'string' && payload.review.trim() !== '';
    if (!validNumber && !validChecks && !validReview) return false;
    onEvent('autonomous_checkpoint', {
      number: payload.number,
      checks: Array.isArray(payload.checks) ? payload.checks : [],
      review: payload.review,
      _eventId: e.id,
    });
  }
  else if (e.kind === 'thinking') onEvent('thinking', { text: fields(e).text || e.text || '' });
  else if (e.kind === 'progress') onEvent('progress', fields(e));
  // Velocitat de cada crida al model (pp/tg), per a la barra del torn.
  else if (e.kind === 'speed') onEvent('speed', checkpointFields(e));
  else if (e.kind === 'steps_exhausted') onEvent(e.kind, checkpointFields(e));
  // Missatges escrits mentre el torn treballava (POST /api/steer).
  else if (e.kind === 'steer') onEvent('steer', { text: e.text || '' });
  else if (e.kind === 'steer_restart') onEvent('steer_restart', {});
  else if (e.kind === 'steer_unread') {
    let texts = [];
    try { texts = JSON.parse(e.text || '{}').texts || []; } catch (x) {}
    onEvent('steer_unread', { texts });
  }
  else if (e.kind === 'blocked') onEvent('blocked', { reason: fields(e).reason || e.text || '', ...(fields(e).id ? {id:fields(e).id} : {}) });
  else if (e.kind === 'review') onEvent('review', fields(e));
  else if (e.kind === 'bet') onEvent('bet', fields(e));
  // El mode objectiu ha desat una tasca al backlog: la targeta del xat.
  else if (e.kind === 'backlog_item') onEvent('backlog_item', checkpointFields(e));
  // L'agent ha escrit un document viu: el panell lateral l'obre (docs-panel.js).
  else if (e.kind === 'doc_changed') onEvent('doc_changed', fields(e));
  else if (e.kind === 'run_failed') onEvent('error', { message: e.text || T('run.failed', 'The turn failed') });
  // El resum reconeix «cancel·lat» i «cancelled»: totes dues traduccions hi casen.
  else if (e.kind === 'run_cancelled') onEvent('status', { message: T('run.summary.cancelled', 'Turn cancelled') });
  return e.kind === 'run_completed' || e.kind === 'run_failed' || e.kind === 'run_cancelled';
}

// Bound individual network reads, never the duration of a model or tool.
// The event service sends a heartbeat every 15 s, including during approvals.
function deadline(parent, ms) {
  const request = new AbortController();
  const abort = () => request.abort();
  let timer;
  const reset = () => { clearTimeout(timer); timer = setTimeout(abort, ms); };
  if (parent.aborted) abort();
  else parent.addEventListener('abort', abort, { once: true });
  reset();
  return { signal: request.signal, reset, close() {
    clearTimeout(timer);
    parent.removeEventListener('abort', abort);
  } };
}

function wait(signal, ms) {
  if (signal.aborted) return Promise.resolve();
  return new Promise(resolve => {
    const done = () => { clearTimeout(timer); signal.removeEventListener('abort', done); resolve(); };
    const timer = setTimeout(done, ms);
    signal.addEventListener('abort', done, { once: true });
  });
}

async function requestJSON(url, session, ctrl, options = {}, timeout = 15000) {
  const request = deadline(ctrl.signal, timeout);
  try {
    const r = await G().api(url, { ...options, signal: request.signal, headers: sessionHeaders(session) });
    if (!r.ok) throw errorFor(r, await r.text());
    return await r.json();
  } finally { request.close(); }
}

async function consumeStream(id, session, after, ctrl, onEvent, onCursor) {
  const request = deadline(ctrl.signal, 45000);
  let reader;
  try {
    const r = await G().api('/api/v2/events/stream?after=' + after + '&limit=100', { signal: request.signal, headers: sessionHeaders(session) });
    if (!r.ok) throw errorFor(r, await r.text());
    if (!r.body?.getReader) throw new Error(T('run.err.stream', 'Event stream unavailable'));
    reader = r.body.getReader();
    const dec = new TextDecoder();
    let buf = '';
    while (!ctrl.signal.aborted) {
      const x = await reader.read();
      if (x.done) break;
      request.reset();
      buf = (buf + dec.decode(x.value, { stream: true })).replace(/\r\n/g, '\n');
      let at;
      while ((at = buf.indexOf('\n\n')) >= 0) {
        const frame = buf.slice(0, at); buf = buf.slice(at + 2);
        if (!/^data:/m.test(frame)) continue;
        const event = parseFrame(frame)?.data;
        // Never advance beyond corrupt data. Recover from the last delivered ID.
        const cursor = Number(event?.id);
        if (!event?.kind || (event.id != null && (!Number.isSafeInteger(cursor) || cursor <= 0))) throw new Error(T('run.err.stream'));
        if (cursor <= after) continue;
        const finished = Number(event.run_id) === Number(id) && durableToAgent(event, onEvent);
        if (Number.isFinite(cursor)) onCursor(after = cursor);
        if (finished) return;
      }
    }
    if (!ctrl.signal.aborted) throw new Error(T('run.err.stream'));
  } finally {
    request.close();
    try { await reader?.cancel?.(); } catch (e) {}
    reader?.releaseLock?.();
  }
}

async function consumePolling(id, session, after, ctrl, onEvent, onCursor) {
  let idle = 0, terminal = false;
  while (!ctrl.signal.aborted) {
    const page = await requestJSON('/api/v2/events?after=' + after + '&limit=100&run_id=' + id, session, ctrl);
    const events = Array.isArray(page.events) ? page.events : [];
    for (const e of events) {
      const cursor = Number(e.id);
      if (cursor && cursor <= after) continue;
      const finished = Number(e.run_id) === Number(id) && durableToAgent(e, onEvent);
      if (cursor) onCursor(after = cursor);
      if (finished) return;
    }
    if (Number(page.next) > after) onCursor(after = Number(page.next));
    if (events.length) idle = 0;
    else if (++idle % 12 === 0) {
      // A server restart can leave no terminal event. Check twice, with a
      // complete page read between checks, before reporting an incomplete log.
      const { run } = await requestJSON('/api/v2/runs/' + id, session, ctrl);
      const ended = ['completed','cancelled','failed'].includes(run?.state);
      if (terminal && ended) {
        const error = new Error(T('run.err.incomplete', 'The turn ended with an incomplete event log.'));
        error.code = 'INCOMPLETE_LOG';
        throw error;
      }
      terminal = ended;
    }
    if (events.length < 100) await wait(ctrl.signal, Math.min(1800, 100 + 150 * idle));
  }
}

// A lost POST response is ambiguous. Find the exact run by the original key
// in the original session. Never replay a mutation or match by task text.
async function submit(payload, session, ctrl, onEvent) {
  try {
    const out = await requestJSON('/api/v2/runs', session, ctrl, { method: 'POST', body: JSON.stringify(payload) }, 30000);
    if (out?.run?.id) return out;
  } catch (e) {
    if (e.routeUnavailable) return null;
    if (e.status >= 400 && e.status < 500 && e.status !== 408) throw e;
  }
  onEvent('status', { reconnecting: true, message: T('estat.reconnectant', 'Reconnecting') });
  for (const delay of [0, 400, 1200]) {
    if (delay) await wait(ctrl.signal, delay);
    if (ctrl.signal.aborted) break;
    try {
      const page = await requestJSON('/api/v2/runs', session, ctrl, {}, 4000);
      const run = page.runs?.find(r => r.key === payload.idempotency_key);
      if (run?.id) return { run, cursor: 0, recovered: true };
    } catch (error) {
      if (error.status >= 400 && error.status < 500) break;
    }
  }
  throw new Error(T('run.err.unknown', 'Submission unconfirmed. Check this conversation before trying again.'));
}

export async function run(task, images, mode, onEvent, persistent=false) {
  const session = window.gregalSession || 'default';
  const ctrl = new AbortController();
  const controls = window.gregalRunControls || (window.gregalRunControls = new Map());
  let submission;
  const pending = {
    async cancel() {
      if (!submission) { ctrl.abort(); return true; }
      // A stop issued between POST and response targets only the new ID.
      try {
        const result = await submission;
        return result?.run?.id ? sendCancel(result.run.id, session) : null;
      } catch (e) { return null; }
    },
    abort: () => ctrl.abort(),
  };
  controls.set(session, pending);
  try {
    const caps = await capabilities();
    if (ctrl.signal.aborted) return true;
    if (!canUseV2(caps)) return false;
    const payload = { task, images: images || [], mode: mode || '', idempotency_key: key(), ...(persistent ? {persistent:true} : {}) };
    submission = submit(payload, session, ctrl, onEvent);
    const out = await submission;
    if (ctrl.signal.aborted) return true;
    if (!out) return false;
    const cursor = Math.max(0, Number(out.cursor) || 0);
    // A recovered POST has no starting cursor. Use the run-filtered endpoint
    // so old sessions do not have to replay their entire history over SSE.
    return follow(out.run.id, session, cursor, onEvent,
      out.recovered && caps.events ? { ...caps, event_stream: false } : caps, ctrl);
  } finally {
    if (controls.get(session) === pending) controls.delete(session);
  }
}

// Recreate the latest completed receipt after reload. Never replay tool
// side effects or approval prompts. A reused tab can now point at another
// project, so require both the server ID and the exact saved exchange.
export async function restoreSummary(state, session, current) {
  const id = Number(state?.last_run_id);
  if (!Number.isSafeInteger(id) || id < 1 || state.agent_busy || !current()) return;
  const messages = state.transcript || [], final = messages.at(-1);
  const question = messages.findLast(m => m.role === 'user');
  if (final?.role !== 'assistant' || !question?.content || !final.content) return;
  const ctrl = new AbortController(), summary = createSummary(session);
  const kinds = 'run_started,tool_call,tool_result,visual_checkpoint,autonomous_checkpoint,done,run_completed,run_failed,run_cancelled';
  let after = 0, task, reply;
  const previews = [];
  try {
    while (current()) {
      const page = await requestJSON('/api/v2/events?limit=500&run_id=' + id + '&kinds=' + kinds + '&after=' + after,
        session, ctrl, {}, 7000);
      if (!current()) return;
      for (const e of page.events || []) {
        if (Number(e.run_id) !== id || Number(e.id) <= after) continue;
        if (e.kind === 'run_started') task = fields(e).task;
        else if (e.kind === 'done') reply = e.text;
        else if (e.kind === 'run_completed') {
          if (task === question.content && reply === final.content && current()) {
            const receipt = summary.render();
            const anchor = receipt || (typeof document !== 'undefined' && document.querySelector('#main > .msg.a:last-child'));
            if (anchor) previews.forEach(d => window.gregalVisual?.(anchor, d));
            return receipt;
          }
          return;
        } else if (e.kind === 'run_failed' || e.kind === 'run_cancelled') return;
        else if (['tool_call','tool_result','visual_checkpoint','autonomous_checkpoint'].includes(e.kind)) {
          durableToAgent(e, (kind, data) => {
            summary.record(kind, data);
            if (data.visual && previews.length < 18) previews.push(data);
          });
        }
      }
      // A server-side kinds filter may return zero events but advance next.
      if (!Number.isSafeInteger(page.next) || page.next <= after) return;
      after = page.next;
    }
  } catch { /* Optional evidence. Never hide the saved transcript. */ }
}

// Reconnect to an existing run without creating or restarting any work.
export async function attach(id, after, onEvent, session = window.gregalSession || 'default') {
  const caps = await capabilities();
  if (!canUseV2(caps)) return false;
  return follow(id, session, Math.max(0, Number(after) || 0), onEvent, caps);
}

async function follow(id, session, cursor, onEvent, caps, ctrl = new AbortController()) {
  const summary = createSummary(session);
  for (const event of onEvent.summaryEvents || []) durableToAgent(event, summary.record);
  const finishSummary = options => {
    const render = () => summary.render(options);
    if (onEvent.finishSummary) onEvent.finishSummary(render);
    else render();
  };
  // The event and terminal run_failed records can wrap the same error in
  // different presentation text. Compare their underlying message per run.
  const seenErrors = new Set();
  const receive = (event, data) => {
    if (event === 'error') {
      const message = String(data && data.message || 'error');
      const key = message.trim()
        .replace(/^⚠️\s*/u, '')
        .replace(/^torn fallit:\s*/iu, '')
        .replace(/^agent\s*:\s*error:\s*/iu, '')
        .replace(/^agent\s+error:\s*/iu, '')
        .trim();
      if (seenErrors.has(key)) return;
      seenErrors.add(key);
    }
    summary.record(event, data);
    onEvent(event, data);
  };
  receive.clock = onEvent.clock;
  const controls = window.gregalRunControls || (window.gregalRunControls = new Map());
  const control = { id, cancel: () => sendCancel(id, session), abort: () => ctrl.abort() };
  controls.set(session, control);
  try {
    let streaming = !!caps.event_stream, retry = 0;
    const advance = value => { cursor = Math.max(cursor, value); retry = 0; };
    while (!ctrl.signal.aborted) {
      try {
        if (streaming) await consumeStream(id, session, cursor, ctrl, receive, advance);
        else await consumePolling(id, session, cursor, ctrl, receive, advance);
        break;
      } catch (error) {
        if (ctrl.signal.aborted) return true;
        if (error.code === 'INTERACTION_PAYLOAD_MISSING' || error.code === 'INCOMPLETE_LOG') throw error;
        if (error.routeUnavailable && streaming) { streaming = false; continue; }
        if (error.routeUnavailable || (error.status >= 400 && error.status < 500 && ![408,429].includes(error.status))) throw error;
        // A dropped reader never cancels or resubmits work. Retry from the
        // last delivered cursor, with a bounded delay even on an offline host.
        streaming = false;
        if (!retry) receive('status', { reconnecting: true, message: T('estat.reconnectant', 'Reconnecting') });
        await wait(ctrl.signal, Math.min(5000, 250 * Math.pow(2, retry++)));
      }
    }
    if (!ctrl.signal.aborted) finishSummary();
    return true;
  } catch (e) {
    finishSummary({ status: 'interrupted' });
    if (e.code === 'INTERACTION_PAYLOAD_MISSING') {
      await sendCancel(id, session);
      ctrl.abort();
    }
    throw e;
  } finally {
    if (controls.get(session) === control) controls.delete(session);
  }
}

if (typeof window !== 'undefined') window.gregalRuns = { run, attach, capabilities, canUseV2, createSummary, restoreSummary, createRunClock };
