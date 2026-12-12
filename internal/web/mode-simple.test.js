const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

const SRC = fs.readFileSync(__dirname + '/app/mode-simple.js', 'utf8');

// Un «navegador» mínim: localStorage, <html> amb classList i data-product, i
// el bus d'esdeveniments del document.
function carrega({ ls = {}, producte = '', desktop } = {}) {
  const store = new Map(Object.entries(ls));
  const classes = new Set();
  const events = [];
  const window = {
    localStorage: {
      getItem: k => (store.has(k) ? store.get(k) : null),
      setItem: (k, v) => store.set(k, String(v)),
      get length() { return store.size; },
      key: i => [...store.keys()][i] ?? null,
    },
    document: {
      documentElement: {
        dataset: producte ? { product: producte } : {},
        classList: { toggle: (c, on) => (on ? classes.add(c) : classes.delete(c)), contains: c => classes.has(c) },
      },
      dispatchEvent: e => events.push(e),
    },
    CustomEvent: class { constructor(type, init) { this.type = type; this.detail = init && init.detail; } },
  };
  if (desktop) window.gregalDesktop = desktop;
  window.window = window;
  vm.runInNewContext(SRC, window);
  return { window, store, classes, events, mode: window.gregalMode };
}

test('instal·lació nova: mode simple i es desa', () => {
  const { mode, store, classes } = carrega();
  assert.equal(mode.isSimple(), true);
  assert.equal(mode.isDev(), false);
  assert.equal(store.get('gregal_dev_mode'), '0');
  assert.ok(classes.has('mode-simple') && !classes.has('mode-dev'));
});

test('migració: qui ja tenia la UI arrenca en mode desenvolupador', () => {
  for (const clau of ['gregal_side', 'gregal_view', 'gregal_tema', 'gregal_user_name', 'gregal_side_spaces', 'gregal_recent_models']) {
    const { mode, store, classes } = carrega({ ls: { [clau]: 'x' } });
    assert.equal(mode.isDev(), true, clau);
    assert.equal(store.get('gregal_dev_mode'), '1', clau);
    assert.ok(classes.has('mode-dev') && !classes.has('mode-simple'), clau);
  }
});

test('migració: l\'accés i l\'idioma de la pantalla de connexió no compten com a ús', () => {
  const { mode } = carrega({ ls: { gregal_token: 't', gregal_session: 's', gregal_idioma: 'ca', altra: 'x', gregal_server: 'u' } });
  assert.equal(mode.isSimple(), true);
});

test('un valor desat mana sobre la migració, en tots dos sentits', () => {
  assert.equal(carrega({ ls: { gregal_dev_mode: '0', gregal_side: 'open' } }).mode.isSimple(), true);
  assert.equal(carrega({ ls: { gregal_dev_mode: '1' } }).mode.isDev(), true);
});

test('la migració es fa un sol cop: després ja no es torna a decidir', () => {
  const primer = carrega({ ls: { gregal_side: 'open' } });
  assert.equal(primer.store.get('gregal_dev_mode'), '1');
  primer.store.delete('gregal_side'); // encara que s'esborrin les altres claus
  const segon = carrega({ ls: Object.fromEntries(primer.store) });
  assert.equal(segon.mode.isDev(), true);
});

test('l\'interruptor es recorda, canvia la classe i avisa', () => {
  const { mode, store, classes, events } = carrega();
  mode.set(true);
  assert.equal(store.get('gregal_dev_mode'), '1');
  assert.ok(classes.has('mode-dev') && !classes.has('mode-simple'));
  assert.equal(events.length, 1);
  assert.equal(events[0].type, 'gregal:mode');
  assert.equal(events[0].detail.dev, true);
  mode.set(true); // sense canvi: no torna a avisar
  assert.equal(events.length, 1);
  mode.toggle();
  assert.equal(mode.isSimple(), true);
  assert.equal(store.get('gregal_dev_mode'), '0');
  assert.equal(events.length, 2);
});

test('Vents i Jocs no tenen mode simple: res a <html> i sempre «desenvolupador»', () => {
  for (const producte of ['vents', 'jocs']) {
    const { mode, classes, store } = carrega({ producte });
    assert.equal(mode.isSimple(), false);
    assert.equal(mode.isDev(), true);
    assert.equal(classes.size, 0);
    assert.equal(store.has('gregal_dev_mode'), false, 'no es desa res des d\'un altre producte');
  }
});

test('l\'escriptori: les preferències desades (altre servidor) valen com a rastre i com a valor', () => {
  // Servidor nou, localStorage buit, però l'app ja tenia preferències de l'usuari.
  assert.equal(carrega({ desktop: { preferences: { gregal_tema: 'dark' } } }).mode.isDev(), true);
  // L'interruptor ja desat a l'escriptori viatja d'un servidor a un altre.
  assert.equal(carrega({ desktop: { preferences: { gregal_dev_mode: '0', gregal_tema: 'dark' } } }).mode.isSimple(), true);
  // Codi mostra les eines de projecte des del primer ús de l'escriptori.
  const fresh = carrega({ desktop: { preferences: {} } });
  assert.equal(fresh.mode.isDev(), true);
  assert.equal(fresh.store.get('gregal_dev_mode'), '1');
});

test('decideix és pura', () => {
  const m = carrega().mode;
  assert.deepEqual({ ...m.decideix(null, []) }, { dev: false, desa: true });
  assert.deepEqual({ ...m.decideix(null, ['gregal_side']) }, { dev: true, desa: true });
  assert.deepEqual({ ...m.decideix('0', ['gregal_side']) }, { dev: false, desa: false });
  assert.deepEqual({ ...m.decideix('1', []) }, { dev: true, desa: false });
});
