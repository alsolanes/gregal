const test = require('node:test');
const assert = require('node:assert/strict');
global.window = global;
require('./md.js');
const { view, designSlide, slideHTML, moveBox, boxOf, edgeAt, imageFiles } = require('./deck-view.js');

// Prou DOM per a la vista: fills en ordre, insertBefore, remove i innerHTML
// amb un comptador d'escriptures per saber què s'ha tornat a pintar.
class Node {
  constructor(doc, tag) { this.ownerDocument = doc; this.tag = tag; this.children = []; this.parentNode = null; this.dataset = {}; this.writes = 0; this._html = ''; this.value = ''; this.className = ''; this.textContent = ''; }
  set innerHTML(v) { this._html = v; this.children = []; this.writes++; }
  get innerHTML() { return this._html; }
  get text() { return (this._html.replace(/<[^>]+>/g, ' ') + ' ' + this.textContent + ' ' + this.children.map(c => c.text).join(' ')).replace(/\s+/g, ' ').trim(); }
  get firstChild() { return this.children[0] || null; }
  get nextSibling() { const s = this.parentNode.children; return s[s.indexOf(this) + 1] || null; }
  insertBefore(el, ref) {
    el.parentNode = this;
    const i = ref ? this.children.indexOf(ref) : this.children.length;
    this.children.splice(i, 0, el);
  }
  replaceChildren(...els) { els.forEach(e => { e.parentNode = this; }); this.children = els; }
  append(...els) { els.forEach(e => this.insertBefore(e, null)); }
  remove() { const s = this.parentNode.children; s.splice(s.indexOf(this), 1); }
  setAttribute(k, v) { this[k] = v; }
  focus() { this.ownerDocument.activeElement = this; }
  closest(sel) { return sel.split(',').map(s => s.trim()).includes(this.tag) ? this : this.parentNode?.closest?.(sel) || null; }
  all(tag) { return [...(this.tag === tag ? [this] : []), ...this.children.flatMap(c => c.all(tag))]; }
}
const fakeDocument = { createElement: tag => new Node(fakeDocument, tag) };

const DECK = {
  id: 'p1', kind: 'deck', version: 3,
  blocks: [
    { id: 'a', md: '', slide: { layout: 'title', title: 'Llançament 2027', subtitle: 'Pla de llançament' }, version: 1 },
    { id: 'b', md: '', slide: { layout: 'content', title: 'Fases', bullets: ['Beta', 'Obert'], chart: { type: 'bar', categories: ['T1'], series: [{ name: 'Vendes', values: [3] }] } }, version: 2 },
    { id: 'c', md: '', slide: { layout: 'two_columns', title: 'Riscos', left: 'Temps', right: 'Cost' }, version: 3 },
  ],
};

function fakeEdit() {
  const e = {
    calls: [], next: null, errors: [],
    reply(r) { e.next = r; },
    async put(id, slide, base) { e.calls.push(['put', id, slide, base]); return e.take({ version: 9, block: { id, slide, version: 9 } }); },
    async post(after, slide) { e.calls.push(['post', after, slide]); return e.take({ version: 9, blocks: [{ id: 'n', slide, version: 9 }] }); },
    async del(id, base) { e.calls.push(['del', id, base]); return e.take({ version: 9 }); },
    async upload(file) { e.calls.push(['upload', file.name]); return e.take({ path: 'images/' + file.name }); },
    image: async name => 'blob:' + name,
    take(body) { const r = e.next || { status: 200, body }; e.next = null; return r; },
    tx: (ca, en) => en,
    error: m => e.errors.push(m),
  };
  return e;
}
const slidesOf = box => box.children[0];
const ids = box => slidesOf(box).children.map(e => e.dataset.id);
const button = (el, label) => el.all('button').find(b => b.textContent === label);

test('a deck renders one 16:9 slide per block, drawn from its fields', () => {
  const box = new Node(fakeDocument);
  view(box, DECK, window.gregalMD.render, fakeEdit());
  assert.deepEqual(ids(box), ['a', 'b', 'c']);
  const [a, b, c] = slidesOf(box).children;
  assert.match(a.innerHTML, /class="slide slide-title"/);
  assert.match(a.text, /Llançament 2027 Pla de llançament/);
  assert.match(b.innerHTML, /<li>Beta<\/li><li>Obert<\/li>/);
  assert.match(c.innerHTML, /class="slide-cols"/);
  assert.match(c.text, /Riscos Temps Cost/);
});

test('block events change the right slide: insert in its position, replace only that slide, delete removes it', () => {
  const box = new Node(fakeDocument);
  const v = view(box, DECK, window.gregalMD.render, fakeEdit());
  const [a, b] = slidesOf(box).children;
  v.apply({ op: 'insert', block: { id: 'x', slide: { layout: 'section', title: 'Part dos' } }, after: 'a', version: 4, author: 'agent' });
  v.apply({ op: 'insert', block: { id: 'y', slide: { layout: 'title', title: 'Portada' } }, version: 4, author: 'agent' });
  v.apply({ op: 'replace', block: { id: 'b', slide: { layout: 'big_number', title: 'Usuaris', number: '12.000' } }, version: 5, author: 'agent' });
  v.apply({ op: 'delete', block: { id: 'c' }, version: 6, author: 'agent' });
  assert.deepEqual(ids(box), ['y', 'a', 'x', 'b']);
  assert.match(slidesOf(box).children[2].text, /Part dos/);
  assert.match(b.text, /Usuaris 12\.000/);
  assert.equal(a.writes, 1, 'the title slide was not painted again');
  assert.equal(b.writes, 2, 'the replaced slide was painted once more');
  assert.equal(v.version, 6);
  assert.equal(v.apply({ op: 'delete', block: { id: 'a' }, version: 3, author: '' }), false, 'events the loaded deck has are ignored');
});

test('clicking a slide opens the form of its layout; saving sends the whole slide with its base_version', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, window.gregalMD.render, ed);
  const b = slidesOf(box).children[1];
  b.onclick({ target: {} });
  assert.deepEqual(Object.keys(v.editing.fields), ['title', 'body', 'bullets', 'image', 'notes']);
  assert.equal(v.editing.fields.bullets.value, 'Beta\nObert');
  assert.match(b.text, /Bullets, one per line/);
  await button(b, 'Save').onclick();
  assert.deepEqual(ed.calls, [], 'an untouched slide is not saved');
  assert.equal(v.editing, null);

  v.open('b');
  v.editing.fields.title.value = 'Fases noves';
  v.editing.fields.bullets.value = 'Beta\n\n  Obert\nTancament';
  v.editing.fields.notes.value = 'Parla poc';
  await v.save();
  assert.deepEqual(ed.calls, [['put', 'b', { layout: 'content', title: 'Fases noves', bullets: ['Beta', '  Obert', 'Tancament'], notes: 'Parla poc', chart: DECK.blocks[1].slide.chart }, 2]],
    'the fields the form does not show, like the chart, stay');
  assert.match(b.text, /Fases noves/);
  assert.equal(v.editing, null);

  v.open('c');
  assert.deepEqual(Object.keys(v.editing.fields), ['title', 'left_title', 'left', 'right_title', 'right', 'notes']);
  v.cancel();
  v.open('a');
  assert.deepEqual(Object.keys(v.editing.fields), ['title', 'subtitle', 'notes']);
});


test('a 409 keeps the person\'s fields with the notice and the slide as it is now; saving again overwrites it', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, window.gregalMD.render, ed);
  v.open('c');
  const me = v.editing;
  me.fields.left.value = 'Temps i gent';
  ed.reply({ status: 409, body: { error: 'changed', block: { id: 'c', slide: { layout: 'two_columns', title: 'Riscos grans', left: 'Temps', right: 'Cost' }, version: 7 } } });
  await v.save();
  assert.equal(v.editing, me);
  assert.equal(me.fields.left.value, 'Temps i gent');
  assert.match(me.notice.innerHTML, /The agent changed this slide/);
  assert.match(me.notice.innerHTML, /Riscos grans/);
  await v.save();
  assert.deepEqual(ed.calls.at(-1), ['put', 'c', { layout: 'two_columns', title: 'Riscos', left: 'Temps i gent', right: 'Cost' }, 7], 'saved on top of the version now shown');
  assert.equal(v.editing, null);
});

test('a save that fails on the network is reported and keeps the form', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  ed.put = async () => { throw new Error('offline'); };
  const v = view(box, DECK, window.gregalMD.render, ed);
  v.open('a');
  v.editing.fields.title.value = 'No arriba';
  await v.save();
  assert.deepEqual(ed.errors, ['offline']);
  assert.equal(v.editing.fields.title.value, 'No arriba');
});

test('«New slide» adds one after the current slide with the chosen layout and opens its form', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, window.gregalMD.render, ed);
  const bar = box.children[1];
  const select = bar.all('select')[0];
  assert.equal(select.children.length, 14);
  assert.ok(select.children.some(o => o.value === 'big_number' && o.textContent === 'Big number'));
  v.open('a');
  select.value = 'big_number';
  await button(bar, 'New slide').onclick();
  assert.deepEqual(ed.calls, [['post', 'a', { layout: 'big_number' }]]);
  assert.deepEqual(ids(box), ['a', 'n', 'b', 'c']);
  assert.equal(v.editing.id, 'n');
  assert.deepEqual(Object.keys(v.editing.fields), ['title', 'number', 'caption', 'notes']);
  v.apply({ op: 'insert', block: { id: 'n', slide: { layout: 'big_number' } }, after: 'a', version: 9, author: 'user' });
  assert.deepEqual(ids(box), ['a', 'n', 'b', 'c'], 'the stream event of the same insert is not doubled');

  v.cancel();
  select.value = 'content';
  await button(bar, 'New slide').onclick();
  assert.deepEqual(ed.calls.at(-1), ['post', 'n', { layout: 'content' }], 'after the last slide opened');
});


test('a slide can be deleted from its form; a 409 keeps it with the notice', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, window.gregalMD.render, ed);
  v.open('b');
  ed.reply({ status: 409, body: { error: 'changed', block: { id: 'b', slide: { layout: 'content', title: 'Fases (agent)' }, version: 8 } } });
  await button(slidesOf(box).children[1], 'Delete slide').onclick();
  assert.deepEqual(ids(box), ['a', 'b', 'c']);
  assert.match(v.editing.notice.innerHTML, /Fases \(agent\)/);
  await button(slidesOf(box).children[1], 'Delete slide').onclick();
  assert.deepEqual(ed.calls, [['del', 'b', 2], ['del', 'b', 8]]);
  assert.deepEqual(ids(box), ['a', 'c']);
  assert.equal(v.editing, null);
});

test('the form changes the slide\'s layout: the fields follow it and Save sends the new layout', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, window.gregalMD.render, ed);
  const b = slidesOf(box).children[1];
  v.open('b');
  const layout = b.all('select')[0];
  assert.equal(layout.value, 'content');
  assert.equal(layout.children.length, 14);
  v.editing.fields.title.value = 'Usuaris';
  layout.value = 'big_number';
  layout.onchange();
  assert.deepEqual(Object.keys(v.editing.fields), ['title', 'number', 'caption', 'notes']);
  assert.equal(v.editing.fields.title.value, 'Usuaris', 'what the person typed stays');
  assert.equal(b.all('input').filter(f => f.value === 'Usuaris').length, 1, 'the old fields are gone from the form');
  v.editing.fields.number.value = '12.000';
  await button(b, 'Save').onclick();
  assert.deepEqual(ed.calls, [['put', 'b', { ...DECK.blocks[1].slide, layout: 'big_number', title: 'Usuaris', number: '12.000' }, 2]]);
  assert.match(b.innerHTML, /slide-big_number/);
});


const render = window.gregalMD.render;

test('every element a person can move carries its role, and a placed one its box as percentages of the slide', () => {
  const html = slideHTML({ layout: 'content', title: 'Fases', body: 'Text', image: 'images/ab.png', boxes: { title: { x: 0.1, y: 0.2, w: 0.5, h: 0.15 } } }, render);
  assert.match(html, /<h2 data-box="title" class="slide-box" style="left:10%;top:20%;width:50%;height:15%">Fases<\/h2>/);
  assert.match(html, /<div data-box="body"><p>Text<\/p>/);
  assert.match(html, /data-box="image" class="slide-pic"><img alt="" draggable="false" data-doc-image="images\/ab.png">/, 'a document image is loaded later with the session');
  const img = slideHTML({ layout: 'image', title: 'Foto', image: 'images/ab.png', body: 'Peu' }, render);
  assert.ok(img.indexOf('data-box="image"') < img.indexOf('data-box="body"'), 'the picture is on the left, as in the pptx');
  assert.match(slideHTML({ layout: 'image', image: '/etc/x.png' }, render), /<p>\/etc\/x.png<\/p>/, 'any other path is only named');
  const cols = slideHTML({ layout: 'comparison', left_title: 'A', left: 'u', table: [['Fase', 'Mes'], ['Beta', 'Gen']] }, render);
  assert.match(cols, /data-box="left"><h3>A<\/h3>/);
  assert.match(cols, /data-box="visual" class="slide-table"><table><tr><th>Fase<\/th><th>Mes<\/th><\/tr><tr><td>Beta<\/td>/, 'a table goes where the pptx puts it');
  assert.match(slideHTML({ layout: 'big_number', number: '12', caption: 'usuaris' }, render), /data-box="number" class="slide-number">12<\/div><p data-box="caption">usuaris/);
  assert.doesNotMatch(slideHTML({ layout: 'title', title: 'x', boxes: { title: { x: '1;color:red', y: 0, w: 0.5, h: 0.5 } } }, render), /color:red/, 'a box is only numbers');
});

test('moving or resizing a box keeps it inside the slide, snaps it to the centre and never makes it vanish', () => {
  const b = { x: 0.1, y: 0.1, w: 0.4, h: 0.2 };
  assert.deepEqual(moveBox(b, 0.2, 0.1, ''), { x: 0.3, y: 0.2, w: 0.4, h: 0.2 });
  assert.deepEqual(moveBox(b, 0.9, -0.5, ''), { x: 0.6, y: 0, w: 0.4, h: 0.2 });
  assert.deepEqual(moveBox(b, 0.195, 0, ''), { x: 0.3, y: 0.1, w: 0.4, h: 0.2 }, 'the centre snaps to the middle');
  assert.deepEqual(moveBox(b, 0.1, 0.05, 'se'), { x: 0.1, y: 0.1, w: 0.5, h: 0.25 });
  assert.deepEqual(moveBox(b, 0.9, 0, 'e'), { x: 0.1, y: 0.1, w: 0.9, h: 0.2 });
  assert.deepEqual(moveBox(b, 0.5, 0, 'w'), { x: 0.47, y: 0.1, w: 0.03, h: 0.2 });
  assert.deepEqual(moveBox(b, 0, -0.3, 'n'), { x: 0.1, y: 0, w: 0.4, h: 0.3 });
  const S = { left: 100, top: 50, width: 800, height: 450 };
  assert.deepEqual(boxOf({ left: 180, top: 95, width: 400, height: 90 }, S), { x: 0.1, y: 0.1, w: 0.5, h: 0.2 });
  const r = { left: 0, top: 0, right: 200, bottom: 100, width: 200, height: 100 };
  assert.equal(edgeAt(100, 50, r), '');
  assert.equal(edgeAt(197, 98, r), 'se');
  assert.equal(edgeAt(2, 50, r), 'w');
  assert.deepEqual(imageFiles([{ type: 'image/png' }, { type: 'text/plain' }, { type: 'image/webp' }, { type: 'image/gif' }]).map(f => f.type), ['image/png', 'image/gif']);
});

test('a moved element is saved in slide.boxes with its base_version, one save after the other; a 409 shows the agent slide', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, render, ed);
  const b = slidesOf(box).children[1];
  const first = v.place('b', 'title', { x: 0.1, y: 0.6, w: 0.5, h: 0.15 });
  const second = v.place('b', 'body', { x: 0.5, y: 0.1, w: 0.4, h: 0.4 });
  await first;
  assert.match(b.innerHTML, /data-box="title" class="slide-box" style="left:10%;top:60%/);
  await second;
  assert.deepEqual(ed.calls[0], ['put', 'b', { ...DECK.blocks[1].slide, boxes: { title: { x: 0.1, y: 0.6, w: 0.5, h: 0.15 } } }, 2]);
  assert.deepEqual(ed.calls[1][2].boxes, { title: { x: 0.1, y: 0.6, w: 0.5, h: 0.15 }, body: { x: 0.5, y: 0.1, w: 0.4, h: 0.4 } });
  assert.equal(ed.calls[1][3], 9, 'the second save starts from the version the first one left');

  ed.reply({ status: 409, body: { error: 'changed', block: { id: 'c', slide: { layout: 'two_columns', title: 'Riscos (agent)' }, version: 12 } } });
  await v.place('c', 'left', { x: 0, y: 0, w: 0.5, h: 0.5 });
  assert.match(slidesOf(box).children[2].text, /Riscos \(agent\)/);
  assert.doesNotMatch(slidesOf(box).children[2].innerHTML, /slide-box/);
  assert.match(ed.errors.at(-1), /The agent had changed this slide/);

  ed.reply({ status: 400, body: { error: 'slide box' } });
  await v.place('a', 'title', { x: 0, y: 0, w: 0.5, h: 0.5 });
  assert.doesNotMatch(slidesOf(box).children[0].innerHTML, /slide-box/, 'a refused box goes back');
  assert.match(ed.errors.at(-1), /Could not move the element: slide box/);
});

test('an image dropped on a slide is uploaded and goes in it, or in a new image slide after it if its layout has none', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const v = view(box, DECK, render, ed);
  await v.addImage('b', { name: 'foto.png', type: 'image/png' });
  assert.deepEqual(ed.calls.slice(0, 2), [['upload', 'foto.png'], ['put', 'b', { ...DECK.blocks[1].slide, image: 'images/foto.png' }, 2]]);
  await v.addImage('a', { name: 'logo.png', type: 'image/png' });
  assert.deepEqual(ed.calls.at(-1), ['post', 'a', { layout: 'image', image: 'images/logo.png' }]);
  assert.deepEqual(ids(box), ['a', 'n', 'b', 'c']);
  assert.equal(v.editing, null, 'no form opens: the image is on the slide');
  ed.reply({ status: 400, body: { error: 'image: only PNG, JPEG or GIF images' } });
  await v.addImage('b', { name: 'x.png', type: 'image/png' });
  assert.match(ed.errors.at(-1), /only PNG/);
  assert.equal(ed.calls.at(-1)[0], 'upload', 'nothing is saved after a failed upload');
});

test('the form takes a pasted image, switching to the image layout if needed, and can reset the positions', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const deck = { ...DECK, blocks: [{ id: 'a', md: '', slide: { layout: 'title', title: 'Portada', boxes: { title: { x: 0, y: 0, w: 0.5, h: 0.2 } } }, version: 1 }] };
  const v = view(box, deck, render, ed);
  const a = slidesOf(box).children[0];
  v.open('a');
  let prevented = false;
  v.editing.form.onpaste({ clipboardData: { files: [{ name: 'shot.png', type: 'image/png' }] }, preventDefault() { prevented = true; } });
  assert.ok(prevented);
  await new Promise(r => setTimeout(r, 0));
  assert.equal(v.editing.layout, 'image');
  assert.deepEqual(Object.keys(v.editing.fields), ['title', 'image', 'body', 'notes']);
  assert.equal(v.editing.fields.image.value, 'images/shot.png');
  assert.equal(v.editing.fields.title.value, 'Portada');
  assert.ok(button(a, 'Choose image…'), 'the image field has a photo picker');
  button(a, 'Reset positions').onclick();
  assert.equal(button(a, 'Reset positions'), undefined);
  await button(a, 'Save').onclick();
  assert.deepEqual(ed.calls.at(-1), ['put', 'a', { layout: 'image', title: 'Portada', image: 'images/shot.png' }, 1]);
});

const { chartSVG, fmtNumber, niceScale, slideItems, cardGrid, color, LAYOUT_BOXES } = require('./deck-view.js');

test('a chart is drawn as the pptx draws it: bars per series and category, labels, axis, legend and title', () => {
  const c = { type: 'column', title: 'Cost', categories: ['A', 'B', 'C'], series: [{ name: 'Any 1', values: [120, 85, 200] }, { name: 'Any 2', values: [90, 60, 150] }] };
  const svg = chartSVG(c, 925, 388.6);
  assert.match(svg, /^<svg class="slide-chart-svg" viewBox="0 0 925 388.6"/);
  const rects = svg.match(/<rect [^>]*style="fill:var\(--deck-(primary|accent),[^>]*>/g) || [];
  assert.equal(rects.filter(r => !r.includes('width="7.29"')).length, 6, 'one bar per value, the theme colours in the pptx order');
  assert.equal(rects.length - 6, 2, 'and one legend key per series');
  for (const t of ['Cost', 'Any 1', 'Any 2', '>200<', '>A<', '>C<']) assert.ok(svg.includes(t), t);
  const pie = chartSVG({ type: 'doughnut', categories: ['Infra', 'Equip'], series: [{ name: 'P', values: [75, 25] }] }, 925, 388.6);
  assert.equal((pie.match(/<path /g) || []).length, 2);
  assert.match(pie, />75%</);
  assert.match(pie, />Equip</, 'a pie has the categories as its legend');
  const line = chartSVG({ type: 'line', categories: ['T1', 'T2'], series: [{ name: 'V', values: [1, -2] }] }, 500, 300);
  assert.match(line, /<polyline /);
  assert.doesNotMatch(line, />V</, 'one series has no legend');
  const bar = chartSVG({ type: 'bar', categories: ['x'], series: [{ name: 'V', values: [3] }], num_format: '0.0' }, 500, 300);
  assert.match(bar, />3[.,]0</);
  assert.equal(fmtNumber('0%')(0.25), '25%');
  assert.equal(fmtNumber('#,##0 "€"')(5), '5 €');
  assert.deepEqual(niceScale(3, 200), { min: 0, max: 250, ticks: [0, 50, 100, 150, 200, 250] }, 'room above the data, as Office leaves');
  assert.deepEqual(niceScale(0, 31).ticks.at(-1), 35);
  assert.deepEqual(niceScale(0, 0.42, 8).ticks.at(-1), 0.45);
  const html = slideHTML(DECK.blocks[1].slide, render);
  assert.match(html, /data-box="visual" class="slide-chart"><svg/, 'the slide shows the chart, not only its title');
  assert.match(slideHTML({ ...DECK.blocks[1].slide, boxes: { visual: { x: 0, y: 0, w: 0.5, h: 0.5 } } }, render), /viewBox="0 0 500 281.25"/, 'a placed chart is drawn for its box');
});

test('shapes and backgrounds are drawn behind or in front of the layout, each shape movable as shape:<i>', () => {
  const s = {
    layout: 'content', title: 'T', background: { color: 'dark', image: 'images/fons.png' },
    shapes: [
      { type: 'rect', x: 0.1, y: 0.2, w: 0.3, h: 0.1, fill: '#112233', text: 'Hola' },
      { type: 'line', x: 0.1, y: 0.9, w: 0.8, h: 0, line: 'muted', front: true },
      { type: 'arrow', x: 0.5, y: 0.5, w: 0.2, h: 0.1, rotate: 45 },
    ],
  };
  const html = slideHTML(s, render);
  assert.match(html, /^<div class="slide slide-content slide-bg-image" style="background-color:var\(--deck-dark,#1F2A44\)" data-doc-bg="images\/fons.png">/);
  assert.match(html, /data-box="shape:0" class="slide-box slide-shape slide-shape-rect" style="left:10%;top:20%;width:30%;height:10%">.*fill:#112233.*Hola/);
  assert.match(html, /data-box="shape:2" [^>]*transform:rotate\(45deg\)"><svg[^>]*><polygon /);
  assert.ok(html.indexOf('shape:0') < html.indexOf('data-box="title"') && html.indexOf('data-box="title"') < html.indexOf('shape:1'), 'behind shapes first, front ones last');
  assert.match(html, /shape:1[^>]*><svg class="slide-shape-svg" aria-hidden="true"><line x1="0" y1="0" x2="100%" y2="0" style="stroke:var\(--deck-muted/);
  assert.equal(color('accent2'), 'var(--deck-accent2,#F18F01)');
  assert.equal(color('none'), '');
  assert.equal(color('red;x'), '', 'only theme names and hex');
});

test('the drawn layouts put each element in the box ooxml.LayoutBoxes gives it', () => {
  const hero = slideHTML({ layout: 'hero', title: 'Gran', subtitle: 'Sub', image: 'images/a.png' }, render);
  assert.match(hero, /data-box="image" class="slide-cover slide-box" style="left:0%;top:0%;width:100%;height:100%"><img/);
  assert.match(hero, /<div class="slide-scrim"><\/div><h2 data-box="title" class="slide-anchor-b slide-box" style="left:7.5%;top:40%;width:75%;height:32%">Gran/);
  const quote = slideHTML({ layout: 'quote', body: 'Cita', caption: 'Algú' }, render);
  assert.match(quote, /data-box="body" class="slide-quote-text slide-box" style="left:10%;top:16%;width:80%;height:52%"><span class="slide-quote-mark"/);
  assert.match(quote, /— Algú/);
  const steps = slideHTML({ layout: 'steps', title: 'P', bullets: ['Pilot: un equip', 'Fi'] }, render);
  assert.match(steps, /data-box="body" class="slide-stepbar slide-box" style="left:3.75%;top:30%;width:92.5%;height:55%;--d:7cqw">/);
  assert.match(steps, /slide-step-dot">1<\/span><b>Pilot<\/b><span>un equip<\/span>.*slide-step-dot">2<\/span><b>Fi<\/b><\/div>/);
  const cards = slideHTML({ layout: 'cards', bullets: ['A: u', 'B', 'C', 'D'] }, render);
  assert.match(cards, /grid-template-columns:repeat\(2,1fr\);grid-template-rows:repeat\(2,1fr\)/);
  assert.deepEqual(slideItems({ body: '- A: u\n\nB' }), [['A', 'u'], ['B', '']]);
  assert.deepEqual([cardGrid(3), cardGrid(4), cardGrid(5)], [[3, 1], [2, 2], [3, 2]]);
  assert.deepEqual(Object.keys(LAYOUT_BOXES), ['hero', 'quote', 'steps', 'cards']);
});

test('the form edits the background and the shapes; untouched, it saves nothing; a dragged shape keeps its own box', async () => {
  const box = new Node(fakeDocument), ed = fakeEdit();
  const deck = { ...DECK, blocks: [{ id: 'a', md: '', slide: { layout: 'content', title: 'X', shapes: [{ type: 'rect', x: 0.1, y: 0.1, w: 0.2, h: 0.2 }], background: { color: '#102030' } }, version: 1 }] };
  const v = view(box, deck, render, ed);
  const a = slidesOf(box).children[0];
  v.open('a');
  await button(a, 'Save').onclick();
  assert.deepEqual(ed.calls, [], 'an untouched form with shapes and a background saves nothing');
  v.open('a');
  assert.ok(a.all('fieldset').length === 2, 'a background and a shapes section');
  button(a, '+ Ellipse').onclick();
  button(a, '+ Line').onclick();
  const rows = a.all('div').filter(d => d.className === 'deck-shape');
  assert.equal(rows.length, 3);
  button(rows[0], 'Remove').onclick();
  await button(a, 'Save').onclick();
  const saved = ed.calls.at(-1)[2];
  assert.deepEqual(saved.shapes, [{ type: 'ellipse', x: 0.4, y: 0.32, w: 0.2, h: 0.3556 }, { type: 'line', x: 0.3, y: 0.5, w: 0.4, h: 0, line: 'dark' }]);
  assert.deepEqual(saved.background, { color: '#102030' });
  await v.place('a', 'shape:1', { x: 0.2, y: 0.6, w: 0.5, h: 0 });
  assert.deepEqual(ed.calls.at(-1)[2].shapes[1], { type: 'line', x: 0.2, y: 0.6, w: 0.5, h: 0, line: 'dark' });
  assert.equal(ed.calls.at(-1)[2].boxes, undefined, 'a shape is not a layout box');
});

test('editable motifs stay inside PowerPoint bounds and keep custom geometry', () => {
  for (const layout of ['title','content','section','closing','hero']) {
    const original = {layout, title:'Test', boxes:{title:{x:.1,y:.3,w:.4,h:.1}}, shapes:[{type:'rect',x:.3,y:.1,w:.1,h:.2}]};
    let slide = original;
    for (const style of ['orbit','press','tide']) {
      slide = designSlide(slide,style);
      assert.equal(slide.shapes.at(-1), original.shapes[0]);
      for (const s of slide.shapes.slice(0,-1)) {
        assert.equal(s.motif,style);
        assert.ok(s.x>=0 && s.y>=0 && s.w>=.01 && s.h>=.01 && s.x+s.w<=1 && s.y+s.h<=1,JSON.stringify(s));
      }
    }
    assert.deepEqual(designSlide(slide,''),original);
  }
});

test('reopening a saved design fills the shape selector on the first paint', () => {
  class SlideNode extends Node {
    prepend(child) { this.insertBefore(child, this.firstChild); }
    querySelectorAll(sel) {
      return sel === '[data-box]' ? [...this.innerHTML.matchAll(/data-box="([^"]+)"/g)].map(m => ({dataset:{box:m[1]}})) : [];
    }
    querySelector(sel) {
      if (sel === '.slide') return this;
      return this.all('select').concat(this.all('button')).find(n => '.' + n.className === sel);
    }
  }
  const doc = { createElement: tag => new SlideNode(doc,tag) };
  const box = new SlideNode(doc);
  const slide = designSlide(DECK.blocks[0].slide,'orbit');
  view(box, {...DECK,blocks:[{id:'a',slide,version:1}]},window.gregalMD.render,fakeEdit());
  const choices = slidesOf(box).firstChild.querySelector('.ds-part').children;
  assert.equal(choices.filter(n => n.value.startsWith('shape:')).length,slide.shapes.length);
  assert.ok(choices.some(n => n.value === 'title'));
});
