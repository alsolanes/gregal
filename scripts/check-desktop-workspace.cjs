'use strict';
// Run with GREGAL_TEST_ELECTRON pointing to an Electron executable.
// Uses only a temporary profile, actual managed child and loopback inference.
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {_electron}=require('playwright');
const {startGregal,waitFor}=require('./isolated-gregal.cjs');
async function run(){
 const binary=fs.realpathSync(process.argv[2]);
 const executablePath=process.env.GREGAL_TEST_ELECTRON||require(require.resolve('electron',{paths:[path.join(__dirname,'../desktop')]}));
 let release;
 const worker=new Promise(r=>{release=r});
 const fixture=await startGregal(binary,{
   async chat(req,calls){
     if(calls.length===1){await worker;return 'El far de Roses'}
     return JSON.stringify({verdict:'MET',criteria:[{id:1,status:'MET',quote:'El far de Roses',detail:'El lloc és correcte.'}],next:''});
   }
 });
 let app;
 try{
   await fixture.stop();
   const {home,config,cwd}=fixture;
   fs.writeFileSync(path.join(cwd,'vent.go'),'package vent\n');
   const root=path.join(home,'desktop');
   const profile=path.join(home,'AppData','Gregal');
   const entry=path.join(home,'entry.cjs');
   const main=path.join(__dirname,'..','desktop');
   const out=path.join(root,'backend',process.platform==='win32'?'gregal.exe':'gregal');
   fs.mkdirSync(profile,{recursive:true});
   fs.mkdirSync(path.dirname(out),{recursive:true});
   fs.copyFileSync(binary,out);
   for(const name of require('../desktop/package.json').build.files){
     if(name.startsWith('build/'))continue;
     fs.copyFileSync(path.join(main,name),path.join(root,name));
   }
   fs.writeFileSync(entry,`
     const {app,dialog,globalShortcut,Notification}=require('electron');
     app.setPath('home',${JSON.stringify(home)});
     app.setPath('userData',${JSON.stringify(profile)});
     globalShortcut.register=()=>true;
     Notification.isSupported=()=>false;
     global.qa={questions:[],minimized:0,discard:0};
     app.on('browser-window-created',(_,win)=>{
       win.show=()=>{};win.focus=()=>{};
       win.minimize=()=>{global.qa.minimized++};
       win.webContents.setBackgroundThrottling(false);
     });
     dialog.showMessageBox=async(win,options)=>{
       global.qa.questions.push(options.message);
       return {response:0};
     };
     dialog.showMessageBoxSync=(win,options)=>{
       global.qa.questions.push(options.message);
       return global.qa.discard;
     };
     require('./desktop/main.js');
   `);
   const env={...fixture.env,GREGAL_CONFIG:config,GREGAL_DIR:cwd,GREGAL_NO_UPDATE:'1'};
   delete env.ELECTRON_RUN_AS_NODE;
   const args=[entry,'--user-data-dir='+profile,'--disable-gpu','--disable-renderer-backgrounding',
     '--disable-background-timer-throttling','--disable-backgrounding-occluded-windows'];
   app=await _electron.launch({executablePath,args,env,timeout:45000});
   const p=await app.firstWindow({timeout:20000});
   p.setDefaultTimeout(15000);
   const errors=[];
   p.on('pageerror',err=>errors.push(err.message));
   // Electron handles beforeunload synchronously in will-prevent-unload.
   // Disable Playwright's competing default response to that same dialog.
   p.on('dialog',d=>{if(d.type()!=='beforeunload')void d.dismiss().catch(()=>{});});
   await p.waitForURL(/^http:\/\/127\.0\.0\.1:\d+\//,{timeout:35000});
   const origin=new URL(p.url()).origin;
   // The window stays hidden. Subscribe to the compositor in this isolated
   // test process so Windows continues producing frames while off-screen.
   const session=await p.context().newCDPSession(p);
   session.on('Page.screencastFrame',({sessionId})=>{
     session.send('Page.screencastFrameAck',{sessionId}).catch(()=>{});
   });
   await session.send('Page.startScreencast',{format:'jpeg',quality:20,maxWidth:260,maxHeight:170});
   if(process.argv.includes('--typography')){
     for(const [route,title] of [['codi','#heroTitle'],['vents','.vw-welcome h1']]){
       await p.goto(origin+'/'+route+'/');
       await p.locator(title).waitFor();
       const typography=await p.evaluate(async selector=>{
         await document.fonts.ready;
         const family='Gregal Sans Cala';
         const loaded=[...document.fonts].some(f=>f.family.includes(family)&&f.status==='loaded');
         const faces=await Promise.all([400,500,600,700].map(w=>document.fonts.load(w+' 16px "'+family+'"','Gregal')));
         return {
           families:[document.body,document.querySelector(selector)].map(el=>getComputedStyle(el).fontFamily),
           loaded,weights:faces.map(group=>group.length)
         };
       },title);
       for(const family of typography.families)assert.match(family,/^["']?Gregal Sans Cala/);
       assert.ok(typography.loaded);
       assert.deepEqual(typography.weights,[1,1,1,1]);
       console.log('OK Gregal Sans Cala in '+route);
     }
     return;
   }
   await require('./check-mode-switch.cjs').exercisePage(p,origin,true);
   await session.send('Page.stopScreencast');
   await session.detach();
   assert.equal(fixture.calls.length,0);
   console.log('OK native mode selector and independent drafts via the Electron home route.');
   await p.goto(origin+'/codi/');
   await p.waitForFunction(()=>window.gregal?.state?.cwd&&window.gregalCode&&window.gregalPersistent);
   assert.equal(await p.evaluate(()=>window.gregal.state.cwd),cwd);
   await p.locator('#persistentEntry').click();
   await p.locator('.pr-form [data-scope=draft]').click();
   await p.locator('.pr-objective').fill('Escriu el nom del far de Roses.');
   await p.locator('.pr-form .pr-primary').click();
   await waitFor(()=>fixture.calls.length===1,'local worker');
   await p.locator('.pr-detail').waitFor();
   await app.evaluate(({BrowserWindow})=>BrowserWindow.getAllWindows().find(w=>w.webContents.getURL().includes('/codi/')).close());
   await waitFor(()=>app.evaluate(()=>global.qa.minimized===1),'minimize instead of close');
   release();
   await p.waitForFunction(()=>document.querySelector('.pr-status .done'),null,{timeout:15000});
   await p.locator('.pr-close').click();
   assert.equal(fixture.calls.length,2);
   console.log('OK real Electron, packaged file set and managed backend, task kept running after the close prompt.');
   await p.locator('#workspaceMeta [data-space=fitxers]').click();
   await p.locator('[data-path="vent.go"] .cp-path').click();
   await p.locator('.cp-code .cm-content').waitFor();
   await p.keyboard.press('Control+End');
   await p.keyboard.insertText('// esborrany');
   await p.locator('.cp-edited.cp-warning').waitFor();
   await app.evaluate(({app})=>{setTimeout(()=>app.quit(),10)});
   await waitFor(()=>app.evaluate(()=>global.qa.questions.length===2),'unsaved changes guard');
   const messages=await app.evaluate(()=>global.qa.questions);
   assert.match(messages[0],/Persistent/);
   assert.match(messages[1],/sense desar|unsaved/i);
   assert.equal((await fetch(origin+'/api/state')).status,200);
   assert.ok((await p.locator('.cp-code .cm-content').textContent()).includes('esborrany'));
   assert.deepEqual(errors,[]);
   assert.deepEqual(fixture.faults,[]);
   const exiting=app.waitForEvent('close',{timeout:15000});
   await app.evaluate(({app})=>{global.qa.discard=1;setTimeout(()=>app.quit(),10)});
   await exiting;
   app=null;
   await waitFor(async()=>{try{await fetch(origin+'/api/state');return false}catch{return true}},'owned child to stop',8000);
   assert.equal(fs.readFileSync(path.join(cwd,'vent.go'),'utf8'),'package vent\n');
   console.log('OK cancelled quit preserved draft and live server. Confirmed discard left the file unchanged and stopped the child.');
 }finally{
   release();
   if(app){await app.evaluate(()=>{global.qa.discard=1}).catch(()=>{});await app.close().catch(()=>{})}
   await fixture.dispose();
 }
}
run().catch(e=>{console.error(e);process.exitCode=1;});
