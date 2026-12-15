const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const pkg = require('./package.json');

test('Windows release includes an update-capable installer and distinct portable', () => {
  assert.deepEqual(pkg.build.win.target, ['nsis', 'portable']);
  assert.notEqual(pkg.build.nsis.artifactName, pkg.build.portable.artifactName);
  assert.equal(pkg.build.publish.provider, 'github');
  assert.equal(pkg.build.publish.owner, 'alsolanes');
  assert.equal(pkg.build.publish.repo, 'gregal');
  assert.equal(pkg.build.publish.releaseType, 'draft');
  assert.ok(pkg.build.files.includes('updater.js'), 'the update controller must ship with the app');
});

// build.files is an explicit list: a module main.js requires but the list
// forgets builds fine and crashes the packaged app at startup.
test('every local module the shipped scripts require is packaged', () => {
  const shipped = new Set(pkg.build.files);
  for (const file of pkg.build.files.filter(f => f.endsWith('.js'))) {
    const src = fs.readFileSync(path.join(__dirname, file), 'utf8');
    for (const [, mod] of src.matchAll(/require\(\s*['"]\.\/([^'"]+)['"]\s*\)/g)) {
      const name = mod.endsWith('.js') || mod.endsWith('.json') ? mod : mod + '.js';
      if (name === 'package.json') continue;
      assert.ok(shipped.has(name), `${file} requires ./${mod}, which build.files does not ship`);
    }
  }
});

test('desktop, lockfile and backend version agree', () => {
  assert.equal(require('./package-lock.json').version, pkg.version);
  assert.equal(require('./package-lock.json').packages[''].version, pkg.version);
  const main = fs.readFileSync(path.join(__dirname, '..', 'main.go'), 'utf8');
  assert.ok(main.includes(`var version = "v${pkg.version}"`));
});

test('the Windows installer adds no separate Vents shortcut and removes the old ones', () => {
  // Codi i Vents es trien al desplegable de la mateixa finestra: una segona icona sobra.
  const nsh = fs.readFileSync(path.join(__dirname, 'build', 'installer.nsh'), 'utf8');
  const install = nsh.slice(nsh.indexOf('!macro customInstall'), nsh.indexOf('!macroend'));
  assert.doesNotMatch(nsh, /CreateShortCut[^\n]*Vents/);
  assert.ok(install.includes(String.raw`Delete "$SMPROGRAMS\Gregal Vents.lnk"`));
  assert.ok(install.includes(String.raw`Delete "$DESKTOP\Gregal Vents.lnk"`));
});

test('Gregal Server is an opt-in Start menu shortcut to the packaged backend', () => {
  const pkg = require('./package.json');
  const nsh = fs.readFileSync(path.join(__dirname, 'build', 'installer.nsh'), 'utf8');
  const launcher = pkg.build.extraResources.find(entry => entry.to === 'phone-server.cmd');
  assert.ok(launcher);
  assert.ok(nsh.includes(String.raw`CreateShortCut "$SMPROGRAMS\Gregal Server.lnk" "$INSTDIR\resources\phone-server.cmd"`));
  assert.ok(nsh.includes(String.raw`Delete "$SMPROGRAMS\Gregal Server.lnk"`));
  const cmd = fs.readFileSync(path.join(__dirname, launcher.from), 'utf8');
  assert.ok(cmd.includes(String.raw`"%~dp0backend\gregal.exe" --phone`));
  assert.doesNotMatch(cmd, /0\.0\.0\.0|--token|netsh/i);
});

test('the app opens the Vents, also when started with the old --vents switch', () => {
  const vm = require('node:vm');
  const { createRequire } = require('node:module');
  const electron = {
    app: { getPath: () => path.join(require('node:os').tmpdir(), 'gregal-vents-test-no-profile'), whenReady: () => ({ then() {} }), on() {} },
    ipcMain: { on() {}, handle() {} },
    nativeTheme: { shouldUseDarkColors: false },
  };
  const localRequire = createRequire(path.join(__dirname, 'main.js'));
  const context = {
    require: name => name === 'electron' ? electron : localRequire(name),
    process: { env: {}, platform: process.platform, argv: ['Gregal.exe', '--vents'] },
    __dirname, URL, console, setTimeout, clearTimeout,
  };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'main.js'), 'utf8') + '\nthis.testAppPath = appPath;', context);
  assert.equal(context.testAppPath(), '/vents/');
  // Codi continua sent l'espai de programar: el menú hi porta.
  assert.match(fs.readFileSync(path.join(__dirname, 'main.js'), 'utf8'), /label: "Gregal Codi"/);
});
