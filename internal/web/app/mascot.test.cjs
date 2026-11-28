// Penell (internament «mascota»): apagat per defecte (també sense preferència desada), el
// commutador de Preferències només surt a l'escriptori per a la flotant, i
// l'estat s'envia al pont d'escriptori encara que la de la barra s'amagui.
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

function storage(init = {}) {
  const data = new Map(Object.entries(init));
  return { getItem: k => (data.has(k) ? data.get(k) : null), setItem: (k, v) => data.set(k, String(v)), data };
}

function el() {
  const node = {
    hidden: false, dataset: {}, attrs: {}, children: [], listeners: {}, className: '', innerHTML: '', title: '',
    setAttribute(k, v) { this.attrs[k] = String(v); },
    appendChild(c) { this.children.push(c); return c; },
    insertBefore(c) { this.children.unshift(c); return c; },
    addEventListener(n, fn) { this.listeners[n] = fn; },
    contains: () => false,
    querySelector: () => null,
  };
  return node;
}

function loadMascot({ stored = {}, bridge = null } = {}) {
  const foot = el();
  const flags = { running: false };
  const ticks = [];
  const document = {
    readyState: 'complete',
    querySelector(sel) {
      if (sel === '#side .side-foot') return foot;
      if (sel === '#main .work-group.running') return flags.running ? {} : null;
      return null;
    },
    querySelectorAll: () => [],
    getElementById: () => null,
    createElement: () => el(),
    addEventListener() {},
    events: [],
    dispatchEvent(e) { this.events.push(e); },
  };
  const window = { gregalDesktop: bridge, gregalT: k => 'T:' + k };
  const sandbox = { window, document, localStorage: storage(stored), console, Date, setInterval: fn => { ticks.push(fn); return 1; }, CustomEvent: class { constructor(type) { this.type = type; } } };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'fun-core.js'), 'utf8'), sandbox);
  let src = fs.readFileSync(path.join(__dirname, 'mascot.js'), 'utf8');
  src = src.replace(/^import .*$/m, '').replace(/^export (const|function) /gm, '$1 ');
  src += '\nglobalThis.__m = { boot, mascotEnabled, SVG, hideMascot };';
  vm.runInNewContext(src, sandbox, { filename: 'mascot.js' });
  return { m: sandbox.__m, foot, flags, tick: () => ticks[0](), sandbox };
}

test('sidebar mascot is off by default and only on when the preference is "1"', () => {
  assert.equal(loadMascot().m.mascotEnabled(), false);
  assert.equal(loadMascot({ stored: { gregal_fun_mascot: '0' } }).m.mascotEnabled(), false);
  assert.equal(loadMascot({ stored: { gregal_fun_mascot: '1' } }).m.mascotEnabled(), true);
  const off = loadMascot();
  off.m.boot();
  assert.equal(off.foot.children[0].hidden, true);
  const on = loadMascot({ stored: { gregal_fun_mascot: '1' } });
  on.m.boot();
  assert.equal(on.foot.children[0].hidden, false);
});

test('"Hide" in the quick chat turns the sidebar weathervane preference off', () => {
  const s = loadMascot({ stored: { gregal_fun_mascot: '1' } });
  s.m.boot();
  assert.equal(s.foot.children[0].hidden, false);
  s.m.hideMascot();
  assert.equal(s.sandbox.localStorage.getItem('gregal_fun_mascot'), '0');
  assert.equal(s.m.mascotEnabled(), false);
  assert.equal(s.sandbox.document.events.at(-1).type, 'gregal:fun-prefs');
  s.tick();
  assert.equal(s.foot.children[0].hidden, true);
  const src = fs.readFileSync(path.join(__dirname, 'mascot.js'), 'utf8');
  assert.match(src, /mascot-pop-hide/);
  assert.match(src, /'contextmenu'/);
});

test('mood changes reach the desktop bridge even when the sidebar mascot is hidden', () => {
  const calls = [];
  const s = loadMascot({ bridge: { mascotState: (mood, label) => calls.push([mood, label]) } });
  s.m.boot();
  assert.deepEqual(calls, [['idle', 'T:mascot.idle']]);
  s.tick();
  assert.equal(calls.length, 1, 'same mood is not resent');
  s.flags.running = true;
  s.tick();
  assert.deepEqual(calls.at(-1), ['working', 'T:mascot.working']);
  s.flags.running = false;
  s.tick();
  assert.deepEqual(calls.at(-1)[0], 'done');
  // Al navegador (sense pont) no peta.
  const web = loadMascot();
  web.m.boot();
  web.tick();
});






