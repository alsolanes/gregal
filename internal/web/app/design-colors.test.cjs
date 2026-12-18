const assert=require('node:assert/strict');
const test=require('node:test');

const store=()=>{const m=new Map();return {getItem:k=>m.get(k)??null,setItem:(k,v)=>m.set(k,v)};};

test('own colours are kept newest first, without repeats, and can be removed',async()=>{
  const {savedColors,keepColor,dropColor}=await import('./design-colors.js');
  const s=store();
  assert.deepEqual(savedColors(s),[]);
  keepColor('#FF0000',s);keepColor('#00ff00',s);keepColor('#ff0000',s);
  assert.deepEqual(savedColors(s),['#ff0000','#00ff00']);
  assert.deepEqual(keepColor('red',s),['#ff0000','#00ff00'],'only colour codes are stored');
  assert.deepEqual(dropColor('#FF0000',s),['#00ff00']);
  for(let i=0;i<30;i++)keepColor('#0000'+String(i).padStart(2,'0'),s);
  assert.equal(savedColors(s).length,14);
  assert.equal(savedColors(s)[0],'#000029');
});

test('a damaged or missing store gives no colours instead of failing',async()=>{
  const {savedColors,keepColor}=await import('./design-colors.js');
  assert.deepEqual(savedColors({getItem:()=>'{not json'}),[]);
  assert.deepEqual(savedColors({getItem:()=>'["#fff","javascript:1","#123456"]'}),['#123456']);
  assert.deepEqual(savedColors(null),[]);
  assert.deepEqual(keepColor('#123456',{getItem:()=>null,setItem(){throw Error('full');}}),['#123456']);
});
