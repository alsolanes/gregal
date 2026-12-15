const assert=require('node:assert/strict');
const test=require('node:test');
const model=import('./code-model.js');

test('editor text round-trips the BOM, trailing blanks and line endings',async()=>{
  const {parseSource,rawSource}=await model;
  for(const raw of ['','\uFEFF','x\r\n','a\n\nb\n','\uFEFFα\r\nμεταβλητή\r\n','x\ry\r','one\r\ntwo\nthree\rfour','🌊\nα\n\n']){
    const meta=parseSource(raw);
    assert.doesNotMatch(meta.text,/\r/);
    assert.equal(rawSource(meta,meta.text),raw);
  }
  assert.equal(rawSource(parseSource('\uFEFFα\r\n'),'α\nβ\n'),'\uFEFFα\r\nβ\r\n');
});

test('project search prioritizes filenames and accepts several path components',async()=>{
  const {pathsForSearch,fileLanguage}=await model;
  const paths=['vent/long.go','test_vent.go','tools/vent.go','test/vent/other.go','vent.go'];
  assert.deepEqual(pathsForSearch(paths,'VENT',3),{total:5,paths:['vent.go','tools/vent.go','test_vent.go']});
  assert.deepEqual(pathsForSearch(paths,'test\\vent .GO').paths,[paths[3]]);
  assert.equal(fileLanguage('src/Component.TSX').mode,'typescript');
  assert.equal(fileLanguage('tmp/constructor').mode,'');
  assert.equal(fileLanguage('file.unknown').mode,'');
});

test('selection references carry the exact lines, including embedded fences',async()=>{
  const {snippet}=await model;
  assert.equal(snippet('src/vent.go',{start:3,end:3,selection:'x'}),'@src/vent.go:3\n```go\nx\n```\n');
  assert.equal(snippet('x.md',{start:1,end:3,selection:'example\n```\ntext\n'}),'@x.md:1-3\n````markdown\nexample\n```\ntext\n````\n');
  assert.equal(snippet('x.md',{}),'@x.md ');
});

test('independent source lines merge in memory, conflicting edits stay separate',async()=>{
  const {mergeSeparate}=await import('./code-editor.js');
  const base='one\ntwo\nthree\nfour\n';
  const left=base.replace('two','2'),right=base.replace('four','4');
  const both='one\n2\nthree\n4\n';
  assert.equal(mergeSeparate(base,left,right),both);
  assert.equal(mergeSeparate(base,right,left),both);
  assert.equal(mergeSeparate(base,both,left),both);
  assert.equal(mergeSeparate(base,left+'final line\n',right),both+'final line\n');
  assert.equal(mergeSeparate(base,base.replace('two','2'),base.replace('two','second')),null);
  assert.equal(mergeSeparate(base,'1'+base,'#'+base),null);
  assert.equal(mergeSeparate(base,base.replace('w','W'),base.replace('tw','⊃')),null);
  assert.equal(mergeSeparate('😀\nβ\nγ','😁\nβ\nγ','😀\nβ\nΓ'),'😁\nβ\nΓ');
});
