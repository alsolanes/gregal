const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

async function load() {
  const source = fs.readFileSync(path.join(__dirname, 'convs.js'), 'utf8');
  const context = vm.createContext({ window: {} });
  const mod = new vm.SourceTextModule(source, { context, identifier: 'convs.js' });
  await mod.link(() => { throw new Error('convs.js no hauria de tenir imports'); });
  await mod.evaluate();
  return mod.namespace.titolVisible;
}

test('una fila mai surt en blanc: primera línia amb text, o el nom', async () => {
  const titol = await load();
  assert.equal(titol({ title: 'Arregla el login', name: 'a' }), 'Arregla el login');
  assert.equal(titol({ title: '\n  \nSegona línia\nres', name: 'a' }), 'Segona línia');
  assert.equal(titol({ title: '   ', name: 'conversa-x' }), 'conversa-x');
  assert.equal(titol({ name: 'conversa-y' }), 'conversa-y');
});
