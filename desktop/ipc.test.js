const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const { createRequire } = require('node:module');

test('native IPC and credentials reject foreign pages and subframes', async () => {
  const listeners = new Map();
  const handlers = new Map();
  let dialogCalls = 0;
  const electron = {
    app: { getPath: () => path.join(require('node:os').tmpdir(), 'gregal-ipc-test-no-profile'), whenReady: () => ({ then() {} }), on() {} },
    ipcMain: { on: (name, fn) => listeners.set(name, fn), handle: (name, fn) => handlers.set(name, fn) },
    dialog: { showOpenDialog: async () => { dialogCalls++; return { canceled: true }; } },
    nativeTheme: { shouldUseDarkColors: false },
  };
  const localRequire = createRequire(path.join(__dirname, 'main.js'));
  const context = {
    require: name => name === 'electron' ? electron : localRequire(name),
    process: { env: { GREGAL_TOKEN: 'bridge-test-token' }, platform: process.platform },
    __dirname, URL, console, setTimeout, clearTimeout,
  };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'main.js'), 'utf8') + '\nthis.testWire = wireIPC; this.testSetUpdater = value => { updateController = value; }; this.testSetFailure = (logs, code) => { lastBackendLogs = logs; backendEarlyExit = code; };', context);
  const frame = { url: 'http://127.0.0.1:8097/' };
  const webContents = { mainFrame: frame };
  context.testWire(() => ({ webContents }));
  const trusted = { sender: webContents, senderFrame: frame };
  listeners.get('gregal:connection')(trusted);
  assert.equal(trusted.returnValue.token, 'bridge-test-token');
  assert.equal(await handlers.get('gregal:choose-folder')(trusted), null);
  assert.equal(dialogCalls, 1);
  for (const event of [
    { sender: {}, senderFrame: frame },
    { sender: webContents, senderFrame: { url: frame.url } },
  ]) {
    listeners.get('gregal:connection')(event);
    assert.equal(event.returnValue.token, '');
    assert.equal(await handlers.get('gregal:choose-folder')(event), null);
    assert.equal(await handlers.get('gregal:save-doc-pdf')(event,'notes'), null);
    assert.equal(await handlers.get('gregal:save-doc-copy')(event,{id:'x',version:1,scope:'',format:'txt',name:'A',session:'default'}), null);
  }
  frame.url = 'https://untrusted.example.org/';
  listeners.get('gregal:connection')(trusted);
  assert.equal(trusted.returnValue.token, '');
  assert.equal(await handlers.get('gregal:retry-backend')(trusted).then(result => result.ok), false);
  assert.equal(await handlers.get('gregal:notify')(trusted, { title: 'Test', body: 'Test' }), false);
  assert.equal(await handlers.get('gregal:save-doc-pdf')(trusted,'test'),null);
  assert.equal(await handlers.get('gregal:choose-folder')(trusted), null);
  assert.equal(dialogCalls, 1);
  frame.url = 'http://127.0.0.1:8097/';
  const updateCalls = [];
  context.testSetUpdater({
    getStatus: () => { updateCalls.push('status'); return { state: 'idle' }; },
    check: () => { updateCalls.push('check'); return 'check'; },
    download: () => { updateCalls.push('download'); return 'download'; },
    install: () => { updateCalls.push('install'); return 'install'; },
    openPage: () => { updateCalls.push('page'); return 'page'; },
  });
  const updateChannels = ['gregal:update-status', 'gregal:update-check', 'gregal:update-download', 'gregal:update-install', 'gregal:update-page'];
  for (const channel of updateChannels) assert.notEqual(await handlers.get(channel)(trusted), null);
  assert.deepEqual(updateCalls, ['status', 'check', 'download', 'install', 'page']);
  updateCalls.length = 0;
  for (const channel of updateChannels) {
    assert.equal(await handlers.get(channel)({ sender: {}, senderFrame: frame }), null);
    assert.equal(await handlers.get(channel)({ sender: webContents, senderFrame: { url: frame.url } }), null);
  }
  frame.url = 'https://untrusted.example.org/';
  for (const channel of ['gregal:update-status', 'gregal:update-check', 'gregal:update-download', 'gregal:update-install', 'gregal:update-page']) {
    assert.equal(await handlers.get(channel)(trusted), null);
  }
  assert.deepEqual(updateCalls, []);
  // Els detalls de per què no arrenca només per a error.html (o l'app), mai
  // per a una pàgina de fora; i amb les línies del log tallades.
  assert.equal(await handlers.get('gregal:startup-error')(trusted), null);
  assert.equal(await handlers.get('gregal:open-backend-log')(trusted), false);
  frame.url = require('node:url').pathToFileURL(path.join(__dirname, 'error.html')).href + '?lang=ca&reason=start';
  context.testSetFailure(['x'.repeat(1000) + '\nsegona línia', ''], 3);
  const info = await handlers.get('gregal:startup-error')(trusted);
  assert.equal(info.code, 3);
  assert.deepEqual(info.logs.map(l => l.length), [400, 'segona línia'.length]);
  assert.equal(info.server, '');
  // Un altre fitxer local no és error.html.
  frame.url = require('node:url').pathToFileURL(path.join(__dirname, 'loading.html')).href;
  assert.equal(await handlers.get('gregal:startup-error')(trusted), null);
});

test('a document window opens only for the app page, and gets the token', async () => {
  const handlers = new Map();
  const listeners = new Map();
  const created = [];
  class BrowserWindow {
    constructor() {
      this.webContents = { mainFrame: { url: '' }, on() {}, setWindowOpenHandler() {} };
      created.push(this);
    }
    once() {}
    loadURL(url) { this.webContents.mainFrame.url = url; return Promise.resolve(); }
    isDestroyed() { return false; }
    isMinimized() { return false; }
    focus() { this.focused = true; }
  }
  const electron = {
    app: { getPath: () => path.join(require('node:os').tmpdir(), 'gregal-ipc-test-no-profile'), whenReady: () => ({ then() {} }), on() {} },
    ipcMain: { on: (name, fn) => listeners.set(name, fn), handle: (name, fn) => handlers.set(name, fn) },
    nativeTheme: { shouldUseDarkColors: false },
    BrowserWindow,
  };
  const localRequire = createRequire(path.join(__dirname, 'main.js'));
  const context = {
    require: name => name === 'electron' ? electron : localRequire(name),
    process: { env: { GREGAL_TOKEN: 'doc-test-token' }, platform: process.platform },
    __dirname, URL, console, setTimeout, clearTimeout,
  };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'main.js'), 'utf8') + '\nthis.testWire = wireIPC;', context);
  const frame = { url: 'http://127.0.0.1:8097/' };
  const webContents = { mainFrame: frame };
  context.testWire(() => ({ webContents }));
  const open = handlers.get('gregal:open-doc');
  for (const event of [{ sender: {}, senderFrame: frame }, { sender: webContents, senderFrame: { url: frame.url } }]) {
    assert.equal(await open(event, 'abc123', 'default'), false);
  }
  assert.equal(created.length, 0);
  const trusted = { sender: webContents, senderFrame: frame };
  assert.equal(await open(trusted, 'abc123', 'default'), true);
  assert.equal(await open(trusted, 'abc123', 'default'), true);
  assert.equal(created.length, 1);
  assert.equal(created[0].focused, true);
  assert.equal(await open(trusted, 'w1', 'default', 'mine'), true);
  assert.match(created[1].webContents.mainFrame.url, /\/app\/doc\/w1\?session=default&scope=mine$/);
  const doc = created[0].webContents;
  const fromDoc = { sender: doc, senderFrame: doc.mainFrame };
  listeners.get('gregal:connection')(fromDoc);
  assert.equal(fromDoc.returnValue.token, 'doc-test-token');
  // La finestra del document no pot obrir-ne d'altres.
  assert.equal(await open(fromDoc, 'zzz', 'default'), false);
});

test('a live local task offers Minimize on close without intercepting explicit quit, remote sessions or other frames', async () => {
  const handlers = new Map(), questions = [], answers = [];
  const base = path.join(__dirname, 'main.js');
  const realRequire = createRequire(base);
  const electron = {
    app: { getPath: () => path.join(require('node:os').tmpdir(), 'gregal-ipc-no-profile'), whenReady: () => ({ then() {} }), on() {} },
    ipcMain: { on: (name, fn) => handlers.set(name, fn), handle() {} },
    dialog: { showMessageBox(_win, options) { questions.push(options); return new Promise(resolve => answers.push(response=>resolve({response}))); }},
    nativeTheme: { shouldUseDarkColors: false },
  };
  const ctx = { require: name => name === 'electron' ? electron : realRequire(name), process: { env: {}, platform: process.platform }, __dirname, URL, console, setTimeout, clearTimeout };
  vm.runInNewContext(fs.readFileSync(base, 'utf8') + `
this.attach=win=>{ wireIPC(()=>win); backend={exitCode:null, signalCode:null};guardPersistentClose(win) };
this.stop=()=>{backendStopping=true};
this.remote=()=>{MANAGED=false};`, ctx);
  let minimized = 0, closed = 0;
  const frame={url:'http://127.0.0.1:8097/codi/'};
  const win = Object.assign(new (require('node:events').EventEmitter)(), {
    webContents:{mainFrame:frame}, isDestroyed:()=>false, minimize(){minimized++},
    close(){let prevented=false;this.emit('close',{preventDefault(){prevented=true}});if(!prevented)closed++},
  });
  const flush=()=>new Promise(resolve=>setImmediate(resolve));
  ctx.attach(win);
  const sender={sender:win.webContents,senderFrame:frame};
  const update=handlers.get('gregal:persistent-running');
  update({...sender,senderFrame:{url:frame.url}},true);
  update(sender,'true');
  win.close();
  assert.equal(closed,1);
  update(sender,true);
  win.close();win.close();
  assert.equal(questions.length,1);
  assert.equal(questions[0].cancelId,2);
  answers.shift()(0);await flush();
  assert.equal(minimized,1);
  assert.equal(closed,1);
  win.close();answers.shift()(2);await flush();
  assert.equal(closed,1);
  win.close();answers.shift()(1);await flush();
  assert.equal(closed,2);
  update(sender,false);ctx.remote();update(sender,true);
  win.close();
  assert.equal(closed,3);
  assert.equal(questions.length,3);
  const ctx2 = {...ctx};
  vm.runInNewContext(fs.readFileSync(base,'utf8')+`
this.attach=win=>{backend={exitCode:null,signalCode:null};localPersistentRunning=true;backendStopping=true;guardPersistentClose(win)}`,ctx2);
  win.removeAllListeners();
  ctx2.attach(win);
  win.close();
  assert.equal(closed,4);
  assert.equal(questions.length,3);
});
