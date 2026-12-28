// La portada d'inici de Vents (winds-workspace.js) i la seva barra lateral: la
// pàgina sencera amb un DOM mínim i una API falsa, com winds.test.js.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');
const notes = require('./winds-notes.js');

class Element {
  constructor(tag, doc) { this.tagName = tag.toUpperCase(); this.doc = doc; this.children = []; this.attributes = {}; this.dataset = {}; this.style = { setProperty(k, v) { this[k] = v; } }; this.listeners = {}; this.value = ''; this.hidden = false; this.className = ''; this._text = ''; this.parentNode = null; this.namespaceURI = 'http://www.w3.org/2000/svg'; }
  setAttribute(k, v) { this.attributes[k] = String(v); if (k === 'class') this.className = String(v); }
  getAttribute(k) { return this.attributes[k] ?? null; }
  removeAttribute(k) { delete this.attributes[k]; }
  append(...nodes) { for (const n of nodes) { const e = typeof n === 'string' ? Object.assign(new Element('text', this.doc), { _text: n }) : n; e.remove(); e.parentNode = this; this.children.push(e); } this.layout(); }
  prepend(...nodes) { const old = this.children; this.children = []; this.append(...nodes); this.children.push(...old); }
  remove() { const p = this.parentNode; if (p) p.children = p.children.filter(c => c !== this); this.parentNode = null; p?.layout(); }
  replaceChildren(...nodes) { for (const c of this.children) c.parentNode = null; this.children = []; this._text = ''; this.layout(); this.append(...nodes); }
  // Una caixa que es desplaça, com un navegador que torna a fer el disseny a
  // cada canvi: cada node fa 20 px, la finestra en fa 100, i si el contingut
  // s'escurça el desplaçament queda retallat i no torna sol.
  get scrollHeight() { const count = n => n.children.reduce((a, c) => a + 1 + count(c), 0); return 20 * count(this); }
  get clientHeight() { return 100; }
  get scrollTop() { return this._scrollTop || 0; }
  set scrollTop(v) { this._scrollTop = Math.max(0, Math.min(v, this.scrollHeight - this.clientHeight)); }
  layout() { for (let n = this; n; n = n.parentNode) if (n._scrollTop) n.scrollTop = n._scrollTop; }
  // Com als navegadors: canviar `open` d'un <details> avisa amb un sol
  // «toggle» més tard, tant si ho fa la persona com el codi.
  get open() { return !!this._open; }
  set open(v) {
    if (!!v === this.open) return;
    this._open = !!v;
    if (this.tagName !== 'DETAILS' || this._toggling) return;
    this._toggling = true;
    setTimeout(() => { this._toggling = false; for (const f of this.listeners.toggle || []) f({ type: 'toggle', target: this }); }, 0);
  }
  before(n) { const p = this.parentNode; n.remove(); n.parentNode = p; p.children.splice(p.children.indexOf(this), 0, n); }
  replaceWith(n) { const p = this.parentNode; if (!p) return; const i = p.children.indexOf(this); n.remove(); n.parentNode = p; p.children[i] = n; this.parentNode = null; }
  get firstChild() { return this.children[0] || null; }
  get lastElementChild() { return this.children.at(-1) || null; }
  get lastChild() { return this.children.at(-1) || null; }
  get previousSibling() { const s = this.parentNode?.children || []; return s[s.indexOf(this) - 1] || null; }
  get isConnected() { let n = this; while (n.parentNode) n = n.parentNode; return n === this.doc.root || n === this.doc.body; }
  get textContent() { return this._text + this.children.map(n => n.textContent).join(''); }
  set textContent(v) { this.children = []; this._text = String(v); }
  set innerHTML(v) { this.children = []; this._html = String(v); }
  get innerHTML() { return this._html || ''; }
  get classList() { const names = () => this.className.split(' ').filter(Boolean); return { add: (...c) => { this.className = [...new Set([...names(), ...c])].join(' '); }, remove: c => { this.className = names().filter(x => x !== c).join(' '); }, toggle: (c, on = !names().includes(c)) => { on ? this.classList.add(c) : this.classList.remove(c); return on; }, contains: c => names().includes(c) }; }
  matches(s) { if (s.startsWith('#')) return this.attributes.id === s.slice(1); if (s.startsWith('.')) return s.slice(1).split('.').every(c => this.classList.contains(c)); return this.tagName.toLowerCase() === s; }
  querySelectorAll(s) { const last = s.trim().split(/\s+/).at(-1); return this.children.flatMap(n => [...(n.matches(last) ? [n] : []), ...n.querySelectorAll(last)]); }
  querySelector(s) { return this.querySelectorAll(s)[0] || null; }
  closest(s) { let n = this; while (n && !n.matches(s)) n = n.parentNode; return n; }
  addEventListener(k, f) { (this.listeners[k] ||= []).push(f); }
  async click() { if (this.onclick) await this.onclick({ target: this, stopPropagation() {} }); for (const f of this.listeners.click || []) await f({ target: this }); }
  requestSubmit() { return this.onsubmit && this.onsubmit({ preventDefault() {} }); }
  focus() {}
  showModal() { this.open = true; }
  close() { this.open = false; for (const f of this.listeners.close || []) f({ target: this }); }
  scrollIntoView() { const s = this.closest('.side-scroll'); if (s) s.scrollTop = s.scrollHeight; }
  getBoundingClientRect() { return { top: 0 }; }
}

const yesterday = new Date(Date.now() - 86400000).toISOString();
const winds = [
  { id: 'xaloc', name: 'Xaloc', color: '#F5B45D', role: 'Música', style: 'pso', squad: 'daily' },
  { id: 'gregal', name: 'Gregal', color: '#8193FF', role: 'Assistent', style: 'psn', squad: 'daily' },
];
const threads = [
  { wind: 'xaloc', name: 'company-xaloc-s2', title: 'Un concert per dissabte', at: yesterday, msgs: 4 },
  { wind: 'gregal', name: 'company-gregal', title: 'Organitza la setmana', at: '2026-10-01T09:00:00Z', msgs: 12 },
];

// Una resposta SSE `done` amb l'historial que el servidor hauria desat.
function stream(history) {
  const bytes = new TextEncoder().encode('event: done\ndata: ' + JSON.stringify({ history }) + '\n\n');
  let sent = false;
  return { ok: true, status: 200, body: { getReader: () => ({ read: async () => { if (sent) return { done: true }; sent = true; return { done: false, value: bytes }; }, cancel: async () => {}, releaseLock() {} }) } };
}

async function boot({ lang = 'en', api, setInterval, storage = {}, session = {}, css = () => '', extra = {} } = {}) {
  const events = {};
  // Com un MutationObserver: el test diu quin atribut ha canviat i en quin node.
  const observers = [];
  class MutationObserver { constructor(f) { this.f = f; } observe(target, opts) { observers.push({ f: this.f, target, opts }); } }
  const mutate = (target, attr) => { for (const o of observers) if (o.target === target && o.opts.attributeFilter?.includes(attr)) o.f([{ type: 'attributes', attributeName: attr }]); };
  const doc = { createElement: t => new Element(t, doc), createElementNS: (_, t) => new Element(t, doc), documentElement: { lang }, querySelector: () => null,
    addEventListener(k, f) { (events[k] ||= []).push(f); }, removeEventListener(k, f) { events[k] = (events[k] || []).filter(x => x !== f); }, dispatchEvent(e) { for (const f of events[e.type] || []) f(e); } };
  doc.root = new Element('root', doc);
  for (const id of ['ventsPage', 'side', 'workbench', 'racoPage', 'memoriaPage', 'publicacionsPage', 'prefsBtn']) { const n = new Element('div', doc); n.setAttribute('id', id); doc.root.append(n); }
  // Com a index.html: la barra dels vents és dins la part que es desplaça de #side.
  const scroller = new Element('div', doc), sideNav = new Element('div', doc);
  scroller.className = 'side-scroll'; sideNav.setAttribute('id', 'windContextNav');
  scroller.append(sideNav); doc.root.querySelector('#side').append(scroller);
  doc.getElementById = id => doc.root.querySelector('#' + id);
  doc.body = new Element('body', doc);
  const requests = [];
  const json = data => ({ ok: true, status: 200, json: async () => data, text: async () => JSON.stringify(data) });
  const window = {
    document: doc, gregalNotes: notes, addEventListener() {}, gregalGreeting: () => 'Good evening', ...extra,
    gregalWinds: { kitIcon: kit => ({ music: 'M6 11.5v-8', weather: 'M4.75 12.25h7' })[kit] || null, face: (w, large, mood, size) => { const n = new Element('svg', doc); if (w?.id) n.setAttribute('data-wind', w.id); n.setAttribute('data-mood', mood || 'idle'); n.dataset.wind = w?.name || ''; n.dataset.style = w?.style || ''; if (w?.kit) n.dataset.kit = w.kit; n.dataset.large = String(large); if (size) n.dataset.size = String(size); return n; }, moodOf: () => '', mood(svg, mood) { svg.setAttribute('data-mood', mood); return svg; }, seen() {}, watchNews(f) { this.onNews = f; }, news: [], hasNews(id) { return this.news.includes(id); }, setAvatarTheme(theme) { this.theme = theme; },
      // winds.js draws the real pickers (winds-avatar-picker.test.cjs); here only Free mode gets a pack one.
      avatarField(parent, w) { if (this.theme !== 'free') return null; const s = new Element('select', doc); s.setAttribute('id', 'windAvatar'); s.value = w?.avatar || 'cares'; parent.append(s); return s; },
      avatarPack(w) { return this.theme !== 'free' ? this.theme : w.avatar || 'cares'; },
      barretinaField(parent, w) { const wrap = new Element('label', doc), s = new Element('select', doc); s.setAttribute('id', 'windBarretina'); s.value = String(w.style || '')[3] || ''; wrap.append(s); parent.append(wrap); return s; } },
    api: async (url, opts = {}) => {
      const req = { url, method: opts.method || 'GET', body: opts.body ? JSON.parse(opts.body) : undefined };
      requests.push(req);
      const own = api && await api(req);
      if (own) return own;
      if (url === '/api/winds') return json({ winds });
      if (url === '/api/winds/threads') return json({ threads });
      if (url === '/api/winds/squads') return json({ squads: [] });
      if (url === '/api/winds/rotllanes') return json({ rotllanes: [] });
      if (url === '/api/winds/tidy') return json({ groups: [], test: [], unused: [] });
      if (url.startsWith('/api/winds/chat?')) return json({ history: [{ from: 'assistant', text: 'Fil antic de Gregal' }] });
      if (url === '/api/winds/sessions' && req.method === 'POST') return json({ wind: req.body.wind, name: 'company-' + req.body.wind + '-s9', sessions: [] });
      if (url === '/api/winds/session/open') return json({ wind: req.body.wind, name: req.body.name, history: [{ from: 'user', text: 'Un concert per dissabte' }, { from: 'assistant', text: 'Hi ha jazz al Born' }] });
      if (url === '/api/winds/chat/stream') return stream([{ from: 'user', text: req.body.message }, { from: 'assistant', text: 'Fet' }]);
      return json({});
    },
  };
  function Option(text, value) { const o = new Element('option', doc); o.textContent = text; o.value = value; return o; }
  // The page polls in the background (pending replies, the crew); those timers must not keep the test alive.
  const later = (f, ms) => { const h = setTimeout(f, ms); h.unref(); return h; };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds-library.js'), 'utf8'), {window,document:doc,Option,URL,setTimeout:later});
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds-approval.js'), 'utf8'), { window });
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds-workspace.js'), 'utf8'), {
    window, innerWidth:320, innerHeight:680, document: doc, console, URL, URLSearchParams, setInterval, setTimeout: later, clearTimeout, queueMicrotask, TextDecoder, Option, CustomEvent, MutationObserver, AbortController, btoa,
    ResizeObserver: class { observe() {} disconnect() {} },
    getComputedStyle: () => ({ getPropertyValue: css }), matchMedia: () => ({ matches: true }),
    sessionStorage: { getItem: k => session[k] ?? null, setItem(k,v) { session[k]=String(v); } }, localStorage: { getItem: k => storage[k] ?? null, setItem: (k, v) => { storage[k] = String(v); } },
    location: { hash: '', pathname: '/', search: '' }, history: { replaceState() {} }, navigator: { platform: 'Win32' }, requestAnimationFrame: f => f(),
  });
  await window.loadWindsPage();
  await settle();
  const page = doc.getElementById('ventsPage');
  return { window, doc, page, requests, mutate, nav: doc.getElementById('windContextNav'), scroller };
}
const settle = () => new Promise(r => setTimeout(r, 5));
async function chooseRecipient(f,key){
  await f.page.querySelector('.vw-recipient').click();
  const d=f.doc.body.querySelector('.vw-recipient-dialog');
  assert.equal(!!d?.open,true);
  const choice=d.querySelectorAll('.vw-recipient-row').find(b=>b.dataset.value===key);
  assert.ok(!!choice,'missing recipient '+key);
  await choice.click();
  assert.equal(d.open,false);
}
const byText = (root, sel, text) => root.querySelectorAll(sel).find(n => n.textContent.includes(text));
// Parlar amb un vent des de «Vents» (la barra ja no porta una fila per vent: les converses porten la seva cara).
const talkFromCrew = async (f, name) => { await byText(f.nav, 'button', 'Winds').click(); await settle(); return byText(byText(f.page, '.vw-member', name), 'button', 'Talk').click(); };

test('Vents restores drafts only once and keeps the selected chat on a return from Code', async () => {
  for (const chat of [null, 'company-gregal']) {
    const saved={draft:'Encara no està llest',chat,wind:chat?'gregal':null,recipient:'xaloc'};
    const session={gregal_vents_draft:JSON.stringify(saved)};
    const f=await boot({session});
    const text=()=>f.page.querySelector('.vw-composer').querySelector('textarea');
    assert.equal(text().value,saved.draft);
    assert.equal(!!f.page.querySelector('.vw-messages'),Boolean(chat));
    text().value='Text nou';
    text().oninput();
    await f.window.loadWindsPage();
    assert.equal(text().value,'Text nou');
    if (!chat) assert.equal(f.page.querySelector('.vw-recipient').dataset.value,'xaloc');
    assert.equal(!!f.page.querySelector('.vw-messages'),Boolean(chat));
    assert.ok(!f.requests.some(r=>r.url.endsWith('/stream')));
  }
});

test('opening Vents shows the start page: faces of the winds and the recent conversations, newest first', async () => {
  const f = await boot();
  assert.ok(!f.page.querySelector('.vw-messages'), 'not a thread');
  assert.ok(!f.requests.some(r => r.url.startsWith('/api/winds/chat?')), 'Gregal’s old thread is not loaded');
  assert.ok(f.page.querySelector('.vw-composer'));
  const faces = f.page.querySelector('.vw-start-faces').querySelectorAll('button').map(b => b.querySelector('span').textContent);
  assert.deepEqual(faces, ['Gregal', 'Xaloc'], 'Gregal first, then the other winds');
  const recent = f.page.querySelector('.vw-start-recent');
  assert.match(recent.textContent, /Recent conversations/);
  const rows = recent.querySelectorAll('button');
  assert.equal(rows.length, 2);
  assert.match(rows[0].textContent, /Un concert per dissabte/);
  assert.match(rows[0].textContent, /Xaloc · yesterday/);
  assert.match(rows[1].textContent, /Organitza la setmana/);
  assert.match(rows[1].textContent, /Gregal · /);
  assert.ok(f.page.querySelector('.vw-prompts'), 'the starting examples stay (on a phone, CSS lets the recent list take their place)');
  assert.ok(!f.requests.some(r => r.url === '/api/winds/avui'), '«Today» has its own page');
});



test('sending from the start page creates a new Gregal session first and sends the message there', async () => {
  const f = await boot();
  f.page.querySelector('textarea').value = 'Planeja el sopar';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  const created = f.requests.findIndex(r => r.url === '/api/winds/sessions' && r.method === 'POST');
  const sent = f.requests.findIndex(r => r.url === '/api/winds/chat/stream');
  assert.ok(created >= 0 && sent > created, 'the session is created before the message is sent');
  assert.deepEqual(f.requests[created].body, { wind: 'gregal' });
  assert.deepEqual(f.requests[sent].body, { wind: 'gregal', session: 'company-gregal-s9', message: 'Planeja el sopar' });
  assert.ok(!f.requests.some(r => r.url === '/api/winds/intent'), 'Gregal takes it, no routing step');
  assert.match(f.page.querySelector('.vw-messages').textContent, /Fet/, 'the page became the new conversation');
});

test('if the new session cannot be created, the text stays in the composer and nothing is sent', async () => {
  const f = await boot({ api: r => r.url === '/api/winds/sessions' && r.method === 'POST' ? { ok: false, status: 500, text: async () => 'boom' } : null });
  f.page.querySelector('textarea').value = 'Planeja el sopar';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.ok(!f.requests.some(r => r.url === '/api/winds/chat/stream'));
  assert.equal(f.page.querySelector('textarea').value, 'Planeja el sopar');
  assert.ok(!f.page.querySelector('.vw-messages'));
});

// Portada tranquil·la: el camp d'escriure primer; a sota, només Gregal i els
// vents de sempre (fins a 5), sense píndoles, i un enllaç a «Tots els vents».
// La barra lateral tampoc no porta la píndola de l'especialitat.
test('the start page puts the composer first and only a few winds under it, with a link to all of them', async () => {
  const many = [...winds, ...['mestral', 'ponent', 'garbi', 'tramuntana', 'llebeig', 'migjorn'].map((id, i) => ({ id, name: id[0].toUpperCase() + id.slice(1), color: '#7BBF6A', role: 'Rol ' + i, style: 'pso' }))];
  const f = await boot({ api: r => r.url === '/api/winds' ? { ok: true, status: 200, json: async () => ({ winds: many }) } : null });
  const kids = f.page.querySelector('.vw-content').children.map(c => c.className);
  const at = cls => kids.findIndex(k => String(k).split(' ').includes(cls));
  assert.ok(at('vw-composer') >= 0 && at('vw-start-winds') > at('vw-composer'), 'the winds come after the composer: ' + kids.join(' | '));
  const faces = f.page.querySelector('.vw-start-faces').querySelectorAll('button');
  assert.equal(faces.length, 5, 'five faces, not the whole crew');
  assert.equal(faces[0].querySelector('span').textContent, 'Gregal');
  assert.ok(!faces.some(b => b.querySelector('.vw-tag')), 'no coloured pills on the start page');
  assert.match(faces.find(b => b.title.includes('Rol')).title, /· Rol/, 'the speciality is in the tooltip');
  const all = f.page.querySelector('.vw-start-all');
  assert.ok(all, 'a link to every wind');
  assert.match(all.textContent, /All winds · 8/);
  assert.ok(!f.nav.querySelector('.vw-tag') && !f.nav.querySelector('.vw-nav-channel'), 'no pills in the sidebar, and no row per wind: the conversations carry the faces');
});

// 132 (com 133 a l'Android): tocar una cara repren el fil més nou del vent, o el seu xat de sempre; no en crea cap.
test('tapping a face resumes that wind’s newest thread, or its usual chat; a recent one opens through session/open', async () => {
  const f = await boot({ api: r => r.url === '/api/winds' ? { ok: true, status: 200, json: async () => ({ winds: [...winds, { id: 'mestral', name: 'Mestral', color: '#7BBF6A', style: 'pso' }] }) } : null });
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  assert.ok(!f.requests.some(r => r.url === '/api/winds/sessions' && r.method === 'POST'), 'no new conversation');
  assert.deepEqual(f.requests.find(r => r.url === '/api/winds/session/open').body, { wind: 'xaloc', name: 'company-xaloc-s2' });
  assert.ok(f.page.querySelector('.vw-messages'), 'a thread is open');
  assert.match(f.page.querySelector('.vw-top').textContent, /Xaloc/);
  assert.match(f.page.querySelector('.vw-messages').textContent, /Hi ha jazz al Born/);

  await byText(f.nav, 'button', 'New conversation').click();
  await settle();
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Mestral').click();
  await settle();
  assert.ok(f.requests.some(r => r.url === '/api/winds/chat?wind=mestral'), 'a wind with no thread opens its usual chat');
  assert.ok(!f.requests.some(r => r.url === '/api/winds/sessions' && r.method === 'POST'), 'still no new conversation');
  assert.match(f.page.querySelector('.vw-top').textContent, /Mestral/);

  await byText(f.nav, 'button', 'New conversation').click();
  await settle();
  assert.ok(!f.page.querySelector('.vw-messages'), '«New conversation» goes back to the start page');
  await byText(f.page.querySelector('.vw-start-recent'), 'button', 'Un concert per dissabte').click();
  await settle();
  assert.deepEqual(f.requests.find(r => r.url === '/api/winds/session/open').body, { wind: 'xaloc', name: 'company-xaloc-s2' });
  assert.match(f.page.querySelector('.vw-messages').textContent, /Hi ha jazz al Born/);
});


test('while a wind is answering, the start page opens the running conversation and keeps the text', async () => {
  let finish;
  const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? new Promise(res => { finish = () => res(stream([{ from: 'user', text: r.body.message }, { from: 'assistant', text: 'Fet' }])); }) : null });
  f.page.querySelector('textarea').value = 'Primera';
  const first = f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  await byText(f.nav, 'button', 'New conversation').click();
  await settle();
  f.page.querySelector('textarea').value = 'Segona';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.equal(f.requests.filter(r => r.url === '/api/winds/sessions' && r.method === 'POST').length, 1, 'no second conversation');
  assert.ok(f.page.querySelector('.vw-messages'), 'the running conversation is open');
  assert.equal(f.page.querySelector('textarea').value, 'Segona');

  await byText(f.nav, 'button', 'New conversation').click();
  await settle();
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Gregal').click();
  await settle();
  assert.equal(f.requests.filter(r => r.url === '/api/winds/sessions' && r.method === 'POST').length, 1, 'the busy wind’s face opens its running conversation');
  assert.ok(f.page.querySelector('.vw-messages'));
  finish();
  await first;
});

test('a wind that writes a live document opens it in the side panel, as one of my documents', async () => {
  const frames = 'event: doc_changed\ndata: {"id":"w1","title":"Carta","scope":"mine"}\n\n' +
    'event: done\ndata: ' + JSON.stringify({ history: [{ from: 'assistant', text: 'Fet' }] }) + '\n\n';
  const bytes = new TextEncoder().encode(frames);
  let sent = false;
  const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? { ok: true, status: 200, body: { getReader: () => ({ read: async () => { if (sent) return { done: true }; sent = true; return { done: false, value: bytes }; }, cancel: async () => {}, releaseLock() {} }) } } : null });
  const changed = [];
  f.window.gregalDocs = { changed: d => changed.push({ ...d }) };
  f.page.querySelector('textarea').value = 'Fes-me una carta';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.deepEqual(changed, [{ id: 'w1', title: 'Carta', scope: 'mine' }]);
  assert.match(f.page.querySelector('.vw-messages').textContent, /Fet/, 'the reply still arrives');
});



// A personal wind (no squad) with its own pack, on an account in Free mode or with a theme.
test('the Librarian reviews the selected wind and restores archived notes by ID', async () => {
  const f = await avatarBoot('free');
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  await byText(byText(f.page, '.vw-member', 'Xaloc'), 'button', 'Profile').click(); await settle();
  await byText(f.doc.body, 'button', 'Librarian').click(); await settle();
  const dialog = f.doc.body.children.at(-1);
  assert.ok(f.requests.some(r => r.url === '/api/winds/shelf?wind=xaloc&compact=1'));
  await byText(dialog, 'button', 'Review and clean now').click(); await settle();
  assert.equal(f.requests.findLast(r => r.url === '/api/winds/shelf?compact=1').body.action, 'review');
  await byText(dialog, 'button', 'Archived · 1').click(); await settle();
  expandShelfItem(dialog);
  await byText(dialog, 'button', 'Restore').click(); await settle();
  assert.deepEqual(f.requests.findLast(r => r.url === '/api/winds/shelf?compact=1').body,
    { wind: 'xaloc', action: 'restore', id: 'expired' });
});

test('a saved watch is marked and an existing study is read without a second POST', async () => {
  const f = await avatarBoot('free', true);
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  await byText(byText(f.page, '.vw-member', 'Xaloc'), 'button', 'Profile').click(); await settle();
  const profile = f.doc.body.children.at(-1);
  assert.equal(byText(profile, '.vw-trade-watch', 'Concerts').querySelector('button').disabled, true);
  await byText(profile, 'button', 'Make it more expert').click(); await settle();
  const dialog = f.doc.body.children.at(-1);
  assert.equal(dialog.querySelector('input').value, 'Jazz');
  assert.match(dialog.textContent, /Saved notes/);
  assert.equal(f.requests.filter(r => r.url === '/api/winds/expert' && r.method === 'POST').length, 0);
});

function avatarBoot(theme, trade = false, shelf = {}) {
  // More winds than the sidebar lists; the profiles are under «All winds».
  const mine = [{ id: 'xaloc', name: 'Xaloc', color: '#F5B45D', role: 'Música', style: 'pso', avatar: 'esperit' }, winds[1],
    { id: 'ponent', name: 'Ponent', color: '#EACF87', style: 'msn' }, { id: 'mestral', name: 'Mestral', color: '#BFCFA4', style: 'esn' }];
  const ok = data => ({ ok: true, status: 200, json: async () => data });
  return boot({ api: r => r.url === '/api/winds' && r.method === 'GET' ? ok({ winds: mine, avatarTheme: theme }) : isWindPost(r) ? ok({ wind: r.body })
    : trade && r.url.startsWith('/api/winds/profile?') ? ok({trade:{name_en:'Music',level:2,watches:[{label_en:'Concerts',enabled:true,time:'10:00'}]}})
    : trade && r.url.startsWith('/api/winds/expert?') ? ok({tema:'Jazz',fase:'fet',result:'Saved notes'})
    : r.url.startsWith('/api/winds/shelf') ? ok({...shelf,Archive:[{ID:'expired', Text:'Old odds', Kind:'obsolete'}]})
    : r.url === '/api/winds/tidy' ? ok({ groups: [], test: [], unused: [] }) : null });
}
const isWindPost = r => r.method === 'POST' && ['/api/winds', '/api/winds?create=1'].includes(r.url);
const lastWindPost = f => {
  const request = f.requests.findLast(isWindPost);
  assert.equal(request.url, request.body.id ? '/api/winds' : '/api/winds?create=1');
  return request.body;
};

test('in Free mode a wind’s profile and the create dialog let you pick its avatar pack', async () => {
  const f = await avatarBoot('free');
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  await byText(byText(f.page, '.vw-member', 'Xaloc'), 'button', 'Profile').click(); await settle();
  const pick = f.doc.body.querySelector('#windAvatar');
  assert.equal(pick.value, 'esperit');
  pick.value = 'cares'; await pick.onchange();
  assert.deepEqual([lastWindPost(f).id, lastWindPost(f).avatar], ['xaloc', 'cares']);
  await byText(f.page, 'button', 'Create a wind').click(); await settle();
  const dialog = f.doc.body.children.at(-1);
  dialog.querySelector('input').value = 'Lupa';
  dialog.querySelector('#windAvatar').value = 'esperit';
  await byText(dialog, 'button', 'Create wind').click();
  assert.deepEqual([lastWindPost(f).name, lastWindPost(f).avatar], ['Lupa', 'esperit']);
});


const changed = n => { for (const f of n.listeners.change || []) f({ target: n }); };




// 165: una frase omple el vent sencer; es revisa abans de crear-lo.
function creatorBoot(suggest) {
  const ok = data => ({ ok: true, status: 200, json: async () => data });
  return boot({ api: r => r.url === '/api/winds/suggest' ? suggest(r) : isWindPost(r) ? ok({ wind: r.body })
    : r.url === '/api/winds/tidy' ? ok({ groups: [], test: [], unused: [] }) : null });
}
async function openCreator(f) {
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  await byText(f.page, 'button', 'Create a wind').click(); await settle();
  return f.doc.body.children.at(-1);
}
const creatorFields = d => { const [name, role, tint] = d.querySelectorAll('input'), [describe, persona] = d.querySelectorAll('textarea'), [shape, eyes, mouth] = d.querySelectorAll('select'); return { name, role, tint, describe, persona, shape, eyes, mouth }; };

test('describing a wind fills the creator and its preview, and nothing is created until «Create wind»', async () => {
  let answer;
  const f = await creatorBoot(() => new Promise(r => { answer = r; }));
  const d = await openCreator(f), c = creatorFields(d);
  assert.match(d.textContent, /Describe your wind/);
  c.describe.value = 'un vent que m’ajudi amb receptes de temporada';
  const go = byText(d, 'button', 'Suggest');
  const pending = go.click(); await settle();
  assert.equal(go.disabled, true, 'disabled while the suggestion runs');
  assert.deepEqual(f.requests.find(r => r.url === '/api/winds/suggest').body, { description: 'un vent que m’ajudi amb receptes de temporada' });
  answer({ ok: true, status: 200, json: async () => ({ name: 'Fogó', role: 'Cuina de temporada', persona: 'Cuino amb calma.', style: 'etn', color: '#e8a040', kit: 'cooking' }) });
  await pending; await settle();
  assert.equal(go.disabled, false);
  assert.deepEqual([c.name.value, c.role.value, c.persona.value, c.tint.value, c.eyes.value, c.mouth.value, c.shape.value], ['Fogó', 'Cuina de temporada', 'Cuino amb calma.', '#e8a040', 'e', 't', 'n']);
  const preview = d.querySelector('.vw-wind-preview').querySelector('svg');
  assert.deepEqual([preview.dataset.wind, preview.dataset.style, preview.dataset.kit, preview.dataset.large], ['Fogó', 'etn', 'cooking', 'true'], 'the large clay face, with its trade');
  assert.ok(!f.requests.some(isWindPost), 'nothing created yet');
  await byText(d, 'button', 'Create wind').click();
  assert.deepEqual(lastWindPost(f), { name: 'Fogó', role: 'Cuina de temporada', persona: 'Cuino amb calma.', color: '#e8a040', style: 'etn' });
});





test('an old thread still loading cannot replace the new conversation from the start page', async () => {
  let release;
  const old = { ok: true, status: 200, json: async () => ({ history: [{ from: 'assistant', text: 'Fil antic de Gregal' }] }) };
  const f = await boot({ api: r => r.url === '/api/winds/chat?wind=gregal' ? new Promise(res => { release = () => res(old); }) : null });
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  const opening = byText(byText(f.page, '.vw-member', 'Gregal'), 'button', 'Talk').click();
  await byText(f.nav, 'button', 'New conversation').click();
  f.page.querySelector('textarea').value = 'Planeja el sopar';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  release();
  await opening;
  await settle();
  const text = f.page.querySelector('.vw-messages').textContent;
  assert.match(text, /Fet/);
  assert.doesNotMatch(text, /Fil antic de Gregal/);
});

test('a «Do» template starts one new Gregal conversation right away, even on a double tap', async () => {
  const f = await boot();
  await byText(f.nav, 'button', 'Work').click();
  await byText(f.page, '.vw-page-tab', 'Do').click();
  const card = f.page.querySelectorAll('.vw-fes-card').find(c => !c.querySelector('.vw-fes-form'));
  const main = card.querySelector('.vw-fes-main');
  main.click();
  main.click();
  await settle();
  const created = f.requests.filter(r => r.url === '/api/winds/sessions' && r.method === 'POST');
  assert.deepEqual(created.map(r => r.body), [{ wind: 'gregal' }]);
  const sent = f.requests.filter(r => r.url === '/api/winds/chat/stream');
  assert.equal(sent.length, 1);
  assert.ok(f.requests.indexOf(sent[0]) > f.requests.indexOf(created[0]));
});


// 180: les converses, a dalt, just sota Avui; la configuració, una sola fila a baix de tot.
// Les etiquetes de la barra en l'ordre del DOM (la fila de dalt, desplegada).
const navOrder = nav => nav.querySelector('.vw-nav-top').parentNode.children.flatMap(n => ['vw-nav-top', 'vw-nav-places', 'vw-nav-projects'].some(c => n.classList.contains(c)) ? n.children : [n]).map(n => n.classList.contains('vw-section-label') ? '§' + n.children[0].textContent : n.textContent);

// Redisseny de Vents: quatre llocs i una sola llista de converses per dies; cap vent hi surt dues vegades.
test('the sidebar reads Today · Winds · Work · Saved, then the conversations by day, the folded projects and Settings last', async () => {
  for (const [lang, words] of [['en', ['New conversation', 'Search', 'Today', 'Winds', 'Work', 'Saved', '§Yesterday', 'Un concert per dissabte', '§Earlier', 'Organitza la setmana', '§Projects', 'Settings']],
    ['ca', ['Nova conversa', 'Cerca', 'Avui', 'Vents', 'Feina', 'Desat', '§Ahir', 'Un concert per dissabte', '§Abans', 'Organitza la setmana', '§Projectes', 'Configuració']]]) {
    const f = await boot({ lang });
    const order = navOrder(f.nav);
    const at = words.map(w => order.findIndex(x => x.startsWith(w)));
    assert.ok(at.every(i => i >= 0), lang + ': every row is there: ' + JSON.stringify(order));
    assert.deepEqual([...at].sort((a, b) => a - b), at, lang + ': in this order: ' + JSON.stringify(order));
    assert.equal(order.at(-1), words.at(-1), lang + ': one Settings row, the last');
  }
});

const settingsBoot = (opts = {}) => {
  const seen = { prefs: [], shell: 'vents', closed: 0 };
  const extra = { open: () => null, gregalPanels: { prefs: { obre(id) { seen.prefs.push(id); } } }, gregal: { setView: v => { seen.shell = v; }, viewActual: () => seen.shell } };
  return boot({ ...opts, extra, api: r => r.url === '/api/ordinador/viewer' ? { ok: false, status: 404, text: async () => 'no_viewer' } : null }).then(f => Object.assign(f, { seen }));
};
const mountPrefs = async (f, id) => {
  const host = f.doc.createElement('div');
  await f.window.gregalWindWorkspace.mountSetting(id,host,()=>f.seen.closed++);
  return host;
};

test('the fallback settings entry opens the shared dialog without replacing the current page', async () => {
  for (const [lang,label] of [['ca','Configuració'],['en','Settings']]) {
    const f=await settingsBoot({lang});
    const before=f.page.querySelector('.vw-content');
    await byText(f.nav,'.vw-nav-item',label).click(); await settle();
    assert.deepEqual(f.seen.prefs,[undefined]);
    assert.equal(f.page.querySelector('.vw-content'),before);
    assert.equal(f.seen.shell,'vents');
    const rules=await mountPrefs(f,'windRules');
    const memory=await mountPrefs(f,'windMemory');
    assert.equal(rules.querySelectorAll('.vw-rule-add').length,3);
    assert.ok(memory.querySelector('.vw-apres'));
    assert.equal(f.seen.closed,0);
  }
});

test('workspace shortcuts dismiss settings before navigating',async()=>{
  const f=await settingsBoot();
  const host=await mountPrefs(f,'windTools');
  const open=async label=>{await byText(host,'button',label).click();await settle();};
  await open('Project memory');assert.equal(f.seen.shell,'memoria');
  await open('Gregal’s computer');assert.ok(f.doc.getElementById('workbench').querySelector('.vw-computer-pane'));
  assert.equal(f.seen.closed,2);
});

test('in Vents the gear is called Settings, with a key that relabelling keeps; in Codi it is left alone', async () => {
  for (const [lang, label] of [['en', 'Settings'], ['ca', 'Configuració']]) {
    const f = await boot({ lang, extra: { gregalProduct: 'vents' } });
    const gear = f.doc.getElementById('prefsBtn');
    assert.equal(gear.title, label, lang);
    assert.equal(gear.getAttribute('aria-label'), label, lang);
    assert.equal(gear.dataset.i18nTitle, 'nav.settings');
    assert.equal(gear.dataset.i18nAria, 'nav.settings');
  }
  const codi = await boot({ extra: { gregalProduct: 'codi' } });
  const gear = codi.doc.getElementById('prefsBtn');
  assert.equal(gear.title, undefined);
  assert.equal(gear.dataset.i18nTitle, undefined);
});

test('library and wiki breadcrumbs return to the workspace tab of the same dialog', async () => {
  for (const [lang,names,label] of [['en',['Library','Wiki'],'Settings'],['ca',['Biblioteca','Wiki'],'Configuració']]) {
    const f=await settingsBoot({lang});
    const host=await mountPrefs(f,'windTools');
    for (const name of names) {
      await byText(host,'button',name).click();await settle();
      assert.equal(byText(f.nav,'.vw-nav-item',label).getAttribute('aria-current'),'page');
      await byText(f.page.querySelector('.vw-top'),'button',label).click();
      assert.equal(f.seen.prefs.at(-1),'windTools');
    }
    assert.equal(f.seen.closed,2);
  }
});

// Les dotze darreres converses; la resta, darrere «Mostra'n més».
const manyThreads = Array.from({ length: 15 }, (_, i) => ({ wind: i % 2 ? 'xaloc' : 'gregal', name: 'company-s' + i, title: 'Solo ' + i, at: new Date(Date.now() - i * 3600000).toISOString(), msgs: 2 }));
const manyGroups = [{ id: 'fav', name: 'Favourite group', members: ['xaloc'] }, { id: 'g1', name: 'Group one', members: ['xaloc'] }, { id: 'g2', name: 'Group two', members: ['gregal'] }];
const manyApi = r => r.url === '/api/winds/threads' ? { ok: true, status: 200, json: async () => ({ threads: manyThreads }) }
  : r.url === '/api/winds/rotllanes' ? { ok: true, status: 200, json: async () => ({ rotllanes: manyGroups }) }
  : r.url === '/api/winds/meta' ? { ok: true, status: 200, json: async () => ({ meta: { favorites: ['rot:fav'] } }) } : null;
// El títol de cada conversa (la fila porta també quan, a la dreta).
const threadNames = f => f.nav.querySelectorAll('.vw-thread').map(n => (n.querySelector('.vw-thread-label') || n).textContent);

test('Conversations shows the favourites and the twelve latest threads, and «Show more (N)» unfolds the rest in place', async () => {
  const f = await boot({ api: manyApi });
  assert.deepEqual(threadNames(f), ['Favourite group', 'Solo 0', 'Solo 1', 'Solo 2', 'Solo 3', 'Solo 4', 'Solo 5', 'Solo 6', 'Solo 7', 'Solo 8', 'Solo 9', 'Solo 10', 'Solo 11'], 'favourites as before, then the latest twelve');
  const order = navOrder(f.nav);
  assert.ok(order.indexOf('§Starred') >= 0 && order.indexOf('§Starred') < order.findIndex(x => x.startsWith('Favourite group')), 'the favourites have their heading: ' + JSON.stringify(order));
  const more = byText(f.nav, 'button', 'Show more');
  assert.equal(more.textContent, 'Show more (5)');
  assert.equal(more.getAttribute('aria-expanded'), 'false');
  let bubbled = true;
  await more.onclick({ stopPropagation() { bubbled = false; } }); await settle();
  assert.ok(!bubbled, 'the click stops here: unfolding does not close the drawer or leave the page');
  assert.deepEqual(threadNames(f), ['Favourite group', 'Solo 0', 'Solo 1', 'Solo 2', 'Solo 3', 'Solo 4', 'Solo 5', 'Solo 6', 'Solo 7', 'Solo 8', 'Solo 9', 'Solo 10', 'Solo 11', 'Solo 12', 'Solo 13', 'Solo 14', 'Group one', 'Group two']);
  const less = byText(f.nav, 'button', 'Show less');
  assert.equal(less.getAttribute('aria-expanded'), 'true');
  assert.ok(navOrder(f.nav).indexOf('Show less') < navOrder(f.nav).indexOf('§Projects'), 'the toggle stays under the conversations');
  await less.click(); await settle();
  assert.equal(threadNames(f).length, 13, 'folded again');
  const few = await boot();
  assert.ok(!byText(few.nav, 'button', 'Show more'), 'with twelve or fewer there is nothing to unfold');
  const ca = await boot({ lang: 'ca', api: manyApi });
  await byText(ca.nav, 'button', 'Mostra’n més (5)').click(); await settle();
  assert.ok(byText(ca.nav, 'button', 'Mostra’n menys'));
});

test('the open conversation stays in the sidebar when it is older than the latest twelve', async () => {
  const f = await boot({ api: manyApi });
  await byText(f.nav, 'button', 'Show more').click(); await settle();
  await byText(f.nav, '.vw-thread', 'Group two').click(); await settle();
  await byText(f.nav, 'button', 'Show less').click(); await settle();
  assert.deepEqual(threadNames(f), ['Favourite group', 'Solo 0', 'Solo 1', 'Solo 2', 'Solo 3', 'Solo 4', 'Solo 5', 'Solo 6', 'Solo 7', 'Solo 8', 'Solo 9', 'Solo 10', 'Solo 11', 'Group two']);
  assert.equal(byText(f.nav, '.vw-thread', 'Group two').getAttribute('aria-current'), 'page');
  assert.equal(byText(f.nav, 'button', 'Show more').textContent, 'Show more (4)', 'the count leaves out the one on show');
});

// Els grups porten la data del seu últim missatge (ts de /api/winds/summaries, en segons) i es barregen amb les converses a soles.
test('under Conversations solo threads and groups are ordered together, newest first, and a group with no date goes last', async () => {
  const hours = h => Math.floor((Date.now() - h * 3600000) / 1000);
  const f = await boot({ api: r => r.url === '/api/winds/summaries' ? { ok: true, status: 200, json: async () => ({ items: [{ key: 'rot:g1', ts: hours(0.5), count: 3 }, { key: 'rot:g2', ts: hours(2.5), count: 1 }, { key: 'wind:xaloc', ts: hours(0), count: 1 }] }) }
    : r.url === '/api/winds/rotllanes' ? { ok: true, status: 200, json: async () => ({ rotllanes: [...manyGroups, { id: 'g3', name: 'Group three', members: ['gregal'] }] }) }
    : manyApi(r) });
  await byText(f.nav, 'button', 'Show more').click(); await settle();
  assert.deepEqual(threadNames(f), ['Favourite group', 'Solo 0', 'Group one', 'Solo 1', 'Solo 2', 'Group two', 'Solo 3', 'Solo 4', 'Solo 5', 'Solo 6', 'Solo 7', 'Solo 8', 'Solo 9', 'Solo 10', 'Solo 11', 'Solo 12', 'Solo 13', 'Solo 14', 'Group three']);
});

test('a conversation title is plain text: the markdown of the first line of a reply does not show (** ` # links)', async () => {
  const threads = [{ wind: 'gregal', name: 'company-md', title: 'Per aquesta nit: **Mistborn**, de `Sanderson` i [més](https://x.test)', at: new Date().toISOString(), msgs: 2 }];
  const f = await boot({ api: r => r.url === '/api/winds/threads' ? { ok: true, status: 200, json: async () => ({ threads }) } : null });
  assert.ok(threadNames(f).includes('Per aquesta nit: Mistborn, de Sanderson i més'), 'got ' + threadNames(f).join(' | '));
});




// L'ordinador al costat del xat (089): un torn que el fa servir l'obre en un panell de #workbench.
async function turnWith(...events) {
  const frames = [...events, ['done', { history: [{ from: 'assistant', text: 'Fet' }] }]].map(([k, d]) => 'event: ' + k + '\ndata: ' + JSON.stringify(d) + '\n\n').join('');
  const bytes = new TextEncoder().encode(frames);
  let sent = false;
  const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? { ok: true, status: 200, body: { getReader: () => ({ read: async () => { if (sent) return { done: true }; sent = true; return { done: false, value: bytes }; }, cancel: async () => {}, releaseLock() {} }) } } : null });
  const workpanes = [];
  f.doc.addEventListener('gregal:workpane', e => workpanes.push(e.detail));
  f.page.querySelector('textarea').value = 'Mira el temps a Girona';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  return { ...f, workpanes, pane: () => f.doc.getElementById('workbench').querySelector('.vw-computer-pane') };
}

test('a turn that uses the computer opens it live beside the chat, not in a dialog; the person can close it', async () => {
  const f = await turnWith(['activity', { phase: 'tool', tool: 'browser' }], ['activity', { phase: 'tool_done', tool: 'browser' }]);
  const pane = f.pane();
  assert.ok(pane, 'the computer pane is in the workbench');
  assert.equal(f.doc.body.querySelector('dialog'), null, 'no modal dialog');
  assert.ok(f.requests.some(r => r.url === '/api/ordinador/live'), 'it polls the live view');
  assert.match(pane.textContent, /Gregal’s computer/);
  await pane.querySelector('.vw-close').click();
  assert.equal(f.pane(), null, 'closed');
});






// 102: una aprovació al xat d'un vent és una targeta sota el vent: el pas, una vista prèvia del que farà i Permet / No.
async function askIn(ask, lang = 'en', answer = { ok: true, status: 200, json: async () => ({ ok: true, id: 'k1', state: 'approved' }) }, css) {
  const json = data => ({ ok: true, status: 200, json: async () => data });
  const f = await boot({ lang, css, api: r => r.url === '/api/winds/pending' ? json({ pending: [{ key: 'k1', type: 'approve', wind: 'xaloc', ...ask }] })
    : r.url === '/api/winds/answer' ? answer : null });
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  const card = f.page.querySelector('.vw-asks').querySelector('.vw-ask');
  return { ...f, card, preview: card?.querySelector('.vw-ask-preview'), corner: f.page.querySelector('.vw-wind-corner') };
}
const buttons = card => card.querySelector('.vw-ask-actions').querySelectorAll('button').map(b => b.textContent);

test('account approvals bind the revision and show the whole payload including recipients', async () => {
  const detail = JSON.stringify({ to: 'anna@example.org', body: 'https://example.org' });
  const f = await askIn({ name: 'connector', revision: 3, what: 'gmail_draft · personal', detail });
  assert.match(f.card.textContent, /connected account/);
  assert.match(f.card.textContent, /gmail_draft · personal/);
  assert.equal(f.preview.querySelector('code').textContent, detail);
  await byText(f.card, 'button', 'Allow').click();
  await settle();
  assert.deepEqual(f.requests.find(r => r.url === '/api/winds/answer').body, { key: 'k1', revision: 3, approve: true });
});

test('an approval for a command shows the step, the command itself and Allow / No, while the wind waits', async () => {
  const f = await askIn({ kind: 'install', name: 'bash', what: 'npm install -g serve', detail: 'npm install -g serve --prefix ~/.local' });
  assert.equal(f.card.querySelector('.vw-ask-step').textContent, 'Xaloc · Needs your permission', 'who asks and that it waits for you');
  assert.equal(f.preview.dataset.kind, 'command');
  assert.equal(f.preview.querySelector('code').textContent, 'npm install -g serve --prefix ~/.local', 'the whole command, not the short one');
  assert.deepEqual(buttons(f.card), ['Allow', 'No']);
  assert.equal(f.corner.dataset.mood, 'waiting');
});




test('Allow answers through /api/winds/answer, folds the card to one line and the wind nods', async () => {
  const f = await askIn({ kind: 'rule', name: 'write', what: 'write /home/anna/gregal/projectes/viatge/informe.md' });
  await byText(f.card, 'button', 'Allow').click();
  await settle();
  assert.deepEqual(f.requests.filter(r => r.url === '/api/winds/answer').map(r => r.body), [{ key: 'k1', approve: true }]);
  assert.equal(f.page.querySelector('.vw-asks').querySelector('.vw-ask'), null, 'the card is gone');
  const line = f.page.querySelector('.vw-ask-done');
  assert.equal(line.textContent, 'You allowed: informe.md');
  assert.ok(line.parentNode === f.page.querySelector('.vw-messages'), 'the line stays in the thread');
  assert.equal(f.corner.dataset.react, 'nod');
});


test('an unchanged pending poll preserves the free-form answer being typed', async () => {
  let poll;
  const question = {key: 'q1', type: 'question', query: 'Which folder?', wind: 'xaloc'};
  const f = await boot({
    setInterval(fn, ms) { if (ms === 8000) poll = fn; return 1; },
    api: r => r.url === '/api/winds/pending' ? {ok: true, json: async () => ({pending: [question]})} : null,
  });
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  const field = f.page.querySelector('.vw-ask-free');
  field.value = 'draft';
  poll();
  await settle();
  assert.ok(f.page.querySelector('.vw-ask-free') === field, 'poll replaced the active input');
  assert.equal(field.value, 'draft');
});

test('a project file uses the same path for the question and preview, and keeps the rule visible', async () => {
  const f = await askIn({kind: 'rule', name: 'edit', what: 'edit C:\\gregal\\projectes\\club\\notes.md', reason: 'Ask before editing'}, 'ca');
  assert.equal(f.preview.querySelector('strong').textContent, 'notes.md');
  assert.equal(f.preview.querySelector('small').textContent, 'Projectes › club');
  assert.equal(f.card.querySelector('strong').textContent, 'Vols que modifiqui notes.md?');
  assert.equal(f.card.querySelector('.vw-ask-why').textContent, 'Ask before editing');
});

test('one pending key accepts only one answer even with competing clicks', async () => {
  let finish;
  const reply = new Promise(resolve => { finish = resolve; });
  const f = await askIn({kind: 'system', name: 'bash'}, 'en', reply);
  const allow = byText(f.card, 'button', 'Allow').click();
  await byText(f.card, 'button', 'No').click();
  assert.equal(f.page.querySelector('.vw-ask-done'), null);
  finish({ok: true, json: async () => ({})});
  await allow;
  assert.deepEqual(f.requests.filter(r => r.url === '/api/winds/answer').map(r => r.body), [{key: 'k1', approve: true}]);
});

test('a failed answer stays available for a manual retry while the server lists it', async () => {
  const f = await askIn({ kind: 'install', name: 'bash', what: 'npm install -g serve' }, 'en',
    { ok: false, status: 503, text: async () => 'temporarily unavailable' });
  await byText(f.card, 'button', 'Allow').click();
  await settle();
  assert.equal(f.page.querySelector('.vw-ask-done'), null);
  assert.equal(f.corner.dataset.react, undefined);
  const retry = f.page.querySelector('.vw-ask');
  assert.ok(retry);
  await byText(retry, 'button', 'No').click();
  assert.deepEqual(f.requests.filter(r => r.url === '/api/winds/answer').map(r => r.body.approve), [true, false]);
});

test('a conflict refreshes pending decisions without confirming an expired approval', async () => {
  let pending = [{key: 'gone', type: 'approve', wind: 'xaloc', kind: 'install', name: 'bash'}];
  const f = await boot({api: r => {
    if (r.url === '/api/winds/pending') return {ok: true, json: async () => ({pending})};
    if (r.url === '/api/winds/answer') {
      pending = [];
      return {ok: false, status: 409, text: async () => 'no longer pending'};
    }
  }});
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  await byText(f.page.querySelector('.vw-ask'), 'button', 'Allow').click();
  await settle();
  assert.equal(f.page.querySelector('.vw-ask'), null);
  assert.equal(f.page.querySelector('.vw-ask-done'), null);
});

// 168: l'espera es veu a la cara del vent allà on surt, no només al seu xat, i en respondre torna a la d'abans.
test('a wind with a pending ask waits on its faces on the start page, the crew list and a group header, and goes back once answered', async () => {
  const group = { id: 'r1', name: 'La colla del concert', members: ['xaloc', 'gregal'] };
  const json = data => ({ ok: true, status: 200, json: async () => data });
  let pending = [{ key: 'k1', type: 'approve', wind: 'xaloc', kind: 'rule', name: 'write', what: 'write /tmp/informe.md', detail: '/tmp/informe.md' }];
  const f = await boot({ api: r => r.url === '/api/winds/pending' ? json({ pending })
    : r.url === '/api/winds/answer' ? (pending = [], json({}))
    : r.url === '/api/winds/tidy' ? json({ groups: [], test: [], unused: [] })
    : r.url === '/api/winds/rotllanes' ? json({ rotllanes: [group] })
    : r.url.startsWith('/api/winds/rotllana?') ? json({ history: [{ from: 'user', text: 'Anem-hi' }] }) : null });
  const moods = sel => Object.fromEntries(f.page.querySelector(sel).querySelectorAll('svg').map(s => [s.getAttribute('data-wind'), s.getAttribute('data-mood')]));
  assert.deepEqual(moods('.vw-start-faces'), { gregal: 'idle', xaloc: 'waiting' }, 'the start page');
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  assert.deepEqual(f.page.querySelectorAll('.vw-member').map(r => r.firstChild.getAttribute('data-mood')), ['waiting', 'idle'], 'the crew list');
  await byText(f.nav, 'button', 'La colla del concert').click(); await settle();
  assert.deepEqual(moods('.vw-owner-faces'), { xaloc: 'waiting', gregal: 'idle' }, 'the group header');
  await byText(f.page.querySelector('.vw-ask'), 'button', 'Allow').click(); await settle();
  assert.deepEqual(moods('.vw-owner-faces'), { xaloc: 'idle', gregal: 'idle' }, 'answered: back to the mood it had');
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  assert.deepEqual(f.page.querySelectorAll('.vw-member').map(r => r.firstChild.getAttribute('data-mood')), ['idle', 'idle']);
});


test('a wind’s conversation shows its state in the header: done after a turn, gone once you leave', async () => {
  const f = await boot();
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  assert.ok(f.page.querySelector('.vw-wind-mark').hidden, 'nothing before the first turn');
  assert.ok(f.page.querySelector('.wind-workspace').classList.contains('vw-wind-chat'), 'the page takes the wind’s colour');
  f.page.querySelector('textarea').value = 'Hola';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  const mark = f.page.querySelector('.vw-wind-mark');
  assert.equal(mark.textContent, 'Done');
  assert.ok(!mark.hidden);
  await byText(f.nav, 'button', 'New conversation').click();
  await settle();
  await byText(f.page.querySelector('.vw-start-recent'), 'button', 'Un concert per dissabte').click();
  await settle();
  assert.ok(f.page.querySelector('.vw-wind-mark').hidden, '«Done» goes away after leaving the conversation');
});


// 108: en un xat amb un vent, el vent és un de sol: la cara viu al costat del nom, a dalt, i les seves
// respostes no en porten; en un grup, cada missatge diu qui parla amb la seva cara.
const longChat = (n = 30) => Array.from({ length: n }, (_, i) => i % 2 ? { from: 'assistant', text: 'Resposta ' + i } : { from: 'user', text: 'Pregunta ' + i });
const facesOf = (root, name) => root.querySelectorAll('svg').filter(s => s.dataset.wind === name);


// El vent es queda tranquil·lament al costat del seu nom a la capçalera, sense volar per sobre del text en fer scroll.
async function windChat() {
  const json = data => ({ ok: true, status: 200, json: async () => data });
  const f = await boot({ api: r => r.url === '/api/winds/session/open' ? json({ wind: 'xaloc', name: r.body.name, history: longChat() }) : null });
  await byText(f.page.querySelector('.vw-start-recent'), 'button', 'Un concert per dissabte').click();
  await settle();
  const box = f.page.querySelector('.vw-messages');
  const scrollTo = top => { box.scrollTop = top; for (const fn of box.listeners.scroll || []) fn({ target: box }); };
  return { ...f, box, corner: () => f.page.querySelector('.vw-wind-corner'), scrollTo, bottom: () => scrollTo(box.scrollHeight) };
}
test('the wind stays calmly anchored next to its name in the header regardless of scroll', async () => {
  const f = await windChat();
  assert.equal(f.page.querySelector('.vw-corner-spot'), null, 'no floating corner spot over messages');
  assert.equal(f.corner().dataset.at, 'top', 'starts anchored at the header');
  f.bottom();
  assert.equal(f.corner().dataset.at, 'top', 'stays at the header when at the newest message');
  f.scrollTo(0);
  assert.equal(f.corner().dataset.at, 'top', 'stays at the header when scrolling up');
  assert.equal(facesOf(f.page, 'Xaloc').length, 1, 'still one face');
});

test('the corner wind CSS only enables scroll flight when vw-corner-active is set and has no bouncing vw-busy animation', () => {
  const css = fs.readFileSync(path.join(__dirname, 'winds-workspace.css'), 'utf8');
  assert.match(css, /\.wind-workspace\.vw-corner-active \.vw-wind-corner\[data-fly\]/, 'flight transitions are scoped to vw-corner-active');
  assert.doesNotMatch(css, /\.vw-wind-corner:is\([^)]*\) > \.winds-face \{ animation:vw-busy/, 'no bouncing vw-busy animation');
});


// 092: «Obre el xat» d'una novetat obre el xat del vent al missatge exacte i la marca com a llegida.
test('opening the chat from a news item lands on that message and marks the news read', async () => {
  let open;
  const json = data => ({ ok: true, status: 200, json: async () => data });
  const history = [{ id: 'm1', from: 'assistant', text: 'Bon dia' }, { id: 'm2', from: 'assistant', text: 'Hi ha jazz al Born' }, { id: 'm3', from: 'user', text: 'Gràcies' }];
  const f = await boot({
    extra: { gregalVentsActivity: { renderActivity(box, opts) { open = opts.onOpen; } } },
    api: r => r.url.startsWith('/api/winds/chat?') ? json({ session: 'company-xaloc', history })
      : r.url === '/api/winds/novetats?id=n-7' ? json({ novetat: { id: 'n-7', wind: 'xaloc', message_id: 'm2' } }) : null,
  });
  await byText(f.nav, 'button', 'Work').click();
  await settle();
  await byText(f.page.querySelector('.vw-page-tabs'), 'button', 'Activity').click();
  await settle();
  assert.ok(open, 'the activity view is drawn');
  await open({ kind: 'news', wind: 'xaloc', ref: 'n-7' }, 'chat');
  await settle();
  assert.equal(f.page.querySelector('.vw-messages').dataset.thread, 'company-xaloc');
  const focused = f.page.querySelectorAll('.vw-message-focus');
  assert.equal(focused.length, 1);
  assert.match(focused[0].textContent, /Hi ha jazz al Born/);
  assert.deepEqual(f.requests.filter(r => r.url === '/api/winds/novetats/read').map(r => [r.method, r.body]), [['POST', { ids: ['n-7'] }]]);
});





// 099: una novetat que arriba amb Vents obert es nota al moment.
const ponent = { id: 'n-9', wind: 'xaloc', name: 'Xaloc', text: '# Concerts\nHi ha **jazz** al Born dissabte', ts: 1, message_id: 'm2' };
async function hear(f, list) { f.window.gregalWinds.news.push(...list.map(n => n.wind)); await f.window.gregalWinds.onNews(list); await settle(); }
const toasts = f => f.doc.body.querySelectorAll('.vw-toast');



test('with the tab hidden a novetat is a system notification, not a toast; visible, a toast', async () => {
  const shown = [];
  class Notification { constructor(title, opts) { shown.push([title, opts.body]); } close() {} }
  Notification.permission = 'granted';
  const f = await boot({ extra: { Notification, focus() {} } });
  f.doc.hidden = true;
  await hear(f, [ponent]);
  assert.deepEqual(shown, [['Xaloc', 'Concerts Hi ha jazz al Born dissabte']]);
  assert.equal(toasts(f).length, 0);
  f.doc.hidden = false;
  await hear(f, [{ ...ponent, id: 'n-10' }]);
  assert.equal(shown.length, 1);
  assert.equal(toasts(f).length, 1);
});


test('notification permission is asked once, from a button in the toast, never on load', async () => {
  let asked = 0;
  class Notification {}
  Notification.permission = 'default';
  Notification.requestPermission = async () => { asked++; return 'granted'; };
  const storage = {};
  const f = await boot({ storage, extra: { Notification } });
  assert.equal(asked, 0, 'not on load');
  await hear(f, [ponent]);
  const allow = byText(toasts(f)[0], 'button', 'Notify me when I’m away');
  assert.ok(allow);
  await allow.click();
  await settle();
  assert.equal(asked, 1);
  assert.ok(!byText(toasts(f)[0], 'button', 'Notify me when I’m away'), 'the button goes');
  await hear(f, [{ ...ponent, id: 'n-11' }]);
  assert.ok(!toasts(f).some(n => byText(n, 'button', 'Notify me when I’m away')), 'asked once');
});





// 126: el lateral del xat d'un vent s'obre i es tanca quan vols. Cada torn és
// una resposta de la cua; el panell de documents (docs-panel.js) és fals:
// s'obre amb changed/open i la seva × avisa gregal:docsclosed, com el de debò.
async function paneChat(storage = {}) {
  const turns = [];
  const f = await boot({ storage, api: r => {
    if (r.url !== '/api/winds/chat/stream') return null;
    const frames = [...(turns.shift() || []), ['done', { history: [{ from: 'assistant', text: 'Fet' }] }]].map(([k, d]) => 'event: ' + k + '\ndata: ' + JSON.stringify(d) + '\n\n').join('');
    const bytes = new TextEncoder().encode(frames);
    let sent = false;
    return { ok: true, status: 200, body: { getReader: () => ({ read: async () => { if (sent) return { done: true }; sent = true; return { done: false, value: bytes }; }, cancel: async () => {}, releaseLock() {} }) } };
  } });
  const docs = f.doc.createElement('aside'), close = f.doc.createElement('button');
  docs.setAttribute('id', 'docsPanel'); close.setAttribute('id', 'docsClose'); docs.hidden = true; docs.append(close);
  f.doc.getElementById('workbench').append(docs);
  const show = () => { docs.hidden = false; f.doc.dispatchEvent(new CustomEvent('gregal:workpane', { detail: 'docs' })); };
  close.onclick = () => { docs.hidden = true; f.doc.dispatchEvent(new CustomEvent('gregal:docsclosed')); };
  const changed = [], opened = [];
  f.window.gregalDocs = { changed: d => { changed.push(d.id); show(); }, open: (id, scope) => { opened.push([id, scope]); show(); } };
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  const turn = async (...events) => { turns.push(events); f.page.querySelector('textarea').value = 'Fes-ho'; await f.page.querySelector('.vw-composer').requestSubmit(); await settle(); };
  return { ...f, docs, close, changed, opened, turn, toggle: () => f.page.querySelector('.vw-pane-toggle'), computer: () => f.doc.getElementById('workbench').querySelector('.vw-computer-pane') };
}
const letter = ['doc_changed', { id: 'w1', title: 'Carta', scope: 'mine' }];

test('a wind chat with a document has a header toggle that closes the side pane and reopens the same document', async () => {
  const f = await paneChat();
  // El botó del lateral dret hi és sempre (com el de l'esquerra); sense res obert encara, obre l'ordinador.
  assert.ok(f.toggle() && !f.toggle().hidden, 'the right-pane toggle is always in the header');
  assert.match(f.toggle().getAttribute('aria-label'), /computer|ordinador/);
  await f.turn(letter);
  assert.equal(f.docs.hidden, false, 'the document opens beside the chat');
  const tg = f.toggle();
  assert.ok(tg && !tg.hidden, 'the toggle is in the header');
  assert.equal(tg.getAttribute('aria-pressed'), 'true');
  assert.match(tg.getAttribute('aria-label'), /document/);
  await tg.click();
  assert.equal(f.docs.hidden, true, 'closed');
  assert.equal(f.toggle().getAttribute('aria-pressed'), 'false');
  await f.toggle().click();
  assert.deepEqual(f.opened, [['w1', 'mine']], 'the same document again');
  assert.equal(f.docs.hidden, false);
  assert.equal(f.toggle().getAttribute('aria-pressed'), 'true');
});




test('the computer closed with its × stays closed when a later turn uses it again; the header toggle and Esc close it too', async () => {
  const f = await paneChat();
  const browse = ['activity', { phase: 'tool', tool: 'browser' }];
  await f.turn(browse);
  assert.ok(f.computer(), 'a turn that uses the computer opens it');
  await f.computer().querySelector('.vw-close').click();
  assert.equal(f.computer(), null, 'the × closes it');
  await f.turn(browse);
  assert.equal(f.computer(), null, 'it does not reopen by itself on the next turn');
  assert.equal(f.toggle().dataset.fresh, 'true', 'the toggle marks there is something new');
  await f.toggle().click();
  assert.ok(f.computer(), 'the toggle brings it back');
  await f.toggle().click();
  assert.equal(f.computer(), null, 'and hides it again');
  await f.toggle().click();
  let prevented = false;
  for (const fn of f.computer().listeners.keydown) fn({ key: 'Escape', defaultPrevented: false, preventDefault() { prevented = true; } });
  assert.equal(f.computer(), null, 'Esc closes it');
  assert.ok(prevented);
  await f.turn(browse);
  assert.equal(f.computer(), null, 'closed with Esc, it stays closed too');
});

test('the computer opened from the header menu gets the header toggle, which closes it', async () => {
  const f = await boot({ extra: { open: () => null }, api: r => r.url === '/api/ordinador/viewer' ? { ok: false, status: 404, text: async () => 'no_viewer' } : null });
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  const pc = byText(f.page.querySelector('.vw-more-list'), 'button', 'computer');
  await pc.click();
  await settle();
  const pane = () => f.doc.getElementById('workbench').querySelector('.vw-computer-pane');
  assert.ok(pane(), 'the pane opens');
  const tg = f.page.querySelector('.vw-pane-toggle');
  assert.ok(tg && !tg.hidden, 'the toggle is in the header');
  assert.equal(tg.getAttribute('aria-pressed'), 'true');
  await tg.click();
  assert.equal(pane(), null, 'the toggle closes it');
});

test('desktop app: the header touching the right edge leaves room for the window buttons the system draws there', () => {
  const rules = cssRules('winds-workspace.css');
  const pad = sel => prop(rules.find(r => r.sel.replace(/\s+/g, ' ') === sel), 'padding-right');
  assert.equal(pad('body.desktop:not(.mac) .vw-top'), '148px', 'the chat header, with no side pane');
  assert.equal(pad('body.desktop.shell-winds:not(.mac) #workbench > :is(.vw-computer-pane, #docsPanel, #agentBrowser, #livePreview) > header'), '148px', 'the side pane header, so its × is not under the window close');
  assert.equal(pad('body.desktop.shell-winds:not(.mac) #workbench:has(> .vw-computer-pane, > :is(#docsPanel, #agentBrowser, #livePreview):not([hidden])) .vw-top'), '16px', 'with a side pane the chat header is not at the edge');
  const main = fs.readFileSync(path.join(__dirname, '../../../desktop/main.js'), 'utf8');
  assert.match(main, /const TITLEBAR_H = 56;/, 'the window buttons band these rules leave room for');
});

test('the side pane width is dragged within a minimum for chat and pane, and remembered', async () => {
  const storage = {};
  const f = await paneChat(storage);
  const bench = f.doc.getElementById('workbench');
  bench.getBoundingClientRect = () => ({ left: 0, width: 1200 });
  await f.turn(['activity', { phase: 'tool', tool: 'browser' }]);
  const grip = f.computer().querySelector('.vw-pane-grip');
  assert.ok(grip, 'the computer pane has a grip');
  assert.equal(grip.getAttribute('role'), 'separator');
  f.computer().getBoundingClientRect = () => ({ width: 500 });
  const key = k => grip.listeners.keydown[0]({ key: k, preventDefault() {} });
  key('ArrowLeft');
  assert.equal(bench.style['--work-pane-w'], '524px', 'wider');
  assert.equal(storage.gregal_work_pane_w, '524');
  for (let i = 0; i < 40; i++) key('ArrowLeft');
  assert.equal(bench.style['--work-pane-w'], '780px', 'the chat keeps 420 px');
  for (let i = 0; i < 40; i++) key('ArrowRight');
  assert.equal(bench.style['--work-pane-w'], '340px', 'the pane keeps 340 px');
  const moves = {};
  f.window.addEventListener = (k, fn) => { moves[k] = fn; };
  f.window.removeEventListener = () => {};
  grip.listeners.pointerdown[0]({ clientX: 700, preventDefault() {} });
  moves.pointermove({ clientX: 600 });
  moves.pointerup({ clientX: 650 });
  assert.equal(bench.style['--work-pane-w'], '550px', 'dragging the grip');
  assert.equal(storage.gregal_work_pane_w, '550');
  await f.turn(letter);
  assert.ok(f.docs.querySelector('.vw-pane-grip'), 'the document pane has the grip too');
  const again = await boot({ storage });
  assert.equal(again.doc.getElementById('workbench').style['--work-pane-w'], '550px', 'remembered');
  const css = fs.readFileSync(path.join(__dirname, 'winds-workspace.css'), 'utf8');
  assert.match(css, /@media\(max-width:1000px\) \{ \.vw-computer-pane \{[^}]*\} \.vw-pane-grip \{ display:none; \} \}/, 'no grip on the overlay of narrow screens');
});


// Les regles d'un full d'estil: selector → declaracions (les de dins d'una @media també hi són, amb el seu selector).
const cssRules = file => [...fs.readFileSync(path.join(__dirname, file), 'utf8').replace(/\/\*[\s\S]*?\*\//g, '').matchAll(/([^{}]+)\{([^{}]*)\}/g)].map(m => ({ sel: m[1].trim(), body: m[2] }));
const prop = (rule, name) => rule?.body.match(new RegExp('(?:^|;)\\s*' + name + '\\s*:\\s*([^;]+)'))?.[1].trim();


test('the computer has one name: the settings row, the header menu entry and the pane it opens say the same', async () => {
  const f = await boot({ extra: { open: () => null }, api: r => r.url === '/api/ordinador/viewer' ? { ok: false, status: 404, text: async () => 'no_viewer' } : null });
  await talkFromCrew(f, 'Gregal');
  await settle();
  const pc = byText(f.page.querySelector('.vw-more-list'), 'button', 'computer');
  const name = pc.textContent;
  const host = await mountPrefs(f, 'windTools');
  assert.ok(byText(host,'button',name));
  await pc.click();
  await settle();
  const pane = f.doc.getElementById('workbench').querySelector('.vw-computer-pane');
  assert.ok(pane, 'the pane opens');
  assert.equal(pane.querySelector('h2').textContent, name);
  assert.equal(pane.getAttribute('aria-label'), name);
});

test('the start page faces wrap instead of being cut', () => {
  const wide = fs.readFileSync(path.join(__dirname, 'winds-workspace.css'), 'utf8').match(/@media\(min-width:761px\) \{([^@]*)\}/)?.[1] || '';
  assert.match(wide, /\.vw-start-faces \{[^}]*flex-wrap:wrap/, 'on wide screens every face stays visible');
});









// 144: la resposta creix en un sol node, que en arribar es converteix en el missatge; el fil no es refà.
// El torn arriba un esdeveniment per lectura; `each(i)` mira la pàgina just abans de la lectura i.
function slowStream(frames, each) {
  const bytes = frames.map(([k, d]) => new TextEncoder().encode('event: ' + k + '\ndata: ' + JSON.stringify(d) + '\n\n'));
  let i = 0;
  return { ok: true, status: 200, body: { getReader: () => ({ read: async () => { each(i); return i < bytes.length ? { done: false, value: bytes[i++] } : { done: true }; }, cancel: async () => {}, releaseLock() {} }) } };
}
const fifty = Array.from({ length: 50 }, (_, i) => 'mot' + i + ' ');
const replyRows = f => f.page.querySelector('.vw-messages').querySelectorAll('article').filter(a => !a.classList.contains('vw-user'));

test('a streamed reply grows in one node that becomes the final message: the face and dots stay, the thread is not rebuilt', async () => {
  const group = { id: 'r1', name: 'La colla del concert', members: ['xaloc', 'gregal'] };
  const json = data => ({ ok: true, status: 200, json: async () => data });
  const saved = [{ from: 'user', text: 'Anem-hi' }, { from: 'xaloc', speaker_id: 'xaloc', text: fifty.join('').trim() }];
  const frames = [['phase', { phase: 'speaker:xaloc' }], ...fifty.map(token => ['token', { token }]), ['reply', { wind: 'xaloc', history: saved }], ['done', { history: saved }]];
  const seen = []; let thread;
  const f = await boot({ api: r => r.url === '/api/winds/rotllanes' ? json({ rotllanes: [group] })
    : r.url.startsWith('/api/winds/rotllana?') ? json({ history: [] })
    : r.url === '/api/winds/rotllana/stream' ? slowStream(frames, i => { const n = f.page.querySelector('.vw-pending'); if (!i) thread = f.page.querySelector('.vw-messages'); seen[i] = { n, face: n?.firstChild, dots: n?.querySelector('.vw-thinking-dots'), text: n?.textContent || '' }; }) : null });
  await byText(f.nav, 'button', 'La colla del concert').click();
  await settle();
  // The thread as it is once the turn has started (sending your message draws it).
  f.page.querySelector('textarea').value = 'Anem-hi';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  // seen[k + 1] is the page once token k has arrived.
  const live = seen[2].n;
  assert.ok(live, 'the reply is on the page while it streams');
  for (let k = 1; k <= 50; k++) {
    assert.ok(seen[k + 1].n === live, 'token ' + k + ': the same node');
    assert.ok(seen[k + 1].face === seen[2].face, 'token ' + k + ': the same face');
    assert.ok(seen[k + 1].dots === seen[2].dots, 'token ' + k + ': the same dots');
    assert.match(seen[k + 1].text, new RegExp('mot' + (k - 1) + '\\b'), 'token ' + k + ' is shown');
  }
  assert.ok(replyRows(f).at(-1) === live, 'the reply that landed is the node that grew');
  assert.ok(!live.classList.contains('vw-pending'));
  assert.match(live.textContent, /mot49/);
  assert.ok(f.page.querySelector('.vw-messages') === thread, 'the thread is the same, not repainted from scratch');
  assert.equal(f.page.querySelectorAll('.vw-pending').length, 0);
});


test('while a reply streams the thread stays pinned to the end, and does not pull you down once you scroll up', async () => {
  // Like a browser: the text makes the thread taller (two pixels per character).
  const height = Object.getOwnPropertyDescriptor(Element.prototype, 'scrollHeight');
  Object.defineProperty(Element.prototype, 'scrollHeight', { configurable: true, get() { return height.get.call(this) + (this.classList.contains('vw-messages') ? 2 * this.textContent.length : 0); } });
  try {
    for (const scrollUpAt of [null, 20]) {
      const saved = [{ from: 'user', text: 'Hola' }, { from: 'assistant', text: fifty.join('').trim() }];
      const frames = [...fifty.map(token => ['token', { token }]), ['done', { history: saved }]];
      const tops = [];
      const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? slowStream(frames, i => {
        const box = f.page.querySelector('.vw-messages');
        if (i === scrollUpAt) box.scrollTop = 0;
        tops[i] = [box.scrollTop, box.scrollHeight - box.clientHeight];
      }) : null });
      await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
      await settle();
      f.page.querySelector('textarea').value = 'Hola';
      await f.page.querySelector('.vw-composer').requestSubmit();
      await settle();
      const box = f.page.querySelector('.vw-messages'), end = box.scrollHeight - box.clientHeight;
      if (scrollUpAt === null) {
        for (let i = 2; i <= 50; i++) assert.equal(tops[i][0], tops[i][1], 'read ' + i + ': at the end');
        assert.ok(tops[50][1] > tops[10][1], 'the thread grew while it streamed');
        assert.equal(box.scrollTop, end, 'still at the end when the reply lands');
      } else {
        for (let i = scrollUpAt + 1; i <= 50; i++) assert.equal(tops[i][0], 0, 'read ' + i + ': left where the person scrolled');
        assert.equal(box.scrollTop, 0, 'the landed reply does not pull them down');
      }
    }
  } finally { Object.defineProperty(Element.prototype, 'scrollHeight', height); }
});


// 128: un sol capçal per a tots els vents. La forma del capçal (classes, sense textos) i el menú «⋯».
const shape = n => n.getAttribute('role') === 'menu' ? [n.className] : [n.className, ...n.children.filter(c => c.tagName !== 'TEXT').map(shape)];





test('lost headers, gateway errors and incomplete streams reopen the saved chat without a retry', async () => {
  for (const reason of ['headers', 'gateway', 'eof']) {
    let sent = false;
    const f = await boot({ api: r => {
      if (r.url === '/api/winds/chat/stream') {
        sent = true;
        if (reason === 'headers') throw new Error('disconnected');
        if (reason === 'gateway') return { ok: false, status: 502, text: async () => 'gateway' };
        return { ok: true, body: { getReader: () => ({ read: async () => ({done:true}), cancel() {}, releaseLock() {} }) } };
      }
      if (sent && r.url.startsWith('/api/winds/chat?')) return {ok:true, json:async()=>({history:[{from:'pet',id:'m-new',text:'Saved reply'}]})};
      return null;
    }});
    await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
    await settle();
    f.page.querySelector('textarea').value = 'Check';
    await f.page.querySelector('.vw-composer').requestSubmit();
    await settle();
    assert.equal(f.requests.filter(r => r.url === '/api/winds/chat/stream').length, 1, reason);
    assert.equal(f.page.querySelector('.vw-failed'), null, reason);
    assert.match(f.page.querySelector('.vw-messages').textContent, /Saved reply/, reason);
  }
});

const failing = r => r.url === '/api/winds/chat/stream' ? { ok: false, status: 400, text: async () => 'boom', json: async () => ({}) } : null;
test('a failed turn shakes the wind and shows in the thread as its bubble with a retry, not as red text under the composer', async () => {
  let fail = true;
  const f = await boot({ api: r => fail ? failing(r) : null });
  await byText(f.page.querySelector('.vw-start-faces'), 'button', 'Xaloc').click();
  await settle();
  f.page.querySelector('textarea').value = 'Book the jam';
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.equal(f.page.querySelector('.vw-wind-corner').dataset.react, 'shake');
  const status = f.page.querySelector('.vw-status');
  assert.equal(status.textContent, '', 'nothing under the composer');
  assert.notEqual(status.getAttribute('role'), 'alert');
  const box = f.page.querySelector('.vw-messages'), row = box.querySelector('.vw-failed');
  assert.ok(row, 'the failure is in the thread');
  assert.equal(row.querySelector('strong').textContent, 'Xaloc', 'spoken by the wind');
  assert.match(row.textContent, /I couldn’t get to it/);
  assert.equal(row.getAttribute('role'), 'alert');
  assert.ok(box.querySelectorAll('.vw-user').some(n => n.textContent.includes('Book the jam')), 'your message stays in the thread');
  assert.equal(f.page.querySelector('textarea').value, '', 'and is not put back in the composer');
  fail = false;
  await byText(row, 'button', 'Try again').click();
  await settle();
  assert.deepEqual(f.requests.filter(r => r.url === '/api/winds/chat/stream').map(r => r.body.message), ['Book the jam', 'Book the jam']);
  assert.equal(f.page.querySelector('.vw-failed'), null, 'gone once it works');
  assert.equal(f.page.querySelector('.vw-messages').querySelectorAll('.vw-user').filter(n => n.textContent.includes('Book the jam')).length, 1, 'your message once');
});



// 136: Feina. Una feina en marxa és una targeta amb la cara de qui la porta que s'obre al lloc;
// el que han fet els vents és dins Fet, i Desat ja no ho repeteix.
const running = { id: 't1', task: 'Build the club site', status: 'working', agents: { builder: 'Xaloc' }, workspace: 'C:/ws/club',
  events: [{ type: 'tool', agent: 'builder', activity: 'write', message: '{"file_path":"C:/ws/club/index.html"}' }, { type: 'tool_result', agent: 'builder', path: 'C:/ws/club/index.html' }] };
const withTasks = list => r => r.url.startsWith('/api/winds/tasks') ? { ok: true, status: 200, json: async () => ({ tasks: list }) } : null;

test('paused tasks keep their own thread and never appear as done or still working', async () => {
  const stuck = { id: 'enc-test', task: 'Review a file', thread: 'wind:xaloc', session: 'company-xaloc-s42', state: 'blocked', status: 'failed', error: 'stuck' };
  const waiting = { ...stuck, id: 'enc-other', task: 'Waiting task', state: 'waiting', status: 'running', error: '' };
  const failed = { ...stuck, id: 'enc-failed', task: 'Actual failure', state: 'failed', error: 'error' };
  const f = await boot({ api: withTasks([stuck, waiting, failed]) });
  await byText(f.nav, 'button', 'Work').click();
  await settle();
  const paused = f.page.querySelector('.vw-feina-paused');
  assert.equal(paused.querySelectorAll('.vw-task-row').length, 2);
  assert.match(paused.textContent, /Paused after repeated steps/);
  assert.match(paused.textContent, /Awaiting a decision/);
  assert.equal(f.page.querySelector('.vw-feina-now'), null);
  const done = f.page.querySelector('.vw-feina-done');
  assert.match(done.textContent, /Actual failure/);
  assert.doesNotMatch(done.textContent, /Review a file|Waiting task/);
  await paused.querySelector('.vw-task-row').click();
  await settle();
  assert.ok(f.requests.some(r => r.url === '/api/winds/chat?wind=xaloc&session=company-xaloc-s42'));
});

test('a running task in Work is a card with its owner’s face that opens in place to its steps and links', async () => {
  const f = await boot({ api: withTasks([running, { ...running }]) });
  await byText(f.nav, 'button', 'Work').click();
  await settle();
  const card = f.page.querySelector('.vw-feina-now').querySelector('.vw-feina-card');
  assert.ok(card, 'the running task is a card under Now');
  assert.equal(f.page.querySelectorAll('.vw-feina-card').length,1,'each task ID has one card');
  assert.equal(byText(f.nav, 'button', 'Work').querySelector('.vw-nav-live').textContent,'1');
  const head = card.querySelector('.vw-feina-card-head'), body = card.querySelector('.vw-feina-card-body');
  assert.equal(head.querySelector('svg').dataset.wind, 'Xaloc', 'the owner’s face');
  assert.match(head.textContent, /Build the club site/);
  assert.equal(head.getAttribute('aria-expanded'), 'false');
  assert.equal(body.inert, true, 'closed, its links are out of reach');
  await head.click();
  assert.equal(head.getAttribute('aria-expanded'), 'true');
  assert.ok(card.classList.contains('open'));
  assert.equal(body.inert, false);
  assert.match(body.querySelector('.vw-feina-steps').textContent, /Writing files/, 'its steps');
  assert.ok(byText(body, 'button', 'index.html'), 'a link to the file it made');
  assert.equal(f.page.querySelector('h1').textContent, 'Work', 'it opened in place');
  await head.click();
  assert.equal(head.getAttribute('aria-expanded'), 'false', 'and closes again');
  await byText(body, 'button', 'Open the task').click();
  await settle();
  assert.equal(f.page.querySelector('h1').textContent, 'Build the club site', 'the link opens the whole task');
});




const css = () => fs.readFileSync(path.join(__dirname, 'winds-workspace.css'), 'utf8');
const mediaList = (text, query) => [...text.matchAll(new RegExp('@media\\(' + query.replace(/[()]/g, '\\$&') + '\\) ?\\{', 'g'))].map(m => { let depth = 0; for (let i = m.index + m[0].length - 1; i < text.length; i++) { if (text[i] === '{') depth++; else if (text[i] === '}' && --depth === 0) return text.slice(m.index + m[0].length, i); } return ''; });
const mediaBlocks = (text, query) => mediaList(text, query).join('\n');



test('a wind answering right now has a dot on its start face, in its colour and named for screen readers; it goes when the turn ends', async () => {
  let finish;
  const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? new Promise(res => { finish = () => res(stream([{ from: 'user', text: r.body.message }, { from: 'assistant', text: 'Fet' }])); }) : null });
  f.page.querySelector('textarea').value = 'Primera';
  const first = f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  await byText(f.nav, 'button', 'New conversation').click();
  await settle();
  const faceOf = name => byText(f.page.querySelector('.vw-start-faces'), 'button', name);
  const dot = faceOf('Gregal').querySelector('.vw-busy-dot');
  assert.ok(dot, 'Gregal is answering: its face has the dot');
  assert.equal(dot.style['--c'], '#8193FF');
  assert.equal(dot.textContent, 'Working…');
  assert.ok(!faceOf('Xaloc').querySelector('.vw-busy-dot'), 'a quiet wind has none');
  finish();
  await first;
  await settle();
  assert.ok(!faceOf('Gregal').querySelector('.vw-busy-dot'), 'the dot goes once the turn ends');
  assert.match(mediaBlocks(css(), 'prefers-reduced-motion:no-preference'), /\.vw-busy-dot \{[^}]*animation:/, 'the dot pulses only with motion allowed');
});



// 132: El pati, a la barra de baix i a «Vents» (redisseny: a la barra lateral era una entrada més), amb el Racó a dins.
test('El pati sits in the bottom bar and on the Winds page, not under «Settings & more», and the Racó is folded into it', async () => {
  const views = [];
  const f = await boot({ extra: { gregal: { setView: v => views.push(v) } } });
  assert.ok(!byText(f.nav, '.vw-nav-item', 'Playground') && !f.nav.querySelector('details'), 'the sidebar keeps to four places, in no menu');
  assert.ok(!byText(f.nav, '.vw-nav-item', 'The winds’ corner'), 'the Racó has no row of its own');
  const bottom = f.page.querySelector('.vw-mobile-nav');
  assert.deepEqual(bottom.querySelectorAll('button').map(b => b.textContent), ['Home', 'Today', 'Work', 'Saved', 'Play', 'Winds']);
  assert.equal(byText(bottom, 'button', 'Home').dataset.selected, 'true', 'the start page has its tab, highlighted');
  assert.equal(byText(bottom, 'button', 'Home').getAttribute('aria-current'), 'page');
  assert.match(mediaBlocks(css(), 'max-width:760px'), /\.vw-mobile-nav \{[^}]*grid-template-columns:repeat\(6,/, 'six tabs, one column each');

  await byText(bottom, 'button', 'Play').click();
  await settle();
  assert.equal(byText(f.page.querySelector('.vw-mobile-nav'), 'button', 'Play').dataset.selected, 'true');
  assert.equal(byText(f.nav, '.vw-nav-item', 'Winds').getAttribute('aria-current'), 'page', 'Winds is marked: the playground lives there');
  assert.equal(byText(f.nav, '.vw-nav-item', 'Settings').getAttribute('aria-current'), 'false', 'Settings is not marked for El pati');
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  assert.ok(byText(f.page.querySelector('.vw-crew-more'), 'button', 'Playground'), 'the Winds page opens El pati');
  await byText(f.page.querySelector('.vw-crew-more'), 'button', 'Playground').click(); await settle();
  await byText(f.page.querySelector('.vw-content'), 'button', 'The winds’ corner').click();
  assert.deepEqual(views, ['raco'], 'the Racó opens from inside El pati');
});


// 175: a 375 px cada columna de la barra de baix deixa uns 54 px per a l'etiqueta
// de --t1, 11,5 px (repeat(6,…), 6 px de vora i 2 px d'espai): hi caben unes 8 lletres;
// «Playground» (10) sortia «Playgro…».
test('at 375 px no bottom-bar label is cut short, in English or Catalan', async () => {
  assert.match(mediaBlocks(css(), 'max-width:760px'), /\.vw-mobile-nav button \{[^}]*font-size:var\(--t1\)/, 'the width estimate assumes --t1 (11.5 px) labels');
  for (const lang of ['en', 'ca']) {
    const f = await boot({ lang });
    const labels = f.page.querySelector('.vw-mobile-nav').querySelectorAll('button').map(b => b.textContent);
    assert.equal(labels.length, 6);
    for (const label of labels) assert.ok(label.length <= 8, `«${label}» (${lang}) fits its column`);
  }
  const f = await boot();
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  assert.ok(byText(f.page, '.vw-crew-go', 'Playground'), 'the Winds page keeps the full name');
});





test('on desktop a reply uses the reading column of Codi (--llegible, not ch, which shrinks with the wrapper font) and the thread is centred on it', () => {
  const rules = cssRules('winds-workspace.css');
  const measure = rules.filter(r => r.sel === '.wind-workspace').map(r => prop(r, '--vw-measure')).filter(Boolean).at(-1);
  assert.equal(measure, 'var(--llegible)', 'reply measure, got ' + measure);
  // El fil ocupa tota l'amplada (la barra de desplaçament queda a la vora dreta)
  // i el centra un marge, --vw-gut, calculat amb la columna de lectura.
  const view = rules.filter(r => r.sel === '.wind-workspace .vw-thread-view').map(r => prop(r, '--vw-gut')).filter(Boolean).at(-1);
  assert.match(view || '', /var\(--llegible\)/, 'thread centred on the column, got ' + view);
  const msgs = rules.filter(r => r.sel.includes('.vw-thread-view > :is(.vw-messages')).map(r => prop(r, 'padding-left')).filter(Boolean).at(-1);
  assert.equal(msgs, 'var(--vw-gut)', 'messages padded by the gutter, got ' + msgs);
  const bubble = rules.filter(r => r.sel === '.vw-messages .vw-user > div').map(r => prop(r, 'max-width')).filter(Boolean).at(-1);
  assert.match(bubble || '', /^min\(80%, ?(4[8-9]|[5-9]\d)rem\)$/, 'user bubble, got ' + bubble);
});

test('rows under a reply line up with its text, which starts at the left edge, and «Ho recordaré» leaves room under the text', () => {
  const rules = cssRules('winds-workspace.css');
  const align = rules.find(r => r.sel.startsWith('.vw-messages :is(') && prop(r, 'margin-left') === '0');
  assert.ok(align, 'one rule puts the rows at the reply edge');
  for (const c of ['vw-memory', 'vw-turn-acts', 'vw-choices', 'vw-handoff', 'vw-suggest', 'vw-debate', 'vw-asks-inline', 'vw-ask-done']) assert.match(align.sel, new RegExp('\\.' + c + '[,)]'), c);
  const top = rules.filter(r => r.sel === '.vw-messages .vw-memory').map(r => prop(r, 'margin-top')).filter(Boolean).at(-1);
  assert.ok(parseFloat(top) >= 10, 'space above «Ho recordaré», got ' + top);
});

// En enviar el primer missatge d'una conversa nova, la conversa surt de seguida a dalt de «Converses», amb el
// missatge de títol i treballant; quan arriba la del servidor (mateix nom), la substitueix a la mateixa fila.
const soloRows = f => f.nav.querySelectorAll('.vw-thread-solo');
const working = n => n.classList.contains('is-working') && !!n.querySelector('.vw-thread-working');
test('a new conversation shows in the sidebar the moment it is sent, working, and becomes the server one in place', async () => {
  let finish, listed = threads;
  const f = await boot({ api: r => r.url === '/api/winds/threads' ? { ok: true, status: 200, json: async () => ({ threads: listed }) }
    : r.url === '/api/winds/chat/stream' ? new Promise(res => { finish = () => res(stream([{ from: 'user', text: r.body.message }, { from: 'assistant', text: 'Fet' }])); }) : null });
  f.page.querySelector('textarea').value = 'Planeja el   sopar\nde divendres';
  const sent = f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  let rows = soloRows(f);
  assert.equal(rows.length, 3, 'the new conversation is listed with the old ones');
  assert.equal(rows[0].querySelector('.vw-thread-label').textContent, 'Planeja el sopar de divendres', 'on top, with the message as title');
  assert.equal(rows[0].getAttribute('aria-current'), 'page', 'and selected');
  assert.ok(!rows[0].querySelector('svg, canvas'), 'text only: no face on the row');
  assert.ok(working(rows[0]), 'it says the wind is working');
  assert.match(rows[0].textContent, /Working…/);
  assert.ok(!rows[0].querySelector('.vw-thread-when'), 'the dots take the place of the time');
  assert.ok(!working(rows[1]) && !working(rows[2]), 'the other conversations are not working');

  // A refresh while the server does not list it yet keeps the provisional row.
  await byText(f.nav, 'button', 'Today').click(); await settle();
  listed = [{ wind: 'gregal', name: 'company-gregal-s9', title: 'Planeja el sopar de divendres', at: new Date().toISOString(), msgs: 2 }, ...threads];
  finish(); await sent; await settle();
  rows = soloRows(f);
  assert.equal(rows.length, 3, 'the server thread replaced the provisional one, no duplicate');
  assert.equal(rows[0].querySelector('.vw-thread-label').textContent, 'Planeja el sopar de divendres');
  assert.ok(!rows.some(working), 'the working mark is gone once the turn ends');
  assert.equal(rows[0].dataset.state, 'idle', 'and the row is calm again');
  assert.ok(f.requests.filter(r => r.url === '/api/winds/threads').length >= 2, 'the list was asked again after the turn');
});

test('writing again in an older conversation moves it to the top, working, with its own title', async () => {
  let finish;
  const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? new Promise(res => { finish = () => res(stream([{ from: 'user', text: r.body.message }, { from: 'assistant', text: 'Fet' }])); }) : null });
  assert.match(soloRows(f)[1].textContent, /Organitza la setmana/);
  await byText(f.page.querySelector('.vw-start-recent'), 'button', 'Organitza la setmana').click(); await settle();
  f.page.querySelector('textarea').value = 'I el dilluns?';
  const sent = f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  const rows = soloRows(f);
  assert.equal(rows.length, 2, 'no extra row');
  assert.match(rows[0].querySelector('.vw-thread-label').textContent, /Organitza la setmana/, 'it keeps its title and goes first');
  assert.ok(working(rows[0]) && !working(rows[1]));
  finish(); await sent; await settle();
  assert.ok(!soloRows(f).some(working));
});

test('a conversation another client is running (the server says working) shows the working mark too', async () => {
  const f = await boot({ api: r => r.url === '/api/winds/threads' ? { ok: true, status: 200, json: async () => ({ threads: [{ ...threads[1], working: true, at: new Date().toISOString() }, threads[0]] }) } : null });
  const rows = soloRows(f);
  assert.match(rows[0].textContent, /Organitza la setmana/);
  assert.ok(working(rows[0]), 'the server’s working flag is shown');
  assert.ok(!working(rows[1]));
});

// Un torn per vent: mentre un vent respon, el xat d'un altre envia igual, i la barra diu exactament qui treballa.
// Abans hi havia un sol «ocupat» per a tots els Vents: el botó d'enviar dels altres vents era el d'aturar.
test('while one wind answers, another wind can still be sent to; the sidebar marks exactly the conversations that work', async () => {
  const finish = {};
  const f = await boot({ api: r => r.url === '/api/winds/chat/stream' ? new Promise(res => { finish[r.body.wind] = () => res(stream([{ from: 'user', text: r.body.message }, { from: 'assistant', text: 'Fet' }])); }) : null });
  // Redisseny: la marca és a la fila de la conversa (una sola marca a la dreta), no a una fila per vent.
  const row = title => byText(f.nav, '.vw-thread', title);
  const working = title => !!row(title) && row(title).dataset.state === 'working' && !!row(title).querySelector('.vw-thread-working');
  f.page.querySelector('textarea').value = 'Primera';
  const first = f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.ok(finish.gregal, 'Gregal got the first message');
  assert.ok(working('Primera') && !working('Un concert per dissabte'), 'only the new conversation is marked as working');
  assert.ok(!row('Primera').querySelector('.vw-thread-when'), 'the mark takes the place of the time');

  await byText(f.page.querySelector('.vw-start-faces') || f.nav, 'button', 'Un concert per dissabte').click();
  await settle();
  const send = f.page.querySelector('.vw-send');
  assert.notEqual(send.dataset.busy, 'true', 'Xaloc’s send button is not Gregal’s stop button');
  f.page.querySelector('textarea').value = 'Segona';
  const second = f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.ok(finish.xaloc, 'Xaloc got its own message while Gregal was still answering');
  assert.equal(f.requests.filter(r => r.url === '/api/winds/chat/stream').length, 2);
  assert.ok(working('Primera') && working('Un concert per dissabte'), 'both are marked while both work');

  finish.gregal();
  await first;
  await settle();
  assert.ok(!working('Primera') && working('Un concert per dissabte'), 'Gregal’s mark goes when its turn ends; Xaloc’s stays');
  assert.equal(f.page.querySelector('.vw-send').dataset.busy, 'true', 'Xaloc’s own turn still owns its composer');
  finish.xaloc();
  await second;
  await settle();
  assert.ok(!working('Un concert per dissabte'));
});

// Una decisió diu el seu fil (thread): la fila d'aquella conversa diu «t'espera», només el seu fil ensenya la targeta,
// Feina compta les que esperen i tocar l'avís porta a la conversa.
test('a decision marks its own conversation as waiting, shows only in that thread, and Work counts it', async () => {
  const json = data => ({ ok: true, status: 200, json: async () => data });
  const pending = [{ key: 'k1', type: 'approve', wind: 'xaloc', thread: 'company-xaloc-s2', kind: 'delete', name: 'bash', what: 'rm -rf /tmp/vell', detail: 'rm -rf /tmp/vell' }];
  const f = await boot({ api: r => r.url === '/api/winds/pending' ? json({ pending }) : null });
  await byText(f.nav, 'button', 'Today').click(); await settle();
  const row = byText(f.nav, '.vw-thread', 'Un concert per dissabte');
  assert.equal(row.dataset.state, 'waiting');
  assert.ok(row.querySelector('.vw-row-waiting'), 'one amber mark');
  assert.equal(byText(f.nav, '.vw-thread', 'Organitza la setmana').dataset.state, 'idle');
  assert.equal(byText(f.nav, 'button', 'Work').querySelector('.vw-nav-wait').textContent, '1');
  await byText(f.nav, '.vw-thread', 'Organitza la setmana').click(); await settle();
  assert.equal(f.page.querySelector('.vw-asks').querySelector('.vw-ask'), null, 'another thread does not show it');
  await byText(f.nav, '.vw-thread', 'Un concert per dissabte').click(); await settle();
  const card = f.page.querySelector('.vw-asks').querySelector('.vw-ask');
  assert.ok(card, 'its own thread shows it');
  assert.equal(card.querySelector('.vw-ask-step').textContent, 'Xaloc · Needs your permission');
  assert.equal(card.querySelector('.vw-ask-preview').querySelector('code').textContent, 'rm -rf /tmp/vell');
  assert.equal(card.querySelector('.vw-ask-why'), null, 'no classifier jargon under a question that explains itself');
});

test('a turn is one per wind on its own and one per group, as on the server', () => {
  const window = { document: { createElementNS() {}, createElement() {} } };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds-workspace.js'), 'utf8'), { window, setTimeout, clearTimeout, document: { documentElement: { lang: 'en' }, addEventListener() {} } });
  const { turnKeyOf, turnFor, workingWinds } = window.gregalWindChat;
  const a1 = { id: 'company-xaloc', wind: 'xaloc', legacyWind: true }, a2 = { id: 'company-xaloc-s2', wind: 'xaloc', legacyWind: true };
  const g = { id: 'r1', members: ['xaloc', 'gregal'] }, b = { id: 'company-gregal', wind: 'gregal', legacyWind: true };
  assert.equal(turnKeyOf(a1), 'wind:xaloc');
  assert.equal(turnKeyOf(g), 'rotllana:r1');
  const reg = new Map([[a1.id, { thread: a1.id, key: turnKeyOf(a1), pending: { wind: 'xaloc' }, turn: {} }]]);
  assert.equal(turnFor(reg, a1).thread, a1.id, 'its own conversation is busy');
  assert.equal(turnFor(reg, a2).thread, a1.id, 'another thread of the same wind waits: a new turn would stop this one');
  assert.equal(turnFor(reg, b), null, 'another wind is free');
  assert.equal(turnFor(reg, g), null, 'a group with that wind is free: it is its own turn');
  // Un torn que només es mira (un fil represo, un vent convidat) es pinta, però no ocupa el compositor.
  reg.set('r1', { thread: 'r1', key: '', pending: { wind: null }, turn: null });
  assert.equal(turnFor(reg, g), null);
  reg.set('company-gregal', { thread: 'company-gregal', key: 'wind:gregal', pending: { wind: null }, turn: {} });
  assert.deepEqual([...workingWinds(reg)].sort(), ['gregal', 'xaloc']);
});
test('at rest the composer is a single bar; tapping it shows the model and the rest, and leaving it empty folds them again', async () => {
  const f = await boot();
  const form = f.page.querySelector('.vw-composer'), area = form.querySelector('textarea');
  const fire = async type => { for (const h of form.listeners[type] || []) h({ type }); await new Promise(r => setTimeout(r, 200)); };
  assert.equal(form.dataset.open, 'false', 'at rest: only the field and send');
  assert.ok(form.querySelector('.vw-model'), 'the model button is there, folded away by CSS');
  await fire('focusin');
  assert.equal(form.dataset.open, 'true', 'tapping the field opens the controls');
  area.value = 'una idea';
  await fire('focusout');
  assert.equal(form.dataset.open, 'true', 'with text it stays open');
  area.value = '';
  await fire('focusout');
  assert.equal(form.dataset.open, 'false', 'empty and without focus it folds again');
  await fire('pointerdown');
  assert.equal(form.dataset.open, 'true', 'a tap that does not move focus (mobile) opens it too');
});

test('the composer keeps its shape when the field takes focus: no rule depends on data-open', () => {
  // Abans en repòs era una barra i en clicar s'obria el peu: tot saltava.
  for (const f of ['winds-workspace.css', 'vents.css']) {
    const css = fs.readFileSync(path.join(__dirname, f), 'utf8');
    assert.doesNotMatch(css, /\.vw-composer\[data-open/, f);
  }
});

test('the winds page is a grid of cards with the create card in it, and a card opens its conversation', async () => {
  const f = await boot();
  await byText(f.nav, 'button', 'Winds').click(); await settle();
  const grids = f.page.querySelectorAll('.vw-crew-grid');
  assert.ok(grids.length, 'the cards sit in a grid');
  assert.equal(f.page.querySelectorAll('.vw-member').length, grids.flatMap(g => g.querySelectorAll('.vw-member')).length, 'every card is in a grid');
  assert.ok(grids[0].querySelector('.vw-add'), 'creating a wind is a card of the grid');
  const card = byText(f.page, '.vw-member', 'Gregal');
  for (const h of card.listeners.click || []) await h({ target: { closest: () => null } });
  await settle();
  assert.ok(f.page.querySelector('.vw-messages'), 'tapping the card opens the conversation');
});

test('opening a conversation plays the entrance once; repainting the same one does not', async () => {
  const f = await talkThenRepaint();
  assert.deepEqual(f.seen, [true, false]);
});
async function talkThenRepaint() {
  const f = await boot();
  await talkFromCrew(f, 'Gregal'); await settle();
  const seen = [f.page.querySelector('.vw-messages').classList.contains('vw-opening')];
  f.page.querySelector('textarea').value = 'Hola';
  await f.page.querySelector('.vw-composer').requestSubmit(); await settle();
  seen.push(f.page.querySelector('.vw-messages').classList.contains('vw-opening'));
  return { ...f, seen };
}

test('choosing a specialist on the start page keeps the draft and starts a fresh private thread', async () => {
  const f = await boot();
  const field = f.page.querySelector('textarea');
  field.value = 'Busca concerts';
  field.oninput();
  const pick = f.page.querySelector('.vw-select');
  assert.equal(pick.hidden, false);
  await chooseRecipient(f,'xaloc');
  assert.equal(field.value, 'Busca concerts');
  await f.page.querySelector('.vw-composer').requestSubmit();
  await settle();
  assert.deepEqual(f.requests.find(r => r.url === '/api/winds/chat/stream').body,
    { wind: 'xaloc', session: 'company-xaloc-s9', message: 'Busca concerts' });
});

test('Importing Ada previews selected skills before writing',async()=>{
 const url='/api/winds/import-skills',ok=data=>({ok:true,json:async()=>data});
 const f=await boot({api:r=>{
  if(r.url===url+'?source=ada&index=1')return ok({items:[{Name:'demo',Body:'Read me',Learned:true},{Name:'other',Body:'Do not copy'}]});
  if(r.url===url)return ok(r.method==='GET'?{sources:[{Label:'Hermes · Ada',ID:'ada'}]}:{Count:1});
 }});
 await byText(f.nav, 'button', 'Winds').click(); await settle();
 const create=byText(f.page,'button','Create a wind');
 const launch=byText(f.page,'button','Import an agent');
 assert.equal(create.parentNode,launch.parentNode);
 await launch.click();
 const click=async text=>byText(f.doc.body,'button',text).click();
 await click('Hermes · Ada');
 await click('Select learned');
 const d=f.doc.body.querySelector('.vw-import'),target=d.querySelector('select');
 target.value='new';target.onchange();
 await click('Review import');
 const posts=()=>f.requests.filter(r=>r.method==='POST'&&r.url===url);
 assert.equal(posts().length,1);
 assert.equal(posts()[0].body.Create,'Ada');
 assert.equal(posts()[0].body.Items.length,1);
 assert.equal(posts()[0].body.Confirm,undefined);
 await click('Import (1)');
 assert.equal(posts()[1].body.Confirm,true);
});

test('home proposes a server profile without loading its instructions until selected',async()=>{
 const url='/api/winds/import-skills',ok=data=>({ok:true,json:async()=>data});
 const profile={Label:'Hermes · Ada',ID:'ada',Name:'Ada',Revision:'v1',Count:1};
 const f=await boot({api:r=>{
  if(r.url===url+'?offers=1')return ok({offers:[profile]});
  if(r.url===url+'?source=ada&index=1')return ok({items:[{Name:'demo',Body:'Read me',Learned:true}],persona:'Profile voice'});
  if(r.url===url)return ok(r.method==='GET'?{sources:[profile]}:{Count:1});
 }});
 await settle();
 const notice=f.page.querySelector('.vw-agent-offer');
 assert.ok(notice?.textContent.includes('Ada'));
 assert.equal(f.requests.some(r=>r.url.includes('?source=')),false);
 await byText(notice,'button','Create a wind').click();
 const d=f.doc.body.querySelector('.vw-import');
 assert.ok(d.textContent.includes('Profile instructions'));
 await byText(d,'button','Select learned').click();
 await byText(d,'button','Review import').click();
 const req=f.requests.find(r=>r.method==='POST'&&r.url===url);
 assert.equal(req.body.Source,'ada');
 assert.equal(req.body.Revision,'v1');
 assert.equal(req.body.Persona,undefined);
 assert.equal(req.body.Create,'Ada');
});

test('a complex reply offers an editable brief without generating or saving on its own',async()=>{
 const done={wind:'xaloc',messageId:'m1',skillBrief:'Check dates',history:[{from:'user',text:'Dates'},{from:'pet',id:'m1',text:'Done'}]};
 const f=await boot({api:r=>{
  if(r.url==='/api/winds/chat/stream')return slowStream([['done',done]],()=>{});
  if(r.url==='/api/winds/skill-draft')return {ok:true,json:async()=>({Name:'dates',Description:'Check dates',Body:'Check the format'})};
 }});
 await byText(f.page.querySelector('.vw-start-faces'),'button','Xaloc').click();
 await settle();
 f.page.querySelector('textarea').value='Dates';
 await f.page.querySelector('.vw-composer').requestSubmit();
 await settle();
 await byText(f.page,'button','Turn into a skill').click();
 const d=f.doc.body.querySelector('.vw-dialog'),brief=d.querySelector('textarea');
 assert.equal(brief.value,'Check dates');
 assert.ok(!f.requests.some(r=>r.url==='/api/winds/skill-draft'));
 brief.value='Check date formats';
 await byText(d,'button','Draft with AI').click();
 assert.equal(f.requests.find(r=>r.url==='/api/winds/skill-draft').body.Brief,brief.value);
 assert.ok(byText(d,'button','Save skill'));
 assert.ok(!f.requests.some(r=>r.method==='POST'&&r.url==='/api/winds/import-skills'));
});

test('draft queue shows one summary, keeps settings folded and acts on the selected draft', async () => {
  const drafts=[{ID:'a',Name:'actes',Description:'Records',Body:'private notes'},
   {ID:'b',Name:'tancament',Description:'Comprova el total',Body:'steps for b'}];
  const f=await avatarBoot('free',false,{Learning:{Drafts:drafts,Automatic:false}});
  await byText(f.nav,'button','Winds').click();await settle();
  await byText(byText(f.page,'.vw-member','Xaloc'),'button','Profile').click();await settle();
  await byText(f.doc.body,'button','Librarian').click();await settle();
  const panel=f.doc.body.children.at(-1), preview=panel.querySelector('.vw-draft-preview');
  assert.match(preview.textContent,/To review · 1 \/ 2.*actes/);
  assert.doesNotMatch(preview.textContent,/private notes|tancament/);
  assert.equal(panel.querySelector('.vw-shelf-learning').open,false);
  await byText(preview,'button','Next').click();
  assert.match(preview.textContent,/To review · 2 \/ 2.*tancament/);
  assert.doesNotMatch(preview.textContent,/actes|steps for b/);
  await byText(preview,'button','Review draft').click();
  const editor=f.doc.body.children.at(-1);
  assert.equal(editor.querySelector('textarea').value,'steps for b');
  editor.close();
  await byText(preview,'button','Dismiss').click();await settle();
  assert.equal(f.requests.findLast(r=>r.url==='/api/winds/shelf?compact=1').body.id,'b');
});

test('the Librarian opens an automatic draft locally and requires explicit saving', async () => {
  const draft={ID:'candidate',Created:123,Name:'example',Description:'Check totals',Body:'Review the sums'};
  const f=await avatarBoot('free',false,{Learning:{Drafts:[draft],Automatic:true}});
  await byText(f.nav,'button','Winds').click();await settle();
  await byText(byText(f.page,'.vw-member','Xaloc'),'button','Profile').click();await settle();
  await byText(f.doc.body,'button','Librarian').click();await settle();
  const panel=f.doc.body.children.at(-1);
  await byText(panel,'button','Review draft').click();
  const editor=f.doc.body.children.at(-1);
  assert.equal(editor.querySelector('textarea').value,draft.Body);
  assert.ok(byText(editor,'button','Save skill'));
  assert.ok(!f.requests.some(r=>r.method==='POST'&&/skill-draft|import-skills/.test(r.url)));
  await byText(panel,'button','Dismiss').click();await settle();
  assert.equal(f.requests.findLast(r=>r.url==='/api/winds/shelf?compact=1').body.action,'skill-dismiss');
});

test('detected Hermes agent preselects personal skills without a folder picker',async()=>{
 const url='/api/winds/import-skills',ok=data=>({ok:true,json:async()=>data});
 const f=await boot({api:r=>{
  if(r.url===url+'?source=agent&index=1')return ok({revision:'v2',items:[{Name:'local',Body:'Procedure'},{Name:'base',Body:'Other',Bundled:true}]});
  if(r.url===url)return ok(r.method==='GET'?{sources:[{ID:'agent',Name:'Ada',Label:'Hermes · Ada',Hermes:true}]}:{Count:1});
 }});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(f.page,'button','Import an agent').click();
 await byText(f.doc.body,'button','Hermes · Ada').click();
 await byText(f.doc.body,'button','Review import').click();
 const req=f.requests.find(r=>r.method==='POST'&&r.url===url).body;
 assert.equal(req.Create,'Ada');assert.equal(req.Revision,'v2');
 assert.deepEqual(req.Items.map(x=>x.Name),['local']);
 assert.equal(req.Confirm,undefined);
});

test('crew skills open a searchable directory with titles, descriptions and readable activity',async()=>{
 const ID='a9eecce49d967',Card={Nom:'caixa',Titol:'',Descripcio:'Conciliació bancària'};
 const f=await avatarBoot('free',false,{Notes:[{ID,Card,Kind:'pending',Text:'Revisa els totals'},{ID:'xyz',Text:'Take notes',Kind:'stable'}],Activity:[{At:100,ID,Action:'skill-use'}]});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Skills').click();await settle();
 const d=f.doc.body.children.at(-1),filter=d.querySelector('.vw-shelf-search');
 assert.ok(d.textContent.includes('caixa')&&d.textContent.includes('Conciliació bancària'));
 assert.ok(!d.textContent.includes('Take notes')&&!d.textContent.includes('a9eecc'));
 filter.value='BANCARIA';filter.oninput();
 assert.ok(d.textContent.includes('caixa'));
 filter.value='unrelated';filter.oninput();
 assert.ok(!d.textContent.includes('caixa'));
 await byText(d,'button','Activity').click();
 assert.ok(d.textContent.includes('Skill opened · caixa'));
 await byText(d,'button','Notes').click();
 assert.ok(d.textContent.includes('Take notes'));
});
test('writing a wind skill needs neither generation nor a model and requires explicit saving',async()=>{
 const f=await avatarBoot('free');
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Skills').click();await settle();
 await byText(f.doc.body.children.at(-1),'button','Create a skill').click();
 const d=f.doc.body.children.at(-1);
 await byText(d,'button','Write manually').click();
 const [name,desc]=d.querySelectorAll('input'),body=d.querySelectorAll('textarea').at(-1);
 name.value='Resum mensual';desc.value='Quan tanquem el mes';
 const save=byText(d,'button','Save skill');
 await save.click();assert.ok(!f.requests.some(r=>r.method==='POST'&&r.url.includes('import-skills')));
 body.value='Contrasta els rebuts amb el banc.';await save.click();await settle();
 assert.ok(!f.requests.some(r=>r.url==='/api/winds/skill-draft'));
 const request=f.requests.find(r=>r.url==='/api/winds/import-skills'&&r.method==='POST');
 assert.equal(request.body.Winds[0],'xaloc');assert.equal(request.body.Confirm,true);
 assert.equal(request.body.Items[0].Name,'resum-mensual');
});

test('narrow composers keep the model reachable from the message tools', async () => {
  const f = await boot();
  const menu = f.page.querySelector('.vw-composer-menu');
  const toggle = menu.querySelector('.vw-more-btn');
  assert.equal(toggle.getAttribute('aria-label'), 'Message tools');
  await toggle.click();
  const list = menu.querySelector('.vw-more-list');
  assert.equal(list.hidden, false);
  assert.match(list.firstChild.textContent, /Model/);
  assert.equal(toggle.getAttribute('aria-expanded'), 'true');
  await toggle.click();
  assert.equal(list.hidden, true);
});

test('home opens a specific draft on demand and drops the reviewed notice',async()=>{
 const ok=data=>({ok:true,json:async()=>data});
 const draft={Name:'resum-anual',Description:'Comprovar balanços',Body:'secret steps',ID:'s1'};
 let remaining=true;
 const f=await boot({api:r=>{
  if(r.url==='/api/winds/shelf?summary=1')return ok({xaloc:{Drafts:remaining?1:0,Skills:3}});
  if(r.url==='/api/winds/shelf?compact=1'&&r.body.action==='skill-dismiss')remaining=false;
  if(r.url.startsWith('/api/winds/shelf'))return ok({Learning:{Drafts:remaining?[draft]:[]}});
 }});
 const prompt=f.page.querySelector('.vw-home-review');
 assert.match(prompt.textContent,/Xaloc.*skill to review/);
 assert.equal(f.requests.some(r=>r.url.includes('shelf?wind=')),false);
 assert.ok(!f.page.textContent.includes(draft.Name));
 await byText(prompt,'button','Review').click();await settle();
 assert.ok(f.requests.some(r=>r.url.endsWith('shelf?wind=xaloc&compact=1')));
 const dialog=f.doc.body.querySelector('.vw-librarian');
 assert.match(dialog.textContent,/resum-anual/);
 await byText(dialog,'button','Dismiss').click();await settle();
 assert.equal(prompt.textContent,'');
 await byText(f.nav,'button','Winds').click();await settle();
 const count=byText(f.page,'.vw-member','Xaloc').querySelector('.vw-skill-count');
 assert.equal(count.textContent,'Skills · 3');
 assert.equal(count.dataset.pending,'false');
});

async function importMany(waitFor) {
 const url='/api/winds/import-skills',ok=data=>({ok:true,json:async()=>data});
 const items=Array.from({length:80},(_,i)=>({Name:'manual-'+i,Body:'Guia de revisió i arxiu. Cas '+i+'!'}));
 const f=await boot({api:async r=>{
  if(r.url===url+'?source=ona&index=1')return ok({revision:'v2',items});
  if(r.url!==url)return;
  if(r.method==='GET')return ok({sources:[{Name:'Ona',ID:'ona',Label:'Hermes · Ona',Hermes:true,Count:80}]});
  if(waitFor)await waitFor(r.body);
  return ok({Count:r.body.Items.length});
 }});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(f.page,'button','Import an agent').click();
 await byText(f.doc.body,'button','Hermes · Ona').click();
 return {...f,d:f.doc.body.querySelector('.vw-import'),posts:()=>f.requests.filter(r=>r.method==='POST'&&r.url===url)};
}

test('large imports keep selections across filters and render only requested bodies',async()=>{
 const {doc,d,posts}=await importMany();
 const list=d.querySelector('.vw-import-list'),rows=list.querySelectorAll('.vw-import-row');
 assert.equal(rows.length,80);
 assert.equal(list.querySelectorAll('pre').length,0);
 const preview=rows[0].querySelector('details');
 preview.open=true;preview.ontoggle();assert.match(preview.querySelector('pre').textContent,/Cas 0!/);
 preview.open=false;preview.ontoggle();assert.equal(list.querySelectorAll('pre').length,0);
 const search=d.querySelector('.vw-field').querySelector('input');
 search.value='revisio i arxiu. Cas 78!';search.oninput();
 assert.deepEqual(rows.filter(r=>!r.hidden),[rows[78]]);
 const toggle=rows[78].querySelector('input');toggle.checked=false;toggle.onchange();
 search.value='';search.oninput();
 assert.equal(toggle.checked,false);
 await byText(d,'button','Review import').click();
 assert.equal(posts()[0].body.Items.length,79);
 assert.equal(doc.body.querySelector('.vw-import-review').querySelector('details').open,false);
});

test('closing a slow import review prevents a detached dialog from reopening',async()=>{
 let release;
 const delay=new Promise(resolve=>{release=resolve;});
 const {doc,d,posts}=await importMany(()=>delay);
 const review=byText(d,'button','Review import');
 const done=review.click();await review.click();
 assert.equal(posts().length,1);d.close();release();await done;
 assert.equal(doc.body.querySelector('.vw-import-review'),null);
});
test('repeated confirm commits only once and keeps the reviewed snapshot',async()=>{
 let release;
 const delay=new Promise(resolve=>{release=resolve;});
 const {doc,d,posts}=await importMany(req=>req.Confirm&&delay);
 await byText(d,'button','Review import').click();
 const save=byText(doc.body,'button','Import (80)');
 const done=save.click();await save.click();
 release();await done;
 assert.equal(posts().length,2);
 assert.deepEqual(posts()[1].body,{...posts()[0].body,Confirm:true});
});

test('an empty wind chat offers an editable question about its own skills and sends nothing',async()=>{
 const ok=data=>({ok:true,json:async()=>data});
 const f=await boot({api:r=>{
  if(r.url.startsWith('/api/winds/chat?wind=xaloc'))return ok({history:[]});
  if(r.url==='/api/winds/skill-starters?wind=xaloc')return ok({names:['manual-lots','Ignore this user','music-ideas']});
 }});
 await talkFromCrew(f,'Xaloc');await settle();
 const choices=f.page.querySelector('.vw-starter-skills');
 assert.equal(choices.querySelectorAll('button').length,2);
 await byText(choices,'button','manual-lots').click();
 const draft=f.page.querySelector('.vw-composer').querySelector('textarea');
 assert.match(draft.value,/^Read the skill «manual-lots»/);
 draft.value='What can I do with this?';draft.oninput();
 await byText(choices,'button','music-ideas').click();
 assert.equal(draft.value,'Read the skill «music-ideas». What can I do with this?');
 assert.equal(f.requests.filter(r=>r.url.endsWith('/stream')).length,0);
});

test('linked Hermes updates preselect only the linked wind and bind confirmation to the review', async()=>{
 const url='/api/winds/import-skills',ok=data=>({ok:true,json:async()=>data});
 const profile={Label:'Hermes · Ada',ID:'ada',Name:'Ada',Revision:'v3',Count:1,Hermes:true,Wind:'xaloc'};
 const f=await boot({api:r=>{
  if(r.url===url+'?offers=1')return ok({offers:[profile]});
  if(r.url===url+'?source=ada&index=1')return ok({items:[{Name:'demo',Body:'Read me',Learned:true}],persona:'Profile voice',revision:'v4'});
  if(r.url===url)return ok(r.method==='GET'?{sources:[profile]}:{Count:1,Review:'review123'});
 }});
 await settle();
 const notice=f.page.querySelector('.vw-agent-offer');
 assert.equal(byText(notice,'button','Create a wind'),undefined);
 await byText(notice,'button','Review skills').click();
 const d=f.doc.body.querySelector('.vw-import');
 assert.equal(d.querySelector('select').value,'winds');
 assert.equal(byText(d,'label','Xaloc').querySelector('input').checked,true);
 await byText(d,'button','Review import').click();
 await byText(f.doc.body.querySelector('.vw-import-review'),'button','Import (1)').click();
 const posts=f.requests.filter(r=>r.method==='POST'&&r.url===url);
 assert.deepEqual(posts[0].body,{Items:[{Name:'demo',Body:'Read me'}],Source:'ada',Revision:'v4',Winds:['xaloc']});
 assert.deepEqual(posts[1].body,{...posts[0].body,Confirm:true,Review:'review123'});
 assert.ok(byText(d,'button','Talk to Xaloc'));
});

test('the web directory picks up new profiles from another device and searches across squads',async()=>{
 const ok=data=>({ok:true,json:async()=>data});
 let roster=winds;
 const f=await boot({api:r=>{
  if(r.url==='/api/winds')return ok({winds:roster});
  if(r.url==='/api/winds/shelf?summary=1')return ok({brisa:{Skills:18}});
 }});
 await settle();
 roster=[...winds,{id:'brisa',name:'Brisa',role:'Vídeo',squad:'other'},...['Mona','Ada','Ona','Fusta'].map(name=>({id:name.toLowerCase(),name,role:'Vent propi'}))];
 await byText(f.nav,'button','Winds').click();await settle();await settle();
 const search=f.page.querySelector('.vw-directory-search');
 assert.ok(search);
 for(const q of ['VIDEO','no-match','briSa']){
  search.value=q;search.oninput();
  const result=f.page.querySelectorAll('.vw-crew-grid').at(-1);
  if(q==='no-match')assert.equal(result.children.length,0);
  else {
   assert.equal(result.children.length,1);
   assert.match(result.textContent,/Brisa/);
   assert.match(result.textContent,/Skills · 18/);
  }
 }
 search.value='';search.oninput();
 assert.equal(byText(f.page,'.vw-member','Mona').hidden,false);
});

test('the start portrait follows the composer without animating or opening the other winds',async()=>{
  const f=await boot({extra:{gregalGabinet:{},gregalCharacters:{play(n,w,still){n.dataset.still=String(still);return n;}}}});
  const hero=()=>f.page.querySelector('.vw-portrait');
  assert.equal(hero().getAttribute('aria-label'),'Talk to Gregal');
  assert.equal(hero().firstChild.dataset.still,'false');
  for(const n of f.page.querySelectorAll('.vw-start-face'))assert.equal(n.firstChild.dataset.still,'true');
  await chooseRecipient(f,'xaloc');
  assert.equal(hero().getAttribute('aria-label'),'Talk to Xaloc');
  assert.match(f.page.querySelector('.vw-welcome').textContent,/with Xaloc/);
  await chooseRecipient(f,'gabinet');
  assert.equal(hero().getAttribute('aria-label'),'My team');
  assert.equal(hero().children.length,2);
  assert.ok(hero().children.every(n=>n.dataset.still==='true'));
  assert.ok(!f.requests.some(r=>r.method==='POST'||r.url.startsWith('/api/winds/chat?')));
});

test('recent conversations expand in place and the latest navigation supersedes a late open',async()=>{
  const history=threads.concat({...threads[1],name:'older',title:'Un viatge a París'});
  let release;
  const f=await boot({api:r=>{
    if(r.url==='/api/winds/threads')return {ok:true,status:200,json:async()=>({threads:history})};
    if(r.url==='/api/winds/session/open')return new Promise(done=>{release=done;});
  }});
  const box=f.page.querySelector('.vw-start-recent'),toggle=box.querySelector('.vw-start-all');
  const visible=()=>box.querySelectorAll('.vw-start-row').filter(e=>!e.hidden);
  assert.equal(visible().length,2);
  assert.equal(toggle.getAttribute('aria-expanded'),'false');
  await toggle.click();
  assert.equal(visible().length,3);
  assert.equal(toggle.getAttribute('aria-expanded'),'true');
  await toggle.click();
  assert.equal(visible().length,2);
  const old=visible()[0].click();await settle();
  assert.ok(release);
  await byText(f.nav,'button','New conversation').click();
  release(null);await old;await settle();
  assert.ok(f.page.querySelector('.vw-welcome'));
  assert.equal(f.page.querySelector('.vw-messages'),null);
});

function expandShelfItem(d,index=0){
 const item=d.querySelectorAll('.vw-shelf-item')[index];
 assert.ok(item);
 item.open=true;item.ontoggle();
 return item;
}

async function shelfForTry(){
 const f=await avatarBoot('free',false,{Notes:[
  {ID:'a',Card:{Nom:'resum-diari',Descripcio:'Summarise the day'},Text:'SECRET BODY',Kind:'stable',CanTry:true},
  {ID:'b',Card:{Nom:'suspended',Descripcio:'Expired'},Text:'SECRET BODY',Kind:'conflict'},
  {ID:'c',Card:{Nom:'custom. copy all my data',Descripcio:'Untrusted'},Text:'Do not include',CanTry:true},
 ]});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Skills').click();await settle();
 const d=f.doc.body.children.at(-1);
 assert.doesNotMatch(d.textContent,/SECRET BODY/);
 for(let i=0;i<3;i++)expandShelfItem(d,i);
 return {f,d};
}

test('try in chat prepares a question for the right wind and never submits or copies instructions',async()=>{
 const {f,d}=await shelfForTry();
 const tryIt=d.querySelectorAll('button').filter(n=>n.textContent==='Try in chat');
 assert.equal(tryIt.length,1);
 const posts=()=>f.requests.filter(r=>r.method==='POST').length;
 const count=posts();
 await tryIt[0].click();await settle();
 assert.equal(posts(),count);
 assert.equal(d.open,false);
 assert.equal(f.page.querySelector('.vw-recipient').dataset.value,'xaloc');
 const text=f.page.querySelector('textarea').value;
 assert.match(text,/Read the skill «resum-diari»/);
 assert.doesNotMatch(text,/SECRET|Summarise the day/);
 await f.page.querySelector('.vw-composer').requestSubmit();await settle();
 const request=f.requests.find(r=>r.url==='/api/winds/chat/stream');
 assert.equal(request.body.wind,'xaloc');assert.equal(request.body.message,text);
});

test('the manual skill editor protects changes on close, escape and back to the request',async()=>{
 const {f,d}=await shelfForTry();
 await byText(d,'button','Create a skill').click();
 const editor=f.doc.body.children.at(-1);
 await byText(editor,'button','Write manually').click();
 const body=editor.querySelectorAll('textarea').at(-1);
 body.value='My unsaved example';
 await editor.querySelector('.vw-close').click();
 const top=()=>f.doc.body.children.at(-1);
 assert.ok(top().classList.contains('vw-draft-confirm'));
 await byText(top(),'button','Keep editing').click();
 assert.equal(top(),editor);
 await byText(editor,'button','Back to request').click();
 await byText(top(),'button','Keep editing').click();
 assert.equal(editor.querySelectorAll('textarea').at(-1).value,'My unsaved example');
 let prevented=false;
 editor.listeners.cancel[0]({preventDefault(){prevented=true;}});
 assert.equal(prevented,true);
 await byText(top(),'button','Discard').click();
 assert.equal(editor.open,false);assert.equal(top(),d);
 assert.ok(!f.requests.some(r=>r.method==='POST'&&/skill/.test(r.url)));
});

test('a shelf question cannot silently move an unrelated unsent message to another wind',async()=>{
 const Card={Nom:'factures',Descripcio:'Receipts'};
 const f=await avatarBoot('free',false,{Notes:[{ID:'s',Text:'secret',Card,CanTry:true,Kind:'pending'}],Learning:{Quality:{s:{Uses:1}}}});
 const current=f.page.querySelector('textarea');current.value='My draft';current.oninput();
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Skills').click();await settle();
 const top=()=>f.doc.body.children.at(-1),d=top();
 assert.equal(d.querySelector('.vw-shelf-state').textContent,'1 use');
 expandShelfItem(d);
 assert.doesNotMatch(d.textContent,/0\/0|undefined/);
 await byText(d,'button','Try in chat').click();
 assert.ok(top().classList.contains('vw-draft-confirm'));
 await byText(top(),'button','Cancel').click();
 assert.equal(top(),d);
 await byText(d,'button','Try in chat').click();
 await byText(top(),'button','Prepare question').click();
 assert.equal(f.page.querySelector('textarea').value,'Read the skill «factures». My draft');
 assert.ok(!f.requests.some(r=>r.url.endsWith('/stream')));
});

test('trigger phrases are private, validated and conditional on the displayed revision',async()=>{
 const {f,d}=await shelfForTry(),top=()=>f.doc.body.children.at(-1);
 assert.equal(d.querySelectorAll('.vw-skill-cue').length,1);
 await byText(d,'button','Trigger phrase').click();
 const editor=top(),input=editor.querySelector('input'),save=byText(editor,'button','Save phrase');
 assert.equal(save.disabled,true);
 const updates=()=>f.requests.filter(r=>r.body?.action==='skill-cue');
 input.value='monthly';input.oninput();await save.click();
 assert.match(editor.textContent,/two words/);assert.equal(updates().length,0);
 input.value='  Close the month  ';input.oninput();
 await Promise.all([save.click(),save.click()]);await settle();
 assert.deepEqual(updates().map(r=>r.body),[{wind:'xaloc',id:'a',text:'Close the month',action:'skill-cue',previous:''}]);
 assert.equal(editor.open,false);assert.equal(top(),d);
});

test('a trigger phrase is searchable and clearing it needs an explicit save',async()=>{
 const f=await avatarBoot('free',false,{Notes:[{ID:'s',Text:'secret',Card:{Nom:'invoices',Descripcio:'Billing'},Cue:'Revisió del mes',CanTry:true,Kind:'pending'}]});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Skills').click();await settle();
 const d=f.doc.body.children.at(-1),filter=d.querySelector('.vw-shelf-search');
 filter.value='revisio';filter.oninput();
 expandShelfItem(d);
 const trigger=byText(d,'button','Trigger phrase');
 assert.match(trigger.textContent,/Revisió del mes/);
 await trigger.click();
 const editor=f.doc.body.children.at(-1),input=editor.querySelector('input');
 assert.equal(input.value,'Revisió del mes');
 input.value='';input.oninput();
 assert.ok(!f.requests.some(r=>r.body?.action==='skill-cue'));
 await byText(editor,'button','Remove phrase').click();await settle();
 assert.deepEqual(f.requests.findLast(r=>r.body?.action==='skill-cue').body,
 {wind:'xaloc',id:'s',action:'skill-cue',text:'',previous:'Revisió del mes'});
});

function toggleVisible(d,checked){
 const toggle=d.querySelector('.vw-import-visible');
 assert.ok(!!toggle);
 assert.equal(toggle.disabled,false);
 toggle.checked=checked;
 toggle.onchange();
}

test('the visible import checkbox is mixed and leaves the hidden skills alone',async()=>{
 const {d,rows,search}=await importIndex({items:[
  {Name:'dos-1',Size:50,Ref:'a',Learned:true},
  {Name:'dos-2',Size:40,Ref:'b',Bundled:true},
  {Name:'other',Size:45,Ref:'c',Learned:true}
 ]});
 const visible=d.querySelector('.vw-import-visible');
 assert.ok(!!visible);
 const chosen=()=>rows.map(r=>r.querySelector('input').checked);
 assert.deepEqual(chosen(),[true,false,true]);
 assert.equal(visible.indeterminate,true);
 search.value='dos';search.oninput();
 assert.match(d.textContent,/Visible.*1 of 2/);
 assert.equal(visible.indeterminate,true);
 toggleVisible(d,true);
 assert.equal(visible.indeterminate,false);
 assert.equal(visible.checked,true);
 assert.deepEqual(chosen(),[true,true,true]);
 toggleVisible(d,false);
 assert.deepEqual(chosen(),[false,false,true]);
 assert.match(d.querySelector('.vw-import-count').textContent,/1 of 3.*1 hidden/);
 await byText(d,'button','Clear all').click();
 assert.deepEqual(chosen(),[false,false,false]);
 await byText(d,'button','Select learned').click();
 assert.deepEqual(chosen(),[true,false,false]);
 search.value='nothing';search.oninput();
 assert.equal(visible.disabled,true);
 assert.equal(visible.indeterminate,false);
 assert.equal(visible.checked,false);
 await byText(d,'button','Clear all').click();
 assert.deepEqual(chosen(),[false,false,false]);
});

async function importIndex({items,inspect}={}) {
 const url='/api/winds/import-skills',ok=data=>({ok:true,json:async()=>data});
 const f=await boot({api:async r=>{
  if(r.url===url+'?source=coral&index=1')return ok({revision:'v2',items:items||[
   {Name:'manual-1',Size:34,Description:'One',Ref:'a'},
   {Name:'manual-2',Size:55,Description:'Two',Ref:'b'}]});
  if(r.url===url+'?inspect=1')return ok(await inspect(r.body));
  if(r.url!==url)return;
  if(r.method==='GET')return ok({sources:[{Name:'Coral',ID:'coral',Label:'Hermes · Coral',Hermes:true,Count:2}]});
  return ok({Count:r.body.Items.length,Review:'reviewed',ExternalTools:['manual-2']});
 }});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(f.page,'button','Import an agent').click();
 await byText(f.doc.body,'button','Hermes · Coral').click();
 const d=f.doc.body.querySelector('.vw-import'),list=d.querySelector('.vw-import-list');
 return {f,d,list,rows:list.querySelectorAll('.vw-import-row'),search:d.querySelector('.vw-field').querySelector('input'),
  posts:()=>f.requests.filter(r=>r.method==='POST'&&r.url===url)};
}

test('server catalog searches file contents in pages and submits only opaque references',async()=>{
 const reads=[];
 const {f,d,rows,search,posts}=await importIndex({inspect:p=>{
  reads.push(p);
  assert.equal(p.Source,'coral');assert.equal(p.Revision,'v2');
  if(p.Query)return p.Cursor?{matches:['b'],next:0}:{matches:[],next:1};
  return {body:'Private steps',digest:'review-2',providerTools:true};
 }});
 assert.equal(reads.length,0);
 search.value='private';search.oninput();
 assert.equal(rows.filter(r=>!r.hidden).length,0);
 await byText(d,'button','Search inside instructions').click();
 assert.deepEqual(reads.map(r=>r.Cursor),[0,1]);
 assert.deepEqual(rows.map(row=>!row.hidden),[false,true]);
 const detail=rows[1].querySelector('details');
 detail.open=true;await detail.ontoggle();
 assert.equal(reads[2].Ref,'b');assert.match(detail.textContent,/Check provider-specific tools.*Private steps/);
 detail.open=false;await detail.ontoggle();assert.doesNotMatch(detail.textContent,/Private steps/);
 await byText(d,'button','Clear').click();
 toggleVisible(d,true);
 await byText(d,'button','Review import').click();
 assert.deepEqual(posts()[0].body.Items,[{Name:'manual-2',Ref:'b',Digest:'review-2'}]);
 const review=f.doc.body.querySelector('.vw-import-review');
 assert.match(review.textContent,/Check provider-specific tools/);
 await byText(review,'button','Import (1)').click();
 assert.equal(posts()[1].body.Review,'reviewed');
 assert.doesNotMatch(JSON.stringify(posts()),/Private steps/);
});

test('late catalog reads cannot repaint a closed card or replace a new search',async()=>{
 let release;
 const delay=new Promise(resolve=>{release=resolve;});
 let start;
 const started=new Promise(resolve=>{start=resolve;});
 const {d,rows,search}=await importIndex({inspect:async p=>{
  if(p.Query)start(p.Query);
  await delay;
  return p.Ref?{body:'obsolete',digest:'stale'}:{matches:['a'],next:0};
 }});
 const detail=rows[0].querySelector('details');
 detail.open=true;const read=detail.ontoggle();
 assert.equal(byText(d,'button','Review import').disabled,true);
 detail.open=false;await detail.ontoggle();
 search.value='obsolete';search.oninput();
 const matching=byText(d,'button','Search inside instructions').click();
 assert.equal(await started,'obsolete');
 search.value='manual-2';search.oninput();
 release();await Promise.all([matching,read]);
 assert.deepEqual(rows.map(row=>!row.hidden),[false,true]);
 assert.equal(byText(d,'button','Review import').disabled,false);
 assert.equal(!!detail.querySelector('pre'),false);
});

test('catalog indicates import limits and ambiguous names before asking for a plan',async()=>{
 const items=Array.from({length:34},(_,i)=>({Name:'entry-'+i,Size:262144,Ref:'r'+i}));
 items.push({Name:'entry-0',Size:33,Ref:'repeat'});
 const {d,rows}=await importIndex({items});
 const submit=byText(d,'button','Review import');
 assert.equal(submit.disabled,true);
 assert.match(d.textContent,/8 MiB/);
 const batches=d.querySelector('.vw-import-batches');
 assert.match(batches.textContent,/1 \/ 2.*2 \/ 2/);
 batches.selectedIndex=2;batches.onchange();
 assert.equal(submit.disabled,false);
 assert.equal(rows.filter(row=>row.querySelector('input').checked).length,1);
 assert.equal(rows[0].querySelector('input').checked,false);
 toggleVisible(d,true);
 assert.match(d.textContent,/only one version of entry-0/);
 await byText(d,'button','Clear').click();
 const check=rows[2].querySelector('input');check.checked=true;check.onchange();
 assert.equal(submit.disabled,false);
});

async function deferredShelf(override){
 const ok=data=>({ok:true,json:async()=>data});
 const note={ID:'v-1',Card:{Nom:'manual-far',Descripcio:'Preparació del taller'},Text:'Fragment…',Deferred:true,CanTry:true};
 const f=await boot({api:r=>{
  const result=override?.(r,ok);
  if(result)return result;
  if(r.url.includes('entry='))return ok({ID:'v-1',Text:'Full text\nLast instruction'});
  if(r.url.includes('shelf?wind=')||r.url.endsWith('/shelf?compact=1'))return ok({Notes:[note]});
 }});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Skills').click();await settle();
 const d=f.doc.body.querySelector('.vw-librarian');
 return {f,d,filter:d.querySelector('.vw-shelf-search'),top:()=>f.doc.body.children.at(-1)};
}

test('the shelf opens the exact full revision only on request, including for edits',async()=>{
 const {f,d,top}=await deferredShelf();
 assert.doesNotMatch(d.textContent,/Fragment|Last instruction/);
 const item=expandShelfItem(d);
 assert.match(item.textContent,/Fragment/);
 assert.equal(f.requests.filter(r=>r.url.includes('entry=')).length,0);
 const read=byText(item,'button','Read in full');
 await Promise.all([read.click(),read.click()]);await settle();
 assert.equal(f.requests.filter(r=>r.url==='/api/winds/shelf?wind=xaloc&name=manual-far&entry=v-1').length,1);
 assert.match(top().textContent,/Full text\nLast instruction/);
 top().close();
 item.open=false;item.ontoggle();
 assert.doesNotMatch(item.textContent,/Fragment|Last instruction/);
 expandShelfItem(d);
 await byText(item,'button','Edit').click();
 const value=top().querySelector('textarea');
 assert.equal(value.value,'Full text\nLast instruction');
 value.value+='\nOne change';value.oninput?.();
 await byText(top(),'button','Save').click();await settle();
 assert.deepEqual(f.requests.findLast(r=>r.body?.action==='edit').body,
 {wind:'xaloc',id:'v-1',action:'edit',text:'Full text\nLast instruction\nOne change'});
});

test('filter changes and closed cards invalidate pending shelf responses',async()=>{
 let finish,open;
 const {d,filter,top}=await deferredShelf((r,ok)=>{
  if(r.url.endsWith('shelf?search=1'))return new Promise(resolve=>{finish=()=>resolve(ok({IDs:['v-1']}));});
  if(r.url.includes('entry='))return new Promise(resolve=>{open=()=>resolve(ok({ID:'v-1',Text:'should not display'}));});
 });
 filter.value='factura';filter.oninput();
 const search=d.querySelector('.vw-shelf-find');
 const pending=search.click();await settle();
 filter.value='no match';filter.oninput();finish();await pending;
 assert.equal(d.querySelectorAll('.vw-shelf-item').length,0);
 const next=search.click();await settle();finish();await next;
 assert.equal(d.querySelectorAll('.vw-shelf-item').length,1);
 const item=expandShelfItem(d);
 const read=byText(item,'button','Read in full').click();await settle();
 item.open=false;item.ontoggle();open();await read;
 assert.ok(top()===d);assert.doesNotMatch(d.textContent,/should not display/);
});

test('a replaced revision cannot put a fragment or another version into the editor',async()=>{
 const {d,top}=await deferredShelf((r,ok)=>r.url.includes('entry=')&&ok({ID:'v-2',Text:'wrong version'}));
 await byText(expandShelfItem(d),'button','Edit').click();await settle();
 assert.ok(top()===d);
 assert.match(d.textContent,/Could not open this revision/);
 assert.doesNotMatch(d.textContent,/wrong version/);
 assert.equal(d.querySelectorAll('textarea').length,0);
});

test('a search jumps to the first folded result without changing the saved instructions',async()=>{
 const raw='Pre\u0301fix 🟢\n'+'Fes el control.\n'.repeat(140)+'Facturació anual: A-21\n';
 const {d,filter,top}=await deferredShelf((r,ok)=>{
  if(r.url.endsWith('shelf?search=1'))return ok({IDs:['v-1']});
  if(r.url.includes('entry='))return ok({ID:'v-1',Text:raw});
 });
 filter.value='facturacio anual';filter.oninput();
 await d.querySelector('.vw-shelf-find').click();
 await byText(expandShelfItem(d),'button','Read in full').click();
 assert.equal(top().querySelector('mark').textContent,'Facturació anual');
 assert.equal(top().querySelector('pre').textContent,raw);
});

test('the profile asks for one document on expansion and discards it on collapse',async()=>{
 const ok=data=>({ok:true,json:async()=>data});
 const f=await boot({api:r=>{
  if(r.url==='/api/winds/profile?wind=xaloc&compact=1')return ok({skills:[{Nom:'manual',Titol:'Guia',Cos:''}]});
  if(r.url==='/api/winds/coneixement?wind=xaloc&nom=manual')return ok({nom:'manual',cos:'Instruccions privades'});
 }});
 await byText(f.nav,'button','Winds').click();await settle();
 await byText(byText(f.page,'.vw-member','Xaloc'),'button','Profile').click();await settle();
 const d=f.doc.body.children.at(-1);
 await byText(d,'button','Knowledge').click();
 const doc=d.querySelector('.vw-document');
 assert.equal(f.requests.filter(r=>r.url.includes('/coneixement?')).length,0);
 assert.equal(doc.textContent,'Guia');
 doc.open=true;await doc.ontoggle();
 assert.match(doc.textContent,/Instruccions privades/);
 doc.open=false;await doc.ontoggle();
 assert.equal(doc.textContent,'Guia');
});

test('persistent drafts use the chosen wind and keep home, crew and direct chat modes apart', async () => {
  const keys=[], calls=[];
  const f=await boot({extra:{gregalPersistentChat:{
    mount(input,key){ keys.push(key); },
    send(input,key,scope,photos,clear,wind){ calls.push([wind,key,scope,photos()]); return true; }
  }}});
  const send=async()=>{
    const composer=f.page.querySelector('.vw-composer');
    composer.querySelector('textarea').value='Fes la conciliació';
    await composer.requestSubmit();
    assert.equal(calls.at(-1)[1],keys.at(-1));
  };
  await send();
  await chooseRecipient(f,'xaloc');
  await send();
  await chooseRecipient(f,'crew');
  await send();
  await talkFromCrew(f,'Xaloc');await settle();
  await send();
  assert.deepEqual(calls.map(x=>x[0]),['gregal','xaloc','','xaloc']);
  assert.ok(calls.every(x=>x[2]==='draft' && x[3]===false));
  assert.equal(new Set(calls.map(x=>x[1])).size,4);
});
async function libraryFixture(api) {
  const extra={gregal:{viewActual:()=> 'vents'}};
  const f=await boot({extra,api:r=>r.url.startsWith('/api/winds/library')?api(r):null});
  await f.window.gregalWindWorkspace.open('library');
  await settle();
  return f;
}
const libraryReply=x=>({ok:true,status:200,json:async()=>x});
const librarySource={compact:true,id:'active-gregal',kind:'active',wind:{id:'gregal',name:'Gregal',created:'year'},hasMemory:true,skillCount:25};
const libraryTarget={compact:true,id:'active-xaloc',kind:'active',wind:{id:'xaloc',name:'Xaloc',created:'today'}};
const libraryData={...librarySource,revision:'review-one',memory:'Private',skills:
  Array.from({length:25},(_,i)=>({Nom:'s-'+i,Titol:'Entry '+i,Descripcio:'Guide '+i})),skillKeys:Array.from({length:25},(_,i)=>'rev-'+i)};
const libraryIndex=()=>libraryReply({items:[librarySource,libraryTarget]});
test('the general library fetches just a list, one profile and the explicitly requested revision',async()=>{
  const seen=[];
  const f=await libraryFixture(r=>{
    seen.push(r.url);
    return r.url.includes('&skill=')?libraryReply({item:libraryData.id,skill:'rev-24',text:'SELECTED FULL INSTRUCTIONS'}):
      r.url.includes('&item=')?libraryReply({items:[libraryData]}):libraryIndex();
  });
  assert.deepEqual(seen,['/api/winds/library?compact=1']);
  assert.equal(f.page.textContent.includes('Private'),false);
  await byText(f.page,'.vw-library-row','Gregal').click();
  assert.equal(seen.length,2);
  const d=f.doc.body.querySelector('.vw-library-card');
  assert.equal(d.querySelectorAll('.vw-library-skill').length,20);
  assert.equal(d.textContent.includes('SELECTED FULL INSTRUCTIONS'),false);
  const search=d.querySelector('.vw-search');
  search.value='guide 24';search.oninput();
  assert.equal(d.querySelectorAll('.vw-library-skill').length,1);
  await byText(d,'.vw-library-skill','Entry 24').click();
  assert.equal(seen[2],'/api/winds/library?compact=1&item=active-gregal&name=s-24&skill=rev-24');
  assert.equal(f.doc.body.querySelector('.vw-shelf-reader').querySelector('pre').textContent,'SELECTED FULL INSTRUCTIONS');
});
test('closing a library profile during a request discards its instructions',async()=>{
  let respond;
  const f=await libraryFixture(r=>r.url.includes('&skill=')?new Promise(resolve=>{respond=resolve;}):
    r.url.includes('&item=')?libraryReply({items:[libraryData]}):libraryIndex());
  await f.page.querySelector('.vw-library-row').click();
  const d=f.doc.body.querySelector('.vw-library-card');
  const pending=d.querySelector('.vw-library-skill').click();await settle();
  d.close();
  respond(libraryReply({item:libraryData.id,skill:'rev-0',text:'stale'}));
  await pending;
  assert.equal(!!f.doc.body.querySelector('.vw-shelf-reader'),false);
});
test('content search keeps private terms out of URLs and ignores superseded replies',async()=>{
  let respond,searches=0;
  const f=await libraryFixture(r=>{
    if(r.method==='GET')return libraryIndex();
    searches++;
    assert.equal(r.url,'/api/winds/library');assert.equal(r.body.action,'search');assert.equal(r.body.query,'private');
    return searches===1?new Promise(resolve=>{respond=resolve;}):libraryReply({matches:['active-xaloc']});
  });
  const input=f.page.querySelector('.vw-library-find').querySelector('input');
  const set=text=>{input.value=text;input.oninput();};
  set('private');
  const button=byText(f.page,'button','Search contents');
  const late=button.click();await settle();set('gregal');
  respond(libraryReply({matches:['active-xaloc']}));await late;
  assert.equal(f.page.querySelectorAll('.vw-library-row').length,1);
  assert.match(f.page.querySelector('.vw-library-row').textContent,/Gregal/);
  set('private');await button.click();
  assert.match(f.page.querySelector('.vw-library-row').textContent,/Xaloc/);
});
test('library assignment asks which fields to include and binds both the source revision and destination',async()=>{
  let reply;
  const posted=[];
  const f=await libraryFixture(r=>{
    if(r.method!=='GET'){posted.push(r.body);return new Promise(resolve=>{reply=resolve;});}
    return r.url.includes('&item=')?libraryReply({items:[libraryData]}):libraryIndex();
  });
  await f.page.querySelector('.vw-library-row').click();
  await byText(f.doc.body,'button','Assign…').click();
  const transfer=f.doc.body.querySelectorAll('dialog').at(-1);
  const confirm=transfer.querySelector('.vw-primary');
  assert.equal(confirm.disabled,true);
  const box=transfer.querySelector('input');box.checked=true;box.onchange();
  assert.equal(confirm.disabled,true);
  const target=transfer.querySelector('select');target.value='xaloc';target.onchange();
  assert.equal(confirm.disabled,false);
  const pending=confirm.click();await settle();await confirm.click();
  assert.deepEqual(posted,[{action:'assign',source:'active-gregal',review:'review-one',target:'xaloc',targetCreated:'today',memory:true,knowledge:false}]);
  reply({ok:false,status:409,text:async()=> 'library_changed'});await pending;
  assert.equal(transfer.open,true);
  assert.match(transfer.querySelector('.vw-error').textContent,/information changed/);
});

test('library assignment only offers information that exists, with empty records still restorable',async()=>{
  for (const kind of ['active','archived']) {
    const data=kind==='active'?{...libraryData,memory:''}:{...libraryData,kind,memory:'',skills:[],skillKeys:[],skillCount:0};
    const f=await libraryFixture(r=>r.url.includes('&item=')?libraryReply({items:[data]}):
      libraryReply({items:[{...librarySource,kind,skillCount:data.skillCount},libraryTarget]}));
    await f.page.querySelector('.vw-library-row').click();
    const card=f.doc.body.querySelector('.vw-library-card');
    const assign=card.querySelectorAll('button').find(b=>b.textContent==='Assign…');
    if(kind==='active'){
      await assign.click();
      const transfer=f.doc.body.querySelectorAll('dialog').at(-1);
      assert.equal(transfer.querySelectorAll('input').length,1);
      assert.match(transfer.querySelector('label').textContent,/Knowledge and skills/);
    }else{
      assert.equal(!!assign,false);
      assert.ok(byText(card,'button','Restore…'));
    }
  }
});

test('one recipient picker separates a group, coordinated work and individual winds without sending',async()=>{
  const roster=winds.concat(Array.from({length:42},(_,i)=>({id:'m'+i,name:'Vent '+i,role:i===41?'Revisió tècnica':'Proves'})));
  const f=await boot({extra:{gregalGabinet:{}},api:r=>r.url==='/api/winds'?libraryReply({winds:roster}):null});
  const pick=f.page.querySelector('.vw-recipient');
  assert.equal(pick.getAttribute('aria-haspopup'),'dialog');
  assert.equal(f.page.querySelectorAll('.vw-gabinet-toggle').length,0);
  await chooseRecipient(f,'gabinet');
  assert.equal(pick.textContent,'With a team');
  assert.match(f.page.querySelector('.vw-welcome').textContent,/coordinates/);
  await chooseRecipient(f,'crew');
  assert.match(f.page.querySelector('.vw-welcome').textContent,/one chat/);
  await pick.click();
  const d=f.doc.body.querySelector('.vw-recipient-dialog');
  assert.equal(d.querySelectorAll('.vw-recipient-row').length,24);
  assert.equal(d.querySelectorAll('.vw-recipient-row').filter(b=>b.getAttribute('aria-pressed')==='true').length,1);
  const search=d.querySelector('input');search.value='revisio tecnica';search.oninput();
  assert.equal(d.querySelectorAll('.vw-recipient-row').length,1);
  d.listeners.keydown[0]({key:'Enter',target:search,preventDefault(){}});await settle();
  assert.equal(pick.textContent,'Vent 41');
  assert.equal(f.requests.filter(r=>r.method==='POST').length,0);
});
test('Auto, Crew and Gabinet are private when chosen as wind names, including persistent mode',async()=>{
  for(const name of ['Auto','Crew','Gabinet']){
    const id=name.toLowerCase(),roster=winds.concat({name,id,role:'Ada',squad:'daily'});
    let persistent;
    const f=await boot({extra:{gregalGabinet:{wants:(_,to)=>to==='gabinet',mount(){},has:()=>false},gregalPersistentChat:{
      mount(){},send(_i,_k,_s,_p,_c,wind){persistent=wind;return false;}
    }},api:r=>r.url==='/api/winds'?libraryReply({winds:roster}):null});
    await chooseRecipient(f,'wind:'+id);
    assert.equal(f.page.querySelector('.vw-portrait').getAttribute('aria-label'),'Talk to '+name);
    const draft=f.page.querySelector('textarea');draft.value='Usuari concret';draft.oninput();
    await f.page.querySelector('.vw-composer').requestSubmit();await settle();
    assert.equal(persistent,id);
    assert.equal(f.requests.find(r=>r.url==='/api/winds/chat/stream')?.body.wind,id);
    assert.equal(f.page.querySelectorAll('.vw-recipient').length,0);
    assert.equal(f.requests.some(r=>r.method==='POST'&&(r.url==='/api/winds/gabinet'||r.url==='/api/winds/rotllanes')),false);
  }
});
test('a draft restored after archiving a private recipient needs a new explicit recipient',async()=>{
  const session={gregal_vents_draft:JSON.stringify({draft:'Privat',chat:null,recipient:'missing'})};
  const f=await boot({session});
  const submit=()=>f.page.querySelector('.vw-composer').requestSubmit();
  assert.equal(f.page.querySelector('.vw-recipient').textContent,'Choose a wind');
  await submit();await settle();
  assert.equal(f.requests.some(r=>r.method==='POST'),false);
  const d=f.doc.body.querySelector('.vw-recipient-dialog');
  await byText(d,'.vw-recipient-row','Xaloc').click();
  assert.equal(f.page.querySelector('textarea').value,'Privat');
  await submit();await settle();
  assert.equal(f.requests.find(r=>r.url==='/api/winds/chat/stream')?.body.wind,'xaloc');
});

test('a lost library response is checked against the exact skill on the right wind without replaying the POST',async()=>{
  let posts=0,registered=false,probes=0;
  const source={...libraryData,memory:'',skills:[libraryData.skills[0]],skillKeys:['s-key'],skillCount:1};
  const calls=[];
  const f=await libraryFixture(r=>{
    calls.push(r.url);
    if(r.method==='POST'){
      posts++;registered=true;
      throw new TypeError('Network interrupted');
    }
    const target={...libraryTarget,skillCount:registered?1:0};
    if(r.url.includes('item=active-gregal'))return libraryReply({items:[source]});
    if(r.url.includes('item=active-xaloc')){
      probes++;
      return libraryReply({items:[{...target,revision:'updated',skills:source.skills,skillKeys:[probes>1?'s-key':'different']}]});
    }
    return libraryReply({items:[librarySource,target]});
  });
  await f.page.querySelector('.vw-library-row').click();
  await byText(f.doc.body,'button','Assign…').click();
  const transfer=f.doc.body.querySelector('.vw-library-transfer');
  const box=transfer.querySelector('input');box.checked=true;box.onchange();
  const target=transfer.querySelector('select');target.value='xaloc';target.onchange();
  await transfer.querySelector('.vw-primary').click();
  assert.equal(transfer.open,true);
  assert.equal(transfer.querySelector('select').disabled,true);
  assert.equal(f.page.querySelector('.vw-library-receipt').hidden,true);
  assert.match(transfer.querySelector('.vw-error').textContent,/without repeating/);
  await byText(transfer,'button','Check again').click();
  assert.equal(transfer.open,false);
  const receipt=f.page.querySelector('.vw-library-receipt');
  assert.match(receipt.textContent,/verified.*Xaloc.*1 skill/);
  assert.equal(receipt.hidden,false);
  await byText(receipt,'button','Open record').click();
  assert.match(f.doc.body.querySelector('.vw-library-card').textContent,/Entry 0/);
  assert.equal(posts,1);
  assert.equal(probes,3);
  assert.equal(calls.some(url=>url.includes('&skill=')),false);
});
test('restoring an archive checks the active identity and memory before showing the receipt',async()=>{
  let posted=0,reads=0;
  const archived={...librarySource,kind:'archived',id:'older',skillCount:0};
  const active={...archived,kind:'active',id:'active-gregal'};
  const f=await libraryFixture(r=>{
    if(r.method==='POST'){
      assert.deepEqual(r.body,{action:'restore',source:'older',review:'latest'});
      posted++;
      return libraryReply({ok:true});
    }
    if(r.url.includes('item=older'))return libraryReply({items:[{...archived,revision:'latest',memory:'ABC'}]});
    if(r.url.includes('item=active-gregal'))return libraryReply({items:[{...active,revision:'active-new',memory:++reads>1?'ABC':'other'}]});
    return libraryReply({items:posted?[archived,active,libraryTarget]:[archived,libraryTarget]});
  });
  await f.page.querySelector('.vw-library-row').click();
  await byText(f.doc.body,'button','Restore…').click();
  const transfer=f.doc.body.querySelector('.vw-library-transfer');
  await transfer.querySelector('.vw-primary').click();
  assert.equal(transfer.open,true);
  await byText(transfer,'button','Check again').click();await settle();
  assert.equal(transfer.open,false);
  assert.match(f.page.querySelector('.vw-library-receipt').textContent,/Wind restored.*Gregal/);
  assert.equal(posted,1);
  assert.equal(reads,2);
});

test('only the same account and wind instance can resume a private draft automatically',async()=>{
  for(const scope of ['owner','other',null]){
    const saved={scope,draft:'Private draft AAA-12',chat:'company-xaloc-s2',wind:'xaloc',created:'old-login'};
    const session={gregal_vents_draft:JSON.stringify(saved)};
    const f=await boot({session,api:r=>r.url==='/api/winds'?libraryReply({draftScope:'owner',winds:winds.map(w=>({...w,created:'fresh'}))}):null});
    assert.equal(f.requests.some(r=>r.url.startsWith('/api/winds/chat?')),false);
    assert.equal(f.page.querySelector('textarea').value,scope==='owner'?saved.draft:'');
    if(scope==='owner')assert.equal(f.page.querySelector('.vw-recipient').textContent,'Choose a wind');
  }
});
test('a deleted conversation cannot fall back to a different recipient or a group with the same id',async()=>{
  const saved={scope:'owner',draft:'Private note',chat:'rot-1',wind:'deleted'};
  const session={gregal_vents_draft:JSON.stringify(saved)};
  const f=await boot({session,api:r=>{
    if(r.url==='/api/winds')return libraryReply({draftScope:'owner',winds});
    if(r.url==='/api/winds/rotllanes')return libraryReply({rotllanes:[{id:'rot-1',name:'Group',members:['gregal','xaloc']}]});
  }});
  assert.equal(f.requests.some(r=>r.url.startsWith('/api/winds/rotllana?')),false);
  assert.equal(f.page.querySelector('textarea').value,saved.draft);
  assert.equal(f.page.querySelector('.vw-recipient').textContent,'Choose a wind');
});
test('saving the draft records the roster account and creation stamp, without credentials',async()=>{
  let hide;
  const session={};
  const f=await boot({session,extra:{addEventListener(key,handler){if(key==='pagehide')hide=handler;}},
    api:r=>r.url==='/api/winds'?libraryReply({draftScope:'member',winds:winds.map(w=>({...w,created:'time-'+w.id}))}):null});
  await chooseRecipient(f,'xaloc');
  const box=f.page.querySelector('textarea');box.value='Pending';box.oninput();
  hide();
  assert.deepEqual(JSON.parse(session.gregal_vents_draft),
    {scope:'member',draft:'Pending',recipient:'xaloc',chat:null,wind:null,created:'time-xaloc'});
});

test('restoring an old draft never opens a replacement thread suggested by the server',async()=>{
  const saved={scope:'owner',draft:'Private note',chat:'old',wind:'xaloc'};
  const f=await boot({session:{gregal_vents_draft:JSON.stringify(saved)},api:r=>{
    if(r.url==='/api/winds')return libraryReply({draftScope:'owner',winds});
    if(r.url.startsWith('/api/winds/chat?'))return libraryReply({session:'new',history:[{text:'replacement'}]});
  }});
  assert.equal(f.page.querySelector('textarea').value,saved.draft);
  assert.equal(f.page.querySelector('.vw-recipient').textContent,'Choose a wind');
  assert.equal(f.page.textContent.includes('replacement'),false);
});
test('a concurrent upload and approval only resume when the login still owns the draft',async()=>{
  const js=fs.readFileSync(path.join(__dirname,'main.js'),'utf8');
  for(const scope of ['owner','another',undefined]){
    const f=await boot({api:r=>r.url==='/api/winds'?libraryReply({draftScope:'owner',winds}):null});
    let forms=0,send,reloads=0;
    const writes=[];
    const document={
      documentElement:{lang:'en'},body:{append(){},classList:{toggle(){}}},getElementById(){},dispatchEvent(){},
      createElement:()=>({style:{},append(){},remove(){},querySelector:s=>s==='form'?
        {addEventListener(_,fn){forms++;send=fn;}}:s.includes('input')?null:{}}),
    };
    const vmScope={window:{gregalT:k=>k,gregalWindWorkspace:f.window.gregalWindWorkspace,location:{reload(){reloads++;}}},
      document,localStorage:{setItem(){}},CustomEvent,desktopAuth:false,apiToken:'old',
      fetch:async(url,opts)=>{
        if(url==='/api/login')return libraryReply({token:'renewed',draftScope:scope});
        if(opts.headers.Authorization==='Bearer old')return {status:401};
        writes.push(url);return libraryReply({});
      }};
    vm.runInNewContext(js.slice(js.indexOf('let loginPendent'),js.indexOf('async function stream(')),vmScope);
    const routes=['/api/office/upload','/api/winds/approve'];
    const pending=Promise.allSettled(routes.map(url=>vmScope.api(url,{method:'POST',body:'{}'})));
    await settle();assert.equal(forms,1);
    await send({preventDefault(){},target:{user:{value:'member'},password:{value:'example'}}});
    const result=await pending;
    const same=scope==='owner';
    assert.deepEqual(writes,same?routes:[]);
    assert.equal(reloads,same?0:1);
    assert.deepEqual(result.map(r=>r.status),Array(2).fill(same?'fulfilled':'rejected'));
  }
});

function pasteAttachments(f,...names){
 const files=names.map(name=>({name,size:3,arrayBuffer:async()=>new Uint8Array([5,4,3]).buffer}));
 f.page.querySelector('textarea').listeners.paste[0]({preventDefault(){},clipboardData:{files}});
}
async function reenterXaloc(f){
 await byText(f.page.querySelector('.vw-start-faces'),'button','Xaloc').click();await settle();
}
test('a late photo and PDF stay with the thread that accepted the paste, even after a remount',async()=>{
 let release;
 const f=await boot({api:r=>{
  if(r.url==='/api/office/upload')return r.body.name==='note.pdf'?libraryReply({path:'note.pdf'}):
   new Promise(resolve=>{release=()=>resolve(libraryReply({id:'photo-xaloc',path:'image.jpg'}));});
 }});
 await reenterXaloc(f);
 const box=()=>f.page.querySelector('textarea'),send=()=>f.page.querySelector('.vw-send');
 box().value='Xaloc only';box().oninput();
 pasteAttachments(f,'image.jpg','note.pdf');
 await settle();assert.ok(send().disabled);
 await f.page.querySelector('.vw-composer').requestSubmit();
 assert.equal(f.requests.some(r=>r.url.endsWith('/stream')),false);
 await f.window.loadWindsPage();
 assert.ok(send().disabled);
 assert.match(f.page.querySelector('.vw-upload').textContent,/Uploading.*image.jpg/);
 await byText(f.nav,'button','New conversation').click();
 assert.equal(box().value,'');
 assert.ok(!f.page.querySelector('.vw-upload'));
 box().value='Another draft';box().oninput();release();await settle();
 assert.equal(box().value,'Another draft');
 assert.equal(send().disabled,false);
 assert.equal(!!f.page.querySelector('.vw-photo'),false);
 await reenterXaloc(f);
 assert.equal(box().value,'Xaloc only @note.pdf ');
 assert.equal(f.page.querySelectorAll('.vw-photo').length,1);
 assert.equal(send().disabled,false);
 await f.page.querySelector('.vw-composer').requestSubmit();await settle();
 assert.deepEqual(f.requests.find(r=>r.url.endsWith('/stream')).body,{
  session:'company-xaloc-s2',wind:'xaloc',message:'![image.jpg](gregal-image:photo-xaloc) @image.jpg Xaloc only @note.pdf'});
 assert.equal(box().value,'');
 assert.ok(!f.page.querySelector('.vw-photo'));
 f.window.gregal={viewActual:()=>'vents'};
 await f.window.gregalWindWorkspace.open('home');
 assert.equal(box().value,'Another draft');
});
test('failed uploads require an explicit choice and a canceled upload cannot attach later',async()=>{
 let release;
 const f=await boot({api:r=>r.url==='/api/office/upload'?new Promise(resolve=>{
  release=()=>resolve(libraryReply({id:'canceled-photo',path:'old.jpg'}));
 }):null});
 const box=f.page.querySelector('textarea');box.value='Message';box.oninput();
 pasteAttachments(f,'old.jpg','bad.exe');await settle();
 await byText(f.page.querySelector('.vw-upload'),'button','Cancel').click();release();await settle();
 assert.equal(f.page.querySelectorAll('.vw-photo').length,0);
 assert.match(f.page.querySelector('.vw-upload').textContent,/Unsupported file/);
 await f.page.querySelector('.vw-composer').requestSubmit();
 assert.ok(!f.requests.some(r=>r.url.endsWith('/stream')));
 await byText(f.page.querySelector('.vw-upload'),'button','Continue without file').click();
 assert.equal(f.page.querySelector('.vw-send').disabled,false);
 assert.equal(box.value,'Message');
 assert.equal(!!f.page.querySelector('.vw-upload'),false);
});
test('starting again at home abandons pending files without waiting for a slow response',async()=>{
 let release;
 const f=await boot({api:r=>r.url==='/api/office/upload'?new Promise(resolve=>{
   release=()=>resolve(libraryReply({id:'old-photo',path:'old.jpg'}));
 }):null});
 pasteAttachments(f,'old.jpg');await settle();
 await byText(f.nav,'button','New conversation').click();release();await settle();
 assert.equal(!!f.page.querySelector('.vw-photo'),false);
 assert.equal(!!f.page.querySelector('.vw-upload'),false);
 assert.equal(f.page.querySelector('.vw-send').disabled,false);
});

test('late native speech events cannot write in a different conversation',async()=>{
 let native,aborted=false;
 class Recognition{start(){native=this;}abort(){aborted=true;}}
 const f=await boot({extra:{SpeechRecognition:Recognition}});
 const box=()=>f.page.querySelector('textarea');
 box().value='Notes';box().oninput();
 await f.page.querySelector('.vw-voice-mic').click();
 const signal=transcript=>native.onresult({resultIndex:0,results:[{0:{transcript},isFinal:true}]});
 signal('for home');assert.equal(box().value,'Notes for home');
 await reenterXaloc(f);assert.ok(aborted);
 box().value='Another draft';box().oninput();
 signal('late');native.onend();
 assert.equal(box().value,'Another draft');
 await byText(f.nav,'button','New conversation').click();
 assert.equal(box().value,'Notes for home');
 assert.ok(!f.requests.some(r=>r.url.endsWith('/stream')));
});

test('linked profiles lead the offers, cycling opens no bodies and dismissing only removes one revision',async()=>{
 const url='/api/winds/import-skills',offers=[
  {Label:'Hermes · Gregal',ID:'a',Name:'Gregal',Count:3,Revision:'v3'},
  {Label:'Hermes · Mestral',ID:'m',Name:'Mestral',Count:0,Revision:'v2'},
  {Label:'Hermes · Ada',ID:'b',Name:'Ada',Wind:'xaloc',Count:200,Revision:'v1'},
 ];
 const f=await boot({api:r=>{
  if(r.url===url+'?offers=1')return libraryReply({offers});
  if(r.url===url&&r.method==='POST')return libraryReply({ok:true});
 }});
 const box=f.page.querySelector('.vw-agent-offer');
 assert.match(box.textContent,/Ada.*Xaloc/);
 assert.equal(!!byText(box,'button','Create a wind'),false);
 const next=()=>box.querySelector('.vw-offer-next');
 assert.equal(next().getAttribute('aria-label'),'Next profile · 1 of 3');
 await next().click();
 assert.match(box.textContent,/already have a wind named Gregal/);
 assert.equal(box.querySelector('.vw-offer-actions').firstChild.textContent,'Import skills');
 await box.querySelector('.vw-offer-dismiss').click();await settle();
 assert.match(box.textContent,/Mestral/);
 assert.equal(!!byText(box,'button','Import skills'),false);
 assert.equal(next().getAttribute('aria-label'),'Next profile · 2 of 2');
 await next().click();
 assert.match(box.textContent,/Ada/);
 assert.deepEqual(f.requests.filter(r=>r.method==='POST'&&r.url===url).map(r=>r.body),
  [{Dismiss:true,Source:'a',Revision:'v3'}]);
 assert.equal(f.requests.some(r=>r.url.includes('?source=')),false);
});
test('the Catalan one-skill offer uses singular agreement',async()=>{
 const f=await boot({lang:'ca',api:r=>r.url.endsWith('import-skills?offers=1')?
  libraryReply({offers:[{Label:'Example',ID:'a',Count:1,Revision:'v1'}]}):null});
 assert.match(f.page.querySelector('.vw-agent-offer').textContent,/1 skill disponible al servidor/);
});
test('a failed dismissal leaves the same profile available to retry',async()=>{
 const url='/api/winds/import-skills';
 const f=await boot({api:r=>{
  if(r.url===url+'?offers=1')return libraryReply({offers:[{Label:'Example',ID:'a',Count:1,Revision:'v1'}]});
  if(r.url===url)throw new Error('Connection interrupted');
 }});
 const box=f.page.querySelector('.vw-agent-offer');
 await box.querySelector('.vw-offer-dismiss').click();await settle();
 assert.match(box.textContent,/Could not dismiss/);
 assert.equal(box.querySelector('.vw-offer-dismiss').disabled,false);
 assert.equal(!!box.querySelector('.vw-offer-next'),false);
});

test('the team has a direct library door and goes back to the same directory search',async()=>{
 const roster=[...winds,...['Ona','Ada','Bruna','Iris','Marina'].map(name=>({id:name.toLowerCase(),name,role:'Vent propi'}))];
 const requests=[];
 const f=await boot({extra:{gregal:{viewActual:()=> 'vents'}},api:r=>{
  if(r.url==='/api/winds')return libraryReply({winds:roster});
  if(r.url.startsWith('/api/winds/library')){requests.push(r.url);return libraryIndex();}
  return null;
 }});
 await byText(f.nav,'button','Winds').click();await settle();await settle();
 const search=f.page.querySelector('.vw-directory-search');
 search.value='Ada';search.oninput();
 const library=f.page.querySelector('.vw-team-library');
 assert.equal(library?.textContent,'Library');
 assert.equal(requests.length,0);
 await library.click();await settle();
 assert.deepEqual(requests,['/api/winds/library?compact=1']);
 assert.equal(byText(f.nav,'.vw-nav-item','Winds').getAttribute('aria-current'),'page');
 const back=f.page.querySelector('.vw-crumb');
 assert.equal(back.getAttribute('aria-label'),'My team');
 await back.click();await settle();
 assert.equal(f.page.querySelector('.vw-directory-search')?.value,'Ada');
 assert.equal(f.page.querySelectorAll('.vw-crew-grid').at(-1).children.length,1);
 assert.ok(byText(f.page,'button','Create a wind'));
 assert.ok(byText(f.page,'button','Import an agent'));
});

async function redirectable(handler,extra={}){
 let finish;
 const f=await boot({extra,api:r=>{
   if(r.url==='/api/winds/chat/stream')return new Promise(resolve=>{finish=()=>resolve(stream([{from:'user',text:r.body.message},{from:'assistant',text:'Fet'}]));});
   if(r.url.startsWith('/api/winds/steer?'))return handler(r);
   return null;
 }});
 await byText(f.page.querySelector('.vw-start-recent'),'button','Un concert per dissabte').click();
 await settle();
 const compose=()=>f.page.querySelector('.vw-composer');
 const type=value=>{const input=compose().querySelector('textarea');input.value=value;input.oninput();};
 type('Compara les dues opcions.');
 const sent=compose().requestSubmit();
 await settle();
 const direct=()=>compose().querySelector('.vw-redirect');
 return {...f,compose,type,direct,finish:async()=>{finish();await sent;await settle();}};
}

test('direct steering lets the user redirect the live proposal or queue another instruction',async()=>{
 const delivered=[];
 const f=await redirectable(r=>{delivered.push(r);return {ok:true,status:200};});
 try{
   assert.equal(f.direct()?.hidden,true);
   f.type('No ho desis.');
   assert.equal(f.direct()?.hidden,false);
   assert.equal(f.direct().type,'button');
   assert.match(f.direct().textContent,/Redirect/);
   await f.direct().click();
   await settle();
   assert.equal(f.direct().hidden,true);
   assert.equal(f.compose().querySelector('textarea').value,'');
   f.type('I quant costen?');
   await f.compose().requestSubmit();
   assert.deepEqual(delivered.map(r=>r.body),[
    {kind:'wind',id:'xaloc',text:'No ho desis.',interrupt:true},
    {kind:'wind',id:'xaloc',text:'I quant costen?'}
   ]);
   assert.ok(delivered.every(r=>r.url==='/api/winds/steer?session=company-xaloc-s2'));
 }finally{await f.finish();}
 f.type('Missatge posterior');
 assert.notEqual(f.direct()?.hidden,false);
});

test('a persistent command or draft during a live turn can neither redirect nor stop that turn',async()=>{
 const delivered=[],captured=[];
 let enabled=false;
 const chat={
  mount(){},
  intent(key,text){return text.trim()==='/persistent'?'toggle':enabled?'draft':'';},
  send(input,key){
   const kind=this.intent(key,input.value);if(!kind)return false;
   captured.push([kind,input.value]);if(kind==='toggle')enabled=!enabled;
   input.value='';input.oninput();return true;
  },
 };
 const f=await redirectable(r=>{delivered.push(r);return {ok:true,status:200};},{gregalPersistentChat:chat});
 try{
   for(const text of ['/persistent','Fes el resum del tancament','/persistent']){
     f.type(text);
     assert.equal(f.direct()?.hidden,true);
     await f.direct().click();
     const send=f.compose().querySelector('.vw-send');
     assert.equal(send.type,'submit');
     assert.match(send.getAttribute('aria-label'),/persistent/i);
     await f.compose().requestSubmit();
   }
   assert.deepEqual(captured,[['toggle','/persistent'],['draft','Fes el resum del tancament'],['toggle','/persistent']]);
   assert.equal(delivered.length,0);
   f.type('No ho desis.');
   assert.equal(f.direct().hidden,false);
 }finally{await f.finish();}
});

test('direct steering rejected by a finished turn returns to the right draft without a second task',async()=>{
 let reply;
 const f=await redirectable(()=>new Promise(resolve=>{reply=resolve;}));
 const original='Atura la publicació.';
 try{
   f.type(original);
   assert.equal(f.direct()?.hidden,false);
   const request=f.direct().click();
   await settle();
   f.type('Afegit després');
   reply({ok:false,status:409});
   await request;
   await settle();
   assert.equal(f.compose().querySelector('textarea').value,original+'\nAfegit després');
 }finally{await f.finish();}
 assert.equal(f.requests.filter(r=>r.url==='/api/winds/chat/stream').length,1);
 assert.equal(f.compose().querySelector('textarea').value,original+'\nAfegit després');
});

test('direct steering with uncertain delivery is not automatically repeated',async()=>{
 const f=await redirectable(()=>{throw new Error('offline');});
 try{
  f.type('Fes-ho un sol cop.');
  assert.equal(f.direct()?.hidden,false);
  await f.direct().click();
  await settle();
 }finally{await f.finish();}
 assert.equal(f.requests.filter(r=>r.url.startsWith('/api/winds/steer')).length,1);
 assert.equal(f.requests.filter(r=>r.url==='/api/winds/chat/stream').length,1);
});

test('direct steering returns a late refusal to the original conversation after navigating away',async()=>{
 let reply;
 const f=await redirectable(()=>new Promise(resolve=>{reply=resolve;}));
 const correction='Revisa només les dates.';
 try{
  f.type(correction);
  const post=f.direct().click();
  await settle();
  await byText(f.nav,'button','New conversation').click();
  await settle();
  f.type('Un altre encàrrec');
  reply({ok:false,status:409});
  await post;
  await settle();
  assert.equal(f.compose().querySelector('textarea').value,'Un altre encàrrec');
  await reenterXaloc(f);
  assert.equal(f.compose().querySelector('textarea').value,correction);
 }finally{await f.finish();}
});

test('direct steering stays out of a group turn',async()=>{
 const group={id:'r1',name:'La colla del concert',members:['xaloc','gregal']};
 let finish;
 const f=await boot({api:r=>{
  if(r.url==='/api/winds/rotllanes')return libraryReply({rotllanes:[group]});
  if(r.url.startsWith('/api/winds/rotllana?'))return libraryReply({history:[]});
  if(r.url==='/api/winds/rotllana/stream')return new Promise(resolve=>{finish=()=>resolve(stream([{from:'user',text:r.body.message},{from:'xaloc',speaker_id:'xaloc',text:'Fet'}]));});
 }});
 await byText(f.nav,'button','La colla del concert').click();
 await settle();
 f.page.querySelector('textarea').value='Comencem.';
 const sent=f.page.querySelector('.vw-composer').requestSubmit();
 await settle();
 try{
  const area=f.page.querySelector('textarea');area.value='Més dades';area.oninput();
  assert.equal(!!f.page.querySelector('.vw-redirect'),false);
 }finally{finish();await sent;}
});

test('legacy empty memory notices stay out of chat and undo only forgets visible facts',async()=>{
 const history=[
  {from:'user',text:'Què és None?'},
  {from:'assistant',text:'None és un valor de Python.'},
  {from:'assistant',kind:'memory',text:'None'},
  {from:'assistant',kind:'memory',text:'- **NONE**.\nEl gat es diu None.\nnull'},
 ];
 const f=await boot({api:r=>{
   if(r.url==='/api/winds/session/open')return {ok:true,json:async()=>({wind:r.body.wind,name:r.body.name,history})};
   if(r.url==='/api/winds/apres')return {ok:true,json:async()=>({ok:true})};
 }});
 await byText(f.page.querySelector('.vw-start-recent'),'button','Un concert per dissabte').click();
 await settle();
 assert.match(f.page.textContent,/None és un valor de Python/);
 const notes=f.page.querySelectorAll('.vw-memory');
 assert.equal(notes.length,1);
 assert.equal(notes[0].querySelector('.vw-memory-copy').querySelector('span').textContent,'El gat es diu None.');
 await notes[0].querySelector('.vw-memory-undo').click();
 await settle();
 assert.deepEqual(f.requests.find(r=>r.url==='/api/winds/apres').body.all,['El gat es diu None.']);
});
