'use strict';
const fs = require('node:fs');
const vm = require('node:vm');
const assert = require('node:assert/strict');
const test = require('node:test');
test('the review covers the whole skill and names the wind even with a leading URL', () => {
  const window = {};
  vm.runInNewContext(fs.readFileSync(require.resolve('./winds-approval.js'), 'utf8'), {window});
  const what = 'Desa la skill «informe» · Ada';
  const detail = 'https://example.org\n' + 'Següent pas\n'.repeat(1600);
  const a = window.gregalWindApproval({name:'skill',kind:'skill_save',what,detail}, ca => ca);
  assert.equal(a.preview.kind, 'skill');
  assert.equal(a.preview.main, what);
  assert.equal(a.preview.sub, detail);
  assert.equal(a.preview.brief, what);
});
