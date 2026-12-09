'use strict';
// A quin Gregal es connecta l'app: «Aquest ordinador» (el backend que arrenca
// ella mateixa) o un servidor. Els servidors fets servir es recorden per
// tornar-hi amb un clic. El token es desa xifrat amb el sistema
// (safeStorage: DPAPI a Windows, Keychain a macOS) i no surt mai del procés
// principal cap a la finestra de connexió; només la pàgina del servidor el
// rep (gregal:connection), com fins ara amb GREGAL_TOKEN.
const fs = require('node:fs');
const path = require('node:path');

const FILE = 'connection.json';
const MAX_SERVERS = 8;

// Xarxes on un servidor de casa pot anar en http (com a Android): loopback,
// les privades, les de Tailscale/CGNAT i els noms .local / .lan / .home.
function privateHost(host) {
    const h = String(host || '').toLowerCase().replace(/^\[|\]$/g, '');
    if (h === 'localhost' || h === '::1' || /\.(local|lan|home|internal)$/.test(h)) return true;
    const m = /^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$/.exec(h);
    if (!m) return false;
    const [a, b] = [Number(m[1]), Number(m[2])];
    return a === 127 || a === 10 || (a === 192 && b === 168) || (a === 172 && b >= 16 && b <= 31) || (a === 100 && b >= 64 && b <= 127) || (a === 169 && b === 254);
}

// normalizeServer accepta el que escriu una persona: «gregal.casa.cat»,
// «192.168.1.20», «192.168.1.20:8097» o una URL sencera. Sense esquema:
// https per a un nom públic; http i el port 8097 per a una adreça de casa.
// Torna { url, insecure } o { error } (un codi que la finestra tradueix).
function normalizeServer(input) {
    let raw = String(input || '').trim();
    if (!raw) return { error: 'empty' };
    if (raw.length > 300 || /\s/.test(raw)) return { error: 'invalid' };
    if (!/^[a-z][a-z0-9+.-]*:\/\//i.test(raw)) {
        const host = raw.replace(/[/:].*$/, '');
        raw = (privateHost(host) ? 'http://' : 'https://') + raw;
    }
    let u;
    try { u = new URL(raw); } catch { return { error: 'invalid' }; }
    if (u.protocol !== 'http:' && u.protocol !== 'https:') return { error: 'invalid' };
    if (u.username || u.password) return { error: 'credentials' };
    if (u.search || u.hash) return { error: 'invalid' };
    if (u.protocol === 'http:' && !privateHost(u.hostname)) return { error: 'https' };
    if (u.protocol === 'http:' && !u.port && !/^[a-z][a-z0-9+.-]*:\/\//i.test(String(input).trim())) u.port = '8097';
    const url = (u.origin + u.pathname).replace(/\/+$/, '');
    return { url, insecure: u.protocol === 'http:' && !['localhost', '127.0.0.1', '::1', '[::1]'].includes(u.hostname) };
}

// parseAccount llegeix un identificador de compte, «carla@gregal.example.org»:
// l'usuari és el que va abans de l'última @ i el servidor, el que va després
// (tal com l'ha escrit la persona: el normalitza normalizeServer, amb la
// mateixa regla de sempre). Torna { user, server } o null si no és un compte.
// Una URL amb usuari («https://carla@host») no és un compte: normalizeServer
// la rebutja.
const ACCOUNT_USER = /^[a-zA-Z][a-zA-Z0-9_.-]{0,63}$/;
function parseAccount(input) {
    const raw = String(input || '').trim();
    if (!raw || /\s/.test(raw) || /^[a-z][a-z0-9+.-]*:\/\//i.test(raw)) return null;
    const at = raw.lastIndexOf('@');
    if (at <= 0 || at === raw.length - 1) return null;
    const user = raw.slice(0, at), server = raw.slice(at + 1);
    if (!ACCOUNT_USER.test(user)) return null;
    return { user, server };
}

// resolveServer accepta una adreça o un compte i torna { url, insecure } (amb
// user si era un compte) o { error }, com normalizeServer.
function resolveServer(input) {
    const account = parseAccount(input);
    const n = normalizeServer(account ? account.server : input);
    if (n.error || !account) return n;
    return { ...n, user: account.user };
}

// parseInvite llegeix l'enllaç d'una invitació: el que es comparteix i porta
// el QR («https://gregal.example.org/invite#<codi>») o el que obre l'app
// («gregal://invite?server=…&code=…»). Torna { server, code } (el servidor
// ja normalitzat) o null.
const INVITE_CODE = /^[0-9a-f]{32}$/i;
function parseInvite(input) {
    const raw = String(input || '').trim();
    if (!raw || raw.length > 600 || /\s/.test(raw)) return null;
    let u;
    try { u = new URL(raw); } catch { return null; }
    let server = '', code = '';
    if (u.protocol === 'gregal:') {
        if (u.host !== 'invite') return null;
        server = u.searchParams.get('server') || '';
        code = u.searchParams.get('code') || '';
    } else if (u.protocol === 'https:' || u.protocol === 'http:') {
        if (u.pathname.replace(/\/+$/, '') !== '/invite' || u.username || u.password) return null;
        server = u.origin;
        code = u.hash.replace(/^#/, '').replace(/^code=/, '');
    } else return null;
    const n = normalizeServer(server);
    if (n.error || !INVITE_CODE.test(code)) return null;
    return { server: n.url, code: code.toLowerCase() };
}

// El nom que es veu a la llista: el host sense el port per defecte.
function serverLabel(url) {
    try {
        const u = new URL(url);
        return u.host + (u.pathname !== '/' ? u.pathname : '');
    } catch { return String(url || ''); }
}

function createConnectionStore({ dir, safeStorage }) {
    const file = path.join(dir, FILE);
    let state = { mode: 'local', current: '', servers: [] };
    try {
        const saved = JSON.parse(fs.readFileSync(file, 'utf8'));
        if (saved && typeof saved === 'object') {
            state.mode = saved.mode === 'server' ? 'server' : 'local';
            state.current = typeof saved.current === 'string' ? saved.current : '';
            state.servers = Array.isArray(saved.servers) ? saved.servers.filter(s => s && typeof s.url === 'string' && normalizeServer(s.url).url === s.url).slice(0, MAX_SERVERS) : [];
        }
    } catch { /* primer cop, o un fitxer espatllat: Aquest ordinador */ }
    const find = url => state.servers.find(s => s.url === url);
    if (state.mode === 'server' && !find(state.current)?.token) state.mode = 'local';

    function save() {
        const tmp = file + '.tmp';
        fs.mkdirSync(dir, { recursive: true });
        fs.writeFileSync(tmp, JSON.stringify(state, null, 2), { mode: 0o600 });
        fs.renameSync(tmp, file);
    }
    const canEncrypt = () => { try { return !!safeStorage?.isEncryptionAvailable(); } catch { return false; } };
    function token(url) {
        const s = find(url);
        if (!s?.token) return '';
        try { return safeStorage.decryptString(Buffer.from(s.token, 'base64')); } catch { return ''; }
    }
    // El que pot veure la finestra de connexió: mai el token.
    function view() {
        return {
            mode: state.mode,
            current: state.mode === 'server' ? state.current : '',
            secure: canEncrypt(),
            servers: state.servers.map(s => ({ url: s.url, label: serverLabel(s.url), user: s.user || '', admin: !!s.admin, signedIn: !!s.token, lastUsed: s.lastUsed || 0 })),
        };
    }
    return {
        view,
        token,
        active() {
            if (state.mode !== 'server') return null;
            const t = token(state.current);
            return t ? { url: state.current, token: t, user: find(state.current)?.user || '' } : null;
        },
        // remember desa un servidor amb sessió iniciada (i en fa el primer).
        remember(url, { token: t, user = '', admin = false }) {
            if (!canEncrypt()) throw new Error('no-secure-storage');
            const enc = safeStorage.encryptString(String(t)).toString('base64');
            state.servers = [{ url, user: String(user).slice(0, 80), admin: !!admin, token: enc, lastUsed: Date.now() },
                ...state.servers.filter(s => s.url !== url)].slice(0, MAX_SERVERS);
            save();
        },
        useServer(url) {
            const s = find(url);
            if (!s?.token) return false;
            s.lastUsed = Date.now();
            state.mode = 'server';
            state.current = url;
            save();
            return true;
        },
        useLocal() {
            state.mode = 'local';
            save();
        },
        // forget treu el servidor i el seu token; si era l'actual, torna a local.
        forget(url) {
            state.servers = state.servers.filter(s => s.url !== url);
            if (state.current === url) { state.current = ''; state.mode = 'local'; }
            save();
        },
        signOut(url) {
            const s = find(url);
            if (!s) return;
            delete s.token;
            if (state.current === url) state.mode = 'local';
            save();
        },
    };
}

module.exports = { createConnectionStore, normalizeServer, serverLabel, privateHost, parseAccount, resolveServer, parseInvite };
