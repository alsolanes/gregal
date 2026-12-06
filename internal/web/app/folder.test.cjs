// On treballa la sessió (folder.js): nom de la carpeta, worktree i el text
// del botó «Obre a…» segons el sistema; i que les peces hi siguin.
const assert = require('node:assert/strict');
const path = require('node:path');
const test = require('node:test');
const { folderName, folderInfo, worktreeLabel, shortParent } = require('./folder.js');

test('short parent: drive or root and the two folders above the name', () => {
  assert.equal(shortParent('C:\\Users\\ana\\feina\\clients\\acme\\web'), 'C:\\…\\clients\\acme');
  assert.equal(shortParent('C:\\dev\\gregal'), 'C:\\dev');
  assert.equal(shortParent('C:\\gregal'), 'C:\\');
  assert.equal(shortParent('/home/ana/projects/web'), '/…/ana/projects');
  assert.equal(shortParent('/srv/app'), '/srv');
  assert.equal(shortParent('/app'), '/');
  assert.equal(shortParent('proj'), '');
  assert.equal(shortParent(''), '');
  assert.equal(shortParent(null), '');
});

const tEN = k => ({ 'folder.worktree': 'Worktree: {name} (from {repo})' }[k] || '');
const tCA = k => ({ 'folder.worktree': 'Worktree: {name} (de {repo})' }[k] || '');

test('folder name is the last path segment on Windows and POSIX', () => {
  assert.equal(folderName('C:\\dev\\gregal'), 'gregal');
  assert.equal(folderName('C:\\dev\\gregal\\'), 'gregal');
  assert.equal(folderName('/home/ana/projects/web/'), 'web');
  assert.equal(folderName('C:\\'), 'C:\\');
  assert.equal(folderName('/'), '/');
  assert.equal(folderName(''), '');
  assert.equal(folderName(null), '');
});

test('folder info: git, branch and worktree from /api/state', () => {
  const plain = folderInfo({ cwd: 'C:\\dev\\gregal', branch: 'main', git: true });
  assert.deepEqual(plain, { path: 'C:\\dev\\gregal', name: 'gregal', branch: 'main', git: true, worktree: '', repoName: '', repoPath: '' });
  assert.equal(worktreeLabel(plain, tEN), '');
  const detached = folderInfo({ cwd: '/srv/app', branch: '', git: true });
  assert.equal(detached.git, true);
  assert.equal(detached.branch, '');
  assert.equal(folderInfo({ cwd: '/tmp/notes', branch: '' }).git, false);
  // Sense git al servidor antic però amb branca: és git.
  assert.equal(folderInfo({ cwd: '/srv/app', branch: 'dev' }).git, true);
  const wt = folderInfo({ cwd: 'C:\\dev\\gregal\\.gregal\\worktrees\\feat-x', branch: 'gregal/feat-x', git: true, worktree: 'feat-x', worktree_repo: 'C:\\dev\\gregal' });
  assert.equal(wt.name, 'feat-x');
  assert.equal(wt.repoName, 'gregal');
  assert.equal(worktreeLabel(wt, tEN), 'Worktree: feat-x (from gregal)');
  assert.equal(worktreeLabel(wt, tCA), 'Worktree: feat-x (de gregal)');
  // Sense repo conegut, el nom tot sol.
  assert.equal(worktreeLabel(folderInfo({ cwd: '/x/.gregal/worktrees/a', worktree: 'a' }), tEN), 'Worktree: a');
  assert.deepEqual(folderInfo(null).path, '');
  assert.equal(folderInfo({ cwd: 42, project: 'p' }).name, 'p');
});


