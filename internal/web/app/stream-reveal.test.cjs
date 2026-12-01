// Text en directe a ritme (stream-reveal.js): avança suau, atrapa el que ha
// arribat i no hi va mai per davant.
const test = require('node:test');
const assert = require('node:assert/strict');
const reveal = require('./stream-reveal.js');

const run = (st, text, from = 0) => { const seen = []; let t = from; do { t += 33; seen.push(reveal(st, text, t)); } while (st.more && seen.length < 200); return seen; };

test('a batch of text that arrives at once is shown a little at a time, never ahead of what arrived', () => {
  const text = 'Hola, això és una resposta que arriba de cop en una sola tanda de tokens del model.';
  const seen = run({}, text);
  assert.ok(seen.length > 5, 'several steps, got ' + seen.length);
  for (let i = 1; i < seen.length; i++) {
    assert.ok(seen[i].length >= seen[i - 1].length, 'never goes back');
    assert.ok(text.startsWith(seen[i]), 'always a prefix of what arrived');
  }
  assert.equal(seen.at(-1), text, 'it catches up');
  assert.ok(seen.length * 33 < 1000, 'within a second');
});

test('a long burst still catches up within about a second', () => {
  const seen = run({}, 'x'.repeat(4000));
  assert.ok(seen.length * 33 <= 1200, 'took ' + seen.length * 33 + ' ms');
});

test('new text in the same bubble continues where it was; a shorter (new) text starts again', () => {
  const st = {};
  run(st, 'Primera frase.');
  assert.equal(reveal(st, 'Primera frase. I la segona', 1000).startsWith('Primera frase.'), true);
  assert.equal(reveal(st, '', 2000), '');
  assert.equal(st.shown, 0);
});

test('an emoji is never cut in half', () => {
  const st = {};
  for (const v of run(st, '🌬️🌬️🌬️🌬️🌬️🌬️🌬️🌬️🌬️🌬️')) assert.ok(!/[\uD800-\uDBFF]$/.test(v), 'ends in half a pair: ' + JSON.stringify(v));
});
