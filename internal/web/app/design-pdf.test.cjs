const assert=require('node:assert/strict');
const test=require('node:test');
const {inflateSync}=require('node:zlib');
const pdf=import('./design-pdf.js');
const poster={width:1080,height:1350};

test('poster preview and print dimensions match each paper including rotated bleed',async()=>{
  const {printPlan,cropMarks,PAPER}=await pdf;
  const normal=printPlan(poster);
  assert.equal(normal.pixelWidth,2480);
  assert.equal(normal.pixelHeight,3508);
  assert.equal(normal.clipped,false);
  assert.deepEqual(cropMarks(normal),[]);
  assert.equal(printPlan({width:1920,height:1080}).width,297);
  assert.throws(()=>printPlan(poster,{paper:'__proto__'}));
  assert.throws(()=>printPlan(poster,{dpi:2400}));
  for(const paper of Object.keys(PAPER))for(const orientation of ['portrait','landscape']) {
    const fit=printPlan(poster,{paper,orientation,margin:10});
    assert.ok(Math.min(fit.x,fit.y)>=9.9999);
    assert.equal(fit.clipped,false);
    const p=printPlan(poster,{paper,orientation,margin:10,fit:'cover',marks:true});
    assert.equal(p.margin,0);
    assert.equal(p.bleed,3);
    assert.equal(p.imageWidth,p.width+6);
    assert.equal(p.mediaHeight,p.height+16);
    assert.ok(Math.max(p.x,p.y)<.00001);
    assert.ok(p.pixelWidth*p.pixelHeight<19e6);
    assert.equal(cropMarks(p).length,8);
    for(const [x,y,a,b] of cropMarks(p)){
      for(const [i,j] of [[x,y],[a,b]]){
        assert.ok(i>=0&&i<=p.mediaWidth&&j>=0&&j<=p.mediaHeight);
        assert.ok(i<5||i>p.mediaWidth-5||j<5||j>p.mediaHeight-5);
      }
    }
  }
});

test('lossless RGB strips and byte-accurate PDF offsets',async()=>{
  const {printPlan,pagePDF,deflateCanvas}=await pdf;
  const ctx={getImageData:(x,y,w,h)=>{
    assert.ok(h<=96);
    return {data:Uint8Array.from({length:4*w*h},(_,i)=>[12,42,(y+Math.floor(i/(4*w)))%256,255][i%4])};
  }};
  const canvas={width:9,height:321,getContext:()=>ctx};
  const ctrl=new AbortController(),progress=[];
  const data=await deflateCanvas(canvas,ctrl.signal,x=>progress.push(x));
  assert.equal(progress.length,4);
  assert.equal(progress.at(-1),1);
  const bytes=inflateSync(data);
  assert.equal(bytes.length,9*321*3);
  assert.deepEqual([...bytes.subarray(9*96*3,9*96*3+3)],[12,42,96]);
  const plan=printPlan(poster,{fit:'cover',marks:true});
  const file=pagePDF({...plan,pixelWidth:9,pixelHeight:321},data);
  const raw=Buffer.from(await file.arrayBuffer()).toString('latin1');
  assert.match(raw,/^%PDF-1\.4/);
  const xref=Number(/startxref\n(\d+)\n%%EOF/.exec(raw)[1]);
  assert.ok(raw.startsWith('xref',xref));
  const rows=raw.slice(xref).split('\n');
  for(let i=1;i<=5;i++)assert.ok(raw.startsWith(i+' 0 obj',Number(rows[2+i].slice(0,10))));
  assert.match(raw,/\/TrimBox \[22\.6772 22\.6772/);
  assert.match(raw,/\/BleedBox \[14\.1732 14\.1732/);
  ctrl.abort();
  await assert.rejects(deflateCanvas(canvas,ctrl.signal),{name:'AbortError'});
});
test('reflow fits trim without changing the saved design or layout at lower resolution',async()=>{
  const [{arrangePage},{templates}]=await Promise.all([import('./design-print.js'),import('./design-templates.js')]);
  const source=templates()[0],before=JSON.stringify(source);
  const a3={paper:'A3',marks:true,fit:'adapt'};
  const crop=arrangePage(source,{...a3,fit:'cover'});
  const adjusted=arrangePage(source,a3);
  assert.ok(crop.atRisk>=2);
  assert.equal(adjusted.atRisk,0);
  assert.equal(adjusted.plan.bleed,3);
  assert.deepEqual(adjusted.doc,arrangePage(source,{...a3,dpi:150}).doc);
  assert.equal(JSON.stringify(source),before);
  assert.equal(arrangePage(source,{fit:'contain'}).doc,source);
});
