// Real editor, isolated profile. Intercept suggestions, references and artwork
// to validate disclosure, cancellation and offline behavior without credentials.
'use strict';
const assert=require('node:assert/strict');
const {chromium}=require('playwright');

async function run(p,port){
  const events=[],errors=[];
  p.setDefaultTimeout(10500);
  p.on('pageerror',err=>errors.push(err.message));
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  const bytes=Buffer.from(await p.evaluate(()=>{
    const c=document.createElement('canvas');c.width=96;c.height=144;
    const g=c.getContext('2d');g.fillStyle='#eddfbf';g.fillRect(0,0,96,144);
    g.fillStyle='#191626';g.fillRect(0,0,36,144);
    g.fillStyle='#bf4335';g.fillRect(5,38,19,56);
    return c.toDataURL().split(',')[1];
  }),'base64');
  let failure=0,wait=false,held,offline=false;
  await p.route('**/api/design/**',async route=>{
    const req=route.request(),url=new URL(req.url()),kind=url.pathname.split('/').pop();
    if(kind==='projects')return route.continue();
    if(kind==='ideas'&&req.method()==='GET')return route.fulfill(offline?{status:503}:{json:{
      chat:{target:'c1',provider:'local',model:'writing'},image:{target:'i1',provider:'illustrator',model:'brush'},
    }});
    const body=req.postDataJSON();
    events.push({kind,body,url:url.search});
    if(kind==='references'&&url.searchParams.has('q')){
      assert.equal(url.searchParams.get('q'),'poster');
      return route.fulfill({json:[{Title:'<img src=x onerror=alert()>',Page:'https://commons.wikimedia.org/wiki/File:Poster.jpg',Img:'https://upload.wikimedia.org/wikipedia/commons/a/a9/poster.jpg'}]});
    }
    if(kind==='ideas'){
      if(wait){held=route;return;}
      if(failure)return route.fulfill({status:failure});
      return route.fulfill({json:{
        title:'<img src=x>',eyebrow:'Concert',subtitle:'Música de nit',detail:'Dissabte 20',
        font:'mono',placement:'right',align:'left',motif:'signal',
        colors:['#1b3133','#effefe','#10ddcf'],illustration:'A woodblock river scene',
      }});
    }
    return route.fulfill({contentType:'image/png',body:bytes});
  });
  const d=p.locator('.design-studio'),b=k=>d.locator(`[data-do="${k}"]`);
  const lab=p.locator('.di-lab'),ui=k=>lab.locator(k);
  const open=async()=>{await b('ideas').click();await lab.waitFor();};
  const idle=()=>p.locator('.di-lab[aria-busy=false]').waitFor();
  const result=()=>ui('.di-hero canvas').evaluate(c=>c.toDataURL());
  await p.evaluate(()=>window.gregalDesign());
  await open();await ui('[data-generate]:enabled').waitFor();
  const first=await result();
  await ui('[data-random]').click();
  assert.notEqual(await result()===first,true);
  await ui('[data-back]').click();assert.ok(await result()===first);
  await ui('#di-brief').fill('Targeta de 9 × 5 cm');
  assert.equal(await ui('#di-format').inputValue(),'brief');
  await ui('[data-random]').click();
  assert.match(await ui('[data-meta]').textContent(),/1063 × 591/);
  await ui('#di-brief').fill('Cartell A4 per a un concert al riu. Dissabte 20');
  await ui('[data-random]').click();
  assert.match(await ui('[data-meta]').textContent(),/2480 × 3508/);
  await ui('[data-back]').click();
  assert.match(await ui('#di-format option:checked').textContent(),/1063 × 591/);
  await ui('[data-forward]').click();
  assert.match(await ui('#di-format option:checked').textContent(),/2480 × 3508/);
  await ui('#di-style').fill('Risografia en blau');
  await ui('[data-di-file]').setInputFiles({name:'private-name.png',mimeType:'image/png',buffer:bytes});
  await ui('.di-source').waitFor();
  assert.equal(await ui('.di-inks i').count(),5);
  await ui('[data-more]').click();
  assert.deepEqual(events,[]);
  await ui('[data-find]').click();
  const search=p.locator('.di-search');
  await search.locator('input').fill('poster');
  await search.locator('form button').click();
  await search.locator('article button:enabled').waitFor();
  assert.equal(await search.locator('article a img').count(),0);
  await search.locator('[data-next]').click();
  await search.locator('article button:enabled').click();
  await ui('.di-source a').waitFor();
  assert.equal(new URLSearchParams(events[2].url).get('page'),'1');
  assert.equal(events.some(e=>e.url.includes('riu')),false);
  await ui('#di-art-mode').selectOption('always');
  await ui('[data-generate]').click();await idle();
  assert.deepEqual(events.map(e=>e.kind),['references','references','references','references','ideas','illustration']);
  const q=events[4].body;
  assert.deepEqual([q.width,q.height],[2480,3508]);
  assert.doesNotMatch(await ui('[role=status]').innerText(),/4/);
  assert.equal(q.style,'Risografia en blau');assert.equal(q.target,'c1');
  assert.equal(q.reference.placement,'left');
  assert.deepEqual(Object.keys(q.reference).sort(),['colors','density','placement']);
  assert.doesNotMatch(JSON.stringify(q),/private-name|https:|base64|data:image/);
  assert.deepEqual(Object.keys(events[5].body).sort(),['prompt','shape','target']);
  assert.equal(events[5].body.prompt,'A woodblock river scene');
  assert.equal(events[5].body.target,'i1');
  assert.equal(await ui('[data-title]').textContent(),'<img src=x>');
  assert.equal(await ui('[data-title] img').count(),0);
  const selected=await result();
  await ui('[data-index="1"]').click();assert.ok(await result()!==selected);
  await ui('[data-index="0"]').click();
  failure=422;
  await ui('[data-generate]').click();await ui('[role=status][data-error]').waitFor();
  assert.ok(await result()===selected);
  wait=true;
  const req=p.waitForRequest(r=>r.method()==='POST'&&r.url().endsWith('/api/design/ideas'));
  await ui('[data-generate]').click();await req;
  await ui('[data-stop]').click();await idle();
  await held.abort().catch(()=>{});
  assert.ok(await result()===selected);
  for(const [width,height] of [[1320,840],[930,690],[390,824],[320,640],[736,363]]){
    await p.setViewportSize({width,height});
    for(const tab of ['brief','results']){
      if(width<761)await ui('button[data-tab='+tab+']').click();
      assert.deepEqual(await lab.evaluate(d=>[d,...d.querySelectorAll('.di-head,.di-body,.di-controls,.di-actions,.di-displays,.di-foot')]
        .filter(el=>el.clientWidth&&el.scrollWidth>el.clientWidth+1).map(el=>el.className)),[]);
    }
  }
  await ui('[data-apply]').click();
  await p.setViewportSize({width:1330,height:840});
  assert.equal(await d.locator('[data-title]').inputValue(),'<img src=x>');
  const [file]=await Promise.all([p.waitForEvent('download'),b('save').click()]);
  const chunks=[];for await(const chunk of await file.createReadStream())chunks.push(chunk);
  const doc=JSON.parse(Buffer.concat(chunks).toString());
  assert.equal(doc.layers.filter(l=>l.kind==='photo').length,1);
  assert.ok(doc.layers.some(l=>l.kind==='text'&&l.text==='Dissabte 20'));
  await b('undo').click();
  await p.waitForFunction(()=>document.querySelector('.design-studio [data-title]').value!=='<img src=x>');
  wait=false;failure=0;
  await open();await ui('#di-brief').fill('Nits al riu');
  await ui('[data-surprise-ai]').click();await idle();
  assert.deepEqual(events.slice(-2).map(e=>e.kind),['ideas','illustration']);
  const idea=events.at(-2).body;
  assert.equal(idea.surprise,true);
  assert.equal(idea.art,'always');
  assert.equal(idea.brief,'Nits al riu');
  await ui('#di-art-mode').selectOption('never');
  await ui('[data-surprise-ai]').click();await idle();
  assert.equal(events.at(-1).kind,'ideas');
  assert.equal(events.at(-1).body.art,'never');
  assert.notEqual(events.at(-1).body.variation,idea.variation);
  await ui('[data-close]').click();
  offline=true;
  await open();await ui('[data-model]').filter({hasText:/./}).waitFor();
  assert.equal(await ui('[data-generate]').isDisabled(),true);
  await ui('#di-format').selectOption('wide');
  await ui('#di-brief').fill('Cartell A4');
  assert.equal(await ui('#di-format').inputValue(),'wide');
  await ui('[data-random]').click();await ui('[data-apply]').click();
  assert.deepEqual(errors,[]);
}

(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await run(await browser.newPage({viewport:{width:1420,height:900}}),Number(process.argv[2]));}
  finally{await browser.close();}
  console.log('OK editable AI designs, private inspiration, Commons, image model, retries, stop, offline and mobile.');
})().catch(err=>{console.error(err);process.exitCode=1;});
