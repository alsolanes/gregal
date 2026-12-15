const assert=require('node:assert/strict');
const test=require('node:test');
const mod=import('./docs-diff.js');
const snapshot=(kind,blocks)=>({id:'doc',kind,blocks,title:'Vent'});
test('word changes reconstruct both exact paragraphs, including punctuation, markup, emoji and spacing',async()=>{
  const {spans}=await mod;
  for(const [a,b] of [['Els  núvols! 👋🏻','Els núvols! 🙂'],['','**vent**'],['a',''],['3 5 5 6','5 3 6'],['\n\n','  \n'],['# Àrea de joc','## Àrea de Joc'],['a'.repeat(3600),'b'.repeat(4000)],['c '.repeat(4000),'d!'.repeat(7000)]]){
    const changes=spans(a,b);
    assert.equal(changes.filter(x=>x.op!=='new').map(x=>x.text).join(''),a);
    assert.equal(changes.filter(x=>x.op!=='old').map(x=>x.text).join(''),b);
  }
  assert.deepEqual(spans('A les 5','A les 8'),[{op:'same',text:'A les '},{op:'old',text:'5'},{op:'new',text:'8'}]);
});
test('stable IDs are compared across additions, formatting, removed text and long paragraphs',async()=>{
  const {compareVersions}=await mod;
  const long='a'.repeat(6000);
  const a=snapshot('doc',[{id:'one',md:'# Text'},{id:'two',md:long+'vell'+long},{id:'three',md:'Fora'}]);
  const b=snapshot('doc',[{id:'zero',md:'<img onerror=alert()>'},a.blocks[0],{id:'two',md:long+'actual'+long}]);
  const c=compareVersions(a,b);
  assert.equal(c.total,3);
  assert.deepEqual(c.items.filter(r=>r.part).map(r=>r.part),[{block:'two'},{block:'three',reinsert:true}]);
  assert.match(c.items[1].from,/vell/);assert.match(c.items[1].to,/actual/);
  assert.ok(c.items[1].clipped);
  assert.throws(()=>compareVersions(a,{...b,id:'other'}));
});
test('worksheets separate cell and style edits from derivative results and renamed references',async()=>{
  const {compareVersions}=await mod;
  const a=snapshot('sheet',[{id:'s',name:'Pla',cells:{A1:'2',A2:'=A1*2',A3:'=Altre!A1'},values:{A1:'2',A2:'4',A3:'3'},formats:{C3:{bold:true}}}]);
  const b=snapshot('sheet',[{id:'s',name:'Nou',cells:{A1:'3',A2:'=A1*2'},values:{A1:'3',A2:'6'},formats:{C3:{fill:'#0f0102'}}}]);
  const c=compareVersions(a,b);
  assert.equal(c.counts.calculated,1);
  assert.deepEqual(c.items.filter(r=>r.part).map(r=>r.part.cell),['A1','C3']);
  assert.ok(c.items.find(r=>r.label.includes('A3')).reason);
  assert.equal(c.items.find(r=>r.label.includes('C3')).from,'Bold');
  const limited=compareVersions(a,b,undefined,2);
  assert.equal(limited.truncated,true);assert.equal(limited.total,c.total);
});
test('a change in speaker notes is visible without marking ordering as slide content',async()=>{
  const {compareVersions}=await mod;
  const a=snapshot('deck',[{id:'x',slide:{title:'Pla',notes:'Truca'}},{id:'y',slide:{title:'Final'}}]);
  const b=snapshot('deck',[a.blocks[1],{id:'x',slide:{title:'Pla',notes:'Envia'}}]);
  const c=compareVersions(a,b);
  assert.equal(c.total,3);assert.deepEqual(c.items.filter(r=>r.part).map(r=>r.part),[{block:'x'}]);
  assert.match(c.items[2].from,/Truca/);
});
