const { test } = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');

// drassana.js és un mòdul: es carrega amb un DOM mínim i s'hi proven les
// peces pures (grup de cada fase i ordre de les peces).
let mod;
async function load() {
  if (mod) return mod;
  global.window = { gregalT: k => k };
  global.document = { querySelectorAll: () => [], getElementById: () => null, addEventListener: () => {} };
  global.localStorage = { getItem: () => null, setItem: () => {} };
  mod = await import(pathToFileURL(path.join(__dirname, 'drassana.js')).href);
  return mod;
}

test('phases map to a visual group', async () => {
  const { phaseGroup } = await load();
  assert.equal(phaseGroup('implement'), 'work');
  assert.equal(phaseGroup('fix'), 'work');
  assert.equal(phaseGroup('ci'), 'wait');
  assert.equal(phaseGroup('merge'), 'wait');
  assert.equal(phaseGroup('done'), 'done');
  assert.equal(phaseGroup('blocked'), 'blocked');
  assert.equal(phaseGroup('queued'), 'queued');
  assert.equal(phaseGroup('skipped'), 'queued');
});

test('the current piece comes first, then blocked, queue and done', async () => {
  const { sortPieces } = await load();
  const p = (key, phase) => ({ piece: { key }, phase });
  const state = { current: 3, pieces: [p('A', 'done'), p('B', 'queued'), p('C', 'blocked'), p('D', 'implement'), p('E', 'queued')] };
  assert.deepEqual(sortPieces(state).map(x => x.piece.key), ['D', 'C', 'B', 'E', 'A']);
  assert.deepEqual(sortPieces(null), []);
});
