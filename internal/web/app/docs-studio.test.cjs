// Gregal Docs a pantalla completa (docs-studio.js): les peces pures i la
// creació des d'una plantilla amb una API falsa.
const test = require('node:test');
const assert = require('node:assert/strict');
const { titleFrom, create, TEMPLATES, suggestedKind } = require('./docs-studio.js');

test('a title comes from the first sentence of the request, without «make me a…»', () => {
  assert.equal(titleFrom("Fes-me una proposta per renovar la web d'una botiga. Amb pressupost.", 'x'), "Proposta per renovar la web d'una botiga");
  assert.equal(titleFrom('write a launch plan for Q3', 'x'), 'Launch plan for Q3');
  assert.equal(titleFrom('   ', 'Sense títol'), 'Sense títol');
  const long = titleFrom('Informe ' + 'molt '.repeat(30), 'x');
  assert.ok(long.length <= 61 && long.endsWith('…'), long);
});

test('every template has both languages and content of its kind', () => {
  for (const t of TEMPLATES) {
    assert.ok(t.ca[0] && t.en[0] && t.ca[1] && t.en[1], t.key);
    for (const lang of ['ca', 'en']) {
      if (t.kind === 'doc') assert.match(t.md(lang), /^# /, t.key);
      if (t.kind === 'deck') {
        const slides = t.slides(lang);
        assert.equal(slides[0].layout, 'title', t.key);
        for (const s of slides) assert.ok(['title', 'section', 'content', 'two_columns', 'comparison', 'big_number', 'closing'].includes(s.layout), s.layout);
      }
      if (t.kind === 'sheet') assert.match(t.cells(lang).B8, /^=SUM\(/, t.key);
    }
  }
});

test('a deck template is created in my documents, slide after slide', async () => {
  const sent = [];
  let n = 0;
  const api = async (url, opts) => {
    const body = JSON.parse(opts.body);
    sent.push([opts.method, url, body]);
    if (url === '/api/docs?scope=mine') return { ok: true, json: async () => ({ id: 'd1', blocks: [] }) };
    n++;
    return { ok: true, json: async () => ({ blocks: [{ id: 's' + n }] }) };
  };
  const id = await create(api, { kind: 'deck', title: 'Pitch', template: 'pitch', lang: 'en' });
  assert.equal(id, 'd1');
  assert.deepEqual(sent[0], ['POST', '/api/docs?scope=mine', { title: 'Pitch', kind: 'deck' }]);
  const slides = sent.slice(1);
  assert.equal(slides.length, TEMPLATES.find(t => t.key === 'pitch').slides('en').length);
  assert.equal(slides[0][2].after, '');
  assert.equal(slides[1][2].after, 's1', 'each slide goes after the one before');
  for (const s of slides) assert.equal(s[1], '/api/docs/d1/blocks?scope=mine');
});

test('a sheet template fills the first sheet with one PUT', async () => {
  const sent = [];
  const api = async (url, opts) => {
    sent.push([opts.method, url, JSON.parse(opts.body)]);
    if (url === '/api/docs?scope=mine') return { ok: true, json: async () => ({ id: 'f1', blocks: [{ id: 'sh1', version: 1 }] }) };
    return { ok: true, json: async () => ({}) };
  };
  await create(api, { kind: 'sheet', title: 'Budget', template: 'budget', lang: 'ca' });
  assert.equal(sent.length, 2);
  assert.equal(sent[1][0], 'PUT');
  assert.equal(sent[1][1], '/api/docs/f1/blocks/sh1?scope=mine');
  assert.equal(sent[1][2].base_version, 1);
  assert.equal(sent[1][2].cells.A1, 'Concepte');
});

test('a failed create says why', async () => {
  const api = async () => ({ ok: false, statusText: 'Bad Request', json: async () => ({ error: 'title required' }) });
  await assert.rejects(create(api, { kind: 'doc', title: '' }), /title required/);
});

test('the first named output guides the studio format', () => {
  assert.equal(suggestedKind('Presentació de vendes a partir del full de càlcul'), 'deck');
  assert.equal(suggestedKind('Full de càlcul de tres mesos'), 'sheet');
  assert.equal(suggestedKind('Make a 5-slide PowerPoint'), 'deck');
  assert.equal(suggestedKind('Prepare an Excel budget'), 'sheet');
  assert.equal(suggestedKind('Una carta comercial'), 'doc');
});
