// Targeta de resultat de Gregal (```gregal-result```) al markdown de la web.
const test = require('node:test');
const assert = require('node:assert');
global.window = global;
require('./md.js');
const md = global.gregalMD;
const card = (o) => md.render('Els millors:\n```gregal-result\n' + JSON.stringify(o) + '\n```');


test('no deixa passar enllaços que no són http(s) ni HTML', () => {
  const h = card({ title: '<b>x</b>', rows: [{ text: '<img src=x onerror=1>', url: 'javascript:alert(1)' }], sources: [{ name: 'x', url: 'data:text/html,1' }] });
  assert.ok(!h.includes('javascript:'));
  assert.ok(!h.includes('data:text'));
  assert.ok(!h.includes('<img'));
  assert.ok(!h.includes('<b>x'));
});

test('un bloc mal fet surt com un avís, no com a codi', () => {
  for (const src of ['```gregal-result\n{trencat\n```', '```gregal-result\n{"title":"sense files","rows":[]}\n```']) {
    const h = md.render(src);
    assert.ok(h.includes('gc-fallback') && !h.includes('codeblock'), h);
  }
});

test('cada web surt una sola vegada a les fonts', () => {
  const h = card({ title: 'Auriculars', rows: [{ lead: 'QCY H3', text: 'ANC', value: '25 €' }],
    sources: [{ name: 'idealo · QCY H3', url: 'https://www.idealo.es/a' }, { name: 'idealo · Sony', url: 'https://www.idealo.es/b' }, { name: 'Amazon', url: 'https://www.amazon.es/x' }] });
  // Cada web és un punt amb el nom al títol (com a la maqueta), i el peu en diu el nombre.
  assert.strictEqual((h.match(/title="idealo"/g) || []).length, 1);
  assert.ok(h.includes('title="amazon"'));
  assert.ok(h.includes('>2 sources<'));
  assert.ok(h.includes('class="gr-lead"'));
});

