'use strict';
const assert=require('node:assert/strict');
const test=require('node:test');
const modules=Promise.all(['model','compose','inspiration','layout'].map(n=>import('./design-'+n+'.js')));
const colors=['#f5f2ee','#13141c','#e02132','#eeeaff','#304158'];
const plan={title:'Trama',eyebrow:'Taller',subtitle:'Una altra mirada',detail:'2 de juliol',colors,font:'sans',visual:'image'};
const blue={
  name:'Retícula',picture:[0,0,100,49],mask:'arch',colors,
  title:{box:[6,57,88,22],align:'center',font:'book',size:19,weight:400,italic:true,tracking:-2,color:1},
  eyebrow:{box:[6,50,45,5],font:'mono',size:3.3,weight:700,color:2},
  subtitle:{box:[6,80,88,6],font:'sans',size:4.7,weight:600,color:3},
  detail:{box:[6,90,88,6],font:'sans',size:4,weight:400,align:'right',color:1},
  decor:['line 0 52 100 1 4','ring 92 50 4 4 1','rect 0 89 100 10 1'],
};
const config={width:1080,height:1350,brief:'Trama',language:'ca',art:'auto',plan,blueprints:[blue],seed:146};

test('art direction controls native positions, fonts, mask, palette, contrast and stacking',async()=>{
  const [{readDesign},{createSeries},{contrast}]=await modules;
  const [card]=createSeries({...config,artwork:{w:100,h:70,source:'data:image/png;base64,AAAA'}});
  assert.equal(card.directed,true);
  const doc=readDesign(JSON.stringify(card.doc));
  const {layers}=doc,photo=layers.find(l=>l.kind==='photo'),title=layers.find(l=>l.text==='Trama');
  assert.equal(photo.mask,'arch');
  assert.equal(photo.w,1080);assert.equal(photo.h,1350*.49);
  assert.equal(title.font,'book');assert.equal(title.align,'center');assert.equal(title.italic,true);
  assert.equal(title.tracking,-.02);
  assert.equal(title.x,64.8);assert.equal(title.y,769.5);
  assert.ok(!layers.some(l=>l.shape==='line'),'no strokes through type');
  assert.ok(layers.some(l=>l.shape==='ring'));
  for(const l of layers.filter(l=>l.kind==='text')){
    assert.ok(contrast(l.fill,l.text===plan.detail?colors[1]:colors[0])>=4.5);
  }
});

test('out-of-vocabulary motifs from a local model produce valid layers on every page',async()=>{
  const [{readDesign},{createSeries}]=await modules;
  for(const motif of ['grid','constructor','__proto__','https://invalid.example/']){
    const cards=createSeries({...config,plan:{...plan,motif,marks:['rect 4 5 5 6 1']}});
    for(const card of cards)assert.deepEqual(readDesign(JSON.stringify(card.doc)),card.doc);
  }
});

test('each field is retained when boxes overlap or the layout model fails',async()=>{
  const [{readDesign},{createSeries}]=await modules;
  for(const b of [{...blue,detail:blue.title},{...blue,picture:[0,0,100,100]},{...blue,title:{box:[]}},{}]){
    const [card]=createSeries({...config,blueprints:[b]});
    assert.equal(card.directed,false);
    const doc=readDesign(JSON.stringify(card.doc));
    assert.equal(doc.layers.filter(l=>l.kind==='text').length,4);
  }
});

test('type-only and explicit copy limits never introduce an illustration or unrequested text',async()=>{
  const [,{createSeries},,{visualMode}]=await modules;
  const limited={...plan,visual:'type',title:'No hi ha pressa',detail:'Volum 04'};
  for(const card of createSeries({...config,plan:limited,brief:'Revista «No hi ha pressa». Només títol i «Volum 04».'})){
    assert.equal(card.doc.layers.filter(l=>['photo','art'].includes(l.kind)).length,0);
    assert.deepEqual(card.doc.layers.filter(l=>l.kind==='text').map(l=>l.text),['No hi ha pressa','Volum 04']);
  }
  assert.equal(visualMode(plan,'never'),'graphic');
  assert.equal(visualMode(plan,'auto'),'image');
  assert.equal(visualMode(limited,'auto'),'type');
  assert.equal(visualMode(limited,'always'),'image');
  assert.equal(visualMode({},'auto'),'graphic');
});

test('menu descriptions and amounts survive review, export and layout fallbacks as separate editable text',async()=>{
  const [{readDesign},{createSeries},,{layoutInput}]=await modules;
  const {copyOf}=await import('./design-proof.js');
  const menu={...plan,title:'La terrassa',eyebrow:'',detail:'',subtitle:'',visual:'type',
    items:['Cafè | 1,10 €','Llimonada | 2,50 €','Te verd | 2,20 €']};
  const b={...blue,title:{...blue.title,box:[4,6,92,18]},list:{box:[4,31,92,55],font:'serif',color:1}};
  const options={...config,blueprints:[b],plan:menu};
  const cards=createSeries(options);
  assert.equal(cards[0].directed,true);
  for(const card of cards){
    const doc=readDesign(JSON.stringify(card.doc));
    assert.deepEqual(doc.layers.filter(l=>l.kind==='text').sort((a,b)=>a.y-b.y||a.x-b.x).map(l=>l.text),['La terrassa','Cafè','1,10 €','Llimonada','2,50 €','Te verd','2,20 €']);
  }
  const copy=copyOf(cards[0].direction);
  copy[0].item0='Cafè sol | 1,40 €';
  const [changed]=createSeries({...options,copy});
  assert.equal(layoutInput(options,changed.direction).items[0],copy[0].item0);
  assert.ok(changed.doc.layers.some(l=>l.text==='1,40 €'));
  assert.ok(cards[0].doc.layers.some(l=>l.text==='1,10 €'));
});

test('explicit headline style wins and conflicting font instructions leave the choice to the model',async()=>{
  const [,,,{headlineStyle}]=await modules;
  const headline=headlineStyle(blue,'Títol en serif i cursiva');
  assert.equal(headline.title.font,'serif');assert.ok(headline.title.italic);
  assert.equal(headlineStyle(blue,'Sans-serif').title.font,'sans');
  for(const style of ['Tipografia de pal sec','Sense serifes','Palo seco','Sin serifas','Sans serif']){
    assert.equal(headlineStyle(blue,style).title.font,'sans',style);
  }
  for(const style of ['Titular amb serifs de gran contrast','amb serifes','amb remats','serifas']){
    assert.equal(headlineStyle(blue,style).title.font,'serif',style);
  }
  assert.equal(headlineStyle(blue,'Sans i serif').title.font,blue.title.font);
});

test('explicit type also applies to every locally composed variant',async()=>{
  const [,{createSeries}]=await modules;
  for(const [style,brief,font,italic] of [
    ['','Vull un cartell amb lletra de pal sec','sans',false],
    ['Titular amb serifs i cursiva','Trama','serif',true],
  ]){
    const cards=createSeries({...config,style,brief,blueprints:undefined});
    for(const c of cards){
      const layer=c.doc.layers.find(l=>l.text==='Trama');
      assert.equal(layer.font,font);
      assert.equal(layer.italic,italic);
    }
  }
});

test('restore only unambiguous venues before layout, with no second copy or invented facts',async()=>{
  const {keepPlace,briefPlace}=await import('./design-brief.js');
  const prompt='Cartell per a una fira de llibres a Girona, títol «Lletres al riu». 18 de maig a les 11 h. Entrada lliure.';
  const draft={title:'Lletres al riu',detail:'18 de maig a les 11 h · Entrada lliure'};
  const result=keepPlace(draft,prompt);
  assert.equal(result.detail,'Girona · '+draft.detail);
  assert.equal(keepPlace(result,prompt),result);
  assert.equal(briefPlace('Mercat de llavors. La Bisbal, 3 de març, de 10 a 14 h.'),'La Bisbal');
  assert.equal(briefPlace('Fira. Lloc: Plaça del Mercat.'),'Plaça del Mercat');
  assert.equal(briefPlace('Trobada. Vilanova i la Geltrú, 15 de maig.'),'Vilanova i la Geltrú');
  assert.equal(briefPlace('Teatre a L’Escala, 3 d’abril.'),'L’Escala');
  assert.equal(briefPlace('Concert. Venue: Central Park.'),'Central Park');
  for(const text of ['Dissabte, 14 de març','Disseny. Girona, 3 capes.','Cartell per a Girona, títol «Ciutat».',
    'Fira. Lloc: Girona. Lloc: Salt.', 'Títol «Fira a Girona, 3 de maig».','Lloc: Girona. No indiquis el lloc.',
    'Concert. Girona, 20 de març. Només títol.']){
    assert.equal(briefPlace(text),'',text);
  }
  for(const copy of [{...draft,subtitle:'GIRONA'},{...draft,following:[draft]},{...draft,items:['Girona | 5 €']}]){
    assert.equal(keepPlace(copy,prompt),copy);
  }
});

test('explicit sizes are not event facts and quoted names, venues and prices still are',async()=>{
  const {briefFormat}=await import('./design-brief.js');
  const {missingDetails}=await import('./design-text.js');
  const {size,check}=briefFormat('Cartell A4 per a la cursa «Cim». 8 km a Ripoll el 12 d’octubre.');
  assert.deepEqual(size,[2480,3508]);
  assert.deepEqual(missingDetails(check,['12 d’octubre']),['8']);
  for(const [text,expected] of [
    ['A4 horitzontal per a una fira',[3508,2480]],['Flyer A5',[1748,2480]],
    ['Format A6 landscape',[1748,1240]],['Cartel de 1240 × 1748',[1240,1748]],
    ['Targeta de 9 × 5 cm',[1063,591]],['Mida: 90 x 50 mm',[1063,591]],
    ['Una portada de 1280x720px',[1280,720]],['Banner 1200 × 628',[1200,628]],
    ['Cartell A4 en format 2480 x 3508 px',[2480,3508]],
  ])assert.deepEqual(briefFormat(text).size,expected,text);
  for(const text of ['No facis un cartell A4','Sala A4','Títol «Cartell A4»','Audi A4','https://gregal.test/1280x720px',
    'Cartell de 3x2 a 12 €','Mida 127x200','Mida 4100x256','Mida 4096x4096']){
    assert.deepEqual(briefFormat(text),{check:text,size:null});
  }
  assert.equal(briefFormat('Cartell A4 o format A5').size,null);
  assert.equal(briefFormat('Cartell A4 o A5').size,null);
});

test('refinement locks apply locally, and model input contains only text and editorial settings',async()=>{
  const [,{createSeries},,{layoutInput,preserveLayout}]=await modules;
  const [card]=createSeries(config);
  const q=layoutInput({...config,artwork:{source:'image-secret'}},card.direction,'Més aire');
  assert.ok(!JSON.stringify(q).includes('image-secret'));
  const other={...blue,colors:colors.slice().reverse(),title:{...blue.title,color:3,font:'display',box:[12,15,66,33]}};
  const fixed=preserveLayout(blue,other,{colors:true,position:true});
  assert.deepEqual(fixed.colors,colors);assert.equal(fixed.title.color,1);
  assert.deepEqual(fixed.title.box,blue.title.box);assert.equal(fixed.title.font,'display');
  const unlocked=preserveLayout(blue,other,{font:true});
  assert.equal(unlocked.title.font,'book');assert.equal(unlocked.title.color,3);
  assert.deepEqual(unlocked.title.box,other.title.box);
});
