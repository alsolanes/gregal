// Live smoke test. Use an isolated, keyless local-only server and synthetic
// workspace. Creates synthetic personal files and removes them in finally.
const assert=require('node:assert/strict');
const port=Number(process.argv[2]);
assert.ok(port>0&&port<65536);
const origin='http://127.0.0.1:'+port;
const request=async(path,data,method=data?'POST':'GET')=>{
  const r=await fetch(origin+path,{method,headers:{Origin:origin,'Content-Type':'application/json'},body:JSON.stringify(data),signal:AbortSignal.timeout(180000)});
  if(!r.ok)throw Error(r.status+' '+(await r.text()).slice(0,200));
  return r.headers.get('content-type')?.includes('text/event-stream')?r.text():r.json();
};
const plans=[
  ['doc','Crea un document breu en català amb el títol exacte «Taller de veles» com a capçalera gran i un paràgraf de dues frases. El taller és al Port de Roses el 17 de maig a les 19 h. No inventis preus ni contactes. No cerquis imatges.',d=>{
    const md=d.blocks.map(b=>b.md).join('\n');
    assert.match(md,/^# Taller de veles/m);assert.match(md,/Roses/);assert.match(md,/17 de maig/);assert.match(md,/19/);
  }],
  ['sheet','Al primer full, escriu a A1 Concepte, B1 Cost, A2 Sala, B2 90, A3 Material, B3 30, A4 Total i B4 una fórmula SUM que sumi B2 i B3. No afegeixis més dades. Comprova que el total és 120.',d=>{
    assert.equal(d.blocks.length,1);const b=d.blocks[0];assert.match(b.cells.B4,/^=SUM\(/i);assert.equal(b.values.B4,'120');
  }],
  ['deck','Crea exactament tres diapositives en català sobre el projecte Tramuntana. La primera és la portada «Tramuntana», la segona destaca «24» com a gran xifra de places, la darrera es titula «Gràcies». No facis cerques, no incloguis imatges ni canviïs el tema.',d=>{
    assert.equal(d.blocks.length,3);assert.match(d.blocks[0].slide.title,/Tramuntana/);assert.match(d.blocks[1].slide.number,/24/);assert.match(d.blocks[2].slide.title,/Gràcies/);
  }]
];
(async()=>{
  const info=await request('/api/persistent');
  if(!info.models.draft.local||!info.workspace.includes('Tramuntana'))throw Error('Use an isolated local workspace named Tramuntana.');
  for(const [kind,message,check] of plans){
    if(process.argv[3]&&process.argv[3]!==kind)continue;
    const created=await request('/api/docs?scope=mine',{kind,title:'QA '+kind});
    const url='/api/docs/'+created.id;
    try{
      const {target,local}=await request(url+'/ask?scope=mine');
      assert.ok(target&&local,'local Docs model required');
      const t=Date.now();
      const stream=await request(url+'/ask?scope=mine',{message,create:true,photos:false,target});
      const result=await request(url+'?scope=mine');
      const logs=stream.split(/\r?\n\r?\n/).filter(x=>/event:\s*(error|tool|done)/.test(x));
      console.log(kind,Date.now()-t,'ms',logs.join(' ').slice(-900));
      assert.ok(logs.some(x=>x.startsWith('event: done')));
      check(result);
      console.log(kind,'OK',result.blocks.length,'blocks',result.version,'versions');
    }catch(e){console.error(kind,e.message);process.exitCode=1;}
    finally{await request(url+'?scope=mine',undefined,'DELETE');}
  }
})().catch(err=>{console.error(err.message);process.exitCode=1;});
