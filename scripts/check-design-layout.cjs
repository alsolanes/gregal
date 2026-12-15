'use strict';
// Use a fresh isolated server. Files are created in the browser or downloaded
// into Playwright's temporary storage, with no external image or model calls.
const {chromium}=require('playwright');
const assert=require('node:assert/strict');
const path=require('node:path');
async function check(p,port){
  const errors=[];
  p.setDefaultTimeout(7500);
  p.on('pageerror',e=>errors.push(e.message));
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  const d=p.locator('.design-studio'), b=name=>d.locator(`[data-do="${name}"]`);
  const paper=d.locator('.ds-paper'), canvas=paper.locator('canvas');
  const doc=async()=>{
    const [download]=await Promise.all([p.waitForEvent('download'),b('save').click()]);
    const parts=[];
    for await(const part of await download.createReadStream())parts.push(part);
    return JSON.parse(Buffer.concat(parts));
  };
  const stable=()=>p.evaluate(()=>document.fonts.ready.then(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(()=>r())))));
  const pixels=async()=>{await stable();return canvas.evaluate(el=>el.toDataURL());};
  // Edge can change canvas rasterizers after repeated readbacks. Compare
  // visual pixels as well as exact layer state across undo and reload.
  const similar=async before=>{
    const now=await pixels();
    if(now===before)return;
    const result=await canvas.evaluate(async(el,uri)=>{
      const old=new Image();old.src=uri;await old.decode();
      const spare=document.createElement('canvas');spare.width=old.width;spare.height=old.height;
      const c=spare.getContext('2d');c.drawImage(old,0,0);
      const rgba=a=>a.getContext('2d').getImageData(0,0,a.width,a.height).data;
      const a=rgba(el),b=rgba(spare);
      if(a.length!==b.length)return {resized:true};
      let changed=0,delta=0,max=0;
      for(let i=0;i<a.length;i++){
        const d=Math.abs(a[i]-b[i]);changed+=Number(d>0);delta+=d;max=Math.max(max,d);
      }
      return {mean:delta/a.length,changed:changed/a.length,max};
    },before);
    console.log('Raster delta',result);
    assert.ok(result.mean<=.18&&result.changed<=.135,'photo should render identically within anti-aliasing precision');
  };
  const move=async(x,y,dx,dy)=>{
    await p.mouse.move(x,y);await p.mouse.down();await p.mouse.move(x+dx,y+dy,{steps:10});await p.mouse.up();
    await stable();
  };
  const approx=(a,b)=>assert.ok(Math.abs(a-b)<.001,`${a} ≠ ${b}`);
  const shot=async label=>{if(process.env.GREGAL_QA_SHOTS)await p.screenshot({path:path.resolve(process.env.GREGAL_QA_SHOTS,label+'.png'),animations:'disabled'})};
  const resize=async(width,height=900)=>{
    await p.setViewportSize({width,height});await stable();
    assert.deepEqual(await d.evaluate(node=>[node,...node.querySelectorAll('.ds-body,.ds-top,.ds-strip,.ds-left,.ds-right,.ds-section,.ds-properties,.ds-mobile,.ds-stack')].filter(n=>n.clientWidth&&n.scrollWidth>n.clientWidth+1).map(n=>n.className)),[]);
  };
  await p.evaluate(()=>window.gregalDesign());
  await resize(1450,945);
  await b('design-0').click();
  const base=await doc();
  const wordIDs=base.layers.filter(l=>l.kind==='text').map(l=>l.id);
  const choose=id=>b('select-'+id);
  await choose(wordIDs[0]).click();
  for(const id of wordIDs.slice(1,3))await choose(id).click({modifiers:['Shift']});
  assert.equal(await d.locator('.ds-layer[data-active="true"]').count(),3);
  await stable();assert.equal(await d.locator('.ds-members i').count(),3);
  await shot('94-estudi-capes');
  for(const w of [1200,982,870])await resize(w);
  await b('arrange-bottom').click();
  const row=(await doc()).layers.filter(l=>wordIDs.slice(0,3).includes(l.id));
  approx(row[0].y+row[0].h,row[1].y+row[1].h);
  approx(row[1].y+row[1].h,row[2].y+row[2].h);
  await b('undo').click();
  assert.deepEqual(await doc(),base);
  await b('clearset').click();
  await b('design-5').click();
  await resize(1440);
  const box=await paper.boundingBox(),x=box.x+box.width/2,y=box.y+box.height/2;
  for(const [shape,dx,dy] of [['rect',-135,-55],['arch',-15,0],['circle',155,20]]){
    await b('shape-'+shape).click();
    await move(x,y,dx,dy);
  }
  await move(box.x+2,box.y+2,box.width-4,box.height-4);
  await stable();assert.equal(await d.locator('.ds-members i').count(),3);
  await b('arrange-spaceX').click();
  await b('arrange-middle').click();
  const aligned=await doc(),[first,middle,last]=aligned.layers;
  approx(middle.x-first.x-first.w,last.x-middle.x-middle.w);
  approx(first.y+first.h/2,last.y+last.h/2);
  const before=await pixels();
  const area=await d.locator('.ds-outline').boundingBox();
  await move(area.x+area.width/2,area.y+area.height/2,50,45);
  const moved=await doc();
  assert.notDeepEqual(aligned,moved);
  for(const l of moved.layers){
    approx(l.x-aligned.layers[l.id-1].x,moved.layers[0].x-first.x);
    approx(l.y-aligned.layers[l.id-1].y,moved.layers[0].y-first.y);
  }
  await b('undo').click();
  assert.equal(await pixels(),before,'one undo restores every layer');
  const corner=await d.locator('[data-handle="se"]').boundingBox();
  await move(corner.x+5,corner.y+5,-54,-44);
  const small=await doc();
  assert.ok(small.layers.every((l,i)=>l.w<aligned.layers[i].w));
  await b('undo').click();
  await paper.focus();
  await p.keyboard.press('Escape');await stable();
  assert.equal(await d.locator('.ds-members i').count(),0);
  await p.keyboard.press('Control+a');await p.keyboard.press('Shift+ArrowDown');
  (await doc()).layers.forEach((l,i)=>approx(l.y,aligned.layers[i].y+10));
  await b('undo').click();
  await paper.focus();await p.keyboard.press('Control+d');
  assert.equal((await doc()).layers.length,6);
  await paper.focus();await p.keyboard.press('Delete');
  assert.deepEqual(await doc(),aligned);
  await resize(320,733);
  await b('layers').click();
  await b('multi').click();
  for(const l of aligned.layers)await choose(l.id).click();
  await b('finishset').click();
  await resize(320,733);
  await b('arrange-pageY').click();
  await b('canvas').click();
  const centered=await d.locator('.ds-outline').boundingBox();
  const mobile=await paper.boundingBox();
  assert.ok(Math.abs(centered.y+centered.height/2-mobile.y-mobile.height/2)<1);
  await resize(1440);
  console.log('OK rotate-aware alignment, distribution, marquee, keyboard and drag, history, duplication, mobile multi-select.');
  const source=await p.evaluate(()=>{
    const input=document.createElement('canvas'),out=document.createElement('canvas');
    input.width=1080;window.gregalDesignPreview(input);
    out.width=1080;out.height=740;
    out.getContext('2d').drawImage(input,0,295,1080,740,0,0,1080,740);
    return out.toDataURL().split(',')[1];
  });
  await b('design-5').click();
  await d.locator('input[data-file]').setInputFiles({name:'costa.png',mimeType:'image/png',buffer:Buffer.from(source,'base64')});
  await b('crop').waitFor();
  const original=await doc();
  const imageBase=await pixels();
  const crop=p.locator('.ds-crop'),action=name=>crop.locator(`[data-photo="${name}"]`),photo=crop.locator('.dpc-canvas');
  await p.mouse.dblclick(x,y);
  await crop.waitFor();
  await action('turn').click();await action('tint-3').click();await action('oval').click();
  await action('cancel').click();
  await crop.waitFor({state:'detached'});
  assert.deepEqual(await doc(),original);
  await b('crop').click();
  await action('ratio-2').click();
  await action('arch').click();
  await action('tint-1').click();
  await stable();
  const areaPhoto=await photo.boundingBox();
  await move(areaPhoto.x+areaPhoto.width/2,areaPhoto.y+areaPhoto.height/2,-86,0);
  await photo.focus();
  await p.keyboard.press('ArrowLeft');
  await p.mouse.move(110,140);
  await action('tint-1').focus();
  await stable();
  await shot('95-estudi-retall');
  const current=()=>photo.locator('canvas').evaluate(el=>el.toDataURL());
  const shown=await current();
  await action('before').click();await stable();
  assert.notEqual(await current(),shown);
  await action('before').click();await stable();
  assert.equal(await current(),shown);
  await action('apply').click();
  await crop.waitFor({state:'detached'});
  const adjusted=await doc(),pic=adjusted.layers[0];
  assert.equal(pic.source,original.layers[0].source);
  assert.equal(pic.mask,'arch');
  assert.equal(pic.saturation,142);
  assert.ok(pic.panX>.55);
  approx(pic.w/pic.h,.8);
  const imageChanged=await pixels();
  assert.notEqual(imageChanged,imageBase);
  await b('undo').click();assert.deepEqual(await doc(),original);await similar(imageBase);
  await b('redo').click();assert.deepEqual(await doc(),adjusted);await similar(imageChanged);
  await d.locator('input[data-load]').setInputFiles({name:'arcs.gregal-design.json',mimeType:'application/json',buffer:Buffer.from(JSON.stringify(adjusted))});
  await stable();
  assert.deepEqual(await doc(),adjusted);await similar(imageChanged);
  await b('select-1').click();
  await b('crop').click();
  await action('reset').click();await action('turn').click();await action('flipY').click();
  await action('oval').click();await action('tint-3').click();
  await photo.focus();await p.keyboard.press('=');
  for(const [w,h] of [[1200,680],[744,540],[390,840],[320,605],[1440,900]]){
    await resize(w,h);
    assert.deepEqual(await crop.evaluate(el=>[el,...el.querySelectorAll('header,footer,.dpc-stage,.dpc-sidebar,section,.dpc-presets')].filter(n=>n.scrollWidth>n.clientWidth+1).map(n=>n.className||n.tagName)),[]);
    if(w===390)await shot('96-estudi-retall-mobil');
  }
  await action('apply').click();
  const lastPhoto=(await doc()).layers[0];
  assert.equal(lastPhoto.mask,'oval');assert.equal(lastPhoto.saturation,0);assert.equal(lastPhoto.turns,1);
  assert.equal(lastPhoto.flipY,true);assert.ok(lastPhoto.zoom>1);
  await stable();
  const color=await canvas.evaluate(node=>Array.from(node.getContext('2d').getImageData(node.width/2,node.height/2,1,1).data));
  assert.ok(Math.max(...color.slice(0,3))-Math.min(...color.slice(0,3))<=2,'monochrome applies to rendered pixels');
  console.log('OK reversible crop, zoom, framing, turn, tone presets, preview, same source and pixels after reopening, 320-1440px.');
  await b('close').click();
  assert.deepEqual(errors,[]);
}
(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await check(await browser.newPage(),Number(process.argv[2]))}finally{await browser.close()}
})().catch(err=>{console.error(err);process.exitCode=1});
