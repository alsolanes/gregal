'use strict';
const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,loc,paper,press,api,status,viewport,overflow,clean,bytes,getID,file})=>{
  const data=await p.evaluateHandle(()=>{
    const d=new DataTransfer();
    for(const [name,text] of [['Cala Llevant.md','# Un títol\n\nText de prova'],['Inventari.csv','Lloc,Import\nLlevant,76'],['Pla.odt','bad data'],['Prova.exe','test']]){
      d.items.add(new File([text],name,{type:'application/octet-stream'}));
    }
    return d;
  });
  const drag=ev=>loc('.gd-library').dispatchEvent(ev,{dataTransfer:data});
  const modal=loc('dialog.gd-files[open]');
  const names=[];
  p.on('response',async r=>{
    if(r.url().includes('/api/docs/import?')){
      names.push(new URL(r.url()).searchParams.get('filename'));
      if(r.ok())clean.push((await r.json()).id);
    }
  });
  await drag('dragenter');await drag('dragover');
  assert.equal(await p.locator('#docsPanel.gf-over').count(),1);
  await drag('drop');
  await modal.waitFor();
  assert.equal(await modal.locator('input:checked').count(),3);
  assert.equal(await modal.locator('input:disabled').count(),1);
  assert.deepEqual(names,[]);
  for(const w of [1200,650,390,320]){await viewport(w,620);await overflow();}
  await press('Escape');
  await modal.waitFor({state:'hidden'});
  assert.deepEqual(names,[]);
  await drag('drop');
  await modal.locator('input').nth(2).uncheck();
  await modal.locator('.gf-actions button').click();
  await modal.waitFor({state:'hidden'});
  await loc('.gf-status').filter({hasText:'2'}).waitFor();
  assert.deepEqual(names,['Cala Llevant.md','Inventari.csv']);
  for(const id of clean){
    const d=await api('/api/docs/'+id+'?scope=mine');
    assert.ok(['sheet','doc'].includes(d.kind));
  }
  await viewport(1440);
  const [picked]=await Promise.all([p.waitForEvent('filechooser'),press('Control+o')]);
  assert.ok(picked.isMultiple());
  await picked.setFiles([
    {name:'Acta.txt',mimeType:'text/plain',buffer:Buffer.from('Consell escolar')},
    {name:'Incomplet.docx',mimeType:'application/octet-stream',buffer:Buffer.from('corrupt')},
  ]);
  await modal.locator('.gf-actions button').click();
  await modal.locator('.gf-file[data-failed]').waitFor();
  assert.equal(await modal.locator('.gf-file[data-success]').count(),1);
  await modal.locator('.gf-actions button').click();
  await paper.getByText('Consell escolar').waitFor();
  const id=await getID();
  assert.ok(clean.includes(id));assert.equal(clean.length,3);
  await paper.click();await press('End');await p.keyboard.insertText(' de Llevant');
  await press('Control+Shift+s');
  await modal.waitFor();
  assert.equal(await modal.locator('[data-format]').count(),5);
  for(const w of [1250,520,320]){await viewport(w,560);await overflow();}
  const [download]=await Promise.all([p.waitForEvent('download'),modal.locator('[data-format=txt]').click()]);
  assert.equal(download.suggestedFilename(),'Acta.txt');
  assert.match((await bytes(download)).toString(),/Consell escolar de Llevant/);
  await status();await viewport(1350);
  const word=await file('docx');
  assert.equal(word.toString('hex',0,4),'504b0304');
  const [picker]=await Promise.all([p.waitForEvent('filechooser'),press('Control+o')]);
  await picker.setFiles({name:'Final.docx',mimeType:'application/octet-stream',buffer:word});
  await paper.getByText('Consell escolar de Llevant').waitFor();
  await p.waitForFunction(()=>document.querySelector('#docsDownload')?.href.includes('Final'));
  assert.ok(clean.includes(await getID()));
  assert.equal(clean.length,4);
  await loc('#docsClose').click();
  await data.dispose();
},'drop, multiple import, per-file failures, review, Ctrl+O, Ctrl+Shift+S, latest edits and DOCX round trip')
.catch(err=>{console.error(err);process.exitCode=1;});
