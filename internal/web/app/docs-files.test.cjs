const test=require('node:test');
const assert=require('node:assert/strict');
const t=(_,en)=>en;
const load=import('./docs-files.js');

test('only supported document imports within their backend size limits are submitted',async()=>{
  const {importIssue}=await load;
  for(const name of ['Cala.ODT','Pàgina.docx','Horari.mD','Pla.ods','Presentació.PotX']){
    assert.equal(importIssue({name,size:12},t),'');
  }
  for(const name of ['Cala.ods.exe','Biblioteca','Cala.doc','Dades.xls','desembre.txt.txt ']){
    assert.equal(importIssue({name,size:12},t),'Unsupported file type');
  }
  assert.equal(importIssue({name:'Dades.csv',size:8*1048576},t),'');
  assert.match(importIssue({name:'Dades.csv',size:8*1048576+1},t),/8 MB/);
  assert.match(importIssue({name:'Pla.ods',size:50*1048576+1},t),/50 MB/);
});

test('each editor exposes its supported formats and distinguishes the two PDF paths',async()=>{
  const {exportOptions,saveError}=await load;
  for(const [kind,want] of Object.entries({doc:['docx','odt','md','txt'],sheet:['xlsx','ods','csv','tsv'],deck:['pptx','odp']})){
    const opts=exportOptions(kind,t,true);
    assert.deepEqual(opts.map(([e])=>e),[...want,'pdf']);
    assert.equal(opts.at(-1)[1],'Save as PDF');
    assert.match(exportOptions(kind,t,false).at(-1)[1],/^Print/);
  }
  assert.match(saveError('extension','xlsx',t),/\.xlsx/);
  assert.match(saveError('version','docx',t),/document changed/);
  assert.match(saveError('changed','docx',t),/destination file/);
});
