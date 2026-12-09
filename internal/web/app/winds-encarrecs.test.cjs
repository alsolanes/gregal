// Encàrrecs d'un vent al seu xat (winds-encarrecs.js): la franja amb els que
// treballen i els últims acabats, Atura i Reprèn.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'winds-encarrecs.js'), 'utf8');
const tick = () => new Promise(r => setTimeout(r, 5));

class Node {
  constructor(tag) { this.tagName = tag; this.children = []; this.className = ''; this.textContent = ''; this.dataset = {}; this.attrs = {}; this.parent = null; this.hidden = false; }
  append(...ns) { for (const n of ns) { n.parent = this; this.children.push(n); } }
  replaceChildren(...ns) { this.children = []; this.append(...ns); }
  before(n) { const i = this.parent.children.indexOf(this); n.parent = this.parent; this.parent.children.splice(i, 0, n); }
  setAttribute(k, v) { this.attrs[k] = v; }
  get isConnected() { let n = this; while (n.parent) n = n.parent; return n.root === true; }
  all(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.all(pred, out); } return out; }
  text() { return this.textContent + ' ' + this.children.map(c => c.text()).join(' '); }
}

function load(items) {
  const calls = [];
  const window = {
    api: async (url, opts = {}) => {
      calls.push([url, opts.method || 'GET', opts.body ? JSON.parse(opts.body) : undefined]);
      return { ok: true, status: 200, json: async () => ({ items }), text: async () => '' };
    },
  };
  const document = { documentElement: { lang: 'ca' }, createElement: tag => new Node(tag) };
  vm.runInNewContext(source, { window, document, setTimeout: () => 0, clearTimeout() {}, encodeURIComponent, JSON, Date, Math, String });
  return { E: window.gregalEncarrecs, calls };
}

const now = new Date().toISOString();
const old = new Date(Date.now() - 3 * 24 * 3600 * 1000).toISOString();

test('es veuen els que treballen i els acabats recents, no els vells', () => {
  const { E } = load([]);
  const shown = E.visible([
    { id: 'a', state: 'running', updated: old },
    { id: 'b', state: 'done', updated: now },
    { id: 'c', state: 'failed', updated: old },
  ], Date.now());
  assert.deepEqual(shown.map(i => i.id), ['a', 'b']);
  assert.equal(E.spent(30), 'menys d’un minut');
  assert.equal(E.spent(3900), '1 h 5 min');
});

test('la franja surt abans del fil amb Atura per al que treballa i Reprèn per al que es va quedar a mitges', async () => {
  const { E, calls } = load([
    { id: 'enc-1', goal: 'Fes-me un joc', state: 'running', steps: 12, active_s: 600, updated: now },
    { id: 'enc-2', goal: 'Una web de receptes', state: 'blocked', reason: 'budget', resumable: true, steps: 400, active_s: 28800, updated: now },
    { id: 'enc-3', goal: 'Un informe', state: 'done', steps: 3, active_s: 90, updated: now },
  ]);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  E.mount(messages, 'xaloc');
  await tick();
  assert.equal(calls[0][0], '/api/winds/encarrecs?wind=xaloc');
  const bar = page.children[0];
  assert.equal(bar.className, 'vw-encarrecs');
  assert.equal(bar.hidden, false);
  const rows = bar.children;
  assert.equal(rows.length, 3);
  assert.match(rows[0].text(), /Fes-me un joc.*Treballant en segon pla.*10 min.*12 passos.*Atura/s);
  assert.match(rows[1].text(), /Et necessita · ha arribat al límit.*Reprèn/s);
  assert.equal(rows[2].all(n => n.tagName === 'button').length, 0, 'un de fet no té botons');

  rows[1].all(n => n.tagName === 'button')[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/encarrecs', 'POST', { id: 'enc-2', action: 'resume' }]);
  rows[0].all(n => n.tagName === 'button')[0].onclick();
  await tick();
  assert.deepEqual(calls.filter(c => c[1] === 'POST')[1][2], { id: 'enc-1', action: 'stop' });
});

test('sense encàrrecs la franja queda amagada', async () => {
  const { E } = load([]);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  E.mount(messages, 'xaloc');
  await tick();
  assert.equal(page.children[0].hidden, true);
});
