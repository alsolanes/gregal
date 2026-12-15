  const assert=require('node:assert/strict');
  const test=require('node:test');
  const modules=Promise.all([import('./design-selection.js'),import('./design-model.js')]);
  const start=async()=>{
    const [S,M]=await modules;
    const d=M.newDesign('Taller',1000,800,'#ffffff',[
      M.layer('shape',{x:0,y:0,w:1000,h:800,locked:true}),
      M.layer('text',{x:50,y:50,w:125,h:60,size:26}),
      M.layer('shape',{x:210,y:130,w:120,h:40,angle:90,radius:14}),
      M.layer('photo',{x:500,y:230,w:200,h:180,source:'data:image/png;base64,eg=='}),
      M.layer('shape',{x:40,y:20,w:40,h:22,hidden:true})
    ]);
    return {S,M,d,ids:new Set([1,2,3,4,5])};
  };
  const approx=(a,b)=>assert.ok(Math.abs(a-b)<1e-8,`${a} ≠ ${b}`);
  test('a marquee and each visual alignment respect rotated boxes and frozen layers',async()=>{
    const {S,M,d,ids}=await start();
    assert.deepEqual(S.inMarquee(d,{x:330,y:230},{x:0,y:0}),[2,3]);
    const box=S.boxOf(S.pickedLayers(d,ids));
    assert.deepEqual(box,{x:50,y:50,w:650,h:360,angle:0});
    for(const [operation,axis,side,p] of [['left','x','w',0],['right','x','w',1],['center','x','w',.5],['top','y','h',0],['middle','y','h',.5],['bottom','y','h',1]]){
      const changed=S.arrange(d,ids,operation);
      assert.equal(changed.layers[0],d.layers[0]);
      assert.equal(changed.layers[4],d.layers[4]);
      for(const b of S.pickedLayers(changed,ids).map(S.bounds))approx(b[axis]+b[side]*p,box[axis]+box[side]*p);
      assert.deepEqual(M.readDesign(JSON.stringify(changed)),changed);
    }
    assert.equal(d.layers[2].x,210);
    approx(S.boxOf(S.pickedLayers(S.arrange(d,ids,'pageX'),ids)).x,175);
    approx(S.boxOf(S.pickedLayers(S.arrange(d,ids,'pageY'),ids)).y,220);
  });
  test('distribution uses equal edge gaps for different rotated frames',async()=>{
    const {S,d,ids}=await start();
    for(const key of ['spaceX','spaceY']){
      const [a,b,c]=S.pickedLayers(S.arrange(d,ids,key),ids).map(S.bounds);
      if(key==='spaceX')approx(b.x-a.x-a.w,c.x-b.x-b.w);
      else approx(b.y-a.y-a.h,c.y-b.y-b.h);
    }
    assert.equal(S.arrange(d,new Set([2,4]),'spaceX'),d);
  });
  test('group motion and scaling are reversible with a single history entry',async()=>{
    const {S,M,d,ids}=await start();
    const h=M.historyOf(d),gesture={};
    for(let i=0;i<32;i++)h.commit(S.translate(d,ids,i*2,i),gesture);
    assert.equal(h.current.layers[2].x,272);
    assert.equal(h.undo(),d);
    assert.equal(h.canUndo,false);
    const grown=S.scaleSelection(d,ids,-650,-360,-1,-1);
    const box=S.boxOf(S.pickedLayers(grown,ids));
    approx(box.x+box.w,700);approx(box.y+box.h,410);
    assert.equal(grown.layers[1].size,52);
    assert.equal(grown.layers[2].radius,28);
    assert.equal(grown.layers[2].angle,90);
    assert.equal(grown.layers[0],d.layers[0]);
    assert.deepEqual(M.readDesign(JSON.stringify(grown)),grown);
    for(const dx of [-1e6,1e6]){
      const huge=S.scaleSelection(d,ids,dx,dx,1,1);
      assert.doesNotThrow(()=>M.readDesign(JSON.stringify(huge)));
      const moved=S.translate(d,ids,dx,dx);
      assert.equal(moved.layers[2].x-moved.layers[1].x,160);
    }
  });
  test('stack operations preserve paint order, ignore locked and hidden items, respect asset limits',async()=>{
    const {S,d,ids}=await start();
    const result=S.stackChange(d,ids,'duplicate');
    assert.deepEqual([...result.ids],[6,7,8]);
    assert.deepEqual(result.doc.layers.slice(-3).map(l=>l.kind),['text','shape','photo']);
    assert.deepEqual(S.stackChange(result.doc,result.ids,'delete').doc,d);
    assert.deepEqual(S.stackChange(d,ids,'delete').doc.layers.map(l=>l.id),[1,5]);
    assert.deepEqual(S.stackChange(d,ids,'up').doc.layers.map(l=>l.id),[1,5,2,3,4]);
    assert.deepEqual(S.stackChange(d,new Set([2,4]),'down').doc.layers.map(l=>l.id),[2,1,4,3,5]);
    const full={...d,layers:Array.from({length:80},(_,i)=>({...d.layers[1],id:i+1}))};
    assert.throws(()=>S.stackChange(full,ids,'duplicate'),/layer-limit/);
  });
