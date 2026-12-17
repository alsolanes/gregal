const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');

test('Tab cycles Ask, Plan and Act and returns from an unknown mode to Ask', () => {
  const window = {};
  vm.runInNewContext(fs.readFileSync(__dirname + '/app/mode-cycle.js', 'utf8'), { window });
  const next = window.gregalModeCycle.next;
  assert.equal(next('chat'), 'plan');
  assert.equal(next('plan'), 'act');
  assert.equal(next('act'), 'chat');
  assert.equal(next('goal'), 'chat');
});

test('the mode picker and special-mode chip follow the session mode', () => {
  const source = (fs.readFileSync(__dirname + '/index.html', 'utf8') + '\n' + fs.readFileSync(__dirname + '/app/main.js', 'utf8'));
  const start = source.indexOf('function paintMode(mode)');
  const end = source.indexOf('// El menú de permisos', start);
  assert.ok(start >= 0 && end > start);
  const uiStart = source.indexOf('const uiMode = ');
  const uiEnd = source.indexOf('\n', uiStart);
  assert.ok(uiStart >= 0);
  const chip = {hidden:true, dataset:{}};
  const label = {textContent:''};
  const picker = {value:''};
  const context = {
    $:id => ({modePicker:picker, modeChip:chip, modeChipLabel:label})[id], gregalT:key => key};
  vm.createContext(context);
  vm.runInContext(source.slice(uiStart, uiEnd) + '\n' + source.slice(start,end) + '\nthis.uiMode = uiMode;', context);
  const want = {code:'act', autonomous:'act', debug:'act', chat:'chat', inspect:'chat', plan:'plan', goal:'plan'};
  for (const [mode, value] of Object.entries(want)) {
    context.paintMode(mode);
    const special = ['goal','debug'].includes(mode);
    assert.equal(chip.hidden, !special, mode);
    assert.equal(picker.value, value, mode);
  }
});

