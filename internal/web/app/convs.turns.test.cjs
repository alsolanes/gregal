const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

async function loadTurns() {
  const source = fs.readFileSync(path.join(__dirname, 'convs.js'), 'utf8');
  const context = vm.createContext({ window: {} });
  const mod = new vm.SourceTextModule(source, { context, identifier: 'convs.js' });
  await mod.link(() => { throw new Error('convs.js no hauria de tenir imports'); });
  await mod.evaluate();
  return mod.namespace.transcriptTurns;
}

const call = name => ({ id: name, function: { name, arguments: '{}' } });

test('un torn amb eines és un sol bloc i la resposta final queda fora', async () => {
  const turns = await loadTurns();
  const t = [
    { role: 'user', content: 'arregla-ho' },
    { role: 'assistant', content: 'Miro el fitxer.', tool_calls: [call('read')] },
    { role: 'tool', tool_call_id: 'read', content: 'x' },
    { role: 'assistant', content: 'Ara verifico.' },
    { role: 'assistant', content: '', tool_calls: [call('bash')] },
    { role: 'tool', tool_call_id: 'bash', content: 'ok' },
    { role: 'assistant', content: 'Fet.' },
  ];
  const r = turns(t);
  assert.deepEqual([...r.inGroup].sort(), [1, 2, 3, 4, 5]);
  assert.deepEqual([...r.finals], [6]);
  assert.equal(r.unfinished.size, 0);
});

test('un torn aturat sense resposta es marca com a inacabat', async () => {
  const turns = await loadTurns();
  const t = [
    { role: 'user', content: 'a' },
    { role: 'assistant', content: 'Els tests passen.' },
    { role: 'assistant', content: '', tool_calls: [call('bash')] },
    { role: 'tool', tool_call_id: 'bash', content: 'Torn interromput' },
    { role: 'user', content: 'b' },
    { role: 'assistant', content: 'Hola.' },
  ];
  const r = turns(t);
  assert.deepEqual([...r.inGroup].sort(), [1, 2, 3]);
  assert.deepEqual([...r.unfinished], [3]);
  // Un torn només de text no fa bloc: la resposta és la final.
  assert.deepEqual([...r.finals], [5]);
});

test('tolera entrades buides o estranyes', async () => {
  const turns = await loadTurns();
  const r = turns(null);
  assert.equal(r.inGroup.size + r.finals.size + r.unfinished.size, 0);
  assert.doesNotThrow(() => turns([null, { role: 'assistant' }, 3]));
});
