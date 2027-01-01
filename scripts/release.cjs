#!/usr/bin/env node
// The single entry point for releases (see docs/release.md).
//
//   node scripts/release.cjs check
//       Fails if the versions or the changelog are inconsistent (CI runs it).
//   node scripts/release.cjs bump 1.9.1 --title "Short title" [--android 0.9.9]
//       Sets the version everywhere and turns "## Unreleased" into the
//       release section (a fresh empty "## Unreleased" stays on top).
//   node scripts/release.cjs notes 1.9.1
//       Prints the GitHub release notes taken from CHANGELOG.md (CI uses it).
//   node scripts/release.cjs title 1.9.1
//       Prints the release title ("Gregal v1.9.1 — <changelog title>").
//   node scripts/release.cjs apk 1.9.1
//       Builds the Android APKs locally (one per ABI plus the universal one)
//       and attaches them to the v1.9.1 release with the in-app updater's
//       manifest, gregal-android-version.json (the APKs are not built in
//       CI: they need this machine's signing key). It builds first and, if
//       the workflow has not created the draft yet, waits for it (up to 20
//       minutes; GREGAL_DRAFT_WAIT_S changes the limit) so it can precompile
//       while CI runs.
//   node scripts/release.cjs apk 1.9.1 --vents
//       The same for Gregal Vents (-Pgregal.plotsPreview): Gregal-Vents-*.apk
//       and gregal-vents-version.json, which the Vents app's updater reads.
//   node scripts/release.cjs local 1.9.1 [--publish]
//       Builds the whole release locally (CLI in parallel with build.sh,
//       Windows desktop with electron-builder, signed Vents APK with Gradle),
//       verifies every artifact, writes SHA256SUMS.txt, creates the GitHub
//       draft with all assets and, with --publish, publishes it as latest.
'use strict';

const crypto = require('node:crypto');
const fs = require('node:fs');
const path = require('node:path');
const { execFileSync, spawn } = require('node:child_process');
const os = require('node:os');
const lib = require('./release-lib.cjs');

const root = path.resolve(__dirname, '..');
const read = rel => fs.readFileSync(path.join(root, rel), 'utf8');

// La signatura dels APK no pot canviar mai entre versions: Android rebutja
// instal·lar una actualització signada amb una altra clau
// (INSTALL_FAILED_UPDATE_INCOMPATIBLE) i qui ja té l'app es queda sense poder
// actualitzar-se. Els APK es signen amb el keystore de depuració d'aquesta
// màquina; si algú els construeix en un altre entorn (contenidor, una altra
// HOME, un altre ordinador) la signatura és una altra. Aquest guard ho atura
// abans de penjar res a la release.
// És la clau amb què s'han publicat totes les versions que hi ha a GitHub
// (Vents 1.66–1.68, Android 1.62): CN=Android Debug d'aquest ordinador.
const EXPECTED_CERT_SHA256 = '1d8afee44182e2190c99405052374aca9666b0170b29cad57f56a229e8fa6c6b';

// apksigner viu a <sdk>/build-tools/<versió>/: es busca el primer que hi hagi.
function apksignerPath() {
  const bases = [];
  for (const env of [process.env.ANDROID_HOME, process.env.ANDROID_SDK_ROOT]) if (env) bases.push(env);
  try {
    const m = /^\s*sdk\.dir=(.+)$/m.exec(read(path.join('android', 'local.properties')));
    // Un fitxer .properties escapa els dos punts i les barres (C\:\Users\…,
    // com l'escriu Android Studio i com el vol el lint): es treuen els escapaments.
    if (m) bases.push(m[1].trim().replace(/\\(.)/g, '$1'));
  } catch { /* sense local.properties: es proven els llocs de sempre */ }
  bases.push(path.join(require('node:os').homedir(), 'Android'), path.join(require('node:os').homedir(), 'android-sdk'));
  for (const base of bases) {
    let versions = [];
    try { versions = fs.readdirSync(path.join(base, 'build-tools')).sort().reverse(); } catch { continue; }
    for (const v of versions) {
      // A Windows, «apksigner» sense extensió és l'script de shell i no
      // s'executa: cal el .bat.
      for (const exe of process.platform === 'win32' ? ['apksigner.bat'] : ['apksigner', 'apksigner.bat']) {
        const p = path.join(base, 'build-tools', v, exe);
        if (fs.existsSync(p)) return p;
      }
    }
  }
  return null;
}

function apkCertSha256(apk) {
  const signer = apksignerPath();
  if (!signer) return null;
  try {
    // On Windows invoke the SDK's own JAR directly. The .bat launcher
    // would route paths containing spaces or metacharacters through cmd.
    const bat = /\.bat$/i.test(signer);
    const java = process.env.JAVA_HOME ? path.join(process.env.JAVA_HOME, 'bin', 'java.exe') : 'java.exe';
    const args = bat ? ['-jar', path.join(path.dirname(signer), 'lib', 'apksigner.jar')] : [];
    args.push('verify', '--print-certs', path.resolve(apk));
    const out = execFileSync(bat ? java : signer, args, { encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'], windowsHide: true });
    const m = /SHA-256 digest:\s*([0-9a-f]{64})/i.exec(out);
    return m ? m[1].toLowerCase() : null;
  } catch { return null; }
}
const write = (rel, text) => fs.writeFileSync(path.join(root, rel), text);

function loadAll() {
  const out = {};
  for (const [k, rel] of Object.entries(lib.FILES)) out[k] = read(rel);
  return out;
}

function arg(name) {
  const i = process.argv.indexOf(name);
  return i > 0 ? process.argv[i + 1] : undefined;
}

function fail(msg) {
  console.error('release: ' + msg);
  process.exit(1);
}

function sleep(ms) {
  Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, ms);
}

// Els APK es poden compilar en local al mateix temps que el workflow de CI.
// Quan el build ja ha acabat, el draft encara pot trigar uns minuts a
// aparèixer: s'espera fins que hi sigui en lloc de fallar.
function waitForDraft(tag, repo) {
  const limitMs = Number(process.env.GREGAL_DRAFT_WAIT_S || 20 * 60) * 1000;
  const started = Date.now();
  let lastNotice = 0;
  for (;;) {
    try {
      return JSON.parse(execFileSync('gh', ['release', 'view', tag, '--repo', repo, '--json', 'tagName,isDraft,assets'], {
        cwd: root, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'],
      }));
    } catch {
      const elapsed = Date.now() - started;
      const left = limitMs - elapsed;
      if (left <= 0) fail(`no s'ha trobat el draft ${tag} després de ${Math.round(elapsed / 1000)} s; el workflow encara corre?`);
      if (Date.now() - lastNotice >= 60000) {
        console.log(`esperant el draft ${tag}…`);
        lastNotice = Date.now();
      }
      sleep(Math.min(15000, left));
    }
  }
}

function toolEnv(extra = {}) {
  const bin = path.dirname(process.execPath);
  const local = path.join(os.homedir(), '.local', 'bin');
  return { ...process.env, PATH: [bin, local, process.env.PATH || ''].join(path.delimiter), ...extra };
}

function runAsync(cmd, args, opts = {}) {
  return new Promise((resolve, reject) => {
    const child = spawn(cmd, args, {
      cwd: opts.cwd || root, env: opts.env || toolEnv(), stdio: 'inherit',
      shell: opts.shell || false, windowsHide: true,
    });
    child.on('error', reject);
    child.on('close', code => code === 0 ? resolve() : reject(new Error(`${cmd} ${args.join(' ')} ha acabat amb codi ${code}`)));
  });
}

function androidKeystoreArgs() {
  const found = [process.env.GREGAL_KEYSTORE,
    path.join(os.homedir(), '.config', 'keystores', 'debug-android-DC79C210.keystore')]
    .filter(Boolean).find(p => fs.existsSync(p));
  return found ? ['-Pgregal.keystore=' + found] : [];
}

function sha256File(file) {
  return crypto.createHash('sha256').update(fs.readFileSync(file)).digest('hex');
}

function androidGradle(vents) {
  const android = path.join(root, 'android');
  return {
    android,
    gradle: path.join(android, process.platform === 'win32' ? 'gradlew.bat' : 'gradlew'),
    args: ['testDebugUnitTest', 'assembleRelease', '-q', ...(vents ? ['-Pgregal.plotsPreview'] : []), ...androidKeystoreArgs()],
  };
}

function stageModules(dir, version, apks) {
  const g = androidGradle(true);
  execFileSync(g.gradle, [':app:assembleRelease', '-Pgregal.plotsPreview', '-Pgregal.client', ...androidKeystoreArgs()],
    { cwd: g.android, stdio: 'inherit', shell: process.platform === 'win32' });
  const built = path.join(g.android, 'app/build/outputs/apk/release');
  const meta = JSON.parse(fs.readFileSync(path.join(built, 'output-metadata.json'), 'utf8'));
  const name = 'Gregal-' + version.name.replace(/-vents$/, '') + '.apk';
  const item = meta.elements[0];
  if (meta.applicationId !== 'xyz.solanes.gregal.vents' || meta.variantName !== 'release' ||
      meta.elements.length !== 1 || item.outputFile !== name || item.versionCode !== version.code ||
      item.versionName !== version.name) fail('Unexpected Gregal client metadata');
  const verify = (name, abi) => {
    const file = path.join(dir, name);
    if (apkCertSha256(file) !== EXPECTED_CERT_SHA256) fail('Invalid certificate for ' + name);
    return { name, abi, file, sha256: sha256File(file), sizeBytes: fs.statSync(file).size };
  };
  const dest = path.join(dir, name);
  fs.copyFileSync(path.join(built, name), dest);
  if (execFileSync('jar', ['tf', dest], { encoding: 'utf8' }).includes('/libgregal.so')) fail('Engine in client');
  const client = verify(name);
  const keystore = androidKeystoreArgs()[0]?.slice('-Pgregal.keystore='.length) ||
    path.join(os.homedir(), '.android', 'debug.keystore');
  const engines = apks.filter(a => a.abi).map(({ file, abi }) => {
    const name = 'Gregal-engine-' + abi + '.apk';
    require('./android-engine.cjs')({ input: file, output: path.join(dir, name), abi, version,
      tools: path.dirname(apksignerPath()), keystore });
    return verify(name, abi);
  });
  return { client, engines };
}

function stageAndroid(value, vents) {
  const a = (vents ? lib.ventsVersion : lib.androidVersion)(read(lib.FILES.android));
  if (!a.name || !a.code) fail('could not read the ' + (vents ? 'Vents ' : '') + 'Android version from ' + lib.FILES.android);
  const dir = path.join(root, 'output', 'release-' + value);
  fs.mkdirSync(dir, { recursive: true });
  const built = path.join(root, 'android', 'app/build/outputs/apk/release');
  lib.checkApkBuild(JSON.parse(fs.readFileSync(path.join(built, 'output-metadata.json'), 'utf8')), a, vents);
  const apks = lib.ANDROID_APKS.map(({ abi }) => {
    const from = lib.androidApkFrom(a.name, abi, vents);
    const name = (vents ? lib.ventsApkName : lib.androidApkName)(a.name, abi);
    const file = path.join(dir, name);
    fs.copyFileSync(path.join(built, from), file);
    const buf = fs.readFileSync(file);
    const sha256 = crypto.createHash('sha256').update(buf).digest('hex');
    console.log(`  ${name}  ${(buf.length / 1048576).toFixed(1)} MiB`);
    const cert = apkCertSha256(file);
    if (cert !== EXPECTED_CERT_SHA256) {
      fail(`${name} està signat amb una altra clau (${cert || 'no s\'ha pogut llegir la signatura'}).\n` +
        `  Android rebutjaria l\'actualització a qui ja té l\'app instal·lada (INSTALL_FAILED_UPDATE_INCOMPATIBLE).\n` +
        `  Construeix els APK en aquesta màquina, amb el keystore ~/.android/debug.keystore (el de sempre).`);
    }
    return { abi, name, file, sha256, sizeBytes: buf.length };
  });
  const repo = execFileSync('gh', ['repo', 'view', '--json', 'nameWithOwner', '-q', '.nameWithOwner'], { cwd: root, encoding: 'utf8' }).trim();
  const sec = lib.changelogSection(read(lib.FILES.changelog), value);
  if (vents && a.name !== value + '-vents') fail('Engine tag must match Android version');
  const modules = vents ? stageModules(dir, a, apks) : {};
  const manifest = lib.androidManifest({
    ...modules,
    versionName: a.name, versionCode: a.code,
    changelog: sec ? lib.changelogTitle(sec.heading) : '',
    baseUrl: `https://github.com/${repo}/releases/download/v${value}/`,
    apks,
  });
  const manifestName = vents ? 'gregal-vents-version.json' : 'gregal-android-version.json';
  const manifestFile = path.join(dir, manifestName);
  fs.writeFileSync(manifestFile, JSON.stringify(manifest, null, 2) + '\n');
  return { dir, a, apks, manifestName, manifestFile,
    files: [...apks, ...(vents ? [modules.client, ...modules.engines] : []), { name: manifestName, file: manifestFile, sha256: sha256File(manifestFile) }] };
}

async function buildCliLocal(value) {
  console.log('cli: compilant els sis binaris Go en paral·lel…');
  await runAsync('sh', ['build.sh', 'v' + value], { cwd: root, env: toolEnv() });
  return path.join(root, 'dist');
}

async function buildDesktopLocal(value) {
  const desktop = path.join(root, 'desktop');
  const env = toolEnv({ CSC_IDENTITY_AUTO_DISCOVERY: 'false' });
  const lock = path.join(desktop, 'package-lock.json');
  const installed = path.join(desktop, 'node_modules', '.package-lock.json');
  const needsInstall = !fs.existsSync(path.join(desktop, 'node_modules', '.bin', 'electron-builder')) ||
    !fs.existsSync(installed) || fs.statSync(installed).mtimeMs < fs.statSync(lock).mtimeMs;
  if (needsInstall) {
    console.log('desktop: npm ci…');
    await runAsync('npm', ['ci'], { cwd: desktop, env });
  }
  await runAsync(process.execPath, ['node_modules/electron/install.js'], { cwd: desktop, env });
  const outDir = path.join(root, 'output', 'desktop-' + value);
  fs.rmSync(outDir, { recursive: true, force: true });
  console.log('desktop: construint instal·lador, portable i latest.yml…');
  await runAsync('npm', ['run', 'dist-win', '--', '--config.directories.output=' + path.relative(desktop, outDir)], { cwd: desktop, env });
  await runAsync(process.execPath, ['desktop/verify-release.js', path.relative(root, outDir)], { cwd: root, env });
  return outDir;
}

async function buildAndroidLocal(value) {
  const g = androidGradle(true);
  console.log('android: testant i compilant els APK de Vents…');
  await runAsync(g.gradle, g.args, { cwd: g.android, env: toolEnv() });
  return stageAndroid(value, true);
}

function releaseTitle(value) {
  const sec = lib.changelogSection(read(lib.FILES.changelog), value);
  const t = sec ? lib.changelogTitle(sec.heading) : '';
  return 'Gregal v' + value + (t ? ' — ' + t : '');
}

function releaseExists(repo, tag) {
  try {
    execFileSync('gh', ['release', 'view', tag, '--repo', repo, '--json', 'tagName'], { cwd: root, stdio: 'ignore' });
    return true;
  } catch { return false; }
}

async function localRelease(value, publish, dryRun = false) {
  if (!lib.SEMVER.test(value || '')) fail('usage: release.cjs local X.Y.Z [--publish] [--dry-run]');
  const problems = lib.checkConsistency(loadAll());
  if (problems.length) fail('inconsistent release metadata:\n  - ' + problems.join('\n  - '));
  const stage = path.join(root, 'output', 'release-' + value);
  fs.rmSync(stage, { recursive: true, force: true });
  fs.mkdirSync(stage, { recursive: true });
  const started = Date.now();
  console.log(`release local v${value}: CLI, escriptori i APK en paral·lel…`);
  const results = await Promise.allSettled([
    buildCliLocal(value),
    buildDesktopLocal(value),
    buildAndroidLocal(value),
  ]);
  const bad = results.find(r => r.status === 'rejected');
  if (bad) fail('ha fallat una compilació: ' + bad.reason.message);
  const dist = results[0].value;
  const desktopOut = results[1].value;
  for (const name of fs.readdirSync(dist)) {
    if (!name.startsWith('gregal-') || /SHA256SUMS|\.asc$/.test(name)) continue;
    fs.copyFileSync(path.join(dist, name), path.join(stage, name));
  }
  const deskFiles = fs.readdirSync(desktopOut).filter(n => /\.exe$|^latest\.yml$|\.blockmap$/.test(n));
  if (deskFiles.length < 4) fail('el build d\'escriptori ha produït pocs fitxers: ' + deskFiles.join(', '));
  for (const name of deskFiles) fs.copyFileSync(path.join(desktopOut, name), path.join(stage, name));
  const names = fs.readdirSync(stage).filter(n => n !== 'SHA256SUMS.txt' && !n.startsWith('.')).sort();
  if (names.length < 14) fail('falten fitxers a la release: ' + names.join(', '));
  fs.writeFileSync(path.join(stage, 'SHA256SUMS.txt'),
    names.map(n => `${sha256File(path.join(stage, n))}  ${n}`).join('\n') + '\n');
  const repo = execFileSync('gh', ['repo', 'view', '--json', 'nameWithOwner', '-q', '.nameWithOwner'], { cwd: root, encoding: 'utf8' }).trim();
  const tag = 'v' + value;
  if (dryRun) {
    console.log(`dry-run: ${names.length} assets preparats a ${stage}`);
    console.log(names.concat('SHA256SUMS.txt').join('\n'));
    return;
  }
  if (releaseExists(repo, tag)) fail(`la release ${tag} ja existeix; els assets publicats no es reemplacen`);
  const notesFile = path.join(root, 'output', 'notes-' + value + '.md');
  fs.writeFileSync(notesFile, lib.releaseNotes(read(lib.FILES.changelog), value));
  const files = names.concat('SHA256SUMS.txt').map(n => path.join(stage, n));
  console.log(`release: creant el draft ${tag} amb ${files.length} assets…`);
  execFileSync('gh', ['release', 'create', tag, '--repo', repo, '--verify-tag', '--draft',
    '--title', releaseTitle(value), '--notes-file', notesFile, ...files], { cwd: root, stdio: 'inherit' });
  if (publish) {
    execFileSync('gh', ['release', 'edit', tag, '--repo', repo, '--draft=false', '--latest'], { cwd: root, stdio: 'inherit' });
  }
  const secs = ((Date.now() - started) / 1000).toFixed(1);
  console.log(`release v${value} ${publish ? 'publicada com a latest' : 'creada com a draft'} en ${secs} s`);
  console.log(`https://github.com/${repo}/releases/tag/${tag}`);
}

const [cmd, value] = process.argv.slice(2);

if (cmd === 'check') {
  const problems = lib.checkConsistency(loadAll());
  if (problems.length) fail('inconsistent release metadata:\n  - ' + problems.join('\n  - '));
  console.log('release metadata OK: v' + lib.mainVersion(read(lib.FILES.main)));
} else if (cmd === 'bump') {
  const files = loadAll();
  let out;
  try {
    out = lib.bump(files, { version: value, title: arg('--title'), date: new Date().toISOString().slice(0, 10), android: arg('--android') });
  } catch (e) { fail(e.message); }
  for (const [k, rel] of Object.entries(lib.FILES)) if (out[k] !== files[k]) { write(rel, out[k]); console.log('updated ' + rel); }
  const problems = lib.checkConsistency(out);
  if (problems.length) fail('bump left inconsistencies:\n  - ' + problems.join('\n  - '));
  console.log(`\nNext: open a PR with these changes, merge it, then tag:\n  git tag -a v${value} -m "Gregal v${value}" && git push origin v${value}\nThen run node scripts/release.cjs local X.Y.Z [--publish] to build and publish the release locally.`);
} else if (cmd === 'notes') {
  try { process.stdout.write(lib.releaseNotes(read(lib.FILES.changelog), value) + '\n'); } catch (e) { fail(e.message); }
} else if (cmd === 'title') {
  const sec = lib.changelogSection(read(lib.FILES.changelog), value || '');
  const t = sec ? lib.changelogTitle(sec.heading) : '';
  process.stdout.write('Gregal v' + value + (t ? ' — ' + t : '') + '\n');
} else if (cmd === 'stage-vents') {
  if (!lib.SEMVER.test(value)) fail('Invalid release version');
  console.log(stageAndroid(value, true).dir);
} else if (cmd === 'apk') {
  if (!lib.SEMVER.test(value || '')) fail('usage: release.cjs apk X.Y.Z');
  const vents = process.argv.includes('--vents');
  const g = androidGradle(vents);
  const a = (vents ? lib.ventsVersion : lib.androidVersion)(read(lib.FILES.android));
  if (!a.name || !a.code) fail('could not read the ' + (vents ? 'Vents ' : '') + 'Android version from ' + lib.FILES.android);
  console.log(`building Android ${a.name} (${a.code})…`);
  execFileSync(g.gradle, g.args, { cwd: g.android, stdio: 'inherit', shell: process.platform === 'win32' });
  const staged = stageAndroid(value, vents);
  const repo = execFileSync('gh', ['repo', 'view', '--json', 'nameWithOwner', '-q', '.nameWithOwner'], { cwd: root, encoding: 'utf8' }).trim();
  const tag = 'v' + value;
  const draft = waitForDraft(tag, repo);
  const pending = lib.pendingAndroidAssets(draft, tag, staged.files);
  if (pending.length) {
    execFileSync('gh', ['release', 'upload', tag, '--repo', repo, ...pending.map(x => x.file)], { cwd: root, stdio: 'inherit' });
  }
  console.log(`attached ${staged.apks.length} APKs and ${staged.manifestName} to v${value}`);
} else if (cmd === 'local') {
  localRelease(value, process.argv.includes('--publish'), process.argv.includes('--dry-run')).catch(e => fail(e.message));
} else if (cmd === 'cert') {
  const apk = process.argv[3];
  if (!apk) fail('usage: release.cjs cert <apk>');
  const c = apkCertSha256(apk);
  if (!c) fail('no s\'ha pogut llegir la signatura de ' + apk);
  console.log(c + (c === EXPECTED_CERT_SHA256 ? '  (la clau de sempre)' : '  (NO és la clau de sempre: aquest APK no es pot publicar)'));
} else {
  fail('usage: release.cjs check | bump X.Y.Z --title "..." [--android A.B.C] | notes X.Y.Z | title X.Y.Z | apk X.Y.Z [--vents] | local X.Y.Z [--publish] | cert <apk>');
}
