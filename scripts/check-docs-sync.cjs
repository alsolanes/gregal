const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,base,loc,paper,press,api,status,clean,errors})=>{
  const d=await api('/api/docs?scope=mine','POST',{title:'Prova conjunta',kind:'doc',md:'# Portal\n\nSegon bloc.'});
  const id=d.id;clean.push(id);
  const get=()=>api(`/api/docs/${id}?scope=mine`);
  await p.evaluate(id=>{
    const real=window.gregal.api;
    window.gregal.api=(url,options)=>{
      if(!url.startsWith(`/api/docs/${id}/stream`))return real(url,options);
      window.connections=(window.connections||0)+1;
      if(window.offline)throw new Error('test network offline');
      const ctrl=window.activeSubscription=new AbortController();
      return real(url,{...options,signal:AbortSignal.any([options.signal,ctrl.signal])});
    };
    window.gregalDocs.open(id,'mine',false,{studio:true});
  },id);
  await paper.locator('h1').waitFor();
  const other=await p.context().newPage();
  other.setDefaultTimeout(7500);
  other.on('pageerror',err=>errors.push(err.stack||err.message));
  await other.goto(new URL('/app/doc/'+id+'?scope=mine&lang=ca',base).href);
  const second=other.locator('.ProseMirror');
  await second.locator('h1').waitFor();
  const textRoute=`**/api/docs/${id}/text*`;
  const writes=[];
  await p.route(textRoute,async route=>{
    writes.push(route.request().postDataJSON());
    if(writes.length!==1)return route.continue();
    await route.fetch();
    await route.abort('failed');
  });
  // Drop only the reply after a successful insert. Type more before retry.
  await paper.locator('p').last().click();await press('End');await press('Enter');
  await p.keyboard.insertText('Sal');
  await press('Control+s');
  await loc('[data-status="error"]').waitFor();
  await second.getByText('Sal',{exact:true}).waitFor();
  assert.equal(await paper.locator('p').count(),2);
  await p.keyboard.insertText(' marina');
  await press('Control+s');await status();
  await second.getByText('Sal marina',{exact:true}).waitFor();
  assert.equal(writes.length,3);
  assert.deepEqual(writes[1],writes[0]);
  assert.match(writes[0].request_id,/^[0-9a-f]{32}$/);
  assert.deepEqual((await get()).blocks.map(b=>b.md),['# Portal','Segon bloc.','Sal marina']);
  await p.unroute(textRoute);
  // Editor A starts a local edit. B commits the same paragraph first.
  let allow;
  const gate=new Promise(resolve=>{allow=resolve;});
  let hit;
  const first=new Promise(resolve=>{hit=resolve;});
  await p.route(textRoute,async route=>{hit();await gate;await route.continue();},{times:1});
  await paper.locator('h1').click();await press('End');await p.keyboard.insertText(' local');
  await press('Control+s');await first;
  try{
    await second.locator('h1').click();await other.keyboard.press('End');
    await other.keyboard.insertText(' remot');await other.keyboard.press('Control+s');
    await other.locator('[data-status=saved]').waitFor();
  }finally{allow();}
  const warning=loc('.doc-conflict');
  await warning.getByText('Portal remot',{exact:true}).waitFor();
  assert.equal(await paper.locator('h1').innerText(),'Portal local');
  await warning.locator('button').last().click();
  await status();
  assert.equal(await paper.locator('h1').innerText(),'Portal remot');
  // A dropped stream with no server change keeps the working DOM.
  await p.evaluate(()=>{
    window.savedDOM=document.querySelector('#docsPanel .ProseMirror');
    window.offline=true;
    window.activeSubscription.abort();
  });
  await loc('[data-status=offline]').waitFor();
  await p.waitForFunction(()=>window.connections>=2);
  assert.equal(await paper.locator('h1').innerText(),'Portal remot');
  await p.evaluate(()=>{window.offline=false;});
  await status();
  assert.ok(await paper.evaluate(n=>n===window.savedDOM));
  // An update during the next break should appear in the fresh snapshot.
  await p.evaluate(()=>{window.activeSubscription.abort();});
  await loc('[data-status=offline]').waitFor();
  await second.locator('p').first().click();await other.keyboard.press('End');
  await other.keyboard.insertText(' Encara viu.');await other.keyboard.press('Control+s');
  await other.locator('[data-status=saved]').waitFor();
  await paper.getByText('Segon bloc. Encara viu.',{exact:true}).waitFor();
  assert.equal((await get()).blocks.length,3);
  // A deletion on an existing stream used to leave a ghost paragraph
  // locally, since the wire block in a delete frame has version zero.
  const snapshot=await get();
  const last=snapshot.blocks.at(-1);
  const mark=await api(`/api/docs/${id}/versions?scope=mine`,'POST',{label:'Abans d’esborrar',base_version:snapshot.version});
  await api(`/api/docs/${id}/blocks/${last.id}?scope=mine&base_version=${last.version}`,'DELETE');
  for(const view of [paper,second]){
    await view.getByText('Sal marina',{exact:true}).waitFor({state:'hidden'});
    assert.equal(await view.locator('p').count(),1);
  }
  const after=await get();
  assert.equal(after.blocks.length,2);
  assert.ok(mark.id);
  await api(`/api/docs/${id}/versions?scope=mine`,'POST',{restore:mark.id,base_version:after.version});
  for(const view of [paper,second]){
    await view.getByText('Sal marina',{exact:true}).waitFor();
    assert.equal(await view.locator('p').count(),2);
  }
  await other.close();

},'two windows, lost write reply, more typing, competing writes, conflict resolution, reconnect, delete and restore')
  .catch(e=>{console.error(e);process.exitCode=1;});
