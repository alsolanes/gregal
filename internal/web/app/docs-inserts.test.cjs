const test=require('node:test');
const assert=require('node:assert/strict');
const pm=require('./vendor/prosemirror.min.js');
const { editor, safeLink, toMd, imageSize }=require('./doc-view.js');
const {linkTarget,changeLink,changeImage}=require('./docs-inserts.js');
function setup(md){
  const ed=editor({version:1,blocks:[{id:'a',md,version:1}]},{});
  return {ed,md:()=>toMd(ed.state.doc.content.content),select:(a,b=a)=>ed.dispatch(ed.state.tr.setSelection(pm.TextSelection.create(ed.state.doc,a,b)))};
}
test('link targets accept websites and email addresses without local or script schemes',()=>{
  assert.equal(safeLink('exemple.cat/ruta',true),'https://exemple.cat/ruta');
  assert.equal(safeLink('hola@exemple.cat',true),'mailto:hola@exemple.cat');
  for(const name of ['javascript:alert(1)','file:///tmp/Notes','https://user@exemple.cat','mailto:a@b.cat?body=%0dheader','data:text/html,test','http:\\bad','x y','\n']){
    assert.equal(safeLink(name,true),'',name);
  }
});
test('editing a link inside mixed formatting keeps the label and adjacent text',()=>{
  const {ed,md,select}=setup('Un [llibre **nou**](https://exemple.cat/a) aquí.');
  try{
    select(12);
    const target=linkTarget(ed.state);
    assert.equal(target.label,'llibre nou');
    ed.dispatch(changeLink(ed.state,target,'exemple.cat/b',target.label));
    assert.equal(md(),'Un [llibre **nou**](https://exemple.cat/b) aquí.');
    ed.dispatch(changeLink(ed.state,linkTarget(ed.state),'',''));
    assert.equal(md(),'Un llibre **nou** aquí.');
    select(1);
    ed.dispatch(changeLink(ed.state,linkTarget(ed.state),'hola@exemple.cat','Contacte'));
    assert.match(md(),/^\[Contacte\]\(mailto:hola@exemple.cat\)/);
  }finally{ed.destroy();}
});
test('a picture size stays in Markdown, an ordinary title is not a size',()=>{
  const {ed,md}=setup('![Mar](images/fa.png)');
  try{
    ed.dispatch(changeImage(ed.state,1,'Mar i sal',55,'right'));
    assert.equal(md(),'![Mar i sal](images/fa.png "width=55%")\n{align=right}');
    const read=setup(md());
    assert.equal(imageSize(read.ed.state.doc.firstChild.firstChild.attrs.title),55);
    assert.equal(imageSize('width=101%'),0);
    assert.equal(imageSize('Example'),0);
    assert.equal(read.md(),md());
  }finally{ed.destroy();}
});
