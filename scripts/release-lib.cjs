// Release helpers: one place that knows where every version lives and how
// the changelog is laid out. Pure functions over file contents, so the tests
// (release.test.cjs) and the CLI (release.cjs) share exactly the same rules.
'use strict';

const SEMVER = /^\d+\.\d+\.\d+$/;

// Every file that carries the product version. The VS Code extension and the
// Android app have their own version lines on purpose (see docs/release.md).
// Gregal Jocs has its own repository and versions (alsolanes/gregal-jocs).
const FILES = {
  main: 'main.go',
  desktop: 'desktop/package.json',
  lock: 'desktop/package-lock.json',
  changelog: 'CHANGELOG.md',
  android: 'android/app/build.gradle.kts',
};

function mainVersion(src) {
  const m = /var version = "v(\d+\.\d+\.\d+)"/.exec(src);
  return m ? m[1] : '';
}

function packageVersion(src) {
  try { return JSON.parse(src).version || ''; } catch { return ''; }
}

// package-lock.json repeats the version at the root and in packages[""].
function lockVersions(src) {
  try {
    const j = JSON.parse(src);
    return [j.version || '', (j.packages && j.packages[''] && j.packages[''].version) || ''];
  } catch { return ['', '']; }
}

// La línia de versió pot ser plana (`versionName = "0.9.9"`) o condicional per
// a la variant de proves (`versionName = if (project.hasProperty("x")) "0.9.9-preview" else "0.9.9"`).
// El que compta per a la release és el valor de producció: el que va després
// d'`else`. Amb els patrons antics, la forma condicional no casava i el bump
// deixava l'Android a la versió vella sense dir-ho.
const PROD_NAME = /versionName\s*=\s*(?:[^\n]*?\belse\s+)?"([^"]+)"/;
const PROD_CODE = /versionCode\s*=\s*(?:[^\n]*?\belse\s+)?(\d+)/;

function androidVersion(src) {
  const name = PROD_NAME.exec(src);
  const code = PROD_CODE.exec(src);
  return { name: name ? name[1] : '', code: code ? Number(code[1]) : 0 };
}

// Sections are "## vX.Y.Z - YYYY-MM-DD - Title" (title optional) plus one
// "## Unreleased" at the top.
function changelogSection(src, version) {
  const lines = src.split(/\r?\n/);
  const head = version === 'Unreleased'
    ? l => /^## Unreleased\s*$/.test(l)
    : l => l.startsWith('## v' + version + ' ') || l === '## v' + version;
  const start = lines.findIndex(head);
  if (start < 0) return null;
  let end = lines.findIndex((l, i) => i > start && /^## /.test(l));
  if (end < 0) end = lines.length;
  return { heading: lines[start], body: lines.slice(start + 1, end).join('\n').trim() };
}

function changelogTitle(heading) {
  const m = /^## v\d+\.\d+\.\d+ - \d{4}-\d{2}-\d{2}(?: - (.+))?$/.exec(heading || '');
  return m && m[1] ? m[1].trim() : '';
}

// Problems that would make a release inconsistent. Empty array = fine.
function checkConsistency(files) {
  const problems = [];
  const v = mainVersion(files.main);
  if (!SEMVER.test(v)) problems.push(`${FILES.main}: no "var version = \\"vX.Y.Z\\"" line`);
  const d = packageVersion(files.desktop);
  if (d !== v) problems.push(`${FILES.desktop} is ${d || '?'} but ${FILES.main} is ${v || '?'}`);
  const [l1, l2] = lockVersions(files.lock);
  if (l1 !== v || l2 !== v) problems.push(`${FILES.lock} is ${l1 || '?'}/${l2 || '?'} but ${FILES.main} is ${v || '?'}`);
  if (!changelogSection(files.changelog, 'Unreleased')) problems.push(`${FILES.changelog}: missing "## Unreleased" section`);
  if (v && !changelogSection(files.changelog, v)) problems.push(`${FILES.changelog}: missing "## v${v} - YYYY-MM-DD - Title" section`);
  const vents = ventsVersion(files.android).name;
  if (vents && vents !== `${v}-vents`) problems.push(`${FILES.android}: Gregal Vents is ${vents} but ${FILES.main} is ${v}`);
  return problems;
}

// Returns the new file contents for a release bump. Throws with a readable
// message when the request doesn't make sense.
function bump(files, { version, title, date, android }) {
  if (!SEMVER.test(version || '')) throw new Error(`version must look like 1.2.3, got "${version}"`);
  const current = mainVersion(files.main);
  if (current === version) throw new Error(`already at ${version}`);
  const unreleased = changelogSection(files.changelog, 'Unreleased');
  if (!unreleased) throw new Error('CHANGELOG.md has no "## Unreleased" section');
  if (!unreleased.body) throw new Error('CHANGELOG.md "## Unreleased" is empty: write what changed first');
  if (changelogSection(files.changelog, version)) throw new Error(`CHANGELOG.md already has a v${version} section`);
  if (!title || !title.trim()) throw new Error('a short release title is required (--title "...")');
  const out = { ...files };
  out.main = files.main.replace(/var version = "v\d+\.\d+\.\d+"/, `var version = "v${version}"`);
  const desk = JSON.parse(files.desktop);
  out.desktop = files.desktop.replace(`"version": "${desk.version}"`, `"version": "${version}"`);
  // Only the two root entries of the lock file are ours; dependencies keep theirs.
  const lock = JSON.parse(files.lock);
  lock.version = version;
  if (lock.packages && lock.packages['']) lock.packages[''].version = version;
  const eol = files.lock.includes('\r\n') ? '\r\n' : '\n';
  out.lock = JSON.stringify(lock, null, 2).replace(/\n/g, eol) + eol;
  out.changelog = files.changelog.replace(/^## Unreleased[ \t]*\r?$/m,
    `## Unreleased\n\n## v${version} - ${date} - ${title.trim()}`);
  if (android) {
    if (!SEMVER.test(android)) throw new Error(`--android must look like 0.9.9, got "${android}"`);
    const a = androidVersion(files.android);
    out.android = files.android
      .replace(/versionName(\s*=\s*)((?:[^\n]*?\belse\s+)?)"[^"]+"/,
        (_m, eq, pre) => `versionName${eq}${pre}"${android}"`)
      .replace(/versionCode(\s*=\s*)((?:[^\n]*?\belse\s+)?)\d+/,
        (_m, eq, pre) => `versionCode${eq}${pre}${a.code + 1}`);
  }
  // Gregal Vents follows the release number; the same code would hide the
  // update from every phone.
  out.android = out.android
    .replace(VENTS_NAME, (line, name) => line.replace(`"${name}"`, `"${version}-vents"`))
    .replace(VENTS_CODE, (line, code) => line.slice(0, -code.length) + (Number(code) + 1));
  return out;
}

// Release notes for GitHub: the changelog section plus the download list.
function releaseNotes(changelog, version) {
  const s = changelogSection(changelog, version);
  if (!s || !s.body) throw new Error(`CHANGELOG.md has no notes for v${version}`);
  const title = changelogTitle(s.heading);
  return [
    title ? `## ${title}` : '', '', s.body, '',
    '## Downloads', '',
    // Només el que el flux local publica de debò: abans s'hi anunciaven els
    // binaris de la CLI i l'APK normal, que des de la v1.13.1 no hi són.
    `- **Gregal-Setup-${version}-x64.exe**: Windows installer with automatic updates.`,
    `- **Gregal-Portable-${version}-x64.exe**: portable Windows app (no automatic updates).`,
    '- **gregal-vents-version.json**: update manifest for the Gregal Vents Android app (its APKs are attached to the release that introduced them).',
    '- **SHA256SUMS.txt**: checksums of the Windows packages. Installer updates use the included latest.yml and blockmap.',
    '',
    'Windows packages are unsigned: if SmartScreen stops the installer, choose More info → Run anyway.',
  ].join('\n').replace(/^\n+/, '');
}

// The Android APKs attached to a release: AGP's per-ABI splits plus the
// universal APK. The universal one keeps the old name, so older apps (and
// people who don't know their phone's ABI) still get a working file.
const ANDROID_APKS = [
  { abi: null },
  { abi: 'arm64-v8a' },
  { abi: 'x86_64' },
];

// Gradle ja deixa els APK amb el nom i la versió de l'app (build.gradle.kts), així
// que aquí no hi ha noms fixos: es calcula el mateix nom a partir de la versió.
function androidApkFrom(versionName, abi, vents = false) {
  const base = vents
    ? `Gregal-Vents-${versionName.replace(/-vents$/, '')}`
    : `Gregal-Android-${versionName}`;
  return `${base}${abi ? '-' + abi : ''}.apk`;
}

function androidApkName(versionName, abi) {
  return `Gregal-Android-${versionName}${abi ? '-' + abi : ''}.apk`;
}

// Gregal Vents is the same app built with -Pgregal.plotsPreview: its version
// is the first branch of the "if" in build.gradle.kts ("1.35.0-vents"), its
// APKs are Gregal-Vents-1.35.0[-abi].apk and its updater reads
// gregal-vents-version.json from the latest published release.
const VENTS_NAME = /versionName\s*=\s*if\s*\(project\.hasProperty\("gregal\.plotsPreview"\)\)\s*"([^"]+)"/;
const VENTS_CODE = /versionCode\s*=\s*if\s*\(project\.hasProperty\("gregal\.plotsPreview"\)\)\s*(\d+)/;
function ventsVersion(src) {
  const name = VENTS_NAME.exec(src);
  const code = VENTS_CODE.exec(src);
  return { name: name ? name[1] : '', code: code ? Number(code[1]) : 0 };
}
function ventsApkName(versionName, abi) {
  return `Gregal-Vents-${versionName.replace(/-vents$/, '')}${abi ? '-' + abi : ''}.apk`;
}

// The signed gesture-test package has the same filenames and keystore as
// production. Reject it, missing splits and stale outputs before staging.
function checkApkBuild(metadata, version, vents) {
  const packageName = vents ? 'xyz.solanes.gregal.vents' : 'xyz.solanes.gregal';
  if (metadata.applicationId !== packageName || metadata.variantName !== 'release') {
    throw new Error('expected a release build of ' + packageName);
  }
  if (!Array.isArray(metadata.elements) || metadata.elements.length !== ANDROID_APKS.length) {
    throw new Error('expected all ABI splits and the universal APK');
  }
  for (const { abi } of ANDROID_APKS) {
    const name = androidApkFrom(version.name, abi, vents);
    const apk = metadata.elements.find(e => e.outputFile === name);
    const filters = apk?.filters;
    const correctABI = Array.isArray(filters) && (abi
      ? filters.length === 1 && filters[0].filterType === 'ABI' && filters[0].value === abi
      : filters.length === 0);
    if (!correctABI || apk.versionName !== version.name || apk.versionCode !== version.code) {
      throw new Error('wrong APK version or ABI for ' + name);
    }
  }
}

// An interrupted upload may be resumed only with byte-identical assets.
function pendingAndroidAssets(release, tag, assets) {
  if (release.tagName !== tag || release.isDraft !== true) throw new Error('expected draft ' + tag);
  return assets.filter(asset => {
    const existing = release.assets.find(item => item.name === asset.name);
    if (!existing) return true;
    if (existing.digest !== 'sha256:' + asset.sha256) {
      throw new Error('refusing to replace ' + asset.name);
    }
    return false;
  });
}

// The in-app updater's manifest (gregal-android-version.json). The top-level
// downloadUrl/sha256/sizeBytes describe the universal APK, which is what
// apps from before the splits read; "apks" has one entry per ABI and the
// app picks the first of Build.SUPPORTED_ABIS listed there.
// apks: [{ abi, name, sha256, sizeBytes }], baseUrl ends with "/".
function androidManifest({ versionName, versionCode, changelog, baseUrl, apks, client, engines }) {
  const entry = a => ({ downloadUrl: baseUrl + a.name, sha256: a.sha256, sizeBytes: a.sizeBytes });
  const universal = apks.find(a => !a.abi);
  if (!universal) throw new Error('the universal APK is missing');
  const perAbi = {};
  for (const a of apks) if (a.abi) perAbi[a.abi] = entry(a);
  const result = { versionCode, versionName, changelog: changelog || '', ...entry(universal), apks: perAbi };
  if (client || engines) {
    if (!client || !engines || !ANDROID_APKS.every(({ abi }) => !abi || engines.some(a => a.abi === abi))) {
      throw Error('Missing client or engine');
    }
    result.client = entry(client);
    result.engines = Object.fromEntries(engines.map(a => [a.abi, entry(a)]));
  }
  return result;
}

module.exports = { ANDROID_APKS, androidApkFrom, androidApkName, ventsVersion, ventsApkName, androidManifest, checkApkBuild, pendingAndroidAssets, FILES, SEMVER, mainVersion, packageVersion, lockVersions, androidVersion, changelogSection, changelogTitle, checkConsistency, bump, releaseNotes };
