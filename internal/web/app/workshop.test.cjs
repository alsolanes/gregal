const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

class Element {
  constructor(tag) {
    this.tagName = tag.toUpperCase(); this.children = []; this.dataset = {}; this.attributes = {};
    this.listeners = {}; this.hidden = false; this.disabled = false; this.textContent = '';
    this.style = { setProperty() {} };
  }
  set className(value) { this._className = value; }
  get className() { return this._className || ''; }
  setAttribute(name, value) { this.attributes[name] = String(value); if (name === 'class') this.className = String(value); }
  appendChild(node) { if (node.parent) node.parent.removeChild(node); this.children.push(node); node.parent = this; return node; }
  insertBefore(node, reference) { if (node.parent) node.parent.removeChild(node); const index = reference ? this.children.indexOf(reference) : -1; this.children.splice(index < 0 ? this.children.length : index, 0, node); node.parent = this; return node; }
  removeChild(node) { const index = this.children.indexOf(node); if (index >= 0) this.children.splice(index, 1); node.parent = null; return node; }
  append(...nodes) { nodes.forEach(node => this.appendChild(node)); }
  replaceChildren(...nodes) { this.children = []; nodes.forEach(node => this.appendChild(node)); }
  addEventListener(name, fn) { (this.listeners[name] ||= []).push(fn); }
  matches(selector) {
    if (selector[0] === '.') return this.className.split(/\s+/).includes(selector.slice(1));
    const data = selector.match(/^\[data-([a-z-]+)\]$/);
    if (data) {
      const key = data[1].replace(/-([a-z])/g, (_, c) => c.toUpperCase());
      return Object.prototype.hasOwnProperty.call(this.dataset, key);
    }
    if (selector[0] === '#') return this.id === selector.slice(1);
    return false;
  }
  querySelector(selector) {
    for (const child of this.children) {
      if (child.matches(selector)) return child;
      const nested = child.querySelector(selector);
      if (nested) return nested;
    }
    return null;
  }
  closest(selector) {
    let node = this;
    while (node) { if (node.matches(selector)) return node; node = node.parent; }
    return null;
  }
  contains(node) { while (node) { if (node === this) return true; node = node.parent; } return false; }
  click() {
    const event = { target: this, preventDefault() { this.defaultPrevented = true; } };
    let node = this;
    while (node) { for (const fn of node.listeners.click || []) fn(event); node = node.parent; }
  }
  focus() { this.focused = true; }
}

function loadWorkshop({ api, pending = new Set(), sessions = [], failSwitch = false, withScene = false, withFlowGraph = false, lastOkAt = 0 } = {}) {
  const root = new Element('main'); root.dataset.workshopRoot = '';
  const calls = { api: [], switched: [], views: [] };
  const scenes = [];
  const graphs = { builds: [], updates: [] };
  const window = {
    gregalSession: 'default', gregalPendingInteractions: pending,
    gregal: {
      api: async (...args) => { calls.api.push(args); if (api) return api(...args); if (String(args[0]).includes('/cancel')) return { ok: true, async json() { return { cancelled: true }; } }; return { ok: true, async json() { return { sessions }; } }; },
      setView(name) { calls.views.push(name); },
    },
    gregalPanels: { sessions: { _error: '', _lastOkAt: lastOkAt, async switchTo(id) { calls.switched.push(id); if (failSwitch) throw new Error('workspace changed'); } } },
  };
  const document = {
    querySelector(selector) { return root.matches(selector) ? root : null; },
    createElement(tag) { return new Element(tag); },
    createElementNS(namespace, tag) { const element = new Element(tag); element.namespaceURI = namespace; return element; },
    listeners: {},
    addEventListener(name, fn) { (this.listeners[name] ||= []).push(fn); },
  };
  let source = fs.readFileSync(path.join(__dirname, 'workshop.js'), 'utf8');
  const sandbox = { window, document, AbortController, console, T: key => key };
  if (withScene) {
    // The canvas scene is a browser-only collaborator: stand in with a
    // recorder so the wiring (hero session, selection, show/hide) is tested.
    source = source.replace(`import { createWorkshopScene } from './workshop-scene.js';`, 'const createWorkshopScene = globalThis.__sceneStub;');
    sandbox.__sceneStub = (canvas, onSelect) => {
      const scene = { canvas, onSelect, updates: [], updateOpts: [], selected: [], shown: 0, hidden: 0,
        update(session, opts) { this.updates.push(session ? session.id : null); this.updateOpts.push(opts); },
        select(id) { this.selected.push(id); },
        show() { this.shown++; },
        hide() { this.hidden++; } };
      scenes.push(scene);
      return scene;
    };
  }
  if (withFlowGraph) {
    // Same pattern as the scene: the shared graph module is browser-only
    // here, so stand in with clickable groups that record builds/updates.
    source = source.replace(`import { buildFlowGraph, updateFlowGraph } from './team-flow-graph.js';`,
      'const buildFlowGraph = globalThis.__flowBuild; const updateFlowGraph = globalThis.__flowUpdate;');
    sandbox.__flowBuild = (nodes, edges, onSelect) => {
      const svg = new Element('svg');
      for (const n of nodes) {
        const g = new Element('g'); g.dataset.flowNode = n.id;
        g.addEventListener('click', () => onSelect(n.id));
        svg.appendChild(g);
      }
      graphs.builds.push({ nodes, edges, svg });
      return svg;
    };
    sandbox.__flowUpdate = (svg, nodes, view) => { graphs.updates.push({ svg, nodes, view }); };
  }
  source = source.replace(/^import .*;\s*$/gm, '').replace(/^export (?=const workshop\b)/gm, '');
  source += '\n;globalThis.__workshop = workshop;';
  vm.runInNewContext(source, sandbox, { filename: 'workshop.js' });
  return { workshop: sandbox.__workshop, root, calls, window, scenes, graphs, document };
}

test('init stays quiet and the live room uses safe text with real coordinator and child seats', async () => {
  const pending = new Set(['waiting']);
  const { workshop, root, calls } = loadWorkshop({ pending });
  workshop.init();
  assert.equal(calls.api.length, 0, 'init must not poll or load while hidden');
  await workshop.show();
  workshop.update([
    { id: 'waiting', title: '<img src=x onerror=alert(1)>', busy: true, activity: { state: 'tools', model: 'm1', step: 4, limit: 20, task: 'Coordinator task', agents: [{ id: 'child-1', task: '<b>unsafe task</b>', status: 'working', model: 'm2', step: 3, max_steps: 12, tool: 'shell' }] } },
    { id: 'busy', project: 'Projecte', busy: true, activity: { state: 'thinking' } },
    { id: 'idle' },
    { id: 'idle' },
    { title: 'invalid' },
  ]);
  const stage = root.querySelector('[data-workshop-stage]');
  const bays = stage.children.filter(bay => bay.dataset.workshopBay);
  assert.equal(bays.length, 3);
  const stations = bays.map(bay => bay.querySelector('[data-workshop-session]'));
  assert.deepEqual(stations.map(station => station.dataset.state), ['waiting', 'thinking', 'idle']);
  assert.equal(stations[0].tagName, 'BUTTON');
  assert.equal(stations[0].children.find(child => child.className === 'workshop-name').textContent, '<img src=x onerror=alert(1)>');
  assert.equal(stations[0].children.find(child => child.className === 'workshop-details').textContent, 'Coordinator task');
  const figure = stations[0].children.find(child => child.className === 'coordinator-avatar');
  const person = figure.children.find(child => child.className === 'workshop-person');
  assert.equal(person.namespaceURI, 'http://www.w3.org/2000/svg');
  assert.equal(person.attributes.viewBox, '0 0 80 96');
  assert.equal(root.querySelector('[data-workshop-find]').disabled, false);
  const queueItem = root.querySelector('.workshop-queue-list').children[0];
  assert.equal(queueItem.children.find(child => child.className === 'workshop-queue-label').textContent, '<img src=x onerror=alert(1)>');
  assert.equal(bays[0].querySelector('[data-workshop-agent]').children[2].children[0].textContent, '<b>unsafe task</b>');
  assert.equal(bays[0].querySelector('[data-workshop-agent]').children[2].children[2].textContent, 'm2 · shell · workshop.step 3 / 12 workshop.budget');
  const before = stations[0];
  workshop.update([{ id: 'waiting', title: '<img src=x onerror=alert(1)>', busy: true, activity: { state: 'tools', model: 'm1', step: 5, limit: 20, task: 'Coordinator task', agents: [{ id: 'child-1', task: '<b>unsafe task</b>', status: 'working', model: 'm2', step: 4, max_steps: 12, tool: 'shell' }] } }, { id: 'busy', project: 'Projecte', busy: true, activity: { state: 'thinking' } }, { id: 'idle' }]);
  assert.equal(root.querySelector('[data-workshop-stage]').querySelector('[data-workshop-session]'), before, 'poll keeps coordinator button stable');
  assert.equal(bays[0].querySelector('[data-workshop-agent]'), stage.children[1].querySelector('[data-workshop-agent]'), 'poll keeps child button stable');
});

test('show loads once and attention button waits for switchTo before opening the agent', async () => {
  const pending = new Set(['beta']);
  const { workshop, root, calls } = loadWorkshop({ pending, sessions: [{ id: 'alpha' }, { id: 'beta', busy: true, title: 'Beta' }] });
  workshop.init();
  await workshop.show();
  assert.equal(calls.api.length, 1);
  assert.equal(calls.api[0][0], '/api/sessions/live');
  const attention = root.querySelector('[data-workshop-find]');
  attention.click();
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(calls.switched, ['beta']);
  assert.deepEqual(calls.views, ['agent']);
});


test('failed session switch stays in workshop and reports an inline error', async () => {
  const { workshop, root, calls } = loadWorkshop({ sessions: [{ id: 'broken' }], failSwitch: true });
  workshop.init();
  await workshop.show();
  root.querySelector('[data-workshop-stage]').querySelector('[data-workshop-session]').click();
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(calls.views, []);
  const error = root.querySelector('[data-workshop-error]');
  assert.equal(error.textContent, 'workspace changed');
  assert.equal(error.hidden, false);
});

test('child selection opens a persistent in-place detail view and only the explicit action opens its parent', async () => {
  const sessions = [{ id: 'parent', title: 'Coordinator', activity: { state: 'tools', task: 'Delegating', agents: [
    { id: 'child', task: 'Inspect files', status: 'working', model: 'model-x', step: 2, max_steps: 10, tool: 'read_file', message: 'Reading source' },
  ] } }];
  const { workshop, root, calls } = loadWorkshop({ sessions });
  workshop.init(); await workshop.show();
  const child = root.querySelector('[data-workshop-agent]'); child.click();
  assert.deepEqual(calls.switched, [], 'opening details must not switch sessions');
  const detail = root.querySelector('.workshop-detail');
  assert.equal(detail.hidden, false);
  const open = detail.querySelector('.detail-open-parent');
  assert.equal(open.dataset.workshopSession, 'parent');
  workshop.update([{ ...sessions[0], activity: { ...sessions[0].activity, agents: [{ ...sessions[0].activity.agents[0], step: 3 }] } }]);
  assert.equal(detail.querySelector('.detail-open-parent'), open, 'poll keeps detail controls stable');
  assert.equal(detail.querySelector('.workshop-detail-close').focused, true, 'selection moves keyboard focus to the detail close button');
  detail.querySelector('.workshop-detail-close').click();
  assert.equal(detail.hidden, true);
  assert.equal(child.focused, true, 'closing details returns focus to the selected child');
  child.click();
  open.click();
  await new Promise(resolve => setImmediate(resolve));
  assert.deepEqual(calls.switched, ['parent']);
  assert.deepEqual(calls.views, ['agent']);
});


test('new run removes departed child nodes and closes stale child details', async () => {  const first = { id: 'parent', title: 'Coordinator', activity: { state: 'tools', agents: [{ id: 'old-child', task: 'Old run', status: 'working' }] } };
  const { workshop, root } = loadWorkshop({ sessions: [first] });
  workshop.init(); await workshop.show();
  const oldChild = root.querySelector('[data-workshop-agent]'); oldChild.click();
  const detail = root.querySelector('.workshop-detail');
  assert.equal(detail.hidden, false);

  workshop.update([{ id: 'parent', title: 'Coordinator', activity: { state: 'thinking', agents: [] } }]);
  assert.equal(root.querySelector('[data-workshop-agent]'), null, 'removed child is detached from its real container');
  assert.equal(oldChild.parent, null);
  assert.equal(detail.hidden, true, 'details close when the selected agent disappears in the next run');
});


test('bays show honest usage and a busy bay can be stopped in place', async () => {
  const sessions = [
    { id: 'metered', title: 'Metered', busy: true, activity: { state: 'tools', model: 'm1', step: 3, limit: 10,
      up_tokens: 1500, down_tokens: 250, calls: 4, tokens_source: 'api', cost_usd: 0.0042, agents: [
        { id: 'c1', task: 'Read', status: 'working', model: 'm2', tool: 'read', step: 2, max_steps: 12, up_tokens: 1500, down_tokens: 250, calls: 4, usage_known: true },
      ] } },
    { id: 'idle', activity: { state: 'idle' } },
  ];
  const { workshop, root, calls } = loadWorkshop({ sessions });
  workshop.init();
  await workshop.show();
  const bays = root.querySelector('[data-workshop-stage]').children.filter(bay => bay.dataset.workshopBay);
  const usage = bays[0].querySelector('.bay-usage');
  assert.equal(usage.hidden, false);
  assert.equal(usage.textContent, '↑1.5k · ↓250 · $0.0042');
  const facts = bays[0].querySelector('[data-workshop-agent]').children[2].children[2].textContent;
  assert.match(facts, /↑1\.5k · ↓250/);
  const stop = bays[0].querySelector('.bay-stop');
  assert.equal(stop.hidden, false);
  stop.click();
  await new Promise(resolve => setImmediate(resolve));
  const cancel = calls.api[calls.api.length - 1];
  assert.equal(cancel[0], '/api/agent/cancel');
  assert.equal(cancel[1].method, 'POST');
  assert.equal(cancel[1].headers['X-Gregal-Session'], 'metered');
  assert.equal(bays[1].querySelector('.bay-stop').hidden, true, 'idle bays offer no stop');
});






test('attention button cycles through waiting sessions', async () => {
  const sessions = [{ id: 'a', title: 'A' }, { id: 'b', title: 'B' }, { id: 'c', title: 'C' }];
  const { workshop, root, calls } = loadWorkshop({ sessions, pending: new Set(['a', 'b', 'c']) });
  workshop.init();
  await workshop.show();
  const attention = root.querySelector('[data-workshop-find]');
  for (const want of ['a', 'b', 'c', 'a']) {
    attention.click();
    await new Promise(resolve => setImmediate(resolve));
  }
  assert.deepEqual(calls.switched, ['a', 'b', 'c', 'a']);
});







