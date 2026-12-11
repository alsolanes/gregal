// node --test internal/web/app/error-card.test.cjs — l'error del torn, llegible.
const test = require('node:test');
const assert = require('node:assert/strict');
const { errorParts, errorHTML } = require('./error-card.js');

const T = k => ({ 'err.http': 'The provider returned {code}', 'err.generic': 'Something went wrong', 'err.details': 'Details' })[k] || k;

test('un error HTTP del proveïdor: el codi i el missatge, sense adreça ni JSON', () => {
  const raw = '⚠️ agent: error: provider http://127.0.0.1:9/v1: HTTP 401: {"error": {"message": "Invalid API key", "type": "invalid_request_error"}}';
  const p = errorParts(raw, T);
  assert.equal(p.title, 'The provider returned 401: Invalid API key');
  assert.equal(p.detail, raw);
});

test('un JSON tallat encara dona el missatge', () => {
  const p = errorParts('provider x: HTTP 500: {"error":{"message":"overloaded","type":"server_error"', T);
  assert.equal(p.title, 'The provider returned 500: overloaded');
});

test('sense codi: la primera línia, sense prefixos', () => {
  const p = errorParts('agent: error: context deadline exceeded\nmore', T);
  assert.equal(p.title, 'context deadline exceeded');
  assert.match(p.detail, /more/);
});

test('buit: un títol genèric i cap detall', () => {
  assert.deepEqual(errorParts('', T), { title: 'Something went wrong', detail: '' });
});

test("l'HTML escapa el que ve del servidor", () => {
  const h = errorHTML('HTTP 400: <img src=x onerror=1>', T);
  assert.doesNotMatch(h, /<img/);
  assert.match(h, /class="err-title"/);
  assert.match(h, /<details class="err-detail"><summary>Details<\/summary>/);
});
