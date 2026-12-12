// Exercise a local Gregal build without any model calls or filesystem uploads.
// Mock only the model's PNG response. Verify that even a solid replacement
// cannot affect a pixel outside the rectangle and that Undo is lossless.
const assert = require('node:assert/strict');
const { chromium } = require('playwright');

async function check(p, width) {
  await p.setViewportSize({width, height: 844});
  await p.evaluate(async () => {
    const source = document.createElement('canvas');
    source.width = source.height = 256;
    const ctx = source.getContext('2d');
    ctx.fillStyle = '#224868';
    ctx.fillRect(0,0,256,256);
    await window.gregalStudio(source);
  });
  const modal = p.locator('.image-studio');
  const canvas = modal.locator('canvas');
  await canvas.waitFor({state:'visible',timeout:4000});
  const pixels = () => canvas.evaluate(c => Array.from(c.getContext('2d').getImageData(0,0,c.width,c.height).data));
  const original = await pixels();
  const box = await canvas.boundingBox();
  assert.equal(box.width,256);
  assert.ok(await modal.evaluate(d => d.scrollWidth <= d.clientWidth));
  await p.mouse.move(box.x+73,box.y+159);
  await p.mouse.down();
  await p.mouse.move(box.x+176,box.y+247,{steps:10});
  await p.mouse.up();
  await modal.locator('textarea').fill('Recolour');
  await modal.locator('[data-run]').click();
  await modal.locator('[data-undo]:enabled').waitFor({timeout:5000});
  const edited = await pixels();
  let changed = 0;
  for (let i=0; i<edited.length; ++i) {
    if (original[i] === edited[i]) continue;
    const x = Math.floor(i/4)%256, y = Math.floor(i/1024);
    assert.ok(x>=73 && x<176 && y>=159 && y<247, 'Changed pixel outside the selection');
    ++changed;
  }
  assert.ok(changed>0);
  await modal.locator('[data-undo]').click();
  assert.deepEqual(await pixels(),original);
  await modal.locator('[data-close]').click();
  await modal.waitFor({state:'detached'});
}

(async () => {
  const b = await chromium.launch({channel:process.env.BENCH_BROWSER || 'msedge'});
  try {
    const p = await b.newPage();
    const port = Number(process.argv[2] || 18663);
    await p.goto('http://127.0.0.1:'+port+'/codi/');
    await p.waitForFunction(()=>window.gregalStudio && window.gregal?.api);
    await p.waitForLoadState('networkidle',{timeout:3500}).catch(()=>{});
    const png = await p.evaluate(()=>{
      const c=document.createElement('canvas');
      c.width=c.height=512;
      const ctx=c.getContext('2d');
      ctx.fillStyle='red';ctx.fillRect(0,0,512,512);
      return c.toDataURL().split(',')[1];
    });
    await p.route('**/api/image/studio',route=>{
      assert.equal(route.request().method(),'POST');
      assert.ok(route.request().postDataBuffer().includes('source.png'));
      return route.fulfill({body:Buffer.from(png,'base64'),contentType:'image/png'});
    });
    for (const width of [1230,390]) await check(p,width);
    console.log('Image studio selection and undo OK');
  } finally { await b.close(); }
})().catch(err=>{console.error(err);process.exitCode=1;});
