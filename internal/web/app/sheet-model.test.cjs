const test=require('node:test');
const assert=require('node:assert/strict');
const M=require('./sheet-model.js');

test('addresses normalise locked references and respect worksheet limits',()=>{
  const edge={c:16383,r:1048576};
  assert.deepEqual(M.parse('$xfd$1048576'),edge);
  assert.equal(M.address(edge),'XFD1048576');
  assert.equal(M.parse('A0'),null);
  assert.equal(M.parse('XFE1'),null);
  assert.equal(M.parse('A1048577'),null);
  assert.equal(M.label(M.rangeOf('ca15:B8')),'B8:CA15');
  assert.deepEqual(M.extent({cells:{A7:'a'},formats:{C10:{bold:true},B20:{italic:true}}}),{c:2,r:20});
  const all=M.rangeOf('A1:XFD1048576');
  assert.throws(()=>M.keys(all),RangeError);
  assert.throws(()=>M.clipboard({},all),RangeError);
  assert.throws(()=>M.fillDown({},all),RangeError);
  assert.ok(M.stats({},all).limited);
});

test('references move in formulas but names, absolute parts and quoted strings do not',()=>{
  const input=`=LOG10($A2)+A$2+$C$7+SUM('Zone A1'!X3:Z4)+Set1!Q1+"A2""B3"+A3_B2+TaulaB2`;
  assert.equal(M.shift(input,1,2),`=LOG10($A4)+B$2+$C$7+SUM('Zone A1'!Y5:AA6)+Set1!R3+"A2""B3"+A3_B2+TaulaB2`);
  assert.equal(M.shift('A1 is here',1,1),'A1 is here');
  assert.equal(M.shift('=XFD1048576+A1',1,1),'=#REF!+B2');
  assert.equal(M.shift('=A1',-1,0),'=#REF!');
  assert.equal(M.shift("='O''B2'!A1",1,1),"='O''B2'!B2");
});

test('formulas from the system clipboard are literal and multiline quoted TSV survives',()=>{
  const t='"nom\tcomplet"\t"un ""sí""\ndos"\r\n=1+2\t00015\r\n1234567890123456\t-3.5\r\n';
  const {patch,end}=M.paste({c:2,r:4},t);
  assert.deepEqual(patch.cells,{C4:'nom\tcomplet',D4:'un "sí"\ndos',C5:"'=1+2",D5:"'00015",C6:"'1234567890123456",D6:'-3.5'});
  assert.deepEqual(end,{c:3,r:6});
  assert.equal(patch.formats,undefined);
  assert.throws(()=>M.paste({c:M.LAST_COL,r:1},'a\tb'),RangeError);
  assert.throws(()=>M.paste({c:0,r:1},'\n'.repeat(50001)),RangeError);
  assert.throws(()=>M.paste({c:0,r:1},'x'.repeat(4*1024*1024+1)),RangeError);
});
test('in-view clipboard and fill preserve formats, adjust formulas and expose only computed text',()=>{
  const source={cells:{A1:'8',B1:'=A1*2',C1:"'=1+1"},values:{B1:'16',C1:'=1+1'},formats:{B1:{bold:true}}};
  const data=M.clipboard(source,M.rangeOf('A1:C1'));
  assert.equal(data.text,"8\t16\t'=1+1");
  const dest={c:1,r:5},update=M.paste(dest,data.text,data);
  assert.equal(update.patch.cells.C5,'=B5*2');
  assert.deepEqual(update.patch.formats.C5,{bold:true});
  assert.equal(M.paste(dest,data.text,{...data,cut:true}).patch.cells.C5,'=A1*2');
  const fill=M.fillDown(source,M.rangeOf('A1:B4'));
  assert.equal(fill.cells.A4,'8');
  assert.equal(fill.cells.B4,'=A4*2');
  assert.deepEqual(fill.formats.B3,{bold:true});
  assert.equal(fill.cells.A1,undefined);
});
const budget={
  cells:{A1:'Item',B1:'Cost',C1:'Tax',A2:'Books',B2:'54,4',C2:'=B2*0.1',A3:'Food',B3:'10',A4:'Spare',D1:"'101"},
  formats:{B2:{number:'currency'},C2:{bold:true}},values:{C2:'5.44',D1:'101'}
};
test('numbers, labels, linked series and selections use displayed values',()=>{
  assert.equal(M.number('1.000,5'),1000.5);
  assert.equal(M.number('10%'),0.1);
  assert.equal(M.number('10,1,5'),null);
  assert.match(M.display(budget,'B2','ca-ES'),/^54,40\s€$/u);
  const a=M.rangeOf('A1:D4'),stats=M.stats(budget,a);
  assert.equal(stats.used,10);
  assert.equal(stats.count,3);
  assert.ok(Math.abs(stats.sum-69.84)<1e-10);
  const chart=M.series(budget,{type:'column',range:'A1:C4'});
  assert.deepEqual(chart.categories,['Books','Food','Spare']);
  assert.deepEqual(chart.series,[{name:'Cost',values:[54.4,10,0]},{name:'Tax',values:[5.44,0,0]}]);
  assert.equal(M.series(budget,{type:'pie',range:'A1:C4'}).series.length,1);
  assert.equal(M.series(budget,{type:'line',range:'A1:A4'}),null);
  assert.equal(M.series(budget,{type:'column',range:'A1:Z50'}),null);
});
test('stable sorting moves accompanying styles and relative formulas, blanks stay last',()=>{
  const a=M.rangeOf('A1:C4'),sorted=M.sortRows(budget,a,1,1,true);
  assert.equal(sorted.cells.A1,undefined);
  assert.equal(sorted.cells.A2,'Food');
  assert.equal(sorted.cells.C3,'=B3*0.1');
  assert.deepEqual(sorted.formats.C3,{bold:true});
  assert.equal(sorted.cells.A4,'Spare');
  const desc=M.sortRows(budget,a,1,-1,true);
  assert.equal(desc.cells.A2,'Books');assert.equal(desc.cells.A4,'Spare');
  const revert=M.inverse(budget,{...sorted,widths:{A:144},charts:[],frozen:true});
  assert.deepEqual(revert.formats.B2,{number:'currency'});
  assert.equal(revert.cells.B4,'');assert.equal(revert.widths.A,0);
  assert.equal(revert.frozen,false);
  assert.deepEqual(revert.charts,[]);
});

const filterData={
  cells:{A1:'Port',B1:'Cost',C1:'Cost final',A2:'El Port',B2:'250',C2:'=B2*2',A3:'Roses',B3:'75',C3:'=B3*2',
    A4:'Port de la Selva',B4:'100',C4:'=B4*2',A5:'Portbou',B5:'32',C5:'=B5*2',A6:'Pals',B6:'150',C6:'=B6*2',
    A7:'Conservació',B7:'2300'},
  formats:{B2:{number:'currency'}},values:{C2:'500',C3:'150',C4:'200',C5:'64',C6:'300'}
};
const portFilter=()=>M.filterRows(filterData,{area:M.rangeOf('A1:C6'),rules:[
  {col:0,op:'contains',input:'PORT'},{col:1,op:'ge',input:'100,00'}]});

test('filter positions preserve addresses before, in and after a hidden range',()=>{
  const f=portFilter();
  assert.equal(f.matches,2);assert.equal(f.hidden,3);
  assert.deepEqual([...M.rowsOf(M.rangeOf('A1:A8'),f)],[1,2,4,7,8]);
  for(let n=1;n<100;n++)assert.equal(f.slot(f.at(n)),n);
  assert.equal(f.snap(3,-1),2);assert.equal(f.snap(3),4);assert.equal(f.snap(6),7);
  assert.equal(f.slot(60000),59997);
  assert.equal(f.at(59997),60000);
  assert.deepEqual(M.keys(M.rangeOf('B2:C6'),f),['B2','C2','B4','C4']);
  assert.deepEqual(M.stats(filterData,M.rangeOf('B2:B6'),f),{sum:350,count:2,used:2,average:175});
  assert.equal(M.visibleSize(M.rangeOf('B5:C6'),f),0);
  assert.equal(M.stats(filterData,M.rangeOf('C2:C6'),f).sum,700);
  const chart=M.series(filterData,{type:'bar',range:'A1:B6'},f);
  assert.deepEqual(chart.categories,['El Port','Port de la Selva']);
  assert.deepEqual(chart.series[0].values,[250,100]);
});

test('copy and paste skip hidden rows in either direction and adjust formulas from the original row',()=>{
  const f=portFilter();
  const data=M.clipboard(filterData,M.rangeOf('C2:C6'),f);
  assert.equal(data.text,'500\n200');
  assert.deepEqual(M.paste({r:2,c:3},null,data).patch.cells,{D2:'=C2*2',D3:'=C3*2'});
  const rich=M.paste({r:2,c:3},null,data,f);
  assert.deepEqual(rich.patch.cells,{D2:'=C2*2',D4:'=C4*2'});
  assert.deepEqual(rich.end,{r:4,c:3});
  const plain=M.paste({r:2,c:1},'45\n=2\n3',null,f);
  assert.deepEqual(plain.patch.cells,{B2:'45',B4:"'=2",B7:'3'});
  const fill=M.fillDown(filterData,M.rangeOf('C2:C7'),f);
  assert.deepEqual(fill.cells,{C4:'=B4*2',C7:'=B7*2'});
});

test('visible exports quote CSV safely, use formula results and never include hidden rows',()=>{
  const b={...filterData,cells:{...filterData.cells,A2:'=1+1',A4:'Port, "La Selva"'},values:{...filterData.values,A2:'=1+1'}};
  const csv=M.visibleCSV(b,portFilter());
  assert.equal(csv,'Port,Cost,Cost final\r\n\'=1+1,250,500\r\n"Port, ""La Selva""",100,200\r\n');
  assert.ok(!csv.includes('Roses'));
});

test('filter operators handle accents, numeric thresholds, percentages and empty results',()=>{
  const area=M.rangeOf('A1:B8');
  const view=(col,op,input)=>M.filterRows(filterData,{area,rules:[{col,op,input}]});
  assert.equal(view(0,'eq','Conservacio\u0301').matches,1);
  assert.equal(view(0,'filled').matches,6);
  assert.equal(view(0,'empty').matches,1);
  assert.equal(view(1,'lt','90').matches,2);
  assert.equal(view(1,'gt','250').matches,1);
  const zero=view(0,'eq','Girona');
  assert.equal(zero.matches,0);
  assert.deepEqual([...M.rowsOf(area,zero)],[1]);
  assert.equal(zero.snap(2,-1),1);assert.equal(zero.snap(2,1),9);
  assert.throws(()=>view(1,'lt','3p'),TypeError);
  const percentages=M.filterRows({cells:{A2:'0.3',A3:'0.1'}},{area:M.rangeOf('A1:A3'),rules:[{col:0,op:'gt',input:'25%'}]});
  assert.equal(percentages.at(2),2);
  const end=M.filterRows({},{area:M.rangeOf('A1048574:B1048576'),rules:[{col:0,op:'filled'}]});
  assert.equal(end.snap(M.LAST_ROW),M.LAST_ROW-2);
  assert.throws(()=>M.paste({c:0,r:M.LAST_ROW-2},'a\nb',null,end),RangeError);
});
test('landscape print bands fit A4, repeat the first selected column and keep every other column once',()=>{
  const area=M.rangeOf('C3:AJ22');
  const bands=M.printBands({widths:{C:440,F:48}},area);
  assert.ok(bands.length>2);
  assert.ok(bands.every(cols=>cols[0].c===2&&cols.length<=12&&cols.reduce((sum,c)=>sum+c.width,0)<=1300));
  const order=bands.flatMap(cols=>cols.slice(1).map(x=>x.c));
  assert.deepEqual(order,Array.from({length:area.right-2},(_,i)=>i+3));
});
