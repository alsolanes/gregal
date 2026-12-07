// Progrés de la colla (crew-progress.js): línies de resum i text de cada membre.
const test = require('node:test');
const assert = require('node:assert/strict');
const { caption, agentLine } = require('./crew-progress.js');

test('caption shows nothing when nothing is known', () => {
  assert.deepEqual(caption({}, 'en'), []);
  assert.deepEqual(caption(undefined, 'ca'), []);
  assert.deepEqual(caption({ running: true, step: 'working', round: 0, files: [] }, 'en'), []);
});

test('caption: round, elapsed time and idle warning', () => {
  assert.deepEqual(caption({ round: 2, max_rounds: 6 }, 'en'), ['Round 2 of 6']);
  assert.deepEqual(caption({ round: 2, max_rounds: 6, elapsed_s: 312 }, 'en'), ['Round 2 of 6 · 5 min']);
  assert.deepEqual(caption({ round: 2, max_rounds: 6, elapsed_s: 312 }, 'ca'), ['Volta 2 de 6 · 5 min']);
  assert.deepEqual(caption({ elapsed_s: 30 }, 'en'), ['<1 min']);
  assert.deepEqual(caption({ round: 2, max_rounds: 6, elapsed_s: 312, idle_s: 119 }, 'en'), ['Round 2 of 6 · 5 min']);
  assert.deepEqual(caption({ round: 2, max_rounds: 6, elapsed_s: 312, idle_s: 180 }, 'en'), ['Round 2 of 6 · 5 min · no signal for 3 min']);
  assert.deepEqual(caption({ round: 2, max_rounds: 6, elapsed_s: 312, idle_s: 180 }, 'ca'), ['Volta 2 de 6 · 5 min · sense senyal fa 3 min']);
});

test('caption: files count and the last three base names', () => {
  assert.deepEqual(caption({ files: [] }, 'en'), []);
  assert.deepEqual(caption({ files: ['cites/index.html', 'cites/styles.css'] }, 'en'), ['2 files: index.html, styles.css']);
  const five = ['a/1.js', 'a/2.js', 'a/3.js', 'b\\4.js', 'b/5.js'];
  assert.deepEqual(caption({ files: five }, 'en'), ['5 files: 3.js, 4.js, 5.js']);
  assert.deepEqual(caption({ files: five }, 'ca'), ['5 fitxers: 3.js, 4.js, 5.js']);
  assert.deepEqual(caption({ round: 1, elapsed_s: 70, files: ['x/a.go'] }, 'en'), ['Round 1 · 1 min', '1 file: a.go']);
});

test('agentLine prefers what a working member is doing now', () => {
  const a = { state: 'working', now_ca: 'escriu styles.css', now_en: 'writing styles.css', desc_ca: 'index.html', desc_en: 'index.html' };
  assert.equal(agentLine(a, 'en'), 'writing styles.css');
  assert.equal(agentLine(a, 'ca'), 'escriu styles.css');
  assert.equal(agentLine({ ...a, now_ca: undefined, now_en: undefined }, 'en'), 'index.html');
  assert.equal(agentLine({ ...a, state: 'done' }, 'en'), 'index.html');
});

test('agentLine adds the step count only when positive', () => {
  const a = { state: 'done', desc_ca: 'a.css', desc_en: 'a.css' };
  assert.equal(agentLine({ ...a, steps: 0 }, 'en'), 'a.css');
  assert.equal(agentLine({ ...a, steps: 7 }, 'en'), 'a.css · 7 steps');
  assert.equal(agentLine({ ...a, steps: 7 }, 'ca'), 'a.css · 7 passos');
  assert.equal(agentLine({ state: 'working', steps: 3 }, 'en'), '3 steps');
  assert.equal(agentLine({ state: 'waiting' }, 'en'), '');
});
