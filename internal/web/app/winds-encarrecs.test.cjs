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
  constructor(tag) { this.tagName = tag; this.children = []; this.className = ''; this.textContent = ''; this.dataset = {}; this.attrs = {}; this.parent = null; this.hidden = false; this.open = false; }
  get parentNode() { return this.parent; }
  get firstChild() { return this.children[0] || null; }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  get nextSibling() { const p = this.parent; return p ? p.children[p.children.indexOf(this) + 1] || null : null; }
  append(...ns) { for (const n of ns) { n.remove(); n.parent = this; this.children.push(n); } }
  insertBefore(n, ref) { n.remove(); n.parent = this; this.children.splice(this.children.indexOf(ref), 0, n); }
  remove() { if (this.parent) { this.parent.children.splice(this.parent.children.indexOf(this), 1); this.parent = null; } }
  showModal() { this.open = true; }
  close() { this.open = false; }
  addEventListener() {}
  replaceChildren(...ns) { for (const c of this.children) c.parent = null; this.children = []; this.append(...ns); }
  before(n) { const i = this.parent.children.indexOf(this); n.parent = this.parent; this.parent.children.splice(i, 0, n); }
  setAttribute(k, v) { this.attrs[k] = v; }
  get isConnected() { let n = this; while (n.parent) n = n.parent; return n.root === true; }
  all(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.all(pred, out); } return out; }
  text() { return this.textContent + ' ' + this.children.map(c => c.text()).join(' '); }
}

function load(items, answers = []) {
  const calls = [];
  const window = {
    api: async (url, opts = {}) => {
      calls.push([url, opts.method || 'GET', opts.body ? JSON.parse(opts.body) : undefined]);
      return { ok: true, status: 200, json: async () => ({ items }), text: async () => '' };
    },
  };
  const document = { documentElement: { lang: 'ca' }, createElement: tag => new Node(tag) };
  vm.runInNewContext(source, { window, document, gregalConfirm: async () => answers.shift(), setTimeout: () => 0, clearTimeout() {}, encodeURIComponent, JSON, Date, Math, String });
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
    { id: 'd', state: 'blocked', reason: 'tests', resumable: true, updated: old },
  ], Date.now());
  assert.deepEqual(shown.map(i => i.id), ['a', 'd', 'b']);
  assert.equal(E.spent(30), 'menys d’un minut');
  assert.equal(E.spent(3900), '1 h 5 min');
});

test('els encàrrecs queden dins un diàleg amb Atura per al que treballa i Reprèn per al que es va quedar a mitges', async () => {
  const { E, calls } = load([
    { id: 'enc-1', goal: 'Fes-me un joc', state: 'running', steps: 12, active_s: 600, updated: now },
    { id: 'enc-2', goal: 'Una web de receptes', state: 'blocked', reason: 'budget', resumable: true, steps: 400, active_s: 28800, updated: now },
    { id: 'enc-3', goal: 'Un informe', state: 'done', steps: 3, active_s: 90, updated: now },
  ], [false, true]);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  const panel = E.mount(messages, 'xaloc');
  assert.equal(page.children[0].tagName, 'dialog');
  assert.equal(page.children[0].open, false);
  panel.open();
  assert.equal(page.children[0].open, true);
  await tick();
  assert.equal(calls[0][0], '/api/winds/encarrecs?wind=xaloc');
  const bar = page.children[0].lastChild;
  assert.equal(bar.className, 'vw-encarrecs');
  assert.equal(bar.hidden, false);
  // El que treballa i el que et necessita, a la vista; el fet, plegat a «1 encàrrec acabat».
  assert.equal(bar.children.length, 3);
  const folded = bar.children[2];
  assert.equal(folded.className, 'vw-encarrecs-done');
  assert.equal(folded.open, false);
  assert.equal(folded.children[0].textContent, '1 encàrrec acabat');
  const rows = [bar.children[0], bar.children[1], folded.children[1]];
  assert.match(rows[0].text(), /Fes-me un joc.*Treballant en segon pla · 10 min.*Atura/s);
  assert.match(rows[1].text(), /Et necessita · ha arribat al límit.*Reprèn/s);
  // Un de fet només té ×, per treure'l; el que treballa no en té.
  const doneButtons = rows[2].all(n => n.tagName === 'button');
  assert.equal(doneButtons.length, 1, 'un de fet només es pot treure');
  assert.equal(doneButtons[0].className, 'vw-encarrec-x');
  assert.equal(rows[0].all(n => n.className === 'vw-encarrec-x').length, 0, 'el que treballa no es pot treure');
  assert.equal(rows[1].all(n => n.className === 'vw-encarrec-x').length, 1, 'un d’encallat sí');

  rows[1].all(n => n.tagName === 'button')[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'POST'), ['/api/winds/encarrecs', 'POST', { id: 'enc-2', action: 'resume' }]);
  rows[0].all(n => n.tagName === 'button')[0].onclick();
  await tick();
  assert.deepEqual(calls.filter(c => c[1] === 'POST')[1][2], { id: 'enc-1', action: 'stop' });
  // Treure pregunta: amb un «no» no s'envia res.
  doneButtons[0].onclick();
  await tick();
  assert.equal(calls.filter(c => c[1] === 'POST').length, 2);
  doneButtons[0].onclick();
  await tick();
  assert.deepEqual(calls.find(c => c[1] === 'DELETE')?.slice(0, 2), ['/api/winds/tasks?id=enc-3', 'DELETE']);
});

test('un resultat pendent de segon pla es pot reprendre sense donar la prova per fallida', () => {
  const { E } = load([]);
  const row = E.row({ id: 'bg', state: 'blocked', reason: 'test_pending', resumable: true, goal: 'Informe' }, () => {});
  assert.match(row.text(), /En pausa · pendent del resultat d’una prova.*Reprèn/s);
  assert.doesNotMatch(row.text(), /Et necessita|fallida|pendent de superar/);
});

test('sense encàrrecs la franja queda amagada', async () => {
  const { E } = load([]);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  E.mount(messages, 'xaloc');
  await tick();
  assert.equal(page.children[0].lastChild.hidden, true);
});

// El que fa en segon pla: «què fa ara» a la fila i el bloc del rastre, llegit a trossos.
function loadLive(state) {
  const calls = [];
  const window = {
    api: async (url) => {
      calls.push(url);
      if (url.startsWith('/api/winds/encarrecs/trace')) {
        const body = state.trace.shift() || { seq: state.lastSeq || 0, events: [] };
        return { ok: true, status: 200, json: async () => body };
      }
      return { ok: true, status: 200, json: async () => ({ items: state.items }) };
    },
  };
  const document = { documentElement: { lang: 'ca' }, createElement: tag => new Node(tag) };
  const ctx = { window, document, setTimeout: () => 0, clearTimeout() {}, encodeURIComponent, JSON, Date, Math, String };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds-trace.js'), 'utf8'), ctx);
  vm.runInNewContext(source, ctx);
  return { E: window.gregalEncarrecs, calls };
}

test('en segon pla diu què fa ara i en segueix el rastre amb after fins que acaba', async () => {
  const at = new Date(Date.now() - 65000).toISOString();
  const state = {
    items: [{ id: 'enc-7', goal: 'Una app', state: 'running', steps: 5, active_s: 300, updated: now, now_tool: 'bash', now: 'npm test', now_at: at, trace: true }],
    trace: [{ id: 'enc-7', seq: 2, running: true, events: [
      { seq: 1, kind: 'thinking', step: 5, text: 'Provo els tests' },
      { seq: 2, kind: 'tool', step: 5, id: 't1', tool: 'bash', args: '{"command":"npm test"}' },
    ] }],
  };
  const { E, calls } = loadLive(state);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  const strip = E.mount(messages, 'xaloc', { live: () => false });
  await tick();
  assert.deepEqual(calls.slice(0, 2), ['/api/winds/encarrecs?wind=xaloc', '/api/winds/encarrecs/trace?id=enc-7&after=0']);
  const row = page.children[0].lastChild.children[0];
  assert.match(row.text(), /Treballant en segon pla.*Executant: npm test · 1m 0\ds/s);
  const box = row.all(n => n.tagName === 'details' && n.className === 'vw-trace')[0];
  assert.ok(box, 'hi ha el bloc');
  // Un pas és una crida a una eina (com a la resposta acabada): el que pensa no compta.
  assert.match(box.text(), /1 pas.*Provo els tests.*Executant.*npm test/s);
  assert.doesNotMatch(row.text(), /5 passos/, 'amb rastre, la línia no porta un segon compte');

  // La pròxima lectura demana només el que és nou; la fila i el bloc són els mateixos.
  state.trace.push({ id: 'enc-7', seq: 3, running: true, events: [{ seq: 3, kind: 'tool_result', step: 5, id: 't1', tool: 'bash', ok: true, result: '12 passing' }] });
  await strip.refresh();
  assert.equal(calls.at(-1), '/api/winds/encarrecs/trace?id=enc-7&after=2');
  assert.equal(page.children[0].lastChild.children[0], row);
  assert.match(box.text(), /Ha executat.*12 passing/s);

  // Truncat: es torna a llegir des de zero.
  state.trace.push({ seq: 9, truncated: true, events: [] }, { seq: 9, events: [{ seq: 9, kind: 'thinking', step: 8, text: 'de nou' }] });
  await strip.refresh();
  assert.deepEqual(calls.slice(-2), ['/api/winds/encarrecs/trace?id=enc-7&after=3', '/api/winds/encarrecs/trace?id=enc-7&after=0']);
  assert.match(box.text(), /0 passos.*de nou/s);

  // Acaba: una última lectura i prou; el bloc s'hi queda.
  state.lastSeq = 9;
  state.items = [{ ...state.items[0], state: 'done', now_tool: undefined, now: undefined, now_at: undefined }];
  await strip.refresh();
  assert.equal(calls.at(-1), '/api/winds/encarrecs/trace?id=enc-7&after=9');
  const n = calls.length;
  await strip.refresh();
  assert.equal(calls.length, n + 1, 'només la llista');
  assert.doesNotMatch(row.text(), /Executant/);
  assert.ok(row.all(n => n === box).length, 'el bloc segueix a la fila');
});

test('el torn en directe d’aquesta pàgina ja ensenya el rastre: la franja no el llegeix', async () => {
  const state = { items: [{ id: 'enc-8', goal: 'Una web', state: 'live', steps: 1, active_s: 10, updated: now }], trace: [] };
  const { E, calls } = loadLive(state);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  E.mount(messages, 'xaloc', { live: () => true });
  await tick();
  assert.deepEqual(calls, ['/api/winds/encarrecs?wind=xaloc']);
  assert.match(page.children[0].lastChild.text(), /Treballant · .*Pensant…/s);
});

test('el que treballa al fil obert no és una targeta: és el «treballant» del fil', async () => {
  const state = { items: [
    { id: 'enc-9', goal: 'Una web', state: 'live', thread: 'fil-1', steps: 57, active_s: 1560, created: now, updated: now, trace: true },
    { id: 'enc-10', goal: 'Un altre fil', state: 'running', thread: 'fil-2', steps: 3, active_s: 60, updated: now },
  ], trace: [{ id: 'enc-9', seq: 1, running: true, events: [{ seq: 1, kind: 'tool', step: 1, id: 't1', tool: 'bash', args: '{"command":"ls"}' }] }] };
  const { E, calls } = loadLive(state);
  const page = Object.assign(new Node('div'), { root: true });
  const messages = new Node('div');
  page.append(messages);
  const seen = [];
  E.mount(messages, 'xaloc', { live: () => true, here: () => 'fil-1', traced: () => false, onHere: (item, s, stop) => seen.push([item, s, stop]) });
  await tick();
  const text = page.children[0].lastChild.text();
  assert.doesNotMatch(text, /Una web/, 'cap targeta per al del fil obert');
  assert.match(text, /Un altre fil/, 'el d’un altre fil, sí');
  const [item, s, stop] = seen.at(-1);
  assert.equal(item.id, 'enc-9');
  assert.equal(s.items.length, 1, 'se’n segueix el rastre: la pàgina no en té de propi');
  assert.ok(calls.includes('/api/winds/encarrecs/trace?id=enc-9&after=0'));
  assert.equal(await stop(), true, '«Atura» del fil para l’encàrrec');
  assert.ok(calls.includes('/api/winds/encarrecs'), 'POST stop');
});
