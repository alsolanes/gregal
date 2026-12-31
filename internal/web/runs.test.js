// Proves the browser-side durable event adapter without a DOM or a server.
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");
const vm = require("node:vm");

async function module(window = {}, timers = {}) {
  const source = fs.readFileSync(path.join(__dirname, "app", "runs.js"), "utf8");
  const context = vm.createContext({ window, AbortController, TextDecoder, setTimeout, clearTimeout, ...timers });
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
    ["tool_call", { id: "c1", name: "read", args: '{"path":"a.go"}' }],
    ["tool_result", { id: "c1", name: "read", output: "x" }],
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
  // The run has already finished.
  assert.equal(await cancelOutcome(res(true, { ok: true, cancelled: false })), false);
  // No s'ha pogut demanar (error, sense resposta): null, el torn es queda ocupat.
  assert.equal(await cancelOutcome(res(false, { cancelled: true })), null);
  assert.equal(await cancelOutcome(res(true)), null);
  assert.equal(await cancelOutcome(res(true, {ok:true})), null);
  assert.equal(await cancelOutcome(res(true, {cancelled:"false"})), null);
  assert.equal(await cancelOutcome(null), null);
});

const capabilities = {runs:true, durable_events:true, interactive_events:true, event_stream:true, events:true};
const jsonResponse = (value,status=200) => ({ok:status<400,status,json:async()=>value,text:async()=>JSON.stringify(value)});
const fastTimers = { setTimeout:(fn,ms)=>setTimeout(fn, ms>=4000 ? 1000 : 1) };

for (const failure of ['dropped', 'invalid', 'bad gateway']) {
  test('recovers a '+failure+' POST response by key and original session without resubmitting', async () => {
    const seen=[], requests=[];
    let key;
    const window = {gregalSession:'original',gregal:{api:async(url, opts={})=>{
      if(url==='/api/health')return jsonResponse({capabilities});
      requests.push([opts.method||'GET',url,opts.headers['X-Gregal-Session']]);
      if(opts.method==='POST') {
        key=JSON.parse(opts.body).idempotency_key;
        window.gregalSession='different';
        if(failure==='dropped')throw new Error('socket closed');
        if(failure==='invalid')return {ok:true,json:async()=>{throw new SyntaxError('missing body')}};
        return jsonResponse({},502);
      }
      if(url==='/api/v2/runs')return jsonResponse({runs:[{id:2,key:'other'},{id:4,key}]});
      return jsonResponse({events:[
        {id:2,run_id:2,kind:'text',text:'not the original'},
        {id:5,run_id:4,kind:'text',text:'recovered'},
        {id:6,run_id:4,kind:'run_completed'},
      ]});
    }}};
    const {run}=await module(window,fastTimers);
    assert.ok(await run('test',[],'code',(kind,data)=>seen.push([kind,data.text])));
    assert.ok(key);
    assert.deepEqual(requests.map(r=>r[0]), ['POST','GET','GET']);
    assert.ok(requests.every(r=>r[2]==='original'));
    assert.match(requests.at(-1)[1],/run_id=4/);
    assert.deepEqual(seen.filter(r=>r[0]==='assistant'),[['assistant','recovered']]);
    assert.equal(window.gregalRunControls.size,0);
  });
}

test('unconfirmed submission fails visibly after bounded reads, never retries a write', async () => {
  const calls=[];
  const window={gregal:{api:async(url,opts={})=>{
    if(url==='/api/health')return jsonResponse({capabilities});
    calls.push(opts.method||'GET');
    if(opts.method==='POST')return jsonResponse({});
    return jsonResponse({runs:[{id:77,key:'wrong'}]});
  }}};
  const {run}=await module(window,fastTimers);
  await assert.rejects(run('test',[],'code',()=>{}), /unconfirmed/);
  assert.deepEqual(calls,['POST','GET','GET','GET']);
  assert.equal(window.gregalRunControls.size,0);
});

test('a permission refusal does not fall back, retry, or initiate recovery', async () => {
  const calls=[];
  const window={gregal:{api:async(url,opts={})=>{
    if(url==='/api/health')return jsonResponse({capabilities});
    calls.push(opts.method||'GET');
    return jsonResponse({error:'locked'},423);
  }}};
  const {run}=await module(window);
  await assert.rejects(run('test',[],'code',()=>{}),/locked/);
  assert.deepEqual(calls,['POST']);
});

test('accepts split CRLF frames, ignores duplicates and recovers a malformed event from the previous cursor', async () => {
  const seen=[], queries=[];
  const chunks=[': heartbeat\r\n\r\nevent: token\r\ndata: {"run_id":6,"id":2,"kind":"token","text":"ok"}\r\n\r',
    '\ndata: {"run_id":6,"id":2,"kind":"token","text":"twice"}\n\n',
    'data: {"run_id":6,"id":3,"kind":"token","text":\n\n'];
  const window={gregal:{api:async(url)=>{
    if(url==='/api/health')return jsonResponse({capabilities});
    if(url.includes('/stream?'))return {ok:true,body:{getReader:()=>({read:async()=>chunks.length
      ? {value:new TextEncoder().encode(chunks.shift())} : {done:true}})}};
    queries.push(url);
    return jsonResponse({events:[
      {id:2,run_id:6,kind:'token',text:'same'},
      {id:3,run_id:6,kind:'token',text:'recovered'},
      {id:4,run_id:6,kind:'run_completed'},
    ]});
  }}};
  const {attach}=await module(window,fastTimers);
  await attach(6,1,(k,data)=>{if(k==='token')seen.push(data.text)});
  assert.deepEqual(seen,['ok','recovered']);
  assert.equal(queries.length,1); assert.match(queries[0],/after=2/);
});

test('a silent stream loses only its reader and continues polling with the same run', async () => {
  const queries=[];
  const window={gregal:{api:async(url,opts)=>{
    if(url==='/api/health')return jsonResponse({capabilities});
    queries.push(url);
    if(url.includes('/stream?'))return new Promise((resolve,reject)=>{
      opts.signal.addEventListener('abort',()=>reject(Error('timeout')),{once:true});
    });
    return jsonResponse({events:[{id:15,run_id:6,kind:'run_completed'}]});
  }}};
  const {attach}=await module(window,{setTimeout:(fn,ms)=>setTimeout(fn,ms===45000||ms===250?1:500)});
  await attach(6,14,()=>{});
  assert.equal(queries.length,2);
  assert.match(queries[1],/events\?after=14/);
});

test('missing stream and polling routes terminate instead of spinning', async () => {
  let count=0;
  const window={gregal:{api:async(url)=>{
    if(url==='/api/health')return jsonResponse({capabilities});
    if (++count>2) return jsonResponse({},403);
    return jsonResponse({error:'not found'},404);
  }}};
  const {attach}=await module(window);
  await assert.rejects(attach(2,0,()=>{}),/not found/);
  assert.equal(count,2); assert.equal(window.gregalRunControls.size,0);
});

test('an immediate stop before discovery completes prevents submission', async () => {
  const calls=[];
  const window={gregal:{api:async url=>{calls.push(url);return jsonResponse({capabilities})}}};
  const {run}=await module(window);
  const started=run('test',[],'code',()=>{});
  assert.equal(await window.gregalRunControls.get('default').cancel(),true);
  assert.equal(await started,true);
  assert.deepEqual(calls,['/api/health']);
  assert.equal(window.gregalRunControls.size,0);
});

test('observed check exits survive the durable adapter even out of order, and output cannot forge success', async () => {
  let markup;
  const {createSummary,durableToAgent} = await module({gregal:{add:(_k,_w,text)=>{markup=text}}});
  const summary = createSummary();
  const emit = (kind,id,data)=>durableToAgent({kind,payload:{id,name:'bash',...data}},summary.record);
  emit('tool_call','one',{args:{command:'node --test'}});
  emit('tool_call','two',{args:{command:'go test ./...'}});
  emit('tool_result','two',{output:'OK <script>',exit_code:'7'});
  emit('tool_result','one',{output:'ERROR',exit_code:0});
  summary.render();
  assert.match(markup,/data-outcome="needsReview"/);
  assert.match(markup,/go test<\/code><small>exit 7.*?is-failed/);
  assert.match(markup,/node --test<\/code><small>exit 0.*?is-ok/);
  assert.match(markup,/&lt;script&gt;/); assert.doesNotMatch(markup,/<script>/);
});

test('missing exit, compound command or unrelated shell activity is not a successful check', async () => {
  let writes = 0;
  const {createSummary}=await module({gregal:{add:()=>{writes++}}});
  const summary = createSummary();
  for(const [command, code] of [['echo OK',0], ['pytest || true',0], ['node --test',null], ['npm test',''], ['cargo test','not run']]) {
    summary.record('tool_call',{name:'bash',args:{command}});
    summary.record('tool_result',{name:'bash',output:'pass',exit_code:code});
  }
  summary.render();
  assert.equal(writes,0);
});

test('only the matching successful edit appears when two writes finish out of order',async()=>{
  let html='';
  const {createSummary}=await module({gregal:{add:(_k,_w,text)=>{html=text}}});
  const summary=createSummary();
  for(const id of ['one','two'])summary.record('tool_call',{id,name:'edit',args:{path:id+'.go'}});
  summary.record('tool_result',{id:'two',name:'edit',output:'edit aplicat a two.go'});
  summary.record('tool_result',{id:'one',name:'edit',output:'ERROR: blocked'});
  summary.render();assert.match(html,/two\.go/);assert.doesNotMatch(html,/one\.go/);
});

test('decision acknowledgements and timeouts keep their call identifiers', async()=>{
  const {durableToAgent}=await module();
  for (const kind of ['approve_resolved','question_resolved','approve_timeout','question_timeout']) {
    const seen=[];
    durableToAgent({kind,payload:{call_id:'abc',key:'key-2'}},(ev,d)=>seen.push([ev,d.key,d.call_id]));
    assert.deepEqual(seen,[[kind,'key-2','abc']]);
  }
});

test('restored and live checks produce one receipt in the originating session only', async () => {
  const rendered = [], delivered = [];
  let finish;
  const window = { gregalSession:'other', gregal:{
    add:(_role,_heading,text)=>rendered.push(text),
    api:async url => url==='/api/health' ? jsonResponse({capabilities:{...capabilities,event_stream:false}})
      :jsonResponse({next:13,events:[
        {id:11,run_id:9,kind:'tool_result',payload:{id:'b',name:'bash',output:'failure',exit_code:'2'}},
        {id:12,run_id:9,kind:'done',text:'final'},
        {id:13,run_id:9,kind:'run_completed'},
      ]}),
  }};
  const receive = kind=>delivered.push(kind);
  receive.summaryEvents = [
    {id:8,run_id:9,kind:'tool_call',payload:{id:'a',name:'edit',args:{path:'one.go'}}},
    {id:9,run_id:9,kind:'tool_result',payload:{id:'a',name:'edit',output:'edit aplicat a one.go'}},
    {id:10,run_id:9,kind:'tool_call',payload:{id:'b',name:'bash',args:{command:'go test ./...'}}},
  ];
  receive.finishSummary = render=>{finish=render};
  const {attach}=await module(window);
  await attach(9,10,receive,'alpha');
  assert.deepEqual(delivered,['tool_result','done'],'rehydration must not replay visible cards');
  assert.equal(rendered.length,0);
  finish();
  assert.equal(rendered.length,0,'never add the card to another conversation');
  window.gregalSession='alpha';
  finish();finish();
  assert.equal(rendered.length,1);
  assert.match(rendered[0],/one\.go/);
  assert.match(rendered[0],/data-outcome="needsReview"/);
  assert.match(rendered[0],/exit 2/);
});

test('reload reconstructs checks only for the exact saved exchange without replaying requests',async()=>{
  const results=[], queries=[];
  let current=true;
  const win={gregalSession:'a',gregal:{
    add:(_role,_heading,text)=>results.push(text),
    api:async(url,opts)=>{
      queries.push(url);
      assert.equal(opts.headers['X-Gregal-Session'],'a');
      assert.ok(!opts.method);
      if(url.endsWith('after=0'))return jsonResponse({next:500,events:[]});
      return jsonResponse({next:507,events:[
        {id:501,run_id:42,kind:'run_started',payload:{task:'verify'}},
        {id:502,run_id:42,kind:'tool_call',payload:{name:'bash',id:'ok',args:{command:'pytest'}}},
        {id:503,run_id:41,kind:'tool_result',payload:{name:'bash',id:'ok',output:'elsewhere',exit_code:'0'}},
        {id:504,run_id:42,kind:'tool_result',payload:{name:'bash',id:'ok',output:'failure',exit_code:'2'}},
        {id:505,run_id:42,kind:'approve_request',payload:{key:'old'}},
        {id:506,run_id:42,kind:'done',text:'final'},
        {id:507,run_id:42,kind:'run_completed'},
      ]});
    },
  }};
  const {restoreSummary}=await module(win);
  const load=(q='verify',a='final',agent_busy=false)=>restoreSummary({last_run_id:42,agent_busy,
    transcript:[{role:'user',content:q},{role:'assistant',content:a}]},'a',()=>current);
  await load('verify','final',true);
  current=false;await load();current=true;
  assert.equal(queries.length,0);
  await load('different');await load('verify','new reply');
  assert.equal(results.length,0);
  await load();
  assert.equal(results.length,1);
  assert.match(results[0],/needsReview/);
  assert.doesNotMatch(results[0],/elsewhere/);
  assert.ok(queries.every(url=>url.includes('run_id=42')));
});

test('a stalled cancel request times out independently of the final result',async()=>{
  let end;
  const events=new Promise(resolve=>{end=resolve}), seen=[];
  let ready;
  const watching=new Promise(resolve=>{ready=resolve});
  const window={gregal:{api:async(url,options)=>{
    if(url==='/api/health')return jsonResponse({capabilities:{...capabilities,event_stream:false}});
    if(url.includes('events?')){ready();return events;}
    if(url.endsWith('/cancel'))return new Promise((_,reject)=>{
      options.signal.addEventListener('abort',()=>reject(Error('timed out')),{once:true});
    });
    throw Error('unexpected '+url);
  }}};
  const {attach}=await module(window,{setTimeout:(fn,ms)=>setTimeout(fn,ms===10000?1:5000)});
  const done=attach(19,0,(ev,data)=>seen.push([ev,data.text]));
  await watching;
  assert.equal(await window.gregalRunControls.get('default').cancel(),null);
  end(jsonResponse({events:[
    {id:21,run_id:19,kind:'text',text:'final'},
    {id:22,run_id:19,kind:'run_completed'},
  ]}));
  await done;
  assert.deepEqual(seen.filter(e=>e[0]==='assistant'),[['assistant','final']]);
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
  const live = { retired: [], pendingInteractions: new Map(), decisions: new Set(), window: {gregalSession: 'a'},
    paintPendingTitle() {}, turnPhase: 'working' };
  const main = fs.readFileSync(path.join(__dirname, 'app', 'main.js'), 'utf8');
  vm.runInNewContext(main.slice(main.indexOf('function matchesRunPrompt('), main.indexOf('function askApprove(')), live);
  for (const [session, key, kind] of [['a','mine','approve'], ['b','mine','approve'], ['a','two','question']]) {
    const prompt = { session, key, call: key, kind,
      resolve() { live.retired.push(session + key); live.decisions.delete(prompt); } };
    live.decisions.add(prompt);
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
  assert.equal(live.decisions.size, 1);
});

test('local artwork and visual progress survive only a matching completed run', async () => {
  const renders = [], frames = [];
  const win = {
    gregalSession:'a',
    gregalVisual: (group, data) => {
      if (data.visual_kind === 'art') assert.equal(data.visual_asset, 'sky.png');
      frames.push([group, data.visual_kind, data.visual, data.visual_second]);
    },
    gregal: {
      add: (_, __, html) => { renders.push(html); return 'receipt'; },
      api: async () => jsonResponse({next:11,events:[
        {id:1,run_id:42,kind:'run_started',payload:{task:'website'}},
        {id:2,run_id:42,kind:'tool_call',payload:{name:'local_art',id:'a',args:{path:'art/sky.png'}}},
        {id:3,run_id:42,kind:'tool_result',payload:{name:'local_art',id:'a',output:'Local artwork saved to art/sky.png',visual:'jpeg1',visual_kind:'art',visual_asset:'sky.png'}},
        {id:4,run_id:45,kind:'tool_result',payload:{name:'screenshot',visual:'other',visual_kind:'page'}},
        {id:5,run_id:42,kind:'tool_result',payload:{name:'screenshot',visual:'jpeg2',visual_kind:'page',visual_second:'jpeg3'}},
        {id:6,run_id:42,kind:'tool_result',payload:{name:'browser',visual:'jpeg4',visual_kind:'browser',visual_second:'jpeg5'}},
        {id:7,run_id:42,kind:'tool_result',payload:{name:'bash',visual:'jpeg6',visual_kind:'android',visual_second:'jpeg7'}},
        {id:8,run_id:45,kind:'visual_checkpoint',payload:{visual:'other run',visual_kind:'android'}},
        {id:9,run_id:42,kind:'visual_checkpoint',payload:{visual:'jpeg8',visual_kind:'android'}},
        {id:10,run_id:42,kind:'done',text:'final'},
        {id:11,run_id:42,kind:'run_completed'},
      ]}),
    },
  };
  const {restoreSummary}=await module(win);
  const state={last_run_id:42,transcript:[{role:'user',content:'website'},{role:'assistant',content:'unrelated'}]};
  await restoreSummary(state,'a',()=>true);
  assert.equal(frames.length,0);
  state.transcript[1].content='final';
  await restoreSummary(state,'a',()=>true);
  assert.deepEqual(frames,[['receipt','art','jpeg1',undefined],['receipt','page','jpeg2','jpeg3'],['receipt','browser','jpeg4','jpeg5'],['receipt','android','jpeg6','jpeg7'],['receipt','android','jpeg8',undefined]]);
  assert.match(renders[0],/art\/sky.png/);
});

test('completed work restores all 16 single-frame previews including both closing checkpoints', async () => {
  const frames = [];
  const events = [
    {id:1,run_id:42,kind:'run_started',payload:{task:'website'}},
    {id:2,run_id:42,kind:'tool_call',payload:{id:'art1',name:'local_art',args:{path:'art/night.png'}}},
    ...Array.from({length:16}, (_,i)=>({
      id:i+3,run_id:42,kind:i<14?'tool_result':'visual_checkpoint',
      payload:{id:'art'+(i+1),name:i<4?'local_art':'screenshot',visual:'jpeg'+i,visual_kind:i<4?'art':'page',
        output:i===0?'Local artwork saved to art/night.png':''},
    })),
    {id:19,run_id:42,kind:'done',text:'final'},
    {id:20,run_id:42,kind:'run_completed'},
  ];
  const win={
    gregalSession:'a',
    gregalVisual:(_,data)=>frames.push(data.visual),
    gregal:{add:()=> 'receipt',api: async()=>jsonResponse({next:20,events})},
  };
  const {restoreSummary}=await module(win);
  const state={last_run_id:42,transcript:[{role:'user',content:'website'},{role:'assistant',content:'final'}]};
  await restoreSummary(state,'a',()=>true);
  assert.deepEqual(frames,Array.from({length:16},(_,i)=>'jpeg'+i));
});
