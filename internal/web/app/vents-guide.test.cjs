// «Què pot fer Gregal» (vents-guide.js): un full lleuger amb tres targetes i «Més».
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

class Element {
  constructor(tag) { this.tagName = tag.toUpperCase(); this.children = []; this.attributes = {}; this.listeners = {}; this.className = ''; this._text = ''; this.parentNode = null; this.style = { setProperty(k, v) { this[k] = v; } }; }
  setAttribute(k, v) { this.attributes[k] = String(v); }
  getAttribute(k) { return this.attributes[k] ?? null; }
  append(...nodes) { for (const n of nodes) { n.remove(); n.parentNode = this; this.children.push(n); } }
  remove() { const p = this.parentNode; if (p) p.children = p.children.filter(c => c !== this); this.parentNode = null; }
  get textContent() { return this._text + this.children.map(n => n.textContent).join(''); }
  set textContent(v) { this.children = []; this._text = String(v); }
  matches(s) { return s.startsWith('.') ? s.slice(1).split('.').every(c => this.className.split(' ').includes(c)) : this.tagName.toLowerCase() === s; }
  querySelectorAll(s) { return this.children.flatMap(n => [...(n.matches(s) ? [n] : []), ...n.querySelectorAll(s)]); }
  querySelector(s) { return this.querySelectorAll(s)[0] || null; }
  addEventListener(k, f) { (this.listeners[k] ||= []).push(f); }
  click() { this.onclick?.(); }
  focus() { this.doc.focused = this; }
  showModal() { this.open = true; }
  close() { this.open = false; for (const f of this.listeners.close || []) f(); }
}

function load(lang = 'en') {
  const doc = { documentElement: { lang }, focused: null };
  doc.createElement = tag => Object.assign(new Element(tag), { doc });
  doc.body = doc.createElement('body');
  const window = {};
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'vents-guide.js'), 'utf8'), { window, document: doc, localStorage: { getItem: () => null, setItem() {} } });
  return { guide: window.gregalGuide, doc };
}
const byText = (root, sel, text) => root.querySelectorAll(sel).find(n => n.textContent.trim() === text);

test('the guide opens with three cards and «More», which adds the rest in place', () => {
  const { guide, doc } = load();
  guide.open();
  const d = doc.body.querySelector('.vw-guide');
  assert.ok(d.open);
  const cards = () => d.querySelectorAll('.vw-guide-card');
  assert.equal(cards().length, 3, 'three cards by default');
  assert.deepEqual(cards().map(c => c.style['--i']), ['0', '1', '2'], 'staggered one after the other');
  const more = byText(d, 'button', 'More');
  assert.ok(more, 'a «More» button');
  more.click();
  assert.equal(cards().length, guide.topics().length, 'More shows every topic');
  assert.equal(byText(d, 'button', 'More'), undefined, 'and goes away');
  assert.equal(cards()[3].style['--i'], '0', 'the new cards stagger from the start again');
  assert.equal(doc.focused, cards()[3].querySelector('button'), 'focus moves to the first new card instead of getting lost');
});


