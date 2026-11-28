const test = require('node:test');
const assert = require('node:assert/strict');
const r = require('./style-rules.cjs');

const has = (list, re) => list.some(p => re.test(p));

test('una resposta curta, càlida i en català passa', () => {
  const t = "Bon dia! Avui tens el calendari lliure, així que és un bon dia per avançar amb la web. Vols que en preparem l'esquelet?";
  assert.deepEqual(r.checkReply(t, { speaker: 'Marinada', others: ['Ponent'], lang: 'ca', kind: 'casual' }), []);
});

test('parlar per un altre vent dins la pròpia veu', () => {
  const t = 'Jo faria una truita.\nPonent: I jo una amanida!';
  assert.ok(has(r.checkReply(t, { speaker: 'Marinada', others: ['Ponent'] }), /com si fos Ponent/));
});

test('format de document en una xerrada', () => {
  const t = '## Opcions\n- Truita\n- Amanida\n- Sopa';
  const p = r.checkReply(t, { kind: 'casual' });
  assert.ok(has(p, /títols/));
  assert.ok(has(p, /punts de llista/));
  // En una explicació sí que pot haver-hi estructura.
  assert.deepEqual(r.checkReply(t, { kind: 'explain' }).filter(x => /títols|llista/.test(x)), []);
});

test('idioma equivocat', () => {
  const t = 'Today the calendar is free, so it is a good day to work on the site and you can also rest.';
  assert.ok(has(r.checkReply(t, { lang: 'ca' }), /idioma en/));
  const es = 'Hoy tienes el calendario libre, así que puedes avanzar con la web y también descansar un poco.';
  assert.equal(r.guessLang(es), 'es');
  assert.equal(r.guessLang("Avui tens el calendari lliure, així que pots avançar amb la web i també descansar."), 'ca');
});

test('torn de grup: veus que repeteixen el mateix consell', () => {
  const v = [
    { speaker: 'Marinada', text: 'Per sopar ràpid, fes una truita de patates amb ceba i una amanida verda.' },
    { speaker: 'Ponent', text: 'Una truita de patates amb ceba i una amanida verda és el sopar ràpid ideal.' },
  ];
  assert.ok(has(r.checkGroupTurn(v, { members: ['Marinada', 'Ponent'] }), /gairebé el mateix/));
});

test('torn de grup bo: veus que es responen sense repetir-se', () => {
  const v = [
    { speaker: 'Marinada', text: 'Jo faria una truita de patates, que en vint minuts està llesta.' },
    { speaker: 'Ponent', text: 'Bona idea, Marinada; jo hi afegiria pa amb tomàquet i deixaria les postres per demà.' },
  ];
  assert.deepEqual(r.checkGroupTurn(v, { members: ['Marinada', 'Ponent'], lang: 'ca' }), []);
});

test('informe de colla', () => {
  assert.ok(has(r.checkCrewReport('{"status":"done","files":["a"]}'), /JSON/));
  assert.ok(has(r.checkCrewReport('He fet la web. Tot funciona i els tests passen.'), /proves/));
  assert.deepEqual(r.checkCrewReport('He fet la web del comptador a `index.html`. Hem provat `node test.js`: 3 tests passen.', { lang: 'ca' }), []);
});

test('bloc choices en una sola línia', () => {
  assert.ok(has(r.checkReply('Fet.\n\n```choices Força al gimnàs Córrer fluix ```'), /una sola línia/));
});

