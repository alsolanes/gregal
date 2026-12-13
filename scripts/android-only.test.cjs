const test = require('node:test');
const assert = require('node:assert/strict');
const { versionOnly } = require('./android-only.cjs');

test('only the Go version declaration may change', () => {
  const before = 'var version = "v2.1.3"';
  const after = 'var version = "v2.1.4"';
  assert.ok(versionOnly('main.go', before, after));
  assert.ok(!versionOnly('main.go', before, after + '\nfunc extra() {}'));
  assert.ok(!versionOnly('other.go', before, after));
});

test('never ignore dependency versions or scripts', () => {
  const lock = (version, dependency) => JSON.stringify({
    version, packages: { '': { version }, lib: { version: dependency } },
  });
  const file = 'desktop/package-lock.json';
  assert.ok(versionOnly(file, lock('1', '1'), lock('2', '1')));
  assert.ok(!versionOnly(file, lock('1', '1'), lock('2', '2')));
  assert.ok(!versionOnly('desktop/package.json', '{}', '{"scripts":{"test":"echo"}}'));
});
