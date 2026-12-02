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
