// El panell de documents (docs-panel.js) amb un DOM mínim i una API falsa:
// un document d'un vent («Els meus documents», scope mine) fa totes les
// crides amb scope=mine; un del projecte (Codi) no en fa cap.
const test = require('node:test');
const assert = require('node:assert/strict');
const path = require('node:path');
const { pathToFileURL } = require('node:url');
const { onDocChanged } = require('./doc-view.js');

class El {
  constructor(id = '') {
    this.id = id; this.hidden = false; this.attributes = {}; this.children = []; this.textContent = ''; this.href = ''; this.className = '';
    this.props = {};
    this.style = { setProperty: (k, v) => { this.props[k] = v; } };
    const classes = new Set();
    this.classList = { toggle: (c, on) => (on ? classes.add(c) : classes.delete(c)), contains: c => classes.has(c) };
  }
  setAttribute(k, v) { this.attributes[k] = String(v); }
  append(...n) { this.children.push(...n); }
  replaceChildren(...n) { this.children = n; }
  addEventListener(k, f) { if (k === 'click') this.onclick = f; }
  click() { return this.onclick?.({ target: this }); }
  querySelector() { return null; }
  contains() { return false; }
  focus() {}
  select() {}
}

const els = new Map();
const made = [];
const byId = id => made.find(e => e.id === id) || els.get(id) || els.set(id, new El(id)).get(id);
const calls = [];
const opened = [];
let edit = null;
let box = null;
const THEME = { '--doc-page-w': '595.3', '--doc-body-font': '"Georgia"', '--doc-h1-color': '#123456' };
const json = data => ({ ok: true, status: 200, json: async () => data });

globalThis.window = globalThis;
const listeners = {};
const dispatched = [];
globalThis.document = { getElementById: byId, createElement: () => { const e = new El(); made.push(e); return e; }, head: new El(), addEventListener: (k, f) => { listeners[k] = f; }, dispatchEvent: e => dispatched.push(e) };
globalThis.localStorage = { getItem: () => 'en' };
globalThis.location = { href: 'http://127.0.0.1:8097/' };
globalThis.Option = function Option(text, value) { return { text, value }; };
globalThis.open = (url, name) => opened.push([url, name]);
globalThis.gregalMD = { render: s => s };
globalThis.gregalDocView = {
  onDocChanged,
  view: (b, doc, render, e) => { box = b; edit = e; return { focus() {}, apply() {} }; },
};
globalThis.gregal = {
  sys() {},
  api: async (url, opts = {}) => {
    calls.push(url);
    if (url.includes('/stream')) return { ok: true, body: { getReader: () => ({ read: () => new Promise(() => {}) }) } };
    if (/^\/api\/docs(\?|$)/.test(url)) return json({ items: [{ id: 'w1', title: 'Carta' }] });
    if (/^\/api\/docs\/theme(\?|$)/.test(url)) return json({ vars: THEME });
    if (url.includes('/blocks')) return json({});
    return json({ id: 'w1', title: 'Carta', version: 1, blocks: [] });
  },
};

const settle = () => new Promise(r => setTimeout(r, 5));
const load = import(pathToFileURL(path.join(__dirname, 'docs-panel.js')).href);

// Obre un document com ho fa un doc_changed i n'apunta totes les URLs: llista,
// stream, document, descàrrega, edició de blocs i la finestra pròpia.
async function urlsOf(event) {
  await load;
  calls.length = 0; opened.length = 0;
  window.gregalDocs.changed(event);
  await settle();
  await edit.put('b1', 'x', 1);
  await edit.post('', 'y');
  await edit.del('b1', 1);
  const urls = [...calls, byId('docsDownload').href];
  await byId('docsWindow').click();
  return { urls, window: opened[0]?.[0] };
}

test('a wind document opens in the panel and every call carries scope=mine', async () => {
  const { urls, window: win } = await urlsOf({ id: 'w1', title: 'Carta', scope: 'mine' });
  for (const want of ['/api/docs?scope=mine', '/api/docs/w1/stream?scope=mine', '/api/docs/w1?scope=mine',
    '/api/docs/w1/blocks/b1?scope=mine', '/api/docs/w1/blocks?scope=mine', '/api/docs/w1/blocks/b1?base_version=1&scope=mine']) {
    assert.ok(urls.includes(want), want + ' in ' + urls.join(' '));
  }
  assert.match(urls.at(-1), /^\/api\/docs\/w1\/export\?format=docx&name=Carta\.docx&scope=mine$/);
  // La llista de temes és la mateixa per a tots els projectes: no porta scope.
  for (const u of urls.filter(u => !u.startsWith('/api/doc-themes'))) assert.match(u, /[?&]scope=mine(&|$)/, u);
  assert.equal(win, '/app/doc/w1?session=default&lang=en&scope=mine', '«Open in a window» opens the personal document, in the app language');
  assert.equal(opened[0][1], 'gregal-doc-mine-w1', 'the personal document has its own window, apart from a project one with the same id');
});




test('a deck opens in the slide view, saves slides and downloads as PowerPoint', async () => {
  await load;
  const sent = [];
  const api = window.gregal.api;
  let deckEdit = null;
  window.gregalDeckView = { view: (box, doc, render, e) => { deckEdit = e; return { open() {}, apply() {} }; } };
  window.gregal.api = async (url, opts = {}) => {
    if (opts.body) sent.push([url, JSON.parse(opts.body)]);
    if (/^\/api\/docs\/k1(\?|$)/.test(url)) return json({ id: 'k1', title: 'Llançament', kind: 'deck', version: 1, blocks: [] });
    return api(url, opts);
  };
  try {
    edit = null;
    window.gregalDocs.open('k1', 'mine', true);
    await settle();
    assert.equal(edit, null, 'the text view is not used for a deck');
    assert.equal(deckEdit.tx('Diapositiva', 'Slide'), 'Slide');
    await deckEdit.put('s1', { layout: 'content', title: 'Fases' }, 2);
    await deckEdit.post('s1', { layout: 'title' });
    assert.deepEqual(sent, [
      ['/api/docs/k1/blocks/s1?scope=mine', { slide: { layout: 'content', title: 'Fases' }, base_version: 2 }],
      ['/api/docs/k1/blocks?scope=mine', { after: 's1', slide: { layout: 'title' } }],
    ]);
    assert.equal(byId('docsDownload').href, '/api/docs/k1/export?format=pptx&name=Llan%C3%A7ament.pptx&scope=mine');
    assert.equal(byId('docsDownload').textContent, 'Download as PowerPoint');
  } finally {
    window.gregal.api = api;
    byId('docsClose').click();
  }
});

test('a sheet opens in the grid view, saves cells and new sheets, and downloads as Excel', async () => {
  await load;
  const sent = [];
  const api = window.gregal.api;
  let sheetEdit = null, write = null;
  window.gregalSheetView = { view: (box, doc, render, e) => { sheetEdit = e; return { open(...a) { write = a; }, apply() {} }; } };
  window.gregal.api = async (url, opts = {}) => {
    if (opts.body) sent.push([url, JSON.parse(opts.body)]);
    if (/^\/api\/docs\/f1(\?|$)/.test(url)) return json({ id: 'f1', title: 'Pressupost', kind: 'sheet', version: 1, blocks: [] });
    return api(url, opts);
  };
  try {
    edit = null;
    window.gregalDocs.open('f1', 'mine', true);
    await settle();
    assert.equal(edit, null, 'the text view is not used for a sheet');
    assert.equal(write, null, 'no text block is opened in a new sheet');
    await sheetEdit.put('s1', { cells: { B2: '=B1*2' } }, 2);
    await sheetEdit.post('s1', { name: 'Full2' });
    assert.deepEqual(sent, [
      ['/api/docs/f1/blocks/s1?scope=mine', { cells: { B2: '=B1*2' }, base_version: 2 }],
      ['/api/docs/f1/blocks?scope=mine', { after: 's1', name: 'Full2' }],
    ]);
    assert.equal(byId('docsDownload').href, '/api/docs/f1/export?format=xlsx&name=Pressupost.xlsx&scope=mine');
    assert.equal(byId('docsDownload').textContent, 'Download as Excel');
  } finally {
    window.gregal.api = api;
    byId('docsClose').click();
  }
});


test('the page CSS takes every font, size and colour from the theme variables', async () => {
  await load;
  const css = document.head.children.map(s => s.textContent).join('');
  const rule = sel => {
    const m = [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].find(r => r[1].split(',').map(s => s.trim()).includes(sel));
    assert.ok(m, 'no rule for ' + sel);
    return m[2];
  };
  assert.match(rule('#docsBody.doc-paper'), /container-type:inline-size/);
  assert.match(rule('#docsBody.doc-paper'), /background:color-mix\(in srgb,var\(--ink\) 10%,var\(--panel\)\)/, 'a neutral background around the page, in both themes');
  const page = rule('#docsBody .doc-editor');
  // La pàgina és clara en els temes clars, com a Word (en els foscos, el test
  // de sota), i fa l'amplada A4 del docx o s'encongeix fins a l'amplada del panell.
  assert.match(page, /background:#fff/);
  assert.match(page, /--u:min\(1pt,100cqw \/ var\(--doc-page-w\)\)/);
  assert.match(page, /width:calc\(var\(--doc-page-w\) \* var\(--u\)\)/);
  assert.match(page, /margin:0 auto/);
  assert.match(page, /padding:calc\(var\(--doc-margin-top\) \* var\(--u\)\) calc\(var\(--doc-margin-side\) \* var\(--u\)\)/);
  assert.match(page, /font-family:var\(--doc-body-font\)/);
  assert.match(page, /font-size:calc\(var\(--doc-body-size\) \* var\(--u\)\)/);
  assert.match(page, /color:var\(--doc-text\)/);
  for (const n of [1, 2, 3]) {
    const h = rule('#docsBody .doc-editor h' + n);
    assert.match(h, new RegExp('font-size:calc\\(var\\(--doc-h' + n + '-size\\) \\* var\\(--u\\)\\)'));
    assert.match(h, new RegExp('color:var\\(--doc-h' + n + '-color\\)'));
  }
  assert.match(rule('#docsBody .doc-editor h1'), /font-family:var\(--doc-heading-font\)/);
  assert.match(rule('#docsBody .doc-editor p'), /margin:0 0 calc\(var\(--doc-space-after\) \* var\(--u\)\)/);
  assert.match(rule('#docsBody .doc-editor blockquote'), /border-left:.*var\(--doc-accent\)/);
  assert.match(rule('#docsBody .doc-editor blockquote'), /color:var\(--doc-muted\)/);
  assert.match(rule('#docsBody .doc-editor pre'), /background:var\(--doc-light\)/);
  assert.match(rule('#docsBody .doc-editor pre'), /font-family:var\(--doc-code-font\)/);
  assert.match(rule('#docsBody .doc-editor code'), /font-family:var\(--doc-code-font\)/);
  assert.match(rule('#docsBody .doc-editor td'), /border:.*var\(--doc-table-border\)/);
  assert.match(rule('#docsBody .doc-editor th'), /background:var\(--doc-primary\)/);
  assert.match(rule('#docsBody .doc-editor a'), /color:var\(--doc-accent\)/);
  assert.match(rule('#docsBody .doc-editor img'), /max-width:100%/);
  // Cap color escrit a mà a la pàgina (llevat del blanc del paper): tots surten del tema.
  for (const [, sel, decl] of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    if (sel.includes('.doc-page')) assert.doesNotMatch(decl.replace(/#fff\b/gi, ''), /#[0-9a-f]{3,8}\b/i, sel);
  }
  const bar = rule('#docsBody .doc-toolbar');
  assert.match(bar, /position:sticky/);
  assert.match(bar, /top:0/);
});

// attach.js, que baixa els enllaços amb la clau, no és a la finestra pròpia
// (doc-page.js): el panell baixa el document ell mateix, en tots dos llocs.
test('the download fetches the export with the key and saves it under the document name', async () => {
  await load;
  const api = window.gregal.api;
  const fetched = [];
  window.gregal.api = async (url, opts) => {
    if (!url.includes('/export')) return api(url, opts);
    fetched.push(url);
    return { ok: true, blob: async () => new Blob(['docx']) };
  };
  const later = globalThis.setTimeout;
  try {
    window.gregalDocs.open('w1', 'mine');
    await settle();
    assert.doesNotMatch(byId('docsPanel').innerHTML, /data-gregal-doc/, 'attach.js must not download it a second time');
    let prevented = false;
    globalThis.setTimeout = () => {};
    await byId('docsDownload').onclick({ preventDefault() { prevented = true; } });
    globalThis.setTimeout = later;
    assert.ok(prevented, 'the link is not followed without the key');
    assert.deepEqual(fetched, ['/api/docs/w1/export?format=docx&name=Carta.docx&scope=mine']);
    const save = made.at(-1);
    assert.equal(save.download, 'Carta.docx');
    assert.match(save.href, /^blob:/);
  } finally {
    globalThis.setTimeout = later;
    window.gregal.api = api;
    byId('docsClose').click();
  }
});

test('switching session closes a project document, keeps a personal one and reloads the home', async () => {
  await load;
  window.gregalDocs.changed({ id: 'p1', title: 'Pla' });
  await settle();
  listeners['gregal:session']({ detail: { id: 'altra' } });
  assert.equal(byId('docsPanel').hidden, true, 'the other project’s document is closed');

  window.gregalDocs.changed({ id: 'w1', title: 'Carta', scope: 'mine' });
  await settle();
  calls.length = 0;
  listeners['gregal:session']({ detail: { id: 'altra' } });
  await settle();
  assert.equal(byId('docsPanel').hidden, false, 'a personal document belongs to no project');
  assert.deepEqual(calls, [], 'and it is not reopened');

  const lists = [];
  window.gregalDocHome = { home: (box, l) => lists.push(l) };
  await byId('docsHomeBtn').click();
  listeners['gregal:session']({ detail: { id: 'altra' } });
  await settle();
  assert.equal(lists.length, 2, 'the home is drawn again for the new session');
  byId('docsClose').click();
});


// Un sol panell de feina al costat del xat (089): el document i l'ordinador dels vents
// (winds-workspace.js) s'avisen amb gregal:workpane i l'altre es tanca.
test('opening a document announces the docs pane, and the computer pane opening closes it', async () => {
  await load;
  dispatched.length = 0;
  window.gregalDocs.open('w1', 'mine');
  assert.ok(dispatched.some(e => e.type === 'gregal:workpane' && e.detail === 'docs'), 'the docs pane says it opened');
  assert.equal(byId('docsPanel').hidden, false);
  listeners['gregal:workpane']({ type: 'gregal:workpane', detail: 'docs' });
  assert.equal(byId('docsPanel').hidden, false, 'its own announcement does not close it');
  listeners['gregal:workpane']({ type: 'gregal:workpane', detail: 'computer' });
  assert.equal(byId('docsPanel').hidden, true, 'the computer pane takes its place');
});


test('in a dark theme a text document is a dark page, so it does not glare in the dark; light themes keep the white page', async () => {
  await load;
  const css = document.head.children.map(s => s.textContent).join('');
  const dark = [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].find(r => r[1].trim().startsWith(':root:not(') && r[1].trim().endsWith('#docsBody .doc-editor'));
  assert.ok(dark, 'a dark-theme rule for the page');
  const sel = dark[1].trim();
  for (const light of ['light', 'gpt', 'claude', 'mistral', 'gemini']) assert.ok(sel.includes(':not([data-theme="' + light + '"])'), 'light theme ' + light + ' keeps the white page');
  for (const t of ['dark', 'calma', 'opencode', 'grok']) assert.ok(!sel.includes('"' + t + '"'), t + ' is dark');
  assert.match(dark[2], /background:var\(--surface\)/);
  for (const v of ['--doc-text:var(--text)', '--doc-muted:var(--muted)', '--doc-h1-color:var(--ink)', '--doc-h2-color:var(--ink)', '--doc-h3-color:var(--ink)', '--doc-light:var(--surface-hi)', '--doc-table-border:var(--line-hi)']) assert.ok(dark[2].includes(v), v);
});

test('an attached Word file is a dark page in a dark theme too: its colours are inverted, and its images inverted back', () => {
  const index = require('node:fs').readFileSync(require('node:path').join(__dirname, '..', 'index.html'), 'utf8');
  const dark = ':root:not([data-theme="light"]):not([data-theme="gpt"]):not([data-theme="claude"]):not([data-theme="mistral"]):not([data-theme="gemini"]) ';
  const rule = sel => (index.split(dark + sel + ' {')[1] || '').split('}')[0];
  assert.match(rule('.doc-text .gregal-docx-wrapper > section.gregal-docx'), /filter:invert\(\.9\) hue-rotate\(180deg\)/);
  assert.match(rule('.doc-text .gregal-docx-wrapper > section.gregal-docx :is(img,svg)'), /filter:invert\(1\) hue-rotate\(180deg\)/);
});

// El selector de temes: llista els temes, desa el triat al document i
// torna a pintar la pàgina amb el tema nou; només els importats s'esborren.
test('the theme picker saves the chosen theme and repaints the page with it', async () => {
  await load;
  const api = window.gregal.api;
  const sent = [];
  const colors = { primary: '#111111', dark: '#222222', accent: '#333333', accent2: '#444444', light: '#EEEEEE' };
  window.gregal.api = async (url, opts = {}) => {
    if (url.startsWith('/api/doc-themes')) {
      return json({ default: 'default', items: [
        { name: 'default', label: 'Corporate blue', source: 'builtin', heading_font: 'Calibri', body_font: 'Calibri', colors, default: true },
        { name: 'office-informe', label: 'Informe', source: 'office', heading_font: 'Aptos', body_font: 'Aptos', colors, template: 'docx' },
      ] });
    }
    if (opts.method === 'PUT' && url.includes('/theme')) {
      sent.push([url, JSON.parse(opts.body)]);
      return json({ id: 'w1', theme: 'office-informe' });
    }
    if (url.startsWith('/api/docs/theme?name=office-informe')) return json({ vars: { '--doc-h1-color': '#ABCDEF' } });
    return api(url, opts);
  };
  try {
    window.gregalDocs.open('w1', 'mine');
    await settle();
    const from = made.length;
    await byId('docsTheme').onclick();
    assert.equal(byId('docsThemes').hidden, false);
    assert.equal(byId('docsTheme').attributes['aria-expanded'], 'true');
    const picks = made.slice(from).filter(e => e.className === 'theme-pick');
    assert.equal(picks.length, 2);
    assert.equal(made.slice(from).filter(e => e.className === 'theme-del').length, 1, 'only the imported theme can be removed');
    await picks[1].onclick();
    await settle();
    assert.deepEqual(sent, [['/api/docs/w1/theme?scope=mine', { theme: 'office-informe' }]]);
    assert.equal(byId('docsBody').props['--doc-h1-color'], '#ABCDEF');
  } finally {
    window.gregal.api = api;
    await byId('docsTheme').onclick();
  }
});

// El menú «Fitxer»: obre un fitxer d'Office com a document viu, en fa una
// còpia, en canvia el nom al lloc del títol i l'esborra; tot amb l'scope
// del document obert, i a l'inici només s'hi pot obrir un fitxer.
test('the File menu opens an Office file, copies, renames and deletes the document', async () => {
  await load;
  const api = window.gregal.api;
  const sent = [];
  const homes = [];
  const confirm = globalThis.confirm;
  window.gregal.api = async (url, opts = {}) => {
    if (opts.method && opts.method !== 'GET') sent.push([opts.method, url, typeof opts.body === 'string' ? JSON.parse(opts.body) : opts.body]);
    if (url.startsWith('/api/docs/import')) return json({ id: 'n1', title: 'Informe', kind: 'doc', blocks: [] });
    if (url.includes('/duplicate')) return json({ id: 'c1', title: 'Copy of Carta', kind: 'doc', blocks: [] });
    if (opts.method === 'PATCH') return json({ id: 'w1', title: JSON.parse(opts.body).title });
    if (opts.method === 'DELETE') return json({ ok: true });
    return api(url, opts);
  };
  const menu = async () => {
    const from = made.length;
    await byId('docsFile').onclick();
    assert.equal(byId('docsFileMenu').hidden, false);
    assert.equal(byId('docsFile').attributes['aria-expanded'], 'true');
    const items = made.slice(from).filter(e => e.className.startsWith('file-'));
    return Object.fromEntries(items.map(e => [e.className.slice(5), e]));
  };
  try {
    window.gregalDocs.open('w1', 'mine');
    await settle();
    assert.equal(byId('docsFile').textContent, 'File');
    let m = await menu();
    assert.deepEqual(Object.keys(m), ['open', 'dup', 'rename', 'download', 'delete']);
    assert.ok(Object.values(m).every(e => !e.hidden), 'every action is there for an open document');
    assert.equal(m.download.textContent, 'Download as Word (.docx)');

    // Obre un fitxer d'Office: el cos és el fitxer, el nom va a ?filename=.
    const file = { name: 'Informe 2027.docx' };
    calls.length = 0;
    await byId('docsImportFile').onchange({ target: { files: [file], value: 'C:\\fakepath\\Informe 2027.docx' } });
    await settle();
    assert.deepEqual(sent.at(-1), ['POST', '/api/docs/import?filename=Informe%202027.docx&scope=mine', file]);
    assert.ok(calls.includes('/api/docs/n1/stream?scope=mine'), 'the imported document opens');

    // Fes-ne una còpia: «Copy of …» en l'idioma de l'app, i s'obre la còpia.
    window.gregalDocs.open('w1', 'mine');
    await settle();
    m = await menu();
    calls.length = 0;
    await m.dup.onclick();
    await settle();
    assert.equal(byId('docsFileMenu').hidden, true, 'choosing closes the menu');
    assert.deepEqual(sent.at(-1), ['POST', '/api/docs/w1/duplicate?scope=mine', { title: 'Copy of Carta' }]);
    assert.ok(calls.includes('/api/docs/c1/stream?scope=mine'), 'the copy opens');

    // Canvia el nom: un camp al lloc del títol; Retorn el desa i la descàrrega pren el nom nou.
    window.gregalDocs.open('w1', 'mine');
    await settle();
    m = await menu();
    await m.rename.onclick();
    assert.equal(byId('docsRename').hidden, false);
    assert.equal(byId('docsList').hidden, true);
    assert.equal(byId('docsRename').value, 'Carta');
    byId('docsRename').value = '  Carta nova ';
    byId('docsRename').onkeydown({ key: 'Enter', preventDefault() {} });
    await settle();
    assert.deepEqual(sent.at(-1), ['PATCH', '/api/docs/w1?scope=mine', { title: 'Carta nova' }]);
    assert.equal(byId('docsRename').hidden, true);
    assert.equal(byId('docsList').hidden, false);
    assert.equal(byId('docsDownload').href, '/api/docs/w1/export?format=docx&name=Carta%20nova.docx&scope=mine');
    // Esc no desa res.
    m = await menu();
    await m.rename.onclick();
    byId('docsRename').value = 'Una altra';
    const before = sent.length;
    byId('docsRename').onkeydown({ key: 'Escape', preventDefault() {} });
    byId('docsRename').onblur();
    await settle();
    assert.equal(sent.length, before, 'Escape leaves the name as it was');

    // Esborra: només si la persona ho confirma, i després torna a l'inici.
    window.gregalDocHome = { home: (box, lists) => homes.push(lists) };
    globalThis.confirm = () => false;
    m = await menu();
    await m.delete.onclick();
    assert.equal(sent.length, before, 'nothing is deleted without confirming');
    globalThis.confirm = () => true;
    m = await menu();
    await m.delete.onclick();
    await settle();
    assert.deepEqual(sent.at(-1), ['DELETE', '/api/docs/w1?scope=mine', undefined]);
    assert.equal(homes.length, 1, 'back to the home after deleting');

    // A l'inici, només «Obre un fitxer d'Office», que va a «Els meus documents».
    m = await menu();
    assert.equal(m.open.hidden, false);
    for (const k of ['dup', 'rename', 'download', 'delete']) assert.equal(m[k].hidden, true, k + ' is hidden in the home');
    await byId('docsImportFile').onchange({ target: { files: [{ name: 'Pla.pptx' }], value: '' } });
    assert.equal(sent.at(-1)[1], '/api/docs/import?filename=Pla.pptx&scope=mine');
  } finally {
    globalThis.confirm = confirm;
    window.gregal.api = api;
    delete window.gregalDocHome;
    byId('docsClose').click();
  }
});

// Si el document s'esborra en una altra finestra, el stream ho diu i el
// panell torna a l'inici en lloc de tornar-lo a obrir.
test('a document deleted elsewhere goes back to the home', async () => {
  await load;
  const api = window.gregal.api;
  const homes = [];
  window.gregalDocHome = { home: (box, lists) => homes.push(lists) };
  let sent = false;
  window.gregal.api = async (url, opts) => {
    if (url.startsWith('/api/docs/r1/stream')) {
      return { ok: true, body: { getReader: () => ({ read: () => {
        if (sent) return new Promise(() => {});
        sent = true;
        return Promise.resolve({ done: false, value: new TextEncoder().encode('event: block\ndata: {"op":"remove","version":3,"author":"user"}\n\n') });
      } }) } };
    }
    return api(url, opts);
  };
  try {
    window.gregalDocs.open('r1', 'mine');
    await settle();
    await settle();
    assert.equal(homes.length, 1);
  } finally {
    window.gregal.api = api;
    delete window.gregalDocHome;
    byId('docsClose').click();
  }
});

// Un canvi de nom en una altra finestra arriba pel stream: la descàrrega pren el nom nou.
test('a rename elsewhere updates the download name', async () => {
  await load;
  const api = window.gregal.api;
  let sent = false;
  window.gregal.api = async (url, opts) => {
    if (url.startsWith('/api/docs/w1/stream')) {
      return { ok: true, body: { getReader: () => ({ read: () => {
        if (sent) return new Promise(() => {});
        sent = true;
        return Promise.resolve({ done: false, value: new TextEncoder().encode('event: block\ndata: {"op":"title","title":"Carta final","version":3,"author":"user"}\n\n') });
      } }) } };
    }
    return api(url, opts);
  };
  try {
    window.gregalDocs.open('w1', 'mine');
    await settle();
    await settle();
    assert.equal(byId('docsDownload').href, '/api/docs/w1/export?format=docx&name=Carta%20final.docx&scope=mine');
  } finally {
    window.gregal.api = api;
    byId('docsClose').click();
  }
});
