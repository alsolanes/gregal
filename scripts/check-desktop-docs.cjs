'use strict';
// Exercise the real Electron renderer, preload bridge and native file exports
// against an isolated development server. Replace only the OS file chooser.
const {_electron} = require('playwright');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const assert = require('node:assert/strict');

async function run(){
  const port=Number(process.argv[2]);
  assert.ok(port>0&&port<65536,'use an isolated server port');
  const executablePath=process.env.GREGAL_TEST_ELECTRON || require(require.resolve('electron',{paths:[path.join(__dirname,'../desktop')]}));
  const temp=await fs.mkdtemp(path.join(os.tmpdir(),'gregal-desktop-docs-'));
  const root=path.join(temp,'profile');
  const entry=path.join(temp,'qa.cjs');
  const desktop=path.join(__dirname,'../desktop/main.js');
  const checkDir=process.env.GREGAL_TEST_OFFICE_DIR;
  const base='http://127.0.0.1:'+port;
  const env=Object.fromEntries(Object.entries(process.env).filter(([k])=>!/^GREGAL_|^ELECTRON_RUN_AS_NODE$/i.test(k)));
  Object.assign(env,{GREGAL_URL:base,GREGAL_REMOTE_UI:'1',GREGAL_NO_UPDATE:'1',APPDATA:temp,LOCALAPPDATA:temp,HOME:temp,USERPROFILE:temp});
  await fs.mkdir(root);
  await fs.writeFile(entry,`
    const {app,globalShortcut,dialog}=require('electron');
    const path=require('node:path');
    app.setPath('userData',${JSON.stringify(root)});
    globalShortcut.register=()=>true;
    app.on('browser-window-created',(_,win)=>{
      win.show=()=>{};win.focus=()=>{};
      win.webContents.setBackgroundThrottling(false);
    });
    let count=0;
    dialog.showSaveDialog=async(win,options)=>{
      const name=options.defaultPath;
      if(!/^QA-(doc|deck|sheet)\\.(pdf|docx|xlsx|pptx|odt|ods|odp|txt|md|csv|tsv)$/.test(name))return {canceled:true};
      return {canceled:false,filePath:path.join(app.getPath('userData'),(++count)+'-'+name)};
    };
    require(${JSON.stringify(desktop)});
  `);
  let app;
  const errors=[],clean=[];
  try{
    app=await _electron.launch({executablePath,args:[entry,'--user-data-dir='+root,'--disable-gpu'],env,timeout:25000});
    const p=await app.firstWindow({timeout:20000});
    p.setDefaultTimeout(15000);
    p.on('pageerror',err=>errors.push(err.stack||err.message));
    await p.waitForURL(base+'/vents/**',{timeout:20000});
    await p.goto(base+'/codi/');
    await p.waitForFunction(()=>window.gregalDocs&&window.gregal?.api&&window.gregalDocWorkspace);
    assert.ok(await p.evaluate(()=>!!window.gregalDesktop?.saveDocPDF));
    const api=(url,method='GET',body)=>p.evaluate(async({url,method,body})=>{
      const r=await window.gregal.api(url,{method,headers:{'Content-Type':'application/json'},body:body?JSON.stringify(body):undefined});
      const result=await r.json();if(!r.ok)throw Error(JSON.stringify(result));return result;
    },{url,method,body});
    let seq=0,files=0;
    async function exportCopy(page,kind,ext){
      await page.locator('#docsPanel .gd-save').waitFor();
      await page.keyboard.press('Control+Shift+s');
      await page.locator(`.gd-files[open] [data-format="${ext}"]`).click();
      const name=`${++seq}-QA-${kind}.${ext}`,dest=path.join(root,name);
      await page.locator('.gf-status,.gd-toast:not([hidden])').filter({hasText:new RegExp(ext+'$|error|pogu|failed|changed|canviat','i')}).first().waitFor();
      if(await page.locator('.gd-toast').isVisible())throw Error(await page.locator('.gd-toast').innerText());
      const bytes=await fs.readFile(dest);
      if(['csv','tsv'].includes(ext))assert.match(bytes.toString(),/Visites\n950\n250\n1200/);
      else if(['txt','md'].includes(ext))assert.ok(bytes.toString().includes('Segona pàgina.'));
      else assert.equal(bytes.subarray(0,4).toString('hex'),'504b0304');
      files++;
      if(checkDir)await fs.copyFile(dest,path.join(checkDir,name));
      console.log(name,bytes.length,'bytes');
    }

    async function exportPDF(page,kind,count){
      const name=`${++seq}-QA-${kind}.pdf`,file=path.join(root,name);
      await page.locator('#docsPanel .gd-save').waitFor();
      await page.locator('#docsPanel #docsFile').click();
      await page.locator('#docsFileMenu').getByText(/Desa en PDF|Save as PDF/).click();
      await page.waitForFunction(()=>document.querySelector('[data-gregal-pdf]')||!document.querySelector('.gd-toast')?.hidden,null,{timeout:3500}).catch(()=>{});
      await page.locator('[data-gregal-pdf]').waitFor({state:'detached'});
      if(await page.locator('.gd-toast').isVisible())throw Error(await page.locator('.gd-toast').innerText());
      const pdf=await fs.readFile(file);
      if(checkDir)await fs.copyFile(file,path.join(checkDir,name));
      const pages=(pdf.toString('latin1').match(/\/Type\s*\/Page\b/g)||[]).length;
      assert.equal(pages,count,'unexpected page count for '+kind);
      console.log(name,pages,'pages',pdf.length,'bytes');
    }
    try{
      for(const kind of ['doc','sheet','deck']){
        const d=await api('/api/docs?scope=mine','POST',{kind,title:'QA-'+kind,...(kind==='doc'?{md:'# Tramuntana\n\nPrimera pàgina.\n\n[pagebreak]\n\nSegona pàgina.'}:{})});
        const id=d.id;clean.push(id);
        const url='/api/docs/'+id;
        if(kind==='doc'){
          await api(url+'/paper?scope=mine','POST',{base_version:d.version,paper:{size:'A5',landscape:true,top:15,left:18,right:16,bottom:13,spacing:150,header:'Grup Nord',footer:'Seu principal',numbered:true}});
        }else if(kind==='deck'){
          for(const [layout,title] of [['content','La nostra proposta'],['title','Llevant']]){
            await api(url+'/blocks?scope=mine','POST',{slide:{layout,title,notes:'DO_NOT_PRINT',body:'Prova de diapositiva'}});
          }
        }else{
          await api(url+'/blocks/'+d.blocks[0].id+'?scope=mine','PUT',{base_version:1,cells:{A1:'Visites',A2:'950',A3:'250',A4:'=SUM(A2:A3)'},formats:{A1:{bold:true,fill:'#245E51',color:'#ffffff'}}});
        }
        await p.evaluate(id=>window.gregalDocs.open(id,'mine',false,{studio:true}),id);
        await exportPDF(p,kind,kind==='sheet'?1:2);
        for(const ext of ({doc:['docx','odt','txt','md'],sheet:['xlsx','ods','csv','tsv'],deck:['pptx','odp']})[kind])await exportCopy(p,kind,ext);
        if(kind==='doc'){
          const [other]=await Promise.all([app.waitForEvent('window'),p.locator('#docsWindow').click()]);
          other.setDefaultTimeout(10000);
          other.on('pageerror',err=>errors.push(err.stack||err.message));
          await other.waitForURL(base+'/app/doc/**');
          await exportPDF(other,kind,2);
          await exportCopy(other,kind,'docx');
          await other.close();
        }
      }
      assert.equal(files,11);
    }finally{
      for(const id of clean)await api('/api/docs/'+id+'?scope=mine','DELETE').catch(e=>console.log(e.message));
    }
    assert.deepEqual(errors,[]);
  }finally{
    if(errors.length)console.error(errors);
    if(app)await app.close();
    await fs.rm(temp,{recursive:true,force:true,maxRetries:4});
  }
}
run().catch(e=>{console.error(e);process.exitCode=1;});
