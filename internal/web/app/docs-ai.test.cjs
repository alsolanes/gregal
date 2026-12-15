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
test('highlighted text is clipped at the byte limit without breaking accents or emoji',()=>{
  const {excerpt}=require('./docs-ai.js');
  const message='Mercè, l’àvia, 🫛'.repeat(800);
  const clipped=excerpt(message);
  assert.ok(Buffer.byteLength(clipped)<=8000);
  assert.ok(message.startsWith(clipped.slice(0,-1)));
  assert.equal(clipped.at(-1),'…');
  assert.equal(excerpt('e💡b',5),'e…');
  assert.equal(excerpt('e💡b',6),'e💡b');
});
