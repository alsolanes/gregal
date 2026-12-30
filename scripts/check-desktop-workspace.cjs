'use strict';
// Run with GREGAL_TEST_ELECTRON pointing to an Electron executable.
// Uses only a temporary profile, actual managed child and loopback inference.
const fs=require('node:fs');
const {execFileSync}=require('node:child_process');
const path=require('node:path');
const assert=require('node:assert/strict');
const {_electron}=require('playwright');
const {startGregal,waitFor}=require('./isolated-gregal.cjs');
// Check the actual Electron minimum width, not just computed CSS. Hidden
// send buttons and clipped controls regress when another dock tab opens.
async function exerciseWorkbench(app,p,fixture){
 const mode=p.locator('#composer .pr-mode');
 const input=p.locator('#in');
 await p.waitForFunction(()=>window.gregalPanels.sessions._loadedSession==='default');
 await input.fill('Primer esborrany');
 await p.locator('#top .top-session-new:not(.worktree)').click();
 await p.waitForFunction(()=>window.gregalSession!=='default'&&
   window.gregalPanels.sessions._loadedSession===window.gregalSession);
 await input.fill('Segon esborrany');
 await p.locator('.open-draft').filter({hasText:'Primer esborrany'}).waitFor();
 await p.keyboard.press('Control+Shift+Tab');
 await p.waitForFunction(()=>window.gregalSession==='default');
 assert.equal(await input.inputValue(),'Primer esborrany');
 await p.keyboard.press('Control+Tab');
 await p.waitForFunction(()=>window.gregalSession!=='default');
 assert.equal(await input.inputValue(),'Segon esborrany');
 await p.locator('.open-draft').filter({hasText:'Primer esborrany'}).click();
 await p.waitForFunction(()=>window.gregalPanels.sessions._loadedSession==='default');
 await input.fill('');
 await p.waitForFunction(()=>document.querySelector('#heroTitle')?.textContent===window.gregal.state.project);
 await mode.click();
 assert.equal(await p.locator('.pr-mode-menu [role=menuitemradio]').count(),3);
 await p.keyboard.press('ArrowDown');
 await p.keyboard.press('Enter');
 assert.equal(await mode.textContent(),'Persistent');
 assert.equal(await p.evaluate(()=>document.activeElement.id),'in');
 await p.reload();
 await p.waitForFunction(()=>window.gregalPanels?.sessions?._loadedSession==='default');
 await p.waitForFunction(()=>document.querySelector('#composer .pr-mode')?.textContent==='Persistent');
 await mode.click();
 await p.keyboard.press('Escape');
 assert.equal(await mode.getAttribute('aria-expanded'),'false');
 assert.ok(await mode.evaluate(el=>document.activeElement===el));
 await mode.click();
 await p.keyboard.press('Home');
 await p.keyboard.press('Enter');
 assert.equal(await mode.textContent(),'Normal');
 const resize=([width,height])=>app.evaluate(({BrowserWindow},size)=>{
   const win=BrowserWindow.getAllWindows().find(w=>w.webContents.getURL().includes('/codi/'));
   const old=win.getContentSize();
   win.setContentSize(...size);
   return old;
 },[width,height]);
 const size=await resize([1370,760]);
 await p.waitForFunction(()=>innerWidth>=1350);
 await p.waitForFunction(()=>[...document.querySelectorAll('#top .top-meta > button[data-view]')]
   .every(el=>el.offsetWidth+2>=el.scrollWidth));
 await resize([900,660]);
 await p.locator('#top [data-view=canvis]').click();
 await p.locator('body.dock-focus #changesBody .diff-file').first().waitFor();
 const grip=p.locator('#toolDock .cp-grip');
 await grip.focus();
 const before=Number(await grip.getAttribute('aria-valuenow'));
 await p.keyboard.press('ArrowLeft');
 await p.waitForFunction(n=>Number(document.querySelector('.cp-grip').getAttribute('aria-valuenow'))>n,before);
 await p.keyboard.press('Home');
 const assertVisible=()=>p.waitForFunction(()=>['#in','#send','.pr-mode','#toolDockClose'].every(sel=>{
   const el=document.querySelector(sel);
   const r=el.getBoundingClientRect();
   return r.width>0&&r.left>=0&&r.right<=innerWidth&&r.bottom<=innerHeight&&
     el.contains(document.elementFromPoint(r.left+r.width/2,r.top+r.height/2));
 }));
 await assertVisible();
 assert.equal(await p.locator('.diff-file[data-path=".env"][open]').count(),0);
 await p.locator('#changesCommit').click();
 const dialog=p.locator('.git-commit');
 assert.equal(await dialog.locator('input:checked').count(),0,'untracked files require an explicit choice');
 await dialog.locator('textarea').fill('Review the selection');
 assert.ok(await dialog.locator('.primary').isDisabled());
 await dialog.locator('.git-file').filter({hasText:'vent.go'}).click();
 assert.ok(await dialog.locator('.primary').isEnabled());
 assert.equal(await dialog.locator('input:checked').count(),1);
 await p.keyboard.press('Escape');
 await dialog.waitFor({state:'detached'});
 for(const tab of ['fitxers','terminal','canvis']){
   await p.locator('.tool-dock-tabs [data-view='+tab+']').click();
   await assertVisible();
 }
 await exerciseReview(p,fixture);
 await p.locator('#menu').click();
 await p.locator('body:not(.dock-focus) #side').waitFor();
 await resize(size);
 console.log('OK keyboard session switching, restored modes, compact split, selection and composer hit targets.');
}

// Exact-path reads, filtering and stale writes must agree on the same
// selection, even for files not included on the first screen.
async function exerciseReview(p,{cwd,env}){
 const git=(...args)=>execFileSync('git',args,{cwd,env,windowsHide:true,encoding:'utf8'}).trim();
 const before=git('write-tree');
 const sub=path.join(cwd,'sample');
 fs.mkdirSync(sub);
 for(let i=0;i<80;i++)fs.writeFileSync(path.join(sub,'file-'+i+'.go'),'package sample\n');
 await p.evaluate(()=>window.gregalPanels.changes.load());
 await p.waitForFunction(()=>document.querySelector('#navChangesBadge').textContent==='82');
 await p.locator('#changesFilter').waitFor();
 await p.locator('.diff-more').waitFor();
 assert.equal(await p.locator('#changesBody .diff-file').count(),60);
 await p.locator('#changesFilter').fill('file-79');
 await p.locator('.diff-file>summary').click();
 await p.locator('.diff-file .dl').waitFor();
 assert.equal((await p.locator('.diff-file .dl .tx').textContent()).trim(),'package sample');
 await p.locator('#changesCommit').click();
 const d=p.locator('.git-commit'), filter=d.locator('.diff-filter');
 await filter.fill('file-79');
 await d.locator('.git-file:visible').click();
 await filter.fill('file-78');
 await d.locator('.git-file:visible').click();
 await d.locator('textarea').fill('Selecció temporal');
 await d.locator('.git-show-pick').click();
 await d.locator('button.primary:enabled').waitFor();
 assert.equal(await d.locator('.git-file:visible').count(),2);
 fs.appendFileSync(path.join(sub,'file-78.go'),'// changed\n');
 const stale=p.waitForResponse(r=>r.url().endsWith('/api/git/commit'));
 await d.locator('button.primary').click();
 assert.equal((await stale).status(),409);
 assert.equal(git('write-tree'),before);
 await d.locator('button.primary:disabled').waitFor();
 await p.keyboard.press('Escape');
 await d.waitFor({state:'detached'});
 console.log('OK lazy preview and filtered selection. A stale commit left the index untouched.');
}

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
   fs.writeFileSync(path.join(cwd,'.env'),'UI_TEST_ONLY=1\n');
   execFileSync('git',['init','-q'],{cwd,env:fixture.env,windowsHide:true});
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
   await exerciseWorkbench(app,p,fixture);
   await p.locator('#top .space-trigger').click();
   await p.locator('[data-rail=persistent]:visible').click();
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
