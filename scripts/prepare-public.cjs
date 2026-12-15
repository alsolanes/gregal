// Export tracked source without Git metadata or local runtime data.
const fs = require('node:fs');
const path = require('node:path');
const { execFileSync } = require('node:child_process');
const root = path.resolve(__dirname, '..');
const destination = path.join(root, 'public-release');
if (fs.existsSync(destination)) throw new Error('public-release already exists; review or move it before exporting again');
const tracked = execFileSync('git', ['ls-files', '-z'], { cwd: root }).toString().split('\0').filter(Boolean);
// Fitxers executables segons git (100755): a Windows el mode del sistema
// no porta el bit +x i l'export el perdria; a Linux la comprovació
// fork/exec (p. ex. examples/mcp-eco.py) fallaria amb permission denied.
const executable = new Set();
try {
  const index = execFileSync('git', ['ls-files', '-s', '-z'], { cwd: root }).toString().split('\0').filter(Boolean);
  for (const line of index) {
    const m = /^(100755) [0-9a-f]+ \d+\t(.*)$/.exec(line);
    if (m) executable.add(m[2]);
  }
} catch { /* sense índex git: cap +x a preservar */ }
// Internal planning notes and design captures can contain real workspace data.
// Never copy untracked files, even when an older release included them.
const excluded = /^(?:\.(?:playwright-cli|hermes|claude)\/|docs\/(?:plans|design|mockups)\/|docs\/android-gregal-direccio\.ca\.md$|output\/|public-release\/)/;
for (const file of tracked) {
  if (excluded.test(file)) continue;
  if (/(?:^|\/)(?:__pycache__|\.venv|\.gregal|\.hermes|\.claude|\.playwright-cli)(?:\/|$)|\.(?:pyc|pyo)$/.test(file)) continue;
  const source = path.join(root, file);
  if (!fs.existsSync(source)) throw new Error(`Missing release file: ${file}`);
  if (fs.lstatSync(source).isSymbolicLink()) throw new Error(`Review symlink before publishing: ${file}`);
  // Export reviewed source byte-for-byte; fail the audit rather than rewrite leaks.
  const content = fs.readFileSync(source);
  const target = path.join(destination, file);
  fs.mkdirSync(path.dirname(target), { recursive: true });
  fs.writeFileSync(target, content, { mode: fs.statSync(source).mode });
  if (executable.has(file)) {
    try { fs.chmodSync(target, 0o755); } catch { /* Windows: ho fixa update-index en publicar */ }
  }
}
execFileSync(process.execPath, [path.join(root, 'scripts/audit-public.cjs'), destination], { stdio: 'inherit' });
console.log('Public candidate exported to public-release. Review docs/open-source-audit.md before publishing.');
