// node scripts/preview-isolated.cjs [port]
// La previsualització no ha de carregar ni els treballs ni les claus del perfil local.
const fs = require('node:fs');
const path = require('node:path');
const os = require('node:os');
const { spawnSync } = require('node:child_process');

const port = Number(process.argv[2] || 18655);
if (!Number.isInteger(port) || port < 1 || port > 65535) throw new Error('Port no vàlid');
const home = fs.mkdtempSync(path.join(os.tmpdir(), 'gregal-preview-'));
const exe = path.join(home, process.platform === 'win32' ? 'gregal.exe' : 'gregal');
const build = spawnSync('go', ['build', '-o', exe, '.'], {
  cwd: path.resolve(__dirname, '..'), stdio: 'inherit',
});
if (build.error) throw build.error;
if (build.status !== 0) process.exit(build.status || 1);

const env = { ...process.env, HOME: home, USERPROFILE: home,
  XDG_CONFIG_HOME: path.join(home, '.config'), GREGAL_DATA_DIR: path.join(home, 'data') };
for (const key of Object.keys(env)) {
  if (/API_KEY$|_TOKEN$|^GREGAL_(?!DATA_DIR$)/i.test(key)) delete env[key];
}
const cwd = path.join(home, 'project');
fs.mkdirSync(cwd);
console.log('Perfil temporal:', home);
const server = spawnSync(exe, ['--serve', '--port', String(port)], { cwd, env, stdio: 'inherit' });
if (server.error) throw server.error;
process.exitCode = server.status ?? 1;
