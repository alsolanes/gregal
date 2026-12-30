const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

function fixture() {
  const calls=[], results=[], buttons=[{disabled:false},{disabled:true}];
  const box={
    isConnected:true, setAttribute(){}, removeAttribute(){},
    querySelector(selector){return selector==='.decision-notice'?this.notice:this;},
    querySelectorAll(){return buttons;}, appendChild(e){this.notice=e;},
  };
  const ctx={
    api:(url,options)=>new Promise((resolve,reject)=>{
      calls.push({url, session:options.headers['X-Gregal-Session'], payload:JSON.parse(options.body), signal:options.signal,
        respond:(status=200)=>resolve({ok:status===200,status,json:async()=>({ok:true})}), fail:()=>reject(Error('lost'))});
    }),
    currentSession:() => ctx.session, session:'one', gregalT:key=>key,
    AbortController, setTimeout, clearTimeout,
    document:{createElement:()=>({setAttribute(){},scrollIntoView(){},remove(){box.notice=null;}})},
  };
  const src=fs.readFileSync(path.join(__dirname,'app/main.js'),'utf8');
  const code=src.slice(src.indexOf('const pendingApprovals ='),src.indexOf('function askApprove('));
  vm.runInNewContext(code+'\nglobalThis.pending=pendingApprovals;globalThis.active=decisions;',ctx);
  const bind=(type='approve')=>ctx.bindDecision(type,{key:'unique',call_id:'abc'},box,(state,data,reply)=>results.push({state,data,reply}));
  return {ctx,bind,buttons,calls,results,box};
}

test('a failed delivery stays actionable, and only an explicit retry resends it',async()=>{
  const {ctx,bind,buttons,calls,results,box}=fixture();
  const decision=bind();
  const first=decision.send({approve:true,remember:false});
  assert.equal(buttons[0].disabled,true);
  await decision.send({approve:false});
  calls[0].fail();await first;
  assert.equal(calls.length,1);assert.equal(results.length,0);
  assert.equal(box.notice.textContent,'approve.unconfirmed');
  assert.equal(buttons[0].disabled,false);assert.equal(buttons[1].disabled,true);
  ctx.session='two';
  await decision.send({approve:true});
  assert.equal(calls.length,1);
  ctx.session='one';
  const retry=decision.send({approve:false});
  assert.equal(calls[1].session,'one');assert.deepEqual(calls[1].payload,{key:'unique',approve:false});
  calls[1].respond();await retry;
  assert.equal(results.length,1);assert.equal(results[0].data.approve,false);
  assert.equal(ctx.pending.size,0);assert.equal(ctx.active.size,0);
});

test('a matching durable answer wins over a lost HTTP response, only once',async()=>{
  const {ctx,bind,calls,results,box}=fixture();
  const send=bind().send({approve:true,remember:false});
  const reply={key:'unique',approved:true};
  ctx.settleDecision('two','approve_resolved',reply);
  ctx.settleDecision('one','question_resolved',reply);
  ctx.settleDecision('one','approve_resolved',{key:'another',approved:true});
  assert.equal(results.length,0);
  ctx.settleDecision('one','approve_resolved',reply);
  calls[0].fail();await send;
  assert.equal(box.notice,undefined);assert.equal(results.length,1);
  assert.equal(results[0].reply.approved,true);
  assert.equal(ctx.pending.size,0);assert.equal(ctx.active.size,0);
});

test('closing a tab interaction, expiry and cancellation never invent a reply',async()=>{
  const {ctx,bind,calls,results}=fixture();
  const decision=bind('question');
  ctx.settleDecision('one','question_timeout',{call_id:'abc'});
  await decision.send({answer:'late'});
  bind();ctx.pending.keys().next().value();
  assert.equal(calls.length,0);
  assert.deepEqual(results.map(r=>r.state),['expired','stopped']);
  assert.equal(ctx.pending.size,0);assert.equal(ctx.active.size,0);
});

test('a stale response is never presented as permission granted',async()=>{
  const {bind,calls,results}=fixture();
  const send=bind().send({approve:true,remember:true});
  calls[0].respond(404);await send;
  assert.equal(results[0].state,'expired');
});
