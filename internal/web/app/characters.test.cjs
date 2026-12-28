// El reproductor dels vents de plastilina (characters.js): un DOM i un canvas
// falsos que apunten què s'hi dibuixa, i les imatges que el test diu que hi ha.
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const manifest = JSON.parse(fs.readFileSync(path.join(__dirname, 'characters', 'manifest.json'), 'utf8'));
const SIZE = manifest.size;

class Node {
  constructor(tag, doc) { this.tag = tag; this.doc = doc; this.attrs = {}; this.children = []; this.parent = null; this.style = { setProperty() {} }; }
  setAttribute(k, v) { this.attrs[k] = String(v); }
  getAttribute(k) { return this.attrs[k] ?? null; }
  removeAttribute(k) { delete this.attrs[k]; }
  append(...nodes) { for (const n of nodes) { n.parent = this; this.children.push(n); } }
  remove() { if (this.parent) this.parent.children = this.parent.children.filter(c => c !== this); this.parent = null; }
  replaceWith(n) { const p = this.parent; if (!p) return; p.children[p.children.indexOf(this)] = n; n.parent = p; this.parent = null; }
  // Enough for winds.js's face(): a tag or one of a few classes.
  querySelector(sel) {
    const all = n => n.children.flatMap(c => [c, ...all(c)]), hit = (n, one) => one.startsWith('.') ? (n.attrs.class || '').split(' ').includes(one.slice(1)) : n.tag === one;
    return all(this).find(n => sel.split(',').some(one => hit(n, one.trim()))) || null;
  }
  getBoundingClientRect() { return this.rect || { left: 0, top: 0, width: SIZE, height: SIZE }; }
  get isConnected() { let n = this; while (n.parent) n = n.parent; return n === this.doc.root; }
}
// A canvas whose pixels are plain arrays: drawImage copies an image's pixels
// (or records a frame drawn from another canvas), getImageData reads them back.
class Canvas extends Node {
  constructor(doc) {
    super('canvas', doc); this.width = 300; this.height = 150; this.draws = []; this.shapes = [];
    const self = this;
    // Where each stroked shape lands: its 0..16 icon box moved and scaled, and its colour.
    let at = { x: 0, y: 0, k: 1 }; const saved = [];
    this.ctx = {
      globalAlpha: 1, globalCompositeOperation: 'source-over',
      clearRect() { self.draws = []; self.shapes = []; },
      drawImage(src, ...args) {
        if (src.tag !== 'canvas') { self.pixels = Uint8ClampedArray.from(src.pixels); self.sheet = src.sheet; return; }
        self.source = src;
        self.draws.push({ sheet: src.sheet, sx: args[0], alpha: this.globalAlpha, op: this.globalCompositeOperation });
      },
      // The trade badge: a disc and the icon's path, recorded after the frame they are drawn over.
      save() { saved.push(at); }, restore() { at = saved.pop(); },
      translate(x, y) { at = { ...at, x: at.x + x * at.k, y: at.y + y * at.k }; }, scale(k) { at = { ...at, k: at.k * k }; },
      beginPath() {}, arc() {}, fill() {},
      stroke(shape) { if (shape) { self.draws.push({ icon: shape.d }); self.shapes.push({ d: shape.d, ...at, color: this.strokeStyle }); } },
      getImageData() { return { data: self.pixels || new Uint8ClampedArray(self.width * self.height * 4) }; },
      putImageData(image) { self.pixels = image.data; },
    };
  }
  getContext() { return this.ctx; }
}

// `real` runs the real winds.js too, so its face() hands faces to the player as the app does.
function load({ files = null, reduced = false, winds = {}, real = false } = {}) {
  let now = 0;
  const frames = new Map(), timers = new Map(), fetched = [], events = {}, motion = [];
  let serial = 0, count = 0, mutated;
  const preference = { get matches() { return reduced; }, addEventListener(k, fn) { if (k === 'change') motion.push(fn); } };
  const doc = {
    hidden: false,
    createElement: tag => tag === 'canvas' ? new Canvas(doc) : new Node(tag, doc),
    createElementNS: (_, tag) => new Node(tag, doc),
    addEventListener(k, f) { (events[k] ||= []).push(f); },
  };
  doc.documentElement = doc.root = new Node('root', doc);
  let observer;
  class IntersectionObserver { constructor(f) { observer = this; this.f = f; this.targets = []; } observe(t) { this.targets.push(t); } unobserve(t) { this.targets = this.targets.filter(x => x !== t); } }
  // Every sheet exists unless the test lists the ones that do. A sheet's
  // pixels are grey clay; its mask covers the first pixel only, its cap mask the second.
  class Image {
    set src(url) {
      fetched.push(url);
      const name = url.replace('/app/characters/', '');
      setImmediate(() => {
        if (files && !files.includes(name)) return this.onerror(new Error('404'));
        const mood = name.split('/')[1].split('.')[0], width = manifest.moods[mood].frames * SIZE;
        // The fake canvas records frame coordinates separately. One row
        // covers all colour assertions without tinting millions of fake pixels.
        this.pixels = new Uint8ClampedArray(width * 4).fill(200);
        if (name.endsWith('.mask.webp')) { this.pixels.fill(0); this.pixels[3] = 255; }
        if (name.endsWith('.cap.webp')) { this.pixels.fill(0); this.pixels[7] = 255; }
        this.sheet = name;
        this.onload();
      });
    }
  }
  const moods = [];
  const window = {
    document: doc, Image, IntersectionObserver, Path2D: class { constructor(d) { this.d = d; } },
    performance: { now: () => now },
    requestAnimationFrame(f) { frames.set(++serial, f); return serial; },
    cancelAnimationFrame(id) { frames.delete(id); },
    setTimeout(f, ms) { timers.set(++serial, {f, due:now+ms}); return serial; },
    clearTimeout(id) { timers.delete(id); },
    MutationObserver: class { constructor(f) { mutated = f; } observe() {} },
    matchMedia: () => preference,
    fetch: async url => { fetched.push(url); return { ok: true, json: async () => manifest }; },
    gregalWinds: {
      hasNews: id => (winds.news || []).includes(id),
      kitIcon: kit => ({ books: 'M8 4.5v9' })[kit] || null,
      mood(svg, mood) { moods.push(mood); svg.setAttribute('data-mood', mood); return svg; },
    },
  };
  // The real winds.js, drawing the clay Cares (the default pack is Llegendes, which has no sheets).
  if (real) { delete window.gregalWinds; vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'winds.js'), 'utf8'), { window }); window.gregalWinds.setAvatarTheme('cares'); }
  vm.runInNewContext(fs.readFileSync(path.join(__dirname, 'characters.js'), 'utf8'), { window });
  return {
    chars: window.gregalCharacters, doc, fetched, moods, events, face: (...args) => window.gregalWinds.face(...args), kitIcon: kit => window.gregalWinds.kitIcon(kit),
    // One animation frame `ms` later.
    frame(ms = 16) {
      now += ms;
      for (const [id, timer] of [...timers]) if (timer.due <= now) { timers.delete(id); timer.f(); }
      for (const [id, fn] of [...frames]) { frames.delete(id); count++; fn(now); }
    },
    frames: () => frames.size, timers: () => timers.size, frameCount: () => count,
    reduce(value) { reduced=value; for (const f of motion) f(preference); },
    prune() { mutated?.([{removedNodes:[{nodeType:1}]}]); },
    see(target, visible) { observer.f([{ target, isIntersecting: visible }]); },
    watched: target => observer.targets.includes(target),
  };
}
// The fake images load on setImmediate; a few turns let the manifest, both images and the tint finish.
const settle = async () => { for (let i = 0; i < 10; i++) await new Promise(r => setImmediate(r)); };
// The face winds.js would draw, already on the page.
function svgFace(env, mood = 'idle', attrs = {}) {
  const svg = new Node('svg', env.doc);
  svg.setAttribute('class', 'winds-face winds-face-large');
  svg.setAttribute('data-mood', mood);
  svg.setAttribute('aria-hidden', 'true');
  for (const [k, v] of Object.entries(attrs)) svg.setAttribute(k, v);
  const box = new Node('span', env.doc);
  env.doc.root.append(box); box.append(svg);
  return { svg, box };
}
const wind = { id: 'xaloc', name: 'Xaloc', color: '#FF8000', style: 'pss' };
const lastDraw = canvas => canvas.draws.at(-1);

test('tint multiplies the clay by the wind colour as far as the mask covers it and keeps its alpha', () => {
  const { chars } = load();
  const pixels = Uint8ClampedArray.from([200, 200, 200, 255, 200, 200, 200, 255, 200, 200, 200, 128]);
  const mask = Uint8ClampedArray.from([255, 255, 255, 255, 255, 255, 255, 0, 255, 255, 255, 128]);
  chars.tint(pixels, mask, [255, 128, 0]);
  assert.deepEqual([...pixels.slice(0, 4)], [200, 100, 0, 255], 'full mask: the colour');
  assert.deepEqual([...pixels.slice(4, 8)], [200, 200, 200, 255], 'no mask: the clay as it is (eyes, blush)');
  assert.deepEqual([...pixels.slice(8, 12)], [200, 150, 100, 128], 'half mask: half way, alpha untouched');
});






test('a missing sheet keeps the code-drawn face', async () => {
  const env = load({ files: ['curl/idle.webp', 'curl/idle.mask.webp'] });
  const { svg, box } = svgFace(env, 'thinking');
  env.chars.play(svg, wind);
  await settle();
  assert.equal(box.children[0], svg, 'no thinking sheet: the svg stays');
  // A clay face whose next mood has no sheet goes back to the svg in that mood.
  const other = svgFace(env);
  env.chars.play(other.svg, wind);
  await settle();
  const canvas = other.box.children[0];
  assert.equal(canvas.tag, 'canvas');
  env.chars.mood(canvas, 'working');
  await settle();
  assert.equal(other.box.children[0], other.svg);
  assert.equal(other.svg.getAttribute('data-mood'), 'working');
});





test('a minairó plays the minairó clay sheets, whatever its silhouette, and keeps its drawing without them', async () => {
  const env = load();
  const { svg, box } = svgFace(env, 'idle', { 'data-avatar': 'minairo' });
  assert.equal(env.chars.play(svg, { ...wind, avatar: 'minairo' }), svg);
  await settle();
  assert.ok(env.fetched.includes('/app/characters/minairo/idle.webp') && env.fetched.includes('/app/characters/minairo/idle.mask.webp'));
  assert.ok(!env.fetched.some(u => u.includes('/curl/')), 'not the curl of its style');
  assert.equal(box.children[0].tag, 'canvas');
  assert.deepEqual(lastDraw(box.children[0]), { sheet: 'minairo/idle.webp', sx: 0, alpha: 1, op: 'source-over' });
  const bare = load({ files: [] });
  const drawn = svgFace(bare, 'idle', { 'data-avatar': 'minairo' });
  bare.chars.play(drawn.svg, { ...wind, avatar: 'minairo' });
  await settle();
  assert.equal(drawn.box.children[0], drawn.svg, 'no minairó sheets: the drawn minairó stays');
});



test('the tinted sheets kept for later are bounded: many colours do not pile up, the oldest is tinted again', async () => {
  const env = load();
  const colours = Array.from({ length: 30 }, (_, i) => '#' + (0x102030 + i * 0x010101).toString(16).toUpperCase());
  for (const color of colours) {
    env.chars.play(svgFace(env, 'idle', { 'data-avatar': 'pelut' }).svg, { ...wind, id: undefined, color, avatar: 'pelut' }, true);
    await settle();
  }
  const loads = () => env.fetched.filter(u => u.endsWith('pelut/idle.webp')).length;
  assert.equal(loads(), 30);
  env.chars.play(svgFace(env, 'idle', { 'data-avatar': 'pelut' }).svg, { ...wind, id: undefined, color: colours.at(-1), avatar: 'pelut' }, true);
  await settle();
  assert.equal(loads(), 30, 'a recent colour is still kept');
  env.chars.play(svgFace(env, 'idle', { 'data-avatar': 'pelut' }).svg, { ...wind, id: undefined, color: colours[0], avatar: 'pelut' }, true);
  await settle();
  assert.equal(loads(), 31, 'the oldest was let go');
});

// 142: while a turn works, the big wind handles the prop of its work kind.
const props = { searching: 'magnifier', reading: 'book', writing: 'pencil', working: 'laptop', thinking: 'gear', done: 'confetti' };



test('reduced motion holds each sheet on its still frame, with the prop in view, and switches without a crossfade', async () => {
  const env = load({ reduced: true });
  const { svg, box } = svgFace(env);
  env.chars.play(svg, wind);
  await settle();
  const canvas = box.children[0];
  env.frame(500);
  assert.deepEqual(canvas.draws, [{ sheet: 'curl/idle.webp', sx: 0, alpha: 1, op: 'source-over' }], 'no prop: the first frame');
  for (const mood of Object.keys(props)) {
    const still = manifest.moods[mood].still;
    assert.ok(still > 0 && still < manifest.moods[mood].frames, `${mood} picks a frame of its own`);
    env.chars.mood(canvas, mood);
    await settle();
    env.frame(500);
    assert.deepEqual(canvas.draws, [{ sheet: `curl/${mood}.webp`, sx: still * SIZE, alpha: 1, op: 'source-over' }], mood);
  }
  assert.equal(manifest.moods.done.still, manifest.moods.done.frames - 1, 'done stills on its last frame: the confetti has landed');
});

test('the player pauses off screen and while the tab is hidden', async () => {
  const env = load();
  const { svg, box } = svgFace(env);
  env.chars.play(svg, wind);
  await settle();
  const canvas = box.children[0], step = 1000 / manifest.fps;
  env.see(canvas, false);
  env.frame(2 * step + 1);
  assert.equal(lastDraw(canvas).sx, 0, 'off screen: no new frame');
  env.see(canvas, true);
  env.frame(1);
  assert.equal(lastDraw(canvas).sx, 2 * SIZE);
  env.doc.hidden = true;
  env.frame(2 * step);
  assert.equal(lastDraw(canvas).sx, 2 * SIZE, 'hidden tab: no new frame');
  env.doc.hidden = false;
  for (const f of env.events.visibilitychange) f();
  env.frame(1);
  assert.equal(lastDraw(canvas).sx, 4 * SIZE);
  // A face that left the page stops being drawn.
  box.remove();
  env.frame(5 * step);
  assert.equal(lastDraw(canvas).sx, 4 * SIZE);
});







test('a custom Pelut silhouette is never replaced with the round animation', async () => {
  const env = load();
  const { svg, box } = svgFace(env, 'idle', { 'data-avatar':'pelut', 'data-shape':'w' });
  env.chars.play(svg, { ...wind, style:'psw' });
  await settle();
  assert.equal(box.children[0], svg);
  assert.equal(env.fetched.length, 0);
});

test('idle playback follows sprite cadence, terminal moods and pointer holds stop frame requests',async()=>{
 const env=load(), pair=svgFace(env)
 env.chars.play(pair.svg,wind)
 await settle()
 const canvas=pair.box.children[0]
 env.frame()
 assert.equal(env.frames(),0,'wait for a new sprite rather than polling every display refresh')
 assert.equal(env.timers(),1)
 for(let i=0;i<60;i++)env.frame(1000/60)
 assert.ok(env.frameCount()<=15,'12 fps with at most two refreshes around the initial draw')
 env.events.pointermove[0]({clientX:0,clientY:120})
 env.frame()
 await settle()
 env.frame()
 assert.equal(lastDraw(canvas).sheet,'curl/look.webp')
 assert.equal(env.frames(),0)
 env.frame(2010)
 assert.equal(lastDraw(canvas).sheet,'curl/idle.webp')
 env.chars.mood(canvas,'done')
 await settle()
 env.frame(3000)
 assert.equal(lastDraw(canvas).sx,(manifest.moods.done.frames-1)*SIZE)
 assert.equal(env.frames()+env.timers(),0,'no work after the confetti lands')
})

test('reduced motion is live and a detached hidden player releases its observer',async()=>{
 const env=load(), pair=svgFace(env,'reading')
 env.chars.play(pair.svg,wind)
 await settle()
 const c=pair.box.children[0]
 env.frame(260)
 env.reduce(true)
 assert.equal(lastDraw(c).sx,manifest.moods.reading.still*SIZE)
 assert.equal(env.frames()+env.timers(),0)
 env.reduce(false)
 env.frame(370)
 assert.notEqual(lastDraw(c).sx,manifest.moods.reading.still*SIZE)
 env.see(c,false)
 assert.equal(env.frames()+env.timers(),0)
 pair.box.remove()
 env.prune()
 assert.equal(env.watched(c),false)
})

test('transient image failure can recover and a late failure cannot replace a newer mood',async()=>{
 const files=[], env=load({files})
 const first=svgFace(env)
 env.chars.play(first.svg,wind); await settle()
 assert.equal(first.box.children[0].tag,'svg')
 files.push('curl/idle.webp','curl/idle.mask.webp')
 const next=svgFace(env)
 env.chars.play(next.svg,wind); await settle()
 assert.equal(next.box.children[0].tag,'canvas')
 const c=next.box.children[0]
 env.chars.mood(c,'reading')
 env.chars.mood(c,'idle')
 await settle()
 assert.equal(next.box.children[0].tag,'canvas')
})

test('the last face map cannot resurrect an evicted full-colour sheet',async()=>{
 const env=load()
 for(let n=0;n<8;n++){
  const p=svgFace(env)
  env.chars.play(p.svg,{...wind,id:'id'+n,color:'#12000'+n})
  await settle()
  p.box.remove()
  env.frame()
 }
 const loads=()=>env.fetched.filter(u=>u.endsWith('curl/idle.webp')).length
 assert.equal(loads(),8)
 const again=svgFace(env)
 env.chars.play(again.svg,{...wind,id:'id0',color:'#120000'})
 await settle()
 assert.equal(loads(),9,'oldest full sheet must leave the 32 MiB cache')
})
