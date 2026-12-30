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
      if (['write', 'edit', 'patch', ...DOC_TOOLS].includes(name)) {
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
        const succeeded = entry.name === 'write' ? /^escrit\s/i.test(output)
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

// cancelOutcome diu si una resposta de cancel·lació ha aturat res de debò:
// només un 2xx amb cancelled:true. Un torn encuat o un error no ho és.
// true: aturat. false: el servidor ha respost i no hi havia res a aturar. null: no s'ha pogut demanar.
export async function cancelOutcome(response) {
  if (!response || !response.ok) return null;
  const body = await response.json().catch(() => null);
  if (!body) return null;
  return body.cancelled === true;
}

async function sendCancel(id, session) {
  if (!id) return false;
  try { return await cancelOutcome(await G().api('/api/v2/runs/' + encodeURIComponent(id) + '/cancel', { method: 'POST', body: '{}', headers: sessionHeaders(session) })); } catch (e) { return null; }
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

export function durableToAgent(e, onEvent) {
  if (!e || !e.kind) return false;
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
  if (e.kind === 'text') onEvent('assistant', { text: e.text || '' });
  else if (e.kind === 'token') onEvent('token', { text: e.text || '' });
  else if (e.kind === 'done') onEvent('done', { reply: e.text || '' });
  else if (e.kind === 'error') onEvent('error', { message: e.text || 'Error' });
  else if (e.kind === 'verify') onEvent('verify', { verdict: e.text || '' });
  else if (e.kind === 'tool_call' || e.kind === 'tool_result') {
    const data = fields(e);
    const tool = { name:data.name || e.text || T('actk.tool', 'tool'), ...(data.id ? {id:data.id} : {}) };
    if (e.kind === 'tool_call') tool.args = data.args || '';
    else {
      tool.output = data.output || '';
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

async function consumeStream(id, session, after, ctrl, onEvent, onCursor = () => {}) {
  const r = await G().api('/api/v2/events/stream?after=' + after + '&limit=100', { signal: ctrl.signal, headers: sessionHeaders(session) });
  if (!r.ok) throw errorFor(r, await r.text());
  if (!r.body || !r.body.getReader) throw new Error(T('run.err.stream', 'Event stream unavailable'));
  const rd = r.body.getReader(), dec = new TextDecoder();
  try {
    let buf = '', finished = false;
    for (;;) {
      const x = await rd.read();
      if (x.done) break;
      buf += dec.decode(x.value, { stream: true });
      let at;
      while ((at = buf.indexOf('\n\n')) >= 0) {
        const frame = buf.slice(0, at); buf = buf.slice(at + 2);
        const parsed = parseFrame(frame);
        if (!parsed?.data) continue;
        if (Number(parsed.data.run_id) === Number(id) && durableToAgent(parsed.data, onEvent)) finished = true;
        const cursor = Number(parsed.data.id);
        if (Number.isFinite(cursor)) onCursor(cursor);
      }
      if (finished) return;
    }
    if (!ctrl.signal.aborted) throw new Error('stream v2 tancat abans d’acabar el torn');
  } finally {
    try { await rd.cancel?.(); } catch (e) {}
    rd.releaseLock?.();
  }
}

async function consumePolling(id, session, after, ctrl, onEvent, onCursor = () => {}) {
  while (!ctrl.signal.aborted) {
    const r = await G().api('/api/v2/events?after=' + after + '&limit=100', { signal: ctrl.signal, headers: sessionHeaders(session) });
    if (!r.ok) throw errorFor(r, await r.text());
    const page = await r.json();
    const events = Array.isArray(page.events) ? page.events : [];
    after = Number.isFinite(Number(page.next)) ? Number(page.next) : after;
    for (const e of events) {
      if (Number(e.run_id) !== Number(id)) continue;
      const finished = durableToAgent(e, onEvent);
      onCursor(Number(e.id) || after);
      if (finished) return;
    }
    onCursor(after);
    await new Promise(resolve => setTimeout(resolve, events.length ? 80 : 250));
  }
}

/**
 * Envia un torn v2. Retorna false si el servidor no ofereix el contracte
 * complet i el caller ha de conservar el stream legacy /api/agent.
 */
export async function run(task, images, mode, onEvent, persistent=false) {
  const session = window.gregalSession || 'default';
  const caps = await capabilities();
  if (!canUseV2(caps)) return false;
  const payload = { task, images: images || [], mode: mode || '', idempotency_key: key(), ...(persistent ? {persistent:true} : {}) };
  const r = await G().api('/api/v2/runs', { method: 'POST', body: JSON.stringify(payload), headers: sessionHeaders(session) });
  if (!r.ok) {
    const body = await r.text();
    const e = errorFor(r, body);
    // Només el descobriment d'una ruta inexistent permet tornar a l'API v1.
    if (e.routeUnavailable) return false;
    throw e;
  }
  const out = await r.json();
  const id = out && out.run && out.run.id;
  if (!id) throw new Error(T('run.err.noId', 'Server response without a run ID'));
  const cursor = Math.max(0, Number(out.cursor) || 0);
  return follow(id, session, cursor, onEvent, caps);
}

// Reconnect to an existing run without creating or restarting any work.
export async function attach(id, after, onEvent, session = window.gregalSession || 'default') {
  const caps = await capabilities();
  if (!canUseV2(caps)) return false;
  return follow(id, session, Math.max(0, Number(after) || 0), onEvent, caps);
}

async function follow(id, session, cursor, onEvent, caps) {
  const summary = createSummary(session);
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
  const ctrl = new AbortController();
  const controls = window.gregalRunControls || (window.gregalRunControls = new Map());
  controls.set(session, { id, cancel: () => sendCancel(id, session), abort: () => ctrl.abort() });
  try {
    let streaming = !!caps.event_stream, retry = 0;
    const advance = value => { cursor = Math.max(cursor, value); };
    while (!ctrl.signal.aborted) {
      try {
        if (streaming) await consumeStream(id, session, cursor, ctrl, receive, advance);
        else await consumePolling(id, session, cursor, ctrl, receive, advance);
        break;
      } catch (error) {
        if (ctrl.signal.aborted) return true;
        if (error.code === 'INTERACTION_PAYLOAD_MISSING' || (error.status >= 400 && error.status < 500 && !error.routeUnavailable)) throw error;
        // Losing a read connection never cancels or resubmits the run.
        // Resume polling from the last event delivered to the renderer.
        streaming = false;
        if (error.routeUnavailable) continue;
        receive('status', { message: T('estat.reconnectant', 'Reconnecting') });
        await new Promise(resolve => {
          const done = () => { clearTimeout(timer); ctrl.signal.removeEventListener('abort', done); resolve(); };
          const timer = setTimeout(done, Math.min(5000, 250 * Math.pow(2, retry++)));
          ctrl.signal.addEventListener('abort', done, { once: true });
        });
      }
    }
    summary.render();
    return true;
  } catch (e) {
    summary.render({ status: 'interrupted' });
    if (e.code === 'INTERACTION_PAYLOAD_MISSING') {
      await sendCancel(id, session);
      ctrl.abort();
    }
    throw e;
  } finally {
    if (controls.get(session)?.id === id) controls.delete(session);
  }
}

if (typeof window !== 'undefined') window.gregalRuns = { run, attach, capabilities, canUseV2, createSummary };
