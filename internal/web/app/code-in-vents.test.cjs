const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const load = () => {
  const window = {};
  vm.runInNewContext(fs.readFileSync(__dirname + '/code-in-vents.js', 'utf8'), { window });
  return window.gregalCodeInVents;
};

test('the Vents list keeps the old Codi conversations, not the winds, sub-sessions or empty ones', () => {
  const CV = load();
  const rows = CV.codeChats([
    { name: 'web-joc', title: 'Fes un joc', msgs: 4, project_dir: '/home/a/joc/' },
    { name: 'company-garbi', title: 'Company — Garbí', msgs: 9 },
    { name: 'x1', title: 'Rotllana — viatge-a220a724bb', msgs: 3 },
    { name: 'sub', title: 'Subtasca', msgs: 2, parent: 'web-joc' },
    { name: 'buida', title: 'Res', msgs: 0 },
    { name: 'vella', title: 'Carpeta esborrada', msgs: 5, missing: true },
    { name: 'api', title: 'Arregla l’API', msgs: 7 },
  ]);
  assert.deepEqual(Array.from(rows, r => r.name), ['web-joc', 'api']);
  assert.deepEqual(Array.from(CV.codeChats(rows, 1), r => r.name), ['web-joc']);
  assert.equal(CV.codeChats(null).length, 0);
  assert.equal(CV.folderName('/home/a/joc/'), 'joc');
  assert.equal(CV.folderName('C:\\dev\\gregal'), 'gregal');
  assert.equal(CV.openURL('web joc'), '/?conv=web%20joc');
});

test('coding talks to Gregal when it exists, otherwise the first wind', () => {
  const CV = load();
  assert.equal(CV.coder([{ id: 'garbi' }, { id: 'gregal' }]).id, 'gregal');
  assert.equal(CV.coder([{ id: 'garbi' }]).id, 'garbi');
  assert.equal(CV.coder([]), null);
});

test('Vents first, Codi still reachable, and Vents also offers coding in a folder', () => {
  const rail = fs.readFileSync(__dirname + '/rail.js', 'utf8');
  assert.match(rail, /id: 'codi'/);
  assert.ok(rail.indexOf("id: 'vents'") < rail.indexOf("id: 'codi'"), 'Vents is the first destination');
  const index = (fs.readFileSync(__dirname + '/../index.html', 'utf8') + '\n' + fs.readFileSync(__dirname + '/../app/main.js', 'utf8'));
  assert.match(index, /\['vents', '\/vents\/', 'product\.vents', 'Vents'\], \['codi', '\/', 'product\.codi'/);
  // Ctrl+D / Ctrl+E des dels Vents porten a Codi en lloc de no fer res.
  const panels = fs.readFileSync(__dirname + '/panels.js', 'utf8');
  assert.match(panels, /gregal_obre_vista/);
  assert.ok(index.indexOf('/app/code-in-vents.js') < index.indexOf('/app/winds-workspace.js'));
  const vents = fs.readFileSync(__dirname + '/winds-workspace.js', 'utf8');
  assert.match(vents, /Programar en una carpeta/);
  assert.match(vents, /refreshCodeChats\(\)/);
  const convs = fs.readFileSync(__dirname + '/convs.js', 'utf8');
  assert.match(convs, /get\('conv'\)/);
});
