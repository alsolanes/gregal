const assert=require('node:assert/strict');
const test=require('node:test');
const data=import('./design-data.js');

test('pasted rows split on tabs first, then semicolons, then commas',async()=>{
  const {parseRows}=await data;
  assert.deepEqual(parseRows('Mes\tVendes\nGener\t1,5\n\nFebrer\t2'),[['Mes','Vendes'],['Gener','1,5'],['Febrer','2']]);
  assert.deepEqual(parseRows('a; 1,5\nb; 2'),[['a','1,5'],['b','2']]);
  assert.deepEqual(parseRows('a, 1\nb, 2'),[['a','1'],['b','2']]);
  assert.equal(parseRows(Array(40).fill('x,1').join('\n')).length,10);
  assert.equal(parseRows('a,b,c,d,e,f,g')[0].length,5);
});

test('numbers are read the way people write them',async()=>{
  const {number,series}=await data;
  for(const [text,n] of [['12',12],['1,5',1.5],['1.234,5',1234.5],['1,234.5',1234.5],['40 %',40],['€ 1.200',1200],['1.25',1.25],['12.500.000',12500000],['-3',-3],['abc',null],['',null]]){
    assert.equal(number(text),n,text);
  }
  assert.deepEqual(series([['Gener','12'],['títol','sense número'],['7','Febrer'],['', '3']]),
    [{label:'Gener',value:12,text:'12'},{label:'Febrer',value:7,text:'7'},{label:'',value:3,text:'3'}]);
});

test('a table is one text per cell and a rule between rows, inside its frame',async()=>{
  const {tableLayers}=await data;
  const rect={x:100,y:200,w:800,h:300};
  const layers=tableLayers([['Mes','Vendes'],['Gener','12'],['Febrer','']],rect,'#ffffff','#112233');
  assert.equal(layers.filter(l=>l.kind==='text').length,5,'an empty cell adds nothing');
  assert.equal(layers.filter(l=>l.shape==='line').length,2);
  assert.equal(layers.find(l=>l.text==='Mes').weight,800);
  assert.equal(layers.find(l=>l.text==='12').align,'right');
  for(const l of layers)assert.ok(l.x>=rect.x-1&&l.y>=rect.y-1&&l.x+l.w<=rect.x+rect.w+1&&l.y+l.h<=rect.y+rect.h+1,JSON.stringify(l));
});

test('bars are as tall as their values and negative ones hang below zero',async()=>{
  const {barLayers}=await data;
  const rect={x:0,y:0,w:900,h:500};
  const layers=barLayers([{label:'a',value:10,text:'10'},{label:'b',value:5,text:'5'},{label:'c',value:-5,text:'-5'}],rect,'#ffffff',['#112233','#445566']);
  const bars=layers.filter(l=>l.kind==='shape');
  assert.equal(bars.length,3);
  assert.ok(Math.abs(bars[0].h-2*bars[1].h)<.001);
  assert.ok(Math.abs(bars[1].h-bars[2].h)<.001);
  assert.ok(Math.abs(bars[0].y+bars[0].h-bars[2].y)<.001,'both sides meet at the zero line');
  assert.deepEqual(bars.map(b=>b.fill),['#112233','#445566','#112233']);
  for(const l of layers)assert.ok(l.y>=rect.y-1&&l.y+l.h<=rect.y+rect.h+1&&l.w>=1&&l.h>=1,JSON.stringify(l));
});

test('pie slices cover the whole circle in order and skip what cannot be drawn',async()=>{
  const {pieSlices,pieLayers}=await data;
  const slices=pieSlices([{label:'a',value:1},{label:'zero',value:0},{label:'b',value:3},{label:'neg',value:-2}]);
  assert.deepEqual(slices.map(s=>s.label),['a','b']);
  assert.deepEqual(slices.map(s=>s.share),[.25,.75]);
  assert.ok(Math.abs(slices[0].from+Math.PI/2)<1e-9&&Math.abs(slices[1].to-1.5*Math.PI)<1e-9&&slices[0].to===slices[1].from);
  const layers=pieLayers(slices,'data:image/png;base64,eg==',{x:0,y:0,w:800,h:400},'#ffffff',['#112233','#445566']);
  assert.deepEqual(layers.map(l=>l.kind),['photo','shape','text','shape','text']);
  assert.equal(layers[2].text,'a · 25 %');
});
