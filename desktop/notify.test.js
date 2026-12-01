const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const { createRequire } = require('node:module');

// L'avís de Windows porta a la conversa d'on ve. Abans deia «Tasca
// completada (pas 0)» i tocar-lo no obria res.
function wire() {
  const handlers = new Map();
  const notes = [];
  class Notification {
    static isSupported() { return true; }
    constructor(opts) { this.opts = opts; this.events = {}; notes.push(this); }
    on(name, fn) { this.events[name] = fn; }
    show() { this.shown = true; }
  }
  const appIds = [];
  const electron = {
    app: { getPath: () => path.join(require('node:os').tmpdir(), 'gregal-notify-test'), whenReady: () => ({ then() {} }), on() {}, setAppUserModelId: id => appIds.push(id) },
    ipcMain: { on() {}, handle: (name, fn) => handlers.set(name, fn) },
    dialog: {}, nativeTheme: { shouldUseDarkColors: false }, Notification,
  };
  const localRequire = createRequire(path.join(__dirname, 'main.js'));
  const context = {
    require: name => name === 'electron' ? electron : localRequire(name),
    process: { env: { GREGAL_TOKEN: 't' }, platform: 'win32' },
    __dirname, URL, console, setTimeout, clearTimeout,
  };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'main.js'), 'utf8') + '\nthis.testWire = wireIPC;', context);
  const frame = { url: 'http://127.0.0.1:8097/' };
  const sent = [];
  const webContents = { mainFrame: frame, send: (...a) => sent.push(a), isDestroyed: () => false };
  let focused = false;
  context.testWire(() => ({ webContents, isFocused: () => focused }));
  const event = { sender: webContents, senderFrame: frame };
  return { handlers, notes, sent, event, appIds, focus: v => { focused = v; } };
}

test('a clicked notification asks the page to open its conversation', async () => {
  const w = wire();
  assert.deepEqual(w.appIds, ['xyz.solanes.gregal']);
  const ok = await w.handlers.get('gregal:notify')(w.event, { title: 'Web de la Marta', body: 'Ja la tens a http://127.0.0.1:5173', open: 'session:s-12ab' });
  assert.equal(ok, true);
  assert.equal(w.notes.length, 1);
  assert.equal(w.notes[0].opts.title, 'Web de la Marta');
  assert.equal(w.notes[0].shown, true);
  w.notes[0].events.click();
  assert.deepEqual(w.sent, [['gregal:notification-open', 'session:s-12ab']]);
});

test('a notification without a valid target only brings the app forward', async () => {
  const w = wire();
  for (const open of ['', 'javascript:alert(1) x', 'session:', { x: 1 }]) {
    await w.handlers.get('gregal:notify')(w.event, { title: 'Gregal', body: 'b', open });
  }
  for (const n of w.notes) n.events.click();
  assert.deepEqual(w.sent, []);
});

test('no notification while the window has focus', async () => {
  const w = wire();
  w.focus(true);
  assert.equal(await w.handlers.get('gregal:notify')(w.event, { title: 'Gregal', body: 'b', open: 'session:a' }), false);
  assert.equal(w.notes.length, 0);
});
