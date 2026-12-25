const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

// Comparticions es pot pintar dins de l'espai dels vents: el mòdul es carrega
// sense els seus imports, amb un DOM mínim.
function load(nodes) {
  const src = fs.readFileSync(path.join(__dirname, 'publications.js'), 'utf8').replace(/^import .*$/gm, '').replace('export const', 'const');
  const make = () => ({ children: [], classList: { toggle() {} }, setAttribute() {}, addEventListener() {},
    append(...n) { this.children.push(...n); for (const x of n) if (x.id) nodes[x.id] = x; },
    replaceChildren(...n) { this.children = []; this.append(...n); } });
  const document = { getElementById: id => nodes[id] || null, createElement: make, addEventListener() {} };
  const part = { section: () => '', bind: async () => {} }, window = {};
  new Function('document', 'window', 'T', 'shares', 'webs', src)(document, window, k => k, part, part);
  return { pubs: window.gregalPublications, make };
}

test('Comparticions es pinta a la caixa que rep i buida la pàgina pròpia, sense ids repetits', async () => {
  const nodes = {}, { pubs, make } = load(nodes);
  Object.assign(nodes, { publicacionsPage: make(), publicationsBody: make(), publicationsBack: make() });
  await pubs.load('agent');
  assert.equal(nodes.publicationsBody.children.length, 3, 'pestanyes i dos panells');
  const host = make();
  await pubs.load('', host);
  assert.equal(host.children.length, 3);
  assert.equal(nodes.publicationsBody.children.length, 0);
  assert.equal(pubs.back, 'agent');
});
