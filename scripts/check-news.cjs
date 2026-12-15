// Live RSS smoke test on an empty isolated server. The only search term sent
// to the external feeds is "Girona". Never run on an existing personal desk.
const {chromium}=require('playwright');
const assert=require('node:assert/strict');

async function check(p,port){
  const origin=`http://127.0.0.1:${port}`;
  const errors=[],posts=[],external=[];
  p.on('pageerror',err=>errors.push(err.message));
  p.on('request',req=>{
    if(req.method()==='POST')posts.push(new URL(req.url()).pathname);
    if(/^https?:/.test(req.url())&&!req.url().startsWith(origin))external.push(req.url());
  });
  p.setDefaultTimeout(7500);
  await p.setViewportSize({width:1450,height:950});
  await p.goto(origin+'/codi/');
  await p.waitForFunction(()=>window.gregalNews&&window.gregal?.api&&window.gregalDocs);
  const api=(url,body,method=body?'POST':'GET')=>p.evaluate(async({url,method,body})=>{
    const r=await window.gregal.api(url,{method,headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});
    if(!r.ok)throw Error(r.status+' '+(await r.text()).slice(0,200));
    return r.json();
  },{url,method,body});
  const news=body=>api('/api/news',body);
  const initial=await news();
  assert.ok((await api('/api/persistent')).workspace.includes('Tramuntana'),'use a QA workspace');
  assert.equal(initial.sections.length+initial.saved.length,0,'use an empty QA profile');
  const panel=p.locator('dialog.nw[open]'),edit=p.locator('dialog.nw-edit[open]'),lead=panel.locator('.nw-lead');
  const viewport=async(width,height=900)=>{
    await p.setViewportSize({width,height});
    await p.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
    for(const d of [panel,edit])if(await d.count()){
      const clipped=await d.evaluate(n=>[n,...n.querySelectorAll('.nw-top,.nw-section,.nw-controls,.nw-form,.nw-inner,.nw-edit-bottom,.nw-story-title')].filter(el=>el.clientWidth&&el.scrollWidth>el.clientWidth+3).map(el=>el.className+' '+el.scrollWidth+'/'+el.clientWidth));
      assert.deepEqual(clipped,[]);
    }
  };
  const clean=[];
  try{
    await p.locator('#in').fill('Crea una secció de notícies sobre Girona');
    await p.locator('#send').click();
    await edit.waitFor();
    assert.equal(await edit.locator('input').first().inputValue(),'Girona');
    assert.equal((await news()).sections.length,0);
    await edit.locator('select').first().selectOption('local');
    assert.match(await edit.locator('.nw-privacy').textContent(),/VilaWeb/);
    await edit.locator('select').first().selectOption('ca');
    await edit.locator('select').nth(1).selectOption('15');
    await edit.locator('select').last().selectOption('city');
    await viewport(320,676);await viewport(1450);
    const outside=external.length;
    await edit.locator('[type=submit]').click();
    await lead.locator('h2 a').waitFor({timeout:30000});
    const detail=await news(),sec=detail.sections[0];
    assert.equal(sec.term,'Girona');assert.equal(sec.minutes,15);
    assert.ok(sec.articles.length>=2&&sec.updated&&sec.next>sec.updated);
    assert.ok(sec.articles.every(a=>a.source&&a.published&&a.url.startsWith('http')));
    assert.equal(await panel.locator('.nw-cover img').count(),0);
    assert.equal(await lead.locator('.nw-illustration svg').count(),1);
    assert.equal(external.length,outside,'no remote photo request by default');
    const before=await lead.locator('h2').textContent();
    assert.match(before,/girona/i);
    assert.equal(await lead.getByRole('link').getAttribute('rel'),'noopener noreferrer');
    const response=p.waitForResponse(r=>r.url().includes('/api/news')&&r.request().method()==='GET'&&r.status()===304);
    await p.evaluate(()=>document.dispatchEvent(new Event('visibilitychange')));
    await response;
    const search=panel.locator('.nw-search input');
    await search.fill('xqz-no-news-485718');
    await panel.locator('.nw-blank button').filter({hasText:'Segueix'}).waitFor();
    await search.fill('');
    await lead.locator('.nw-save').click();
    await lead.locator('.nw-save[aria-pressed=true]').waitFor();
    await lead.locator('.nw-read').click();
    await lead.locator('.nw-read[aria-pressed=true]').waitFor();
    await panel.locator('.nw-filter').click();
    assert.notEqual(await lead.locator('h2').textContent(),before);
    await panel.locator('.nw-filter').click();
    await panel.getByRole('button',{name:'Posa en pausa les actualitzacions'}).click();
    await panel.getByRole('button',{name:'Reprèn les actualitzacions'}).waitFor();
    for(const w of [1280,950,735,620,450,390,320])await viewport(w);
    await viewport(1420);
    await panel.locator('.nw-to-docs').click();
    await edit.locator('.nw-digest-list').waitFor();
    await edit.getByRole('button',{name:'Treu la selecció'}).click();
    assert.ok(await edit.locator('[type=submit]').isDisabled());
    await edit.locator('.nw-pick-story').first().click();
    await edit.locator('.nw-pick-story').nth(1).click();
    assert.ok((await edit.locator('.nw-count').textContent()).startsWith('2 /'));
    await viewport(320,720);await viewport(1420);
    const creation=p.waitForResponse(r=>new URL(r.url()).pathname==='/api/docs'&&r.request().method()==='POST');
    await edit.locator('[type=submit]').click();
    const d=await (await creation).json();
    assert.ok(d.id);clean.push(d.id);
    const paper=p.locator('#docsPanel .ProseMirror');
    await paper.locator('h2').first().waitFor();
    assert.equal(await paper.locator('h2').count(),2);
    assert.equal(await paper.locator('a').count(),2);
    assert.equal(await paper.locator('h2').first().textContent(),before);
    assert.equal(await paper.locator('a').first().textContent(),sec.articles[0].source);
    assert.equal(await paper.locator('a').first().getAttribute('href'),sec.articles[0].url.replaceAll('(','%28').replaceAll(')','%29'));
    await p.locator('#docsClose').click();
    await p.locator('#studioSpaces [data-rail=news]').click();
    await panel.locator('.nw-tab').filter({hasText:'Girona'}).click();
    const button=panel.getByRole('button',{name:'Reprèn les actualitzacions'});
    await button.click();
    await panel.getByRole('button',{name:'Posa en pausa les actualitzacions'}).waitFor();
    await panel.getByRole('button',{name:'Edita la secció'}).click();
    await edit.locator('select').nth(1).selectOption('180');
    await edit.locator('[type=submit]').click();
    await panel.locator('.nw-context').filter({hasText:'3 h'}).waitFor();
    await panel.getByRole('button',{name:'Edita la secció'}).click();
    await edit.locator('.nw-remove').click();
    await edit.getByRole('button',{name:'Confirma que vols eliminar-la'}).click();
    await edit.waitFor({state:'hidden'});
    await panel.locator('.nw-library').click();
    await lead.locator('.nw-read[aria-pressed=true]').waitFor();
    await lead.locator('.nw-read').click();
    await lead.locator('.nw-read[aria-pressed=false]').waitFor();
    await lead.locator('.nw-save').click();
    await panel.locator('.nw-blank').waitFor();
    const empty=await news();
    assert.equal(empty.sections.length+empty.saved.length,0);
    assert.deepEqual(posts.filter(path=>/\/(ask|chat|run|send)$/.test(path)),[]);
    assert.deepEqual(errors,[]);
    console.log('News OK · '+sec.articles.length+' RSS links · interval, privacy, 304, read, save, pause, edit, docs, 320–1450');
  }finally{
    if(errors.length)console.error(errors);
    for(const id of clean)await api('/api/docs/'+id+'?scope=mine',null,'DELETE').catch(()=>{});
    let desk=await news();
    for(const s of desk.sections){
      if(s.term!=='Girona')continue;
      desk=await news({action:'pause',id:s.id});
      desk=await news({action:'remove',id:s.id,revision:desk.revision});
    }
    for(const a of desk.saved)await news({action:'unsave',article:a.id});
  }
}
(async()=>{
  const port=Number(process.argv[2]);
  assert.ok(port>0&&port<65536,'use an isolated server port');
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await check(await browser.newPage(),port);}finally{await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
