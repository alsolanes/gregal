const test=require('node:test');
const assert=require('node:assert/strict');
const M=require('./sheet-model.js');
const {build}=require('./sheet-summary.js');

const data={cells:{A1:'Àrea',B1:'Mes',C1:'Cost',
  A2:'Taller',B2:'Maig',C2:'100',A3:'Port',B3:'Juny',C3:'50',A4:'Port',B4:'Juny',C4:'10'}};
const area=M.rangeOf('A1:C4');
const params={row:0,col:1,metric:2,fn:'SUM',live:true};

test('Live two-axis table below other content. The original source is unchanged',()=>{
  const b={...data,formats:{A10:{bold:true},C2:{number:'currency'}}};
  const {matrix,patch,live,area:where}=build(b,area,params);
  assert.deepEqual(matrix,[['Àrea','Maig','Juny'],['Taller',100,0],['Port',0,60]]);
  assert.ok(live);
  assert.equal(patch.cells.C14,'=SUMIFS($C$2:$C$4,$A$2:$A$4,$A14,$B$2:$B$4,C$12)');
  assert.equal(patch.formats.C14.number,'currency');
  assert.equal(M.label(where),'A12:C14');
  assert.equal(Object.keys(b.cells).length,12);
  assert.equal(b.cells.C14,undefined);
});

test('Single-axis, averages, empty cross-tab and row count',()=>{
  const {matrix,patch}=build(data,area,{...params,col:null,fn:'AVERAGE'});
  assert.equal(matrix[2][1],30);
  assert.equal(patch.cells.B8,'=IFERROR(AVERAGEIF($A$2:$A$4,$A8,$C$2:$C$4),"")');
  const avg=build(data,area,{...params,fn:'AVERAGE',live:false});
  assert.equal(avg.patch.cells.B8,'');
  assert.equal(avg.patch.cells.C8,'30');
  const one=build(data,area,{...params,col:null,fn:'COUNT'});
  assert.equal(one.patch.cells.B7,'=COUNTIF($A$2:$A$4,$A7)');
  assert.equal(one.matrix[2][1],2);
});

test('Filtered, ambiguous and non-numeric inputs keep exact values without formula injection',()=>{
  const filter=M.filterRows(data,{area,rules:[{col:2,op:'gt',input:25}]});
  const visible=build(data,area,params,'ca-ES',filter);
  assert.equal(visible.reason,'filter');
  assert.equal(visible.used,2);
  assert.equal(visible.patch.cells.C8,'50');
  const odd={cells:{...data.cells,A2:"'=SUM(E3:E4)",A3:'*',C4:'?',B1:"'=NOW()"},values:{A2:'=SUM(E3:E4)',B1:'=NOW()'}};
  const literal=build(odd,area,params);
  assert.equal(literal.live,false);
  assert.equal(literal.skipped,1);
  assert.equal(literal.patch.cells.A7,"'=SUM(E3:E4)");
  assert.ok(!Object.values(literal.patch.cells).some(s=>s.startsWith('=')));
});

test('Invalid groups, impossible destinations and unbounded ranges are rejected',()=>{
  assert.throws(()=>build(data,area,{...params,col:0}),/fields/);
  assert.throws(()=>build(data,area,{...params,fn:'OTHER'}),/fields/);
  assert.throws(()=>build(data,M.rangeOf('A1:D100000'),params),/range/);
  assert.throws(()=>build({cells:{...data.cells,D1048576:'End'}},area,params),/capacity/);
});
