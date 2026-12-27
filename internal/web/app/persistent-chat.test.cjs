const test=require('node:test');
const assert=require('node:assert/strict');

test('persistent is a thread-local toggle, uses server limits and never posts the command',async t=>{
  const calls=[];
  global.document={documentElement:{lang:'ca'},hidden:true,addEventListener(){},getElementById(){return null;},
    createElement(){return {isConnected:true,remove(){this.isConnected=false;}};}};
  global.window={gregal:{api:async(url,options)=>{
    const payload=options?.body&&JSON.parse(options.body);calls.push({url,payload});
    return {ok:true,json:async()=>payload?{id:'one'}:{
      models:{draft:{target:'writer',allowed:true},code:{target:'coder',allowed:true}},workspace:'project',maxRounds:10,maxMinutes:45}};
  }}};
  t.after(()=>{delete global.window;delete global.document;});
  await import('./persistent.js');
  const chat=window.gregalPersistentChat;
  const input={value:'',isConnected:true,closest(){return null;},before(node){this.node=node;},dispatchEvent(){}};
  function send(value,key='wind:ada',attachments=false){
    input.value=value;
    return chat.send(input,key,key.startsWith('code:')?'code':'draft',attachments);
  }
  assert.equal(send('bon dia'),false);
  assert.equal(send('/persistent'),true);
  assert.equal(input.value,'');
  assert.equal(input.node.hidden,false);
  assert.equal(send('normal','wind:other'),false);
  assert.equal(send('amb imatge','wind:ada',true),true);
  assert.equal(input.value,'amb imatge');
  assert.equal(calls.length,0);
  assert.equal(send('fes una síntesi'),true);
  await new Promise(resolve=>setImmediate(resolve));
  assert.equal(calls.length,2);
  assert.equal(calls[1].payload.spec.task,'fes una síntesi');
  assert.equal(calls[1].payload.spec.minutes,45);
  assert.equal(calls[1].payload.spec.rounds,10);
  assert.equal(calls[1].payload.workspace,'');
  assert.equal(input.value,'');
  send('/persistent');
  assert.equal(input.node.hidden,true);
  assert.equal(send('normal'),false);
  send('/persistent','code:abc');send('build','code:abc');
  await new Promise(resolve=>setImmediate(resolve));
  assert.equal(calls[3].payload.workspace,'project');
  assert.equal(calls[3].payload.target,'coder');
  assert.equal(calls.length,4);
});
