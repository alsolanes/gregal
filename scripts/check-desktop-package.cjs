'use strict';
// Smoke-test an unpacked Windows distribution, including its actual app.asar,
// packaged Go process and a second launch. No existing Gregal user data.
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {_electron}=require('playwright');
const {startGregal,waitFor}=require('./isolated-gregal.cjs');
async function run(){
  const executablePath=fs.realpathSync(process.argv[2]);
  const resources=path.join(path.dirname(executablePath),'resources');
  assert.ok(fs.statSync(path.join(resources,'app.asar')).isFile());
  const backend=path.join(resources,'backend','gregal.exe');
  const model='local-verification';
  const image='flux2-klein-4b';
  let transfer;
  const fixture=await startGregal(backend,{
    models:[model],setup:false,
    async init({home,cli,url}){
      transfer=path.join(home,'Gregal local.gregal-local.json');
      await cli('config','local','--url',url,'--model',model,'--image',image,'--export',transfer);
      await cli('init');
    },
    chat(req){
      assert.equal(req.model,model);
      if(req.messages.length===1){
        assert.equal(req.tools[0].function.name,'gregal_probe');
        return {tool_calls:[{id:'p1',type:'function',function:{name:'gregal_probe',arguments:'{"value":37}'}}]};
      }
      return JSON.parse(req.messages.at(-1).content).code;
    }
  });
  let app;
  const errors=[];
  try{
    await fixture.stop();
    const {home,config,cwd}=fixture;
    const profile=path.join(home,'Device profile');
    fs.mkdirSync(profile);
    const env={...fixture.env,GREGAL_CONFIG:config,GREGAL_DIR:cwd,GREGAL_NO_UPDATE:'1'};
    delete env.ELECTRON_RUN_AS_NODE;
    const launch=async()=>{
      app=await _electron.launch({executablePath,args:['--user-data-dir='+profile,'--disable-gpu','--start-minimized'],env,timeout:45000,cwd});
      const info=await app.evaluate(({app,BrowserWindow,Notification,globalShortcut})=>{
        const quiet=win=>{win.hide();win.show=()=>{};win.focus=()=>{};win.webContents.setBackgroundThrottling(false)};
        BrowserWindow.getAllWindows().forEach(quiet);
        app.on('browser-window-created',(_,win)=>quiet(win));
        globalShortcut.unregisterAll();
        Notification.isSupported=()=>false;
        return {packaged:app.isPackaged,version:app.getVersion(),profile:app.getPath('userData')};
      });
      assert.ok(info.packaged);
      assert.equal(path.resolve(info.profile).toLowerCase(),profile.toLowerCase());
      if(process.argv[3])assert.equal(info.version,process.argv[3]);
      const page=await app.firstWindow({timeout:20000});
      page.setDefaultTimeout(18000);
      page.on('pageerror',err=>errors.push(err.message));
      await page.waitForURL(/^http:\/\/127\.0\.0\.1:\d+\/vents\//,{timeout:35000});
      await page.waitForFunction(()=>window.gregal?.state?.cwd&&window.gregalDesktop?.saveDocCopy&&window.gregalDesktop?.saveDocPDF);
      assert.equal(await page.evaluate(()=>window.gregal.state.cwd),cwd);
      return page;
    };
    const close=async p=>{
      const origin=new URL(p.url()).origin;
      await app.close();
      app=null;
      await waitFor(async()=>{
        try{await fetch(origin+'/api/health',{signal:AbortSignal.timeout(600)});return false}catch{return true}
      },'the managed backend to exit');
    };
    const p=await launch();
    const modal=p.locator('#gregalOnboarding');
    await modal.waitFor();
    await modal.locator('input[value=local]').check();
    await modal.locator('#obProfile').setInputFiles(transfer);
    await p.waitForFunction(url=>document.querySelector('#obUrl')?.value===url,fixture.url);
    await modal.locator('#obGo').click();
    await modal.locator('#obModel').waitFor();
    assert.equal(await modal.locator('#obModel').inputValue(),model);
    assert.equal(await modal.locator('#obImage').inputValue(),image);
    await modal.locator('#obProbe').click();
    await p.waitForFunction(()=>!document.querySelector('#obModel').disabled&&/result/.test(document.querySelector('#obStatus').textContent));
    assert.equal(fixture.calls.length,2);
    await modal.locator('#obGo').click();
    await modal.locator('#obStart').click();
    await modal.waitFor({state:'hidden'});
    await close(p);
    console.log('OK packaged Vents, isolated profile, local connection transfer, tool cycle, shutdown.');
    await fixture.cli('--check-config');
    const again=await launch();
    await again.locator('#studioSpaces').waitFor();
    const probe=async()=>again.evaluate(async()=>{
      const get=async path=>(await window.gregal.api(path)).json();
      const state=await get('/api/state');
      const roles=(await get('/api/providers')).roles;
      const persistent=await get('/api/persistent');
      return {model:state.model,image:roles.image.model,persistent:persistent.verify_only,areas:document.querySelectorAll('#studioSpaces button').length};
    });
    const check=await probe();
    assert.equal(check.model,model);
    assert.equal(check.image,image);
    assert.equal(check.persistent,true);
    assert.equal(check.areas,6);
    await again.goto(new URL('/codi/',again.url()).href);
    await again.waitForFunction(()=>window.gregal?.state?.cwd&&window.gregalCode&&window.gregalPersistent&&window.gregalDesign&&window.gregalDocs);
    assert.deepEqual(await probe(),check);
    assert.equal(await again.locator('#gregalOnboarding').isVisible(),false);
    assert.deepEqual(fixture.faults,[]);
    assert.deepEqual(errors,[]);
    await close(again);
    console.log('OK settings and model on relaunch, Codi, Vents, six workspaces, bundled preload and backend.');
  }finally{if(app)await app.close().catch(()=>{});await fixture.dispose()}
}
run().catch(e=>{console.error(e);process.exitCode=1});
