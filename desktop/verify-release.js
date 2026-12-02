const fs = require('node:fs');
const path = require('node:path');
const crypto = require('node:crypto');
const { createRequire } = require('node:module');
const yaml = createRequire(require.resolve('electron-updater'))('js-yaml');

// edition: «gregal» (latest.yml, Gregal-Setup) o «jocs» (jocs.yml, Gregal-Jocs-Setup).
async function verifyRelease(directory, version = require('./package.json').version, edition = 'gregal') {
  const output = path.resolve(directory);
  const jocs = edition === 'jocs';
  const manifest = yaml.load(fs.readFileSync(path.join(output, jocs ? 'jocs.yml' : 'latest.yml'), 'utf8'));
  if (manifest?.version !== version) throw new Error('Update metadata version does not match the app');
  const prefix = jocs ? 'Gregal-Jocs' : 'Gregal';
  const installer = `${prefix}-Setup-${version}-x64.exe`;
  if (!Array.isArray(manifest.files) || !manifest.files.some(file => file.url === installer)) {
    throw new Error('Update metadata must reference the NSIS installer');
  }
  for (const file of manifest.files) {
    if (typeof file.url !== 'string' || path.basename(file.url) !== file.url || file.url.includes('\\') || file.url !== installer) {
      throw new Error('Update metadata contains an unexpected download path');
    }
    const artifact = path.join(output, file.url);
    const stat = fs.statSync(artifact);
    if (file.size !== stat.size) throw new Error('Update download size does not match the installer');
    const hash = crypto.createHash('sha512');
    for await (const chunk of fs.createReadStream(artifact)) hash.update(chunk);
    if (hash.digest('base64') !== file.sha512) throw new Error('Update checksum does not match the installer');
  }
  if (manifest.path && manifest.path !== installer) throw new Error('Legacy update path does not match the installer');
  if (manifest.sha512 && manifest.sha512 !== manifest.files.find(file => file.url === installer).sha512) {
    throw new Error('Legacy update checksum does not match the installer');
  }
  fs.accessSync(path.join(output, installer + '.blockmap'));
  fs.accessSync(path.join(output, `${prefix}-Portable-${version}-x64.exe`));
  // El backend empaquetat (si hi ha la carpeta desempaquetada): Gregal porta
  // gregal.exe, sense jocs. Gregal Jocs no en porta cap: el baixa en obrir-se
  // de la seva release (backend-download.js).
  const backend = path.join(output, 'win-unpacked', 'resources', 'backend');
  if (jocs) {
    if (fs.existsSync(backend)) throw new Error('Gregal Jocs must not package a backend (it downloads gregal-jocs on first start)');
  } else if (fs.existsSync(path.join(output, 'win-unpacked'))) {
    if (!fs.existsSync(path.join(backend, 'gregal.exe'))) throw new Error('The packaged backend must be gregal.exe');
    if (fs.existsSync(path.join(backend, 'gregal-jocs.exe'))) throw new Error('The packaged backend must not include gregal-jocs.exe');
  }
  const archive = path.join(output, 'win-unpacked', 'resources', 'app.asar');
  if (fs.existsSync(archive)) checkPackagedDependencies(archive);
  return { version, installer };
}

// Totes les dependències de producció han de ser dins l'app.asar. Construint
// amb node_modules enllaçat (junction) electron-builder només hi posava les
// directes: electron-updater sense builder-util-runtime, js-yaml... i
// l'actualització automàtica quedava «no disponible» a l'app instal·lada.
function checkPackagedDependencies(archive) {
  const asar = require('@electron/asar');
  const files = new Set(asar.listPackage(archive).map(f => f.replace(/\\/g, '/').replace(/^\//, '')));
  const read = file => JSON.parse(asar.extractFile(archive, file.split('/').join(path.sep)).toString('utf8'));
  const missing = [], seen = new Set();
  const visit = dir => {
    const pkg = read((dir ? dir + '/' : '') + 'package.json');
    for (const dep of Object.keys(pkg.dependencies || {})) {
      // La mateixa cerca que Node: node_modules del paquet i després dels pares.
      let found = '', at = dir;
      for (;;) {
        const candidate = (at ? at + '/' : '') + 'node_modules/' + dep;
        if (files.has(candidate + '/package.json')) { found = candidate; break; }
        if (!at) break;
        const i = at.lastIndexOf('/node_modules/');
        at = i >= 0 ? at.slice(0, i) : '';
      }
      if (!found) { missing.push(dep + ' (' + (pkg.name || 'app') + ')'); continue; }
      if (!seen.has(found)) { seen.add(found); visit(found); }
    }
  };
  visit('');
  if (missing.length) throw new Error('The packaged app is missing dependencies: ' + missing.join(', '));
}

module.exports = { verifyRelease, checkPackagedDependencies };
if (require.main === module) {
  verifyRelease(process.argv[2] || path.join(__dirname, 'dist'), undefined, process.argv.includes('--jocs') ? 'jocs' : 'gregal').then(result => {
    console.log(`Update metadata verified: ${result.installer}`);
  }).catch(error => { console.error(error.message); process.exitCode = 1; });
}
