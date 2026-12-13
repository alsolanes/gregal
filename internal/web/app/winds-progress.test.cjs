const {test}=require('node:test');
const assert=require('node:assert/strict');
const fs=require('node:fs');
const src=fs.readFileSync(require.resolve('./winds-workspace.js'),'utf8');
const helpers=src.slice(src.indexOf(' function updateProgress('),src.indexOf(' function paintPending('));
const {updateProgress,progressLabel}=Function('t','stepLabel',helpers+';return {updateProgress,progressLabel}')((ca,en)=>ca,n=>'tool '+n);
test('model phases and retry are distinct and never expose arbitrary messages',()=>{
 const p={};
 for(const [phase,label] of [['model','Esperant resposta del model'],['thinking','El model està raonant'],['retry','Reintentant la connexió amb el model'],['tool','tool bash']]){
  updateProgress(p,{phase,tool:'bash',step:4},1000);
  assert.equal(progressLabel(p),label);
  assert.equal(p.step,4);
 }
 updateProgress(p,{phase:'private value'});
 assert.equal(progressLabel(p),'');
});
test('reopening and polling a thread preserves server elapsed and idle clocks',()=>{
 const p={resumed:true};
 for(const now of [400000,402500]){
  updateProgress(p,{phase:'model',idle_ms:now-120000,elapsed_ms:now-100000},now);
  assert.equal(p.lastEvent,120000);
  assert.equal(p.t0,100000);
 }
 p.syncLost=true;
 assert.match(progressLabel(p),/No es pot consultar/);
});
