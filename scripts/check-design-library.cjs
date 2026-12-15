// Real profile CRUD in an isolated server. The two provider stages use
// deterministic answers, including an out-of-vocabulary illustration motif.
'use strict';
const assert=require('node:assert/strict');
const {chromium}=require('playwright');

async function run(p,port){
  const errors=[],calls=[];
  p.setDefaultTimeout(11000);
  p.on('pageerror',err=>errors.push(err.message));
  await p.goto(`http://127.0.0.1:${port}/vents/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  const bytes=Buffer.from(await p.evaluate(()=>{
    const canvas=document.createElement('canvas');canvas.width=160;canvas.height=120;
    const c=canvas.getContext('2d');c.fillStyle='#be8866';c.fillRect(0,0,160,120);c.fillStyle='#1d234a';c.fillRect(0,0,160,50);
    return canvas.toDataURL().split(',')[1];
  }),'base64');
  const plan={title:'Trama',eyebrow:'',detail:'',subtitle:'Girona',colors:['#ebeaea','#142533','#be2233','#566aac','#97aabb'],
    visual:'image',illustration:'Paper landscape',font:'book',align:'left',placement:'top',motif:'grid'};
  const design={name:'Alba',colors:plan.colors,picture:[4,4,92,55],mask:'arch',
    title:{box:[4,61,92,19],font:'book',size:19,color:1,align:'left'},subtitle:{box:[4,83,92,9],font:'mono',size:4,color:1,align:'right'},
    decor:['ring 90 94 4 4 2','line 8 81 70 0.3 1']};
  let fail=false;
  await p.route('**/api/design/**',async route=>{
    const req=route.request(),name=new URL(req.url()).pathname.split('/').pop();
    if(!['ideas','layout','illustration'].includes(name))return route.continue();
    if(req.method()==='GET')return route.fulfill({json:{
      chat:{target:'chat',provider:'local',model:'writer',layout:true},image:{target:'art',provider:'local',model:'painter'},
    }});
    const body=req.postDataJSON();
    calls.push({name,body});
    if(name==='ideas')return route.fulfill({json:plan});
    if(name==='layout'){
      if(fail)return route.fulfill({status:422});
      const next=body.refine?{...design,name:'Migdia',title:{...design.title,font:'impact',box:[4,61,72,17]},colors:plan.colors.slice().reverse()}:design;
      return route.fulfill({json:{designs:[next]}});
    }
    return route.fulfill({contentType:'image/png',body:bytes});
  });
  await p.evaluate(()=>window.gregalDesign());
  const d=p.locator('.design-studio'),b=k=>d.locator(`[data-do="${k}"]`);
  const lab=p.locator('.di-lab'),el=k=>lab.locator(k);
  const save=p.locator('.design-save-template'),templates=p.locator('.design-library'),refine=p.locator('.design-refine');
  const read=async()=>{
    const [download]=await Promise.all([p.waitForEvent('download'),b('save').click()]);
    const chunks=[];
    for await(const part of await download.createReadStream())chunks.push(part);
    return JSON.parse(Buffer.concat(chunks).toString('utf8'));
  };
  const make=async()=>{
    await el('[data-generate]:enabled').click();
    await p.locator('.di-lab[aria-busy=false]').waitFor();
  };
  await d.waitFor();await b('ideas').click();
  await el('#di-brief').fill('Títol «Trama». Lloc: Girona.');
  assert.equal(await el('#di-art-mode').inputValue(),'auto');
  await make();
  assert.deepEqual(calls.map(c=>c.name),['ideas','layout','illustration']);
  assert.deepEqual(Object.keys(calls[2].body).sort(),['prompt','shape','target']);
  assert.equal(calls[2].body.target,'art');assert.equal(calls[2].body.prompt,plan.illustration);
  await el('[data-origin]').filter({hasText:'Alba'}).waitFor();
  await el('[data-tune]').click();
  await refine.locator('textarea').fill('Lletra més contundent');
  await refine.locator('input[value=colors]').check();
  await refine.locator('input[value=position]').check();
  await refine.locator('[data-apply]').click();
  await el('[data-origin]').filter({hasText:'Migdia'}).waitFor();
  assert.equal(calls.length,4);assert.equal(calls.at(-1).body.current.name,'Alba');
  await el('[data-pin]').click();
  await save.locator('input').fill('Llum <b>net</b>');
  await save.locator('[data-apply]').click();await save.waitFor({state:'hidden'});
  await el('[data-apply]').click();
  const chosen=await read(),title=chosen.layers.find(l=>l.text==='Trama');
  assert.equal(title.font,'impact');assert.equal(title.w,1080*.92);
  assert.equal(chosen.background,plan.colors[0]);
  assert.equal(chosen.layers.filter(l=>l.text?.includes('Girona')).length,1);
  assert.equal(chosen.layers.find(l=>l.kind==='photo').mask,'arch');
  await b('myTemplates').click();
  const use=templates.locator('[data-open]');
  await use.waitFor();assert.equal(await use.locator('strong b').count(),0);
  await templates.locator('[type=search]').fill('No match');
  await templates.locator('[data-empty]:visible').waitFor();
  await templates.locator('[type=search]').fill('llum');await use.waitFor();
  for(const [width,height] of [[320,680],[390,824],[1440,910]]){
    await p.setViewportSize({width,height});
    const preview=await use.locator('span').boundingBox(),trash=await templates.locator('[data-delete]').boundingBox();
    assert.ok(trash.y>=preview.y+preview.height,'delete control outside the design');
    assert.deepEqual(await templates.evaluate(root=>[root,...root.querySelectorAll('.dp-main,.dl-toolbar,.dp-grid,.dc-foot')].filter(n=>n.scrollWidth>n.clientWidth+1).map(n=>n.className)),[]);
  }
  await use.click();await templates.waitFor({state:'hidden'});
  const copy=await read();
  assert.deepEqual(copy.layers,chosen.layers);
  assert.equal(copy.title,'Llum <b>net</b>');
  await d.locator('[data-title]').fill('Canvi en una còpia');
  await b('myTemplates').click();
  await use.click();await templates.waitFor({state:'hidden'});
  assert.deepEqual(await read(),copy);
  await b('myTemplates').click();
  await templates.locator('[data-delete]').click();
  await templates.locator('[data-cancel]').click();
  await templates.locator('[data-delete]').click();
  await templates.locator('[data-remove]').click();
  await templates.locator('[data-empty]:visible').waitFor();
  await templates.locator('[data-close]').click();
  await b('ideas').click();
  await el('#di-brief').fill('Segona versió');
  await el('[data-di-file]').setInputFiles({name:'private-name.png',mimeType:'image/png',buffer:bytes});
  await el('[data-use-photo] input').check();
  await el('[data-use-photo] input:enabled:checked').waitFor();
  assert.ok(await el('[data-with]').isHidden());
  await make();
  assert.deepEqual(calls.slice(-2).map(c=>c.name),['ideas','layout']);
  assert.equal(calls.at(-2).body.art,'never');
  assert.doesNotMatch(JSON.stringify(calls),/private-name|base64|data:image/);
  await el('[data-apply]').click();
  assert.equal((await read()).layers.filter(l=>l.kind==='photo').length,1);
  await b('ideas').click();fail=true;
  await el('#di-art-mode').selectOption('never');
  await make();
  assert.equal(calls.filter(c=>c.name==='illustration').length,1);
  assert.ok(await el('[data-title]').textContent());
  await el('[data-apply]').click();
  assert.ok(!(await read()).layers.some(l=>l.kind==='photo'));
  // A long layer list scrolls independently of the page palette.
  const dense=await read(),item=dense.layers.find(l=>l.kind==='text');
  dense.layers=Array.from({length:36},(_,i)=>({...item,id:'sample'+i,text:'Day '+(i+1)}));
  await d.locator('[data-load]').setInputFiles({name:'agenda.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(dense))});
  await d.locator('.ds-layer').nth(35).waitFor({state:'attached'});
  const overflow=selector=>d.locator(selector).evaluate(node=>node.scrollHeight-node.clientHeight);
  assert.ok(await overflow('.ds-stack-list')>0);
  assert.equal(await overflow('.ds-properties'),0);
  await d.locator('.ds-layer').last().locator('button').first().click();
  assert.equal(await d.locator('textarea[data-field=text]').inputValue(),'Day 1');
  assert.deepEqual(errors,[]);
}

(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await run(await browser.newPage({viewport:{width:1440,height:910},acceptDownloads:true}),Number(process.argv[2]));}
  finally{await browser.close();}
  console.log('OK art direction, optional image, locked revisions, local photos, private template library and reusable copies.');
})().catch(err=>{console.error(err);process.exitCode=1;});
