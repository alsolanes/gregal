// La pestanya del vent a la vora (desktop/mascot-window.js) és una opció de
// Preferències → Extres: només a l'escriptori que la porta, apagada per
// defecte, i desa la clau que viatja al procés principal.
const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');

function setup(bridge, stored = {}) {
  const data = new Map(Object.entries(stored));
  globalThis.localStorage = { getItem: k => (data.has(k) ? data.get(k) : null), setItem: (k, v) => data.set(k, String(v)), removeItem: k => data.delete(k) };
  globalThis.window = { gregalDesktop: bridge };
  const events = [];
  globalThis.document = { dispatchEvent: e => events.push(e.type), documentElement: { lang: 'ca' }, addEventListener() {} };
  globalThis.CustomEvent = class { constructor(type) { this.type = type; } };
  return { data, events };
}

test('the dock row: desktop only, off by default, saves gregal_desktop_mascot_dock', async () => {
  const { funPrefs } = await import(pathToFileURL(path.join(__dirname, 'fun-prefs.js')).href);
  // Al navegador, cap fila del penell flotant ni de la pestanya.
  setup(undefined);
  assert.doesNotMatch(funPrefs.section(), /prefsDesktopDock/);
  // Un escriptori antic, amb penell però sense pestanya: tampoc.
  setup({ mascotWindow: true });
  assert.doesNotMatch(funPrefs.section(), /prefsDesktopDock/);
  // L'escriptori d'ara: hi és, sota el penell, i apagada.
  const s = setup({ mascotWindow: true, mascotWind() {} });
  const html = funPrefs.section();
  assert.match(html, /id="prefsDesktopMascot"[^]*id="prefsDesktopDock"/);
  assert.doesNotMatch(html, /id="prefsDesktopDock" checked/);
  // Encendre-la desa la clau (desktop-prefs.js la passa al procés principal) i avisa.
  const box = { checked: true };
  funPrefs.bind({ querySelector: sel => (sel === '#prefsDesktopDock' ? box : null) });
  box.onchange();
  assert.equal(s.data.get('gregal_desktop_mascot_dock'), '1');
  assert.deepEqual(s.events, ['gregal:fun-prefs']);
  box.checked = false;
  box.onchange();
  assert.equal(s.data.get('gregal_desktop_mascot_dock'), '0');
  // Desada encesa, surt marcada.
  setup({ mascotWindow: true, mascotWind() {} }, { gregal_desktop_mascot_dock: '1' });
  assert.match(funPrefs.section(), /id="prefsDesktopDock" checked/);
});
