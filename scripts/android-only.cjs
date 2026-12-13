const { execFileSync } = require('node:child_process');
const assert = require('node:assert/strict');

function versionOnly(file, before, after) {
  if (file === 'main.go') {
    const normalize = text => text.replace(/^var version = "v\d+\.\d+\.\d+"$/m, 'var version = "v"');
    return normalize(before) === normalize(after);
  }
  if (!['desktop/package.json', 'desktop/package-lock.json'].includes(file)) return false;
  const normalize = text => {
    const data = JSON.parse(text);
    delete data.version;
    if (file.endsWith('package-lock.json')) delete data.packages[''].version;
    return data;
  };
  return require('node:util').isDeepStrictEqual(normalize(before), normalize(after));
}

function androidOnly(base, head) {
  const git = (...args) => execFileSync('git', args, { encoding: 'utf8' });
  const files = git('diff', '--name-only', '--no-renames', '-z', base, head).split('\0').filter(Boolean);
  return files.some(f => f.startsWith('android/')) && files.every(f => {
    if (f.startsWith('android/') || f === 'CHANGELOG.md') return true;
    if (!['main.go', 'desktop/package.json', 'desktop/package-lock.json'].includes(f)) return false;
    try {
      return versionOnly(f, git('show', base + ':' + f), git('show', head + ':' + f));
    } catch {
      return false;
    }
  });
}

if (require.main === module) {
  assert.match(process.argv[2], /^[a-f0-9]{40}$/);
  console.log('android_only=' + androidOnly(process.argv[2], 'HEAD'));
}
module.exports = { androidOnly, versionOnly };
