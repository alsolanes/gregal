// Isolated browser profile, no requests to external models or providers.
'use strict';
const assert=require('node:assert/strict');
const {chromium}=require('playwright');

async function run(p,port){
  const errors=[],writes=[];
  p.setDefaultTimeout(10500);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('request',req=>{if(req.url().includes('/api/design/projects')&&req.method()==='POST')writes.push(req);});
  await p.goto(`http://127.0.0.1:${port}/vents/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  await p.evaluate(()=>window.gregalDesign());
  const d=p.locator('.design-studio'),b=k=>d.locator(`[data-do="${k}"]`);
  const pages=d.locator('.ds-film button'),gallery=p.locator('.design-projects');
  const current=n=>d.locator(`.ds-film [data-do=goto-${n}][aria-pressed=true]`).waitFor();
  const ready=()=>p.locator('.design-projects[aria-busy=false]').waitFor();
  const download=async work=>{
    const [file]=await Promise.all([p.waitForEvent('download'),work()]);
    const parts=[];
    for await(const part of await file.createReadStream())parts.push(part);
    return Buffer.concat(parts);
  };
  const doc=async()=>JSON.parse((await download(()=>b('save').click())).toString());
  await d.waitFor();
  await b('pages').click();await current(0);
  assert.equal(await pages.count(),1);
  await b('pages-duplicate').click();await current(1);
  await b('design-2').click();
  await b('pages-new').click();await current(2);
  await b('text').click();
  const input=d.locator('textarea[data-field=text]');
  await input.fill('Final · 032');await input.blur();
  await b('pages-earlier').click();await current(1);
  const album=await doc();
  assert.equal(album.version,2);assert.equal(album.pages.length,3);
  assert.equal(album.pages[1].layers[0].text,'Final · 032');
  assert.notDeepEqual(album.pages[0],album.pages[2]);
  await b('goto-0').click();await current(0);
  await b('undo').click();await current(2);
  assert.deepEqual((await doc()).pages[2],album.pages[1]);
  await b('redo').click();await current(0);
  await b('goto-1').click();await current(1);
  await b('pages-delete').click();
  assert.equal(await pages.count(),2);
  await b('undo').click();await current(1);
  assert.deepEqual(await doc(),album);
  await b('present').click();
  const show=p.locator('.ds-present');
  await show.waitFor();
  await p.keyboard.press('End');
  assert.equal(await show.locator('[role=status]').textContent(),'3 / 3');
  await p.keyboard.press('Escape');
  await show.waitFor({state:'detached'});
  await b('projects').click();await ready();
  const [response]=await Promise.all([
    p.waitForResponse(r=>r.request().method()==='POST'&&r.url().includes('/api/design/projects')),
    gallery.locator('[data-save]').click(),
  ]);
  assert.equal(response.status(),201);
  assert.equal((await response.json()).pages,3);
  await ready();await gallery.locator('[data-automatic]').check();
  await gallery.locator('[data-close]').click();
  await b('goto-0').click();await current(0);
  assert.equal(await b('projects').getAttribute('data-autosave'),'saved');
  assert.equal(await b('projects').getAttribute('data-state'),'saved');
  assert.equal(await p.evaluate(()=>window.dispatchEvent(new Event('beforeunload',{cancelable:true}))),true);
  await d.locator('[data-title]').fill('Three pages');
  const next=p.waitForResponse(r=>r.request().method()==='POST'&&r.url().includes('/api/design/projects'));
  await b('goto-2').click();await current(2);
  assert.equal((await next).ok(),true);
  await p.locator('.design-studio [data-autosave=saved][data-state=saved]').waitFor();
  assert.equal(writes.length,2);
  await b('projects').click();await ready();
  await gallery.locator('[data-open]').filter({hasText:'Three pages'}).first().click();
  await gallery.waitFor({state:'detached'});
  assert.deepEqual((await doc()).pages,album.pages);
  await b('export').click();await b('pdf').click();
  const print=p.locator('.ds-print');
  await print.locator('[name=paper]').selectOption('A5');
  await print.locator('[name=dpi]').selectOption('150');
  assert.equal(await print.locator('[name=range]').inputValue(),'all');
  const raw=(await download(()=>print.locator('[data-pdf=save]').click())).toString('latin1');
  assert.match(raw,/\/Kids \[3 0 R 6 0 R 9 0 R\] \/Count 3/);
  assert.equal((raw.match(/\/Subtype \/Image/g)||[]).length,3);
  await d.locator('[data-load]').setInputFiles({name:'series.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(album))});
  await current(1);
  assert.deepEqual(await doc(),album);
  await b('ideas').click();
  await p.locator('.di-lab [data-append]').click();await current(2);
  assert.equal(await pages.count(),4);
  await b('undo').click();await current(1);
  for(const [width,height] of [[1440,940],[1024,728],[861,628],[390,840],[320,640],[728,360]]){
    await p.setViewportSize({width,height});
    await p.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
    const gaps=await d.evaluate(n=>[n,...n.querySelectorAll('.ds-body,.ds-center,.ds-strip,.ds-pages,.ds-mobile')]
      .filter(el=>el.clientWidth&&el.scrollWidth>el.clientWidth+1).map(el=>el.className));
    assert.deepEqual(gaps,[],String(width));
  }
  assert.deepEqual(errors,[]);
}

(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await run(await browser.newPage({viewport:{width:1440,height:900}}),Number(process.argv[2]));}
  finally{await browser.close();}
  console.log('OK pages, editing, presentation, undo, autosave, gallery, shared project, PDF and mobile.');
})().catch(err=>{console.error(err);process.exitCode=1;});
