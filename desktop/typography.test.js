'use strict';
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const files = require('./package.json').build.files;
const read = (root, file) => fs.readFileSync(path.join(root, file));
const web = path.resolve(__dirname, '../internal/web/app');

test('Cala is local and identical in Electron and the backend', () => {
  const localCSS = read(__dirname, 'cala.css').toString();
  const shell = read(web, 'instrument.css').toString();
  assert.ok(files.includes('cala.css'));
  assert.ok(shell.includes(localCSS.trim().replaceAll('url("cala-', 'url("/app/fonts/cala-')));
  for (const weight of [400, 500, 600, 700]) {
    const file = 'cala-' + weight + '.woff2';
    assert.ok(files.includes(file));
    assert.ok(localCSS.includes('url("' + file + '")'));
    const bytes = read(web, 'fonts/' + file);
    assert.equal(bytes.toString('ascii', 0, 4), 'wOF2');
    assert.deepEqual(read(__dirname, file), bytes);
  }
});

test('native pages load their fonts without contacting a server', () => {
  for (const page of ['connect', 'mascot', 'error', 'loading']) {
    const html = read(__dirname, page + '.html').toString();
    assert.match(html, /font-src 'self';/);
    assert.ok(html.includes('<link rel="stylesheet" href="cala.css">'));
    assert.match(html, /connect-src 'none'/);
  }
});
