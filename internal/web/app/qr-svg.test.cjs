// El QR de l'enllaç d'invitació: la web dibuixa les files que dona el servidor.
const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');

test('qrSvg draws the server rows with a quiet zone and rejects anything else', async () => {
  class Node { constructor(tag) { this.tag = tag; this.attrs = {}; this.children = []; } setAttribute(k, v) { this.attrs[k] = String(v); } append(...c) { this.children.push(...c); } }
  globalThis.document = { createElementNS: (_, tag) => new Node(tag), addEventListener() {}, documentElement: { lang: 'ca', dataset: {} } };
  const mod = await import(pathToFileURL(path.join(__dirname, 'qr-svg.js')).href);
  const svg = mod.qrSvg(['101', '010', '101']);
  assert.equal(svg.attrs.viewBox, '0 0 11 11');
  const [bg, p] = svg.children;
  assert.equal(bg.attrs.fill, '#fff');
  assert.equal(p.attrs.d, 'M4 4h1v1h-1zM6 4h1v1h-1zM5 5h1v1h-1zM4 6h1v1h-1zM6 6h1v1h-1z');
  assert.equal(mod.qrSvg(['10', '0<']), null);
  assert.equal(mod.qrSvg(['101', '01']), null);
  assert.equal(mod.qrSvg(null), null);
});
