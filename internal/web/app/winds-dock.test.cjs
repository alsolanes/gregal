// La pestanya dels vents a la vora de l'escriptori (winds-dock.js): quin vent
// li diu la pàgina, amb quines novetats i quin menú, i què fan els seus clics.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'winds-dock.js'), 'utf8');
const tick = () => new Promise(r => setTimeout(r, 0));

function load({ product = 'vents', winds, threads, news = {}, pinned = '' } = {}) {
  const sent = [], opened = [], store = { gregal_dock_wind: pinned };
  let onDock = null, newsListener = null;
  const node = () => ({ tagName: 'svg', attrs: {}, setAttribute(k, v) { this.attrs[k] = v; }, getAttribute(k) { return this.attrs[k] ?? null; }, querySelectorAll: () => [] });
  const box = { style: {}, children: [], setAttribute() {}, append(n) { this.children.push(n); }, replaceChildren(n) { this.children = [n]; }, remove() {}, get firstChild() { return this.children[0]; } };
  const document = {
    readyState: 'complete', body: { append() {} }, addEventListener() {},
    createElement: tag => (tag === 'canvas' ? { getContext: () => ({ drawImage() {} }), toDataURL: () => 'data:image/png;base64,AAAA' } : box),
  };
  const window = {
    gregalProduct: product,
    gregalDesktop: { mascotWind: info => sent.push(info), onDock: cb => { onDock = cb; } },
    localStorage: { getItem: k => store[k] || null, setItem: (k, v) => { store[k] = v; }, removeItem: k => { delete store[k]; } },
    api: async url => ({ ok: true, json: async () => (url === '/api/winds' ? { winds, avatarTheme: 'cares' } : { threads }) }),
    gregalWinds: {
      face: node, setAvatarTheme() {}, avatarTheme: () => 'cares', watchNews() {},
      newsCount: id => (id ? news[id] || 0 : Object.values(news).reduce((a, b) => a + b, 0)),
      newsWinds: () => Object.keys(news).filter(k => news[k]),
      onNewsChange: cb => { newsListener = cb; },
    },
    gregalWindWorkspace: { openFromDock: async (id, fresh) => { opened.push([id, fresh]); return true; } },
    addEventListener() {},
  };
  class Image { set src(v) { this._src = v; setTimeout(() => this.onload(), 0); } }
  vm.runInNewContext(source, {
    window, document, Image, XMLSerializer: class { serializeToString() { return '<svg/>'; } },
    setTimeout: (fn, ms) => setTimeout(fn, Math.min(ms, 1)), clearTimeout, setInterval: () => 0, encodeURIComponent, JSON, Promise,
  });
  return { sent, opened, store, dock: msg => onDock(msg), news, ping: () => newsListener() };
}

const WINDS = [
  { id: 'gregal', name: 'Gregal', color: '#F5B45D' }, { id: 'marinada', name: 'Marinada', color: '#efc69a' },
  ...['a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i'].map(id => ({ id, name: id.toUpperCase(), color: 'blau' })),
  { id: 'ponent', name: 'Ponent', color: '#8899aa' },
];
const settle = async () => { for (let i = 0; i < 20; i++) await tick(); await new Promise(r => setTimeout(r, 20)); };

test('Gregal Codi has no winds: the page tells the dock so and does nothing else', async () => {
  const d = load({ product: 'codi', winds: WINDS, threads: [] });
  await settle();
  assert.deepEqual(d.sent, [null]);
});

test('the wind of the last conversation goes to the dock, with its face, colour, news and a short menu', async () => {
  const d = load({ winds: WINDS, threads: [{ wind: 'ponent' }, { wind: 'marinada' }, { wind: 'ponent' }], news: { marinada: 2 } });
  await settle();
  const info = d.sent.at(-1);
  assert.equal(info.id, 'ponent');
  assert.equal(info.name, 'Ponent');
  assert.equal(info.color, '#8899aa');
  assert.match(info.face, /^data:image\/png;base64,/);
  assert.equal(info.news, 2, 'every unread voice counts');
  assert.equal(info.pinned, '');
  // Les converses recents primer, després Gregal i la resta; vuit com a molt.
  assert.deepEqual(Array.from(info.choices, c => c.id), ['ponent', 'marinada', 'gregal', 'a', 'b', 'c', 'd', 'e']);
  // Una novetat nova mou el comptador.
  d.news.ponent = 1;
  d.ping();
  await settle();
  assert.equal(d.sent.at(-1).news, 3);
  // Res de nou, res a enviar.
  const n = d.sent.length;
  d.ping();
  await settle();
  assert.equal(d.sent.length, n, 'nothing new, nothing sent');
});

test('dock clicks: the face opens the wind (or the one that wrote), + opens a new chat, the menu pins', async () => {
  const d = load({ winds: WINDS, threads: [{ wind: 'marinada' }], news: {} });
  await settle();
  await d.dock({ action: 'open', id: 'marinada' });
  await d.dock({ action: 'new', id: 'marinada' });
  assert.deepEqual(d.opened, [['marinada', false], ['marinada', true]]);
  // Si un altre vent t'ha escrit, la cara porta a aquell.
  d.news.ponent = 1;
  await d.dock({ action: 'open', id: 'marinada' });
  assert.deepEqual(d.opened.at(-1), ['ponent', false]);
  // Fixar: queda desat i la pestanya canvia de vent.
  await d.dock({ action: 'pin', id: 'gregal' });
  await settle();
  assert.equal(d.store.gregal_dock_wind, 'gregal');
  assert.equal(d.sent.at(-1).id, 'gregal');
  assert.equal(d.sent.at(-1).pinned, 'gregal');
  assert.equal(d.sent.at(-1).choices[0].id, 'gregal');
  // «El de l'última conversa» treu el fixat.
  await d.dock({ action: 'pin', id: '' });
  await settle();
  assert.equal(d.store.gregal_dock_wind, undefined);
  assert.equal(d.sent.at(-1).pinned, '');
});
