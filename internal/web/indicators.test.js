const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const vm = require('node:vm');
const source = (fs.readFileSync(require('node:path').join(__dirname, 'index.html'), 'utf8') + '\n' + fs.readFileSync(require('node:path').join(__dirname, 'app/main.js'), 'utf8')).replace(/\r\n/g, '\n');
function slice(start, end) { return source.slice(source.indexOf(start), source.indexOf(end, source.indexOf(start))); }
test('context details and speed remain visible independently of work steps', () => {
  const gauge = { hidden: true, dataset: {}, firstElementChild: { style: {} }, classList: { toggle() {} }, setAttribute(k, v) { this[k] = v; } };
  const speed = { hidden: true };
  const sandbox = { sending: true, $: id => ({ ctxGauge: gauge, speedReadout: speed })[id], document: { documentElement: { lang: 'ca' } }, gregalT: k => k === 'ui.speed.average' ? '{v} ({n})' : 'help' };
  vm.runInNewContext(slice('function updateCtxGauge(r)', '// --- Temps del torn') + '\n' + slice('let turnSpeed = null;', "let turnPhase = 'idle'"), sandbox);
  sandbox.updateCtxGauge({context_window: 10000, used_tokens: 2500});
  assert.equal(gauge.hidden, true, 'a nearly empty context stays hidden'); assert.match(gauge.dataset.tooltip, /25%/);
  sandbox.updateCtxGauge({context_window: 10000, used_tokens: 5000});
  assert.equal(gauge.hidden, false); assert.match(gauge.dataset.tooltip, /50%/); assert.equal(gauge['aria-valuetext'], gauge.dataset.tooltip);
  sandbox.speedReset(); sandbox.speedAdd({pp: 100, tg: 20, prompt: 1000, cached: 0, completion: 100, ttft_ms: 10000, gen_ms: 5000});
  assert.equal(speed.hidden, false); assert.match(speed.textContent, /20(\.0)? t\/s/); assert.doesNotMatch(speed.textContent, /PP|TG/);
  sandbox.updateCtxGauge({context_window: 0}); assert.equal(gauge.hidden, true);
  sandbox.speedReset(); assert.equal(speed.hidden, true);
});

test('the speed readout only shows while a turn is running', () => {
  const speed = { hidden: true };
  const sandbox = { sending: false, $: id => ({ speedReadout: speed })[id], gregalT: k => k === 'ui.speed.average' ? '{v} ({n})' : 'help' };
  vm.runInNewContext(slice('let turnSpeed = null;', "let turnPhase = 'idle'"), sandbox);
  const call = { tg: 20, completion: 100, gen_ms: 5000 };
  // A session that finished in the background replays its speed events when you come back to it.
  sandbox.speedAdd(call);
  assert.equal(speed.hidden, true, 'a finished turn must not bring the readout back');
  sandbox.sending = true;
  sandbox.speedAdd(call);
  assert.equal(speed.hidden, false);
});

test('the go-to-end button follows the content, not only the scroll', () => {
  const button = { hidden: true };
  const main = { scrollHeight: 3000, scrollTop: 0, clientHeight: 700, style: {}, addEventListener() {} };
  let onContent = null;
  const frames = [];
  // The page waits for the next animation frame before it looks again.
  const contentChanged = () => { onContent(); frames.splice(0).forEach(fn => fn()); };
  const sandbox = {
    main, hero: { hidden: true }, $: id => ({ toBottom: button })[id], linkFileRefs() {},
    requestAnimationFrame(fn) { frames.push(fn); return frames.length; },
    MutationObserver: class { constructor(fn) { onContent = fn; } observe() {} },
  };
  vm.runInNewContext(slice('function nearBottom()', '// Icones dels missatges') + '\n' +
    slice('function paintScrollDown()', "main.addEventListener('scroll'") + '\n' +
    slice('let frefFrame = 0;', "main.addEventListener('click'"), sandbox);
  sandbox.deixaFinal(); // the reader scrolled up
  sandbox.paintScrollDown();
  assert.equal(button.hidden, false, 'a long conversation read from the top shows the button');
  // Another conversation is opened: the content is replaced by a short one and nothing scrolls.
  main.scrollHeight = 700;
  contentChanged();
  assert.equal(button.hidden, true, 'everything fits: there is no end to go to');
  // The answer grows below while the reader stays at the top.
  main.scrollHeight = 3000;
  contentChanged();
  assert.equal(button.hidden, false);
});

test('the go-to-end button lands at the end and stays there while the answer grows', () => {
  const button = { hidden: false };
  const on = {};
  const main = {
    scrollHeight: 3000, clientHeight: 700, children: [], style: {}, _top: 0,
    get scrollTop() { return this._top; },
    // A real element clamps scrollTop to the content it has.
    set scrollTop(v) { this._top = Math.max(0, Math.min(v, this.scrollHeight - this.clientHeight)); },
    addEventListener(type, fn) { on[type] = fn; },
  };
  let onContent = null, onResize = null;
  const frames = [];
  const contentChanged = () => { onContent(); frames.splice(0).forEach(fn => fn()); };
  const sandbox = {
    main, hero: { hidden: true }, $: id => ({ toBottom: button })[id], linkFileRefs() {},
    requestAnimationFrame(fn) { frames.push(fn); return frames.length; },
    MutationObserver: class { constructor(fn) { onContent = fn; } observe() {} },
    ResizeObserver: class { constructor(fn) { onResize = fn; } observe() {} },
  };
  vm.runInNewContext(slice('function nearBottom()', '// Icones dels missatges') + '\n' +
    slice('function paintScrollDown()', "main.addEventListener('scroll'") + '\n' +
    slice('let frefFrame = 0;', "main.addEventListener('click'"), sandbox);
  // The reader scrolls up with the wheel to read an earlier answer.
  on.wheel({ deltaY: -120 });
  main.scrollTop = 400;
  on.scroll();
  sandbox.paintScrollDown();
  assert.equal(button.hidden, false);
  // New text arrives below: the reader is left where they were.
  main.scrollHeight = 3400;
  contentChanged();
  assert.equal(main.scrollTop, 400, 'growing content must not pull a reader who scrolled up');
  // «Go to the end»: straight to the real end, not a smooth scroll to an old height.
  sandbox.vesAlFinal();
  assert.equal(main.scrollTop, 2700);
  assert.equal(button.hidden, true);
  // The answer keeps streaming and an image loads later: it stays at the end.
  main.scrollHeight = 3900;
  contentChanged();
  assert.equal(main.scrollTop, 3200);
  main.scrollHeight = 4300;
  on.load();
  assert.equal(main.scrollTop, 3600);
  main.scrollHeight = 4500;
  onResize();
  assert.equal(main.scrollTop, 3800, 'a block that grows without a DOM change is followed too');
  // Scrolling down at the end does not let go; scrolling up does.
  on.wheel({ deltaY: 100 });
  main.scrollHeight = 4600;
  contentChanged();
  assert.equal(main.scrollTop, 3900);
  on.wheel({ deltaY: -100 });
  main.scrollTop = 3500;
  main.scrollHeight = 5000;
  contentChanged();
  assert.equal(main.scrollTop, 3500);
  // Dragging the finger down (scrolling up) also lets go; coming back to the end follows again.
  sandbox.vesAlFinal();
  on.touchstart({ touches: [{ clientY: 300 }] });
  on.touchmove({ touches: [{ clientY: 360 }] });
  main.scrollTop = 4000;
  main.scrollHeight = 5200;
  contentChanged();
  assert.equal(main.scrollTop, 4000);
  main.scrollTop = 5200;
  on.scroll();
  main.scrollHeight = 5600;
  contentChanged();
  assert.equal(main.scrollTop, 4900);
});

test('scrolling up by any means lets go of the end; a shrinking conversation and its buttons do not', () => {
  const button = { hidden: false };
  const on = {};
  const main = {
    scrollHeight: 3000, clientHeight: 700, clientWidth: 900, children: [], style: {}, _top: 0,
    get scrollTop() { return this._top; },
    set scrollTop(v) { this._top = Math.max(0, Math.min(v, this.scrollHeight - this.clientHeight)); },
    addEventListener(type, fn) { on[type] = fn; },
  };
  let onContent = null, now = 1000;
  const frames = [];
  const contentChanged = () => { onContent(); frames.splice(0).forEach(fn => fn()); };
  const sandbox = {
    main, hero: { hidden: true }, $: id => ({ toBottom: button })[id], linkFileRefs() {},
    Date: { now: () => now },
    requestAnimationFrame(fn) { frames.push(fn); return frames.length; },
    MutationObserver: class { constructor(fn) { onContent = fn; } observe() {} },
  };
  vm.runInNewContext(slice('function nearBottom()', '// Icones dels missatges') + '\n' +
    slice('function paintScrollDown()', "main.addEventListener('scroll'") + '\n' +
    slice('let frefFrame = 0;', "main.addEventListener('click'"), sandbox);
  sandbox.vesAlFinal();
  assert.equal(main.scrollTop, 2300);
  assert.equal(main.style.overflowAnchor, 'none', 'while following, the browser must not shift scrollTop on its own');
  // A smooth scroll that was still running takes one more step up after the jump: back to the end.
  main.scrollTop = 2210;
  on.scroll();
  assert.equal(main.scrollTop, 2300, 'a late step of an earlier scroll is not the reader leaving');
  now += 1000;
  // PageUp with the focus elsewhere, Ctrl+F, an overlay scrollbar: only the scroll position says so.
  main.scrollTop = 1700;
  on.scroll();
  main.scrollHeight = 3400;
  contentChanged();
  assert.equal(main.scrollTop, 1700, 'a view that moved up is not pulled back to the end');
  assert.equal(button.hidden, false);
  assert.equal(main.style.overflowAnchor, '', 'a reader further up keeps scroll anchoring');
  // The prompt navigator says so before its smooth scroll starts.
  sandbox.vesAlFinal();
  on['gregal:puja']();
  main.scrollHeight = 3600;
  contentChanged();
  assert.equal(main.scrollTop, 2700);
  // A block folds while following: the browser clamps scrollTop, more text arrives, then the scroll event.
  sandbox.vesAlFinal();
  assert.equal(main.scrollTop, 2900);
  now += 1000;
  main.scrollHeight = 3000;
  main.scrollTop = main.scrollTop;
  main.scrollHeight = 3100;
  on.scroll();
  contentChanged();
  assert.equal(main.scrollTop, 2400, 'a clamp is not a reader scrolling up');
  // Allow/Deny and the answer options keep following; opening a block lets go.
  const target = hit => ({ closest: () => hit });
  on.pointerdown({ target: target(null), offsetX: 10 });
  main.scrollHeight = 3300;
  contentChanged();
  assert.equal(main.scrollTop, 2600);
  on.pointerdown({ target: target({}), offsetX: 10 });
  main.scrollHeight = 3500;
  contentChanged();
  assert.equal(main.scrollTop, 2600);
});
