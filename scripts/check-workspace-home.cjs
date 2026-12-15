// node scripts/check-workspace-home.cjs <gregal executable>
// The workspace, model and user profile all belong to this test.
'use strict';
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const cp=require('node:child_process');
const {chromium}=require('playwright');
const {startGregal}=require('./isolated-gregal.cjs');
const source='Fes un cartell en text per al curs de dibuix del dissabte 23 a Can Font. Preu de 19 €. No cal experiència. Dona’m el text i prou.';
const copy='CURS DE DIBUIX\nDissabte 23\nCan Font\n\nPreu: 19 €\nNo cal experiència';
const translation='Write a short invitation to the drawing workshop at Can Font, Saturday 23. Price 19 €. No experience needed.';
const english='Drawing workshop\nSaturday 23\nCan Font\n\nPrice 19 €\nNo experience needed';
function init({cwd,options}){
  fs.mkdirSync(path.join(cwd,'estacions'));
  fs.writeFileSync(path.join(cwd,'estacions','costera.go'),'package estacions\n');
  fs.writeFileSync(path.join(cwd,'informe.md'),'# Dades\n');
  fs.writeFileSync(path.join(cwd,'litoral.json'),'{"port":"Roses"}\n');
  cp.execFileSync('git',['init','-q','-b','main'],options);
  cp.execFileSync('git',['-c','core.autocrlf=false','add','.'],options);
}
async function run(browser,language,theme){
  const ca=language==='ca',last=ca?copy:english;
  const fixture=await startGregal(process.argv[2],{
    init,language,models:['halogen-qwen3.8-flash-next'],
    chat(request,calls){
      assert.ok(!request.tools?.length);
      assert.equal(request.messages.length,calls.length*2);
      assert.ok(JSON.stringify(request.messages).length<2500);
      assert.match(request.messages[0].content,/ready to paste/);
      assert.doesNotMatch(JSON.stringify(request.messages),/WORKING FOLDER|REMEMBER ABOUT|\/(draft|redacta) /);
      if(calls.length===1)return last;
      assert.equal(request.messages[2].content,last);
      return ca?'Taller de dibuix a Can Font · Dissabte 23 de gener · 19 €':'Drawing at Can Font · Saturday 23 January · 19 €';
    }
  });
  const errors=[];
  const p=await browser.newPage({viewport:{width:1420,height:922},colorScheme:theme,locale:ca?'ca-ES':'en-GB',reducedMotion:'reduce'});
  const el=sel=>p.locator(sel);
  const rail=id=>el('#studioSpaces [data-rail='+id+']');
  p.on('pageerror',e=>errors.push(e.message));
  p.on('response',r=>{if(r.status()>=500)errors.push('HTTP '+r.status()+' '+new URL(r.url()).pathname)});
  p.setDefaultTimeout(14000);
  await p.addInitScript(theme=>{if(window===window.top&&location.protocol==='http:')localStorage.setItem('gregal_tema',theme)},theme);
  const stable=()=>p.evaluate(()=>document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))));
  const screenshot=async name=>{
    const dir=process.env.GREGAL_QA_SHOTS;
    if(!dir)return;
    await stable();
    fs.mkdirSync(dir,{recursive:true});
    await p.screenshot({path:path.join(dir,name+'-'+theme+'.png'),animations:'disabled'});
  };
  const fit=async(width,height,selectors)=>{
    await p.setViewportSize({width,height});
    await stable();
    const clipped=await p.evaluate(selectors=>{
      return [...document.querySelectorAll('html,body,'+selectors)].filter(e=>e.clientWidth&&e.scrollWidth-e.clientWidth>3)
      .map(e=>(e.id||e.className||e.tagName)+' '+e.scrollWidth+'/'+e.clientWidth);
    },selectors);
    assert.deepEqual(clipped,[],p.url()+' '+width+'px '+clipped.join(', '));
  };
  try{
    await p.goto(fixture.origin+'/codi/');
    await el('#workspaceFiles [data-space=canvis]').waitFor();
    assert.equal(await p.evaluate(()=>document.documentElement.dataset.theme),theme);
    assert.equal(await p.evaluate(()=>document.documentElement.lang),language);
    assert.equal((await (await p.request.get(fixture.origin+'/api/state')).json()).access,'ask');
    assert.equal(await el('#studioSpaces button').count(),6);
    await screenshot('79-codi');
    for(const w of [320,390,768,1024,1350])await fit(w,w<400?720:830,'#hero,#workspaceMeta,#workspaceFiles,#studioSpaces,#composer');
    await el('#workspaceMeta [data-space=terminal]').click();
    await el('#terminalPage').waitFor();
    await p.goto(fixture.origin+'/codi/');
    await el('#workspaceFiles [data-space=canvis]').click();
    await el('#canvisPage').waitFor();
    await p.goto(fixture.origin+'/codi/');
    await rail('vents').click();
    await p.waitForURL(/\/vents\//);
    await el('.desk-shelf').waitFor();
    await screenshot('80-vents');
    assert.equal(await el('#studioSpaces button').count(),6);
    for(const w of [320,390,676,790,1060,1390])await fit(w,w<400?740:890,'#windWorkspace,.vw-content,.vw-composer,.vw-welcome h1,.vw-welcome p,.desk-shelf,.desk-places');
    await el('.desk-places button').first().click();
    await el('.vw-avui-head').waitFor();
    await screenshot('81-avui');
    await el('.vw-new').click();
    await el('.vw-nav-places .vw-nav-more').click();
    await el('.vw-crew-more button').nth(1).click();
    await el('#collectiveOk').click();
    await el('#collectiveDialog').waitFor({state:'hidden'});
    await el('.vw-new').click();
    await el('.desk-places button').last().click();
    await el('#docsPanel').waitFor();
    await el('#docsClose').click();
    await rail('news').click();
    await el('dialog.nw[open]').waitFor();
    await p.keyboard.press('Escape');
    await el('dialog.nw[open]').waitFor({state:'hidden'});
    await el('.desk-design').click();
    await el('.design-studio [data-do=close]').click();
    assert.equal(fixture.calls.length,0);
    await el('.vd-prompt').click();
    const input=el('.vw-composer textarea:visible').first();
    assert.equal(await input.inputValue(),ca?'/redacta ':'/draft ');
    if(ca)await input.fill(source);
    else await input.pressSequentially(translation);
    await el('.vw-send').click();
    const card=el('.vw-draft').last();
    await card.locator('.vd-tools').waitFor();
    assert.equal(await card.locator('.vw-message-text').innerText(),last);
    await screenshot('82-vents-text');
    await card.locator('.vd-tools button').nth(1).click();
    await el('.dp-chooser').waitFor();
    await screenshot('83-vents-poster');
    const samples=el('.dp-samples button');
    assert.equal(await samples.count(),5);
    for(let i=0;i<5;i++){
      await samples.nth(i).click();
      assert.equal(await samples.nth(i).getAttribute('aria-pressed'),'true');
    }
    await samples.nth(2).click();
    const sizes=[320,375,700,780,1080,1390];
    for(const width of sizes){
      await fit(width,width<400?750:900,'.dp-chooser,.dp-body,.dp-edit,.dp-samples,.dp-bar');
      if(width===375)await screenshot('84-poster-mobil');
    }
    await el('.dp-title').fill(ca?'Dibuix del natural':'Life drawing');
    await el('.dp-apply').click();
    const studio=el('.design-studio');
    await studio.locator('[data-title]').waitFor();
    assert.equal(await studio.locator('[data-title]').inputValue(),ca?'Dibuix del natural':'Life drawing');
    assert.match(await studio.locator('.ds-layers').innerText(),/Can Font/);
    await screenshot('85-vents-estudi');
    await studio.locator('[data-do=undo]').click();
    assert.equal(await studio.locator('[data-title]').inputValue(),'Cap de Creus');
    await studio.locator('[data-do=close]').click();
    await card.locator('.vd-tools button').last().click();
    const task=await el('.pr-objective').inputValue();
    assert.ok(task.includes(ca?source:translation));
    assert.ok(task.includes(last));
    assert.equal(await el('.pr-form [data-scope=draft]').getAttribute('aria-pressed'),'true');
    await el('.pr-close').click();
    await card.locator('.vd-tools button').first().click();
    await el('#docsPanel .ProseMirror').waitFor();
    assert.equal(await el('#docsPanel .ProseMirror').innerText(),last);
    await el('#docsClose').click();
    assert.equal(fixture.calls.length,1);
    await input.fill(ca?'Més breu.':'Shorter please.');
    await el('.vw-send').click();
    await el('.vw-draft').nth(1).waitFor();
    assert.match(await card.locator('.vd-tools p').innerText(),/gener|January/);
    for(const w of [320,390,620,890,1360]){
      await fit(w,w<400?740:884,'.vw-composer,.vw-content,.vw-message,.vd-tools,.vw-messages,.vw-draft>div');
      if(w===390)await screenshot('86-vents-cel');
    }
    await el('.vw-new').click();
    await el('.vw-thread-row .vw-thread').first().click();
    await el('.vw-draft').nth(1).waitFor();
    assert.equal(fixture.calls.length,2);
    assert.deepEqual(fixture.faults,[]);
    assert.deepEqual(errors,[]);
    console.log('OK',language,theme,'project, changes, terminal, six spaces, day, draft routing, posters, docs, review and reload');
  }catch(e){await screenshot('home-error').catch(()=>{});console.error(fixture.faults);throw e}
  finally{await p.close();await fixture.dispose()}
}
(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{
    await run(browser,'ca','light');
    await run(browser,'en','dark');
  }finally{await browser.close()}
})().catch(err=>{console.error(err);process.exitCode=1;});
