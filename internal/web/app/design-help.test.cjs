const assert=require('node:assert/strict');
const test=require('node:test');
const {readFileSync}=require('node:fs');
const {join}=require('node:path');

test('the shortcut list names keys the Studio really handles',async()=>{
  const {shortcutList}=await import('./design-help.js');
  const studio=readFileSync(join(__dirname,'design-studio.js'),'utf8');
  for(const lang of [0,1]){
    const groups=shortcutList((ca,en)=>lang?en:ca);
    assert.equal(groups.length,4);
    for(const [title,rows] of groups){
      assert.ok(title);
      for(const [keys,what] of rows)assert.ok(keys&&what,title);
    }
  }
  // Each of these is read by the keyboard or pointer handlers.
  for(const mark of ["t:'text'","r:'shape-rect'","c:'shape-circle'","l:'shape-line'","g:e.shiftKey?'ungroup':'group'","d:'duplicate'","c:'copyStyle'","key==='?'","e.altKey&&!handle","key==='pageup'"]){
    assert.ok(studio.includes(mark),mark);
  }
  assert.ok(shortcutList((a,b)=>b,true).flatMap(g=>g[1]).some(([k])=>k.includes('⌘')));
});
