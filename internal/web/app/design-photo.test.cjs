const assert=require('node:assert/strict');
const test=require('node:test');
const modules=Promise.all([import('./design-photo.js'),import('./design-model.js')]);
const near=(x,y)=>assert.ok(Math.abs(x-y)<1e-8,`${x} ≠ ${y}`);
const img={naturalWidth:1611,naturalHeight:905};
test('zoom preserves the cursor position and panning stays on the image',async()=>{
  const [P,M]=await modules;
  const l=M.layer('photo',{w:400,h:500,x:120,y:20});
  const old=P.sampleRect(l,img);
  const close=P.zoomImage(l,img,2.7,.35,.47);
  const crop=P.sampleRect(close,img);
  near(crop.x+.35*crop.w,old.x+.35*old.w);
  near(crop.y+.47*crop.h,old.y+.47*old.h);
  const pan=P.panImage(close,img,44,-26),shift=P.sampleRect(pan,img);
  near(crop.x-shift.x,44/P.coverage(close,img).scale);
  near(crop.y-shift.y,-26/P.coverage(close,img).scale);
  assert.equal(P.panImage(close,img,-1e5,1e5).panX,1);
  assert.equal(P.panImage(close,img,-1e5,1e5).panY,0);
  assert.equal(P.zoomImage(l,img,0).zoom,1);
  assert.equal(P.zoomImage(l,img,8).zoom,5);
  for(const ratio of [0,1,.8,16/9,9/16]){
    const f=P.fitFrame(l,close,ratio);
    near(f.x+f.w/2,l.x+l.w/2);near(f.y+f.h/2,l.y+l.h/2);
    near(f.w/f.h,ratio||l.w/l.h);assert.equal(f.zoom,2.7);
  }
});
test('all rotations, flips and ratios stay bounded in the original pixels',async()=>{
  const [P,M]=await modules;
  for(const turns of [0,1,2,3])for(const flipX of [true,false])for(const flipY of [true,false])
    for(const panX of [0,.5,1])for(const panY of [0,.5,1])for(const zoom of [1,3.8,5])for(const [w,h] of [[400,500],[1512,790],[22,14],[1,32768]]){
      const l=M.layer('photo',{w,h,turns,flipX,flipY,panX,panY,zoom});
      const r=P.sampleRect(l,img);
      assert.ok(r.x>=0&&r.y>=0&&r.w>0&&r.h>0&&r.x+r.w<=img.naturalWidth+1e-8&&r.y+r.h<=img.naturalHeight+1e-8);
      near((r.swapped?r.h:r.w)*h/((r.swapped?r.w:r.h)*w),1);
    }
});
test('old photos keep a neutral appearance and unsafe imported settings are rejected',async()=>{
  const [P,M]=await modules;
  const l=M.layer('photo',{source:'data:image/png;base64,eg=='});
  const updated=patch=>JSON.stringify(M.newDesign('Test',1080,1350,'#ffffff',[{...l,...patch}]));
  for(const key of ['turns','flipX','flipY','light','contrast','saturation','mask'])delete l[key];
  const photo=M.readDesign(updated({})).layers[0];
  assert.ok(!P.hasPhotoAdjustments(photo));
  assert.equal(photo.mask,'rect');
  assert.equal(photo.turns,0);
  assert.equal(photo.flipY,false);
  for(const patch of [{turns:.5},{flipX:'false'},{mask:'polygon'},{light:0},{saturation:201},{contrast:'url(x)'}])assert.throws(()=>M.readDesign(updated(patch)),/design-format/);
});
