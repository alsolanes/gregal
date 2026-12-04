// La barra lateral posa cada conversa en un sol lloc: projectes a dalt, amb
// les subsessions niuades sota la mare, i les converses sense projecte a
// sota de tot (sidebarTree a convs.js).
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

async function load({ stored = new Map(), cwd = 'C:/botiga' } = {}) {
  const window = { gregalSession: 'default' };
  window.gregal = { state: { cwd }, async api() { return { ok: true, async json() { return []; } }; } };
  const boxes = {};
  const box = () => ({ innerHTML: '', insertAdjacentHTML(_, html) { this.innerHTML += html; }, querySelectorAll() { return []; }, querySelector() { return null; } });
  boxes.convs = box();
  boxes.projectList = box();
  const context = vm.createContext({
    window,
    document: { getElementById: id => boxes[id] || null },
    localStorage: { getItem: k => stored.get(k) || null, setItem: (k, v) => stored.set(k, String(v)) },
  });
  const source = fs.readFileSync(path.join(__dirname, 'convs.js'), 'utf8');
  const mod = new vm.SourceTextModule(source, { context, identifier: 'convs.js' });
  await mod.link(() => { throw new Error('convs.js no hauria de tenir imports'); });
  await mod.evaluate();
  return { ...mod.namespace, boxes, stored, window };
}

// Els arrays que surten del mòdul són d'un altre realm (vm): es passen a JSON.
const plain = v => JSON.parse(JSON.stringify(v));
const names = nodes => plain(Array.from(nodes, n => n.c.name));
const shape = nodes => plain(Array.from(nodes, n => n.children.length ? { [n.c.name]: shape(n.children) } : n.c.name));
const rowsIn = html => [...html.matchAll(/class="conv[^"]*" data-name="([^"]+)"/g)].map(m => m[1]);

const ITEMS = [
  { name: 'proves', title: 'Proves del carret', workspace: 'C:/botiga/.gregal/worktrees/nou', project_dir: 'C:/botiga', parent: 'carret' },
  { name: 'pagament', title: 'Test del pagament', workspace: 'C:/botiga/.gregal/worktrees/nou', project_dir: 'C:/botiga', parent: 'proves' },
  { name: 'carret', title: 'Afegir carret', workspace: 'C:/botiga', project_dir: 'C:/botiga' },
  { name: 'serp', title: 'Joc de la serp', workspace: 'C:/jocs', project_dir: 'C:/jocs' },
  { name: 'canelons', title: 'Recepta de canelons', workspace: 'C:/Users/ada', project_dir: '' },
  { name: 'notes', title: 'Notes ràpides', project_dir: '', pinned: true },
  { name: 'antiga', title: 'Conversa antiga' },
];

test('cada conversa surt en un sol lloc: projecte, fixades o general', async () => {
  const { sidebarTree, treeNames } = await load();
  const t = sidebarTree(ITEMS);
  assert.deepEqual(plain([...t.projects.keys()]), ['c:/botiga', 'c:/jocs']);
  assert.deepEqual(shape(t.projects.get('c:/botiga').nodes), [{ carret: [{ proves: ['pagament'] }] }]);
  assert.deepEqual(names(t.projects.get('c:/jocs').nodes), ['serp']);
  assert.deepEqual(names(t.pinned), ['notes']);
  // Sense project_dir (servidor antic) i sense carpeta: a la llista general.
  assert.deepEqual(names(t.general), ['canelons', 'antiga']);
  const all = [...t.projects.values()].flatMap(p => treeNames(p.nodes)).concat(treeNames(t.pinned), treeNames(t.general));
  assert.equal(all.length, ITEMS.length);
  assert.equal(new Set(all).size, ITEMS.length);
});

test('una filla la mare de la qual no hi és queda al seu lloc com una més', async () => {
  const { sidebarTree } = await load();
  const t = sidebarTree([
    { name: 'orfe', workspace: 'C:/jocs', project_dir: 'C:/jocs', parent: 'esborrada' },
    { name: 'general-orfe', project_dir: '', parent: 'tampoc' },
  ]);
  assert.deepEqual(names(t.projects.get('c:/jocs').nodes), ['orfe']);
  assert.deepEqual(names(t.general), ['general-orfe']);
});

test('una filla va sota la mare encara que la mare sigui d\'un altre lloc', async () => {
  const { sidebarTree } = await load();
  const t = sidebarTree([
    { name: 'mare', project_dir: '' },
    { name: 'filla', workspace: 'C:/jocs', project_dir: 'C:/jocs', parent: 'mare' },
  ]);
  assert.equal(t.projects.size, 0);
  assert.deepEqual(shape(t.general), [{ mare: ['filla'] }]);
});

test('un cicle de mares no amaga cap conversa', async () => {
  const { sidebarTree, treeNames } = await load();
  const t = sidebarTree([
    { name: 'a', project_dir: '', parent: 'b' },
    { name: 'b', project_dir: '', parent: 'a' },
    { name: 'c', project_dir: '', parent: 'a' },
    { name: 'jo', project_dir: '', parent: 'jo' },
  ]);
  const all = plain(treeNames(t.general));
  assert.deepEqual(all.slice().sort(), ['a', 'b', 'c', 'jo']);
  assert.equal(new Set(all).size, 4);
});

test('la cerca filtra cada conversa i una filla trobada sense la mare surt sola', async () => {
  const { sidebarTree } = await load();
  const t = sidebarTree(ITEMS, { filter: 'pagament' });
  assert.deepEqual(names(t.projects.get('c:/botiga').nodes), ['pagament']);
  assert.equal(t.general.length + t.pinned.length, 0);
  // La ruta del projecte també es pot cercar.
  assert.deepEqual(plain([...sidebarTree(ITEMS, { filter: 'c:/jocs' }).projects.keys()]), ['c:/jocs']);
});

test('les converses de carpetes perdudes van apartades i no a l\'arbre', async () => {
  const { sidebarTree } = await load();
  const t = sidebarTree([{ name: 'perduda', workspace: 'D:/fora', project_dir: 'D:/fora', missing: true }, { name: 'filla', parent: 'perduda', project_dir: '' }]);
  assert.deepEqual(plain(t.missing.map(c => c.name)), ['perduda']);
  assert.equal(t.projects.size, 0);
  assert.deepEqual(names(t.general), ['filla']);
});

test('projectOf: mana el servidor; sense el camp, la carpeta o el repo del worktree', async () => {
  const { projectOf, worktreeOf } = await load();
  assert.equal(projectOf({ workspace: 'C:/Users/ada', project_dir: '' }), '');
  assert.equal(projectOf({ workspace: 'C:/x', project_dir: 'C:/y' }), 'C:/y');
  assert.equal(projectOf({ workspace: 'C:\\botiga\\.gregal\\worktrees\\nou' }), 'C:\\botiga');
  assert.equal(projectOf({ workspace: '/home/ada/app/' }), '/home/ada/app/');
  assert.equal(projectOf({}), '');
  assert.equal(projectOf(null), '');
  assert.equal(worktreeOf('/r/.gregal/worktrees/a-b.c/sub').name, 'a-b.c');
  assert.equal(worktreeOf('/r/.gregal/worktrees'), null);
});

test('ancestorsOf dona la cadena de mares de dalt a baix i acaba en un cicle', async () => {
  const { ancestorsOf } = await load();
  assert.deepEqual(plain(ancestorsOf(ITEMS, 'pagament')), ['carret', 'proves']);
  assert.deepEqual(plain(ancestorsOf(ITEMS, 'carret')), []);
  assert.deepEqual(plain(ancestorsOf([{ name: 'a', parent: 'b' }, { name: 'b', parent: 'a' }], 'a')), ['b']);
});

test('el dibuix no repeteix cap conversa entre projectes i llista general', async () => {
  const { convs, boxes } = await load();
  convs.items = ITEMS.map(c => ({ msgs: 2, ...c }));
  convs.projects = [{ path: 'C:/botiga', name: 'botiga', project_dir: 'C:/botiga' }, { path: 'C:/Users/ada', name: 'ada', project_dir: '' }];
  convs.toggleProject('C:/jocs');
  const projectRows = rowsIn(boxes.projectList.innerHTML);
  const generalRows = rowsIn(boxes.convs.innerHTML);
  assert.deepEqual(projectRows, ['carret', 'proves', 'pagament', 'serp']);
  assert.deepEqual(generalRows, ['notes', 'canelons', 'antiga']);
  // La carpeta d'usuari no és cap projecte.
  assert.doesNotMatch(boxes.projectList.innerHTML, /data-path="C:\/Users\/ada"/);
  // Les subsessions van niuades dins de la mare, amb el seu desplegable.
  assert.match(boxes.projectList.innerHTML, /data-name="carret"[^]*?conv-twist" aria-expanded="true"[^]*?<div class="conv-children" role="group"><div class="conv[^"]* sub" data-name="proves"/);
});

test('plegar una mare amaga les subsessions, en diu quantes i es recorda en tornar a obrir', async () => {
  const stored = new Map();
  const first = await load({ stored });
  first.convs.items = ITEMS.map(c => ({ msgs: 1, ...c }));
  first.convs.toggleGroup('carret');
  assert.deepEqual(rowsIn(first.boxes.projectList.innerHTML), ['carret']);
  assert.match(first.boxes.projectList.innerHTML, /<span class="conv-kids">2<\/span>/);
  first.convs.toggleProject('C:/jocs');

  const again = await load({ stored });
  again.convs.items = ITEMS.map(c => ({ msgs: 1, ...c }));
  again.convs.draw();
  assert.deepEqual(rowsIn(again.boxes.projectList.innerHTML), ['carret', 'serp']);
  again.convs.toggleGroup('carret');
  assert.deepEqual(rowsIn(again.boxes.projectList.innerHTML), ['carret', 'proves', 'pagament', 'serp']);
});

test('el projecte d\'ara s\'obre sol i no es plega en canviar a un altre projecte', async () => {
  const { convs, boxes, window } = await load({ cwd: 'C:/botiga' });
  convs.items = ITEMS.map(c => ({ msgs: 1, ...c }));
  convs.draw();
  assert.ok(convs.projectExpanded('C:/botiga'));
  assert.ok(!convs.projectExpanded('C:/jocs'));
  window.gregal.state.cwd = 'C:/jocs';
  convs.setActiveName('serp');
  assert.ok(convs.projectExpanded('C:/botiga'));
  assert.ok(convs.projectExpanded('C:/jocs'));
  assert.deepEqual(rowsIn(boxes.projectList.innerHTML).sort(), ['carret', 'pagament', 'proves', 'serp']);
});

test('obrir una subsessió amagada desplega el projecte i les mares', async () => {
  const { convs, boxes } = await load({ cwd: 'C:/altre' });
  convs.items = ITEMS.map(c => ({ msgs: 1, ...c }));
  convs.toggleGroup('carret');
  assert.ok(!rowsIn(boxes.projectList.innerHTML).includes('pagament'));
  convs.setActiveName('pagament');
  assert.ok(convs.projectExpanded('C:/botiga'));
  assert.ok(convs.groupExpanded('carret'));
  assert.match(boxes.projectList.innerHTML, /class="conv current sub" data-name="pagament"/);
});

test('una fila plegada avisa amb un punt si hi ha feina a dins, sense «Treballant»', async () => {
  const { convs, boxes } = await load({ cwd: 'C:/botiga' });
  convs.items = ITEMS.map(c => ({ msgs: 1, ...c }));
  convs.toggleGroup('carret');
  convs.updateLiveSessions([{ id: 'x', conversation: 'pagament', busy: true }]);
  assert.match(boxes.projectList.innerHTML, /data-name="carret"[^]*?conv-inner-dot/);
  assert.doesNotMatch(boxes.projectList.innerHTML, /conv-live-state busy/);
  convs.toggleGroup('carret');
  assert.doesNotMatch(boxes.projectList.innerHTML, /conv-inner-dot/);
  assert.match(boxes.projectList.innerHTML, /data-name="pagament"[^>]*>[^]*?conv-live-state busy/);
});

// Barra neta de Codi: hi ha #pinnedConvs i les fixades hi van totes, també les
// d'un projecte (amb la xapa del projecte), abans dels projectes.
test('amb #pinnedConvs les fixades van a dalt, també les d’un projecte', async () => {
  const { sidebarTree, convs, boxes } = await load();
  const items = ITEMS.map(c => (c.name === 'serp' ? { ...c, pinned: true } : c));
  const t = sidebarTree(items, { pinnedFirst: true });
  assert.deepEqual(names(t.pinned), ['serp', 'notes']);
  assert.equal(t.projects.has('c:/jocs'), false);
  boxes.pinnedConvs = { innerHTML: '', querySelectorAll() { return []; } };
  convs.items = items.map(c => ({ msgs: 2, ...c }));
  convs.projects = [];
  convs.draw();
  assert.deepEqual(rowsIn(boxes.pinnedConvs.innerHTML), ['serp', 'notes']);
  assert.match(boxes.pinnedConvs.innerHTML, /data-name="serp"[^]*?class="conv-p"[^>]*>jocs</);
  assert.deepEqual(rowsIn(boxes.convs.innerHTML), ['canelons', 'antiga']);
  assert.doesNotMatch(boxes.projectList.innerHTML, /data-name="serp"/);
});

test('mode simple: una sola llista per data, sense carpetes, i cada conversa surt un cop', async () => {
  const { sidebarTree, aplanaArbre, treeNames } = await load();
  const items = [
    { name: 'a', title: 'A', project_dir: 'C:/botiga', at: '2026-12-01T10:00:00Z' },
    { name: 'b', title: 'B', project_dir: 'C:/jocs', at: '2026-12-03T10:00:00Z' },
    { name: 'c', title: 'C', project_dir: '', at: '2026-12-02T10:00:00Z' },
    { name: 'd', title: 'D', project_dir: 'C:/botiga', at: '2026-12-04T10:00:00Z', pinned: true },
    { name: 'e', title: 'E' },
  ];
  const t = aplanaArbre(sidebarTree(items, { pinnedFirst: true }));
  assert.equal(t.projects.size, 0);
  assert.deepEqual(names(t.general), ['b', 'c', 'a', 'e']); // per data, la que no en té al final
  assert.deepEqual(names(t.pinned), ['d']); // les fixades continuen a part
  const all = [...treeNames(t.general), ...treeNames(t.pinned)].sort();
  assert.deepEqual(plain(all), ['a', 'b', 'c', 'd', 'e']);
});
