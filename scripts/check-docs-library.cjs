'use strict';
// A fresh local profile and seventy throwaway documents.
const assert=require('node:assert/strict');
const fs=require('node:fs');
const path=require('node:path');
const {chromium}=require('playwright');
const {startGregal}=require('./isolated-gregal.cjs');
async function test(browser){
  const server=await startGregal(process.argv[2],{language:'ca',models:['halogen-qwen3.8-flash-next']});
  const p=await browser.newPage({viewport:{width:1450,height:910},locale:'ca-ES',colorScheme:'light',reducedMotion:'reduce'});
  const el=sel=>p.locator(sel),errors=[];
  p.setDefaultTimeout(10500);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('response',r=>{if(r.status()>=500)errors.push('HTTP '+r.status()+' '+new URL(r.url()).pathname)});
  const stable=()=>p.evaluate(()=>document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r)))));
  const shot=async name=>{
    const dir=process.env.GREGAL_QA_SHOTS;
    if(!dir)return;
    await stable();
    fs.mkdirSync(dir,{recursive:true});
    await p.screenshot({path:path.join(dir,name+'.png'),animations:'disabled'});
  };
  const fit=async(width,height=815)=>{
    await p.setViewportSize({width,height});await stable();
    const clipped=await p.evaluate(()=>Array.from(document.querySelectorAll('body,#docsPanel,#docsPanel>header,.gl-library,.gl-contents,.gl-filters,.gl-file,.gl-box,.gl-prompt,.gl-top,.gl-tools,.gl-rows')).filter(n=>n.clientWidth&&n.scrollWidth>n.clientWidth+3).map(n=>n.className||n.tagName));
    assert.deepEqual(clipped,[],'clipped '+width+' '+clipped);
  };
  const btn=(name,root=p)=>root.getByRole('button',{name,exact:true});
  const dlg=el('.gl-library[open]'),ask=el('.gl-prompt[open]');
  const row=title=>dlg.locator('.gl-file').filter({hasText:title});
  const nav=name=>dlg.locator('[data-folder="'+name+'"]');
  const query=el('.gl-find input');
  const settled=()=>el('.gl-library[open]:not([aria-busy])').waitFor();
  const api=(url,body,method)=>p.evaluate(async({url,body,method})=>{
    const r=await window.gregal.api(url,{method:method||(body?'POST':'GET'),headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});
    if(!r.ok)throw Error('HTTP '+r.status+' '+url);
    return r.json();
  },{url,body,method});
  try{
    await p.addInitScript(()=>{if(window===window.top&&location.protocol==='http:')localStorage.setItem('gregal_tema','light');});
    await p.goto(server.origin+'/codi/');
    await p.waitForFunction(()=>window.gregalDocs&&window.gregal?.api&&window.gregalDocWorkspace);
    const docs=await p.evaluate(async()=>{
      const out=[];
      const docs=[['doc','Programa del cicle de cinema'],['sheet','Pressupost de producció'],['deck','Balanç de tardor'],['doc','Assemblea del barri'],['sheet','Inscripcions als tallers'],['deck','Festival de la llum'],['doc','Guia de voluntariat'],['doc','Acta · Plaça del Mercat']];
      for(let i=0;i<70;i++){
        const [kind,title]=docs[i-62]||['doc','Reunió de seguiment '+(i+1)];
        const r=await window.gregal.api('/api/docs?scope=mine',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({title,kind,...(kind==='doc'?{md:'Calendari de gener'}:{})})});
        if(!r.ok)throw Error('fixture '+r.status);
        out.push(await r.json());
      }
      return out;
    });
    const target=docs.at(-1),url='/api/docs/'+target.id;
    await api('/api/docs',{title:'Prova del projecte',kind:'doc'});
    await btn('Docs',el('#studioSpaces')).click();
    await el('.gd-library').waitFor();
    assert.equal(await el('.ds-recent [data-open]').count(),8);
    await shot('89-docs-inici');
    await el('#docsLibrary').click();await settled();
    assert.equal(await dlg.locator('.gl-file').count(),60);
    await btn('Mostra’n més',dlg).click();
    assert.equal(await dlg.locator('.gl-file').count(),70);
    await query.fill('placa acta');
    assert.equal(await dlg.locator('.gl-file').count(),1);
    await row('Plaça').locator('.gl-star').click();await settled();
    await nav('star').click();assert.equal(await dlg.locator('.gl-file').count(),1);
    await nav('all').click();
    for(const text of ['Plaça','voluntariat'])await row(text).locator('input').check();
    await btn('Mou',dlg).click();await ask.waitFor();
    await btn('Nova carpeta',ask).click();
    await ask.locator('input').fill('Pla de barri');await btn('Crea',ask).click();
    await settled();assert.equal(await dlg.locator('.gl-file').count(),2);
    await btn('Canvia el nom de la carpeta',dlg).click();await ask.locator('input').fill('Associació veïnal');
    await btn('Desa',ask).click();await settled();
    await nav('all').click();
    await row('Pressupost').locator('input').check();
    await btn('Nova carpeta',dlg).click();
    await ask.locator('input').fill('Producció');await btn('Crea',ask).click();await settled();
    await nav('all').click();
    await row('Festival').dragTo(btn('Producció 1',dlg));await settled();
    const book=await api('/api/docs/library?scope=mine');
    assert.equal(book.files[docs.at(-3).id].folder,book.folders[1].id);
    assert.ok(book.files[target.id].starred);
    assert.equal((await api(url+'?scope=mine')).version,target.version);
    await row('Festival').locator('.gl-star').click();await settled();
    await nav('all').click();
    await p.mouse.move(16,21);await shot('90-docs-biblioteca');
    for(const w of [1200,900,850,728,720,540,390,320]){await fit(w);}
    await shot('91-docs-biblioteca-mobil');
    await fit(390);
    const remove=()=>btn('Mou '+target.title+' a la paperera',dlg).click();
    await remove();
    await ask.waitFor();await fit(320);await btn('Cancel·la',ask).click();
    await fit(390);await remove();
    await btn('Mou a la paperera',ask).click();await settled();
    assert.equal(await row('Plaça').count(),0);
    await nav('bin').click();assert.equal(await row('Plaça').count(),1);
    await fit(320);
    await btn('Recupera '+target.title,dlg).click();await settled();
    const restored=await api(url+'?scope=mine');
    assert.equal(restored.version,target.version+2);assert.equal(restored.blocks[0].md,'Calendari de gener');
    await nav('star').click();await row('Plaça').waitFor();
    await fit(1350);
    await dlg.locator('.gl-top select').selectOption({value:''});
    await settled();assert.equal(await dlg.locator('.gl-file').count(),1);
    assert.ok(await row('Prova del projecte').isVisible());
    assert.equal(await dlg.locator('.gl-folders button').count(),0);
    await dlg.locator('.gl-top select').selectOption('mine');await settled();
    const meta=await api('/api/docs/library?scope=mine');
    await api('/api/docs/library?scope=mine',{op:'create',name:'Canvi extern',base_revision:meta.revision});
    await row('Plaça').locator('.gl-star').click();await settled();
    await dlg.locator('.gl-message.gl-error').waitFor();
    await btn('Canvi extern 0',dlg).waitFor();
    assert.equal(await row('Plaça').locator('.gl-star').getAttribute('aria-pressed'),'true');
    await btn('Producció 2',dlg).click();
    await btn('Elimina la carpeta',dlg).click();await btn('Elimina',ask).click();await settled();
    await nav('none').click();await row('Festival').waitFor();
    await nav('all').click();await row('Plaça').locator('.gl-name').click();
    await el('#docsPanel .ProseMirror').getByText('Calendari de gener').waitFor();
    assert.equal(server.calls.length,0);assert.deepEqual(errors,[]);
    console.log('Library OK · 70 personal + project, search, folders, drag, favorites, conflict, restore, mobile');
  }catch(e){await shot('library-error').catch(()=>{});console.error(errors);throw e;}
  finally{await p.close();await server.dispose();}
}
(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await test(browser);}
  finally{await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
