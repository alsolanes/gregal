// Package only the native library from a verified, staged APK. No second application.
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const { execFileSync } = require('node:child_process');

module.exports = function buildEngine({ input, output, abi, version, tools, keystore }) {
  if (!['arm64-v8a', 'x86_64'].includes(abi)) throw Error('Unsupported engine ABI');
  const cwd = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-engine-'));
  const run = (bin, args) => execFileSync(bin, args, { cwd, windowsHide: true });
  const tool = name => path.join(tools, name + (process.platform === 'win32' ? '.exe' : ''));
  const sdkJar = path.resolve(tools, '../../platforms/android-36/android.jar');
  try {
    const lib = 'lib/' + abi + '/libgregal.so';
    run('jar', ['xf', input, lib]);
    fs.writeFileSync(path.join(cwd, 'AndroidManifest.xml'),
      '<manifest xmlns:android="http://schemas.android.com/apk/res/android" ' +
      'package="xyz.solanes.gregal.vents" split="config.gregal_engine" ' +
      'android:versionCode="' + version.code + '" android:versionName="' + version.name + '">' +
      '<uses-sdk android:minSdkVersion="26" android:targetSdkVersion="34"/>' +
      '<application android:hasCode="false" android:extractNativeLibs="true"/></manifest>');
    run(tool('aapt2'), ['link', '-I', sdkJar, '--manifest', 'AndroidManifest.xml', '-o', 'split.apk']);
    run('jar', ['uf', 'split.apk', lib]);
    run(tool('zipalign'), ['-f', '4', 'split.apk', 'aligned.apk']);
    run('java', ['-jar', path.join(tools, 'lib/apksigner.jar'), 'sign', '--ks', keystore,
      '--ks-key-alias', 'androiddebugkey', '--ks-pass', 'pass:android', '--v4-signing-enabled', 'false',
      '--out', output, 'aligned.apk']);
  } finally {
    fs.rmSync(cwd, { recursive: true, force: true });
  }
};
