const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

// Just enough SVG DOM for face(): elements, attributes, children and style.
class El {
  constructor(tag) { this.tag = tag; this.attrs = {}; this.children = []; this.style = { vars:{}, setProperty(k, v) { this.vars[k] = v; } }; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  removeAttribute(k) { delete this.attrs[k]; }
  getAttribute(k) { return this.attrs[k] ?? null; }
  append(...nodes) { for (const n of nodes) { n.parent = this; this.children.push(n); } }
  remove() { this.parent.children = this.parent.children.filter(n => n !== this); }
  all() { return this.children.flatMap(n => [n, ...n.all()]); }
  querySelector(sel) { const classes = sel.split(',').map(s => s.trim().slice(1)); return this.all().find(n => classes.some(c => (n.attrs.class || '').split(' ').includes(c))) || null; }
}
function load(extra = {}) {
  let now = 1000;
  const frames = [];
  const window = { document:{ createElementNS:(_, tag) => new El(tag), createElement:tag => new El(tag) }, performance:{ now:() => now }, requestAnimationFrame:fn => frames.push(fn), ...extra };
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds.js'), 'utf8'), { window });
  // These tests draw the Cares face; the default pack is Llegendes (folk), tested on its own below.
  if (!extra.folk) window.gregalWinds.setAvatarTheme('cares');
  return { winds:window.gregalWinds, tick:ms => { now += ms; }, frames };
}
const groups = svg => svg.all().map(n => n.attrs.class).filter(Boolean);
// Every wind stands on its feet now; the trade kit is what sets specialists apart.
const parts = svg => svg.all().filter(n => !/wf-foot/.test(n.attrs.class || '')).length;
const squadKeys = [...fs.readFileSync(path.join(__dirname, '..', 'winds_squads.go'), 'utf8').matchAll(/^\t\t\{"([a-z]+)", "/gm)].map(m => m[1]);

test('every squad specialist is a mascot with a trade tool; personal winds keep the plain face', () => {
  const { winds } = load();
  const own = winds.face({ id:'mine', name:'Tramuntana', color:'#A8CDE2', style:'pso' }, true);
  // 16 especialistes més el cuiner i el del temps de la colla «Dia a dia».
  assert.equal(squadKeys.length, 18);
  for (const specialty of squadKeys) {
    const svg = winds.face({ id:specialty, specialty, color:'#A8CDE2', style:'pso' }, true);
    assert.equal(svg.getAttribute('data-kit'), specialty);
    assert.ok(parts(svg) >= parts(own) + 3, specialty + ' wears or carries the tool of its trade');
  }
  assert.equal(own.getAttribute('data-kit'), null);
  assert.equal(groups(own).includes('wf-prop'), false);
  assert.equal(own.getAttribute('data-mood'), 'idle');
});

test('Android draws the same specialties as the web', () => {
  const kotlin = fs.readFileSync(path.join(__dirname, '..', '..', '..', 'android', 'app', 'src', 'main', 'java', 'xyz', 'solanes', 'gregal', 'WindFace.kt'), 'utf8');
  const android = [...kotlin.matchAll(/^\s+"([a-z]+)" to MascotKit\(/gm)].map(m => m[1]).sort();
  const source = fs.readFileSync(path.join(__dirname, 'winds.js'), 'utf8');
  const block = source.match(/const kits = \{[\s\S]*?\n  \};/)[0];
  const web = [...block.matchAll(/^    ([a-z]+): \{/gm)].map(m => m[1]).sort();
  for (const specialty of squadKeys) assert.ok(web.includes(specialty), specialty + ' has a web kit');
  assert.deepEqual(android, web);
});

test('moods come only from observed chat phases and live step state', () => {
  const { winds } = load();
  const cases = [
    [{ phase:'thinking' }, 'thinking'], [{ phase:'searching' }, 'searching'], [{ phase:'scheduling' }, 'working'],
    [{ phase:'thinking', text:'Hola' }, 'writing'], [{ state:'waiting' }, 'idle'], [{ state:'cancelled' }, 'idle'],
    [{ state:'working', activity:'read' }, 'reading'], [{ state:'working', activity:'grep' }, 'searching'],
    [{ state:'working', activity:'write' }, 'writing'], [{ state:'working', activity:'bash' }, 'working'],
    [{ state:'working', activity:'plan' }, 'thinking'], [{ state:'working' }, 'working'],
    [{ state:'completed', activity:'write' }, 'done'], [{ state:'failed' }, 'failed'], [{}, 'idle'],
    [{ state:'working', activity:'discussion' }, 'discussing'], [{ phase:'thinking', voices:2 }, 'discussing'],
    [{ phase:'thinking', voices:2, text:'Jo ho veig diferent' }, 'discussing'], [{ phase:'thinking', voices:1, text:'Hola' }, 'writing'],
  ];
  for (const [work, mood] of cases) assert.equal(winds.moodOf(work), mood, JSON.stringify(work));
});

// 168: a waiting face has no text next to it everywhere, so it says it is waiting for you, in both languages.
test('a waiting face says the wind is waiting for you, in Catalan and English, and stops saying it once it is not', async () => {
  const { CLAUS } = await import('./i18n.js');
  for (const lang of ['ca', 'en']) {
    const { winds } = load({ gregalWindI18n:{ text:(key, fallback) => CLAUS[lang][key] ?? fallback } });
    const svg = winds.face({ id:'xaloc', color:'#F5B45D', style:'pso' }, false, 'waiting');
    assert.equal(svg.getAttribute('role'), 'img');
    assert.equal(svg.getAttribute('aria-label'), { ca:'T\'espera', en:'Waiting for you' }[lang]);
    assert.equal(svg.getAttribute('aria-hidden'), null);
    winds.mood(svg, 'idle');
    assert.equal(svg.getAttribute('aria-label'), null);
    assert.equal(svg.getAttribute('aria-hidden'), 'true');
  }
});

test('opening a thread acknowledges only the notices actually loaded in it', async () => {
  const ts = Math.floor(Date.now() / 1000), sent = [];
  let tick;
  const list = [1, 2].map(i => ({ ts, wind:'gregal', id:'n' + i, session:'company-gregal-s' + i, message_id:'m' + i }));
  const { winds } = load({
    setInterval(f) { tick = f; return 1; },
    api:async (url, opts) => {
      if (opts) sent.push(JSON.parse(opts.body));
      return { ok:true, json:async () => ({ novetats:list }) };
    },
  });
  winds.watchNews();
  await new Promise(r => setImmediate(r));
  winds.seen('gregal', list[0].session, []);
  assert.equal(winds.newsCount(), 2);
  winds.seen('gregal', list[0].session, [{ id:'m1' }]);
  assert.deepEqual(sent, [{ ids:['n1'] }]);
  assert.equal(winds.hasThreadNews(list[1].session), true);
  assert.equal(winds.newsCount(), 1);
  list.forEach(n => n.read = true);
  await tick();
  assert.equal(winds.newsCount(), 0);
  assert.equal(winds.hasThreadNews(list[1].session), false);
});

test('a proactive voice marks its wind until its chat is opened', async () => {
  const ts = Math.floor(Date.now() / 1000), store = {}, calls = [];
  const api = async url => { calls.push(url); return { ok:true, json:async () => ({ novetats:[{ ts, wind:'marinada', name:'Marinada', source:'remind', text:'Beu aigua' }] }) }; };
  const localStorage = { getItem:k => store[k] ?? null, setItem:(k, v) => { store[k] = v; } };
  const { winds } = load({ api, localStorage });
  winds.watchNews();
  for (let i = 0; i < 5; i++) await new Promise(r => setImmediate(r));
  assert.match(calls[0], /^\/api\/winds\/novetats\?des_de=\d+$/);
  const svg = winds.face({ id:'marinada', specialty:'shopping', color:'#F4B6C2', style:'bso' });
  assert.equal(svg.getAttribute('data-mood'), 'news');
  assert.equal(svg.getAttribute('role'), 'img');
  assert.ok(svg.getAttribute('aria-label'));
  assert.ok(svg.querySelector('.wf-badge'));
  assert.equal(winds.face({ id:'ponent', color:'#EACF87', style:'mno' }).getAttribute('data-mood'), 'idle');
  // Real work still wins over the news bubble.
  assert.equal(winds.face({ id:'marinada', color:'#F4B6C2', style:'bso' }, false, 'searching').getAttribute('data-mood'), 'searching');
  winds.seen('marinada');
  const after = winds.face({ id:'marinada', specialty:'shopping', color:'#F4B6C2', style:'bso' });
  assert.equal(after.getAttribute('data-mood'), 'idle');
  assert.equal(after.getAttribute('aria-hidden'), 'true');
  assert.ok(JSON.parse(store['gregal.winds.newsSeen']).marinada >= ts);
});

test('with a theme every face uses its pack; in free mode each wind uses its own avatar', () => {
  const { winds } = load();
  const xaloc = { id:'xaloc', name:'Xaloc', color:'#EFA68F', style:'pso', avatar:'esperit' }, plain = { id:'ponent', name:'Ponent', color:'#EACF87', style:'pso' };
  const pack = svg => svg.getAttribute('data-avatar');
  assert.equal(pack(winds.face(xaloc)), null, 'Cares by default, whatever the wind chose');
  winds.setAvatarTheme('esperit');
  assert.equal(pack(winds.face(xaloc)), 'esperit');
  assert.equal(pack(winds.face(plain, true)), 'esperit');
  winds.setAvatarTheme('free');
  assert.equal(pack(winds.face(xaloc)), 'esperit');
  assert.equal(pack(winds.face(plain)), 'pelut', 'no avatar of its own: Peluts');
  winds.setAvatarTheme('cares');
  assert.equal(pack(winds.face(xaloc)), null);
  winds.setAvatarTheme('bufador');
  assert.equal(winds.avatarTheme(), 'pelut', 'an unknown theme falls back to Peluts');
});

// 101: what a block of CSS holds, braces matched.
function cssBlock(css, at) {
  if (at < 0) return '';
  const start = css.indexOf('{', at);
  let depth = 0;
  for (let i = start; i < css.length; i++) {
    if (css[i] === '{') depth++;
    else if (css[i] === '}' && --depth === 0) return css.slice(start + 1, i);
  }
  return '';
}
const winds101 = () => fs.readFileSync(path.join(__dirname, 'winds.css'), 'utf8');

// 110: the redesigned Cares. A pose per mood (body, gaze, eyelids) that springs
// from the last one, a motion signature per mood, and eyes that carry the mood.
const poseVars = ['--wf-x', '--wf-y', '--wf-tilt', '--wf-sx', '--wf-sy', '--wf-gx', '--wf-gy', '--wf-lid', '--wf-brow', '--wf-smile'];
const poseOf = svg => Object.fromEntries(poseVars.map(v => [v, Number.parseFloat(svg.style.vars[v])]));
const allMoods = ['idle', 'thinking', 'searching', 'reading', 'writing', 'working', 'discussing', 'waiting', 'done', 'failed', 'news'];
// The keyframes a mood plays on the Cares figure, gaze and feet, from winds.css.
function moodLoops(css, mood) {
  const names = new Set();
  for (const m of css.matchAll(/([^{}]+)\{([^{}]*)\}/g)) {
    const selector = m[1].trim();
    if (!selector.includes('[data-mood=' + mood + ']') || !/\.wf-(figure|gaze|foot)/.test(selector)) continue;
    for (const a of m[2].matchAll(/animation:([^;]+)/g)) for (const part of a[1].split(',')) names.add(part.trim().split(/\s+/)[0]);
  }
  return [...names].sort();
}

test('with reduced motion a face takes its new pose at once and nothing moves', () => {
  const { winds, frames } = load({ matchMedia:q => ({ matches:/reduce/.test(q) }) });
  const w = { id:'gregal', name:'Gregal', color:'#C1B4DE', style:'mso' };
  winds.face(w, true, 'idle');
  frames.length = 0;
  assert.ok(poseOf(winds.face(w, true, 'done'))['--wf-smile'] > .4);
  assert.equal(frames.length, 0);
  const css = winds101(), reduce = cssBlock(css, css.lastIndexOf('@media (prefers-reduced-motion:reduce)'));
  assert.match(reduce, /\.winds-face, \.winds-face \* \{ animation:none !important; transition:none !important;/);
});

// 117: the minairó pack. A small round body in the wind's colour under a long
// white beard and a red barretina folded to one side, with the 110 eyes.
const classed = (svg, cls) => svg.all().filter(n => (n.attrs.class || '').split(' ').includes(cls));
const minairoCss = css => [...css.matchAll(/([^{}]+)\{([^{}]*)\}/g)].filter(m => m[1].includes('[data-avatar=minairo]') || /\.wf-(tip|beard)\b/.test(m[1]));

test('the minairó has a clean squircle body, expressive eyes and a barretina with a dark band', () => {
  const { winds } = load();
  winds.setAvatarTheme('minairo');
  assert.equal(winds.avatarTheme(), 'minairo');
  const w = { id:'tramuntana', name:'Tramuntana', color:'#A8CDE2', style:'pso' };
  for (const [large, size] of [[true, undefined], [false, 40], [false, 24]]) {
    const svg = winds.face(w, large, 'idle', size);
    assert.equal(svg.getAttribute('data-avatar'), 'minairo');
    for (const part of ['wf-pose', 'wf-figure', 'wf-body', 'wf-barretina', 'wf-band', 'wf-tip', 'wf-eyes'])
      assert.equal(classed(svg, part).length, 1, part + ' at ' + (size || 'large'));
    assert.equal(classed(svg, 'wf-eye').length, 2, 'two expressive eyes');
  }
  const body = classed(winds.face(w, true), 'wf-body')[0];
  assert.equal(body.tag, 'rect', 'squircle body');
  assert.match(body.attrs.fill || '', /^url\(#wf\d+/, 'the body is painted with a gradient');
  assert.ok(groups(winds.face(w, true)).includes('wf-ground'), 'the whole figure stands on its ground');
});

test('minairons include Catalan mythology variants (minairó, tió, dama d\'aigua, follet/drac) omitted below 28 px', () => {
  const { winds } = load();
  winds.setAvatarTheme('minairo');
  const crew = ['tramuntana', 'gregal', 'llevant', 'xaloc', 'migjorn', 'garbi', 'ponent', 'mestral', 'brisa', 'marinada', 'terral', 'embat'];
  const drawn = crew.map(name => winds.face({ id:name, name, color:'#EFA68F', style:'pso' }, true));
  const variantMarks = ['wf-canut', 'wf-mouth', 'wf-fada', 'wf-drac'];
  const seen = new Set(drawn.flatMap(svg => variantMarks.filter(c => classed(svg, c).length)));
  assert.equal(seen.size, 4, 'all 4 Catalan mythology variants appear: ' + [...seen].join(', '));
  for (const name of crew) {
    const small = winds.face({ id:name, name, color:'#EFA68F', style:'pso' }, false, 'idle', 24);
    const marks = variantMarks.filter(c => classed(small, c).length);
    assert.deepEqual(marks, [], 'small faces stay clean without tiny accessories');
  }
});

test('every mood works on the minairó, with its own pose and motion', () => {
  const { winds } = load(), css = winds101();
  winds.setAvatarTheme('minairo');
  const w = { id:'pessic', name:'Pessic', color:'#C1B4DE', style:'bto' };
  const seen = new Map();
  for (const mood of allMoods) {
    const svg = winds.face({ ...w, id:'m-' + mood }, true, mood);
    assert.equal(svg.getAttribute('data-mood'), mood);
    const look = JSON.stringify([poseOf(svg), moodLoops(css, mood), svg.all().filter(n => /wf-badge/.test(n.attrs.class || '')).length]);
    for (const [other, was] of seen) assert.notEqual(look, was, mood + ' looks like ' + other);
    seen.set(mood, look);
  }
  const rules = minairoCss(css), rule = (sel, re) => rules.find(m => sel(m[1]) && re.test(m[2]));
  assert.ok(rule(s => /\.wf-tip/.test(s) && !/data-mood/.test(s), /animation:wf-\w+/), 'the barretina tip bobs');
  assert.ok(rule(s => /\[data-avatar=minairo\]\[data-mood=working\] \.wf-figure/.test(s), /animation:/), 'working has its own motion');
  for (const m of rules) assert.doesNotMatch(m[2], /!important/, 'reduced motion stills it all: ' + m[1].trim());
});

const barretines = ['#C9342C', '#6E2F6B', '#2E6B3F', '#C8962E', '#26406E', '#7D1F33'];
const capOf = svg => svg.getAttribute('data-barretina');

test('each minairó wears a barretina from the palette, the same for the same wind', () => {
  const { winds } = load();
  winds.setAvatarTheme('minairo');
  const bodies = ['#EFA68F', '#A8CDE2', '#BFCFA4', '#C1B4DE', '#EACF87', '#9ED3C5', '#E8AEC2', '#F5B45D', '#BCC4D4', '#C9342C', '#26406E'];
  const seen = new Map();
  for (let i = 0; i < 120; i++) {
    const id = 'vent-' + i, color = bodies[i % bodies.length];
    const cap = capOf(winds.face({ id, name:'Vent ' + i, color, style:'pso' }, true));
    assert.ok(barretines.includes(cap), cap + ' is from the palette');
    assert.equal(capOf(winds.face({ id, name:'Vent ' + i, color, style:'pso' }, false, 'idle', 24)), cap, 'the same wind, the same barretina, at every size');
    seen.set(cap, (seen.get(cap) || 0) + 1);
  }
  assert.equal(seen.size, barretines.length, 'every colour of the palette is worn');
  assert.equal(classed(winds.face({ id:'vent-1', color:'#A8CDE2', style:'pso' }, true), 'wf-band')[0].attrs.fill, '#17141A', 'the black band stays');
});

test('a wind can pick its own barretina in the fourth letter of its style, any palette colour', () => {
  const { winds } = load();
  winds.setAvatarTheme('minairo');
  const picks = { v:'#C9342C', m:'#6E2F6B', f:'#2E6B3F', o:'#C8962E', b:'#26406E', g:'#7D1F33' };
  for (const [letter, hex] of Object.entries(picks)) assert.equal(capOf(winds.face({ id:'llevant', color:'#EFA68F', style:'pso' + letter }, true)), hex, letter);
  const auto = capOf(winds.face({ id:'llevant', color:'#A8CDE2', style:'pso' }, true));
  assert.equal(capOf(winds.face({ id:'llevant', color:'#A8CDE2', style:'psox' }, true)), auto, 'an unknown letter keeps the automatic pick');
});

// 167: a small Cares face is clay too, holding its sheet's still frame; the other packs stay drawn.
test('a small Cares face is handed to the clay player as a still face; large ones and the other packs are not', () => {
  const played = [];
  const gregalCharacters = { play(svg, w, still) { played.push({ svg, w, still }); return 'clay'; } };
  // Mapa de vent paints on a canvas it watches: a context and an observer that do nothing.
  const document = { addEventListener() {}, createElementNS:(_, tag) => new El(tag), createElement:tag => Object.assign(new El(tag), { getContext:() => ({}) }) };
  const IntersectionObserver = class { observe() {} };
  const { winds } = load({ gregalCharacters, document, IntersectionObserver });
  const w = { id:'xaloc', name:'Xaloc', color:'#EFA68F', style:'pso', kit:'books' };
  assert.equal(winds.face(w), 'clay', 'a list row');
  assert.equal(winds.face(w, false, 'reading', 30), 'clay', 'the chat header');
  assert.deepEqual(played.map(p => [p.w.id, p.still, p.svg.getAttribute('data-mood'), p.svg.getAttribute('data-kit')]), [['xaloc', true, 'idle', 'books'], ['xaloc', true, 'reading', 'books']]);
  played.length = 0;
  assert.notEqual(winds.face(w, true), 'clay', 'a large face is played by its caller, as before');
  assert.notEqual(winds.face(w, 'figure'), 'clay', 'a scene keeps its drawing');
  for (const pack of ['cap', 'rosa', 'mapa', 'esperit']) {
    winds.setAvatarTheme(pack);
    for (const size of [undefined, 24, 48]) assert.notEqual(winds.face(w, false, 'idle', size), 'clay', pack + ' stays drawn at ' + size);
    assert.notEqual(winds.face(w, true), 'clay', pack + ' stays drawn large');
  }
  assert.deepEqual(played, []);
});

test('Peluts is the default pack; Llegendes (folk): a felt character per wind, tinted, with its own eyes', () => {
  const { winds } = load({ folk:true });
  assert.equal(winds.avatarTheme(), 'pelut', 'the felt tions looked alike and brown: Peluts by default');
  winds.setAvatarTheme('folk');
  const cast = new Set();
  for (const id of ['gregal', 'xaloc', 'mestral', 'ponent', 'garbi', 'rierol']) {
    const svg = winds.face({ id, name:id, color:'#EFC69A' });
    assert.equal(svg.getAttribute('data-avatar'), 'folk');
    const who = svg.getAttribute('data-folk');
    assert.ok(['minairo', 'dona', 'tio'].includes(who), who);
    cast.add(who);
    const hrefs = svg.all().filter(n => n.tag === 'image').map(i => i.getAttribute('href'));
    assert.deepEqual(hrefs.sort(), ['/app/characters/folk/' + who + '.eyes.webp', '/app/characters/folk/' + who + '.mask.webp', '/app/characters/folk/' + who + '.webp'].sort());
    assert.equal(svg.all().find(n => n.tag === 'rect').getAttribute('fill'), '#EFC69A');
    // The same wind is always the same character (Android picks it from the same hash).
    assert.equal(winds.face({ id, name:id }).getAttribute('data-folk'), who);
  }
  assert.ok(cast.size > 1, 'more than one character among six winds');
});
test('Peluts with the same name keep their own tint and all six silhouettes', () => {
  const { winds } = load();
  winds.setAvatarTheme('pelut');
  const bodies = new Set();
  for (const shape of 'onsguw') {
    const color = shape === 'o' ? '#27292F' : '#20BE92';
    const svg = winds.face({id:'gregal-'+shape, name:'Gregal', color, style:'ps'+shape}, true);
    assert.equal(svg.getAttribute('data-wind'), 'gregal-'+shape);
    assert.equal(svg.getAttribute('data-shape'), shape);
    assert.ok(svg.all().some(n => n.attrs['stop-color'] === color));
    bodies.add(svg.querySelector('.wf-body').attrs.d);
  }
  assert.equal(bodies.size, 6);
});
