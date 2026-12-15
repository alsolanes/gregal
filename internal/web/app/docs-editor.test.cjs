const test=require('node:test');
const assert=require('node:assert/strict');
const pm=require('./vendor/prosemirror.min.js');
const { editor, toDoc, toMd }=require('./doc-view.js');
const { measure, matches, replaceMatches }=require('./docs-editor.js');

function fixture(batch){
  const blocks=[{id:'a',md:'# Del mar',version:1},{id:'b',md:'El **mar** i l’aire.',version:1}];
  const status=[],errors=[];
  const ed=editor({version:1,blocks},{batch,status:(n,v)=>status.push([n,v]),error:m=>errors.push(m)});
  return {ed,status,errors};
}
test('search over rich text respects UTF-16 offsets, literals and case',()=>{
  const doc=toDoc([{id:'b',md:'🪶 Ma**ri**na i marina més **mar**. [a.b](https://example.org)'}]);
  assert.equal(matches(doc,'marina',true).length,1);
  assert.equal(matches(doc,'a.b').length,1);
  assert.equal(matches(doc,'a+b').length,0);
  assert.equal(matches(doc,'').length,0);
  const hits=matches(doc,'marina');
  assert.equal(hits.length,2);
  assert.equal(doc.textBetween(hits[0].from,hits[0].to),'Marina');
  assert.equal(measure(doc).chars,[...doc.textContent].length);
});

test('one replace-all across headings, marks and paragraphs is one undoable save',async()=>{
  const calls=[];
  const {ed,status}=fixture(async ops=>{calls.push(ops);return {status:200,body:{version:2,inserted:[]}};});
  const m=measure(ed.state.doc);
  assert.equal(m.words,6);
  assert.equal(m.headings[0].text,'Del mar');
  ed.dispatch(replaceMatches(ed.state,matches(ed.state.doc,'mar'),'riu'));
  assert.equal(ed.dirty,true);assert.equal(await ed.flush(),true);
  assert.equal(calls.length,1);
  assert.deepEqual(calls[0].map(c=>c.md),['# Del riu','El **riu** i l’aire.']);
  assert.deepEqual(status.map(x=>x[0]),['pending','saving','saved']);
  assert.equal(ed.dirty,false);
  ed.run(pm.undo);
  assert.equal(ed.state.doc.child(1).textContent,'El mar i l’aire.');
  ed.destroy();
});
test('flush waits for outstanding save and the next typed word',async()=>{
  let release;
  const calls=[];
  const {ed}=fixture(async edits=>{
    calls.push(edits);
    if(calls.length===1)await new Promise(r=>release=r);
    return {status:200,body:{version:calls.length+1,inserted:[]}};
  });
  ed.dispatch(ed.state.tr.insertText('a',1));
  const first=ed.flush();
  assert.equal(calls.length,1);
  ed.dispatch(ed.state.tr.insertText('b',2));
  const second=ed.flush();
  assert.equal(second,first);
  release();
  assert.equal(await second,true);
  assert.equal(calls[1][0].base_version,2);
  assert.equal(calls[1][0].md,'# abDel mar');
  assert.equal(ed.dirty,false);
});
test('late batch event does not duplicate pasted blocks and retry keeps content',async()=>{
  const log=[];
  const {ed,errors}=fixture(async ops=>{
    log.push(ops);
    if(log.length===1)throw Error('offline');
    return {status:200,body:{version:2,inserted:ops.map((op,i)=>({key:op.key,id:'i'+i}))}};
  });
  const a=ed.state.doc.content.size;
  const pasted=toDoc([{md:'Hola'},{md:'Adeu'}]).content;
  ed.dispatch(ed.state.tr.insert(a,pasted));
  assert.equal(await ed.flush(),false);
  assert.equal(ed.dirty,true);
  assert.deepEqual(errors,['offline']);
  assert.equal(await ed.flush(),true);
  assert.deepEqual(log[1].map(op=>op.md),['Hola','Adeu']);
  assert.deepEqual(log[1].map(op=>op.after),['b','b']);
  ed.apply({op:'batch',version:2,batch:log[1].map((op,i)=>({op:'insert',block:{id:'i'+i,md:op.md,version:2},version:2,after:op.after}))});
  assert.equal(ed.state.doc.childCount,4);
  assert.equal(ed.state.doc.lastChild.attrs.id,'i1');
  assert.equal(await ed.flush(),true);
  assert.equal(log.length,2);
});
test('a concurrent replacement stops navigation and accepts an explicit resolution',async()=>{
  const {ed}=fixture(async()=>({status:409,body:{block:{id:'a',md:'# Nou',version:2}}}));
  ed.dispatch(ed.state.tr.insertText('Text',1));
  assert.equal(await ed.flush(),false);
  assert.equal(ed.dirty,true);
  assert.equal(ed.conflicts.size,1);
  assert.equal(await ed.useTheirs('a'),true);
  assert.equal(ed.state.doc.firstChild.textContent,'Nou');
  assert.equal(ed.dirty,false);
});
test('document directives survive editing without turning escaped text into a directive',()=>{
  for (const md of ['[TOC]','[pagebreak]','\\[TOC\\]']){
    const doc=toDoc([{id:'x',md}]);
    assert.equal(toMd(doc.content.content),md);
  }
});
test('a lost response, echoed inserts and later typing replay one identical operation before the next change',async()=>{
  const log=[];
  const {ed}=fixture(async(ops,id)=>{
    log.push({ops:JSON.parse(JSON.stringify(ops)),id});
    if(log.length===1){
      ed.apply({op:'insert',block:{id:'saved',md:ops[0].md,version:2},version:2,after:ops[0].after});
      throw Error('after commit');
    }
    const inserted=ops.filter(o=>o.op==='insert').map(op=>({id:'saved',key:op.key}));
    return {status:200,body:{version:log.length,inserted}};
  });
  const a=ed.state.doc.content.size;
  ed.dispatch(ed.state.tr.insert(a,toDoc([{md:'Hola'}]).content));
  assert.equal(await ed.flush(),false);
  assert.equal(ed.state.doc.childCount,3);
  assert.equal(ed.dirty,true);
  ed.dispatch(ed.state.tr.insertText(' món',ed.state.doc.content.size-1));
  assert.equal(await ed.flush(),true);
  assert.equal(log.length,3);
  assert.match(log[0].id,/^[a-f0-9]{32}$/);
  assert.deepEqual(log[0],log[1]);
  assert.notEqual(log[1].id,log[2].id);
  assert.deepEqual(log[2].ops,[{op:'replace',block:'saved',base_version:2,md:'Hola món'}]);
  assert.equal(ed.state.doc.childCount,3);
  assert.equal(ed.dirty,false);
});
