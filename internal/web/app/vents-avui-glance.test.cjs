'use strict';
// «Avui» d'una ullada a la web (vents-avui-glance.js): el temps, el calendari i
// el que segueixes a dalt de tot, a partir del `glance` de /api/winds/avui, i
// el control «Segueix…» que desa el lloc i els seguiments a /api/winds/avui/settings.
const { test } = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');

// DOM mínim: prou per construir nodes, llegir-ne el text i prémer botons.
function fakeDocument() {
  const node = tag => ({
    tagName: tag.toUpperCase(), className: '', textContent: '', innerHTML: '', children: [], dataset: {}, attrs: {}, hidden: false, value: '',
    style: { setProperty(k, v) { this[k] = v; } },
    append(...c) { this.children.push(...c); },
    replaceChildren(...c) { this.children = c; },
    setAttribute(k, v) { this.attrs[k] = String(v); },
    getAttribute(k) { return this.attrs[k]; },
    addEventListener(k, f) { (this.on ||= {})[k] = f; },
    focus() { this.focused = true; },
  });
  return { createElement: node };
}
const textOf = n => [n.textContent || '', ...(n.children || []).map(textOf)].join(' ');
const all = (n, pred) => [...(pred(n) ? [n] : []), ...(n.children || []).flatMap(c => all(c, pred))];
const byClass = (n, cls) => all(n, x => (' ' + x.className + ' ').includes(' ' + cls + ' '));
const buttons = (n, label) => all(n, x => x.tagName === 'BUTTON' && (x.textContent === label || x.attrs['aria-label'] === label));

global.window = {};
let reduced = true;
global.ResizeObserver = class { observe() {} };
global.matchMedia = () => ({ matches: reduced });

async function withLang(lang, fn) {
  const prevStorage = global.localStorage, prevDoc = global.document;
  global.localStorage = { getItem: () => lang, setItem() {} };
  global.document = fakeDocument();
  try { return await fn(await import('./vents-avui-glance.js')); }
  finally { global.localStorage = prevStorage; global.document = prevDoc; }
}

function fakeApi() {
  const calls = [];
  window.gregal = { api: async (p, o) => { calls.push({ path: p, body: o?.body ? JSON.parse(o.body) : null }); return { ok: true, json: async () => ({}) }; } };
  return calls;
}

// Dimarts 24 de novembre de 2026, 12:00 (hora local).
const now = new Date(2026, 10, 24, 12, 0);
const local = (d, h, m) => new Date(2026, 10, d, h, m).toISOString();
const glance = {
  weather: { place: 'Girona', now_c: 13.6, min_c: 6.2, max_c: 15.4, rain_mm: 3.2, rain_hours: ['15', '16', '17', '21'], code: 61, sunrise: '2026-11-24T07:52', sunset: '2026-11-24T17:24' },
  events: [
    { start: local(24, 9, 0), end: local(24, 10, 0), title: 'Ja ha passat', calendar: 'Feina' },
    { start: local(24, 16, 30), end: local(24, 17, 0), title: 'Dentista', calendar: 'Personal' },
    { start: local(25, 10, 0), title: 'Reunió de l’escola', calendar: 'Família' },
  ],
  follows: [
    { id: 'f1', kind: 'team', name: 'Barça', title: 'Barça – Madrid', when: local(28, 21, 0), detail: 'LaLiga, jornada 14', url: 'https://example.org/partit', updated: local(24, 7, 0) },
    { id: 'f2', kind: 'other', name: 'Llançament del telescopi' },
  ],
};
const settings = { quiet_from: '22:00', quiet_to: '08:00', level: 'normal', place: 'Girona', follows: [{ id: 'f1', kind: 'team', name: 'Barça' }, { id: 'f2', kind: 'other', name: 'Llançament del telescopi', wind: 'xaloc' }] };







test('«Segueix…» afegeix un equip o una altra cosa i desa el lloc', async () => {
  await withLang('ca', async m => {
    const calls = fakeApi();
    let changed = 0;
    const box = document.createElement('div');
    m.renderGlance(box, { glance, settings, now, onChange: () => changed++ });
    const form = byClass(box, 'vw-glance-form')[0];
    assert.equal(form.hidden, true);
    buttons(box, 'Segueix…')[0].onclick();
    assert.equal(form.hidden, false);
    const name = byClass(form, 'vw-glance-name')[0];
    name.value = '  Girona FC ';
    await byClass(form, 'vw-glance-add')[0].onsubmit({ preventDefault() {} });
    assert.equal(calls[0].path, '/api/winds/avui/settings');
    assert.deepEqual(calls[0].body, { follow: { kind: 'team', name: 'Girona FC' } });
    // «Una altra cosa».
    buttons(form, 'Una altra cosa')[0].onclick();
    name.value = 'Eclipsi';
    await byClass(form, 'vw-glance-add')[0].onsubmit({ preventDefault() {} });
    assert.deepEqual(calls[1].body, { follow: { kind: 'other', name: 'Eclipsi' } });
    // Un nom buit no envia res.
    name.value = '   ';
    await byClass(form, 'vw-glance-add')[0].onsubmit({ preventDefault() {} });
    assert.equal(calls.length, 2);
    const place = byClass(form, 'vw-glance-place-in')[0];
    assert.equal(place.value, 'Girona');
    place.value = 'Sóller';
    await byClass(form, 'vw-glance-placeform')[0].onsubmit({ preventDefault() {} });
    assert.deepEqual(calls[2].body, { place: 'Sóller' });
    assert.equal(changed, 3);
  });
});

test('cada seguiment es pot treure', async () => {
  await withLang('ca', async m => {
    const calls = fakeApi();
    const box = document.createElement('div');
    m.renderGlance(box, { glance, settings, now, onChange() {} });
    await buttons(box, 'Deixa de seguir Barça')[0].onclick();
    assert.deepEqual(calls[0].body, { unfollow: 'f1' });
  });
  await withLang('en', m => {
    const box = document.createElement('div');
    m.renderGlance(box, { glance, settings, now });
    assert.equal(buttons(box, 'Stop following Barça').length, 1);
  });
});

test('sense lloc ni seguiments, les targetes conviden a afegir-los', async () => {
  await withLang('ca', m => {
    const box = document.createElement('div');
    m.renderGlance(box, { glance: { events: [], follows: [] }, settings: { follows: [] }, now });
    assert.equal(byClass(box, 'vw-glance-wx').length, 0);
    assert.equal(byClass(box, 'vw-glance-cal').length, 0);
    const invites = byClass(box, 'vw-glance-invite');
    assert.equal(invites.length, 2);
    assert.match(textOf(invites[0]), /on ets/);
    assert.match(textOf(invites[1]), /equip/);
    const form = byClass(box, 'vw-glance-form')[0];
    buttons(invites[0], 'Digues on ets')[0].onclick();
    assert.equal(form.hidden, false);
    assert.equal(byClass(form, 'vw-glance-place-in')[0].focused, true);
  });
  await withLang('en', m => {
    const box = document.createElement('div');
    m.renderGlance(box, { glance: { events: [], follows: [] }, settings: {}, now });
    assert.match(textOf(box), /Follow a team/);
    assert.match(textOf(box), /Tell me where you are/);
  });
});




test('els comptes enrere corren sols, però no amb moviment reduït', async () => {
  await withLang('ca', m => {
    const started = [];
    const prev = global.setInterval;
    global.setInterval = (fn, ms) => { started.push({ fn, ms }); return 1; };
    try {
      reduced = true;
      m.renderGlance(document.createElement('div'), { glance, settings, now });
      assert.equal(started.length, 0);
      reduced = false;
      const box = document.createElement('div');
      box.isConnected = true;
      m.renderGlance(box, { glance: { ...glance, follows: [{ ...glance.follows[0], when: local(24, 14, 0) }] }, settings, now });
      assert.equal(started.length, 1);
      const pill = byClass(box, 'vw-glance-count')[0];
      assert.equal(pill.textContent, 'd’aquí a 2 h');
      m.tickCountdowns(box, new Date(2026, 10, 24, 13, 40));
      assert.equal(pill.textContent, 'd’aquí a 20 min');
    } finally { global.setInterval = prev; reduced = true; }
  });
});




test('si desar falla, el missatge del servidor surt a la ullada', async () => {
  await withLang('ca', async m => {
    window.gregal = { api: async () => ({ ok: false, status: 400, text: async () => 'digues què vols seguir\n' }) };
    let changed = 0;
    const box = document.createElement('div');
    m.renderGlance(box, { glance, settings, now, onChange: () => changed++ });
    const form = byClass(box, 'vw-glance-form')[0];
    byClass(form, 'vw-glance-name')[0].value = '?!';
    await byClass(form, 'vw-glance-add')[0].onsubmit({ preventDefault() {} });
    assert.match(byClass(box, 'vw-glance-status')[0].textContent, /digues què vols seguir/);
    assert.equal(changed, 0);
  });
});


test('«Torna-hi» d’una vigilància pausada la reprèn, la targeta marxa i ho diu', async () => {
  await withLang('ca', async m => {
    const calls = fakeApi();
    const status = document.createElement('p');
    let left = 0;
    const b = m.resumeButton({ id: 'p1', source: 'pausa' }, status, () => left++);
    assert.equal(b.textContent, 'Torna-hi');
    await b.onclick();
    assert.deepEqual(calls, [{ path: '/api/winds/avui', body: { id: 'p1', action: 'resume' } }]);
    assert.equal(left, 1);
    assert.equal(status.textContent, 'Hi torno a mirar.');
  });
  await withLang('en', async m => {
    window.gregal = { api: async () => ({ ok: false, status: 400, text: async () => 'not a paused watch\n' }) };
    const status = document.createElement('p');
    let left = 0;
    const b = m.resumeButton({ id: 'p1', source: 'pausa' }, status, () => left++);
    assert.equal(b.textContent, 'Resume');
    await b.onclick();
    assert.equal(left, 0);
    assert.match(status.textContent, /Could not resume: not a paused watch/);
    assert.equal(b.disabled, false);
  });
});

// 134: el resum del dia, a dalt d'Avui (la mateixa regla que l'Android, task 135):
// una targeta per vent que ha fet (feina acabada: `feina:*` o `job`) o proposa
// (la seva primera altra targeta oberta) alguna cosa; els vents sense res no hi surten.
const winds = [
  { id: 'garbi', name: 'Garbí', color: '#3FA7D6' },
  { id: 'oratge', name: 'Oratge', color: '#F2A900', specialty: 'weather' },
  { id: 'xaloc', name: 'Xaloc', color: '#E0533F' },
];
const card = (id, wind, source, title, extra = {}) => ({ id, wind, wind_name: wind, source, state: 'open', title, ...extra });
const noFace = () => document.createElement('span');

test('el resum té una targeta per vent que ha fet o proposa alguna cosa, i salta el que no', async () => {
  const data = {
    now: [card('c1', 'garbi', 'responsabilitat', 'Preu del tren', { why: 'Ha baixat un 20 %', actions: [{ label: 'Compra’l', prompt: 'Compra el bitllet' }] })],
    fyi: [], ahead: [],
    // Xaloc només té una targeta tancada que no és feina: avui no ha fet ni proposa res.
    done: [card('d1', 'garbi', 'feina:42', 'Informe enviat', { state: 'done', actions: [{ label: 'Obre', prompt: 'Obre l’informe' }] }), card('d2', 'xaloc', 'heartbeat', 'Bon dia', { state: 'done' })],
  };
  await withLang('ca', m => {
    const bs = m.briefs(data, winds);
    assert.deepEqual(bs.map(b => b.wind.id), ['garbi']);
    assert.equal(bs[0].did.id, 'd1');
    assert.equal(bs[0].proposes.id, 'c1');
    assert.deepEqual(bs[0].act, [data.now[0], data.now[0].actions[0]], 'el botó és el de la proposta');

    const box = document.createElement('div');
    const ran = [];
    m.renderBrief(box, { data, winds, face: noFace, onRun: (c, a) => ran.push([c.id, a.label]) });
    const cards = byClass(box, 'vw-brief-card');
    assert.equal(cards.length, 1);
    assert.equal(cards[0].dataset.wind, 'garbi');
    const text = textOf(cards[0]);
    assert.match(text, /Garbí/);
    assert.match(text, /Ha fet .*Informe enviat/);
    assert.match(text, /Proposa .*Preu del tren/);
    assert.match(text, /Ha baixat un 20 %/);
    assert.doesNotMatch(textOf(box), /Xaloc|Bon dia/);
    // Es llisca amb el paginador de la comparació (md.js): la mateixa pista i els mateixos punts.
    assert.equal(byClass(box, 'gx-carousel').length, 1);
    assert.equal(byClass(box, 'gx-track').length, 1);
    assert.equal(byClass(box, 'gx-dots').length, 0, 'una sola targeta no porta punts');
    all(cards[0], n => n.tagName === 'BUTTON' && textOf(n).includes('Compra’l'))[0].onclick();
    assert.deepEqual(ran, [['c1', 'Compra’l']]);
  });
  await withLang('en', m => {
    const box = document.createElement('div');
    m.renderBrief(box, { data, winds, face: noFace, onRun() {} });
    assert.match(textOf(box), /Your winds today/);
    assert.match(textOf(box), /Done .*Informe enviat/);
    assert.match(textOf(box), /Suggests .*Preu del tren/);
  });
});


