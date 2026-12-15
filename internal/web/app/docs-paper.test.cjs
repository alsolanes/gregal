const assert = require('node:assert/strict');
const test = require('node:test');
const {dimensions,initial,errorOf,printCSS,points}=require('./docs-paper.js');
test('paper dimensions agree in the editor and CSS for named sizes',()=>{
  assert.equal(errorOf(initial),'');
  assert.deepEqual(dimensions(initial),[210,297]);
  const p={...initial,size:'Letter',landscape:true};
  assert.deepEqual(dimensions(p),[279.4,215.9]);
  assert.equal(points(279.4),792);
  assert.match(printCSS(p),/size:279.4mm 215.9mm/);
  assert.match(printCSS({...initial,left:33}),/margin:20mm 20mm 20mm 33mm/);
  assert.equal(printCSS(null),'');
  assert.equal(printCSS({...initial,size:'__proto__'}),'');
  for(const key of ['top','right','bottom','left','spacing']){
    for(const n of [0,8.5,undefined,1234,'12mm',NaN])assert.equal(printCSS({...initial,[key]:n}),'');
  }
  assert.equal(printCSS({...initial,size:'A5',top:59,bottom:56,landscape:true}),'');
});
test('margin content is quoted as a single string even with CSS syntax or HTML',()=>{
  const header='Reunió «Nord» 18/12';
  const p={...initial,header,numbered:true,footer:'"\\</style>"} body { background: red } /*'};
  const css=printCSS(p);
  assert.ok(css.includes(header));
  assert.doesNotMatch(css,/</);
  assert.doesNotMatch(css,/"\}/);
  assert.match(css,/\\22 \\5c \\3c /);
  assert.match(css,/counter\(page\)/);
  assert.match(css,/counter\(pages\)/);
  assert.ok(errorOf({...p,top:7}));
  assert.ok(errorOf({...p,bottom:6}));
  assert.ok(errorOf({...p,footer:'\n'}));
});
