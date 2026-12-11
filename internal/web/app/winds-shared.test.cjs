// Xats compartits entre persones a la web (winds-shared.js): com es veu qui
// parla (tu, una altra persona, un vent), un xat sense vents i afegir-n'hi.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'winds-shared.js'), 'utf8');
const gabinetSource = fs.readFileSync(path.join(__dirname, 'winds-gabinet.js'), 'utf8');
const tick = () => new Promise(r => setTimeout(r, 5));

class Node {
  constructor(tag) { this.tagName = tag; this.children = []; this.className = ''; this.textContent = ''; this.attrs = {}; this.parent = null; this.listeners = {}; this.dataset = {}; this.value = ''; this.style = { setProperty() {} }; }
  append(...ns) { for (const n of ns) { if (typeof n === 'string') n = Object.assign(new Node('#text'), { textContent: n }); n.parent = this; this.children.push(n); } }
  replaceChildren(...ns) { this.children = []; this.append(...ns); }
  remove() { if (this.parent) this.parent.children = this.parent.children.filter(c => c !== this); }
  setAttribute(k, v) { this.attrs[k] = v; }
  addEventListener(type, fn) { (this.listeners[type] = this.listeners[type] || []).push(fn); }
  get classList() { const self = this; return { add(c) { self.className = (self.className + ' ' + c).trim(); }, contains(c) { return self.className.split(' ').includes(c); } }; }
  get isConnected() { return true; }
  focus() {}
  dispatchEvent() {}
  showModal() { this.attrs.open = ''; }
  close() { delete this.attrs.open; (this.listeners.close || []).forEach(f => f()); }
  requestSubmit() { this.onsubmit?.({ preventDefault() {} }); }
  all(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.all(pred, out); } return out; }
  text() { return this.textContent + this.children.map(c => c.text()).join(' '); }
}

function load(responses, { gabinet = false } = {}) {
  const calls = [], created = [];
  const body = new Node('body');
  const document = {
    documentElement: { lang: 'ca' }, readyState: 'complete', body,
    createElement: tag => { const n = new Node(tag); created.push(n); return n; },
    createElementNS: (_, tag) => new Node(tag),
    querySelector: sel => (sel.includes('vw-error') ? created.filter(n => n.className === 'vw-error').pop() : null),
  };
  const window = {
    api: async (url, opts = {}) => {
      calls.push([url, opts.method || 'GET', opts.body ? JSON.parse(opts.body) : undefined]);
      const r = responses(url, opts);
      return { ok: r.status === undefined, status: r.status || 200, json: async () => r, text: async () => 'no' };
    },
    location: { search: '' },
    gregalWinds: { face: w => Object.assign(new Node('svg'), { face: w }) },
    gregalWindIcon: () => new Node('svg'),
  };
  // Els temporitzadors llargs (refresc i sondeig) no corren a la prova.
  const later = (fn, ms) => (ms >= 1000 ? 0 : setTimeout(fn, 0));
  const ctx = vm.createContext({ window, document, setTimeout: later, clearTimeout() {}, setInterval() {}, confirm: () => true, URLSearchParams, encodeURIComponent, JSON, Promise, Set, Map, String, RegExp, Event: class { constructor(type) { this.type = type; } } });
  if (gabinet) vm.runInContext(gabinetSource, ctx); // la barra de l'equip i els resultats plegats
  vm.runInContext(source, ctx);
  return { S: window.gregalShared, calls, body };
}

const chat = { id: 'xat-1', name: 'Excursió', owner: 'aleix', mine: true, people: [{ name: 'carla', status: 'accepted' }, { name: 'pere', status: 'invited' }], winds: [{ id: 'mestral', name: 'Mestral' }] };

test('al fil es veu qui parla: tu, una altra persona o un vent', async () => {
  const history = [
    { from: 'user', mine: true, author: 'aleix', speaker_name: 'aleix', text: 'Quedem dissabte?' },
    { from: 'user', mine: false, author: 'carla', speaker_name: 'carla', text: 'Sí!' },
    { from: 'wind', speaker_id: 'mestral', speaker_name: 'Mestral', text: 'Farà sol.' },
  ];
  const { S } = load(url => (url.startsWith('/api/winds/shared/chat?id=xat-1') ? { history, busy: false } : {}));
  const content = new Node('section');
  S.view(content, { chat, back() {} });
  await tick();
  assert.match(content.text(), /aleix, carla · Mestral/, 'qui hi és: les persones que hi han entrat i els vents');
  const rows = content.all(n => n.tagName === 'article');
  assert.equal(rows.length, 3);
  assert.equal(rows[0].className, 'vw-message vw-user');
  assert.match(rows[0].text(), /Tu/);
  assert.equal(rows[1].children[0].textContent, 'C', 'una altra persona surt amb la seva inicial');
  assert.match(rows[1].text(), /carla/);
  assert.equal(rows[2].children[0].tagName, 'svg', 'un vent surt amb la seva cara');
});

test('escriure al grup envia el missatge i pinta la resposta', async () => {
  const { S, calls } = load((url, opts) => (opts.method === 'POST'
    ? { history: [{ from: 'user', mine: true, text: 'hola' }, { from: 'wind', speaker_id: 'mestral', speaker_name: 'Mestral', text: 'Bon dia' }] }
    : { history: [] }));
  const content = new Node('section');
  S.view(content, { chat, back() {} });
  await tick();
  const form = content.all(n => n.tagName === 'form')[0], input = content.all(n => n.tagName === 'textarea')[0];
  input.value = 'hola';
  await form.onsubmit({ preventDefault() {} });
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/shared/chat', 'POST', { id: 'xat-1', message: 'hola' }]);
  assert.match(content.text(), /Bon dia/);
});

function catalog(extra = () => ({})) {
  return (url, opts) => (url === '/api/winds/shared' && opts.method !== 'POST' ? { me: 'aleix', chats: [], invites: [] }
    : url === '/api/winds/shared/people' ? { people: ['carla'] }
      : url === '/api/winds' ? { winds: [{ id: 'mestral', name: 'Mestral' }, { id: 'xaloc', name: 'Xaloc' }] }
        : extra(url, opts));
}

test('es pot crear un xat compartit sense vents: és un xat entre persones', async () => {
  const { S, calls, body } = load(catalog(url => (url === '/api/winds/shared' ? { chat: { id: 'nou' } } : {})));
  await S.refresh();
  const nav = new Node('nav');
  S.nav(nav, { open() {}, active: null });
  assert.equal(nav.children.length, 0, 'sense xats compartits, la barra no en diu res');
  S.create();
  await tick();
  const dialog = body.children.find(n => n.tagName === 'dialog');
  assert.match(dialog.text(), /Vents que hi parlen \(opcional\)/);
  dialog.all(n => n.tagName === 'input' && !n.type)[0].value = 'Només persones';
  dialog.all(n => n.type === 'checkbox').find(b => b.value === 'carla').checked = true;
  dialog.all(n => n.tagName === 'button' && n.textContent === 'Convida')[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/shared', 'POST', { name: 'Només persones', people: ['carla'], winds: [] }]);
});

test('el propietari hi afegeix vents quan vol, des del mateix xat', async () => {
  const saved = { ...chat, winds: [{ id: 'mestral', name: 'Mestral' }, { id: 'xaloc', name: 'Xaloc' }] };
  const { S, calls, body } = load(catalog((url, opts) => (opts.method === 'POST' ? { chat: saved } : { history: [] })));
  const content = new Node('section');
  S.view(content, { chat: { ...chat, winds: [] }, back() {} });
  await tick();
  assert.match(content.text(), /aleix, carla · sense vents/);
  content.all(n => n.tagName === 'button' && n.textContent === 'Vents')[0].onclick();
  await tick();
  const dialog = body.children.find(n => n.tagName === 'dialog');
  dialog.all(n => n.type === 'checkbox').forEach(b => { b.checked = true; });
  dialog.all(n => n.tagName === 'button' && n.textContent === 'Desa')[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/shared', 'POST', { id: 'xat-1', name: 'Excursió', people: ['carla', 'pere'], winds: ['mestral', 'xaloc'] }]);
  assert.match(content.text(), /aleix, carla · Mestral, Xaloc/);
});

test('un convidat no pot canviar els vents', async () => {
  const { S } = load(() => ({ history: [] }));
  const content = new Node('section');
  S.view(content, { chat: { ...chat, mine: false }, back() {} });
  await tick();
  assert.equal(content.all(n => n.tagName === 'button' && n.textContent === 'Vents').length, 0);
});

// --- El cap de gabinet en un xat compartit ---

const team = { run: 'working', workers: [{ id: 'gab-1', name: 'Ratxa', role: 'Recerca', color: '#29ADFF', state: 'working', step: 'web_search' }, { id: 'gab-2', name: 'Brisa', role: 'Redacció', state: 'waiting' }] };
const chiefHistory = [
  { from: 'user', mine: false, author: 'carla', speaker_id: 'user:carla', speaker_name: 'carla', text: 'Prepareu un informe de rutes' },
  { from: 'pet', speaker_id: 'gregal', speaker_name: 'Gregal', kind: 'gabinet-plan', text: 'Ho reparteixo: Ratxa (recerca), Brisa (redacció).' },
  { from: 'pet', speaker_id: 'gab-1', speaker_name: 'Ratxa', kind: 'worker', text: 'Tres rutes trobades' + String.fromCharCode(10) + 'Detall…' },
];

test('el propietari hi posa el cap de gabinet i la barra de l’equip hi surt', async () => {
  const { S, calls } = load((url, opts) => (url === '/api/winds/gabinet' ? { chat: { ...chat, chief: { id: 'gregal', name: 'Gregal' } }, gabinet: { run: 'idle', workers: [] } } : { history: [] }), { gabinet: true });
  const content = new Node('section');
  S.view(content, { chat: { ...chat }, back() {} });
  await tick();
  const bar = content.all(n => n.className === 'vw-gabinet')[0];
  assert.equal(bar.hidden, true, 'sense cap no hi ha barra');
  content.all(n => n.tagName === 'button' && n.textContent === 'Afegeix el cap de gabinet')[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/gabinet', 'POST', { shared: 'xat-1', chief: true }]);
  assert.equal(bar.hidden, false);
  assert.match(bar.text(), /L’equip del grup/);
  assert.match(bar.text(), /Treu el cap/, 'el propietari el pot treure des de la barra');
});

test('una convidada veu els treballadors, els seus resultats plegats i el cap amb la seva cara', async () => {
  const { S } = load(url => (url.startsWith('/api/winds/shared/chat?id=xat-1') ? { history: chiefHistory, busy: true, gabinet: team, chat: { chief: { id: 'gregal', name: 'Gregal' } } } : {}), { gabinet: true });
  const content = new Node('section');
  S.view(content, { chat: { ...chat, mine: false }, back() {} });
  await tick();
  const bar = content.all(n => n.className === 'vw-gabinet')[0];
  assert.equal(bar.hidden, false);
  assert.match(bar.text(), /Ratxa/);
  assert.match(bar.text(), /web search/, 'es veu l’eina que fa servir');
  assert.doesNotMatch(bar.text(), /Treu el cap/, 'només el propietari treu el cap');
  assert.equal(content.all(n => n.tagName === 'button' && n.textContent === 'Afegeix el cap de gabinet').length, 0);
  const folded = content.all(n => n.tagName === 'details');
  assert.equal(folded.length, 1, 'el resultat del treballador surt plegat');
  assert.match(folded[0].text(), /Tres rutes trobades/);
  const plan = content.all(n => n.tagName === 'article').find(a => /Ho reparteixo/.test(a.text()));
  assert.equal(plan.children[0].tagName, 'svg', 'el cap surt amb la seva cara');
  assert.doesNotMatch(content.text(), /Els vents hi pensen/, 'amb cap, l’estat és a la barra');
});

test('tocar un treballador hi escriu @nom', async () => {
  const { S } = load(() => ({ history: [], gabinet: team }), { gabinet: true });
  const content = new Node('section');
  S.view(content, { chat: { ...chat, mine: false }, back() {} });
  await tick();
  const chip = content.all(n => n.tagName === 'button' && /vw-gabinet-chip/.test(n.className))[0];
  chip.onclick();
  assert.equal(content.all(n => n.tagName === 'textarea')[0].value, '@Ratxa ');
});
