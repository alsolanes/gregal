// Bulk design workflows in a clean browser profile with a temporary Docs sheet.
'use strict';
const fs=require('node:fs'),path=require('node:path');
const assert=require('node:assert/strict');
const {chromium}=require('playwright');

async function run(p,port){
  const errors=[],calls=[];
  p.setDefaultTimeout(15500);
  p.on('pageerror',err=>errors.push(err.message));
  const folder=process.env.GREGAL_QA_SHOTS;
  const shot=async label=>{if(folder)await p.screenshot({path:path.resolve(folder,'series-'+label+'.png'),animations:'disabled'});};
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregalSheetModel&&window.gregal?.api);
  const csv='Nom,Data,Lloc\nNit de jazz,12 de juny,Girona\nSons del port,16 de juny,Palamós\nVeus a la plaça,21 de juny,Figueres';
  const id=await p.evaluate(async csv=>{
    const r=await window.gregal.api('/api/docs/import?filename=Agenda.csv&scope=mine',{method:'POST',body:csv});
    return (await r.json()).id;
  },csv);
  assert.ok(id);
  p.on('request',req=>{if(req.url().includes('/api/design/'))calls.push({path:new URL(req.url()).pathname,method:req.method()});});
  await p.evaluate(()=>window.gregalDesign());
  const d=p.locator('.design-studio'),b=k=>d.locator(`[data-do="${k}"]`);
  const series=p.locator('.design-series'),field=sel=>series.locator(sel);
  const download=async kind=>{
    if(kind!=='save')await b('export').click();
    const [download]=await Promise.all([p.waitForEvent('download'),b(kind).click()]);
    const chunks=[];
    for await(const part of await download.createReadStream())chunks.push(part);
    const data=Buffer.concat(chunks);
    if(folder&&kind!=='save')fs.writeFileSync(path.resolve(folder,'agenda.'+kind),data);
    return data;
  };
  await d.waitFor();await b('series').click();
  await field('[data-example]').click();await field('[data-next]').click();
  await shot('compose');
  await field('[data-end]').fill('8');
  assert.equal(await field('[data-apply]').isDisabled(),true);
  await field('[data-docs]').click();
  await field('[data-workbook]').selectOption(id);
  await field('.dc-inputs select').first().waitFor();
  await field('.dc-inputs select').nth(2).selectOption('Nom');
  await field('.dc-inputs textarea').first().fill('PROGRAMA · {{Lloc}}');
  const texts=field('.dc-inputs textarea');
  await texts.nth(1).fill('MÚSICA A LA FRESCA');
  await texts.nth(4).fill('ENTRADA LLIURE');
  await texts.nth(5).fill('21.30 H');
  await field('.dc-inputs select').nth(3).selectOption('Data');
  await field('[data-apply]').click();
  await d.locator('[data-do=goto-2]').waitFor();
  const doc=JSON.parse((await download('save')).toString());
  assert.equal(doc.pages.length,3);
  assert.ok(doc.pages[1].layers.some(l=>l.text==='PROGRAMA · Palamós'));
  assert.ok(doc.pages[2].layers.some(l=>l.text==='Veus a la plaça'));
  await shot('book');
  const read=async kind=>p.evaluate(async({data,kind})=>{
    const zip=await window.JSZip.loadAsync(data,{base64:true});
    const names=Object.keys(zip.files);
    if(kind==='zip')return names.filter(k=>k.endsWith('.png'));
    const files=names.filter(k=>k.endsWith('.xml')||k.endsWith('.rels'));
    const result={errors:[],pages:[],images:names.filter(k=>/^ppt\/media\/.*png$/.test(k)).length};
    for(const f of files){
      const xml=new DOMParser().parseFromString(await zip.file(f).async('string'),'application/xml');
      if(xml.getElementsByTagName('parsererror').length)result.errors.push(f);
      if(/^ppt\/slides\/slide\d+\.xml$/.test(f)){
        const texts=[...xml.getElementsByTagNameNS('*','t')].map(e=>e.textContent);
        result.pages.push({name:f,text:texts.join(' '),frames:xml.getElementsByTagNameNS('*','txBody').length});
      }
    }
    return result;
  },{data:(await download(kind)).toString('base64'),kind});
  assert.deepEqual(await read('zip'),['01.png','02.png','03.png']);
  const pptx=await read('pptx');
  assert.deepEqual(pptx.errors,[]);
  assert.equal(pptx.pages.length,3);
  assert.ok(pptx.images>0&&pptx.pages.every(s=>s.frames>=3));
  assert.ok(pptx.pages.some(s=>s.text.includes('Veus a la plaça')));
  assert.deepEqual(calls,[{path:'/api/design/slides',method:'GET'}]);
  await b('undo').click();
  await d.locator('[data-do=goto-2]').waitFor({state:'detached'});
  assert.equal((JSON.parse((await download('save')).toString())).version,1);
  await b('series').click();
  await field('[data-data]').fill('Nom;Valor\n"Prova; 1";"Dilluns"\nSegon;Dimarts');
  await field('[data-read]').click();await field('.dc-inputs select').first().selectOption('Nom');
  await p.setViewportSize({width:360,height:750});await shot('phone');
  assert.equal(await series.evaluate(el=>el.clientWidth>=el.scrollWidth-1),true);
  await field('[data-close]').click();
  assert.deepEqual(errors,[]);
}

(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await run(await browser.newPage({viewport:{width:1440,height:910}}),Number(process.argv[2]));}
  finally{await browser.close();}
  console.log('OK bulk create, clipboard, Docs sheets, range guards, native PPTX, ZIP and undo.');
})().catch(err=>{console.error(err);process.exitCode=1;});
