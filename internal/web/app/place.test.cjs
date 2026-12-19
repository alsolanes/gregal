// On treballa Gregal (place.js): què diuen la targeta de Compte i connexió i
// la xapa de Configuració a l'escriptori i al navegador.
const { test } = require('node:test');
const assert = require('node:assert/strict');

const desktop = (connection, extra = {}) => ({ connection, switchConnection() {}, openConnection() {}, ...extra });

test('on the desktop at home: this computer, the saved servers to go to and a way to add one', async () => {
  const { placeInfo, placeText } = await import('./place.js');
  const info = placeInfo(desktop({ mode: 'local', servers: [{ url: 'https://gregal.example.org', label: 'gregal.example.org', user: 'carla' }] }), { hostname: '127.0.0.1' });
  assert.equal(info.kind, 'local');
  assert.equal(info.canAdd, true);
  assert.deepEqual(info.places.map(p => [p.to, p.current]), [['local', true], ['https://gregal.example.org', false]]);
  const txt = placeText(info, false);
  assert.equal(txt.where, 'Treballes en aquest ordinador');
  assert.equal(txt.chip, 'Aquest ordinador');
  assert.match(txt.help, /es queden on es creen/);
  assert.equal(txt.locked, '');
  assert.equal(placeText(info, true).where, 'You are working on this computer');
});

test('on the desktop on a server: its name and account, and this computer to go back to', async () => {
  const { placeInfo, placeText } = await import('./place.js');
  const info = placeInfo(desktop({ mode: 'server', label: 'gregal.example.org', user: 'carla', servers: [] }), { hostname: 'gregal.example.org' });
  assert.equal(info.kind, 'server');
  assert.deepEqual(info.places.map(p => [p.to, p.current]), [['local', false], ['', true]]);
  assert.equal(placeText(info, false).where, 'Treballes al servidor gregal.example.org com a carla');
  assert.equal(placeText(info, true).chip, 'gregal.example.org');
});

test('GREGAL_URL fixes the place: no switching, no adding, and it says why', async () => {
  const { placeInfo, placeText } = await import('./place.js');
  const info = placeInfo(desktop({ mode: 'server', label: 'gregal.example.org', user: '', locked: true, servers: [] }), {});
  assert.equal(info.canAdd, false);
  assert.deepEqual(info.places.map(p => p.current), [true]);
  assert.match(placeText(info, false).locked, /GREGAL_URL/);
});

test('in the browser the address says where: loopback is this computer, anything else a server', async () => {
  const { placeInfo, placeText } = await import('./place.js');
  for (const hostname of ['localhost', '127.0.0.1', '[::1]']) assert.equal(placeInfo(undefined, { hostname, host: hostname + ':8097' }).kind, 'local');
  const info = placeInfo(undefined, { hostname: 'gregal.example.org', host: 'gregal.example.org' });
  assert.deepEqual([info.kind, info.label, info.canAdd, info.places.length], ['server', 'gregal.example.org', false, 0]);
  assert.equal(placeText(info, false).locked, '');
});

test('the header place chip: this computer and the saved servers, only on the desktop', async () => {
  const { placeMenu } = await import('./place-switch.js');
  const { placeInfo } = await import('./place.js');
  const home = placeMenu(placeInfo(desktop({ mode: 'local', servers: [{ url: 'https://gregal.example.org', label: 'gregal.example.org', user: 'carla' }] }), { hostname: '127.0.0.1' }), false);
  assert.equal(home.chip, 'Aquest ordinador');
  assert.deepEqual(home.items.map(i => [i.to, i.label, i.sub, i.current]), [['local', 'Aquest ordinador', 'Local', true], ['https://gregal.example.org', 'gregal.example.org', 'com a carla', false]]);
  assert.equal(home.add, 'Connecta un servidor…');
  const away = placeMenu(placeInfo(desktop({ mode: 'server', label: 'gregal.example.org', user: 'carla', servers: [] }), { hostname: 'gregal.example.org' }), true);
  assert.equal(away.kind, 'server');
  assert.deepEqual(away.items.map(i => [i.to, i.current]), [['local', false], ['', true]]);
  assert.equal(placeMenu(placeInfo(null, { hostname: 'gregal.example.org' }), false), null);
  // Fixat per GREGAL_URL: la xapa diu on ets, però no ofereix cap canvi.
  const fixed = placeMenu(placeInfo(desktop({ mode: 'server', label: 'x', locked: true, servers: [] }), {}), false);
  assert.deepEqual([fixed.chip, fixed.items.length, fixed.add], ['x', 0, '']);
});
