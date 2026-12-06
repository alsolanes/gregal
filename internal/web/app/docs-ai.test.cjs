// L'assistent de Gregal Docs (docs-ai.js): la lectura de l'SSE de /ask.
const test = require('node:test');
const assert = require('node:assert/strict');
const { parseSSE } = require('./docs-ai.js');

test('SSE frames are parsed whole and a half frame waits for the rest', () => {
  const [evs, rest] = parseSSE('event: token\ndata: {"token":"Ho"}\n\nevent: tool\ndata: {"action":"insert","ok":true}\n\nevent: do');
  assert.deepEqual(evs, [{ name: 'token', data: { token: 'Ho' } }, { name: 'tool', data: { action: 'insert', ok: true } }]);
  assert.equal(rest, 'event: do');
  const [more] = parseSSE(rest + 'ne\ndata: {"text":"Fet","changed":2}\n\n');
  assert.deepEqual(more, [{ name: 'done', data: { text: 'Fet', changed: 2 } }]);
});
