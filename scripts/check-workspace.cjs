// End-to-end tests against a compiled, embedded web app on temporary profiles.
// Usage: node scripts/check-workspace.cjs ./gregal [--electron] [--news] [--only=docs-deck,...]
// The optional news check requests public RSS for "Girona". All model
// endpoints are loopback fixtures, including when a real profile exists.
'use strict';
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {spawn}=require('node:child_process');
const {startGregal}=require('./isolated-gregal.cjs');
const binary=process.argv[2], options=process.argv.slice(3);
const fileChecks=['workspace-home','code-workspace','persistent','docs-library'];
const uiChecks=['local-setup','image-studio','design-studio','design-layout','design-print','design-save',
  'design-pages','design-ideas','design-series','design-carousel','design-elements','design-library',
  'docs-workspace','docs-sync','docs-compare','docs-suggestions','docs-rephrase','docs-inserts','docs-paper',
  'docs-sheet','docs-summary','docs-filters','docs-deck','docs-files','docs-ai'];
if(options.includes('--news'))uiChecks.push('news');
if(options.includes('--electron')){
  fileChecks.push('desktop-workspace');
  uiChecks.push('desktop-docs');
}

async function run(name,arg){
  console.log('\n• '+name);
  const env={...process.env};
  delete env.GREGAL_QA_LOCAL_TEXT;
  const child=spawn(process.execPath,[path.join(__dirname,'check-'+name+'.cjs'),arg],{
    env,stdio:'inherit',windowsHide:true
  });
  await new Promise((resolve,reject)=>{
    child.once('error',reject);
    child.once('exit',(code,signal)=>code===0?resolve():reject(Error('exit '+(signal||code))));
  });
}

async function isolated(name,program){
  const fixture=await startGregal(program,{setup:false,init:async({cli,url})=>{
    if(name==='local-setup')await cli('init');
    else await cli('config','local','--url',url,'--lang','ca','--model','local-writer','--image','flux2-klein-4b');
  }});
  try {
    await run(name,new URL(fixture.origin).port);
    assert.deepEqual(fixture.faults,[]);
    assert.equal(fixture.calls.length,0);
  } finally {await fixture.dispose();}
}

async function main(){
  if(!binary)throw Error('Provide a built Gregal binary.');
  const program=fs.realpathSync(binary);
  require.resolve('playwright');
  const tests=[...fileChecks,...uiChecks];
  const filter=options.find(a=>a.startsWith('--only='));
  const selected=filter?filter.slice(7).split(','):tests;
  for(const name of selected)if(!tests.includes(name))throw Error('Unknown or disabled check '+name);
  const failed=[];
  for(const name of selected){
    try{
      if(fileChecks.includes(name))await run(name,program);
      else await isolated(name,program);
    }catch(e){
      failed.push(name);
      console.error(name,e.message);
    }
  }
  console.log(`\n${selected.length-failed.length}/${selected.length} workspace checks passed`);
  if(failed.length)throw Error('Failed checks: '+failed.join(', '));
}
main().catch(e=>{console.error(e.message);process.exitCode=1;});
