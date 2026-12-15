// Use a brand new workbook to exercise grouping and both editable file types.
const assert=require('node:assert/strict');
const path=require('node:path');
const fs=require('node:fs');

require('./docs-check.cjs')(async({p,loc,api,status,viewport,overflow,clean,getID,file})=>{
  const folder=process.env.GREGAL_QA_SHOTS;
  const shot=async label=>{if(folder)await p.screenshot({path:path.resolve(folder,'summary-'+label+'.png'),animations:'disabled'});};
  const command=k=>loc(`[data-sx="${k}"]`);
  const grid=loc('.sheet-grid'),dlg=loc('dialog.sx-summary[open]');
  const fresh=await api('/api/docs?scope=mine','POST',{kind:'sheet',title:'Entrades per concert'});
  await p.evaluate(id=>window.gregalDocs.open(id,'mine',true,{studio:true}),fresh.id);
  await grid.waitFor();
  const id=await getID();clean.push(id);
  const read=async(id2=id)=>(await api('/api/docs/'+id2+'?scope=mine')).blocks[0];
  const data='Municipi\tMes\tEntrades\nGirona\tMaig\t210\nPalamós\tMaig\t122\nGirona\tJuny\t155\nPalamós\tJuny\t138\nGirona\tJuny\t55\nFigueres\tJuny\t170';
  await grid.evaluate((el,text)=>{
    const clipboardData=new DataTransfer();
    clipboardData.setData('text/plain',text);
    el.dispatchEvent(new ClipboardEvent('paste',{bubbles:true,cancelable:true,clipboardData}));
  },data);
  await loc('[data-cell=C7]').filter({hasText:'170'}).waitFor();
  await status();
  await command('summary').click();
  const select=dlg.locator('select'),check=dlg.locator('[type=checkbox]');
  await dlg.locator('input').first().fill('A1:C7');
  await select.nth(1).selectOption('1');
  await select.nth(2).selectOption('AVERAGE');
  assert.equal(await dlg.locator('td').nth(1).textContent(),'105');
  await select.nth(2).selectOption('COUNT');
  assert.equal(await dlg.locator('td').nth(1).textContent(),'2');
  await select.nth(2).selectOption('SUM');
  await check.nth(1).check();
  await shot('desktop');
  await viewport(375,780);await overflow();await shot('phone');
  assert.ok(await dlg.evaluate(el=>el.clientWidth>=el.scrollWidth-1));
  await viewport(1370);
  await dlg.locator('[type=submit]').click();
  await dlg.waitFor({state:'hidden'});await status();
  const b=await read();
  assert.equal(b.cells.A9,'Municipi');
  assert.equal(b.values.B10,'210');assert.equal(b.values.C10,'210');
  assert.equal(b.values.B12,'0');assert.equal(b.charts[0].range,'A9:C12');
  assert.match(b.cells.C10,/^=SUMIFS\(/);
  await loc('[data-cell=C4]').click();
  await loc('.sheet-formula').fill('175');
  await loc('.sheet-formula').press('Enter');await status();
  await loc('[data-cell=C10]').filter({hasText:'230'}).waitFor();
  await shot('sheet');
  for(const ext of ['xlsx','ods']){
    const bytes=await file(ext);
    if(folder)fs.writeFileSync(path.resolve(folder,'resum.'+ext),bytes);
    const copy=await p.evaluate(async({data,ext})=>{
      const body=Uint8Array.from(atob(data),c=>c.charCodeAt(0));
      const r=await window.gregal.api('/api/docs/import?scope=mine&filename=Resum.'+ext,{method:'POST',body});
      return r.json();
    },{data:bytes.toString('base64'),ext});
    assert.ok(copy.id,copy.error);clean.push(copy.id);
    const actual=await read(copy.id);
    assert.equal(actual.values.C10,'230',ext);
    assert.match(actual.cells.C10,/^=SUMIFS\(/);
    assert.equal(actual.charts[0].range,'A9:C12');
  }
  await command('undo').click();await status();
  assert.equal((await read()).values.C10,'210');
  await command('undo').click();await status();
  const original=await read();
  assert.ok(!original.cells.A9&&!original.charts?.length);
  assert.equal(original.cells.C7,'170');
},'summary formulas, chart, edits, XLSX/ODS, mobile and undo')
