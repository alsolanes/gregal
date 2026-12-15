'use strict';
const assert=require('node:assert/strict');
const test=require('node:test');
const modules=Promise.all(['model','compose','inspiration','pages','prints'].map(name=>import('./design-'+name+'.js')));
const plan={
 title:'Jazz per a tothom',eyebrow:'Música',subtitle:'El so de la plaça',detail:'15 de juny · 21 h',
 font:'serif',align:'center',placement:'top',motif:'signal',
 colors:['#efefef','#dedede','#554cbe','#87cc32','#b24973'],
};

test('reproducible, editable posters across seeds, formats, edge ratios and similar colors',async()=>{
 const [{readDesign},{createSeries},{contrast}]=await modules;
 const unique=new Set();
 const dims=[[128,128],[128,4096],[4096,128],[4000,4000],[1920,1080],[1080,1920],[1080,1350],[2480,3508]];
 for(let seed=0;seed<256;seed++){
  const [width,height]=dims[seed%dims.length];
  const options={seed,width,height,language:seed%2?'ca':'en',plan:seed%3?undefined:plan};
  const cards=createSeries(options);
  assert.equal(cards.length,4);assert.deepEqual(cards,createSeries(options));
  assert.equal(new Set(cards.map(({direction})=>direction.placement)).size,4);
  for(const {doc,direction} of cards){
   assert.deepEqual(readDesign(JSON.stringify(doc)),doc);
   const titles=doc.layers.filter(l=>l.kind==='text');
   assert.ok(titles.some(l=>l.text===direction.title));
   for(const l of titles){
    assert.ok(contrast(l.fill,doc.background)>=4.5);
    assert.ok(l.x>=0&&l.y>=0&&l.x+l.w<=width+.01&&l.y+l.h<=height+.01);
   }
   unique.add(JSON.stringify(doc));
  }
 }
 assert.equal(unique.size,1024);
});

test('a visual reference alters palette, composition and density independently of file names',async()=>{
 const [,{createSeries},{sampleReference}]=await modules;
 const pixels=(left,noisy)=>{
  const data=[];
  for(let i=0;i<64*64;i++){
   const x=i%64;
   const dark=noisy?(i+Math.floor(i/64))%2:left?x<18:x>45;
   data.push(...(dark?[6,20,45,255]:[235,220,210,255]));
  }
  return sampleReference(data,64,64);
 };
 const a=pixels(true),b=pixels(false);
 assert.deepEqual(a.colors,b.colors);
 assert.equal(a.placement,'left');assert.equal(b.placement,'right');
 assert.equal(a.density,'quiet');assert.equal(pixels(true,true).density,'dense');
 assert.deepEqual(Object.keys(a).sort(),['colors','density','placement']);
 const [{doc,direction}]=createSeries({width:980,height:1200,seed:1,plan,reference:a});
 assert.equal(doc.background,a.colors[0]);assert.equal(direction.placement,'left');
 assert.ok(doc.layers[0].x<doc.width*.1);
});

test('only known shapes and finite in-frame coordinates turn into layers',async()=>{
 const [{readDesign},{markLayers,createSeries}]=await modules;
 const marks=['circle 0 0 40 40 1','rect 10 54 80 22 3','star 13 32 21 21 2',
  'path 1 1 1 1 2','circle 0 0 200 200 1','line 0 0 1 1 5','circle 9 2 4e2 2 0',
  'star -1 0 1 1 3','circle NaN 0 1 1 3','rect 1 1 1 1 2 code',null];
 assert.equal(markLayers(marks,{x:10,y:15,w:200,h:400},plan.colors).length,3);
 const [{doc}]=createSeries({seed:37,width:1200,height:1200,brief:'Títol exacte «A la plaça».',plan:{...plan,marks,font:'url(unsafe)',align:'<script>'}});
 assert.equal(doc.title,'A la plaça');
 assert.equal(doc.layers[0].kind,'shape');
 assert.equal(doc.layers[2].shape,'star');
 assert.doesNotThrow(()=>readDesign(JSON.stringify(doc)));
});

test('album view changes skip undo and share images on disk while edits remain local to each page',async()=>{
 const [{newDesign,layer,readDesign,historyOf,projectFile,patchLayer,changeFormat},{},{},{pagesOf,insertPages,sameDesign,viewPage,changePage}]=await modules;
 const source='data:image/png;base64,AAAA';
 const one=newDesign('Mostra',1080,1080,'#ffffff',[layer('photo',{source}),layer('text',{text:'A'})]);
 const album=insertPages(one,[one,one,one]);
 const h=historyOf(album);
 const next=viewPage(album,3);
 assert.equal(sameDesign(album,next),true);
 h.view(next);assert.equal(h.canUndo,false);
 h.commit(patchLayer(next,2,{text:'B'}));
 assert.equal(sameDesign(album,h.current),false);
 const content=await projectFile(h.current).text();
 assert.equal(content.split(source).length,2);
 const opened=readDesign(content);
 assert.deepEqual(opened,h.current);
 assert.deepEqual(pagesOf(opened).map(x=>x.layers[1].text),['A','A','A','B']);
 assert.deepEqual(h.undo(),next);
 assert.deepEqual(h.redo(),opened);
 const resized=changeFormat(changePage(opened,'earlier'),2160,2160);
 assert.equal(resized.pageIndex,2);
 assert.ok(pagesOf(resized).every(d=>d.width===2160&&d.layers[0].w===600));
 for(const bad of [content.replace('@0','@1'),content.replace('data:image/png','data:image/svg+xml'),
  content.replace('"pageIndex":3','"pageIndex":-1'),content.replace('"pageIndex":3','"pageIndex":9')])assert.throws(()=>readDesign(bad));
 assert.throws(()=>insertPages(one,Array(65).fill(one)),/page-limit/);
});
