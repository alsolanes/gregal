// Exercise the real composer, selection, permission switch and version guards.
// Only --live contacts a real model. It requires the synthetic local workspace.
const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,api,loc,paper,press,status,clean,viewport,overflow})=>{
  const live=process.argv.includes('--live');
  const doc=await api('/api/docs?scope=mine','POST',{kind:'doc',title:'QA · El port',md:'Taller de veles'});
  clean.push(doc.id);
  const base='/api/docs/'+doc.id;
  const open=id=>p.evaluate(id=>window.gregalDocs.open(id,'mine',true,{studio:true}),id);
  const profile=await api(base+'/ask?scope=mine');
  if(live){
    const {workspace}=await api('/api/persistent');
    assert.ok(workspace.includes('Tramuntana')&&profile.local,'use a local QA workspace');
    p.setDefaultTimeout(75000);
  }
  const askRequests=[];
  await p.route('**/api/docs/*/ask*',async route=>{
    const r=route.request();
    if(r.method()!=='POST')return route.continue();
    const data=r.postDataJSON();
    askRequests.push(data);
    if(live)return route.continue();
    if(data.message.includes('Caducat'))return route.fulfill({status:409,json:{error:'Versió caducada.'}});
    const frame=(ev,payload)=>`event: ${ev}\ndata: ${JSON.stringify(payload)}\n\n`;
    await route.fulfill({status:200,contentType:'text/event-stream',body:
      frame('tool',{action:'read',ok:false})+frame('tool',{action:'read',ok:true})+
      frame('token',{token:'old'})+frame('reset',{})+frame('token',{token:'veles'})+frame('done',{text:'veles',changed:0})});
  });
  const ai=loc('#docsAI'),mode=ai.locator('select'),input=ai.locator('textarea'),edit=ai.locator('.dai-photo');
  const ready=async()=>{
    await paper.waitFor();
    await ai.locator('.dai-name small').filter({hasText:profile.model}).waitFor();
    await status();
  };
  await open(doc.id);
  await ready();
  await mode.selectOption('ask');
  await ai.locator('.dai-chips').waitFor();
  assert.ok(await edit.isHidden());
  assert.ok(await ai.locator('label').isHidden());
  await paper.click();
  await press('Control+a');
  await input.focus();
  await ai.locator('.dai-sel').waitFor();
  assert.match(await ai.locator('.dai-sel').textContent(),/Taller de veles/);
  await ai.locator('.dai-sel button').click();
  assert.ok(await ai.locator('.dai-sel').isHidden());
  await input.fill('Digues només l’última paraula del títol que hi ha al fitxer.');
  await press('Enter');
  await ai.locator('.dai-unchanged').waitFor();
  assert.match(await ai.locator('.dai-bot').textContent(),/veles/i);
  if(!live){
    const summary=ai.locator('.dai-activity summary');
    assert.match(await summary.textContent(),/2 passos · 1 avís/);
    assert.ok(await ai.locator('.dai-steps').isHidden());
    await summary.click();
    assert.equal(await ai.locator('.dai-steps span:visible').count(),2);
  }
  assert.equal(askRequests[0].selection,'');
  assert.equal(askRequests[0].base_version,doc.version);
  assert.equal(askRequests[0].target,profile.target);
  assert.equal(askRequests[0].photos,false);
  assert.equal(askRequests[0].read_only,true);
  assert.equal((await api(base+'?scope=mine')).version,doc.version);
  await mode.selectOption('edit');
  assert.ok(await edit.isVisible());
  await paper.click();
  await press('Control+End');
  await p.keyboard.insertText(' a Roses');
  await press('Control+a');
  await input.focus();
  await ai.locator('.dai-sel').waitFor();
  await input.fill(live?'Afegeix al final, en un paràgraf separat, només «Horari de tarda». No modifiquis el títol.':'Caducat');
  await press('Enter');
  const url=base+'?scope=mine';
  if(live){
    await ai.locator('.dai-undo').waitFor();
    await paper.getByText('Horari de tarda').waitFor();
    await ai.locator('.dai-undo').click();
    await ai.locator('.dai-edits').filter({hasText:'Desfet'}).waitFor();
    await paper.getByText('Horari de tarda').waitFor({state:'hidden'});
    assert.equal((await api(url)).blocks.length,1);
  }else{
    await ai.locator('.dai-error').filter({hasText:'Versió caducada'}).waitFor();
    assert.equal(await input.inputValue(),'Caducat');
  }
  const updated=await api(url);
  assert.equal(updated.blocks[0].md,'Taller de veles a Roses');
  assert.equal(askRequests[1].base_version,doc.version+1);
  assert.equal(askRequests[1].selection,'Taller de veles a Roses');
  assert.equal(askRequests[1].read_only,false);
  assert.equal(askRequests[1].history.length,2);
  await ai.locator('.dai-new').click();
  await ai.locator('.dai-chips').waitFor();
  const deck=await api('/api/docs?scope=mine','POST',{kind:'deck',title:'QA · Propostes'});
  clean.push(deck.id);
  await open(deck.id);
  await ai.locator('.dai-chips button').filter({hasText:'fotos'}).click();
  assert.equal(askRequests.length,2);
  assert.equal(await ai.locator('input').isChecked(),false);
  assert.ok((await input.inputValue()).includes('fotos'));
  await ai.locator('label.dai-request').click();
  assert.equal(await ai.locator('input').isChecked(),true);
  await open(doc.id);
  await ready();
  assert.equal(await ai.locator('input').isChecked(),false);
  for(const w of [1102,842,390,320]){await viewport(w,774);await overflow();}
},'chat · selection · access · flush · stale edits · photos').catch(e=>{console.error(e);process.exitCode=1;});
