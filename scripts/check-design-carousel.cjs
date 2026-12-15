// An idea can become a multipage document. Even if a provider replies with
// a bad correction the original copy must remain editable and recoverable.
'use strict';
const assert=require('node:assert/strict');
const {chromium}=require('playwright');

async function run(p,port){
  const errors=[],calls=[];
  p.setDefaultTimeout(10500);
  p.on('pageerror',err=>errors.push(err.message));
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  const plan={title:'Art i música',eyebrow:'Concerts',subtitle:'Sessions',detail:'Dissabte 20',
    font:'serif',placement:'bottom',align:'left',motif:'signal',illustration:'Paper',
    colors:['#1b3133','#effefe','#eb8912','#0c4c85','#dcdce8'],
    following:['Llum i ombre','Un final de jazz'].map(title=>({title,eyebrow:'Concert',detail:'',subtitle:'Entrada lliure'}))};
  await p.route('**/api/design/ideas',route=>{
    const req=route.request();
    if(req.method()==='GET')return route.fulfill({json:{chat:{target:'safe',provider:'local',model:'writing'}}});
    calls.push(req.postDataJSON());
    return route.fulfill({json:plan});
  });
  await p.route('**/api/design/text',route=>{
    const payload=route.request().postDataJSON();calls.push(payload);
    const texts=payload.slots.map(({text})=>text.replace('ombre','ombra').replace('20','30'));
    return route.fulfill({json:{texts}});
  });
  await p.evaluate(()=>window.gregalDesign());
  const d=p.locator('.design-studio'),b=k=>d.locator(`[data-do="${k}"]`);
  const lab=p.locator('.di-lab'),proof=p.locator('.design-proof');
  const current=i=>d.locator(`.ds-film [data-do=goto-${i}][aria-pressed=true]`).waitFor();
  const read=async()=>{
    const [download]=await Promise.all([p.waitForEvent('download'),b('save').click()]);
    const chunks=[];
    for await(const part of await download.createReadStream())chunks.push(part);
    return JSON.parse(Buffer.concat(chunks).toString('utf8'));
  };
  const sets=()=>d.locator('.ds-discover canvas').evaluateAll(nodes=>nodes.map(c=>c.toDataURL()));
  await d.waitFor();
  const old=await sets();
  assert.equal(old.length,4);
  await b('laterIdeas').click();assert.notDeepEqual(await sets(),old);
  await b('earlierIdeas').click();assert.deepEqual(await sets(),old);
  await b('design-6').click();
  assert.equal(await d.locator('[data-title]').inputValue(),await b('design-6').getAttribute('aria-label'));
  await b('ideas').click();
  await lab.locator('#di-brief').fill('Concerts. Dissabte 20.');
  await lab.locator('#di-pages').selectOption('3');
  await lab.locator('[data-generate]').click();
  await lab.locator('.di-paging span').filter({hasText:'1 / 3'}).waitFor();
  assert.equal(calls[0].pages,3);
  await lab.locator('[data-next-page]').click();
  await lab.locator('[data-index="1"]').click();
  await lab.locator('[data-proof]').click();
  await proof.locator('[data-propose]').click();
  await proof.locator('nav [data-changed]').waitFor();
  assert.equal(await proof.locator('[data-key=title]').inputValue(),'Llum i ombra');
  assert.deepEqual(Object.keys(calls[1]).sort(),['proofread','slots','target']);
  assert.ok(calls[1].proofread&&calls[1].target==='safe');
  await proof.locator('.dc-before button').click();
  assert.equal(await proof.locator('[data-key=title]').inputValue(),'Llum i ombre');
  await proof.locator('[data-key=title]').fill('Una llum nova');
  await proof.locator('[data-apply]').click();
  await lab.locator('[data-back]').click();await lab.locator('[data-forward]').click();
  assert.equal(await lab.locator('[data-title]').textContent(),'Una llum nova');
  await lab.locator('[data-apply]').click();await current(0);
  const first=await read();
  assert.equal(first.pages.length,3);
  assert.ok(first.pages[0].layers.some(l=>l.text==='Dissabte 20'));
  assert.ok(first.pages[1].layers.some(l=>l.text==='Una llum nova'));
  const added='Festival del riu';
  await b('text').click();
  const input=d.locator('[data-field=text]');
  await input.fill(added);await input.blur();
  await b('repeatLayers').click();await b('repeatLayers').click();
  const stamped=await read();
  const match=page=>page.layers.filter(l=>l.text===added);
  assert.deepEqual(stamped.pages.map(page=>match(page).length),[1,1,1]);
  assert.equal(match(stamped.pages[0])[0].x,match(stamped.pages[2])[0].x);
  await b('copyLayers').click();await b('pages-new').click();await current(1);
  await b('pasteLayers').click();
  await input.waitFor();
  assert.equal(await input.inputValue(),added);
  const clip=type=>d.locator('.ds-paper').evaluate((el,type)=>{
    if(type==='cut')window.buffer=new DataTransfer();
    const e=new ClipboardEvent(type,{bubbles:true,cancelable:true,clipboardData:window.buffer});
    el.dispatchEvent(e);return e.defaultPrevented;
  },type);
  assert.ok(await clip('cut'));
  assert.equal((await read()).pages[1].layers.length,0);
  assert.ok(await clip('paste'));
  await input.waitFor();
  assert.equal(await input.inputValue(),added);
  await b('undo').click();
  assert.equal((await read()).pages[1].layers.length,0);
  assert.deepEqual(errors,[]);
}

(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await run(await browser.newPage({viewport:{width:1440,height:910}}),Number(process.argv[2]));}
  finally{await browser.close();}
  console.log('OK design discovery, carousel, proofreading, data preservation, clipboard and reuse.');
})().catch(err=>{console.error(err);process.exitCode=1;});
