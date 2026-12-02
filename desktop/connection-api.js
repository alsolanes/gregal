'use strict';
// Parlar amb un servidor Gregal des del procés principal: si respon, entrar
// amb usuari i contrasenya, amb un codi d'invitació o amb la clau del
// servidor. La contrasenya només passa per aquí cap al servidor i el token
// torna a connection.js, que el xifra; la finestra de connexió no el veu mai.
// Els errors són codis curts que connect.html tradueix.

const TIMEOUT_MS = 8000;

async function call(fetchImpl, url, path, { method = 'GET', token = '', body } = {}) {
    const ctrl = new AbortController();
    const timer = setTimeout(() => ctrl.abort(), TIMEOUT_MS);
    try {
        const headers = { Accept: 'application/json' };
        if (token) headers.Authorization = 'Bearer ' + token;
        if (body) headers['Content-Type'] = 'application/json';
        const res = await fetchImpl(url + path, { method, headers, body: body ? JSON.stringify(body) : undefined, signal: ctrl.signal, redirect: 'error' });
        let data = null;
        try { data = await res.json(); } catch { /* no és JSON */ }
        return { status: res.status, data };
    } catch (error) {
        return { status: 0, error: error && error.name === 'AbortError' ? 'timeout' : 'unreachable' };
    } finally {
        clearTimeout(timer);
    }
}

const isGregal = r => r.status === 200 && r.data && r.data.status === 'ok' && r.data.protocol === 'gregal.v1';

// probe: «respon?» abans d'entrar. ok: un Gregal obert (sense comptes);
// locked: hi ha alguna cosa que demana entrar (un Gregal amb comptes, segur
// que sí si diu 401); down: no respon.
async function probe(fetchImpl, url) {
    const r = await call(fetchImpl, url, '/api/health');
    if (isGregal(r)) return { state: 'open' };
    if (r.status === 401) return { state: 'locked' };
    if (r.status) return { state: 'other' };
    return { state: 'down', error: r.error };
}

// verify comprova que un token obre aquest servidor i que és un Gregal.
async function verify(fetchImpl, url, token) {
    const r = await call(fetchImpl, url, '/api/health', { token });
    if (isGregal(r)) return { ok: true };
    if (r.status === 401) return { ok: false, error: 'bad-key' };
    if (!r.status) return { ok: false, error: r.error };
    return { ok: false, error: 'not-gregal' };
}

async function login(fetchImpl, url, user, password) {
    const r = await call(fetchImpl, url, '/api/login', { method: 'POST', body: { user, password } });
    if (r.status === 200 && r.data && typeof r.data.token === 'string' && r.data.token) {
        const v = await verify(fetchImpl, url, r.data.token);
        if (!v.ok) return v;
        return { ok: true, token: r.data.token, user: String(r.data.user || user), admin: !!r.data.admin };
    }
    if (r.status === 401 || r.status === 403) return { ok: false, error: 'bad-login' };
    if (r.status === 429) return { ok: false, error: 'too-many' };
    if (r.status === 400) return { ok: false, error: 'no-accounts' };
    if (!r.status) return { ok: false, error: r.error };
    return { ok: false, error: 'server' };
}

async function register(fetchImpl, url, code, name, password) {
    const r = await call(fetchImpl, url, '/api/register', { method: 'POST', body: { code, name, password } });
    if (r.status >= 200 && r.status < 300) return login(fetchImpl, url, name, password);
    if (r.status === 400 || r.status === 401) return { ok: false, error: 'bad-invite' };
    if (r.status === 503) return { ok: false, error: 'no-accounts' };
    if (r.status === 409) return { ok: false, error: 'name-taken' };
    if (r.status === 429) return { ok: false, error: 'too-many' };
    if (!r.status) return { ok: false, error: r.error };
    return { ok: false, error: 'server' };
}

async function withKey(fetchImpl, url, key) {
    const v = await verify(fetchImpl, url, key);
    return v.ok ? { ok: true, token: key, user: '', admin: true } : v;
}

module.exports = { probe, verify, login, register, withKey };
