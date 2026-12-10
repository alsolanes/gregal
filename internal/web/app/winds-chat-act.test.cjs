// Un xat que en Gregal obre amb l'eina wind (group) arriba com una acció del torn
// {kind:"chat",link,name,message}: la fitxa diu quin xat és i hi torna, sense «Desfés»
// (winds-workspace.js, turnActsRow).
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

function node(tag) {
  return {
    tagName: tag, className: '', textContent: '', children: [], dataset: {},
    append(...n) { this.children.push(...n); },
    setAttribute() {}, style: { setProperty() {} },
  };
}
const all = n => [n, ...(n.children || []).flatMap(all)];

function load(lang) {
  const window = { gregalWinds: { face() { return node('svg'); } } };
  const document = { documentElement: { lang }, addEventListener() {}, createElement: node };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds-workspace.js'), 'utf8'), {
    window, document, getComputedStyle: () => ({ getPropertyValue: () => '' }),
  });
  return window.gregalWindChat.turnActsRow;
}

test('a chat opened by Gregal is a card with its name, its opening message and «Open»', () => {
  const row = load('en')({ list: [{ kind: 'chat', link: 'rot:a-b-1', id: 'a-b-1', name: 'Xaloc, Garbí', message: 'Let us talk about football' }] });
  const nodes = all(row);
  assert.ok(nodes.some(n => n.textContent === 'Chat opened · Xaloc, Garbí'));
  assert.ok(nodes.some(n => n.textContent === 'Let us talk about football'));
  const buttons = nodes.filter(n => n.tagName === 'button').map(n => n.textContent);
  assert.deepEqual(buttons, ['Open'], 'it opens the chat and offers no undo');
});

test('a reminder keeps its own card next to it', () => {
  const row = load('ca')({ list: [
    { kind: 'chat', link: 'wind:xaloc', name: 'Xaloc' },
    { kind: 'remind', id: 'r1', at: '02/11 16:53', text: 'Apaga el foc' },
  ] });
  const nodes = all(row);
  assert.ok(nodes.some(n => n.textContent === 'Xat obert · Xaloc'));
  assert.ok(nodes.some(n => n.textContent === 'Apaga el foc'));
  assert.deepEqual(nodes.filter(n => n.tagName === 'button').map(n => n.textContent), ['Obre', 'Desfés']);
});
