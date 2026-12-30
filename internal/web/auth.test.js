const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const html = (fs.readFileSync(path.join(__dirname, 'index.html'), 'utf8') + '\n' + fs.readFileSync(path.join(__dirname, 'app/main.js'), 'utf8'));
const setup = html.slice(html.indexOf('const desktopToken ='), html.indexOf('// Fora de línia:'));
const api = html.slice(html.indexOf('async function api('), html.indexOf('async function stream('));

function runtime({ desktop, search = '', statuses = [200], storageBlocked = false } = {}) {
  const calls = { storage: [], requests: [], prompts: 0, cleanURL: 0 };
  const context = {
    window: { gregalDesktop: desktop, gregalSession: 'session-test', gregalT: key => key },
    localStorage: {
      getItem(key) { calls.storage.push(['get', key]); if (storageBlocked) throw new Error('Blocked'); return 'browser-token'; },
      setItem(key, value) { calls.storage.push(['set', key, value]); },
    },
    location: { search, pathname: '/' },
    history: { replaceState() { calls.cleanURL++; } },
    URLSearchParams,
    prompt() { calls.prompts++; return 'replacement-token'; },
    marcaOffline() {},
    async fetch(url, options) { calls.requests.push({ url, ...options }); return { status: statuses.shift() ?? 200 }; },
  };
  // La pantalla d'entrada (demanaCredencials) necessita una pàgina; aquí la
  // substitueix un doble que compta les vegades que es demana i torna un token.
  context.demanaCredencials = async () => { calls.prompts++; return 'replacement-token'; };
  const code = setup.replace(/(?:async )?function demanaCredencials\(\) \{[\s\S]*?\r?\n\}\r?\n(?:async function obreCredencials\(\) \{[\s\S]*?\r?\n\}\r?\n)?/, '');
  vm.runInNewContext(code + api + '\nthis.request = api;', context);
  return { context, calls };
}

test('desktop bridge token takes precedence without browser persistence', async () => {
  const { context, calls } = runtime({ desktop: { apiToken: 'bridge-token' }, search: '?token=url-token' });
  await context.request('/api/state');
  assert.equal(calls.requests[0].headers.Authorization, 'Bearer bridge-token');
  assert.equal(calls.requests[0].headers['X-Gregal-Session'], 'session-test');
  assert.deepEqual(calls.storage, []);
  assert.equal(calls.cleanURL, 1);
});

test('empty desktop token does not reuse browser credentials or prompt on rejection', async () => {
  const { context, calls } = runtime({ desktop: { apiToken: '' }, statuses: [401] });
  await assert.rejects(context.request('/api/state'), /auth.required/);
  assert.equal(calls.requests[0].headers.Authorization, undefined);
  assert.deepEqual(calls.storage, []);
  assert.equal(calls.prompts, 0);
});

test('legacy browser token URLs remain compatible and are cleared', async () => {
  const { context, calls } = runtime({ search: '?token=url-token' });
  await context.request('/api/state');
  assert.equal(calls.requests[0].headers.Authorization, 'Bearer url-token');
  assert.equal(calls.cleanURL, 1);
  assert.ok(calls.storage.some(([action, key, value]) => action === 'set' && key === 'gregal_token' && value === 'url-token'));
});

test('blocked browser storage does not prevent API requests', async () => {
  const { context, calls } = runtime({ storageBlocked: true });
  await context.request('/api/state');
  assert.equal(calls.requests[0].headers.Authorization, undefined);
});

test('a rejected replacement token triggers at most one retry', async () => {
  const { context, calls } = runtime({ statuses: [401, 401] });
  await assert.rejects(context.request('/api/state'), /auth.required/);
  assert.equal(calls.prompts, 1);
  assert.equal(calls.requests.length, 2);
});


function reads() {
  const calls = [];
  const scope = {fetch:(url,opts) => new Promise(resolve=>calls.push({url,opts,reply:body=>resolve(new Response(body))}))};
  const source = html.slice(html.indexOf('const activeReads ='),html.indexOf('// Fora de línia:'));
  vm.runInNewContext(source,scope);
  function get(url,session='A',auth='first',options={}) {
    return scope.fetchForView(url,{headers:{Authorization:auth,'X-Gregal-Session':session},...options});
  }
  return {calls,get};
}

test('overlapping reads share one request and have independent bodies, with no cache after completion',async()=>{
  const {calls,get}=reads();
  const first=get('/api/state'),second=get('/api/state'),third=get('/api/state');
  assert.equal(calls.length,1);
  calls[0].reply('{"ok":1}');
  const bodies=await Promise.all([first,second,third].map(async r=>(await r).json()));
  assert.deepEqual(bodies,[{ok:1},{ok:1},{ok:1}]);
  const next=get('/api/state');
  assert.equal(calls.length,2);
  calls[1].reply('fresh');
  assert.equal(await (await next).text(),'fresh');
});

test('read sharing never crosses session or credential, signal, conditional, query, stream or write boundaries',async()=>{
  const {calls,get}=reads();
  const ops=[
    get('/api/state'),get('/api/state','B'),get('/api/state','A','other'),
    get('/api/state?conversation=1'),
    ...[1,2].flatMap(()=>[
      get('/api/state','A','first',{signal:new AbortController().signal}),
      get('/api/state','A','first',{headers:{'If-None-Match':'a'}}),
      get('/api/v2/events'),get('/api/file?path=index.js'),
    ]),
  ];
  assert.equal(calls.length,ops.length);
  calls.forEach(c=>c.reply('ok'));await Promise.all(ops);
  calls.length=0;
  const a=get('/api/winds'),write=get('/api/winds','A','first',{method:'POST'}),b=get('/api/winds');
  assert.equal(calls.length,3);
  calls[1].reply('saved');await write;
  const c=get('/api/winds');
  assert.equal(calls.length,4);
  calls[0].reply('a');calls[2].reply('b');calls[3].reply('c');
  assert.deepEqual(await Promise.all([a,b,c].map(async r=>(await r).text())),['a','b','c']);
});
