// El perfil del compte (profile-sync.js) s'aplica just després d'entrar amb
// usuari i contrasenya, no al proper inici: la pàgina avisa amb gregal:login.
const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');

test('after signing in, the account profile is pulled and applied (newest wins)', async () => {
  const data = new Map([['gregal_tema', 'light'], ['gregal_profile_meta', JSON.stringify({ gregal_tema: 1000 })]]);
  class Storage {
    getItem(k) { return data.has(k) ? data.get(k) : null; }
    setItem(k, v) { data.set(k, String(v)); }
    removeItem(k) { data.delete(k); }
  }
  globalThis.Storage = Storage;
  globalThis.localStorage = new Storage();
  globalThis.sessionStorage = { getItem: () => null, setItem() {} };
  const listeners = {};
  globalThis.document = {
    readyState: 'loading', hidden: false,
    addEventListener(type, fn) { (listeners[type] ||= []).push(fn); },
  };
  globalThis.addEventListener = () => {};
  let reloads = 0;
  globalThis.location = { reload() { reloads++; } };
  const calls = [];
  globalThis.window = {
    // Abans d'entrar no hi ha api; després, la de la sessió nova.
    api: undefined,
  };
  const {sync} = await import(pathToFileURL(path.join(__dirname, 'profile-sync.js')).href);
  assert.ok(listeners['gregal:login'], 'profile-sync listens for gregal:login');

  window.api = async (url, opts = {}) => {
    calls.push([url, opts.method || 'GET']);
    return { ok: true, json: async () => ({ keys: ['gregal_tema', 'gregal_idioma'], prefs: { gregal_tema: { v: 'dark', t: 5000 }, gregal_idioma: { v: 'en', t: 4000 } }, updatedAt: 5000 }) };
  };
  listeners['gregal:login'].forEach(fn => fn());
  await new Promise(r => setTimeout(r, 450));
  assert.deepEqual(calls[0], ['/api/profile', 'GET']);
  assert.equal(localStorage.getItem('gregal_tema'), 'dark', 'the account has the newer theme');
  assert.equal(localStorage.getItem('gregal_idioma'), 'en');
  assert.equal(reloads, 1, 'the page reloads once to paint the new theme');
  const events=[];
  document.dispatchEvent=e=>events.push(e);
  let t=6000;
  window.api=async()=>({ok:true,json:async()=>({keys:['gregal_tema'],prefs:{gregal_tema:{v:'light',t}}})});
  document.querySelector=()=>({open:true});
  await sync();
  assert.equal(reloads,1,'never reload a setup dialog');
  assert.equal(localStorage.getItem('gregal_tema'),'light');
  assert.deepEqual(events[0].detail,['gregal_tema']);
  document.querySelector=()=>null;
  listeners.input.forEach(fn=>fn({isTrusted:true}));
  t++;
  window.api=async()=>({ok:true,json:async()=>({keys:['gregal_tema'],prefs:{gregal_tema:{v:'dark',t}}})});
  await sync();
  assert.equal(reloads,1,'never reload once the visitor is typing');
  assert.equal(events.at(-1).type,'gregal:profile-sync');
});
