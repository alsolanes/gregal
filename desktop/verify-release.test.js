const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const crypto = require('node:crypto');
const { verifyRelease } = require('./verify-release');

test('release metadata rejects mismatched versions, portable targets and tampered installers', async t => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-release-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const installer = 'Gregal-Setup-1.7.3-x64.exe';
  const contents = Buffer.from('test installer');
  const checksum = crypto.createHash('sha512').update(contents).digest('base64');
  fs.writeFileSync(path.join(dir, installer), contents);
  fs.writeFileSync(path.join(dir, installer + '.blockmap'), 'map');
  fs.writeFileSync(path.join(dir, 'Gregal-Portable-1.7.3-x64.exe'), 'portable');
  const manifest = (version, file = installer) => `version: ${version}\nfiles:\n  - url: ${file}\n    sha512: ${checksum}\n    size: ${contents.length}\n`;
  fs.writeFileSync(path.join(dir, 'latest.yml'), manifest('1.7.3'));
  assert.equal((await verifyRelease(dir, '1.7.3')).installer, installer);
  fs.writeFileSync(path.join(dir, 'latest.yml'), manifest('1.7.2'));
  await assert.rejects(verifyRelease(dir, '1.7.3'), /version/);
  fs.writeFileSync(path.join(dir, 'latest.yml'), manifest('1.7.3', 'Gregal-Portable-1.7.3-x64.exe'));
  await assert.rejects(verifyRelease(dir, '1.7.3'), /NSIS/);
  fs.writeFileSync(path.join(dir, 'latest.yml'), manifest('1.7.3'));
  fs.writeFileSync(path.join(dir, installer), 'tampered bytes');
  await assert.rejects(verifyRelease(dir, '1.7.3'), /checksum/);
});

test('Gregal Jocs release packages no backend: the app downloads gregal-jocs on first start', async t => {
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-jocs-release-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const installer = 'Gregal-Jocs-Setup-1.7.3-x64.exe';
  const contents = Buffer.from('jocs installer');
  const checksum = crypto.createHash('sha512').update(contents).digest('base64');
  fs.writeFileSync(path.join(dir, installer), contents);
  fs.writeFileSync(path.join(dir, installer + '.blockmap'), 'map');
  fs.writeFileSync(path.join(dir, 'Gregal-Jocs-Portable-1.7.3-x64.exe'), 'portable');
  fs.writeFileSync(path.join(dir, 'jocs.yml'), `version: 1.7.3
files:
  - url: ${installer}
    sha512: ${checksum}
    size: ${contents.length}
`);
  assert.equal((await verifyRelease(dir, '1.7.3', 'jocs')).installer, installer, 'without win-unpacked only the metadata is checked');
  fs.mkdirSync(path.join(dir, 'win-unpacked', 'resources'), { recursive: true });
  assert.equal((await verifyRelease(dir, '1.7.3', 'jocs')).installer, installer, 'no backend folder is what Jocs ships');
  const backend = path.join(dir, 'win-unpacked', 'resources', 'backend');
  fs.mkdirSync(backend);
  fs.writeFileSync(path.join(backend, 'gregal-jocs.exe'), 'jocs');
  await assert.rejects(verifyRelease(dir, '1.7.3', 'jocs'), /must not package a backend/);
});

test('a packaged app missing a transitive dependency is rejected (electron-updater needs its own deps)', async t => {
  const asar = require('@electron/asar');
  const dir = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-asar-'));
  t.after(() => fs.rmSync(dir, { recursive: true, force: true }));
  const pack = async (name, withDeps) => {
    const src = path.join(dir, name);
    const write = (rel, obj) => { fs.mkdirSync(path.dirname(path.join(src, rel)), { recursive: true }); fs.writeFileSync(path.join(src, rel), JSON.stringify(obj)); };
    write('package.json', { name: 'app-' + name, dependencies: { 'electron-updater': '^6' } });
    write('node_modules/electron-updater/package.json', { name: 'electron-updater', dependencies: { 'js-yaml': '^4', 'builder-util-runtime': '9' } });
    if (withDeps) {
      write('node_modules/js-yaml/package.json', { name: 'js-yaml', dependencies: { argparse: '^2' } });
      // Niuat: Node el troba a node_modules de qui el demana.
      write('node_modules/js-yaml/node_modules/argparse/package.json', { name: 'argparse' });
      write('node_modules/builder-util-runtime/package.json', { name: 'builder-util-runtime' });
    }
    const out = path.join(dir, name + '.asar');
    await asar.createPackage(src, out);
    return out;
  };
  await pack('complete', true);
  await pack('broken', false);
  // createPackage can resolve before the archive is flushed: wait until both
  // read back (bounded), so the check below sees the real contents.
  for (let i = 0; i < 50; i++) {
    try { for (const n of ['complete', 'broken']) JSON.parse(asar.extractFile(path.join(dir, n + '.asar'), 'package.json').toString()); break; }
    catch (e) { await new Promise(resolve => setTimeout(resolve, 20)); }
  }
  const { checkPackagedDependencies } = require('./verify-release');
  assert.doesNotThrow(() => checkPackagedDependencies(path.join(dir, 'complete.asar')));
  assert.throws(() => checkPackagedDependencies(path.join(dir, 'broken.asar')), /missing dependencies: js-yaml \(electron-updater\), builder-util-runtime/);
});
