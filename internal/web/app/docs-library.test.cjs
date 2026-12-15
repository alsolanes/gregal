const assert=require('node:assert/strict');
const test=require('node:test');
const lib=import('./docs-library.js');
test('library filters without changing the source order, preserving scope and types',async()=>{
  const {visibleFiles}=await lib;
  const items=[
    {id:'one',title:'Acta 12 d’agost',updated:'2026-02-01'},
    {id:'two',title:'Acta 3 de març',updated:'2026-02-11'},
    {id:'three',kind:'sheet',title:'Calendari de març',updated:'2026-02-02'},
  ];
  const ids=x=>visibleFiles({items,files:{two:{starred:true,folder:'dades'},three:{folder:'dades'}},folder:'all',...x}).map(d=>d.id);
  assert.deepEqual(ids({}),['two','three','one']);
  assert.deepEqual(ids({sort:'title'}),['two','one','three']);
  assert.deepEqual(ids({sort:'old'}),['one','three','two']);
  assert.deepEqual(ids({folder:'dades',query:'marc   ACTA'}),['two']);
  assert.deepEqual(ids({folder:'none'}),['one']);
  assert.deepEqual(ids({folder:'star'}),['two']);
  assert.deepEqual(ids({kind:'sheet',query:'març'}),['three']);
  assert.deepEqual(ids({folder:'star',kind:'sheet'}),[]);
  assert.deepEqual(items.map(i=>i.id),['one','two','three']);
});
test('trash dates control the sort order in recovery',async()=>{
  const {visibleFiles}=await lib;
  const items=[
    {id:'one',updated:'2026-11-05',removed:'2026-11-09'},
    {id:'two',updated:'2026-10-25',removed:'2026-11-10'},
  ];
  assert.deepEqual(visibleFiles({items,folder:'bin',files:{}}).map(d=>d.id),['two','one']);
});
