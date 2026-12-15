const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const pm = require('./vendor/prosemirror.min.js');
const { editor, commands, keys, style, align, current, image, imageName, imageFiles, imageAlt, toDoc, toMd } = require('./doc-view.js');

const DOC = {
  id: 'd1', version: 3,
  blocks: [
    { id: 'a', md: '# Pla', version: 1 },
    { id: 'b', md: '- primer\n- segon', version: 2 },
    { id: 'c', md: 'Tancament', version: 3 },
  ],
};

// fakeEdit fa de servidor de les rutes de blocs: apunta les crides i torna
// la resposta que toca, per defecte un 200.
function fakeEdit() {
  const e = {
    calls: [], next: [], errors: [],
    reply(r) { e.next.push(r); },
    async put(id, md, base) { e.calls.push(['put', id, md, base]); return e.take({ version: 9, block: { id, md, version: 9 } }); },
    async post(after, md) { e.calls.push(['post', after, md]); return e.take({ version: 9, blocks: [{ id: 'n' + e.calls.length, md, version: 9 }] }); },
    async del(id, base) { e.calls.push(['del', id, base]); return e.take({ version: 9 }); },
    take(body) { return e.next.shift() || { status: 200, body }; },
    error: m => e.errors.push(m),
  };
  return e;
}

const md = ed => toMd(ed.state.doc.content.content);
const ids = ed => { const out = []; ed.state.doc.forEach(n => out.push(n.attrs.id)); return out; };
// pos torna la posició just abans de text (o just després, amb after) dins del document.
function pos(ed, text, after = false) {
  let at = -1;
  ed.state.doc.descendants((n, p) => {
    if (at < 0 && n.isText && n.text.includes(text)) at = p + n.text.indexOf(text) + (after ? text.length : 0);
  });
  assert.ok(at >= 0, text + ' is in the document');
  return at;
}
const select = (ed, a, b = a) => ed.dispatch(ed.state.tr.setSelection(pm.TextSelection.create(ed.state.doc, a, b)));
const type = (ed, text, at) => { select(ed, at); ed.dispatch(ed.state.tr.insertText(text)); };
const block = (s, id = 'a') => ({ version: 1, blocks: [{ id, md: s, version: 1 }] });

test('a document with every basic style goes editor → markdown → editor unchanged', () => {
  const blocks = [
    { id: 'h1', md: '# Títol' }, { id: 'h2', md: '## Secció' }, { id: 'h3', md: '### Apartat' },
    { id: 'p', md: 'Un **negre**, *cursiva*, ++subratllat++, ~~ratllat~~, `codi` i [un enllaç](https://exemple.cat).' },
    { id: 'ul', md: '- u\n- dos' }, { id: 'ol', md: '1. a\n2. b' }, { id: 'q', md: '> cita' },
    { id: 'code', md: '```\nx = 1\n```' }, { id: 'hr', md: '---' },
  ];
  const doc = toDoc(blocks);
  assert.equal(doc.childCount, blocks.length, 'each block is one top-level node');
  const back = [];
  doc.forEach(n => back.push({ id: n.attrs.id, md: toMd([n]) }));
  assert.deepEqual(back, blocks);
  assert.ok(toDoc(back).eq(doc));
});


const ACTIONS = [
  ['bold', '**hola** món'], ['italic', '*hola* món'], ['underline', '++hola++ món'], ['strike', '~~hola~~ món'],
  ['code', '`hola` món'], ['h1', '# hola món'], ['h2', '## hola món'], ['h3', '### hola món'],
  ['bullets', '- hola món'], ['numbers', '1. hola món'], ['quote', '> hola món'], ['rule', 'hola món\n\n---'],
];
for (const [name, want] of ACTIONS) {
  test('toolbar action ' + name + ' writes ' + JSON.stringify(want), () => {
    const ed = editor(block('hola món'), fakeEdit());
    if (name === 'rule') select(ed, pos(ed, 'món', true));
    else select(ed, pos(ed, 'hola'), pos(ed, 'hola', true));
    assert.equal(ed.run(commands[name]), true);
    assert.equal(md(ed), want);
  });
}




const STYLE_ACTIONS = [
  ['color', '#c0392b', '[hola]{color=#c0392b} món'], ['bg', '#fff3a3', '[hola]{bg=#fff3a3} món'],
  ['font', 'Times New Roman', '[hola]{font="Times New Roman"} món'], ['size', '14', '[hola]{size=14} món'],
];
for (const [key, value, want] of STYLE_ACTIONS) {
  test('toolbar style ' + key + ' writes ' + JSON.stringify(want) + ' and shows its value', () => {
    const ed = editor(block('hola món'), fakeEdit());
    select(ed, pos(ed, 'hola'), pos(ed, 'hola', true));
    assert.equal(current(ed.state)[key], '');
    ed.run(style(key, value));
    assert.equal(md(ed), want);
    assert.equal(current(ed.state)[key], value);
    select(ed, pos(ed, 'món'), pos(ed, 'món', true));
    assert.equal(current(ed.state)[key], '', 'unstyled text shows the default');
  });
}



for (const [value, want] of [['center', '# hola\n{align=center}'], ['right', '# hola\n{align=right}'], ['justify', '# hola\n{align=justify}']]) {
  test('toolbar alignment ' + value + ' writes the 078 line after the heading and shows it', () => {
    const ed = editor(block('# hola'), fakeEdit());
    assert.equal(current(ed.state).align, 'left');
    ed.run(align(value));
    assert.equal(md(ed), want);
    assert.equal(current(ed.state).align, value);
  });
}








test('saving is debounced: a changed node is PUT once with its base_version, an untouched one is not', async t => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const ed = fakeEdit(), e = editor(DOC, ed);
  type(e, ' nou', pos(e, 'Tancament', true));
  type(e, '!', pos(e, 'Tancament nou', true));
  assert.deepEqual(ed.calls, [], 'nothing is sent while typing');
  t.mock.timers.tick(700);
  await new Promise(r => setImmediate(r));
  assert.deepEqual(ed.calls, [['put', 'c', 'Tancament nou!', 3]]);
  type(e, '?', pos(e, 'nou!', true));
  await e.flush();
  assert.deepEqual(ed.calls.at(-1), ['put', 'c', 'Tancament nou!?', 9], 'the next save starts from the saved version');
});

test('a new node is POSTed after its predecessor and keeps the id the server gives', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  select(e, pos(e, 'Pla', true));
  e.run(keys.Enter);
  e.dispatch(e.state.tr.insertText('Nou'));
  await e.flush();
  assert.deepEqual(ed.calls, [['post', 'a', 'Nou']]);
  assert.deepEqual(ids(e), ['a', 'n1', 'b', 'c']);
  e.dispatch(e.state.tr.insertText('!'));
  await e.flush();
  assert.deepEqual(ed.calls.at(-1), ['put', 'n1', 'Nou!', 9]);
});

test('Enter in the middle of a node splits it: the first half is PUT, the second POSTed after it', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  select(e, pos(e, 'ment'));
  e.run(keys.Enter);
  await e.flush();
  assert.deepEqual(ed.calls, [['put', 'c', 'Tanca', 3], ['post', 'c', 'ment']]);
});

test('a removed node is DELETEd, and an emptied one too', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  const r = e.state.doc.child(0).nodeSize;
  e.dispatch(e.state.tr.delete(0, r));
  await e.flush();
  assert.deepEqual(ed.calls, [['del', 'a', 1]]);
  select(e, pos(e, 'Tancament'), pos(e, 'Tancament', true));
  e.dispatch(e.state.tr.deleteSelection());
  await e.flush();
  assert.deepEqual(ed.calls.at(-1), ['del', 'c', 3]);
  assert.deepEqual(ids(e), ['b', null], 'the empty node stays to write in, as a new block');
});


test('a 409 keeps the person\'s text with the agent\'s version, until they keep theirs or take the agent\'s', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  type(e, ' meu', pos(e, 'Tancament', true));
  ed.reply({ status: 409, body: { error: 'changed', block: { id: 'c', md: 'Final de l\'agent', version: 7 } } });
  await e.flush();
  assert.equal(md(e).split('\n\n')[2], 'Tancament meu');
  assert.equal(e.conflicts.get('c').md, 'Final de l\'agent');
  type(e, '!', pos(e, 'meu', true));
  await e.flush();
  assert.equal(ed.calls.length, 1, 'a conflicted block is not saved on its own');
  await e.keepMine('c');
  assert.deepEqual(ed.calls.at(-1), ['put', 'c', 'Tancament meu!', 7], 'it overwrites the version the notice shows');
  assert.equal(e.conflicts.size, 0);

  type(e, '?', pos(e, 'meu!', true));
  ed.reply({ status: 409, body: { error: 'changed', block: { id: 'c', md: 'Una altra', version: 11 } } });
  await e.flush();
  e.useTheirs('c');
  assert.equal(md(e).split('\n\n')[2], 'Una altra');
  await e.flush();
  assert.equal(ed.calls.length, 3, 'taking the agent\'s text sends nothing');
});

test('a save that fails on the network is reported and keeps the text', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  ed.put = async () => { throw new Error('offline'); };
  type(e, ' x', pos(e, 'Tancament', true));
  await e.flush();
  assert.deepEqual(ed.errors, ['offline']);
  assert.match(md(e), /Tancament x$/);
});

test('agent events update their node in place and the cursor stays on its text', () => {
  const e = editor(DOC, fakeEdit());
  e.focused = true;
  select(e, pos(e, 'Tanca', true));
  e.apply({ op: 'replace', block: { id: 'a', md: '# Pla nou i més llarg', version: 4 }, version: 4 });
  e.apply({ op: 'insert', block: { id: 'x', md: 'Inserit', version: 5 }, after: 'b', version: 5 });
  e.apply({ op: 'insert', block: { id: 'y', md: 'Al principi', version: 6 }, version: 6 });
  // A Go deletion serialises the empty block version as 0.
  e.apply({ op: 'delete', block: { id: 'b', version:0 }, version: 7 });
  assert.deepEqual(ids(e), ['y', 'a', 'x', 'c']);
  assert.equal(md(e), 'Al principi\n\n# Pla nou i més llarg\n\nInserit\n\nTancament');
  assert.equal(e.state.selection.head, pos(e, 'Tanca', true));
  assert.equal(e.version, 7);
  assert.equal(e.apply({ op: 'delete', block: { id: 'a' }, version: 3 }), false, 'events the loaded document had are ignored');
});

test('the node being edited waits for the person to leave it before an agent event lands', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  e.focused = true;
  select(e, pos(e, 'Pla', true));
  e.apply({ op: 'replace', block: { id: 'a', md: '# Agent', version: 4 }, version: 4 });
  assert.match(md(e), /^# Pla/);
  select(e, pos(e, 'Tanca'));
  assert.match(md(e), /^# Agent/, 'it lands when the cursor leaves');
  e.apply({ op: 'replace', block: { id: 'c', md: 'Agent c', version: 5 }, version: 5 });
  e.focused = false;
  assert.match(md(e), /Agent c$/, 'or when the editor loses the focus');
  await e.flush();
  assert.deepEqual(ed.calls, []);
});

test('the stream\'s copy of the person\'s own saves is not applied twice', async () => {
  const ed = fakeEdit(), e = editor(DOC, ed);
  select(e, pos(e, 'Tancament', true));
  e.run(keys.Enter);
  e.dispatch(e.state.tr.insertText('Nou'));
  const saving = e.flush();
  e.apply({ op: 'insert', block: { id: 'n1', md: 'Nou', version: 9 }, after: 'c', version: 9 });
  await saving;
  e.apply({ op: 'replace', block: { id: 'n1', md: 'Nou', version: 9 }, version: 9 });
  assert.deepEqual(ids(e), ['a', 'b', 'c', 'n1']);
});




const TABLE = '| Fase | Data |\n| --- | :---: |\n| Beta | Març |';

test('a markdown table is one block and one node, and comes back to the same markdown', () => {
  const doc = toDoc([{ id: 't', md: TABLE }]);
  assert.equal(doc.childCount, 1);
  assert.equal(doc.firstChild.type.name, 'table');
  assert.equal(doc.firstChild.attrs.id, 't');
  assert.equal(toMd([doc.firstChild]), TABLE);
  const tricky = '| a\\|b | `c` |\n| --- | --- |\n|  | **d** |';
  assert.equal(toMd(toDoc([{ id: 't', md: tricky }]).content.content), tricky);
});


test('inside a table, rows and columns are added and removed and the block is PUT as a markdown table', async () => {
  const ed = fakeEdit(), e = editor(block(TABLE, 't'), ed);
  const text = editor(block('hola'), fakeEdit());
  for (const c of ['rowAdd', 'rowDelete', 'colAdd', 'colDelete']) assert.equal(text.run(commands[c]), false, c + ' does nothing outside a table');
  select(e, pos(e, 'Beta', true));
  e.run(commands.rowAdd);
  e.dispatch(e.state.tr.insertText('GA'));
  assert.equal(md(e), '| Fase | Data |\n| --- | :---: |\n| Beta | Març |\n| GA |  |');
  e.run(commands.colAdd);
  e.dispatch(e.state.tr.insertText('Juny'));
  assert.equal(md(e), '| Fase |  | Data |\n| --- | --- | :---: |\n| Beta |  | Març |\n| GA | Juny |  |', 'the column goes after the cursor\'s');
  select(e, pos(e, 'Març'));
  e.run(commands.colDelete);
  e.run(commands.rowDelete);
  assert.equal(md(e), '| Fase |  |\n| --- | --- |\n| GA | Juny |');
  await e.flush();
  assert.deepEqual(ed.calls, [['put', 't', '| Fase |  |\n| --- | --- |\n| GA | Juny |', 1]]);
});


test('an image goes in its own block as ![caption](images/<name>), and only names in the images folder are shown', async () => {
  const ed = fakeEdit(), e = editor(block('hola món'), ed);
  select(e, pos(e, 'hola'));
  assert.equal(e.run(image('images/ab12.png', 'La foto')), true);
  assert.equal(md(e), 'hola món\n\n![La foto](images/ab12.png)');
  await e.flush();
  assert.deepEqual(ed.calls, [['post', 'a', '![La foto](images/ab12.png)']]);
  assert.equal(imageName('images/ab12.png'), 'ab12.png');
  for (const bad of ['/etc/x.png', '../x.png', 'images/../x.png', 'images/..', 'images/a/b.png', 'images\\..\\x.png', 'C:\\x.png', 'https://exemple.cat/x.png', 'x.png'])
    assert.equal(imageName(bad), null, bad);
});





test('a block the server splits on POST is not lost nor duplicated by later edits and its stream events', async () => {
  const ed = fakeEdit(), e = editor(block('hola'), ed);
  ed.post = async (after, s) => {
    ed.calls.push(['post', after, s]);
    return { status: 200, body: { version: 5, blocks: [{ id: 'p1', md: '- u', version: 5 }, { id: 'p2', md: '- dos', version: 5 }] } };
  };
  select(e, pos(e, 'hola', true));
  e.run(keys.Enter);
  e.dispatch(e.state.tr.insertText('u'));
  e.run(commands.bullets);
  e.run(keys.Enter);
  e.dispatch(e.state.tr.insertText('dos'));
  const saving = e.flush();
  e.apply({ op: 'insert', block: { id: 'p1', md: '- u', version: 5 }, after: 'a', version: 5 });
  e.apply({ op: 'insert', block: { id: 'p2', md: '- dos', version: 5 }, after: 'p1', version: 5 });
  await saving;
  const list = '- u\n\n- dos';
  assert.deepEqual(ed.calls, [['post', 'a', list], ['put', 'p1', list, 5], ['del', 'p2', 5]]);
  assert.equal(md(e), 'hola\n\n' + list);
  assert.deepEqual(ids(e), ['a', 'p1']);
  e.dispatch(e.state.tr.insertText('!'));
  await e.flush();
  assert.deepEqual(ed.calls.at(-1), ['put', 'p1', list + '!', 9]);
});



test('the link, table and image questions are asked in the toolbar, since prompt() does not exist in the desktop app', async () => {
  const src = fs.readFileSync(path.join(__dirname, 'doc-view.js'), 'utf8');
  assert.doesNotMatch(src, /^(?!\s*\/\/).*[^.\w]prompt\(/m);
  const { ask } = require('./doc-view.js');
  class El {
    constructor(doc) { this.ownerDocument = doc; this.children = []; this.attrs = {}; this.parent = null; }
    append(...c) { for (const x of c) { x.parent = this; this.children.push(x); } }
    remove() { if (this.parent) this.parent.children = this.parent.children.filter(x => x !== this); }
    setAttribute(k, v) { this.attrs[k] = v; }
    focus() { this.focused = true; }
    querySelector(sel) { return this.children.find(x => x.className === sel.slice(1)) || null; }
  }
  const doc = { createElement: () => new El(doc) };
  const bar = new El(doc);
  const tx = (ca, en) => en;
  const first = ask(bar, 'Rows × columns', '3 × 3', tx);
  const form = bar.children[0];
  assert.equal(form.className, 'doc-ask');
  const [label, input, ok, no] = form.children;
  assert.equal(label.textContent, 'Rows × columns');
  assert.equal(input.value, '3 × 3');
  assert.ok(input.focused);
  assert.equal(ok.textContent, 'OK');
  input.value = '2 x 4';
  let prevented = false;
  form.onsubmit({ preventDefault: () => { prevented = true; } });
  assert.equal(await first, '2 x 4');
  assert.ok(prevented);
  assert.equal(bar.children.length, 0);

  const second = ask(bar, 'Link address', '', tx);
  bar.children[0].children[3].onclick();
  assert.equal(await second, null);

  const third = ask(bar, 'Image caption', 'foto', tx);
  bar.children[0].children[1].onkeydown({ key: 'Escape', preventDefault() {} });
  assert.equal(await third, null);
  assert.equal(bar.children.length, 0);
});

test('pasted or dropped files go in as images only if the export can place them, captioned by their name', () => {
  const files = [{ name: 'pla.png', type: 'image/png' }, { name: 'notes.txt', type: 'text/plain' }, { name: 'foto.webp', type: 'image/webp' }, { name: 'gat.JPG', type: 'image/jpeg' }];
  assert.deepEqual(imageFiles(files).map(f => f.name), ['pla.png', 'gat.JPG']);
  assert.deepEqual(imageFiles(undefined), []);
  assert.equal(imageAlt('Esquema final.png'), 'Esquema final');
  assert.equal(imageAlt('image.png'), '', 'a pasted screenshot has no caption');
});
test('a correction is anchored to the selected occurrence in the original UTF-8 bytes', () => {
  const b={id:'para',md:'🚆 A Sóller. **Sóller** al matí. [Sóller](https://a.test/Sóller)',version:3};
  const ed=editor({...DOC,blocks:[DOC.blocks[0],b]},fakeEdit());
  const from=pos(ed,'Sóller')+'Sóller. '.length;
  ed.dispatch(ed.state.tr.setSelection(pm.TextSelection.create(ed.state.doc,from,from+6)));
  const selected=ed.captureSuggestion();
  assert.equal(selected.quote,'Sóller');
  const item=ed.propose(selected,'Palma');
  assert.equal(item.start,Buffer.byteLength('🚆 A Sóller. **'));
  assert.equal(item.block,'para');
  assert.equal(ed.dirty,false);
  assert.deepEqual(ed.checkSuggestion(item),{from,to:from+6,start:item.start});
  assert.equal(ed.checkSuggestion({...item,start:Buffer.byteLength('🚆 A ')}),null);
  assert.equal(ed.checkSuggestion({...item,start:Buffer.byteLength(b.md.slice(0,b.md.lastIndexOf('Sóller')))}),null);
  assert.equal(ed.checkSuggestion({...item,position:999}),null);
  assert.equal(ed.checkSuggestion({...item,start:item.start+1}),null);
  assert.equal(ed.checkSuggestion({...item,text:'**Palma**'}),null);
  assert.equal(ed.checkSuggestion({...item,text:'[Palma](https://foreign.test)'}),null);
  assert.equal(ed.checkSuggestion({...item,text:'Palma\nNova secció'}),null);
  assert.equal(ed.checkSuggestion({...item,text:'Sóller'}),null);
  ed.apply({op:'replace',version:4,block:{...b,version:4,md:'Revisió D'}});
  assert.equal(ed.checkSuggestion(item),null);
  ed.destroy();
});
test('a correction cannot span marks and needs the actual saved version',async()=>{
  const b={id:'p',md:'Una paraula **nova**',version:1};
  const ed=editor({id:'doc',blocks:[b],version:1},fakeEdit());
  const from=pos(ed,'paraula');
  const select=n=>ed.dispatch(ed.state.tr.setSelection(pm.TextSelection.create(ed.state.doc,from,from+n)));
  select(12);
  assert.equal(ed.captureSuggestion(),null);
  ed.dispatch(ed.state.tr.insertText('frase',from,from+7));
  select(6);
  const sel=ed.captureSuggestion();
  assert.equal(sel.quote,'frase');
  assert.equal(ed.propose(sel,'idea'),null);
  await ed.flush();
  assert.equal(ed.propose(sel,'idea').base_version,9);
  select(3);
  assert.equal(ed.propose(sel,'idea'),null);
  ed.destroy();
});
