const test = require('node:test');
const assert = require('node:assert');
const { clamp, parse, MIN, MAX } = require('./side-resize.js');

test('clamp keeps the width between the limits', () => {
  assert.strictEqual(clamp(50, 1600), MIN);
  assert.strictEqual(clamp(9999, 1600), MAX);
  assert.strictEqual(clamp(300.4, 1600), 300);
});

test('clamp never lets the sidebar take more than half the window', () => {
  assert.strictEqual(clamp(500, 800), 400);
  assert.strictEqual(clamp(500, 300), MIN);
});

test('parse reads the stored width and treats junk as the theme default', () => {
  assert.strictEqual(parse('320', 1600), 320);
  assert.strictEqual(parse('', 1600), 0);
  assert.strictEqual(parse('abc', 1600), 0);
  assert.strictEqual(parse('-4', 1600), 0);
  assert.strictEqual(parse('5000', 1600), MAX);
});
