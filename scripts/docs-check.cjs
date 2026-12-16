// Usage: node scripts/check-docs-*.cjs <isolated Gregal port>
// Only creates, edits and removes the synthetic personal files below.
const { chromium }=require('playwright');
const assert=require('node:assert/strict');

async function bytes(download){
  const stream=await download.createReadStream(),parts=[];
  for await (const part of stream)parts.push(part);
  return Buffer.concat(parts);
}
async function check(p,port,work){
  const errors=[];
  p.on('pageerror',err=>errors.push(err.stack||err.message));
  p.setDefaultTimeout(7500);
  p.on('dialog',d=>d.accept());
  // An isolated profile can be testing the editor without a configured model.
  await p.addLocatorHandler(p.locator('#gregalOnboarding[open]'),()=>p.locator('#obLater').click());
  await p.addInitScript(()=>{
    window.printJobs=[];
    const original=HTMLIFrameElement.prototype;
    const desc=Object.getOwnPropertyDescriptor(original,'contentWindow');
    Object.defineProperty(original,'contentWindow',{...desc,get(){
      const w=desc.get.call(this);
      if(this.classList.contains('gd-print-frame')&&w)w.print=()=>{
        if(window.capturePrint) window.printHTML=w.document.documentElement.outerHTML;
        window.printJobs.push({text:w.document.body.textContent,count:w.document.querySelectorAll('.gd-slide-page').length});
        w.dispatchEvent(new Event('afterprint'));
      };
      return w;
    }});
  });
  const base=`http://127.0.0.1:${port}/codi/`;
  await p.goto(base);
  await p.waitForFunction(()=>window.gregalDocs&&window.gregal?.api&&window.gregalDocWorkspace);
  const api=(url,method='GET',body)=>p.evaluate(async({url,method,body})=>{
    const r=await window.gregal.api(url,{method,headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});
    const result=await r.json();if(!r.ok)throw Error(JSON.stringify(result));return result;
  },{url,method,body});
  const root=p.locator('#docsPanel'),loc=s=>root.locator(s);
  const paper=loc('.ProseMirror');
  const getID=async()=>new URL(await loc('#docsDownload').getAttribute('href'),base).pathname.split('/')[3];
  const clean=[];
  const file=async ext=>{
    await loc('#docsFile').click();
    await loc('#docsFileMenu .file-download').click();
    const [download]=await Promise.all([p.waitForEvent('download'),loc(`.gd-files [data-format="${ext}"]`).click()]);
    assert.ok(download.suggestedFilename().endsWith('.'+ext));
    return bytes(download);
  };
  const overflow=async()=>{
    assert.deepEqual(await root.evaluate(node=>[node,...node.querySelectorAll(':scope>header,.gd-library,.gd-previous,.gd-starters,.gd-samples,.gd-reviews,#docsMain,.doc-editor,.gd-foot,.sx-body,.sx-foot,.gd-files,.gf-card,.gf-file')].filter(n=>n.clientWidth&&n.scrollWidth>n.clientWidth+2).map(n=>n.tagName+'.'+n.className+' '+n.scrollWidth+'/'+n.clientWidth)),[]);
  };
  const viewport=async(width,height=900)=>{
    await p.setViewportSize({width,height});
    await p.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
  };
  const status=async()=>loc('[data-status=saved]').waitFor();
  const press=k=>p.keyboard.press(k);
  try{
    await viewport(1440);
    await p.locator('#studioSpaces').getByRole('button',{name:'Docs',exact:true}).click();
    await loc('.gd-library').waitFor();
    await work({p,port,root,base,loc,paper,press,api,status,viewport,overflow,clean,bytes,getID,file,errors});
    assert.deepEqual(errors,[]);
  } finally{
    if(errors.length)console.error(errors);
    for(const id of clean)await api('/api/docs/'+id+'?scope=mine','DELETE').catch(e=>console.error(e.message));
  }
}

module.exports=async function run(work,message){
  const port=Number(process.argv[2]);
  assert.ok(port>0&&port<65536,'use an isolated server port');
  const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  try{
    const context=await browser.newContext();
    await check(await context.newPage(),port,work);
    console.log('Gregal Docs OK · '+message);
  }finally{await browser.close();}
};
