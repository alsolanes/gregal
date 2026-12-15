// Run only on a fresh isolated profile. Uses a loopback mock catalogue.
// Simulated tool calls only. No real account, cloud key or external models.
const {chromium}=require('playwright');
const assert=require('node:assert/strict');
const http=require('node:http');
const {once}=require('node:events');

async function run(port){
  assert.ok(Number.isInteger(port)&&port>0&&port<65536,'Pass the port of an isolated Gregal server');
  const hits=[];
  let mode='deny';
  const prompts=[];
  const server=http.createServer(async(req,res)=>{
    hits.push({method:req.method,path:req.url,auth:!!(req.headers.authorization||req.headers['x-api-key'])});
    res.writeHead(200,{'Content-Type':'application/json'});
    if(req.url==='/v1/chat/completions'){
      const buf=[];
      for await(const part of req)buf.push(part);
      const request=JSON.parse(Buffer.concat(buf));
      prompts.push(request);
      if(mode==='block')return;
      if(mode==='deny')return res.end(JSON.stringify({choices:[{message:{content:'never display raw replies'}}]}));
      const messages=request.messages;
      const message=messages.length===1?
        {tool_calls:[{id:'p1',type:'function',function:{name:'gregal_probe',arguments:'{"value":37}'}}]}:
        {content:JSON.parse(messages.at(-1).content).code};
      return res.end(JSON.stringify({choices:[{message}]}));
    }
    res.end(JSON.stringify({data:[
      {id:'a-model',type:'chat'},{id:'z-model',type:'chat',context_length:65536},
      {id:'embedding-demo',type:'embedding'},{id:'flux2-klein-4b',type:'image'}
    ]}));
  });
  server.listen(0,'127.0.0.1');
  await once(server,'listening');
  const url=`http://127.0.0.1:${server.address().port}/v1`;
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{
    const p=await browser.newPage({viewport:{width:1180,height:840}});
    p.setDefaultTimeout(7500);
    const errors=[];
    p.on('pageerror',e=>errors.push(e.message));
    await p.goto(`http://127.0.0.1:${port}/codi/`);
    const modal=p.locator('#gregalOnboarding');
    await modal.waitFor({state:'visible'});
    const el=id=>modal.locator('#ob'+id);
    await modal.locator('input[value=cloud]').check();
    await el('Cloud').selectOption('deepseek');
    await el('Key').fill('never-ship-this');
    await modal.locator('input[value=local]').check();
    await el('Url').fill(url);
    await el('Go').click();
    await el('Model').waitFor();
    assert.deepEqual(await el('Model').locator('option').evaluateAll(nodes=>nodes.map(el=>el.value)),['a-model','z-model']);
    await el('Model').selectOption('z-model');
    await el('Image').selectOption('flux2-klein-4b');
    for(const width of [390,320,1180]){
      await p.setViewportSize({width,height:800});
      assert.ok(await modal.evaluate(d=>d.scrollWidth<=d.clientWidth+1),'onboarding width '+width);
    }
    const [download]=await Promise.all([p.waitForEvent('download'),el('Export').click()]);
    const parts=[];
    for await(const part of await download.createReadStream())parts.push(part);
    const buffer=Buffer.concat(parts);
    const name=download.suggestedFilename();
    assert.match(name,/\.gregal-local\.json$/);
    assert.deepEqual(JSON.parse(buffer),{format:'gregal-local-v1',url,service:'halogen',model:'z-model',image_model:'flux2-klein-4b'});
    await el('Url').fill('http://127.0.0.1:8080/v1');
    const upload=data=>el('Profile').setInputFiles({name,buffer:data,mimeType:'application/json'});
    await upload(Buffer.from(JSON.stringify({...JSON.parse(buffer),key:'do-not-apply'})));
    await modal.locator('#obStatus.bad').waitFor();
    await upload(buffer);
    await p.waitForFunction(url=>document.querySelector('#obUrl').value===url,url);
    assert.equal(hits.length,1,'an imported profile should not connect until confirmed');
    await el('Go').click();
    await el('Model').waitFor();
    assert.equal(await el('Model').inputValue(),'z-model');
    assert.equal(await el('Image').inputValue(),'flux2-klein-4b');
    assert.equal(prompts.length,0);
    await el('Probe').click();
    await modal.locator('#obStatus.bad').waitFor();
    assert.doesNotMatch(await el('Status').innerText(),/never display/);
    assert.ok(await el('Go').isEnabled());
    mode='block';
    const blocked=new Promise(resolve=>{
      const check=req=>{if(req.url==='/v1/chat/completions'){server.off('request',check);resolve();}};
      server.on('request',check);
    });
    await el('Probe').click();
    await blocked;
    assert.ok(await el('Model').isDisabled());
    await el('Probe').click();
    await p.waitForFunction(()=>!document.querySelector('#obModel').disabled);
    mode='ok';
    await el('Probe').click();
    await p.waitForFunction(()=>!document.querySelector('#obModel').disabled);
    assert.match(await el('Status').innerText(),/result(at)?.*·.* s$/);
    assert.equal(prompts.length,4);
    for(const request of prompts){
      assert.equal(request.model,'z-model');
      assert.doesNotMatch(JSON.stringify(request),/never-ship-this/);
    }
    await el('Model').selectOption('a-model');
    assert.equal(await el('Status').innerText(),'');
    await el('Model').selectOption('z-model');
    await el('Go').click();
    await el('Start').click();
    await p.reload();
    await p.waitForFunction(()=>window.gregal?.api!==undefined);
    const [state,config]=await p.evaluate(()=>Promise.all(['/api/state','/api/providers'].map(k=>window.gregal.api(k).then(r=>r.json()))));
    assert.equal(state.model,'z-model');
    for(const r of ['code','chat','think','reviewer'])assert.equal(config.roles[r].model,'z-model');
    assert.equal(config.roles.image.model,'flux2-klein-4b');
    assert.ok(hits.length>=3);
    for(const h of hits)assert.deepEqual(h,h.method==='POST'?{method:'POST',path:'/v1/chat/completions',auth:false}:{method:'GET',path:'/v1/models',auth:false});
    assert.deepEqual(errors,[]);
    console.log('Local setup OK · desktop/mobile, key isolation, explicit connect, optional test, cancel, profile transfer, text roles and image role');
  }finally{await browser.close();server.close();server.closeAllConnections();}
}

run(Number(process.argv[2])).catch(e=>{console.error(e);process.exitCode=1;});
