// Proves the browser-side durable event adapter without a DOM or a server.
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

async function module(window = {}) {
  const source = fs.readFileSync(path.join(__dirname, "app", "runs.js"), "utf8");
  const context = vm.createContext({ window, AbortController, TextDecoder, setTimeout, clearTimeout });
  const m = new vm.SourceTextModule(source, { context, identifier: "runs.js" });
  await m.link(() => { throw new Error("runs.js no té imports"); });
  await m.evaluate();
  return m.namespace;
}

test("payload d'interacció durable accepta payload, data i text JSON", async () => {
  const { structuredPayload } = await module();
  assert.equal(structuredPayload({ payload: { key: "a", name: "write" } }).key, "a");
  assert.deepEqual(structuredPayload({ data: { key: "q", options: [{ label: "sí" }] } }).options, [{ label: "sí" }]);
  assert.equal(structuredPayload({ payload: { question_key: "q2", choices: [] } }).key, "q2");
  assert.equal(structuredPayload({ text: '{"key":"t","query":"tria"}' }).key, "t");
  assert.equal(structuredPayload({ text: "només text" }), null);
});

test("adapter conserva approve/question i tradueix text/terminal", async () => {
  const { durableToAgent, parseFrame } = await module();
  const seen = [];
  assert.equal(durableToAgent({ kind: "approve_request", payload: { key: "a", name: "write", args: "{}" } }, (k, d) => seen.push([k, d])), false);
  assert.equal(durableToAgent({ kind: "question_request", data: { key: "q", query: "tria", options: [] } }, (k, d) => seen.push([k, d])), false);
  assert.equal(durableToAgent({ kind: "token", text: "hola " }, (k, d) => seen.push([k, d])), false);
  assert.equal(durableToAgent({ kind: "text", text: "hola" }, (k, d) => seen.push([k, d])), false);
  assert.equal(durableToAgent({ kind: "run_completed", text: "fet" }, (k, d) => seen.push([k, d])), true);
  assert.deepEqual(seen.slice(0, 4).map(x => x[0]), ["approve_request", "question_request", "token", "assistant"]);
  assert.equal(parseFrame('id: 4\nevent: text\ndata: {"run_id":7,"text":"ok"}\n\n').data.run_id, 7);
  assert.throws(() => durableToAgent({ kind: "approve_request", text: "només el nom" }, () => {}), /no structured data/);
});

test("adapter passa la tasca desada pel mode objectiu a la targeta del xat", async () => {
  const { durableToAgent } = await module();
  const seen = [];
  durableToAgent({ kind: "backlog_item", text: '{"created":true,"item":{"id":7,"title":"T","status":"proposed"}}' }, (k, d) => seen.push([k, d]));
  assert.equal(seen.length, 1);
  assert.equal(seen[0][0], "backlog_item");
  assert.equal(seen[0][1].item.id, 7);
});

test("run deduplica errors embolcallats per run, preserva run_failed sol i finalitza polling", async () => {
  let runID = 0, pollPage = 0;
  const delivered = [];
  const pages = [
    { next: 1, events: [{ run_id: 1, kind: "error", text: "⚠️ agent error: detail" }] },
    { next: 2, events: [{ run_id: 1, kind: "run_failed", text: "torn fallit: detail" }] },
    // Identical underlying failure in another run must still be shown.
    { next: 1, events: [{ run_id: 2, kind: "run_failed", text: "torn fallit: detail" }] },
  ];
  const json = value => ({ ok: true, json: async () => value, text: async () => "" });
  const window = {
    gregalSession: "default",
    gregal: { api: async url => {
      if (url === "/api/health") return json({ capabilities: {
        runs: true, durable_events: true, events: true, interactive_events: true,
      } });
      if (url === "/api/v2/runs") return json({ run: { id: ++runID }, cursor: 0 });
      if (url.startsWith("/api/v2/events?")) return json(pages[pollPage++]);
      throw new Error("unexpected API route: " + url);
    } },
  };
  const { run } = await module(window);
  await run("first", [], "", (kind, data) => delivered.push([1, kind, data.message]));
  await run("second", [], "", (kind, data) => delivered.push([2, kind, data.message]));
  assert.deepEqual(delivered, [
    [1, "error", "⚠️ agent error: detail"],
    [2, "error", "torn fallit: detail"],
  ]);
  assert.equal(pollPage, 3, "suppressed duplicate run_failed still terminates polling");
});

test("l'error de l'SSE i el run_failed del fallback comparteixen dedup per run", async () => {
  let pollPage = 0;
  const delivered = [];
  const json = value => ({ ok: true, json: async () => value, text: async () => "" });
  const unavailable = () => Object.assign(new Error("stream route unavailable"), { routeUnavailable: true });
  const window = {
    gregalSession: "default",
    gregal: { api: async url => {
      if (url === "/api/health") return json({ capabilities: {
        runs: true, durable_events: true, event_stream: true, interactive_events: true,
      } });
      if (url === "/api/v2/runs") return json({ run: { id: 8 }, cursor: 0 });
      if (url.startsWith("/api/v2/events/stream?")) {
        let sent = false;
        return { ok: true, body: { getReader: () => ({
          read: async () => {
            if (!sent) {
              sent = true;
              return { done: false, value: new TextEncoder().encode('event: error\ndata: {"run_id":8,"kind":"error","text":"⚠️ agent error: detail"}\n\n') };
            }
            throw unavailable();
          }, cancel: async () => {},
        }) } };
      }
      if (url.startsWith("/api/v2/events?")) return json(pollPage++ === 0
        ? { next: 1, events: [{ run_id: 8, kind: "run_failed", text: "torn fallit: detail" }] }
        : { next: 2, events: [{ run_id: 8, kind: "run_failed", text: "torn fallit: detail" }] });
      throw new Error("unexpected API route: " + url);
    } },
  };
  const { run } = await module(window);
  await run("task", [], "", (kind, data) => delivered.push([kind, data.message]));
  assert.deepEqual(delivered, [["error", "⚠️ agent error: detail"]]);
  assert.equal(pollPage, 1, "the terminal run_failed is consumed despite duplicate display suppression");
});


test("adapter pinta les eines amb el payload durable (nom, args, sortida)", async () => {
  const { durableToAgent } = await module();
  const seen = [];
  const on = (k, d) => seen.push([k, d]);
  durableToAgent({ kind: "thinking", text: "💭 Miro.", payload: { text: "Miro." } }, on);
  durableToAgent({ kind: "tool_call", text: "🔧 read", payload: { id: "c1", name: "read", args: '{"path":"a.go"}' } }, on);
  durableToAgent({ kind: "tool_result", text: "↳ read: x", payload: '{"id":"c1","name":"read","output":"x"}' }, on);
  durableToAgent({ kind: "blocked", text: "⛔️ no", payload: { reason: "no" } }, on);
  assert.deepEqual(JSON.parse(JSON.stringify(seen)), [
    ["thinking", { text: "Miro." }],
    ["tool_call", { name: "read", args: '{"path":"a.go"}' }],
    ["tool_result", { name: "read", output: "x" }],
    ["blocked", { reason: "no" }],
  ]);
});

test("resum només mostra escriptures reeixides, comprovacions i diffs observats", async () => {
  let markup = "", view = "";
  const buttons = [{ onclick: null }];
  const root = { querySelector: () => ({ querySelectorAll: () => buttons }) };
  const window = {
    gregalSession: "default",
    gregalT: key => ({ "run.summary.completed": "Completada", "run.summary.interrupted": "Interrompuda", "run.summary.cancelled": "Cancel·lada", "run.summary.files": "Fitxers", "run.summary.checks": "Comprovacions", "run.summary.ok": "Correcte", "run.summary.failed": "Fallida", "run.summary.checkpoints": "Checkpoints", "run.summary.review": "Revisió", "run.summary.changes": "Revisa canvis", "run.summary.title": "Resum" }[key] || key),
    gregal: { add: (_kind, _who, html) => { markup = html; return root; }, setView: name => { view = name; } },
  };
  const { createSummary } = await module(window);
  const summary = createSummary();
  summary.record("tool_call", { name: "edit", args: JSON.stringify({ path: "src/<main>.go" }) });
  summary.record("tool_result", { name: "edit", output: "edit aplicat a src/<main>.go" });
  summary.record("tool_call", { name: "write", args: JSON.stringify({ path: "bad.go" }) });
  summary.record("tool_result", { name: "write", output: "ERROR: permís denegat" });
  summary.record("autonomous_checkpoint", { number: 2, checks: [{ command: "go test ./...", code: 0 }, { command: "go vet ./...", code: 1 }], review: "CAL REVISAR: revisar error" });
  summary.render();
  assert.match(markup, /src\/&lt;main&gt;\.go/);
  assert.doesNotMatch(markup, /bad\.go/);
  assert.ok(markup.includes("go test ./..."));
  assert.match(markup, /is-ok/);
  assert.match(markup, /is-failed/);
  assert.match(markup, /CAL REVISAR/);
  buttons[0].onclick();
  assert.equal(view, "canvis");
});

test("els documents creats amb les eines d'Office surten com a targeta", async () => {
  let markup = "";
  const root = { querySelector: () => null, querySelectorAll: () => [] };
  const window = { gregalSession: "default", gregalT: k => k, gregal: { add: (_k, _w, html) => { markup = html; return root; } } };
  const { createSummary } = await module(window);
  const summary = createSummary();
  summary.record("tool_call", { name: "office_create", args: JSON.stringify({ path: "informes/resum.docx", title: "Resum" }) });
  summary.record("tool_result", { name: "office_create", output: "creat informes/resum.docx" });
  summary.record("tool_call", { name: "office_edit", args: JSON.stringify({ path: "dolent.xlsx" }) });
  summary.record("tool_result", { name: "office_edit", output: "ERROR: no es pot obrir" });
  summary.render();
  assert.match(markup, /rsf-ext" data-ext="docx"/);
  assert.match(markup, /rsf-name">resum\.docx/);
  assert.match(markup, /rsf-dir">informes/);
  assert.doesNotMatch(markup, /dolent\.xlsx/);
});

test("resum buit no s'insereix i no es pinta dins d'una altra sessió", async () => {
  let adds = 0;
  const window = { gregalSession: "a", gregal: { add: () => { adds++; } } };
  const { createSummary } = await module(window);
  const empty = createSummary();
  assert.equal(empty.render(), null);
  const stale = createSummary();
  stale.record("tool_call", { name: "write", args: '{"path":"a.txt"}' });
  stale.record("tool_result", { name: "write", output: "escrit a.txt (1 bytes)" });
  window.gregalSession = "b";
  assert.equal(stale.render(), null);
  assert.equal(adds, 0);
});

test("checkpoint durable conserva dades, distingeix codi desconegut i deduplica replay", async () => {
  const seen = [];
  const { durableToAgent, createSummary } = await module({
    gregalSession: "default",
    gregalT: key => ({ "run.summary.checks": "Comprovacions", "run.summary.ok": "Correcte", "run.summary.failed": "Fallida", "run.summary.unknown": "Desconegut", "run.summary.checkpoints": "Checkpoints", "run.summary.review": "Revisió", "run.summary.title": "Resum" }[key] || key),
    gregal: { add: (_kind, _who, html) => { seen.push(html); return null; } },
  });
  const event = { id: 42, kind: "autonomous_checkpoint", text: "resum antic", payload: JSON.stringify({ number: 3, checks: [
    { command: "go test ./...", code: 0, output: "ok" },
    { command: "missing code", output: "no exit status" },
    { command: "null code", code: null },
    { command: "invalid code", code: "0" },
  ], review: "APROVAT" }) };
  assert.equal(durableToAgent(event, (kind, data) => seen.push([kind, data])), false);
  const [kind, payload] = seen[0];
  assert.equal(kind, "autonomous_checkpoint");
  assert.equal(payload.number, 3);
  assert.equal(payload.checks[0].output, "ok");
  assert.equal(payload.review, "APROVAT");
  assert.equal(payload._eventId, 42);

  const summary = createSummary();
  summary.record(kind, payload);
  summary.record(kind, payload);
  summary.render();
  const markup = seen[1];
  assert.equal((markup.match(/run-summary-checkpoints/g) || []).length, 0);
  assert.match(markup, /Checkpoints[\s\S]*?>1</);
  assert.equal((markup.match(/Desconegut/g) || []).length, 3);
  assert.match(markup, /is-ok/);
  assert.equal((markup.match(/is-failed/g) || []).length, 0);
});



test('reattaching follows the existing run without submitting or cancelling it', async () => {
  const requests = [], seen = [];
  const json = value => ({ ok: true, json: async () => value });
  const window = { gregalSession: 'other', gregal: { api: async (url, opts) => {
    requests.push({url, opts});
    if (url === '/api/health') return json({ capabilities: {runs:true,events:true,durable_events:true,interactive_events:true} });
    return json({next:12,events:[{id:11,run_id:8,kind:'text',text:'restored answer'},{id:12,run_id:8,kind:'run_completed'}]});
  } } };
  const { attach } = await module(window);
  await attach(8, 10, (kind, data) => seen.push([kind, data]), 'alpha');
  assert.ok(requests[1].url.includes('after=10'));
  assert.equal(requests[1].opts.headers['X-Gregal-Session'], 'alpha');
  assert.equal(requests.some(r => r.opts?.method === 'POST'), false);
  assert.equal(seen[0][1].text, 'restored answer');
});

test('a broken event stream continues after its last delivered cursor', async () => {
  const requests = [], seen = [];
  const json = value => ({ ok: true, json: async () => value });
  const window = { gregalSession: 'alpha', gregal: { api: async (url, opts) => {
    requests.push({url, opts});
    if (url === '/api/health') return json({ capabilities: {runs:true,event_stream:true,events:true,durable_events:true,interactive_events:true} });
    if (url.includes('/stream?')) {
      let first = true;
      return {ok:true,body:{getReader:()=>({read:async()=>{
        if (!first) throw new Error('network interrupted');
        first=false;
        return {done:false,value:new TextEncoder().encode('event: token\ndata: {"id":41,"run_id":8,"kind":"token","text":"first part"}\n\n')};
      }})}};
    }
    assert.ok(url.includes('after=41'), url);
    return json({next:42,events:[{id:42,run_id:8,kind:'run_completed'}]});
  } } };
  const { attach } = await module(window);
  await attach(8, 40, (kind,data)=>seen.push([kind,data]), 'alpha');
  assert.equal(seen.filter(([kind])=>kind==='token').length,1);
  assert.equal(requests.some(r=>r.opts?.method==='POST'),false);
});

test("cancelOutcome només diu aturat amb un 2xx i cancelled:true", async () => {
  const { cancelOutcome } = await module();
  const res = (ok, body) => ({ ok, json: async () => { if (body === undefined) throw new Error("no json"); return body; } });
  assert.equal(await cancelOutcome(res(true, { ok: true, cancelled: true })), true);
  // Torn encuat: el servidor respon ok però no l'atura.
  assert.equal(await cancelOutcome(res(true, { ok: true, cancelled: false })), false);
  // No s'ha pogut demanar (error, sense resposta): null, el torn es queda ocupat.
  assert.equal(await cancelOutcome(res(false, { cancelled: true })), null);
  assert.equal(await cancelOutcome(res(true)), null);
  assert.equal(await cancelOutcome(null), null);
});

test('waits and late mobile or desktop replay use the server clock once', async () => {
  const { createRunClock, durableToAgent } = await module();
  const at = ms => new Date(Date.UTC(2026, 4, 5) + ms).toISOString();
  const row = (id, kind, ms, run_id = 12) => ({ id, kind, at: at(ms), run_id });
  const first = [row(1, 'run_started', 0), row(2, 'approve_request', 1173000)];
  const clock = createRunClock({ id: 12 }, first);
  const on = () => {};
  on.clock = clock;
  assert.equal(clock.summary(), null);
  durableToAgent(row(3, 'approve_timeout', 2973001), on);
  durableToAgent(row(4, 'run_completed', 25000000, 13), on);
  assert.equal(clock.summary(), null);
  durableToAgent(row(5, 'done', 4505831), on);
  assert.deepEqual({ ...clock.summary() }, { ms: 2705830, waitMs: 1800001 });
  durableToAgent(row(3, 'approve_timeout', 2973001), on);
  durableToAgent(row(6, 'run_completed', 4505900), on);
  assert.deepEqual({ ...clock.summary() }, { ms: 2705899, waitMs: 1800001 });
  const cancelled = createRunClock({ id: 12, started_at: at(0) }, [
    row(1, 'question_request', 500), row(2, 'question_resolved', 1500),
    row(3, 'approve_request', 3000), row(4, 'run_cancelled', 5000),
  ]);
  assert.deepEqual({ ...cancelled.summary() }, { ms: 2000, waitMs: 3000 });
  assert.equal(createRunClock({}, [row(1, 'done', 4000)]).summary(), null);
});

test('deadline and remote replies reach only their own prompt and never generate another approval', async () => {
  const { durableToAgent } = await module();
  const live = { retired: [], pendingInteractions: new Map(), pendingApprovals: new Set(), window: {gregalSession: 'a'},
    paintPendingTitle() {}, turnPhase: 'working' };
  const main = fs.readFileSync(path.join(__dirname, 'app', 'main.js'), 'utf8');
  vm.runInNewContext(main.slice(main.indexOf('function settleRunPrompts('), main.indexOf('function askApprove(')), live);
  for (const [session, key, kind] of [['a','mine','approve'], ['b','mine','approve'], ['a','two','question']]) {
    const stop = { session, key, request: {key, call_id: key}, kind,
      retire() { live.retired.push(session + key); live.pendingApprovals.delete(stop); } };
    live.pendingApprovals.add(stop);
  }
  live.pendingInteractions.set('a', {event:'question_request', value:{key:'two'}});
  const on = (kind, data) => live.settleRunPrompts('a', kind, data);
  durableToAgent({kind:'approve_timeout', payload:{call_id:'previous'}}, on);
  assert.deepEqual(live.retired, []);
  durableToAgent({kind:'approve_timeout', payload:{call_id:'mine'}}, on);
  assert.deepEqual(live.retired, ['amine']);
  assert.equal(live.pendingInteractions.size, 1);
  durableToAgent({kind:'question_resolved', payload:{key:'two'}}, on);
  assert.equal(live.pendingInteractions.size, 0);
  assert.deepEqual(live.retired, ['amine','atwo']);
  assert.equal(live.pendingApprovals.size, 1);
});
