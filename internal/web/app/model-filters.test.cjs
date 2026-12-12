const test = require('node:test');
const assert = require('node:assert/strict');
const {filter, suggestUnlimited} = require('./model-filters.js');

const local = {prov:'Local', search:'local/team/qwen-4 qwen 4', caps:{vision:true,reasoning:true}};
const cloud = {prov:'Cloud', search:'cloud/team/qwen-4 qwen 4', caps:{reasoning:true}};
const rows = [cloud, local];

test('model search matches provider, nested ID and readable name in any order', () => {
  assert.deepEqual(filter(rows,' 4  LOCAL team/QWEN ', '', []), [local]);
  assert.deepEqual(filter(rows,'qwen', 'Cloud', []), [cloud]);
});

test('all selected capabilities are required, including inside a provider', () => {
  assert.deepEqual(filter(rows,'', '', ['vision','reasoning']), [local]);
  assert.deepEqual(filter(rows,'', 'Cloud', ['vision']), []);
  assert.deepEqual(filter(rows,'', '', []), rows);
});

test('a provider beyond the first two hundred results stays selectable', () => {
  const many = [...Array(250).fill(cloud),local];
  assert.deepEqual(filter(many,'', 'Local', []), [local]);
  assert.equal(filter(many,'', '', []).length,251);
});

test('autonomous mode only suggests chat, even on mixed local servers', () => {
  const data = {current:'paid/chat', unlimited:['local'], models:{local:['flux2-klein-4b','qwen-voice','team/model']},
    kinds:{'local/qwen-voice':'audio','local/team/model':'chat'}};
  assert.equal(suggestUnlimited(data), 'local/team/model');
  assert.equal(suggestUnlimited({...data,current:'local/team/model'}), undefined);
  data.kinds['local/team/model'] = 'image';
  assert.equal(suggestUnlimited(data), undefined);
  data.models.local.push('other', 'qwen4');
  assert.equal(suggestUnlimited(data), 'local/qwen4');
});
