const test=require('node:test');
const assert=require('node:assert/strict');

test('persistent is a thread-local toggle, uses server limits and never posts the command',async t=>{
  const calls=[];
  let windDrafts=true;
  global.document={documentElement:{lang:'ca'},hidden:true,addEventListener(){},getElementById(){return null;},
    createElement(){return {isConnected:true,remove(){this.isConnected=false;}};}};
  global.window={gregal:{api:async(url,options)=>{
    const payload=options?.body&&JSON.parse(options.body);calls.push({url,payload});
    return {ok:true,json:async()=>payload?{id:'one'}:{
      windDrafts,models:{draft:{target:'writer',allowed:true},code:{target:'coder',allowed:true}},workspace:'project',maxRounds:10,maxMinutes:45}};
  }}};
  t.after(()=>{delete global.window;delete global.document;});
  await import('./persistent.js');
  const chat=window.gregalPersistentChat;
  const input={value:'',isConnected:true,closest(){return null;},before(node){this.node=node;},dispatchEvent(){}};
  function send(value,key='wind:ada',attachments=false){
    input.value=value;
    return chat.send(input,key,key.startsWith('code:')?'code':'draft',attachments);
  }
  assert.equal(chat.intent('wind:ada','  /Persistent  '),'toggle');
  assert.equal(chat.intent('wind:ada','/persistent i després'),'');
  assert.equal(send('bon dia'),false);
  assert.equal(send('/persistent'),true);
  assert.equal(input.value,'');
  assert.equal(input.node.hidden,false);
  assert.equal(chat.intent('wind:ada','nova petició'),'draft');
  assert.equal(chat.intent('wind:ada','  '),'');
  assert.equal(chat.intent('wind:other','nova petició'),'');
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
  assert.equal('wind' in calls[3].payload,false);
  const tick=()=>new Promise(resolve=>setImmediate(resolve));
  const start=(attachments=false)=>{
    input.value='fes el resum';
    return chat.send(input,'wind:ada','draft',attachments,undefined,'ada');
  };
  send('/persistent');
  start();
  chat.mount(input,'wind:ona');
  assert.equal(input.node.hidden,true);
  chat.mount(input,'wind:ada');
  await tick();
  assert.equal(calls.length,5,'switching away and back invalidates a pending request');
  assert.equal(input.value,'fes el resum');
  assert.equal(input.node.hidden,false);
  start();send('/persistent');send('/persistent');
  input.value='fes el resum';
  await tick();
  assert.equal(calls.length,6,'toggling twice cannot replay a pending request');
  let attachments=false;
  start(()=>attachments);attachments=true;
  await tick();
  assert.equal(calls.length,7);
  assert.match(input.node.textContent,/adjunts/);
  windDrafts=false;
  start();
  await tick();
  assert.equal(calls.length,8);
  assert.match(input.node.textContent,/Actualitza/);
  assert.equal(input.value,'fes el resum');
  windDrafts=true;
  start();start();await tick();
  assert.equal(calls.length,10,'double submit sent one request');
  assert.equal(calls[9].payload.wind,'ada');
  assert.equal(calls[9].payload.spec.task,'fes el resum');
  assert.equal(input.value,'');
});
