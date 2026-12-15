// Usage: node scripts/check-docs-sheet.cjs <isolated Gregal port>
const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,loc,press,api,status,viewport,overflow,clean,bytes})=>{
  const grid=loc('.sheet-grid'),bar=loc('.sheet-formula'),addr=loc('.sx-address');
  const dialog=loc('dialog.sx-popup[open]');
  const command=k=>loc(`[data-sx="${k}"]`);
  const cell=key=>loc(`[data-cell="${key}"]`);
  const waitCell=(key,part)=>cell(key).filter({hasText:part}).waitFor();
  const choose=async range=>{
    await addr.fill(range);await addr.press('Enter');
    await p.waitForFunction(range=>document.activeElement?.classList.contains('sheet-grid')&&document.querySelector('.sx-address')?.value===range,range);
  };
  const submit=async()=>{
    await dialog.locator('[type="submit"]').click();await dialog.waitFor({state:'hidden'});await status();
  };
  const set=async(key,value)=>{
    await choose(key);await bar.fill(value);await bar.press('Enter');await status();
  };
  const clip=(type,text)=>grid.evaluate((el,{type,text})=>{
    if(text!==undefined||type==='copy'||type==='cut')window.mockClip=new DataTransfer();
    if(text!==undefined)window.mockClip.setData('text/plain',text);
    const e=new ClipboardEvent(type,{bubbles:true,cancelable:true,clipboardData:window.mockClip});
    el.dispatchEvent(e);
    if(!e.defaultPrevented)throw Error('clipboard ignored');
    return window.mockClip.getData('text/plain');
  },{type,text});
  const initial=await api('/api/docs?scope=mine','POST',{kind:'sheet',title:'QA · Ports'});
  clean.push(initial.id);
  const base='/api/docs/'+initial.id;
  const get=async()=>api(base+'?scope=mine');
  const before=await get();
  const first=before.blocks[0];
  const cells={A1:'Port',B1:'Cost',C1:'Equip',D1:'Preu final',
    A2:'El Port',B2:'250',C2:'Blau',A3:'Roses',B3:'75',C3:'Verd',
    A4:'Port de la Selva',B4:'100',C4:'Blau',A5:'Portbou',B5:'32',C5:'Groc',A6:'Pals',B6:'150',C6:'Vermell'};
  for(let i=2;i<=6;i++)cells['D'+i]=`=B${i}*2`;
  await api(base+'/blocks/'+first.id+'?scope=mine','PUT',{base_version:first.version,cells,frozen:true,
    charts:[{type:'column',title:'Cost dels ports',range:'A1:B6'}]});
  await p.evaluate(id=>window.gregalDocs.open(id,'mine',true,{studio:true}),initial.id);
  await grid.waitFor();
  await waitCell('D3','150');
  const loaded=await get(),summary=loc('.sx-filter-line');
  await choose('A1:D6');
  await press('Control+Shift+L');
  const rule=dialog.locator('.sx-rule');
  await rule.first().locator('input').fill('Port');
  await dialog.getByText('＋ Condició').click();
  await rule.last().locator('select').first().selectOption('1');
  await rule.last().locator('select').last().selectOption('ge');
  await rule.last().locator('input').fill('100');
  await dialog.locator('output').filter({hasText:'2 de 5 files'}).waitFor();
  for(const w of [390,320,1260]){
    await viewport(w);assert.ok(await dialog.evaluate(d=>d.scrollWidth<=d.clientWidth+1));
  }
  await submit();
  await summary.filter({hasText:'2 de 5 files'}).waitFor();
  assert.ok(await cell('C3').isHidden());
  assert.equal((await get()).version,loaded.version);
  await choose('C2');await press('ArrowDown');assert.equal(await addr.inputValue(),'C4');
  await press('ArrowUp');assert.equal(await addr.inputValue(),'C2');
  await choose('B2:B4');
  assert.match(await loc('.sx-stats').textContent(),/Suma 350/);
  assert.equal(await clip('copy'),'250\n100');
  const [dl]=await Promise.all([p.waitForEvent('download'),summary.getByText('↓ CSV').click()]);
  const csv=(await bytes(dl)).toString();
  assert.match(csv,/Port de la Selva,100,Blau,200/);
  assert.doesNotMatch(csv,/Roses|Portbou|Pals/);
  assert.doesNotMatch(await loc('.sx-charts').textContent(),/Roses|Portbou|Pals/);
  await press('Control+p');
  await p.waitForFunction(()=>window.printJobs.length);
  const print=await p.evaluate(()=>window.printJobs[0].text);
  assert.match(print,/Port de la Selva/);
  assert.doesNotMatch(print,/Roses|Portbou|Pals/);
  await choose('B2:C4');await loc('.sx-tools select').last().selectOption('print');
  await p.waitForFunction(()=>window.printJobs.length===2);
  const clipped=await p.evaluate(()=>window.printJobs[1].text);
  assert.match(clipped,/250Blau100Blau/);
  assert.doesNotMatch(clipped,/Roses|Portbou|Pals|Verd|final|500|200|Selva/);
  await choose('C2');
  await clip('paste','R1\nR2');await status();
  await waitCell('C4','R2');
  const pasted=await get();
  assert.equal(pasted.blocks[0].cells.C3,'Verd');
  assert.equal(pasted.blocks[0].cells.C2,'R1');
  await choose('C2:C4');await press('Delete');await status();
  const after=await get();
  assert.equal(after.blocks[0].cells.C3,'Verd');
  assert.ok(!after.blocks[0].cells.C2&&!after.blocks[0].cells.C4);
  await press('Control+z');await status();await waitCell('C2','R1');
  await set('B2','35');
  await summary.filter({hasText:'1 de 5 files'}).waitFor();
  assert.equal(await addr.inputValue(),'B4');
  await choose('DA60000');
  await cell('DA60000').waitFor();
  for(const w of [1440,845,390,320]){await viewport(w);await overflow();}
  await viewport(1440);
  await press('Control+Shift+L');await summary.waitFor({state:'hidden'});
  await choose('A1');
  await waitCell('C3','Verd');await waitCell('C5','Groc');
  await command('filter').click();
  await rule.first().locator('input').fill('inexistent');
  await dialog.locator('output').filter({hasText:'0 de 5 files'}).waitFor();
  await submit();
  assert.ok(await cell('C2').isHidden());
  await summary.getByRole('button',{name:'Treu tots els filtres'}).click();await waitCell('B2','35');
  await set('AD1','Columna final');
  await set('AD4','Tramuntana');
  await p.evaluate(()=>{window.capturePrint=true;});
  await grid.focus();await press('Control+p');
  await p.waitForFunction(()=>window.printHTML);
  const scene=await p.evaluate(()=>window.printHTML);
  assert.equal((scene.match(/class="gd-part"/g)||[]).length,3);
  assert.equal((scene.match(/<svg\b/g)||[]).length,1,'only the chart, never its controls');
  assert.equal((scene.match(/>Roses<\/td>/g)||[]).length,3);
  assert.equal((scene.match(/>Tramuntana<\/td>/g)||[]).length,1);
  if(process.env.GREGAL_TEST_SHEET_PDF){
    const check=await p.context().newPage();
    await check.setContent(scene.replace('<head>',`<head><base href="${p.url()}">`));
    const pdf=await check.pdf({printBackground:true,preferCSSPageSize:true,path:process.env.GREGAL_TEST_SHEET_PDF});
    assert.equal(pdf.subarray(0,4).toString(),'%PDF');
    await check.close();
  }
},'local filters, multiple conditions, hidden rows, chart, copy, paste, clear, edit, CSV and paper')
  .catch(err=>{console.error(err);process.exitCode=1;});
