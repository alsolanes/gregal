// Usage: node scripts/check-docs-sheet.cjs <isolated Gregal port>
const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,loc,press,api,status,viewport,overflow,clean,bytes,getID,file})=>{
  const grid=loc('.sheet-grid'),bar=loc('.sheet-formula'),addr=loc('.sx-address');
  const dialog=loc('dialog.sx-popup[open]');
  const command=k=>loc(`[data-sx="${k}"]`);
  const actions=loc('.sx-tools select').last();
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
  await loc('[data-template="budget"]').click();
  await grid.waitFor();
  const id=await getID();clean.push(id);
  const get=()=>api('/api/docs/'+id+'?scope=mine');
  await waitCell('B2','€');await waitCell('E2','%');
  assert.equal(await grid.getAttribute('role'),'grid');
  const current=()=>grid.evaluate(e=>{
    const a=document.getElementById(e.getAttribute('aria-activedescendant'));
    return [a?.dataset.cell,a?.getAttribute('role'),a?.getAttribute('aria-selected'),a?.getAttribute('aria-colindex'),a?.closest('tr')?.getAttribute('aria-rowindex')];
  });
  await choose('AA8500');
  assert.deepEqual(await current(),['AA8500','gridcell','true','28','8501']);
  await choose('A1:B2');
  assert.equal(await grid.locator('[aria-selected=true]').count(),4);
  await choose('A1');
  assert.deepEqual(await current(),['A1','gridcell','true','2','2']);
  assert.match(await loc('.sheet-tab.on').innerText(),/Despeses|Expenses/);
  assert.equal(await loc('.sx-frozen').count(),1);
  assert.equal(await loc('.sx-charts .slide-chart-svg').count(),1);
  // Jumping back from row 8500 can replace the virtual rows between locating
  // a cell and evaluating its handle. Read both dimensions from the live grid
  // in the same frame and ensure the cell remains visible after repaint.
  const c2Size=()=>grid.evaluate(e=>{
    const td=e.querySelector('[data-cell="C2"]');
    return td&&[td.offsetHeight,td.offsetWidth];
  });
  assert.deepEqual(await c2Size(),[29,128]);
  await p.evaluate(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(()=>resolve()))));
  assert.deepEqual(await c2Size(),[29,128]);
  assert.ok(await loc('[data-cell]').count()<1200);
  await loc('.sx-actions button').last().click();
  const [png]=await Promise.all([p.waitForEvent('download'),submit()]);
  const pic=await bytes(png);
  assert.equal(pic.readUInt32BE(0),0x89504E47);
  assert.ok(pic.readUInt32BE(16)>=1200);
  await choose('A1:E6');await command('sort').click();
  await dialog.locator('select').first().selectOption('1');await submit();
  await waitCell('A2',/Altres|Other/);
  assert.equal((await get()).blocks[0].cells.D2,'=C2-B2');
  await grid.focus();await press('Control+z');await waitCell('A2',/Personal|Staff/);
  await press('Control+y');await waitCell('A2',/Altres|Other/);
  await command('undo').click();await waitCell('A2',/Personal|Staff/);
  await set('B2','32000');await waitCell('B8',/45.200/);
  await choose('A10');await clip('paste','0041\t=1+1\r\n0042\t10');await status();
  assert.equal((await get()).blocks[0].cells.B10,"'=1+1");
  await waitCell('A10','0041');
  await set('C10','=B11*2');await waitCell('C10','20');
  await choose('C10:C12');await press('Control+d');await status();
  assert.equal((await get()).blocks[0].cells.C12,'=B13*2');
  await choose('C10');await press('Control+b');await status();
  assert.equal(await clip('copy'),'20');
  await choose('D11');await clip('paste');await status();
  const b=(await get()).blocks[0];
  assert.equal(b.cells.D11,'=C12*2');assert.ok(b.formats.D11.bold);
  await choose('A1:B6');await command('chart').click();
  await dialog.locator('input').first().fill('Resum <nord>');
  await dialog.locator('select').selectOption('pie');await submit();
  assert.equal(await loc('.sx-card').count(),2);
  assert.equal((await get()).blocks[0].charts[1].type,'pie');
  await loc('.sx-actions').last().locator('button').first().click();
  await dialog.locator('footer button').first().click();await dialog.waitFor({state:'hidden'});
  assert.equal(await loc('.sx-card').count(),1);
  await choose('DA60000');await cell('DA60000').waitFor();
  assert.ok(await loc('[data-cell]').count()<1500);
  assert.ok(await grid.evaluate(grid=>{
    const row=grid.querySelector('[data-cell=DA60000]').getBoundingClientRect(),box=grid.getBoundingClientRect();
    return row.y>box.y&&row.bottom<=box.bottom+2&&row.x>box.x&&row.right<=box.right+2;
  }));
  await press('Control+f');await dialog.locator('input').fill('0041');await submit();
  assert.equal(await addr.inputValue(),'A10');
  await press('Control+p');
  await p.waitForFunction(()=>window.printJobs.length);
  assert.match(await p.evaluate(()=>window.printJobs[0].text),/0041/);
  const xlsx=await file('xlsx');assert.equal(xlsx.toString('ascii',0,2),'PK');
  const ods=await file('ods');assert.ok(ods.toString('ascii',38,99).includes('opendocument.spreadsheet'));
  await loc('.sheet-add').click();await loc('.sheet-tab.on').filter({hasText:/2/}).waitFor();
  await set('A1','taronja');
  await actions.selectOption('name');await dialog.locator('input').fill('Varietats');await submit();
  const csv=(await file('csv')).toString('utf8');
  assert.match(csv,/taronja/);assert.doesNotMatch(csv,/0041/);
  await actions.selectOption('prev');
  await loc('.sheet-tab').first().filter({hasText:'Varietats'}).waitFor();
  assert.equal((await get()).blocks[0].name,'Varietats');
  await set('B2','=Despeses!B8');
  await waitCell('B2','45200');
  await loc('.sheet-tab').last().click();
  await loc('.sx-card').waitFor();
  await choose('A3:A4');
  await command('structure').selectOption('above');await status();
  let shifted=await get();
  assert.equal(shifted.blocks[1].cells.B10,'=SUM(B2:B8)');
  assert.equal(shifted.blocks[0].cells.B2,'=Despeses!B10');
  await press('Control+z');await status();
  assert.equal((await get()).blocks[0].cells.B2,'=Despeses!B8');
  await press('Control+y');await status();
  assert.equal((await get()).blocks[0].cells.B2,'=Despeses!B10');
  await choose('B2');await command('structure').selectOption('cols');await status();
  assert.equal((await get()).blocks[0].cells.B2,'=#REF!');
  await press('Control+z');await status();
  assert.equal((await get()).blocks[0].cells.B2,'=Despeses!B10');
  await press('Control+z');await status();
  assert.equal((await get()).blocks[0].cells.B2,'=Despeses!B8');
  for(const w of [1440,1260,1080,860,720,560,390,320]){await viewport(w);await overflow();}
  await viewport(1440);
  await loc('#docsClose').click();
},'worksheets, formatting, copy, sort, charts, PNG, undo, virtual scrolling, ODS/XLSX/CSV, order, print, mobile')
  .catch(err=>{console.error(err);process.exitCode=1;});
