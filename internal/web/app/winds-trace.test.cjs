// El rastre d'un vent que treballa (winds-trace.js): els events `trace` del
// torn en directe i els de /api/winds/encarrecs/trace (amb seq) fan el mateix
// bloc; «què fa ara» d'un encàrrec en paraules.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'winds-trace.js'), 'utf8');

class Node {
  constructor(tag) { this.tagName = tag; this.children = []; this.className = ''; this._text = ''; this.dataset = {}; this.attrs = {}; this.parentNode = null; this.hidden = false; this.open = false; this.listeners = {}; this.scrollTop = 0; this.scrollHeight = 0; this.clientHeight = 0; }
  get textContent() { return this._text + this.children.map(c => c.textContent).join(''); }
  set textContent(v) { this.children = []; this._text = String(v); }
  get firstChild() { return this.children[0] || null; }
  get lastChild() { return this.children[this.children.length - 1] || null; }
  get nextSibling() { const p = this.parentNode; if (!p) return null; return p.children[p.children.indexOf(this) + 1] || null; }
  append(...ns) { for (const n of ns) { n.parentNode?.children.splice(n.parentNode.children.indexOf(n), 1); n.parentNode = this; this.children.push(n); } }
  insertBefore(n, ref) { n.parentNode?.children.splice(n.parentNode.children.indexOf(n), 1); n.parentNode = this; this.children.splice(this.children.indexOf(ref), 0, n); }
  replaceChildren(...ns) { for (const c of this.children) c.parentNode = null; this.children = []; this._text = ''; this.append(...ns); }
  remove() { if (this.parentNode) { this.parentNode.children.splice(this.parentNode.children.indexOf(this), 1); this.parentNode = null; } }
  setAttribute(k, v) { this.attrs[k] = v; }
  addEventListener(k, f) { this.listeners[k] = f; }
  all(pred, out = []) { for (const c of this.children) { if (pred(c)) out.push(c); c.all(pred, out); } return out; }
}

function load(lang = 'ca') {
  const window = { document: { documentElement: { lang }, createElement: tag => new Node(tag) } };
  vm.runInNewContext(source, { window });
  return window.gregalWindTrace;
}

test('el flux en directe: el raonament s’hi afegeix a trossos i les eines es tanquen amb el resultat', () => {
  const T = load();
  const s = T.create();
  T.apply(s, { kind: 'thinking', step: 1, text: 'Miro ' });
  T.apply(s, { kind: 'thinking', step: 1, text: 'el build' });
  assert.equal(s.items.length, 1);
  assert.equal(s.items[0].text, 'Miro el build');
  assert.equal(T.running(s).kind, 'thinking');
  T.apply(s, { kind: 'tool', step: 1, id: 't1', tool: 'bash', args: '{"command":"npm   test"}' });
  assert.equal(s.items[0].state, 'done', 'una eina tanca el pensament');
  assert.equal(T.running(s).tool, 'bash');
  assert.equal(T.apply(s, { kind: 'tool', step: 1, id: 't1', tool: 'bash', args: '{}' }), false, 'la mateixa crida no es repeteix');
  T.apply(s, { kind: 'tool_result', step: 1, id: 't1', tool: 'bash', ok: false, result: 'ERROR: 2 failing' });
  assert.equal(s.items[1].state, 'failed');
  assert.equal(s.items[1].result, 'ERROR: 2 failing');
  assert.equal(T.running(s), null);
  T.apply(s, { kind: 'thinking', step: 2, text: 'Arreglo el test' });
  assert.equal(T.steps(s), 1, 'un pas és una crida a una eina; el que pensa no compta');
  T.finish(s);
  assert.ok(s.items.every(x => x.state !== 'running'));
});

test('l’encàrrec amb seq: el pensament que creix substitueix el d’abans i el que ja s’ha vist no torna', () => {
  const T = load();
  const s = T.create();
  // Primera lectura (after=0).
  for (const e of [
    { seq: 1, kind: 'thinking', step: 4, text: 'primer' },
  ]) T.apply(s, e);
  assert.equal(s.seq, 1);
  // Segona lectura (after=1): el mateix pensament, més llarg i amb seq nou, i després una eina.
  for (const e of [
    { seq: 2, kind: 'thinking', step: 4, text: 'primer miro el build' },
    { seq: 3, kind: 'tool', step: 4, id: 't9', tool: 'edit', args: '{"path":"src/app.js","old":"a","new":"b"}' },
  ]) T.apply(s, e);
  assert.equal(s.items.length, 2);
  assert.equal(s.items[0].text, 'primer miro el build', 'substituït, no afegit');
  assert.equal(s.items[0].state, 'done');
  assert.equal(T.apply(s, { seq: 3, kind: 'tool_result', id: 't9', ok: true, result: 'x' }), false, 'un seq ja vist no hi entra');
  T.apply(s, { seq: 4, kind: 'tool_result', step: 4, id: 't9', tool: 'edit', ok: true, result: 'edited' });
  assert.equal(s.items[1].state, 'ok');
  // Un altre pas amb el mateix número no es barreja amb un pensament que ja no és l'últim.
  T.apply(s, { seq: 5, kind: 'thinking', step: 4, text: 'ara el test' });
  assert.equal(s.items.length, 3);
  // Un resultat sense el començament (el servidor només en guarda 800) també és un pas.
  T.apply(s, { seq: 6, kind: 'tool_result', step: 5, id: 't3', tool: 'read', ok: true, result: 'hola' });
  assert.equal(s.items.length, 4);
  assert.equal(s.items[3].tool, 'read');
  T.reset(s);
  assert.equal(s.seq, 0);
  assert.equal(s.items.length, 0);
});

test('què fa ara: el verb de l’eina i el que toca, «Pensant…» sense eina, i des de quan', () => {
  const ca = load('ca'), en = load('en');
  assert.equal(ca.nowLabel('ca', 'bash', 'npm test'), 'Executant: npm test');
  assert.equal(ca.nowLabel('ca', 'edit', 'src/app.js'), 'Editant: src/app.js');
  assert.equal(ca.nowLabel('ca', 'read', ''), 'Llegint');
  assert.equal(ca.nowLabel('ca', '', ''), 'Pensant…');
  assert.equal(ca.nowLabel('ca', 'calendar', ''), 'Fent servir calendar');
  assert.equal(en.nowLabel('en', 'bash', 'go   test ./...'), 'Running: go test ./...');
  assert.equal(en.nowLabel('en', '', ''), 'Thinking…');
  assert.equal(ca.target('bash', '{"command":"npm\\n  test"}'), 'npm test');
  assert.equal(ca.target('write', '{"path":"index.html","content":"…"}'), 'index.html');
  assert.equal(ca.target('bash', 'no és json'), '');
  assert.equal(ca.elapsed(12000), '12s');
  assert.equal(ca.elapsed(65000), '1m 05s');
  assert.equal(ca.elapsed(3720000), '1h 02m');
  const now = Date.parse('2026-12-09T10:01:05Z');
  assert.equal(ca.taskNow({ state: 'running', now_tool: 'bash', now: 'npm test', now_at: '2026-12-09T10:00:00Z' }, 'ca', now), 'Executant: npm test · 1m 05s');
  assert.equal(ca.taskNow({ state: 'running', now_at: '2026-12-09T10:01:00Z' }, 'ca', now), 'Pensant… · 5s');
  assert.equal(ca.taskNow({ state: 'running' }, 'ca', now), 'Pensant…');
  assert.equal(ca.taskNow({ state: 'done', now_tool: 'bash' }, 'ca', now), '', 'acabat no fa res');
  assert.equal(ca.argsText('{"command":"ls -la","timeout":30}'), 'command: ls -la\ntimeout: 30');
});

test('el bloc: un pas per event, es posa al dia al seu lloc i un pas obert es queda obert', () => {
  const T = load('ca');
  const s = T.create();
  const box = T.block();
  T.apply(s, { kind: 'thinking', step: 1, text: 'Miro què hi ha' });
  T.apply(s, { kind: 'tool', step: 1, id: 't1', tool: 'bash', args: '{"command":"npm test"}' });
  T.paint(box, s);
  assert.equal(box.tagName, 'details');
  assert.match(box.firstChild.textContent, /Mostra què fa.*1 pas/, 'un pas és una crida a una eina');
  const list = box.lastChild;
  assert.equal(list.children.length, 2);
  const tool = list.children[1];
  assert.match(tool.className, /is-tool is-running/);
  assert.match(tool.textContent, /Executant.*npm test/);
  assert.match(tool.textContent, /command: npm test/);
  tool.firstChild.open = true;
  T.apply(s, { kind: 'tool_result', step: 1, id: 't1', tool: 'bash', ok: true, result: '12 passing' });
  T.apply(s, { kind: 'thinking', step: 2, text: 'Tot passa' });
  T.paint(box, s);
  assert.equal(list.children.length, 3);
  assert.equal(list.children[1], tool, 'el mateix node');
  assert.equal(tool.firstChild.open, true, 'segueix obert');
  assert.match(tool.className, /is-ok/);
  assert.match(tool.textContent, /Ha executat.*npm test.*Resultat.*12 passing/s);
  assert.match(list.children[0].textContent, /Ha pensat.*Miro què hi ha/);
  box.open = true;
  box.listeners.toggle();
  assert.match(box.firstChild.textContent, /Amaga què fa.*1 pas$/);
  // Començar de nou (truncated): els nodes que ja no hi són se'n van.
  T.reset(s);
  T.apply(s, { seq: 1, kind: 'tool', step: 1, id: 'x1', tool: 'read', args: '{"path":"a.go"}' });
  T.paint(box, s);
  assert.equal(list.children.length, 1);
  assert.match(list.textContent, /Llegint.*a\.go/);
});

// El bloc del rastre va just després de l'estat del torn en directe: l'estat
// s'ha de buscar per classe. Amb copy.lastChild l'etiqueta es quedava al
// primer pas («Executant: echo pas 0») tota l'estona.
test('live status label is found by class, not as the last child', () => {
  const ws = fs.readFileSync(path.join(__dirname, 'winds-workspace.js'), 'utf8');
  assert.doesNotMatch(ws, /activity=copy\.lastChild/);
  assert.match(ws, /activity=copy\.querySelector\('\.vw-thinking'\)/);
  // Com Claude o Codex: la línia de l'estat va dins el resum del rastre (una sola línia que s'obre).
  assert.match(ws, /traceBox=T\.block\(\{live:true\}\);activity\.replaceWith\(traceBox\);traceBox\.querySelector\('\.vw-trace-now'\)\.append\(activity\)/);
  // La resposta acabada porta la feina plegada damunt del text.
  assert.match(ws, /item\.work\?\.total&&root\.gregalWindTrace\)body\.before\(root\.gregalWindTrace\.workBlock\(item\.work\)\)/);
});

test('la feina desada amb una resposta: «Ha treballat 12s · 3 passos», plegada, i els passos en obrir-la', () => {
  const T = load('ca');
  const work = { ms: 12400, total: 3, steps: [
    { tool: 'bash', args: '{"command":"npm test"}', result: '12 passing' },
    { tool: 'write', args: '{"path":"a.txt","content":"x"}', result: 'ERROR: exists', failed: true },
    { tool: 'read', args: '{"path":"a.txt"}', result: 'x' },
  ] };
  const box = T.workBlock(work);
  assert.equal(box.tagName, 'details');
  assert.match(box.className, /vw-trace-done/);
  assert.equal(box.open, false);
  assert.match(box.firstChild.textContent, /^Ha treballat 12s3 passos$/);
  assert.equal(box.lastChild.children.length, 0, 'els passos no es pinten fins que s’obre');
  box.open = true;
  box.listeners.toggle();
  const list = box.lastChild;
  assert.equal(list.children.length, 3);
  assert.match(list.children[0].textContent, /Ha executat.*npm test.*12 passing/s);
  assert.match(list.children[1].className, /is-failed/);
  assert.match(list.children[1].textContent, /Ha escrit.*a\.txt.*ha fallat/s);
  assert.match(box.firstChild.textContent, /Ha treballat 12s/, 'oberta, segueix dient quant ha treballat');
  // Si se'n van desar menys dels que n'hi ha hagut, el compte diu el total.
  const many = T.workBlock({ ms: 500, total: 140, steps: work.steps });
  assert.match(many.firstChild.textContent, /^Ha treballat140 passos$/);
  assert.equal(T.workedLabel('en', 65000), 'Worked for 1m 05s');
});

test('en directe: la línia de què fa és el resum, sense «Mostra què fa»', () => {
  const T = load('ca');
  const box = T.block({ live: true });
  const s = T.create();
  T.apply(s, { kind: 'tool', step: 1, id: 't1', tool: 'bash', args: '{"command":"ls"}' });
  T.paint(box, s);
  assert.match(box.className, /vw-trace-live/);
  assert.equal(box.firstChild.firstChild.className, 'vw-trace-now');
  assert.doesNotMatch(box.firstChild.textContent, /Mostra què fa/);
  assert.match(box.firstChild.textContent, /1 pas/);
});

// Mentre un encàrrec treballa en segon pla la capçalera no diu «Fet».
test('header says the wind works in the background while a task runs', () => {
  const ws = fs.readFileSync(path.join(__dirname, 'winds-workspace.js'), 'utf8');
  const enc = fs.readFileSync(path.join(__dirname, 'winds-encarrecs.js'), 'utf8');
  assert.match(ws, /background\?\.has\(wind\)\?'background'/);
  assert.match(ws, /Treballant en segon pla/);
  assert.match(enc, /hooks\.onActive\(wind, !!busy\)/);
  assert.match(ws, /reloadThread\(state\.active\)/);
});

test('the collapsed summary names only opened skills and deduplicates reads', () => {
  const T=load('ca'), step=(name,action,failed)=>({tool:'skill',args:JSON.stringify({name,action}),failed});
  const work={ms:500,total:6,steps:[step('invoices','search'),step('broken',null,true),step('monthly'),step('monthly'),step('other','save'),step('report')]};
  assert.deepEqual([...T.openedSkills(work)],['monthly','report']);
  assert.match(T.workBlock(work).firstChild.textContent,/Ha consultat monthly \+1/);
});

test('skill traces name reads and saves without reprinting old bodies or search terms', () => {
  const T=load('ca'),s=T.create(),box=T.block({});
  for(const [id,action] of [['1','save'],['2','search'],['3','read']]){
    T.apply(s,{kind:'tool',id,tool:'skill',args:JSON.stringify({name:action==='search'?'PRIVATE':'manual-lots',action,body:'PRIVATE'})});
    T.apply(s,{kind:'tool_result',id,tool:'skill',result:'PRIVATE',ok:true});
  }
  T.apply(s,{kind:'tool',id:'4',tool:'skill',args:'{"name":"pending"}'});
  T.finish(s);T.paint(box,s);
  assert.match(box.textContent,/Ha desat la skill.*manual-lots/);
  assert.match(box.textContent,/Ha consultat.*manual-lots/);
  assert.match(box.textContent,/Ha cercat skills/);
  assert.doesNotMatch(box.textContent,/PRIVATE/);
  assert.equal(s.items.at(-1).state,'failed');
});
