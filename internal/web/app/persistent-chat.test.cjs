const test=require('node:test');
const assert=require('node:assert/strict');

test('persistent is a thread-local toggle, uses server limits and never posts the command',async t=>{
  const calls=[];
  let windDrafts=true;
  global.document={documentElement:{lang:'ca'},hidden:true,addEventListener(){},getElementById(){return null;},
    createElement(){return {isConnected:true,dataset:{},replaceChildren(){},append(){},setAttribute(){},remove(){this.isConnected=false;}};},
    createTextNode(s){return s;}};
  global.window={gregal:{api:async(url,options)=>{
    const payload=options?.body&&JSON.parse(options.body);calls.push({url,payload});
    return {ok:true,json:async()=>payload?{id:'one'}:{
      windDrafts,draftRecovery:true,models:{draft:{target:'writer',allowed:true},code:{target:'coder',allowed:true}},workspace:'project',maxRounds:10,maxMinutes:45}};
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
  assert.equal(chat.send(Object.assign(input,{value:'/persistent'}),'wind:ada','draft',false,null,'ada'),true);
  assert.equal(chat.active('wind:ada'),true);
  assert.equal(chat.active('wind:other'),false);
  assert.equal(send('amb eines'),false);
  assert.equal(calls.length,0);
  assert.equal(send('/goal'),true);
  assert.equal(chat.active('wind:ada'),false);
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
  assert.equal(calls[1].payload.autoRecover,true);
  assert.equal(input.value,'');
  send('/goal');
  assert.equal(input.node.dataset.mode,'normal');
  assert.match(input.node.title,/Normal/);
  assert.equal(send('normal'),false);
  send('/goal','code:abc');send('build','code:abc');
  await new Promise(resolve=>setImmediate(resolve));
  assert.equal(calls[3].payload.workspace,'project');
  assert.equal(calls[3].payload.target,'coder');
  assert.equal(calls.length,4);
  assert.equal('wind' in calls[3].payload,false);
  assert.equal('autoRecover' in calls[3].payload,false);
  chat.mount(input,'wind:group',false);
  assert.equal(send('/persistent','wind:group'),true);
  assert.equal(chat.active('wind:group'),false);
  assert.match(input.node.title,/privat/);
  chat.inherit('wind:new');
  assert.equal(chat.active('wind:new'),true);
  const tick=()=>new Promise(resolve=>setImmediate(resolve));
  const start=(attachments=false)=>{
    input.value='fes el resum';
    return chat.send(input,'wind:ada','draft',attachments,undefined,'ada');
  };
  send('/goal');
  start();
  chat.mount(input,'wind:ona');
  assert.equal(input.node.dataset.mode,'normal');
  chat.mount(input,'wind:ada');
  await tick();
  assert.equal(calls.length,5,'switching away and back invalidates a pending request');
  assert.equal(input.value,'fes el resum');
  assert.equal(input.node.hidden,false);
  start();send('/goal');send('/goal');
  input.value='fes el resum';
  await tick();
  assert.equal(calls.length,6,'toggling twice cannot replay a pending request');
  let attachments=false;
  start(()=>attachments);attachments=true;
  await tick();
  assert.equal(calls.length,7);
  assert.match(input.node.title,/adjunts/);
  windDrafts=false;
  start();
  await tick();
  assert.equal(calls.length,8);
  assert.match(input.node.title,/Actualitza/);
  assert.equal(input.value,'fes el resum');
  windDrafts=true;
  start();start();await tick();
  assert.equal(calls.length,10,'double submit sent one request');
  assert.equal(calls[9].payload.wind,'ada');
  assert.equal(calls[9].payload.spec.task,'fes el resum');
  assert.equal(input.value,'');
});

test('the mode button shows an icon per state and names the active mode in its tooltip',async t=>{
  global.document={documentElement:{lang:'ca'},hidden:true,addEventListener(){},getElementById(){return null;},
    createElement(){return {isConnected:true,dataset:{},innerHTML:'',remove(){this.isConnected=false;},setAttribute(){},append(...kids){this.icon=kids[0];},replaceChildren(){}};},
    createTextNode(s){return s;}};
  global.window={gregalIcon:name=>'<svg data-icon="'+name+'"></svg>'};
  t.after(()=>{delete global.window;delete global.document;});
  await import('./persistent.js?icons');
  const chat=window.gregalPersistentChat;
  const tools={prepend(node){this.node=node;}};
  const input={value:'',isConnected:true,closest(){return {querySelector(){return tools;}};},before(){},dispatchEvent(){}};
  chat.mount(input,'wind:ada','draft');
  const node=tools.node;
  const html=()=>node.icon.innerHTML;
  assert.equal(node.dataset.mode,'normal');
  assert.match(node.title,/Normal/);
  assert.match(html(),/data-icon="modeNormal"/);
  chat.send(Object.assign(input,{value:'/persistent'}),'wind:ada','draft',false,null,'ada');
  assert.equal(node.dataset.mode,'persistent');
  assert.match(node.title,/Persistent/);
  assert.match(html(),/data-icon="modePersistent"/);
  chat.send(Object.assign(input,{value:'/goal'}),'wind:ada','draft',false,null,'ada');
  assert.equal(node.dataset.mode,'goal');
  assert.match(node.title,/Objectiu/);
  assert.match(html(),/data-icon="modeGoal"/);
  chat.send(Object.assign(input,{value:'/normal'}),'wind:ada','draft',false,null,'ada');
  assert.equal(node.dataset.mode,'normal');
});
