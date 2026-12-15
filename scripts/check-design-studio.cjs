// node scripts/check-design-studio.cjs <isolated Gregal port>
// Writes and removes synthetic projects. Use an isolated test profile.
// Only synthetic browser files. Verify exported pixels, editable round trips
// and actual pointer/keyboard gestures without a network model.
const {chromium}=require('playwright');
const assert=require('node:assert/strict');

async function bytes(download){
  const stream=await download.createReadStream(),parts=[];
  for await(const part of stream)parts.push(part);
  return Buffer.concat(parts);
}
async function check(p,port){
  const errors=[];
  p.on('pageerror',err=>errors.push(err.message));
  p.setDefaultTimeout(6000);
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  const d=p.locator('.design-studio'), b=name=>d.locator(`[data-do="${name}"]`), field=name=>d.locator(`[data-field="${name}"]`);
  const paper=d.locator('.ds-paper'), canvas=paper.locator('canvas');
  const save=async key=>{
    const [download]=await Promise.all([p.waitForEvent('download'),b(key).click()]);
    return bytes(download);
  };
  const doc=async()=>JSON.parse((await save('save')).toString());
  const noOverflow=async()=>assert.deepEqual(await d.evaluate(node=>[node,...node.querySelectorAll('.ds-body,.ds-top,.ds-strip,.ds-left,.ds-right,.ds-section,.ds-properties,.ds-mobile')].filter(n=>n.clientWidth&&n.scrollWidth>n.clientWidth+1).map(n=>n.className)),[]);
  const stable=()=>p.evaluate(()=>document.fonts.ready.then(()=>new Promise(resolve=>requestAnimationFrame(()=>requestAnimationFrame(()=>resolve())))));
  const pixels=async()=>{await stable();return canvas.evaluate(el=>el.toDataURL());};
  const move=async(x,y,dx,dy)=>{
    await p.mouse.move(x,y);await p.mouse.down();await p.mouse.move(x+dx,y+dy,{steps:10});await p.mouse.up();
    await stable();
  };
  await p.setViewportSize({width:1410,height:912});
  await p.evaluate(()=>window.gregalDesign());
  await d.waitFor({state:'visible'});
  await noOverflow();
  // Body typography must not change the case or metrics of the exported text.
  await canvas.evaluate(async el=>{
    const {FONTS}=await import('/app/design-model.js');
    const preview=el.getContext('2d'),output=document.createElement('canvas').getContext('2d');
    if(getComputedStyle(el).fontFeatureSettings!=='normal')throw Error('UI font features leaked into the preview');
    preview.save();
    try{
      for(const [name,font] of Object.entries(FONTS)){
        preview.font=output.font='800 52px '+font;
        const title='La balena blava · Llimona';
        if(preview.measureText(title).width!==output.measureText(title).width)throw Error('Export font mismatch: '+name);
      }
    }finally{preview.restore();}
  });
  for(let n=0;n<6;n++){
    await b('design-'+n).click();
    assert.ok((await pixels()).length>3000);
  }
  await b('design-0').click();
  const base=await pixels();
  const area=await paper.boundingBox();
  await p.mouse.dblclick(area.x+area.width*.46,area.y+area.height*.17);
  await field('text').fill('<b>Festa major</b> & amics');
  assert.equal(await d.locator('.ds-layer b').count(),0);
  assert.notEqual(await pixels(),base);
  await b('undo').click();
  assert.equal(await pixels(),base,'undo restored pixels');
  await b('redo').click();
  await field('text').fill('Costa Brava');
  await b('bold').click();
  await b('italic').click();
  await b('swatch-#e64b30').click();
  await b('shape-circle').click();
  const orig=await doc();
  const top=orig.layers.at(-1);
  assert.equal(top.shape,'circle');
  const cx=area.x+area.width/2,cy=area.y+area.height/2;
  await move(cx,cy,35,90);
  const moved=await doc();
  assert.ok(moved.layers.at(-1).x>top.x+20,'drag changed x');
  await b('undo').click();
  assert.deepEqual(await doc(),orig,'one undo reverses full drag');
  await b('redo').click();
  const corner=await d.locator('[data-handle="se"]').boundingBox();
  await move(corner.x+5,corner.y+5,72,48);
  assert.ok((await doc()).layers.at(-1).w>top.w+20,'corner resize changed width');
  await paper.focus();
  await p.keyboard.press('Control+d');
  assert.equal((await doc()).layers.length,orig.layers.length+1);
  await b('down').click();
  await b('up').click();
  await b('delete').click();
  await d.locator('.ds-layers [data-do="lock-'+top.id+'"]').click();
  assert.ok(await b('delete').isDisabled());
  await d.locator('.ds-layers [data-do="lock-'+top.id+'"]').click();
  await b('hide-'+top.id).click();
  assert.equal((await doc()).layers.at(-1).hidden,true);
  await d.locator('.ds-strip [data-do=page]').click();
  await b('palette-1').click();
  for(const name of ['wide','square','story','poster']){
    await d.locator('[data-format]').selectOption(name);await stable();await noOverflow();
  }
  const input=d.locator('input[data-file]');
  const requests=[];
  p.on('request',req=>{if(req.method()==='POST')requests.push(req.url());});
  const sample=await p.evaluate(()=>{
    const c=document.createElement('canvas');c.width=250;c.height=200;
    const g=c.getContext('2d');g.fillStyle='#ff0066';g.fillRect(0,0,120,200);
    g.fillStyle='#00abcd';g.fillRect(120,0,130,200);return c.toDataURL().split(',')[1];
  });
  await input.setInputFiles({name:'sample.png',mimeType:'image/png',buffer:Buffer.from(sample,'base64')});
  await field('zoom').waitFor();
  await field('zoom').fill('200');
  await field('panX').fill('80');
  // The model only sees an editable, ordered subset of text. Deliberately
  // shorten one heading so the quoted title has to be recovered on the client.
  await p.route('**/api/design/text',async route=>{
    const req=route.request();
    if(req.method()==='GET')return route.fulfill({json:{target:'test',model:'test',provider:'private'}});
    const {target,slots}=req.postDataJSON();
    assert.equal(target,'test');assert.equal(slots.length,6);assert.ok(!req.postData().includes('data:image/'));
    return route.fulfill({json:{texts:['FOTO EMPORDÀ','PORT DE ROSES','ROSES','Sortida fotogràfica','17 MAIG','8 H']}});
  });
  const before=await pixels();
  await b('rewrite').click();
  const copy=p.locator('.design-copy:not(.design-projects)');
  await copy.locator('.dc-brief textarea').fill('El títol és «Far de Roses». 17 maig, 8 h. Places limitades.');
  await copy.locator('[data-propose]').click();
  await copy.locator('[data-apply]:enabled').waitFor();
  assert.equal(await copy.locator('.dc-inputs textarea').nth(2).inputValue(),'Far de Roses');
  assert.match(await copy.locator('[role=status]').innerText(),/places limitades/);
  assert.equal(await copy.locator('[data-changes]').getAttribute('aria-pressed'),'true');
  const rows=copy.locator('.dc-row'),affected=copy.locator('.dc-row:visible');
  const total=await affected.count();
  assert.ok(total>1);
  await rows.nth(0).locator('.dc-before button').click();
  assert.equal(await affected.count(),total-1);
  await copy.locator('[data-all]').click();
  assert.equal(await affected.count(),6);
  assert.equal(await rows.nth(0).locator('.dc-before').isVisible(),false);
  const detail=rows.nth(5).locator('textarea');
  await detail.fill('8 H · PLACES LIMITADES');
  assert.doesNotMatch(await copy.locator('[role=status]').innerText(),/places limitades/);
  await copy.locator('[data-apply]').click();
  assert.equal((await doc()).title,'Far de Roses');
  await b('undo').click();
  assert.equal(await pixels(),before,'one undo reverses all text changes');
  assert.equal(requests.filter(path=>path.includes('/api/design/projects')).length,0);
  await b('select-'+(await doc()).layers.at(-1).id).click();
  await b('background').click();
  assert.equal((await doc()).layers[1].kind,'photo');
  await b('undo').click();
  const serial=await save('save'),typed=JSON.parse(serial);
  assert.equal(typed.layers.at(-1).zoom,2);
  assert.equal(typed.layers.at(-1).panX,.8);
  assert.equal(typed.layers[4].text,'Costa Brava');
  const preview=await pixels();
  await b('export').click();
  const png=await save('png');
  assert.equal(png.readUint32BE(16),1080);assert.equal(png.readUint32BE(20),1350);
  assert.ok(png.length>12000);
  await b('export').click();
  const jpeg=await save('jpeg');
  assert.equal(jpeg.readUInt16BE(0),0xffd8);
  const load=buffer=>d.locator('input[data-load]').setInputFiles({name:'test.gregal-design.json',mimeType:'application/json',buffer});
  await b('design-5').click();
  await load(serial);
  await field('zoom').waitFor({state:'hidden'});
  await d.locator('.ds-layer').first().waitFor();
  assert.equal(await pixels(),preview,'saved design restores all preview pixels');
  await load(Buffer.from(JSON.stringify({...typed,layers:[{...typed.layers.at(-1),source:'https://example.org/a.png'}]})));
  await d.locator('.ds-status[data-error]').waitFor();
  assert.equal(await pixels(),preview,'rejected file leaves prior design intact');
  assert.equal(requests.filter(url=>url.includes('/api/image')).length,0);
  await b('close').click();
  await d.waitFor({state:'detached'});
  await p.evaluate(()=>window.gregalDesign());
  await p.locator('.design-studio[aria-busy=true]').waitFor({state:'hidden'});
  assert.equal(await pixels(),preview,'reopening editor restores current draft');
  // This check uses a private, disposable Gregal profile. Ensure previews can
  // be loaded, the exact version is restored and other tabs never lose edits.
  const title='Studio fixture '+Date.now();
  await d.locator('[data-title]').fill(title);
  const projects=p.locator('.design-projects');
  const files=projects.locator('[data-open]').filter({hasText:title});
  const show=async()=>{
    await b('projects').click();
    await p.locator('.design-projects[aria-busy=false]').waitFor();
  };
  const dismiss=async()=>{
    await projects.locator('[data-close]').click();
    await projects.waitFor({state:'detached'});
  };
  await show();
  const store=async key=>{
    const [reply]=await Promise.all([
      p.waitForResponse(r=>r.url().includes('/api/design/projects')&&r.request().method()==='POST'),
      projects.locator(`[data-${key}]`).click()
    ]);
    await p.locator('.design-projects[aria-busy=false]').waitFor();
    assert.ok(reply.ok(),'profile save failed '+reply.status());
    return reply.json();
  };
  const item=await store('save');
  await files.first().waitFor();
  assert.ok(await files.first().locator('img').evaluate(async img=>{await img.decode();return img.naturalWidth>0;}));
  await dismiss();
  await b('design-4').click();
  await show();await files.first().click();
  await projects.waitFor({state:'detached'});
  assert.equal(await pixels(),preview,'gallery reopens all photos, geometry and text');
  assert.equal(await d.locator('[data-title]').inputValue(),title);
  await d.locator('[data-title]').fill(title+' A');
  await show();
  const changed=await store('save');
  assert.equal(changed.id,item.id);assert.notEqual(changed.revision,item.revision);
  await store('copy');
  assert.equal(await files.count(),2);
  await p.setViewportSize({width:320,height:740});
  assert.ok(await projects.evaluate(el=>el.scrollWidth<=el.clientWidth+1&&el.querySelector('.dp-main').scrollWidth<=el.querySelector('.dp-main').clientWidth+1));
  await p.setViewportSize({width:1280,height:850});
  for(let n=2;n>0;n--){
    const card=projects.locator('.dp-card').filter({hasText:title}).first();
    await card.locator('[data-delete]').click();
    await card.locator('[data-cancel]').click();
    assert.equal(await files.count(),n);
    await card.locator('[data-delete]').click();
    await card.locator('[data-remove]').click();
    await p.locator('.design-projects[aria-busy=false]').waitFor();
    assert.equal(await files.count(),n-1);
  }
  await dismiss();
  await p.setViewportSize({width:1410,height:912});
  for(const width of [1210,1040,868,768,390,320]){
    await p.setViewportSize({width,height:760});
    await stable();await noOverflow();
    if(width<=860){
      await b('library').click();await noOverflow();
      await b('text').click();await field('text').fill('Capes');
      await noOverflow();await b('canvas').click();
      await b('layers').click();await b('delete').click();
      await b('canvas').click();
    }
  }
  await p.setViewportSize({width:1280,height:740});
  await b('design-5').click();
  await b('shape-rect').click();
  await b('export').click();await d.locator('[data-transparent]').check();
  const transparent=(await save('png')).toString('base64');
  const alpha=await p.evaluate(async data=>{
    const img=new Image();img.src='data:image/png;base64,'+data;await img.decode();
    const c=document.createElement('canvas');c.width=img.width;c.height=img.height;
    const g=c.getContext('2d');g.drawImage(img,0,0);
    return [g.getImageData(0,0,1,1).data[3],g.getImageData(540,675,1,1).data[3]];
  },transparent);
  assert.deepEqual(alpha,[0,255]);
  await b('flux').click();
  const flux=p.locator('.image-studio');
  await flux.locator('input[type=file]').setInputFiles({name:'fixture.png',mimeType:'image/png',buffer:Buffer.from(sample,'base64')});
  await flux.locator('[data-use]').click();
  await flux.waitFor({state:'detached'});
  assert.equal((await doc()).layers.at(-1).kind,'photo');
  await b('retouch').click();
  await flux.locator('canvas').waitFor();
  await flux.locator('[data-use]').click();
  await flux.waitFor({state:'detached'});
  assert.equal((await doc()).layers.length,2,'retouch replaced only the selected photo');
  await b('close').click();
  assert.deepEqual(errors,[]);
}

(async()=>{
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{
    await check(await browser.newPage(),Number(process.argv[2]||18663));
    console.log('Design studio OK · templates, drag, resize, type, photos, Flux exchange, copy proposal, gallery CRUD, project round trip, PNG, JPEG, transparency, mobile');
  }finally{await browser.close();}
})().catch(err=>{console.error(err);process.exitCode=1;});
