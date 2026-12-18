const assert=require('node:assert/strict');
const test=require('node:test');
const model=import('./design-model.js');
const catalogue=import('./design-templates.js');

test('an element snaps to the edges and centre of the others, after the page',async()=>{
  const {snapped,layer,newDesign}=await model;
  const {marks}=await import('./design-selection.js');
  const d=newDesign('X',1080,1350,'#ffffff',[
    {...layer('shape'),x:100,y:200,w:300,h:100},
    {...layer('shape'),x:0,y:0,w:1080,h:1350},
    {...layer('text'),x:700,y:900,w:200,h:50,hidden:true},
    {...layer('shape'),x:600,y:600,w:100,h:100},
  ]);
  const xs=marks(d,new Set([4]),true);
  assert.deepEqual(xs,[100,250,400],'hidden, moving and full-page elements give no marks');
  assert.deepEqual(snapped(103,100,1080,6,xs),[100,100],'left edges line up');
  assert.deepEqual(snapped(297,100,1080,6,xs),[300,400],'right edge meets the other right edge');
  assert.deepEqual(snapped(203,100,1080,6,xs),[200,250],'centres line up');
  assert.deepEqual(snapped(487,100,1080,6,xs),[490,540],'the page centre still wins');
  assert.deepEqual(snapped(160,100,1080,6,xs),[160,null]);
});

test('border, shadow and text decoration survive a save and reject bad values',async()=>{
  const {readDesign,newDesign,layer}=await model;
  const file=(kind,patch)=>JSON.stringify({...newDesign('X'),layers:[{...layer(kind),id:1,...patch}]});
  const shape=readDesign(file('shape',{stroke:12,strokeColor:'#ff0000',shade:30,hollow:true})).layers[0];
  assert.deepEqual([shape.stroke,shape.strokeColor,shape.shade,shape.hollow],[12,'#ff0000',30,true]);
  const text=readDesign(file('text',{text:'Hola',underline:true,caps:true,highlight:'#ffe27a'})).layers[0];
  assert.deepEqual([text.underline,text.caps,text.highlight],[true,true,'#ffe27a']);
  assert.equal(readDesign(file('shape',{})).layers[0].stroke,undefined,'older files stay as they were');
  for(const bad of [{stroke:-1},{stroke:9999},{strokeColor:'red'},{shade:500},{hollow:1}])assert.throws(()=>readDesign(file('shape',bad)));
  for(const bad of [{underline:'yes'},{highlight:'yellow'}])assert.throws(()=>readDesign(file('text',{text:'a',...bad})));
});

test('a copied style changes the look and never the content, place or size',async()=>{
  const {styleOf,withStyle,layer}=await model;
  const title={...layer('text'),id:1,text:'Hola',x:10,w:400,font:'serif',size:120,fill:'#ff0000',gradient:'#0000ff',underline:true};
  const note={...layer('text'),id:2,text:'Adéu',x:500,w:90,highlight:'#ffe27a'};
  const pasted=withStyle(note,styleOf(title));
  assert.deepEqual([pasted.text,pasted.x,pasted.w,pasted.id],['Adéu',500,90,2]);
  assert.deepEqual([pasted.font,pasted.size,pasted.fill,pasted.gradient,pasted.underline],['serif',120,'#ff0000','#0000ff',true]);
  assert.equal(pasted.highlight,undefined,'what the source lacks is cleared');
  const box=withStyle({...layer('shape'),id:3,stroke:8},styleOf(title));
  assert.deepEqual([box.fill,box.gradient,box.stroke,box.font],['#ff0000','#0000ff',8,undefined],'a shape takes the colour, not the font');
  const photo={...layer('photo'),id:4,fill:'#143853'};
  const framed=withStyle(photo,styleOf({...layer('shape'),fill:'#00ff00',stroke:6,strokeColor:'#111111',shade:20,hollow:true}));
  assert.deepEqual([framed.fill,framed.stroke,framed.strokeColor,framed.shade,framed.hollow],['#143853',6,'#111111',20,undefined]);
});

test('grouped elements stay together and their copies form a group of their own',async()=>{
  const {grouped,ungrouped,groupOf,regrouped,readDesign,newDesign,layer}=await model;
  const {stackChange}=await import('./design-selection.js');
  const d=newDesign('X',1080,1350,'#ffffff',[layer('shape'),layer('text',{text:'a'}),layer('shape')]);
  const g=grouped(d,new Set([1,2]));
  assert.deepEqual(g.layers.map(l=>l.group),[1,1,undefined]);
  assert.deepEqual(groupOf(g,g.layers[0]).map(l=>l.id),[1,2]);
  assert.deepEqual(groupOf(g,g.layers[2]),[]);
  assert.deepEqual(readDesign(JSON.stringify(g)).layers.map(l=>l.group),[1,1,undefined]);
  const copy=stackChange(g,new Set([1,2]),'duplicate').doc;
  assert.deepEqual(copy.layers.map(l=>l.group),[1,1,undefined,2,2]);
  assert.deepEqual(regrouped(g,[{group:1},{group:1},{},{group:7}]).map(l=>l.group),[2,2,undefined,3]);
  assert.deepEqual(ungrouped(g,new Set([2])).layers.map(l=>l.group),[undefined,undefined,undefined]);
  assert.throws(()=>readDesign(JSON.stringify({...g,layers:[{...g.layers[0],group:'a'}]})));
});

test('the rotation handle points the layer at the pointer',async()=>{
  const {angleTo,layer}=await model;
  const l={...layer('shape'),x:100,y:100,w:200,h:100,angle:0};
  const centre={x:200,y:150};
  assert.equal(angleTo(l,{x:centre.x,y:0}),0);
  assert.equal(angleTo(l,{x:500,y:centre.y}),90);
  assert.equal(angleTo(l,{x:centre.x,y:900}),180);
  assert.equal(angleTo(l,{x:0,y:centre.y}),-90);
  assert.equal(angleTo(l,{x:centre.x+100,y:centre.y-100}),45);
  assert.equal(angleTo(l,{x:centre.x+4,y:0}),0,'settles on the quarter turn');
  assert.equal(angleTo(l,{x:centre.x+40,y:0}),15);
  assert.equal(angleTo(l,{x:centre.x+50,y:0},true),15,'Shift moves in 15° steps');
});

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

test('a layer goes to the front or the back in one step, unless it is locked',async()=>{
  const {newDesign,layer,moveToEdge}=await model;
  const base=newDesign('X',500,500,'#111111',[layer('shape'),layer('shape'),layer('shape',{locked:true}),layer('text')]);
  const ids=d=>d.layers.map(l=>l.id).join('');
  assert.equal(ids(moveToEdge(base,1,true)),'2341');
  assert.equal(ids(moveToEdge(base,4,false)),'4123');
  assert.equal(moveToEdge(base,4,true),base);
  assert.equal(moveToEdge(base,1,false),base);
  assert.equal(moveToEdge(base,3,true),base);
  assert.equal(moveToEdge(base,9,true),base);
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
test('a single specific edit keeps unrelated names, other fields and manual changes intact',async()=>{
  const {reviewTextEdit,missingDetails}=await import('./design-text.js');
  for(const [old,next,brief] of [
    ['21 h','21.30 h','Canvia només l’hora de Mar Serra de 21 h a 21.30 h. La resta ha de quedar exactament igual.'],
    ['1,60 €','1,70 €','Canvia només el preu del Tallat de 1,60 € a 1,70 €. Mantén tots els altres textos i imports com són.'],
    ['Girona, 18 de maig a les 11 h','Olot, 26 de juliol a les 17 h','Canvia només «Girona, 18 de maig a les 11 h» per «Olot, 26 de juliol a les 17 h». Conserva la resta.'],
    ['10','12','Change only the price from 10 to 12.'],
    ['10','12','Cambia solo el precio de 10 a 12.'],
  ]){
    const slots=[{text:'Coral de l’Estany'},{text:old},{text:'Marc'}];
    const {copy,check}=reviewTextEdit(brief,slots,["Coral de l'Estany",next,'Mark']);
    assert.deepEqual(copy,['Coral de l’Estany',next,'Marc']);
    assert.deepEqual(missingDetails(check,copy),[]);
    assert.ok(missingDetails(check,slots.map(s=>s.text)).length);
  }
});

test('ambiguous edits, ranges and unconfirmed changes still require review',async()=>{
  const {reviewTextEdit}=await import('./design-text.js');
  for(const [brief,original,copy] of [
    ['Entrem de 10 a 12',['10','Mercat'],['12','Fira']],
    ['Canvia només de 10 a 12',['10','10'],['12','11']],
    ['Canvia només de 10 a 12',['10','Mercat'],['14','Fira']],
    ['Canvia només de 10 a 12 i de 14 a 15',['10','14'],['12','15']],
  ])assert.deepEqual(reviewTextEdit(brief,original.map(text=>({text})),copy),{copy,check:brief});
  const multi=reviewTextEdit('Canvia només de 10 a 12 i el nom',[{text:'10'},{text:'Marc'}],['12','Mar']);
  assert.deepEqual(multi.copy,['12','Mar']);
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

test('text keeps its vertical alignment and bullets, and refuses unknown values',async()=>{
  const {layer,newDesign,readDesign}=await model;
  const make=extra=>JSON.stringify(newDesign('T',800,600,'#ffffff',[{...layer('text'),...extra}]));
  const l=readDesign(make({valign:'bottom',bullets:true})).layers[0];
  assert.equal(l.valign,'bottom');assert.equal(l.bullets,true);
  assert.equal(readDesign(make({})).layers[0].valign,undefined);
  assert.throws(()=>readDesign(make({valign:'side'})));
  assert.throws(()=>readDesign(make({bullets:'yes'})));
});

test('a copy made for dragging sits on its original and gets its own group',async()=>{
  const {layer,newDesign,readDesign,grouped}=await model;
  const {cloneInPlace}=await import('./design-selection.js');
  let d=readDesign(JSON.stringify(newDesign('T',800,600,'#ffffff',[layer('shape'),layer('text')])));
  d=grouped(d,new Set(d.layers.map(l=>l.id)));
  const {doc,copies}=cloneInPlace(d,d.layers);
  assert.equal(doc.layers.length,4);
  assert.deepEqual(copies.map(c=>[c.x,c.y]),d.layers.map(l=>[l.x,l.y]));
  assert.equal(new Set(doc.layers.map(l=>l.id)).size,4);
  assert.equal(copies[0].group,copies[1].group);
  assert.notEqual(copies[0].group,d.layers[0].group);
});
