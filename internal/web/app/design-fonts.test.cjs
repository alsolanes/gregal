const assert=require('node:assert/strict');
const test=require('node:test');

test('installed families are listed once, sorted, and odd names are left out',async()=>{
  const {familyNames}=await import('./design-fonts.js');
  const fonts=[{family:'Zilla Slab'},{family:'Avenir Next'},{family:'Avenir Next'},{family:'x"; drop'},{family:''},{family:'Söhne'}];
  assert.deepEqual(familyNames(fonts),['Avenir Next','Söhne','Zilla Slab']);
  assert.equal(familyNames(Array.from({length:900},(_,i)=>({family:'F'+i}))).length,600);
});

test('a text keeps the family it was set in and refuses names that could break out of CSS',async()=>{
  const {layer,newDesign,readDesign}=await import('./design-model.js');
  const make=face=>JSON.stringify(newDesign('T',800,600,'#ffffff',[{...layer('text'),face}]));
  assert.equal(readDesign(make('Avenir Next')).layers[0].face,'Avenir Next');
  assert.equal(readDesign(make('')).layers[0].face,'');
  for(const bad of ['a"b','x;y','a\\b','x'.repeat(65),' lead',7])assert.throws(()=>readDesign(make(bad)),String(bad));
});
