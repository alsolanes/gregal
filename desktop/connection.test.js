const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { normalizeServer, createConnectionStore } = require('./connection');
const api = require('./connection-api');

test('an address typed by a person becomes a safe server URL', () => {
  assert.deepEqual(normalizeServer('gregal.example.com'), { url: 'https://gregal.example.com', insecure: false });
  assert.deepEqual(normalizeServer('192.168.1.20'), { url: 'http://192.168.1.20:8097', insecure: true });
  assert.deepEqual(normalizeServer('192.168.1.20:9000'), { url: 'http://192.168.1.20:9000', insecure: true });
  assert.deepEqual(normalizeServer('https://gregal.example.com/'), { url: 'https://gregal.example.com', insecure: false });
  assert.deepEqual(normalizeServer('http://127.0.0.1:8097'), { url: 'http://127.0.0.1:8097', insecure: false });
  assert.deepEqual(normalizeServer('casa.local'), { url: 'http://casa.local:8097', insecure: true });
  assert.equal(normalizeServer('http://gregal.example.com').error, 'https');
  assert.equal(normalizeServer('https://me:pw@gregal.example.com').error, 'credentials');
  assert.equal(normalizeServer('ftp://x').error, 'invalid');
  assert.equal(normalizeServer('').error, 'empty');
  assert.equal(normalizeServer('https://x.com/?token=1').error, 'invalid');
});

// Un safeStorage fals: xifra girant el text, com a mínim no el deixa pla.
const fakeSafe = { isEncryptionAvailable: () => true, encryptString: s => Buffer.from('enc:' + [...s].reverse().join('')), decryptString: b => [...b.toString().slice(4)].reverse().join('') };

test('the token is stored encrypted and the window view never carries it', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-conn-'));
  const store = createConnectionStore({ dir, safeStorage: fakeSafe });
  assert.equal(store.active(), null);
  store.remember('https://g.example.com', { token: 'sessio-secreta-123', user: 'aleix', admin: true });
  store.useServer('https://g.example.com');
  const onDisk = fs.readFileSync(path.join(dir, 'connection.json'), 'utf8');
  assert.ok(!onDisk.includes('sessio-secreta-123'));
  assert.ok(!JSON.stringify(store.view()).includes('sessio-secreta-123'));
  assert.deepEqual(store.active(), { url: 'https://g.example.com', token: 'sessio-secreta-123', user: 'aleix' });
  // Es recorda en tornar a obrir l'app.
  const again = createConnectionStore({ dir, safeStorage: fakeSafe });
  assert.equal(again.active().token, 'sessio-secreta-123');
  assert.equal(again.view().servers[0].label, 'g.example.com');
  again.useLocal();
  assert.equal(createConnectionStore({ dir, safeStorage: fakeSafe }).active(), null);
  again.forget('https://g.example.com');
  assert.equal(createConnectionStore({ dir, safeStorage: fakeSafe }).view().servers.length, 0);
});

test('without system encryption nothing is stored', () => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-conn-'));
  const store = createConnectionStore({ dir, safeStorage: { isEncryptionAvailable: () => false } });
  assert.throws(() => store.remember('https://g.example.com', { token: 't' }), /no-secure-storage/);
  assert.ok(!fs.existsSync(path.join(dir, 'connection.json')));
});

function fakeServer(routes) {
  const calls = [];
  const fetchImpl = async (url, opts) => {
    const u = new URL(url);
    calls.push({ path: u.pathname, auth: opts.headers.Authorization || '', body: opts.body ? JSON.parse(opts.body) : null });
    const h = routes[opts.method + ' ' + u.pathname];
    const [status, data] = h ? h(opts) : [404, {}];
    return { status, json: async () => data };
  };
  return { fetchImpl, calls };
}
const health = opts => opts.headers.Authorization === 'Bearer tok-ok' ? [200, { status: 'ok', protocol: 'gregal.v1', instance_id: 'x' }] : [401, {}];

test('signing in exchanges the password for a token that opens the server', async () => {
  const s = fakeServer({
    'GET /api/health': health,
    'POST /api/login': opts => JSON.parse(opts.body).password === 'bona' ? [200, { token: 'tok-ok', user: 'aleix', admin: true }] : [401, {}],
  });
  assert.deepEqual(await api.login(s.fetchImpl, 'https://g', 'aleix', 'bona'), { ok: true, token: 'tok-ok', user: 'aleix', admin: true });
  assert.deepEqual(await api.login(s.fetchImpl, 'https://g', 'aleix', 'dolenta'), { ok: false, error: 'bad-login' });
  assert.deepEqual(await api.probe(s.fetchImpl, 'https://g'), { state: 'locked' });
  assert.deepEqual(await api.withKey(s.fetchImpl, 'https://g', 'tok-ok'), { ok: true, token: 'tok-ok', user: '', admin: true });
  assert.deepEqual(await api.withKey(s.fetchImpl, 'https://g', 'no'), { ok: false, error: 'bad-key' });
});

test('an invitation creates the account and signs in', async () => {
  const s = fakeServer({
    'GET /api/health': health,
    'POST /api/register': opts => JSON.parse(opts.body).code === 'abc' ? [200, { name: 'marta' }] : [401, {}],
    'POST /api/login': () => [200, { token: 'tok-ok', user: 'marta' }],
  });
  assert.equal((await api.register(s.fetchImpl, 'https://g', 'abc', 'marta', 'pw')).ok, true);
  assert.deepEqual(await api.register(s.fetchImpl, 'https://g', 'xyz', 'marta', 'pw'), { ok: false, error: 'bad-invite' });
});

test('a server that does not answer says so', async () => {
  const fetchImpl = async () => { throw new TypeError('fetch failed'); };
  assert.deepEqual(await api.probe(fetchImpl, 'https://g'), { state: 'down', error: 'unreachable' });
  assert.deepEqual(await api.login(fetchImpl, 'https://g', 'a', 'b'), { ok: false, error: 'unreachable' });
});

// Un compte, «usuari@servidor»: el servidor surt del que va després de l'@,
// amb la mateixa regla que una adreça (https per a noms públics; http i el
// port 8097 per a casa).
test('an account id gives the user and the server, with the address rule', () => {
  const { parseAccount, resolveServer } = require('./connection');
  assert.deepEqual(parseAccount('carla@gregal.example.org'), { user: 'carla', server: 'gregal.example.org' });
  assert.deepEqual(resolveServer('carla@gregal.example.org'), { url: 'https://gregal.example.org', insecure: false, user: 'carla' });
  assert.deepEqual(resolveServer(' pau@192.168.1.20 '), { url: 'http://192.168.1.20:8097', insecure: true, user: 'pau' });
  assert.deepEqual(resolveServer('pau@192.168.1.20:9000'), { url: 'http://192.168.1.20:9000', insecure: true, user: 'pau' });
  assert.deepEqual(resolveServer('carla@https://gregal.example.org/'), { url: 'https://gregal.example.org', insecure: false, user: 'carla' });
  // Una adreça sola continua sent una adreça, sense usuari.
  assert.deepEqual(resolveServer('gregal.example.org'), { url: 'https://gregal.example.org', insecure: false });
  // No són comptes: una URL amb credencials (la rebutja normalizeServer), una @ sense res, espais.
  assert.equal(parseAccount('https://carla@gregal.example.org'), null);
  assert.equal(resolveServer('https://carla@gregal.example.org').error, 'credentials');
  assert.equal(parseAccount('@gregal.example.org'), null);
  assert.equal(parseAccount('carla@'), null);
  assert.equal(parseAccount('car la@gregal.example.org'), null);
  assert.equal(resolveServer('carla@http://gregal.example.org').error, 'https');
});

test('the Connection window signs in with the user from the account id and only the password', async () => {
  const { createConnectWindow } = require('./connect-window');
  const handlers = {};
  const ipcMain = { handle: (name, fn) => { handlers[name] = fn; }, on: (name, fn) => { handlers[name] = fn; } };
  const requests = [];
  const fetchImpl = async (url, opts) => {
    requests.push({ url, body: opts.body ? JSON.parse(opts.body) : null });
    if (url.endsWith('/api/login')) return { status: 200, json: async () => ({ token: 'tok', user: 'carla', admin: false }) };
    if (url.endsWith('/api/health') && opts.headers.Authorization) return { status: 200, json: async () => ({ status: 'ok', protocol: 'gregal.v1' }) };
    return { status: 401, json: async () => ({}) };
  };
  const remembered = [];
  const store = { view: () => ({ mode: 'local', servers: [] }), remember: (url, r) => remembered.push([url, r.user]), useServer() {}, token: () => '' };
  // Només la finestra oberta pot parlar: se n'obre una de mentida.
  const sender = { id: 1 };
  const frame = {};
  const win = { isDestroyed: () => false, webContents: Object.assign(sender, { mainFrame: frame, setWindowOpenHandler() {}, on() {} }), removeMenu() {}, once() {}, loadFile: () => Promise.resolve(), show() {}, focus() {}, close() {} };
  const BW = function () { return win; };
  const conn = createConnectWindow({ BrowserWindow: BW, ipcMain, getMainWin: () => null, store, fetchImpl, pageOptions: () => ({}), theme: () => ({}), envLocked: false, switchTo: async () => true, dir: __dirname });
  conn.open();
  const event = { sender, senderFrame: frame };
  const probe = await handlers['gregal:conn-probe'](event, 'carla@gregal.example.org');
  assert.equal(probe.url, 'https://gregal.example.org');
  assert.equal(probe.user, 'carla');
  assert.equal(probe.state, 'locked');
  const r = await handlers['gregal:conn-signin'](event, { server: 'carla@gregal.example.org', method: 'login', user: '', password: 'secret-pass' });
  assert.deepEqual(r, { ok: true });
  const login = requests.find(q => q.url === 'https://gregal.example.org/api/login');
  assert.deepEqual(login.body, { user: 'carla', password: 'secret-pass' });
  assert.deepEqual(remembered, [['https://gregal.example.org', 'carla']]);
});

// L'enllaç d'una invitació (el del QR) porta el servidor i el codi.
test('an invitation link gives the server and the one-use code', () => {
  const { parseInvite } = require('./connection');
  const code = '0123456789abcdef0123456789ABCDEF';
  assert.deepEqual(parseInvite('https://gregal.example.org/invite#' + code), { server: 'https://gregal.example.org', code: code.toLowerCase() });
  assert.deepEqual(parseInvite('http://192.168.1.20:8097/invite#code=' + code), { server: 'http://192.168.1.20:8097', code: code.toLowerCase() });
  assert.deepEqual(parseInvite('gregal://invite?server=' + encodeURIComponent('https://gregal.example.org') + '&code=' + code), { server: 'https://gregal.example.org', code: code.toLowerCase() });
  assert.equal(parseInvite('https://gregal.example.org/invite'), null, 'no code');
  assert.equal(parseInvite('https://gregal.example.org/other#' + code), null);
  assert.equal(parseInvite('http://gregal.example.org/invite#' + code), null, 'http outside home');
  assert.equal(parseInvite('gregal://invite?server=https%3A%2F%2Fgregal.example.org&code=xyz'), null);
  assert.equal(parseInvite('carla@gregal.example.org'), null);
});
