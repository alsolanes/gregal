const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,base,loc,paper,press,api,status,viewport,overflow,clean,file,errors})=>{
  const d=await api('/api/docs?scope=mine','POST',{title:'Tramuntana',kind:'doc',md:'# Tramuntana\n\nPrimera pàgina.\n\n[pagebreak]\n\nSegona pàgina.'});
  const id=d.id;
  clean.push(id);
  const get=()=>api(`/api/docs/${id}?scope=mine`);
  await p.evaluate(id=>window.gregalDocs.open(id,'mine',false,{studio:true}),id);
  await paper.locator('h1').waitFor();
  const other=await p.context().newPage();
  other.setDefaultTimeout(7500);
  other.on('pageerror',err=>errors.push(err.stack||err.message));
  let extraReads=0;
  other.on('request',req=>{
    if(new URL(req.url()).pathname===`/api/docs/${id}`&&req.method()==='GET')extraReads++;
  });
  await other.goto(new URL('/app/doc/'+id+'?scope=mine&lang=ca',base).href);
  await other.locator('.ProseMirror h1').waitFor();
  assert.equal(await other.title(),'Tramuntana · Gregal');
  assert.equal(extraReads,0);
  const dlg=loc('.gp-dialog'),preview=loc('.gp-preview');
  await loc('#docsFile').click();
  await loc('#docsFileMenu').getByText(/Configuració de pàgina/).click();
  await dlg.waitFor();
  const ctl=name=>dlg.locator(`[name="${name}"]`);
  await ctl('size').selectOption('A5');
  await ctl('direction').selectOption('landscape');
  await ctl('header').fill('Reunió «Nord» & Grup');
  await ctl('footer').fill('Equip <Mar>');
  await ctl('numbered').check();
  await ctl('spacing').selectOption('150');
  await ctl('top').fill('8');
  assert.ok(await dlg.locator('.gp-apply').isDisabled());
  await ctl('top').fill('17');
  await ctl('left').fill('18');
  assert.ok(await dlg.locator('.gp-apply').isEnabled());
  for(const w of [1200,820,685,660,390,320]){
    await viewport(w,735);
    const rect=await preview.boundingBox();
    assert.ok(rect.width>120&&Math.abs(rect.width/rect.height-210/148)<0.02);
    assert.ok(await dlg.evaluate(n=>n.scrollWidth<=n.clientWidth+1));
  }
  await viewport(1440);
  await dlg.locator('.gp-apply').click();
  await other.locator('.gp-paper[data-gp-header]').waitFor();
  assert.equal(await other.locator('.gp-paper').getAttribute('data-gp-header'),'Reunió «Nord» & Grup');
  assert.equal((await get()).paper.spacing,150);
  for(const ext of ['docx','odt']){
    const data=await file(ext);
    assert.equal(data.subarray(0,2).toString(),'PK');
  }
  await p.evaluate(()=>{window.capturePrint=true;});
  await press('Control+p');
  await p.waitForFunction(()=>window.printHTML);
  const scene=await p.evaluate(()=>window.printHTML);
  assert.match(scene,/size:210mm 148mm/);
  assert.match(scene,/counter\(pages\)/);
  assert.ok(!scene.includes('contenteditable="true"'));
  const check=await p.context().newPage();
  await check.setContent(scene.replace('<head>',`<head><base href="${base}">`));
  const pdf=await check.pdf({printBackground:true,preferCSSPageSize:true,path:process.env.GREGAL_TEST_PRINT_PDF||undefined});
  assert.equal(pdf.subarray(0,4).toString(),'%PDF');
  assert.equal((pdf.toString('latin1').match(/\/Type\s*\/Page\b/g)||[]).length,2);
  await check.close();
  // One stale layout must never replace a newer setup silently.
  await loc('.gp-entry').click();
  await other.locator('.gp-entry').click();
  await other.locator('.gp-dialog [name="footer"]').fill('Equip de tarda');
  await other.locator('.gp-apply').click();
  await loc('.gp-paper[data-gp-footer^="Equip de tarda"]').waitFor();
  await dlg.locator('.gp-apply').click();
  await dlg.locator('[role=alert]').getByText(/canvis nous/i).waitFor();
  await press('Escape');
  assert.equal((await get()).paper.footer,'Equip de tarda');
  await loc('.gp-entry').click();
  await dlg.getByRole('button',{name:'Valors del tema'}).click();
  await other.locator('.gp-paper').waitFor({state:'detached'});
  assert.equal((await get()).paper,undefined);
  await status();await overflow();
  await other.close();
},'standalone window, live page setup, print to PDF, exports, stale settings, responsive preview')
  .catch(e=>{console.error(e);process.exitCode=1;});
