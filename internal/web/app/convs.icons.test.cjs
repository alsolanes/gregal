const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

// La icona real del projecte a la barra lateral: fallback de carpeta, un
// sol demanament per projecte i cap reescaneig a cada pintada de la llista.

async function loadConvs(env) {
  const stored = new Map();
  const boxes = env.boxes;
  const window = { gregalSession: 'default' };
  window.gregal = {
    state: { cwd: 'C:/feina/gregal' },
    async api(url) {
      env.requests.push(url);
      return env.responses[url] || env.responses[url.split('?')[0]] || { ok: false };
    },
    sys() {},
  };
  window.gregalT = () => '';
  const events = [];
  const document = {
    getElementById(id) { return boxes[id] || null; },
    querySelectorAll() { return env.liveNodes; },
    createElement() { return { src: '' }; },
    addEventListener(type, fn) { events.push([type, fn]); },
  };
  env.events = events;
  const context = vm.createContext({
    window,
    document,
    URL: {
      createObjectURL: () => 'blob:icon-' + (++env.blobs),
      revokeObjectURL: url => env.revoked.push(url),
    },
    localStorage: {
      getItem(key) { return stored.get(key) || null; },
      setItem(key, value) { stored.set(key, String(value)); },
    },
    __exports: null,
  });
  // convs.js no té imports: n'hi ha prou amb treure els exports i fer-lo
  // córrer com a script (així el test no demana --experimental-vm-modules).
  const source = fs.readFileSync(path.join(__dirname, 'convs.js'), 'utf8');
  if (/\bimport\s/.test(source)) throw new Error('convs.js no hauria de tenir imports');
  const senseExports = source.replace(/^export\s+/gm, '');
  let nsp = null;
  context.__exports = out => { nsp = out; };
  vm.runInContext(senseExports + '\n;__exports({ convs, projectIcons });', context, { filename: 'convs.js' });
  return { convs: nsp.convs, projectIcons: nsp.projectIcons };
}

function novaEnv() {
  const env = { requests: [], responses: {}, blobs: 0, revoked: [], liveNodes: [], boxes: {} };
  env.boxes.projectList = { innerHTML: '', querySelectorAll: () => [], insertAdjacentHTML(_where, html) { this.innerHTML += html; } };
  return env;
}

// L'event de captura instal·lat al document (load o error d'una <img> del requadre).
const eventDe = (env, type) => env.events.find(([t]) => t === type)?.[1];

const pintar = (convs, projectes) =>
  convs.drawProjects(new Map(projectes.map(p => [norm(p), { path: p, nodes: [] }])), () => '');
const norm = p => p.replace(/[\\/]+$/, '').toLowerCase();
const esperar = () => new Promise(resolve => setImmediate(resolve));

function nodeViva(pico) {
  const node = {
    dataset: { pico },
    classList: { te: false, add() { this.te = true; } },
    img: null,
    appendChild(child) { this.img = child; },
    querySelector() { return null; },
  };
  return node;
}

test('the project row keeps the folder fallback and asks the server once for the icon', async () => {
  const env = novaEnv();
  env.responses['/api/project-icon'] = { ok: true, async blob() { return { type: 'image/png' }; } };
  const { convs } = await loadConvs(env);
  const box = env.boxes.projectList;

  await pintar(convs, ['C:/feina/gregal']);
  assert.match(box.innerHTML, /class="project-ico" data-pico="C:\/feina\/gregal"/);
  assert.match(box.innerHTML, /project-folder-ico/);
  assert.doesNotMatch(box.innerHTML, /<img/);

  await esperar();
  await pintar(convs, ['C:/feina/gregal']);
  // Un sol demanament, malgrat dos pintats: la cau mana.
  assert.equal(env.requests.filter(u => u.includes('/api/project-icon')).length, 1);
  // El segon pintat ja duu la imatge dins del requadre; te-icona el posen
  // els events de load, no el markup.
  assert.match(box.innerHTML, /<img src="blob:icon-1"/);
  assert.doesNotMatch(box.innerHTML, /te-icona/);
});

test('a project without an icon is not asked for again', async () => {
  const env = novaEnv(); // cap resposta amb ok: sense icona
  const { convs } = await loadConvs(env);
  await pintar(convs, ['C:/feina/sense-icona']);
  await esperar();
  await pintar(convs, ['C:/feina/sense-icona']);
  await esperar();
  assert.equal(env.requests.filter(u => u.includes('/api/project-icon')).length, 1);
});

test('receive attaches the image to live rows and only then hides the folder', async () => {
  const env = novaEnv();
  const node = nodeViva('C:/feina/gregal');
  env.liveNodes = [node];
  const { projectIcons } = await loadConvs(env);
  projectIcons.receive('C:/feina/gregal', 'blob:icon-x');
  assert.equal(node.img.src, 'blob:icon-x');
  assert.ok(!node.classList.te, 'la carpeta encara es veu mentre carrega');
  node.img.onload();
  assert.ok(node.classList.te, 'la carpeta només s\'amaga quan la imatge ha carregat');
  // El mateix receive dues vegades no duplica la imatge.
  projectIcons.receive('C:/feina/gregal', 'blob:icon-x');
  assert.equal(node.img.src, 'blob:icon-x');
});

test('the icon markup is a fixed box: fallback folder, img inside when there is one', async () => {
  const env = novaEnv();
  const { projectIcons } = await loadConvs(env);
  const span = projectIcons.span('C:/feina/gregal');
  assert.match(span, /class="project-ico"/);
  assert.match(span, /data-pico="C:\/feina\/gregal"/);
  assert.doesNotMatch(span, /<img/);
  projectIcons.receive('C:/feina/gregal', 'blob:y');
  const ambIcona = projectIcons.span('C:/feina/gregal');
  assert.doesNotMatch(ambIcona, /te-icona/, 'te-icona no és mai al markup: el posa el load');
  assert.match(ambIcona, /<img src="blob:y"/);
});

// Un repintat amb una URL del cau que ja no es pot carregar no deixa mai
// una imatge trencada ni un requadre buit: l'error treu la imatge i torna
// la carpeta.
test('a broken cached icon after a repaint falls back to the folder', async () => {
  const env = novaEnv();
  const { projectIcons } = await loadConvs(env);
  const onError = eventDe(env, 'error');
  const onLoad = eventDe(env, 'load');
  assert.ok(onError && onLoad, 'els events de captura han d\'estar instal·lats');
  projectIcons.receive('C:/feina/gregal', 'blob:trencat');
  const requadre = { classList: { te: false, add() { this.te = true; }, remove() { this.te = false; } } };
  const img = { tagName: 'IMG', removed: false, closest: () => requadre, remove() { this.removed = true; } };
  onLoad({ target: img });
  assert.ok(img.closest().classList.te, 'carregada: fora carpeta');
  onError({ target: img });
  assert.ok(img.removed, 'l\'error treu la imatge');
  assert.ok(!img.closest().classList.te, 'torna la carpeta');
  // Una imatge que no és del requadre no es toca.
  const altra = { tagName: 'DIV', removed: false, remove() { this.removed = true; } };
  onError({ target: altra });
  assert.ok(!altra.removed);
});

// Els blobs del cau es revoken: en clear i quan una icona nova substitueix
// una de vella.
test('object URLs are revoked on clear and on replace', async () => {
  const env = novaEnv();
  const { projectIcons } = await loadConvs(env);
  projectIcons.receive('C:/feina/gregal', 'blob:vella');
  projectIcons.receive('C:/feina/gregal', 'blob:nova');
  assert.deepEqual(env.revoked, ['blob:vella'], 'substituir revoca la vella');
  projectIcons.receive('C:/feina/gregal', 'blob:nova'); // la mateixa: no revoca res
  projectIcons.receive('C:/feina/sense', 'blob:altra');
  projectIcons.clear();
  assert.deepEqual(env.revoked, ['blob:vella', 'blob:nova', 'blob:altra'], 'clear revoca tot el cau');
});
