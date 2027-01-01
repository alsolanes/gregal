'use strict';
const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const lib = require('./release-lib.cjs');

const root = path.resolve(__dirname, '..');
const real = () => Object.fromEntries(Object.entries(lib.FILES).map(([k, rel]) => [k, fs.readFileSync(path.join(root, rel), 'utf8')]));

// The guard CI relies on: a version change that misses a file fails here.
test('the repository release metadata is consistent', () => {
  assert.deepEqual(lib.checkConsistency(real()), []);
});

const fixture = () => ({
  main: 'package main\n\nvar version = "v1.2.3"\n',
  desktop: '{\n  "name": "gregal-desktop",\n  "version": "1.2.3"\n}\n',
  lock: JSON.stringify({ name: 'gregal-desktop', version: '1.2.3', lockfileVersion: 3, packages: { '': { version: '1.2.3' }, 'node_modules/x': { version: '1.2.3' } } }, null, 2) + '\n',
  changelog: '# Changelog\n\n## Unreleased\n\n- New thing.\n\n## v1.2.3 - 2026-01-01 - Old\n\n- Old thing.\n',
  android: 'versionCode = 37\n        versionName = "0.9.8"\n',
});

test('bump updates every version and opens a fresh Unreleased section', () => {
  const out = lib.bump(fixture(), { version: '1.3.0', title: 'Nice', date: '2026-10-14', android: '0.9.9' });
  assert.equal(lib.mainVersion(out.main), '1.3.0');
  assert.equal(lib.packageVersion(out.desktop), '1.3.0');
  assert.deepEqual(lib.lockVersions(out.lock), ['1.3.0', '1.3.0']);
  assert.equal(JSON.parse(out.lock).packages['node_modules/x'].version, '1.2.3', 'dependencies keep their own versions');
  assert.deepEqual(lib.androidVersion(out.android), { name: '0.9.9', code: 38 });
  assert.equal(lib.changelogSection(out.changelog, 'Unreleased').body, '');
  assert.equal(lib.changelogSection(out.changelog, '1.3.0').body, '- New thing.');
  assert.equal(lib.changelogTitle(lib.changelogSection(out.changelog, '1.3.0').heading), 'Nice');
  assert.deepEqual(lib.checkConsistency(out), []);
});

test('bump refuses releases that would be wrong', () => {
  const f = fixture();
  assert.throws(() => lib.bump(f, { version: '1.3', title: 'x', date: 'd' }), /look like/);
  assert.throws(() => lib.bump(f, { version: '1.2.3', title: 'x', date: 'd' }), /already at/);
  assert.throws(() => lib.bump(f, { version: '1.3.0', title: '', date: 'd' }), /title/);
  const empty = { ...f, changelog: '# Changelog\n\n## Unreleased\n\n## v1.2.3 - 2026-01-01 - Old\n\n- x\n' };
  assert.throws(() => lib.bump(empty, { version: '1.3.0', title: 'x', date: 'd' }), /empty/);
});

test('consistency check names the file that drifted', () => {
  const f = fixture();
  f.desktop = f.desktop.replace('1.2.3', '1.2.4');
  assert.match(lib.checkConsistency(f).join('\n'), /desktop\/package\.json is 1\.2\.4/);
  const g = fixture();
});

test('release notes come from the changelog section', () => {
  const notes = lib.releaseNotes(fixture().changelog, '1.2.3');
  assert.match(notes, /^## Old\n\n- Old thing\./);
  assert.match(notes, /Gregal-Setup-1\.2\.3-x64\.exe/);
  assert.throws(() => lib.releaseNotes(fixture().changelog, '9.9.9'), /no notes/);
});

test('the Android manifest lists one APK per ABI and keeps the universal one on top', () => {
  const sha = c => c.repeat(64);
  const apks = lib.ANDROID_APKS.map(({ abi }, i) => ({ abi, name: lib.androidApkName('0.10.1', abi), sha256: sha('abc'[i]), sizeBytes: 100 + i }));
  assert.deepEqual(apks.map(a => a.name), ['Gregal-Android-0.10.1.apk', 'Gregal-Android-0.10.1-arm64-v8a.apk', 'Gregal-Android-0.10.1-x86_64.apk']);
  const m = lib.androidManifest({ versionName: '0.10.1', versionCode: 42, changelog: 'T', baseUrl: 'https://github.com/o/r/releases/download/v1.11.0/', apks });
  assert.equal(m.versionCode, 42);
  assert.equal(m.downloadUrl, 'https://github.com/o/r/releases/download/v1.11.0/Gregal-Android-0.10.1.apk');
  assert.equal(m.sha256, sha('a'));
  assert.deepEqual(m.apks['arm64-v8a'], { downloadUrl: 'https://github.com/o/r/releases/download/v1.11.0/Gregal-Android-0.10.1-arm64-v8a.apk', sha256: sha('b'), sizeBytes: 101 });
  assert.equal(m.apks.x86_64.sizeBytes, 102);
  assert.throws(() => lib.androidManifest({ versionName: '0', versionCode: 1, baseUrl: '', apks: apks.slice(1) }));
});

test('Gregal Vents reads its own version line and names its APKs', () => {
  const src = 'versionCode = if (project.hasProperty("gregal.plotsPreview")) 134 else 45\n' +
    'versionName = if (project.hasProperty("gregal.plotsPreview")) "1.35.0-vents" else "0.11.3"\n';
  assert.deepEqual(lib.ventsVersion(src), { name: '1.35.0-vents', code: 134 });
  assert.deepEqual(lib.androidVersion(src), { name: '0.11.3', code: 45 });
  const out = lib.bump({ ...fixture(), android: src }, { version: '1.36.0', title: 'x', date: '2026-12-25' });
  assert.deepEqual(lib.ventsVersion(out.android), { name: '1.36.0-vents', code: 135 });
  assert.deepEqual(lib.androidVersion(out.android), { name: '0.11.3', code: 45 }, 'the other app keeps its own version');
  assert.deepEqual(lib.checkConsistency(out), []);
  assert.match(lib.checkConsistency({ ...out, android: src }).join(), /Gregal Vents is 1\.35\.0-vents/);
  assert.equal(lib.ventsApkName('1.35.0-vents', null), 'Gregal-Vents-1.35.0.apk');
  assert.equal(lib.ventsApkName('1.35.0-vents', 'arm64-v8a'), 'Gregal-Vents-1.35.0-arm64-v8a.apk');
});

// Els APK que es publiquen són els de release (R8, perfils de referència), no
// els de debug: una versió del script va tornar a assembleDebug sense voler
// i la 1.69.0 va sortir el doble de gran i lenta.
test('apk publishes the release build, not debug', () => {
  const src = require('node:fs').readFileSync(require('node:path').join(__dirname, 'release.cjs'), 'utf8');
  assert.match(src, /'assembleRelease'/);
  assert.match(src, /apk\/release'/);
  assert.doesNotMatch(src, /'assembleDebug'/);
  assert.doesNotMatch(src, /--clobber/);
});

// Els APK es poden compilar mentre corre el workflow: el comando espera el draft.
test('apk waits for the draft created by the release workflow', () => {
  const src = fs.readFileSync(path.join(__dirname, 'release.cjs'), 'utf8');
  assert.match(src, /function waitForDraft/);
  assert.match(src, /GREGAL_DRAFT_WAIT_S/);
});

test('local release builds CLI, desktop and APK and publishes locally', () => {
  const src = fs.readFileSync(path.join(__dirname, 'release.cjs'), 'utf8');
  assert.match(src, /cmd === 'local'/);
  assert.match(src, /buildCliLocal/);
  assert.match(src, /buildDesktopLocal/);
  assert.match(src, /buildAndroidLocal/);
  assert.match(src, /--publish/);
});

test('release packaging refuses the signed test app, stale versions and wrong splits', () => {
  const version = lib.ventsVersion(real().android);
  const metadata = {
    applicationId: 'xyz.solanes.gregal.vents', variantName: 'release',
    elements: lib.ANDROID_APKS.map(({ abi }) => ({
      outputFile: lib.androidApkFrom(version.name, abi, true),
      versionCode: version.code, versionName: version.name,
      filters: abi ? [{ filterType: 'ABI', value: abi }] : [],
    })),
  };
  lib.checkApkBuild(metadata, version, true);
  const reject = patch => assert.throws(() => lib.checkApkBuild({ ...metadata, ...patch }, version, true));
  reject({ applicationId: metadata.applicationId + '.scrolltest' });
  reject({ variantName: 'debug' });
  reject({ elements: metadata.elements.slice(1) });
  reject({ elements: metadata.elements.map(e => ({ ...e, versionCode: version.code - 1 })) });
  reject({ elements: metadata.elements.map(e => ({ ...e, filters: [] })) });
});

test('uploads fill only missing files in the matching draft', () => {
  const tag = 'v1.2.3';
  const assets = [{ name: 'mobile.apk', sha256: 'aa' }, { name: 'version.json', sha256: 'bb' }];
  const draft = { tagName: tag, isDraft: true, assets: [{ name: 'mobile.apk', digest: 'sha256:aa' }] };
  assert.deepEqual(lib.pendingAndroidAssets(draft, tag, assets), assets.slice(1));
  assert.throws(() => lib.pendingAndroidAssets(draft, 'v1.2.4', assets));
  assert.throws(() => lib.pendingAndroidAssets({ ...draft, isDraft: false }, tag, assets));
  assert.throws(() => lib.pendingAndroidAssets(draft, tag, [{ name: 'mobile.apk', sha256: 'cc' }]));
});

test('Gregal OTA retains old full downloads and adds optional native splits', () => {
  const pkg = (name, abi) => ({ name, abi, sizeBytes: 123, sha256: 'a'.repeat(64) });
  const apks = lib.ANDROID_APKS.map(({ abi }) => pkg('full-' + abi, abi));
  const engines = apks.slice(1).map(a => pkg('engine-' + a.abi, a.abi));
  const opts = { apks, versionCode: 424, versionName: '2.1.118-vents', baseUrl: 'https://example.org/' };
  const manifest = lib.androidManifest({ ...opts, engines, client: pkg('client') });
  assert.deepEqual(manifest.apks, lib.androidManifest(opts).apks);
  assert.equal(manifest.client.downloadUrl, opts.baseUrl + 'client');
  for (const e of engines) assert.equal(manifest.engines[e.abi].downloadUrl, opts.baseUrl + e.name);
  assert.throws(() => lib.androidManifest({ ...opts, engines: engines.slice(1), client: pkg('client') }));
});
