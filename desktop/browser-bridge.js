// Pont entre l'eina `browser` de l'agent (backend Go) i el panell de
// navegador de l'app. El procés principal obre un servidor HTTP NOMÉS a
// 127.0.0.1, amb port aleatori i un token de 256 bits que passa al backend
// per l'entorn quan l'engega (GREGAL_APP_BROWSER). El backend hi envia
// ordres CDP i aquí es reenvien a webContents.debugger del webview de
// l'agent (partició persist:gregal-browser, la mateixa que el navegador de
// l'app: comparteixen sessions iniciades).
//
// Seguretat:
//   - només loopback (adreça remota i capçalera Host comprovades: res de
//     DNS rebinding) i cap petició amb Origin (cap pàgina web hi pot parlar);
//   - Authorization: Bearer <token> obligatori, comparació en temps constant;
//   - només dominis CDP de pàgina (Page, Runtime, Input, DOM): res de
//     Browser.*, Target.*, Storage.* ni Network.* que sortirien del webview;
//   - Page.navigate només a http(s) i mai a l'origen del mateix backend;
//   - el webview de destí l'ha de registrar la pàgina de confiança per IPC
//     i main.js comprova que és un guest d'aquesta finestra i partició.
//
// Contracte (POST, JSON): /attach, /cdp {method, params}, /release,
// /handoff {message, seconds}. Vegeu internal/tools/browser_app.go.
//
// /handoff és el «passa-m'ho»: l'agent necessita que l'usuari faci una cosa
// ell mateix al panell (iniciar sessió, escriure una contrasenya, resoldre
// un CAPTCHA, triar un compte). El panell mostra el missatge amb «Fet» i
// «Cancel·la» i la petició espera la resposta (o el temps màxim). Si el
// backend talla la petició (aturada del torn), l'avís desapareix.
const http = require('node:http');
const crypto = require('node:crypto');

// Accessibility és només de lectura: l'eina browser llegeix la pàgina com un
// arbre d'accessibilitat (internal/tools/browser_ax.go). Sense, queia a la
// lectura antiga i les webs fetes amb JavaScript sortien buides.
const ALLOWED_DOMAINS = new Set(['Page', 'Runtime', 'Input', 'DOM', 'Accessibility']);
const MAX_BODY = 1024 * 1024;
const HANDOFF_DEFAULT_S = 600, HANDOFF_MAX_S = 1800;

// handoffSeconds: el temps que l'agent espera l'usuari, dins de marges.
function handoffSeconds(v) {
  const n = Number(v);
  if (!Number.isFinite(n) || n <= 0) return HANDOFF_DEFAULT_S;
  return Math.min(Math.max(Math.round(n), 15), HANDOFF_MAX_S);
}
const PROTOCOL_VERSION = '1.3';

function isLoopbackAddress(address) {
  const a = String(address || '');
  return a === '::1' || /^(::ffff:)?127\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(a);
}

function safeEqual(a, b) {
  const x = Buffer.from(String(a));
  const y = Buffer.from(String(b));
  return x.length === y.length && crypto.timingSafeEqual(x, y);
}

function allowedMethod(method) {
  if (typeof method !== 'string' || !/^[A-Z][A-Za-z]+\.[a-zA-Z]+$/.test(method)) return false;
  return ALLOWED_DOMAINS.has(method.split('.')[0]);
}

// loopbackHostname: tots els noms d'aquest ordinador (127.0.0.0/8,
// localhost i *.localhost, ::1, 0.0.0.0 i l'IPv4 dins d'IPv6). L'URL ja
// normalitza 0x7f000001, 2130706433 o 127.1 a 127.0.0.1.
function loopbackHostname(hostname) {
  const h = String(hostname || '').toLowerCase().replace(/^\[|\]$/g, '').replace(/\.$/, '');
  if (h === 'localhost' || h.endsWith('.localhost') || h === '::1' || h === '0.0.0.0' || h === '::') return true;
  if (/^127\.\d{1,3}\.\d{1,3}\.\d{1,3}$/.test(h)) return true;
  // ::ffff:127.x.y.z, que l'URL escriu en hexadecimal (::ffff:7f00:1).
  return /^::ffff:(127\.\d{1,3}\.\d{1,3}\.\d{1,3}|7f[0-9a-f]{2}:[0-9a-f]{1,4})$/.test(h);
}

function urlPort(u) {
  return u.port || (u.protocol === 'https:' ? '443' : u.protocol === 'http:' ? '80' : '');
}

// ownBackendURL diu si url és la interfície del mateix backend de l'app
// (blockedOrigin), també escrita amb un altre nom de loopback: abans
// http://localhost:8097 o http://[::1]:8097 passaven perquè només es
// comparava l'origen exacte (http://127.0.0.1:8097). El backend gestionat
// escolta a loopback sense token: una pàgina seva al navegador de l'agent
// podria aprovar els seus propis permisos o canviar la configuració.
function ownBackendURL(url, blockedOrigin) {
  const blocked = blockedOrigin ? blockedOrigin() : '';
  if (!blocked) return false;
  let u, b;
  try { u = new URL(url); b = new URL(blocked); } catch (e) { return false; }
  if (!['http:', 'https:'].includes(u.protocol)) return false;
  if (u.origin === b.origin) return true;
  return loopbackHostname(u.hostname) && loopbackHostname(b.hostname) && urlPort(u) === urlPort(b);
}

function navigableURL(url, blockedOrigin) {
  try {
    const u = new URL(url);
    if (!['http:', 'https:'].includes(u.protocol) || u.username || u.password) return false;
    return !ownBackendURL(url, blockedOrigin);
  } catch (e) { return false; }
}

// blockedMessage és el que llegeix el model quan el pont no navega: el motiu
// i què pot fer en lloc d'això.
function blockedMessage(url, blockedOrigin) {
  if (ownBackendURL(url, blockedOrigin)) {
    return 'navigation blocked by the app bridge: ' + String(url).slice(0, 200) + ' is Gregal\'s own interface (the backend of this desktop app), '
      + 'which the agent browser never opens, because from there it could approve its own permissions or change settings. '
      + 'To look at a Gregal UI, start another Gregal instance on a different port (for example: gregal --serve --port 8123) and open that address instead.';
  }
  return 'navigation blocked by the app bridge: only http(s) addresses without user:password are allowed';
}

// createBrowserBridge: notify(state, extra) avisa la finestra ('show'
// mostra el panell de l'agent, 'active' l'agent el fa servir, 'released'
// torna a l'usuari, 'handoff'/'handoff-end' amb {id, message} demana o
// retira el «passa-m'ho»); blockedOrigin() és l'origen del backend.
function createBrowserBridge(options = {}) {
  const notify = options.notify || (() => {});
  // Els «passa-m'ho» pendents, compartits amb els ponts de cada sessió:
  // la finestra respon per id sense saber de quina sessió és.
  const handoffs = options.handoffs || new Map();
  const blockedOrigin = options.blockedOrigin || (() => '');
  const token = options.token || crypto.randomBytes(32).toString('hex');
  const attachTimeoutMs = options.attachTimeoutMs ?? 12000;
  let server = null;
  let port = 0;
  let target = null;
  let attached = false;
  let waiters = [];
  const scoped = new Map();
  function forSession(id) {
    if (!scoped.has(id)) scoped.set(id, createBrowserBridge({ ...options, handoffs, notify: (state, extra) => notify({ ...(extra || {}), state, session: id }) }));
    return scoped.get(id);
  }

  const alive = () => !!target && !(typeof target.isDestroyed === 'function' && target.isDestroyed());

  function detach() {
    if (target && attached) {
      try { target.debugger.detach(); } catch (e) { /* ja desenganxat */ }
    }
    attached = false;
  }

  // setTarget: el webview de l'agent ja és a punt (main.js n'ha validat
  // l'origen). Un de nou substitueix l'anterior.
  function setTarget(wc, session = '') {
    if (session) { forSession(session).setTarget(wc); return; }
    if (!wc || wc === target) return;
    detach();
    target = wc;
    wc.once?.('destroyed', () => {
      if (target === wc) { target = null; attached = false; }
    });
    wc.debugger.on?.('detach', () => {
      if (target === wc) attached = false;
    });
    const ready = waiters;
    waiters = [];
    for (const w of ready) w(true);
  }

  function clearTarget(wc) {
    for (const child of scoped.values()) child.clearTarget(wc);
    if (wc && wc !== target) return;
    detach();
    target = null;
  }

  function ensureAttached() {
    if (!alive()) return false;
    if (!attached) {
      if (!target.debugger.isAttached()) target.debugger.attach(PROTOCOL_VERSION);
      attached = true;
    }
    return true;
  }

  function waitTarget(ms) {
    if (alive()) return Promise.resolve(true);
    notify('show');
    return new Promise(resolve => {
      const done = ok => { clearTimeout(timer); waiters = waiters.filter(w => w !== done); resolve(ok); };
      const timer = setTimeout(() => done(false), ms);
      waiters.push(done);
    });
  }

  function send(res, status, body) {
    const raw = JSON.stringify(body);
    res.writeHead(status, { 'Content-Type': 'application/json', 'Cache-Control': 'no-store' });
    res.end(raw);
  }

  function readBody(req) {
    return new Promise((resolve, reject) => {
      let size = 0;
      const chunks = [];
      req.on('data', chunk => {
        size += chunk.length;
        if (size > MAX_BODY) { reject(Object.assign(new Error('body too large'), { status: 413 })); req.destroy(); return; }
        chunks.push(chunk);
      });
      req.on('end', () => {
        if (!chunks.length) return resolve({});
        try { resolve(JSON.parse(Buffer.concat(chunks).toString('utf8'))); } catch (e) { reject(Object.assign(new Error('invalid JSON'), { status: 400 })); }
      });
      req.on('error', reject);
    });
  }

  // authorize torna l'error (status, missatge) o null si la petició és bona.
  function authorize(req) {
    if (!isLoopbackAddress(req.socket && req.socket.remoteAddress)) return [403, 'loopback only'];
    const host = String(req.headers.host || '');
    if (port && host !== '127.0.0.1:' + port) return [403, 'bad host'];
    if (req.headers.origin) return [403, 'browser requests are not allowed'];
    if (req.method !== 'POST') return [405, 'POST only'];
    const auth = String(req.headers.authorization || '');
    if (!auth.startsWith('Bearer ') || !safeEqual(auth.slice(7), token)) return [401, 'unauthorized'];
    return null;
  }

  async function handle(req, res) {
    const denied = authorize(req);
    if (denied) return send(res, denied[0], { error: denied[1] });
    let body;
    try { body = await readBody(req); } catch (e) { return send(res, e.status || 400, { error: e.message }); }
    const path = String(req.url || '').split('?')[0];
    const scope = req.headers['x-gregal-session'];
    if (scope && (typeof scope !== 'string' || !/^[a-zA-Z0-9_.-]{1,128}$/.test(scope))) return send(res,400,{error:'invalid browser session'});
    return (scope ? forSession(scope).dispatch : dispatch)(path, body, res);
  }

  async function dispatch(path, body, res) {
    if (path === '/attach') {
      if (!(await waitTarget(attachTimeoutMs))) return send(res, 503, { error: 'the app browser pane is not ready' });
      try { ensureAttached(); } catch (e) { return send(res, 409, { error: 'cannot attach to the app browser: ' + e.message }); }
      notify('active');
      return send(res, 200, { ok: true });
    }
    if (path === '/release') {
      detach();
      notify('released');
      return send(res, 200, { ok: true });
    }
    if (path === '/handoff') {
      if (!alive()) return send(res, 410, { error: 'the app browser pane was closed' });
      const message = String(body && body.message || '').replace(/\s+/g, ' ').trim().slice(0, 400);
      if (!message) return send(res, 400, { error: 'handoff needs a message for the user' });
      const id = crypto.randomBytes(8).toString('hex');
      const reason = await new Promise(resolve => {
        const finish = r => { if (!handoffs.has(id)) return; clearTimeout(timer); handoffs.delete(id); resolve(r); };
        const timer = setTimeout(() => finish('timeout'), handoffSeconds(body && body.seconds) * 1000);
        handoffs.set(id, finish);
        // El backend ha tallat (torn aturat): ningú espera la resposta.
        res.on('close', () => { if (!res.writableEnded) finish('aborted'); });
        notify('handoff', { id, message });
      });
      notify('handoff-end', { id, reason });
      if (reason === 'aborted') return;
      return send(res, 200, { ok: true, done: reason === 'done', reason });
    }
    if (path === '/cdp') {
      const method = body && body.method;
      const params = body && body.params && typeof body.params === 'object' ? body.params : {};
      if (!allowedMethod(method)) return send(res, 200, { error: { message: 'CDP method not allowed by the app bridge: ' + String(method).slice(0, 80) } });
      if (method === 'Page.navigate' && !navigableURL(params.url, blockedOrigin)) {
        // El panell ho diu en lloc de quedar-se en blanc.
        notify('blocked', { url: String(params.url || '').slice(0, 300), own: ownBackendURL(params.url, blockedOrigin) });
        return send(res, 200, { error: { message: blockedMessage(params.url, blockedOrigin) } });
      }
      if (!alive()) return send(res, 410, { error: 'the app browser pane was closed' });
      try { ensureAttached(); } catch (e) { return send(res, 409, { error: 'cannot attach to the app browser: ' + e.message }); }
      // L'usuari ha de veure on va l'agent: navegar o capturar porta el
      // panell a la vista si l'havia amagat.
      if (method === 'Page.navigate' || method === 'Page.captureScreenshot') notify('show');
      try {
        const result = await target.debugger.sendCommand(method, params);
        return send(res, 200, { result: result || {} });
      } catch (e) {
        return send(res, 200, { error: { message: String(e && e.message || e) } });
      }
    }
    return send(res, 404, { error: 'not found' });
  }

  function start() {
    return new Promise((resolve, reject) => {
      server = http.createServer((req, res) => {
        handle(req, res).catch(e => { try { send(res, 500, { error: String(e && e.message || e) }); } catch (x) {} });
      });
      server.on('error', reject);
      server.listen(0, '127.0.0.1', () => {
        port = server.address().port;
        resolve({ port, url: envValue() });
      });
    });
  }

  function envValue() {
    return port ? 'http://127.0.0.1:' + port + '/?token=' + token : '';
  }

  function close() {
    for (const child of scoped.values()) child.close();
    scoped.clear();
    detach();
    target = null;
    for (const w of waiters.splice(0)) w(false);
    if (!options.handoffs) for (const finish of [...handoffs.values()]) finish('cancelled');
    if (server) server.close();
    server = null;
  }

  // notifyBlocked: main.js ha aturat una navegació del webview wc (un enllaç,
  // una redirecció o un iframe cap al backend). Avisa el panell de la sessió
  // que el fa servir; una pestanya manual va al panell que es veu.
  function notifyBlocked(wc, url, onlyIfMine = false) {
    for (const child of scoped.values()) if (child.notifyBlocked(wc, url, true)) return true;
    if (onlyIfMine && (!wc || wc !== target)) return false;
    notify('blocked', { url: String(url || '').slice(0, 300), own: ownBackendURL(url, blockedOrigin) });
    return true;
  }

  // resolveHandoff: la resposta de l'usuari (des de la finestra de confiança).
  function resolveHandoff(id, done) {
    const finish = handoffs.get(String(id));
    if (!finish) return false;
    finish(done ? 'done' : 'cancelled');
    return true;
  }

  return {
    start, close, envValue, handle, dispatch, setTarget, clearTarget, resolveHandoff, notifyBlocked,
    pendingHandoffs: () => handoffs.size,
    isAttached: () => attached,
    hasTarget: alive,
    get port() { return port; },
  };
}

// guestWindowOpen decideix què fa un enllaç que obre finestra dins d'un
// webview del navegador (target=_blank, window.open): abans es denegava
// sempre i els enllaços «semblaven trencats». Ara:
//   - 'same'  un enllaç normal s'obre al mateix panell (navegar de debò);
//   - 'popup' un window.open amb mides (inici de sessió OAuth, pagaments)
//             obre una finestra petita amb la mateixa partició, perquè el
//             flux que espera window.opener funcioni;
//   - 'deny'  res que no sigui http(s) ni l'origen del mateix backend.
function guestWindowOpen(details, blockedOrigin) {
  const url = details && details.url;
  if (!navigableURL(url, blockedOrigin)) return 'deny';
  const features = String(details.features || '');
  if (/(^|,)\s*(width|height|popup)\s*(=|,|$)/i.test(features)) return 'popup';
  return 'same';
}

// validGuest diu si un webContents és el webview de l'agent d'aquesta
// finestra: tipus webview, allotjat a la finestra i a la partició pròpia.
function validGuest(guest, hostWebContents, partitionSession) {
  if (!guest || typeof guest.getType !== 'function') return false;
  if (typeof guest.isDestroyed === 'function' && guest.isDestroyed()) return false;
  if (guest.getType() !== 'webview') return false;
  if (!hostWebContents || guest.hostWebContents !== hostWebContents) return false;
  if (partitionSession && guest.session !== partitionSession) return false;
  return true;
}

module.exports = { createBrowserBridge, validGuest, isLoopbackAddress, allowedMethod, navigableURL, ownBackendURL, loopbackHostname, blockedMessage, handoffSeconds, guestWindowOpen, AGENT_BROWSER_PARTITION: 'persist:gregal-browser' };
