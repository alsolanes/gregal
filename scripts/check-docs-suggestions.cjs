const assert=require('node:assert/strict');
const path=require('node:path');
require('./docs-check.cjs')(async({p,base,loc,paper,press,api,status,viewport,overflow,clean,errors,file})=>{
  const shot=async label=>{if(process.env.GREGAL_QA_SHOTS)await p.screenshot({path:path.resolve(process.env.GREGAL_QA_SHOTS,label+'.png'),animations:'disabled'})};
  const intro='La primera parada serà a Sóller. Després de dinar tornarem a **Sóller** amb tren.';
  const d=await api('/api/docs?scope=mine','POST',{title:'Tren de la serra',kind:'doc',
    md:`# Un dia a la serra de Tramuntana\n\n${intro}\n\n## Abans de sortir\n\nPorteu aigua i calçat còmode. Ens trobarem a l’estació a les nou del matí.`});
  const id=d.id;clean.push(id);
  const get=()=>api(`/api/docs/${id}?scope=mine`);
  await p.evaluate(id=>window.gregalDocs.open(id,'mine',false,{studio:true}),id);
  await paper.locator('strong').waitFor();
  const other=await p.context().newPage();
  other.setDefaultTimeout(7500);
  other.on('pageerror',err=>errors.push(err.stack||err.message));
  await other.goto(new URL('/app/doc/'+id+'?scope=mine&lang=ca',base).href);
  const second=other.locator('.ProseMirror');
  await second.locator('h1').waitFor();
  const act=(page,op)=>page.locator(`[data-suggest="${op}"]`);
  const select=async()=>{
    await paper.locator('strong').dblclick();
    await press('Control+Alt+j');
    await loc('.gd-proposed-text').waitFor();
    assert.equal(await loc('.gd-proposed-text').inputValue(),'Sóller');
  };
  await select();
  await loc('.gd-proposed-text').fill('Palma');
  await loc('.gd-proposed-note').fill('Indiquem el final del trajecte de tornada per evitar confusions.');
  await act(p,'add').click();
  await act(p,'accept').waitFor();
  await other.locator('.gd-actions [data-pending="1"]').waitFor();
  assert.equal((await get()).version,1);
  assert.equal((await get()).blocks[1].md,intro);
  await paper.locator('strong .gd-proposed-range').waitFor();
  await shot('99-docs-propostes');
  for(const w of [1060,730,480,390,320,1440]){
    await viewport(w,w<500?740:900);
    await overflow();
    if(w===390)await shot('100-docs-propostes-mobil');
  }
  assert.ok(!(await file('md')).toString('utf8').includes('Palma'));
  await other.reload(); // snapshot carries the pending count, without its text
  await other.locator('.gd-actions [data-pending="1"]').click();
  await act(other,'locate').click();
  assert.equal(await other.evaluate(()=>getSelection().toString()),'Sóller');
  assert.ok(await second.locator('strong').evaluate(el=>getSelection().getRangeAt(0).intersectsNode(el)));
  await act(other,'accept').click();
  await paper.locator('strong',{hasText:'Palma'}).waitFor();
  await loc('.gd-actions [data-pending]').waitFor({state:'detached'});
  assert.equal((await get()).blocks[1].md,intro.replace('**Sóller**','**Palma**'));
  await act(p,'undo').click();
  await second.locator('strong',{hasText:'Sóller'}).waitFor();
  assert.equal((await get()).blocks[1].md,intro);
  await select();
  await loc('.gd-proposed-text').fill('Inca');
  await loc('.gd-proposed-text').press('Enter');
  await act(other,'accept').waitFor();
  await paper.locator('strong').click();await press('End');await p.keyboard.type(' Ruta pendent.');
  await press('Control+s');await status();
  await other.locator('.gd-stale-suggestion').waitFor();
  assert.equal(await act(other,'accept').count(),0);
  await act(other,'decline').click();
  await other.locator('.gd-suggestion[data-state="declined"]').waitFor();
  assert.equal((await get()).blocks[1].md,intro+' Ruta pendent.');
  assert.equal((await get()).version,4);
  await other.close();
},'two-window suggestions, exact repeated occurrence, immutable exports, undo, version conflict and mobile');
