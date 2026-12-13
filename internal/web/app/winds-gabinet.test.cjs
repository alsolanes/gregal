// Cap de gabinet a la web (winds-gabinet.js): quan va a l'equip, la barra amb
// cada treballador i el seu estat, @nom en tocar-lo i el resultat plegat.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'winds-gabinet.js'), 'utf8');
const tick = () => new Promise(r => setTimeout(r, 5));

class Node {
  constructor(tag) { this.tagName = tag; this.children = []; this.className = ''; this.textContent = ''; this.style = { setProperty() {} }; this.attrs = {}; this.parent = null; this.listeners = {}; }
  append(...ns) { for (const n of ns) { n.parent = this; this.children.push(n); } }
  replaceChildren(...ns) { this.children = []; this.append(...ns); }
  before(n) { const i = this.parent.children.indexOf(this); n.parent = this.parent; this.parent.children.splice(i, 0, n); }
  remove() { if (this.parent) this.parent.children = this.parent.children.filter(c => c !== this); this.parent = null; }
  setAttribute(k, v) { this.attrs[k] = v; }
  get isConnected() { let n = this; while (n.parent) n = n.parent; return n.root === true; }
  get classList() { const self = this; return { toggle(c, on) { const set = new Set(self.className.split(' ').filter(Boolean)); if (on) set.add(c); else set.delete(c); self.className = [...set].join(' '); } }; }
  focus() { this.focused = true; }
  dispatchEvent(e) { (this.listeners[e.type] || []).forEach(f => f(e)); }
  all(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.all(pred, out); } return out; }
  text() { return this.textContent + this.children.map(c => c.text()).join(' '); }
}

function load(responses) {
  const calls = [];
  const window = {
    gregalModelFilters: require('./model-filters.js'),
    api: async (url, opts = {}) => {
      calls.push([url, opts.method || 'GET', opts.body ? JSON.parse(opts.body) : undefined]);
      const r = responses(url, opts);
      return { ok: r.status === undefined, status: r.status || 200, json: async () => r, text: async () => 'no' };
    },
    gregalWinds: { face: w => Object.assign(new Node('svg'), { face: w }) },
  };
  const document = { documentElement: { lang: 'ca' }, createElement: tag => new Node(tag) };
  vm.runInNewContext(source, { window, document, setTimeout: (fn, ms) => setTimeout(fn, Math.min(ms, 1)), Event: class { constructor(type) { this.type = type; } }, encodeURIComponent, JSON, Promise, Map, Set, RegExp, String });
  return { G: window.gregalGabinet, calls };
}

const team = { run: 'working', workers: [
  { id: 'gab-1', name: 'Ratxa', role: 'Recerca', color: '#9EDBF0', state: 'working', step: 'web_search' },
  { id: 'gab-2', name: 'Brisa', role: 'Redacció', color: '#C8E6A0', state: 'waiting' }] };

test('els encàrrecs grans van a l’equip; amb «Amb equip» hi va tot', () => {
  const { G } = load(() => ({}));
  assert.equal(G.wants('quin temps fa?', 'auto'), false);
  assert.equal(G.wants('quin temps fa?', 'gabinet'), true);
  assert.equal(G.wants('Necessito:\n- un estudi de mercat de bicicletes\n- un pla de preus per a tres gammes\n- un esborrany de web amb les seccions', 'auto'), true);
  assert.equal(G.wants(Array(130).fill('paraula').join(' '), 'auto'), true);
  assert.equal(G.wants(Array(130).fill('paraula').join(' '), 'mestral'), false, 'un vent triat a mà mana');
});

test('el botó «Amb equip» només és a la portada i canvia a qui va', () => {
  const { G } = load(() => ({}));
  assert.equal(G.toggle({ view: 'chat', recipient: 'auto' }), null);
  const state = { view: 'home', recipient: 'auto' };
  const b = G.toggle(state);
  assert.equal(b.attrs['aria-pressed'], 'false');
  b.onclick();
  assert.equal(state.recipient, 'gabinet');
  assert.equal(b.attrs['aria-pressed'], 'true');
  b.onclick();
  assert.equal(state.recipient, 'auto');
});

test('crear un fil del cap no l’engega: el missatge hi va en directe', async () => {
  const { G, calls } = load(() => ({ rotllana: { id: 'fil-1', name: 'x', members: ['gregal'] }, gabinet: { run: 'idle', workers: [] } }));
  const rot = await G.create('Prepara un informe', '/proj');
  assert.equal(rot.id, 'fil-1');
  assert.deepEqual(calls[0], ['/api/winds/gabinet', 'POST', { name: 'Prepara un informe', workspace: '/proj' }]);
});

test('la barra mostra cada treballador amb el seu estat i tocar-lo escriu @nom', async () => {
  const history = [{ from: 'user', text: 'informe' }];
  const { G } = load(url => (url.includes('fil-1') ? { gabinet: team, history, busy: true } : { status: 404 }));
  const page = Object.assign(new Node('main'), { root: true }), messages = new Node('div');
  page.append(messages);
  const input = Object.assign(new Node('textarea'), { value: 'més curt' });
  let repainted = 0;
  await G.mount(messages, { id: 'fil-1' }, { input: () => input, busy: () => false, onHistory: () => { repainted++; } });
  const bar = page.children[0];
  assert.equal(bar.className, 'vw-gabinet');
  const chips = bar.all(n => n.className.startsWith('vw-gabinet-chip'));
  assert.equal(chips.length, 2);
  assert.match(chips[0].className, /is-working/);
  assert.match(chips[0].text(), /Ratxa.*Recerca.*web search/);
  assert.match(chips[1].text(), /espera/);
  assert.match(bar.text(), /L’equip hi treballa/);
  assert.equal(repainted, 1, 'el primer cop es repinta perquè els resultats surtin amb cara');
  chips[1].onclick();
  assert.equal(input.value, '@Brisa més curt');
  // Un fil que no és del cap: cap barra.
  const other = new Node('div'); page.append(other);
  await G.mount(other, { id: 'normal' }, { input: () => input, busy: () => false, onHistory() {} });
  assert.equal(page.children.filter(n => n.className === 'vw-gabinet').length, 1);
  page.root = false; // tancar el fil atura el seguiment
});

test('el resultat d’un treballador surt plegat, net i sempre el mateix node', async () => {
  const { G } = load(() => ({ gabinet: team, history: [], busy: false }));
  const page = Object.assign(new Node('main'), { root: true }), messages = new Node('div');
  page.append(messages);
  await G.mount(messages, { id: 'fil-1' }, { input: () => null, busy: () => true, onHistory() {} });
  await tick();
  const item = { id: 'm1', from: 'pet', speaker_id: 'gab-1', speaker_name: 'Ratxa', kind: 'worker', text: 'Ratxa: ## He trobat 3 opcions\n\nDetall…' };
  const row = G.workerRow(item, 'fil-1');
  assert.equal(row.tagName, 'details');
  assert.match(row.text(), /Ratxa Recerca\s+He trobat 3 opcions/);
  assert.doesNotMatch(row.text(), /Ratxa: /);
  assert.equal(G.workerRow(item, 'fil-1'), row);
  page.root = false;
});

test('un fil amb els teus vents pot posar-se cap de gabinet i treure-se’l', async () => {
  let chief = false;
  const { G, calls } = load((url, opts) => {
    if (opts.method === 'POST') { chief = JSON.parse(opts.body).chief; return { rotllana: { id: 'fil-2', members: chief ? ['llevantada', 'gregal'] : ['llevantada', 'gregal'] } }; }
    return chief ? { gabinet: { run: 'idle', workers: [] }, history: [], busy: false } : { status: 404 };
  });
  const page = Object.assign(new Node('main'), { root: true }), messages = new Node('div');
  page.append(messages);
  const chat = { id: 'fil-2', members: ['llevantada'] };
  const hooks = { input: () => null, busy: () => false, onHistory() {} };
  await G.mount(messages, chat, hooks);
  let bar = page.children[0];
  assert.equal(bar.className, 'vw-gabinet vw-gabinet-off');
  assert.match(bar.text(), /Afegeix el cap de gabinet/);
  await bar.all(n => n.tagName === 'button')[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/gabinet', 'POST', { rotllana: 'fil-2', chief: true }]);
  assert.deepEqual(chat.members, ['llevantada', 'gregal'], 'el cap entra al fil');
  bar = page.children[0];
  assert.equal(bar.className, 'vw-gabinet');
  const leave = bar.all(n => n.className === 'vw-gabinet-leave')[0];
  assert.ok(leave, 'amb el cap, es pot treure');
  leave.onclick();
  await tick();
  assert.deepEqual(calls.filter(c => c[1] === 'POST')[1], ['/api/winds/gabinet', 'POST', { rotllana: 'fil-2', chief: false }]);
  assert.equal(page.children[0].className, 'vw-gabinet vw-gabinet-off', 'torna el botó per posar-lo');
  assert.equal(G.has('fil-2'), false);
  page.root = false;
});

test('team selectors exclude non-chat models and show missing selections as unavailable', async () => {
  const { G } = load(url => {
    if (url === '/api/models') return { models: { local: ['chat', 'flux', 'chat'] }, kinds: { 'local/flux': 'image' } };
    if (url === '/api/winds/gabinet/models') return { models: {chief: 'local/missing'} };
    return { gabinet: team, history: [], busy: false };
  });
  const page = Object.assign(new Node('main'), { root: true }), messages = new Node('div');
  page.append(messages);
  try {
    await G.mount(messages, { id: 'models' }, { input: () => null, busy: () => true, onHistory() {} });
    await tick();
    const selects = page.all(n => n.tagName === 'select');
    assert.equal(selects.length, 2);
    assert.deepEqual(selects[0].children.map(o => o.value), ['', 'local/missing', 'local/chat']);
    assert.equal(selects[0].children[1].disabled, true);
    assert.deepEqual(selects[1].children.map(o => o.value), ['', 'local/chat']);
  } finally { page.root = false; }
});

test('team model picker recovers without closing the conversation', async () => {
  const { G } = load(url => {
    if (url === '/api/models') return { status:503 };
    if (url === '/api/models?refresh=1') return { models:{ local:['chat'] } };
    if (url === '/api/winds/gabinet/models') return { models:{} };
    return { gabinet: team, history: [], busy:false };
  });
  const page = Object.assign(new Node('main'), {root:true}), messages = new Node('div');
  page.append(messages);
  try {
    await G.mount(messages, {id:'retry'}, {input: () => null, busy: () => true, onHistory() {}});
    await tick();
    const [retry] = page.all(n => n.textContent === 'Reintenta carregar els models');
    retry.onclick();
    await tick();
    assert.equal(page.all(n => n.tagName === 'select').length, 2);
    assert.equal(page.all(n => n === retry).length, 0);
  } finally { page.root = false; }
});
