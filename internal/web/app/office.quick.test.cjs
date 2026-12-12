const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

// Carrega els controls reals i un t() que torna la clau.
async function loadOffice() {
  const source = fs.readFileSync(path.join(__dirname, 'office.js'), 'utf8');
  const context = vm.createContext({ window: {}, document: { documentElement: { lang: 'ca' }, getElementById: () => null, querySelector: () => null } });
  const mod = new vm.SourceTextModule(source, { context, identifier: 'office.js' });
  await mod.link(async spec => {
    if (spec === './workbench-controls.js') {
      return new vm.SourceTextModule(fs.readFileSync(path.join(__dirname,spec),'utf8'), {context});
    }
    assert.equal(spec, './i18n.js');
    const i18n = new vm.SourceTextModule('export const t = k => k;', { context });
    await i18n.link(() => {});
    return i18n;
  });
  await mod.evaluate();
  return mod.namespace;
}

test('una imatge té suggeriments d’imatge, no de document', async () => {
  const { quickActions } = await loadOffice();
  const labels = quickActions('image').map(([label]) => label);
  assert.ok(labels.includes('office.quick.describe'));
  assert.ok(labels.includes('office.quick.extractText'));
  assert.ok(!labels.includes('office.quick.summarize'));
  assert.ok(!labels.includes('office.quick.translate'));
});

test('un document de Word continua amb els seus suggeriments', async () => {
  const { quickActions } = await loadOffice();
  assert.ok(quickActions('docx').map(([label]) => label).includes('office.quick.summarize'));
});
