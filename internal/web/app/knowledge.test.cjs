const { test } = require('node:test');
const assert = require('node:assert/strict');
const kb = require('./knowledge.js');

test('globs accept commas, semicolons and new lines', () => {
  assert.deepEqual(kb.parseGlobs('*.md, docs/** ;\n**/*.pdf,,'), ['*.md', 'docs/**', '**/*.pdf']);
  assert.deepEqual(kb.parseGlobs(''), []);
});

test('collections are grouped by scope in page order', () => {
  const g = kb.groupCollections([{ id: 'p-1', scope: 'project' }, { id: 'g-1', scope: 'global' }, { id: 's-1', scope: 'session' }, { id: 'g-2', scope: 'global' }]);
  assert.deepEqual(g.global.map(c => c.id), ['g-1', 'g-2']);
  assert.deepEqual(g.project.map(c => c.id), ['p-1']);
  assert.deepEqual(g.session.map(c => c.id), ['s-1']);
});



test('highlight escapes HTML and marks query words, accent-insensitive', () => {
  const html = kb.highlight('Índex <b>de</b> la bomba centrífuga', 'indice centrifuga');
  assert.ok(!html.includes('<b>'), 'raw HTML must be escaped');
  assert.ok(html.includes('&lt;b&gt;'));
  assert.ok(html.includes('<mark>centrífuga</mark>'), html);
  assert.equal(kb.highlight('plain text', ''), 'plain text');
});


