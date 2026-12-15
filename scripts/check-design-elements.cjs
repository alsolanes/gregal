// Real browser test for vector shapes, editable text effects and photo masks.
const {chromium}=require('playwright');
const assert=require('node:assert/strict');
const path=require('node:path');
const fs=require('node:fs');
async function run(p,port){
  const errors=[];
  p.setDefaultTimeout(10500);
  p.on('pageerror',err=>errors.push(err.message));
  const folder=process.env.GREGAL_QA_SHOTS;
  const shot=async label=>{if(folder)await p.screenshot({path:path.resolve(folder,'elements-'+label+'.png'),animations:'disabled'});};
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  await p.evaluate(()=>window.gregalDesign());
  const d=p.locator('.design-studio'),b=k=>d.locator(`[data-do="${k}"]`);
  const el=p.locator('.de-elements'),input=k=>d.locator(`[data-field="${k}"]`);
  const checkTiles=async()=>assert.ok(await el.locator('[data-item]').evaluateAll(nodes=>{
    const areas=nodes.map(node=>node.getBoundingClientRect());
    for(const [i,b] of areas.entries()){
      const caption=nodes[i].querySelector('span').getBoundingClientRect();
      if(caption.height<12||caption.bottom>b.bottom+1)return false;
      if(areas.some((r,j)=>i!==j&&r.left<b.right-1&&r.right>b.left+1&&r.top<b.bottom-1&&r.bottom>b.top+1))return false;
    }
    return true;
  }),'Element cards overlap or captions are hidden');
  const stable=async()=>{
    await p.locator('.design-studio[aria-busy=true]').waitFor({state:'hidden'});
    await p.evaluate(()=>document.fonts.ready);
  };
  const download=async kind=>{
    await stable();
    if(kind!=='save')await b('export').click();
    const [download]=await Promise.all([p.waitForEvent('download'),b(kind).click()]);
    const chunks=[];
    for await(const part of await download.createReadStream())chunks.push(part);
    const data=Buffer.concat(chunks);
    if(folder&&kind==='pptxFlat')fs.writeFileSync(path.resolve(folder,'formes-visual.pptx'),data);
    else if(folder)fs.writeFileSync(path.resolve(folder,'formes.'+(kind==='save'?'json':kind)),data);
    return data;
  };
  const field=async(k,value)=>input(k).evaluate((el,v)=>{
    el.value=String(v);
    el.dispatchEvent(new Event('input',{bubbles:true}));
    el.dispatchEvent(new Event('change',{bubbles:true}));
  },value);
  await d.waitFor();
  const photo=await download('png');
  await b('design-5').click();await b('elements').click();
  await el.locator('[data-item=heart]').waitFor();
  assert.ok(await el.locator('[data-item]').count()>=52);
  await shot('desktop');
  await checkTiles();
  await el.locator('[data-kind=shape]').click();
  await p.setViewportSize({width:360,height:720});
  await shot('phone');
  await checkTiles();
  assert.equal(await el.evaluate(node=>node.clientWidth>=node.scrollWidth-1),true);
  assert.ok(await el.locator('[data-group=shape]').count()>=32);
  await el.locator('[type=search]').fill('Cor');
  await el.locator('[data-item=heart]').click();
  await p.setViewportSize({width:1400,height:890});
  await d.locator('[data-effects] summary').click();await b('toggleGradient').click();
  await field('gradient','#e7398d');
  await d.locator('[data-position] summary').click();await field('y',140);
  await field('fill','#e95423');
  await b('elements').click();await el.locator('[data-kind=text]').click();
  await el.locator('[data-item=display]').first().click();
  await input('text').fill('Costa Brava');await field('fill','#08364a');
  await d.locator('[data-effects] summary').click();
  await b('toggleGradient').click();
  await field('gradient','#007975');await field('accent','#f8b969');
  await field('direction',0);await field('outline',2);await field('shadow',7);
  await shot('effects');
  await d.locator('input[data-file]').setInputFiles({name:'costa.png',mimeType:'image/png',buffer:photo});
  await b('crop').click();const crop=p.locator('.ds-crop');
  assert.ok(await crop.locator('[data-mask] option').count()>=13);
  await crop.locator('[data-mask]').selectOption('stamp');await shot('crop');
  await crop.locator('[data-photo=apply]').click();
  await d.locator('[data-position] summary').click();
  await field('x',342);await field('w',396);await field('h',396);await field('y',854);
  await d.locator('.ds-properties [data-do=page]').click();
  const document=await download('save');
  const contents=JSON.parse(document.toString());
  assert.equal(contents.layers[0].shape,'heart');
  assert.equal(contents.layers[1].shadow,.07);
  assert.equal(contents.layers[1].outline,.02);
  assert.equal(contents.layers[1].gradient,'#007975');
  assert.equal(contents.layers[2].mask,'stamp');
  const png=await download('png');
  const pptx=await download('pptx');
  const xml=await p.evaluate(async base64=>{
    const zip=await window.JSZip.loadAsync(base64,{base64:true});
    const slide=await zip.file('ppt/slides/slide1.xml').async('string');
    const doc=new DOMParser().parseFromString(slide,'application/xml');
    const count=name=>doc.getElementsByTagNameNS('*',name).length;
    return [count('gradFill'),count('outerShdw'),count('pic'),count('parsererror')];
  },pptx.toString('base64'));
  assert.deepEqual(xml,[2,1,1,0]);
  const visual=await download('pptxFlat');
  const rendered=await p.evaluate(async base64=>{
    const zip=await window.JSZip.loadAsync(base64,{base64:true});
    const names=Object.keys(zip.files).filter(f=>f.startsWith('ppt/media/')&&f.endsWith('.png'));
    if(names.length!==1)return '';
    return zip.file(names[0]).async('base64');
  },visual.toString('base64'));
  assert.ok(png.equals(Buffer.from(rendered,'base64')),'visual PPTX must contain the exported PNG');
  await b('undo').click();
  await d.locator('input[data-load]').setInputFiles({name:'arxiu.gregal-design.json',mimeType:'application/json',buffer:document});
  await stable();await shot('opened');
  assert.ok(png.equals(await download('png')),'effects lost after reopening');
  assert.deepEqual(errors,[]);
}
(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await run(await browser.newPage({viewport:{width:1440,height:910}}),Number(process.argv[2]));}finally{await browser.close();}
  console.log('OK editable shapes, gradients, outlines, masks, PPTX, phone, same pixels after reopen.');
})().catch(err=>{console.error(err);process.exitCode=1;});
