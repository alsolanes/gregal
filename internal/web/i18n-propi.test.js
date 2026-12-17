// i18n.js no és només diccionari: també té codi que demana claus (la
// salutació segons l'hora). Si una d'aquestes claus desapareix, la pantalla
// ensenya la clau crua, i cap altre fitxer la reclama.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

test('les claus que demana el codi d\'i18n.js existeixen als dos idiomes', () => {
  const src = fs.readFileSync(path.join(__dirname, 'app', 'i18n.js'), 'utf8').replace(/\r\n/g, '\n');
  const entry = /^\s*'([A-Za-z0-9_.-]+)':/;
  const lines = src.split('\n');
  const count = new Map();
  for (const l of lines) { const m = l.match(entry); if (m) count.set(m[1], (count.get(m[1]) || 0) + 1); }
  const code = lines.filter(l => !entry.test(l)).join('\n');
  const asked = [...code.matchAll(/'([a-z][A-Za-z0-9_-]*\.[A-Za-z0-9_.-]+)'/g)].map(m => m[1])
    .filter(k => count.has(k.split('.')[0] + '.kicker') || /^hero\./.test(k));
  assert.ok(asked.includes('hero.night'), 'la salutació ha de sortir del diccionari');
  for (const k of asked) assert.equal(count.get(k), 2, `falta «${k}» en algun idioma`);
});
