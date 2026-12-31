const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'app/visual-progress.js'), 'utf8');
const jpeg = n => 'data:image/jpeg;base64,' + Buffer.from('preview-' + n).toString('base64');

// The gallery reads from the private event stream. No image fetches,
// browser globals, DOM library or live model are needed for these checks.
function gallery() {
  const window = {}, document = {};
  let notify, disconnected = false;
  class Observer {
    constructor(fn) { notify = fn; }
    observe() {}
    disconnect() { disconnected = true; }
  }
  class Node {
    constructor(tag) {
      this.tag = tag;
      this.children = [];
      this.isConnected = true;
      this.style = {};
      this.events = {};
      this.attrs = {};
      this.naturalWidth = this.clientWidth = 100;
      this.naturalHeight = this.clientHeight = 200;
    }
    get firstElementChild() { return this.children[0]; }
    get offsetWidth() { return parseFloat(this.style.width) || this.clientWidth; }
    get offsetHeight() { return parseFloat(this.style.height) || this.clientHeight; }
    getBoundingClientRect() { return {width:100, height:200, left:10, top:15}; }
    setAttribute(k,v) { this.attrs[k] = String(v); }
    getAttribute(k) { return this.attrs[k]; }
    addEventListener(k,f) { this.events[k] = f; }
    querySelectorAll(sel) {
      return this.children.filter(n => n instanceof Node).flatMap(n =>
        ('.' + n.className === sel ? [n] : []).concat(n.querySelectorAll(sel))
      );
    }
    append(...nodes) {
      for (const n of nodes) {
        this.children.push(n);
        if (n instanceof Node) n.parentNode = n.parentElement = this;
      }
    }
    prepend(...nodes) { const prev = this.children; this.children = []; this.append(...nodes,...prev); }
    replaceChildren(...nodes) { this.children = []; this.append(...nodes); }
    after(node) { this.parentNode.append(node); }
    contains(node) { return this === node; }
    focus() { document.activeElement = this; }
    scrollIntoView() { this.scrolled = true; }
    showModal() { this.open = true; }
    close() { this.open = false; this.events.close(); }
    remove() { this.isConnected = false; }
    scrollTo(x,y) { this.scrollLeft = x; this.scrollTop = y; }
  }
  document.createElement = tag => new Node(tag);
  document.body = new Node('body');
  const group = new Node('article');
  document.body.append(group);
  vm.runInNewContext(source,{window,document,MutationObserver:Observer,gregalT:k=>k});
  const row = () => document.body.children[1];
  function add(visual_kind,visual,visual_second,extra = {}) {
    window.gregalVisual(group,{visual_kind,visual,visual_second,...extra});
    if (row()) notify?.([{target: row()}]);
  }
  return {add,group,row,document,notify:(changes=[])=>notify(changes),disconnected:()=>disconnected};
}

test('the gallery accepts only bounded local thumbnails and deduplicates replayed events', () => {
  const {add,row,group} = gallery();
  add('screen',jpeg(1));
  add('unknown',jpeg(1));
  add('page','https://example.test/preview.png');
  add('android','data:image/png;base64,AAAA');
  add('art',jpeg(1) + 'A'.repeat(131072));
  assert.equal(row(),undefined);
  group.isConnected = false;
  add('art',jpeg(1));
  assert.equal(row(),undefined);
  group.isConnected = true;
  add('art',jpeg(1),jpeg(2));
  assert.equal(row().children.length,1);
  add('android',jpeg(2),jpeg(3));
  add('android',jpeg(2),jpeg(3));
  assert.equal(row().children.length,3);
  for (let i=4; i<20; i++) add('browser',jpeg(i));
  assert.equal(row().children.length,18);
  assert.equal(row().children[17].firstElementChild.src,jpeg(18));
});

test('compare keeps the same viewport, zoom point and keyboard pane through live updates', () => {
  const {add,row,document,notify,disconnected} = gallery();
  add('art',jpeg(0));
  add('page',jpeg(1),jpeg(2));
  add('browser',jpeg(3));
  const buttons = row().children;
  buttons[2].firstElementChild.naturalWidth = 400;
  for (const b of buttons) b.firstElementChild.onload();
  buttons[3].onclick();
  const dialog = document.body.children.at(-1), controls = dialog.children[0];
  const panes = () => dialog.querySelectorAll('.visual-detail');
  controls.children[3].onclick();
  assert.deepEqual(panes().map(b=>b.firstElementChild.src),[jpeg(1),jpeg(3)]);
  const focus = panes()[1];
  focus.focus();
  focus.onclick({detail:1,clientX:70,clientY:100});
  assert.deepEqual(panes().map(b=>b.getAttribute('aria-pressed')),['true','true']);
  for (const b of panes()) {
    assert.equal(b.parentElement.scrollLeft,100);
    assert.equal(b.parentElement.scrollTop,112.5);
  }
  add('browser',jpeg(4));
  assert.equal(controls.children[1].textContent,'4 / 5');
  assert.equal(panes()[1],focus);
  assert.equal(document.activeElement,focus);
  dialog.events.keydown({key:'ArrowRight',preventDefault(){}});
  assert.equal(document.activeElement,panes()[1]);
  assert.deepEqual(panes().map(b=>b.firstElementChild.src),[jpeg(1),jpeg(4)]);
  assert.equal(panes()[1].getAttribute('aria-pressed'),'false');
  row().isConnected = false;
  notify();
  assert.equal(dialog.open,false);
  assert.equal(disconnected(),true);
});

test('live view is opt-in, follows paired updates and stops on zoom, navigation and completion', () => {
  const {group,add,row,document,notify} = gallery();
  let active = true;
  group.classList = {contains:k=>active && k==='running'};
  add('art',jpeg(1));
  row().children[0].onclick();
  const dialog = document.body.children.at(-1), controls = dialog.children[0];
  const live = dialog.querySelectorAll('.visual-follow')[0];
  const current = () => dialog.querySelectorAll('.visual-detail').at(-1);
  assert.equal(live.getAttribute('aria-pressed'),'false');
  add('page',jpeg(2),jpeg(3));
  assert.equal(current().firstElementChild.src,jpeg(1));
  live.focus();
  live.onclick();
  assert.equal(current().firstElementChild.src,jpeg(3));
  add('android',jpeg(4),jpeg(5));
  assert.equal(current().firstElementChild.src,jpeg(5));
  assert.equal(document.activeElement,live);
  current().onclick({detail:0});
  assert.equal(live.getAttribute('aria-pressed'),'false');
  add('android',jpeg(6));
  assert.equal(current().firstElementChild.src,jpeg(5));
  live.onclick();
  assert.equal(current().firstElementChild.src,jpeg(6));
  dialog.events.keydown({key:'ArrowLeft',preventDefault(){}});
  assert.equal(live.getAttribute('aria-pressed'),'false');
  live.onclick();
  controls.children[3].onclick();
  assert.equal(live.getAttribute('aria-pressed'),'false');
  assert.equal(dialog.querySelectorAll('.visual-detail').length,2);
  live.onclick();
  add('browser',jpeg(7));
  const img = current().firstElementChild;
  img.naturalWidth=400;img.onload();
  assert.equal(img.alt,'visual.wide');
  assert.equal(dialog.querySelectorAll('.visual-detail')[0].firstElementChild.src,jpeg(5));
  assert.equal(img.src,jpeg(7));
  active = false;
  notify([{target:group}]);
  assert.equal(live.hidden,true);
  assert.equal(document.activeElement,controls.children.at(-1));
});

test('a pending decision can be revealed without sending or answering it from the gallery', () => {
  const {add,row,document,notify} = gallery();
  add('android',jpeg(1));
  let waiting=false, shown=0;
  const details={open:false};
  const card={scrollIntoView(){shown++},closest:()=>details};
  document.body.querySelector=()=>waiting?{closest:()=>card}:null;
  row().children[0].onclick();
  const dialog=document.body.children.at(-1);
  const attention=dialog.querySelectorAll('.visual-pending')[0];
  assert.ok(attention.hidden);
  waiting=true;
  notify([{target:document.body}]);
  assert.equal(attention.hidden,false);
  assert.equal(dialog.open,true);
  waiting=false;
  notify([{target:card}]);
  assert.ok(attention.hidden);
  attention.onclick();
  assert.equal(shown,0);
  waiting=true;
  notify([{target:document.body}]);
  attention.onclick();
  assert.equal(details.open,true);
  assert.equal(shown,1);
  assert.equal(dialog.open,false);
});

test('generated PNG names are optional display text, scoped to artwork', () => {
  const {add,row,document} = gallery();
  add('art',jpeg(1),'',{name:'local_art',visual_asset:'Habitació 2.PNG'});
  const tile=row().firstElementChild;
  tile.firstElementChild.onload();
  assert.equal(tile.title,'Habitació 2.PNG · visual.art');
  assert.match(tile.getAttribute('aria-label'), /Habitació 2\.PNG/);
  assert.equal(tile.children[1].children[1].textContent,'Habitació 2.PNG');
  for(const name of ['../asset.png','/root/private.png','C:\\file.png','test.jpg','x'.repeat(77)+'.png','a\nb.png','<i>art.png','a\u202eb.png','https://x/a.png']) {
    add('art',jpeg(row().children.length+1),'',{name:'local_art',visual_asset:name});
    assert.equal(row().children.at(-1).title,undefined);
  }
  add('page',jpeg(20),'',{name:'screenshot',visual_asset:'x.png'});
  add('art',jpeg(21),'',{name:'doc',visual_asset:'x.png'});
  assert.equal(row().children.at(-2).title,undefined);
  assert.equal(row().children.at(-1).title,undefined);
  tile.onclick();
  const view=document.body.children.at(-1).querySelectorAll('.visual-detail')[0];
  assert.match(view.getAttribute('aria-label'),/Habitació 2\.PNG · visual\.art/);
});

test('the overview pins a chosen reference and survives updates, keyboard navigation and a late last frame', () => {
  const {group,add,row,document,notify} = gallery();
  group.classList = {contains:k=>k==='running'};
  for(let i=1;i<=5;i++) add('art',jpeg(i));
  row().children[2].onclick();
  const dlg=document.body.children.at(-1), controls=dlg.firstElementChild;
  const [prev,pos,next,compare,live]=controls.children;
  const grid=dlg.querySelectorAll('.visual-overview')[0];
  const picks=()=>grid.querySelectorAll('.visual-pick');
  const pins=()=>grid.querySelectorAll('.visual-pin');
  const images=()=>dlg.querySelectorAll('.visual-detail').map(el=>el.firstElementChild.src);
  live.onclick();
  pos.onclick();
  assert.equal(pos.getAttribute('aria-expanded'),'true');
  assert.equal(live.getAttribute('aria-pressed'),'false');
  assert.ok(prev.disabled && next.disabled && compare.disabled);
  assert.equal(picks().length,5);
  assert.equal(document.activeElement,picks()[4]);
  dlg.events.keydown({key:'ArrowLeft',preventDefault(){}});
  const focus=picks()[3];
  assert.equal(document.activeElement,focus);
  pins()[3].focus();
  pins()[3].onclick();
  const fixed=document.activeElement;
  assert.equal(fixed.getAttribute('aria-pressed'),'true');
  for(let i=6;i<21;i++) add('android',jpeg(i));
  notify([{target:group}]);
  assert.equal(picks().length,18);
  assert.equal(picks()[3],focus);
  assert.equal(document.activeElement,fixed);
  assert.equal(pos.textContent,'5 / 18');
  assert.equal(picks()[4].getAttribute('aria-current'),'true');
  picks()[15].onclick();
  assert.equal(grid.hidden,true);
  assert.equal(document.activeElement,pos);
  assert.deepEqual(images(),[jpeg(4),jpeg(16)]);
  pos.onclick();
  pins()[15].onclick();
  assert.equal(pins()[3].getAttribute('aria-pressed'),'false');
  assert.equal(pins()[15].getAttribute('aria-pressed'),'true');
  assert.equal(picks()[16].getAttribute('aria-current'),'true');
  pins()[15].onclick();
  let escaped=0;
  dlg.events.cancel({preventDefault(){escaped++}});
  assert.equal(escaped,1);
  assert.equal(dlg.open,true);
  assert.equal(grid.hidden,true);
  assert.deepEqual(images(),[jpeg(17)]);
  dlg.events.cancel({preventDefault(){escaped++}});
  assert.equal(escaped,1);
  pos.onclick();
  pins()[17].onclick();
  live.onclick();
  assert.deepEqual(images(),[jpeg(18),jpeg(17)]);
  assert.equal(grid.hidden,true);
  assert.equal(live.getAttribute('aria-pressed'),'true');
});

test('returning from the overview preserves zoom and selecting the pin opens that image alone', () => {
  const {add,row,document}=gallery();
  add('art',jpeg(1));
  add('android',jpeg(2),jpeg(3));
  row().children[1].onclick();
  const dlg=document.body.children.at(-1), pos=dlg.firstElementChild.children[1];
  const image=dlg.querySelectorAll('.visual-detail')[0];
  image.onclick({detail:0});
  pos.onclick();
  pos.onclick();
  assert.equal(image,dlg.querySelectorAll('.visual-detail')[0]);
  assert.equal(image.getAttribute('aria-pressed'),'true');
  pos.onclick();
  dlg.querySelectorAll('.visual-pin')[0].onclick();
  dlg.querySelectorAll('.visual-pick')[0].onclick();
  const panes=dlg.querySelectorAll('.visual-detail');
  assert.equal(panes.length,1);
  assert.equal(panes[0].firstElementChild.src,jpeg(1));
});
