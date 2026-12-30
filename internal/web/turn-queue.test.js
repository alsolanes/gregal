const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const source = fs.readFileSync(path.join(__dirname, 'app/main.js'), 'utf8');
const section = (start, end) => source.slice(source.indexOf(start), source.indexOf(end, source.indexOf(start)));
function fixture() {
  const dispatched = [], timers = new Map(), changed = [];
  const f = {
    window: { gregalSession:'a', gregalPersistentChat:{active: () => true}, gregalRunControls:new Map() },
    state:{mode:'code',cwd:'foo'}, sending:true, currentView:'agent', agentMode:true, goalMode:false,
    input:{value:'My draft', style:{}, dispatchEvent(){}, focus(){}}, Event:class {},
    pendingImgs:['a.jpg'], cua:[], currentSession:() => f.window.gregalSession,
    stoppingSessions:new Set(), runVisualTokens:new Map(), streamControllers:new Map(),
    pendingApprovals:new Map(), activeTurnSummaryCancel:new Map(), turnGroup:null,
    setTimeout(fn){ timers.set(fn, fn); return fn; }, clearTimeout(id){ timers.delete(id); },
    flush(){ for (const fn of timers.values()) fn(); timers.clear(); },
    setSending(active){ changed.push(active); }, stopRunVisuals(){}, persistentInput:()=>false,
    sys(){ throw Error('unexpected change to visible transcript'); }, gregalT:k=>k, escapeHTML:t=>t,
    steerRow:()=>({remove(){}}), pintaTurnBar(){}, activityItem(){}, marcaSortida(){}, renderImgs(){},
    doAgent:item=>dispatched.push(['agent',item]), doChat:item=>dispatched.push(['chat',item]),
    doPlan:(cont,item)=>dispatched.push(['plan',item]), dispatched, changed,
  };
  vm.runInNewContext([
    section('function chatVisible(', '// Keep the actual nodes:'),
    section('async function steerNow(', 'function steerRow('),
    section('function queueItem(', 'function setSending('),
    section('async function stopTurn(', '// Punt del peu'),
  ].join('\n'), f);
  return f;
}

test('draining a queue leaves the new draft, attachments and persistent choice intact', () => {
  const f = fixture();
  f.sendDuringTurn('task', false, false);
  assert.equal(f.input.value,'');
  f.input.value='later draft'; f.pendingImgs.push('b.jpg');
  f.window.gregalPersistentChat.active = () => false;
  f.sending = false; f.scheduleQueue(f.cua); f.flush();
  assert.equal(f.dispatched.length,1);
  const [route, req] = f.dispatched[0];
  assert.equal(route,'agent'); assert.equal(req.text,'task');
  assert.equal(req.persistent,true); assert.deepEqual(req.images,['a.jpg']);
  assert.equal(f.input.value,'later draft'); assert.equal(f.pendingImgs[0],'b.jpg');
});

test('delayed dispatch never crosses a session, project or mode, or overrides a pause', () => {
  const f = fixture();
  f.encua('first'); f.encua('second');
  f.sending = false;
  const a = f.cua;
  f.scheduleQueue(a); f.window.gregalSession='b'; f.cua=[]; f.flush();
  f.cua=a; f.buidaCua(a); f.window.gregalSession='a';
  f.state.cwd='bar'; f.buidaCua(a); f.state.cwd='foo';
  f.state.mode='autonomous'; f.buidaCua(a); f.state.mode='code';
  a.paused=true; f.buidaCua(a); a.paused=false;
  f.window.gregalPanels={sessions:{isLoading:()=>true}}; f.buidaCua(a);
  assert.equal(f.dispatched.length,0); assert.equal(a.length,2);
  f.window.gregalPanels=null;
  f.scheduleQueue(a); f.scheduleQueue(a); f.flush();
  assert.equal(f.dispatched[0][1].text,'first'); assert.equal(a.length,1);
  assert.equal(f.input.value,'My draft');
});

test('409 on steer goes back to the original queue, including after switching tabs', async () => {
  const f = fixture(), a = f.cua;
  f.api=async()=>({status:409});
  const response = f.steerNow('message',false);
  f.window.gregalSession='b'; f.cua=[];
  await response;
  assert.equal(f.cua.length,0);
  assert.equal(a[0].session,'a'); assert.equal(a[0].text,'message');
});

test('a late stop resolves only its own approvals, keeps other turns, and ignores a late steer', async () => {
  const f = fixture(), a = f.cua, resolved = [];
  let respond;
  f.api=()=>new Promise(r=>{respond=r;});
  const steer = f.steerNow('slow',false);
  f.encua('pending');
  f.pendingApprovals.set(()=>resolved.push('a'),'a');
  f.pendingApprovals.set(()=>resolved.push('b'),'b');
  f.window.gregalRunControls.set('a',{cancel:async()=>true,abort(){}});
  const stop = f.stopTurn();
  f.window.gregalSession='b'; f.cua=['untouched'];
  await stop;
  respond({status:409}); await steer;
  assert.deepEqual(resolved,['a']); assert.equal(a.length,1);
  assert.equal(a[0].text,'pending'); assert.equal(a.paused,true);
  assert.deepEqual(f.cua,['untouched']); assert.deepEqual(f.changed,[]);
});

test('queue controls keep focus between ticks and refuse to replace a draft', () => {
  const f = fixture(), list = { children:[{}], updates:0, set innerHTML(v){this.updates++;} };
  f.encua('later');
  f.paintQueue(list); f.paintQueue(list); assert.equal(list.updates,1);
  const button = {dataset:{action:'recover'}, closest:s=>s==='.q-item'?list.children[0]:button};
  let message; f.sys = s=>{message=s;};
  list.onclick({target:button});
  assert.equal(f.input.value,'My draft'); assert.equal(f.cua.length,1);
  assert.equal(message,'ui.cua.draft');
  f.input.value=''; f.pendingImgs=[]; list.onclick({target:button});
  assert.equal(f.input.value,'later'); assert.equal(f.cua.length,0);
});

for (const mode of ['chat','plan']) test('queued '+mode+' keeps the matching backend', () => {
  const f = fixture(); f.state.mode=mode; f.agentMode=false;
  f.encua('hello'); f.sending=false; f.buidaCua(f.cua);
  assert.equal(f.dispatched[0][0],mode); assert.equal(f.dispatched[0][1].text,'hello');
});

test('do not queue or steer text alone while attachments are pending or unreadable',()=>{
  const f=fixture();
  const slot = {name:'large.heic'};
  f.pendingImgs=[slot];
  f.sendDuringTurn('My draft',false,false);
  slot.failed=true;
  f.sendDuringTurn('My draft',true,false);
  assert.equal(f.input.value,'My draft');
  assert.equal(f.cua.length,0);
  assert.equal(f.dispatched.length,0);
  f.pendingImgs[0]='data:image/jpeg;base64,abc';
  f.sendDuringTurn('My draft',false,false);
  assert.equal(f.cua.length,1);
  assert.equal(f.cua[0].images[0],'data:image/jpeg;base64,abc');
});

test('closing or reloading checks the active draft and unsent work on inactive tabs',()=>{
  const f=fixture();
  f.sessionViews=new Map();
  vm.runInNewContext(section('function hasUnsentExtras()', '// Queued requests'),f);
  assert.equal(f.hasUnsentExtras(),true);
  f.pendingImgs=[];
  f.sessionViews.set('a',{images:['stale.png']});
  assert.equal(f.hasUnsentExtras(),false,'the current draft replaces its cached version');
  f.sessionViews.set('b',{queue:[{text:'later'}]});
  assert.equal(f.hasUnsentExtras(),true);
  f.sessionViews.clear();
  assert.equal(f.hasUnsentExtras(),false);
});

test('when completion wins a stop race the original reader and receipt remain live',async()=>{
  const f=fixture(), calls=[];
  f.encua('later');
  f.turnGroup={isConnected:true,dataset:{}};
  f.runVisualTokens.set('a',{});
  f.window.gregalRunControls.set('a',{cancel:async()=>false,abort(){calls.push('abort')}});
  f.activeTurnSummaryCancel.set('a',()=>calls.push('cancel'));
  f.pendingApprovals.set(()=>calls.push('approval'),'a');
  const stop=f.stopTurn();
  assert.equal(f.cua.paused,true);
  await stop;
  assert.equal(f.turnGroup.dataset.stopped,undefined);
  assert.deepEqual(calls,[]);
  assert.deepEqual(f.changed,[]);
  assert.equal(f.stoppingSessions.size,0);
});

test('unconfirmed stop unlocks the button but does not discard queued work',async()=>{
  const f=fixture(), messages=[];
  f.sys=msg=>messages.push(msg);
  f.encua('later');
  f.api=async()=>({ok:true,json:async()=>({ok:true})});
  await f.stopTurn();
  assert.deepEqual(messages,['ui.noAturat']);
  assert.equal(f.cua.length,1);
  assert.equal(f.cua.paused,true);
  assert.equal(f.stoppingSessions.size,0);
  assert.deepEqual(f.changed,[]);
});
