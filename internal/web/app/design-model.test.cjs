const assert=require('node:assert/strict');
const test=require('node:test');
const model=import('./design-model.js');
const catalogue=import('./design-templates.js');

test('every template is a self-contained editable document in both languages',async()=>{
  const {templates}=await catalogue;
  const {readDesign,projectFile}=await model;
  for(const ca of [false,true])for(const d of templates(ca)){
    const encoded=projectFile(d);
    assert.deepEqual(readDesign(await encoded.text()),d);
    assert.ok(!JSON.stringify(d).includes('http'));
  }
});

test('project import rejects untrusted resources and invalid geometry, discards foreign fields and ids',async()=>{
  const {newDesign,layer,readDesign}=await model;
  const file=patch=>JSON.stringify({...newDesign('X'),layers:[{...layer('photo',{source:'data:image/png;base64,eg=='}),...patch}]});
  for(const patch of [
    {source:'https://example.org/photo.png'}, {source:'file:///tmp/x'}, {source:'data:image/svg+xml;base64,AA=='},
    {source:'data:image/png;base64,A==" onload="bad'}, {kind:'html'}, {w:-3}, {x:null}, {angle:3600},
    {fill:'url(a)'}, {hidden:'false'}, {locked:1}, {zoom:0}, {panY:5},
  ])assert.throws(()=>readDesign(file(patch)),/design-format/);
  const item=readDesign(file({onload:'html',style:'position:fixed',id:'evil'})).layers[0];
  assert.equal(item.id,1);
  assert.ok(!('style' in item||'onload' in item));
  for(const patch of [{version:2},{layers:Array(81).fill(item)},{width:4096,height:4096},{width:0},{background:'black'}])
    assert.throws(()=>readDesign(JSON.stringify({...newDesign('X'),...patch})));
});

test('history coalesces one drag into one change, keeps redo and branches cleanly',async()=>{
  const {templates}=await catalogue;
  const {historyOf,patchLayer}=await model;
  const base=templates()[0],h=historyOf(base);
  for(let i=0;i<100;i++)h.commit(patchLayer(h.current,5,{x:i}),'gesture');
  assert.equal(h.current.layers[4].x,99);
  assert.equal(h.undo(),base);assert.equal(h.canUndo,false);
  h.redo();h.end();
  h.commit(patchLayer(h.current,5,{x:141}),'gesture');
  assert.equal(h.undo().layers[4].x,99);
  h.commit(base);assert.equal(h.canRedo,false);
  for(let i=0;i<90;i++)h.commit({...base,title:String(i)});
  let n=0;while(h.canUndo){h.undo();n++;}
  assert.equal(n,60);
});

test('selection respects stacking, lock, visibility, rotation and elliptical footprints',async()=>{
  const {newDesign,layer,hitLayer,moveInStack,patchLayer}=await model;
  const base=newDesign('X',500,500,'#111111',[
    layer('shape',{w:300,h:300}),layer('shape',{shape:'circle',w:100,h:100}),
    layer('shape',{w:100,h:40,angle:90,locked:true}),layer('text',{hidden:true}),
  ]);
  assert.equal(hitLayer(base,{x:2,y:2}).id,1);
  assert.equal(hitLayer(base,{x:50,y:50}).id,2);
  assert.equal(hitLayer(patchLayer(base,3,{locked:false}),{x:50,y:60}).id,3);
  assert.equal(hitLayer(moveInStack(base,1,1),{x:50,y:50}).id,1);
  assert.equal(moveInStack(base,3,1),base);
  assert.equal(hitLayer(base,{x:-21,y:50}),null);
});

test('resize keeps opposite rotated corner fixed and guides lock to center or edge',async()=>{
  const {resizeLayer,layer,snapped,localPoint}=await model;
  const l=layer('text',{x:40,y:20,w:200,h:90,angle:90});
  const patch=resizeLayer(l,-45,100,1,1,true);
  assert.equal(patch.w,300);assert.equal(patch.h,135);assert.equal(patch.size,120);
  const point=localPoint({x:185,y:-35},{...l,...patch});
  assert.ok(Math.hypot(point.x,point.y)<.00001);
  assert.deepEqual(snapped(437,200,1080,6),[440,540]);
  assert.deepEqual(snapped(3,200,1080,6),[0,0]);
  assert.deepEqual(snapped(436,200,1080,-1),[436,null]);
});

test('format changes are reversible and never squash circular objects or type',async()=>{
  const {templates}=await catalogue;
  const {changeFormat,FORMATS,readDesign,layer,addLayer}=await model;
  const base=addLayer(templates()[0],layer('shape',{shape:'circle',w:50,h:50}));
  let d=base;
  for(const [,w,h] of [...FORMATS,FORMATS[0]]){
    d=changeFormat(d,w,h);readDesign(JSON.stringify(d));
    assert.equal(d.layers[0].w,w);assert.equal(d.layers[0].h,h);
    assert.equal(d.layers.at(-1).w,d.layers.at(-1).h);
  }
  for(const [i,l] of d.layers.entries())for(const k of ['x','y','w','h','size'])
    if(k in l)assert.ok(Math.abs(l[k]-base.layers[i][k])<1e-6);
});

test('palette changes preserve the template and user-defined colors',async()=>{
  const {templates,PALETTES}=await catalogue;
  const {patchLayer,recolor}=await model;
  const d=templates()[0];
  const result=recolor(patchLayer(d,2,{fill:'#beefaa'}),PALETTES[1]);
  assert.equal(result.layers[1].fill,'#beefaa');
  assert.notEqual(result.layers[4].fill,d.layers[4].fill);
  assert.equal(d.background,PALETTES[0][0]);
  assert.equal(result.background,PALETTES[1][0]);
});
test('applying a brief preserves exact quoted titles, warns about missing facts and respects custom labels',async()=>{
  const {respectBrief,missingDetails,textSlots,textChanges}=await import('./design-text.js');
  const {templates}=await catalogue;
  const design=templates()[0],slots=textSlots(design);
  const values=['FOTO EMPORDÀ','PORT DE ROSES','ROSES','Sortida fotogràfica','DISSABTE 17 MAIG','08.00 H'];
  const brief='Sortida fotogràfica. El títol és «Far de Roses». Dissabte 17 de maig, a les 8 h. Places limitades.';
  for(const sentence of [brief,'The title must be “Far de Roses”.','Títol: "Far de Roses"','El título es «Far de Roses».']){
    const copy=respectBrief(sentence,slots,values);
    assert.equal(copy[2],'Far de Roses');
    assert.equal(textChanges(design,slots,copy).title,'Far de Roses');
    assert.equal(textChanges({...design,title:'Idea 2'},slots,copy).title,'Idea 2');
    assert.equal(copy[1],values[1]);
  }
  for(const sentence of ['Avoid the title “Other”.','Title: "A" or "B".','Títol: «X». Títol: «Y».','Subtítol: «Un altre»']){
    assert.deepEqual(respectBrief(sentence,slots,values),values);
  }
  assert.deepEqual(missingDetails(brief,values),['places limitades']);
  assert.deepEqual(missingDetails(brief,[...values,'PLACES LIMITADES']),[]);
  assert.deepEqual(missingDetails('mail@example.org · https://gregal.test',values),['mail@example.org','https://gregal.test']);
  assert.equal(values[2],'ROSES');
  const noHeading=design.layers.map(l=>l.kind==='text'?{...l,locked:true}:l);
  assert.deepEqual(textSlots({...design,layers:noHeading}),[]);
});

test('photo as a page background leaves the illustration underneath and text above',async()=>{
  const {templates}=await catalogue;
  const {layer,addLayer,backgroundPhoto}=await model;
  const original=addLayer(templates()[0],layer('photo',{angle:33,radius:14}));
  const updated=backgroundPhoto(original,original.layers.at(-1).id);
  assert.equal(updated.layers[0].kind,'art');
  assert.equal(updated.layers[2].kind,'text');
  const l=updated.layers[1];
  assert.deepEqual([l.kind,l.x,l.y,l.w,l.h,l.angle,l.radius],['photo',0,0,1080,1350,0,0]);
  assert.equal(original.layers.at(-1).angle,33);
});
