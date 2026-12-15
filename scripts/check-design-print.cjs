// Actual PNG and page rasterization, local PDF and print marks on a template.
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {chromium}=require('playwright');
const {inflateSync}=require('node:zlib');

async function check(p,port){
  const errors=[];
  p.setDefaultTimeout(12000);
  p.on('pageerror',e=>errors.push(e.message));
  const shot=async label=>{if(process.env.GREGAL_QA_SHOTS)await p.screenshot({path:path.resolve(process.env.GREGAL_QA_SHOTS,label+'.png'),animations:'disabled'})};
  await p.setViewportSize({width:1410,height:910});
  await p.goto(`http://127.0.0.1:${port}/codi/`);
  await p.waitForFunction(()=>window.gregalDesign&&window.gregal?.api);
  await p.locator('#studioSpaces [data-rail=design]').click();
  const app=p.locator('.design-studio'),dialog=p.locator('dialog.ds-print');
  const open=name=>app.locator(`[data-do=${name}]`).click();
  const field=name=>dialog.locator(`[name=${name}]`);
  const marks=field('marks');
  const save=async(name,w,h)=>{
    const [download]=await Promise.all([p.waitForEvent('download',{timeout:45000}),dialog.locator('[data-pdf=save]').click()]);
    assert.ok(download.suggestedFilename().endsWith('.pdf'));
    if(process.env.GREGAL_TEST_OFFICE_DIR)await download.saveAs(path.join(process.env.GREGAL_TEST_OFFICE_DIR,`${name}.pdf`));
    const buffer=fs.readFileSync(await download.path());
    const raw=buffer.toString('latin1');
    assert.ok(raw.startsWith('%PDF-1.4'));
    const img=/\/Subtype \/Image \/Width (\d+) \/Height (\d+) [^\n]+\/Length (\d+) >>\nstream\n/.exec(raw);
    assert.ok(img);
    assert.deepEqual(img.slice(1,3).map(Number),[w,h]);
    const start=img.index+img[0].length;
    const px=inflateSync(buffer.subarray(start,start+Number(img[3])));
    assert.equal(px.length,w*h*3);
    const pixel=(x,y)=>[...px.subarray((y*w+x)*3,(y*w+x)*3+3)];
    assert.notDeepEqual(pixel(w>>1,h>>1),[255,255,255]);
    await dialog.waitFor({state:'detached'});
    return {pixel,raw};
  };
  await app.waitFor();
  await open('export');await open('pdf');
  await dialog.waitFor();
  await field('margin').selectOption('10');
  await shot('102-estudi-imprimeix');
  const a4=await save('Estudi-A4',2480,3508);
  assert.deepEqual(a4.pixel(10,10),[255,255,255]);
  assert.match(a4.raw,/\/MediaBox \[0 0 595\.2756 841\.8898\]/);
  await p.keyboard.press('Control+p');
  await field('paper').selectOption('A3');
  await marks.check();
  assert.equal(await field('fit').inputValue(),'adapt');
  await field('fit').selectOption('cover');
  assert.match(await dialog.locator('[data-warning]').textContent(),/tall|trim/);
  await field('fit').selectOption('adapt');
  assert.match(await dialog.locator('[data-warning]').textContent(),/original/);
  assert.equal(await field('margin').inputValue(),'0');
  await field('margin').selectOption('5');
  assert.equal(await marks.isChecked(),false);
  await marks.check();
  await shot('103-estudi-sagnat');
  for(const w of [1200,820,650,480,390,320,1450]){
    await p.setViewportSize({width:w,height:w<500?740:880});
    await p.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
    if(w===390)await shot('104-estudi-imprimeix-mobil');
    assert.deepEqual(await dialog.evaluate(el=>[el,...el.querySelectorAll('header,.dpc-stage,.dpc-sidebar,footer')].filter(n=>n.scrollWidth>n.clientWidth+2).map(n=>n.tagName)),[]);
    assert.ok(await dialog.locator('canvas').evaluate(canvas=>{
      const c=canvas.getBoundingClientRect(),s=canvas.parentElement.getBoundingClientRect();
      return c.width>80&&c.height>140&&c.x>=s.x&&c.y>=s.y&&c.right<=s.right+.1&&c.bottom<=s.bottom+.1;
    }));
  }
  const a3=await save('Estudi-A3',Math.round(303*300/25.4),Math.round(426*300/25.4));
  assert.match(a3.raw,/\/BleedBox \[14\.1732 14\.1732/);
  assert.notDeepEqual(a3.pixel(5,5),[255,255,255]);
  await p.keyboard.press('Control+p');
  await field('orientation').selectOption('landscape');
  await field('dpi').selectOption('150');
  await p.keyboard.press('Escape');
  await dialog.waitFor({state:'detached'});
  assert.ok(await app.isVisible());
  assert.deepEqual(errors,[]);
}
(async()=>{
  const port=Number(process.argv[2]);
  assert.ok(port>0&&port<65536);
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{await check(await browser.newPage(),port)}finally{await browser.close()}
  console.log('OK lossless 300 ppi A4 with margins and A3 with bleed, crop marks, physical sizes, preview, Ctrl+P and mobile');
})().catch(err=>{console.error(err);process.exitCode=1;});
