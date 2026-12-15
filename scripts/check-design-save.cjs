// node scripts/check-design-save.cjs <isolated Gregal port>
// Use a disposable profile. Two real windows share a gallery and deliberately
// send conflicting saves. One response is held while a newer edit is made.
const {chromium}=require('playwright');
const assert=require('node:assert/strict');

async function check(browser,port){
  const prefix='Gregal prova '+Date.now(),issues=[];
  const context=await browser.newContext({viewport:{width:1366,height:868}});
  async function editor(){
    const p=await context.newPage(),writes=[];
    p.setDefaultTimeout(10500);
    p.on('pageerror',err=>issues.push(err.message));
    p.on('request',req=>{
      if(req.method()==='POST'&&req.url().includes('/api/design/projects'))writes.push(req);
    });
    await p.goto(`http://127.0.0.1:${port}/codi/`);
    await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
    const root=p.locator('.design-studio'), b=name=>root.locator(`[data-do="${name}"]`),
      gallery=p.locator('.design-projects'),auto=gallery.locator('[data-automatic]'),
      title=root.locator('[data-title]'),saved=b('projects');
    const start=async()=>{
      await p.evaluate(()=>window.gregalDesign());
      await root.waitFor();
      await p.locator('.design-studio[aria-busy=true]').waitFor({state:'hidden'});
    };
    const ready=()=>p.locator('.design-projects[aria-busy=false]').waitFor();
    const open=async()=>{await saved.click();await ready();};
    const back=async()=>{
      await gallery.locator('[data-close]').click();
      await gallery.waitFor({state:'detached'});
    };
    const status=async state=>p.locator(`.design-studio [data-do=projects][data-autosave="${state}"]`).waitFor();
    const store=async key=>{
      const [response]=await Promise.all([
        p.waitForResponse(r=>r.url().includes('/api/design/projects')&&r.request().method()==='POST'),
        gallery.locator(`[data-${key}]`).click(),
      ]);
      assert.equal(response.ok(),true);
      await ready();
      return response.json();
    };
    const guard=()=>p.evaluate(()=>!window.dispatchEvent(new Event('beforeunload',{cancelable:true})));
    const close=async()=>{await b('close').click();await root.waitFor({state:'detached'});};
    const load=async label=>{
      await open();
      await gallery.locator('[data-open]').filter({hasText:label}).first().click();
      await gallery.waitFor({state:'detached'});
      assert.equal(await title.inputValue(),label);
    };
    await start();
    return {p,b,writes,root,title,auto,open,back,close,guard,load,store,gallery,status,start};
  }
  const a=await editor();
  assert.equal(await a.guard(),false);
  await a.title.fill(prefix);
  assert.equal(await a.guard(),true);
  await a.open();
  assert.equal(await a.auto.isVisible(),false);
  const item=await a.store('save');
  assert.equal(await a.auto.isChecked(),false);
  await a.back();
  assert.equal(await a.guard(),false);
  await a.title.fill(prefix+' quiet');
  await a.p.waitForTimeout(2600);
  assert.equal(a.writes.length,1,'no writes before explicit opt-in');
  await a.open();
  const base=await a.store('save');
  await a.auto.check();
  await a.back();
  await a.status('saved');

  await a.title.fill(prefix+' temporary');
  await a.status('pending');
  await a.b('undo').click();
  await a.status('saved');
  assert.equal(await a.title.inputValue(),prefix+' quiet');
  assert.equal(await a.guard(),false);
  assert.equal(a.writes.length,2,'undo to the saved snapshot cancels pending save');

  const b=await editor();
  await b.load(prefix+' quiet');
  await b.open();
  assert.equal(await b.auto.isChecked(),false,'each window opts in separately');
  await b.auto.check();
  await b.back();

  let release,first;
  const wait=new Promise(resolve=>{release=resolve;});
  const sent=new Promise(resolve=>{first=resolve;});
  await a.p.route('**/api/design/projects?*',async route=>{
    const response=await route.fetch();
    first(await response.json());
    await wait;
    await route.fulfill({response});
  },{times:1});
  await a.title.fill(prefix+' A');
  await a.title.fill(prefix+' B');
  await a.status('pending');
  assert.equal(await a.guard(),true);
  await a.status('saving');
  const held=await sent;
  assert.equal(a.writes.length,3,'short bursts coalesce');
  assert.equal(a.writes.at(-1).headers()['if-match'],`"${base.revision}"`);
  assert.equal(held.id,item.id);
  await a.title.fill(prefix+' C');
  assert.equal(a.writes.length,3,'only one request in flight');
  release();
  await a.status('saved');
  assert.equal(a.writes.length,4);
  assert.equal(a.writes.at(-1).headers()['if-match'],`"${held.revision}"`);
  assert.equal(await a.guard(),false);

  await b.title.fill(prefix+' divergent');
  await b.status('failed');
  assert.equal(await b.guard(),true);
  await b.open();
  assert.equal(await b.gallery.locator('[data-save]').isDisabled(),true);
  assert.ok((await b.gallery.locator('[role=status]').innerText()).trim());
  const copy=await b.store('copy');
  assert.notEqual(copy.id,item.id);
  await b.back();
  await b.status('off');
  assert.equal(await b.guard(),false);

  await a.title.fill(prefix+' close');
  await a.close();
  assert.equal(a.writes.length,5,'closing waits for the last change');
  assert.equal(await a.guard(),false);
  await b.load(prefix+' close');
  await a.start();
  await a.status('off');
  await a.open();
  await a.auto.check();
  await a.back();
  await a.b('design-2').click();
  await a.status('off');
  await a.b('undo').click();
  await a.p.waitForFunction(expected=>document.querySelector('.design-studio [data-title]').value===expected,prefix+' close');
  await a.status('off');
  await a.title.fill(prefix+' transient');
  assert.equal(await a.guard(),true);
  await Promise.all([a.p.waitForEvent('download'),a.b('save').click()]);
  assert.equal(await a.guard(),false,'portable design protects the current version');
  assert.equal(a.writes.length,5);
  await a.open();
  for(let n=0;n<2;n++){
    const card=a.gallery.locator('.dp-card').filter({hasText:prefix}).first();
    await card.locator('[data-delete]').click();
    await card.locator('[data-remove]').click();
    await a.p.locator('.design-projects[aria-busy=false]').waitFor();
  }
  assert.equal(await a.gallery.locator('.dp-card').filter({hasText:prefix}).count(),0);
  assert.deepEqual(issues,[]);
  await context.close();
}
(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{
    await check(browser,Number(process.argv[2]||18663));
    console.log('Design save OK · opt-in, debounce, queued edits, version headers, two windows, conflict copies, close, undo, unload');
  }finally{await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
