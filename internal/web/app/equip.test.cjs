const { test } = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');

// equip.js és un mòdul: es carrega amb un DOM mínim i s'hi proven les
// peces pures.
let mod;
async function load() {
  if (mod) return mod;
  global.window = { gregalT: k => k };
  global.document = { querySelectorAll: () => [], getElementById: () => null, addEventListener: () => {}, documentElement: { lang: 'ca' } };
  global.localStorage = { getItem: () => null, setItem: () => {} };
  mod = await import(pathToFileURL(path.join(__dirname, 'equip.js')).href);
  return mod;
}

test('only web links become anchors', async () => {
  const { safeHref } = await load();
  assert.equal(safeHref('https://github.com/o/r/pull/7'), 'https://github.com/o/r/pull/7');
  assert.equal(safeHref('javascript:alert(1)'), '');
  assert.equal(safeHref('main.go:2'), '');
  assert.equal(safeHref('equip:x/docs'), '');
});

test('a decision needs a reason, a question does not', async () => {
  const { needsReason } = await load();
  assert.equal(needsReason({ kind: 'decision' }), true);
  assert.equal(needsReason({ kind: 'question' }), false);
});

test('formatting helpers', async () => {
  const { money, sharePct, firstLine } = await load();
  assert.equal(money(0.5), '$0.50');
  assert.equal(money(undefined), '$0.00');
  assert.equal(sharePct(0.333), '33%');
  assert.equal(firstLine('Resolve issue #4\n\nlong body'), 'Resolve issue #4');
});
