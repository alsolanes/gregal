// node scripts/check-mode-switch.cjs <gregal executable>
// Cross-document navigation preserves independent drafts. Drive real buttons,
// including one keyboard activation. No submissions or external model calls.
'use strict';
const assert=require('node:assert/strict');
const {chromium}=require('playwright');
const {startGregal}=require('./isolated-gregal.cjs');
async function exercise(browser,reduced) {
  const app=await startGregal(process.argv[2],{language:'ca',models:['halogen-qwen3.8-flash-next']});
  let p;
  try {
    p=await browser.newPage({viewport:{width:1366,height:840},reducedMotion:reduced?'reduce':'no-preference',colorScheme:reduced?'dark':'light'});
    await exercisePage(p,app.origin,false);
    if(reduced)await exerciseDraftDuringLoad(p,app.origin);
    assert.equal(app.calls.length,0);
  }finally{if(p)await p.close();await app.dispose()}
}
// A local server can answer the voice capability query before the Vents list.
// In that case the composer is already interactive while metadata is pending.
async function exerciseDraftDuringLoad(p,origin){
  const saved='Esborrany pendent.', next='Canvi mentre es carrega.';
  await p.addInitScript(()=>{
    if(location.pathname!=='/vents/')return;
    const fetchImpl=window.fetch;
    const hold=new Promise(resolve=>window.releaseMeta=resolve);
    window.fetch=async(...args)=>{
      const response=await fetchImpl.apply(window,args);
      if(new URL(response.url).pathname==='/api/winds/meta'){
        window.metaPending=true;
        await hold;
      }
      return response;
    };
  });
  const seed=record=>p.evaluate(x=>sessionStorage.setItem('gregal_vents_draft',JSON.stringify(x)),record);
  const enter=async()=>{
    await p.goto(origin+'/vents/');
    await p.waitForFunction(()=>window.metaPending);
    await p.evaluate(()=>document.dispatchEvent(new CustomEvent('gregal:voice-caps')));
  };
  await seed({draft:saved,chat:null,wind:null});
  await enter();
  const box=p.locator('.vw-composer textarea:visible').first();
  await box.waitFor();
  assert.equal(await box.inputValue(),saved);
  await box.fill(next);
  await box.evaluate(el=>{el.setSelectionRange(3,8,'backward'); window.firstComposer=el; window.releaseMeta();});
  await p.waitForFunction(()=>document.querySelector('.vw-portrait')&&!window.firstComposer.isConnected);
  assert.deepEqual(await box.evaluate(e=>[e.value,e===document.activeElement,e.selectionStart,e.selectionEnd,e.selectionDirection]),
    [next,true,3,8,'backward']);
  await p.goto(origin+'/codi/');
  const stored=()=>p.evaluate(()=>JSON.parse(sessionStorage.getItem('gregal_vents_draft')));
  assert.equal((await stored()).draft,next);
  const thread={draft:'Esborrany del fil privat',wind:'gregal',chat:'company-gregal'};
  await seed(thread);
  await enter();
  assert.equal(await box.count(),0,'no private draft in the home composer during startup');
  await p.goto(origin+'/codi/');
  assert.deepEqual(await stored(),thread,'a fast return to Code must keep the original thread');
  console.log('OK delayed metadata, editable draft, selection, focus and immediate return from a pending thread.');
}
async function exercisePage(p,origin,desktop) {
    p.setDefaultTimeout(10500);
    const errors=[];
    p.on('pageerror',e=>errors.push(String(e.message).slice(0,200)));
    await p.addInitScript(()=>{
      window.testMode={ready:null,finished:null,transition:false,frames:0};
      addEventListener('pagereveal',evt=>{
        const log=window.testMode;
        if(!evt.viewTransition)return;
        log.transition=true;
        evt.viewTransition.ready.then(()=>{
          log.ready=Math.round(performance.now());
          log.visibility=document.visibilityState;
          function measure(){ if(!log.finished){log.frames++;requestAnimationFrame(measure)} }
          requestAnimationFrame(measure);
          log.animations=document.getAnimations().filter(a=>a.effect?.pseudoElement?.includes('view-transition'))
             .map(a=>[a.effect.pseudoElement,a.animationName||'',a.effect.getTiming().duration]);
          const sample=()=>{
            if(document.documentElement.classList.contains('mode-pending')){
              log.held=true;
              if(!log.finished)return requestAnimationFrame(sample);
            }
            log.start=Math.round(performance.now());
            log.rail=!!document.querySelector('#studioSpaces [aria-current=page]');
            log.main=!!document.querySelector(location.pathname.includes('/vents/')?'.vw-composer textarea':'#in');
            log.direction=document.documentElement.dataset.modeEntry;
            const menu=document.querySelector('#studioSpaces');
            if(menu){
              const style=getComputedStyle(menu,'::before');
              log.choice=[style.animationName,style.gridColumnStart,style.animationPlayState];
              const rect=menu.querySelector('[aria-current=page]')?.getBoundingClientRect();
              log.fitsCell=rect && Math.abs(rect.width-parseFloat(style.width))<3 &&
                Math.abs(rect.height-parseFloat(style.height))<3;
            }
          };
          sample();
        },()=>log.cancelled=true);
        evt.viewTransition.finished.then(()=>log.finished=Math.round(performance.now()));
      });
    });
    const v=p.locator('.vw-composer textarea:visible').first(),c=p.locator('#in:visible').first();
    const codePath=desktop?'/':'/codi/';
    await p.goto(origin+codePath);
    const {reduced,supported}=await p.evaluate(()=>({
      reduced:matchMedia('(prefers-reduced-motion: reduce)').matches,
      supported:'onpagereveal' in window && 'ViewTransition' in window
    }));
    const expectMotion=!reduced && supported && process.env.GREGAL_REQUIRE_TRANSITION!=='0';
    const nav=target=>p.locator('#studioSpaces [data-rail='+target+']');
    const seen=[];
    async function go(to,viaKeys=false){
      const switcher=nav(to);
      const old=performance.now();
      const path=to==='vents'?'/vents/':codePath;
      await Promise.all([p.waitForURL(url=>url.origin===origin&&url.pathname===path),viaKeys?switcher.press('Enter'):switcher.click()]);
      const box=to==='vents'?v:c;
      await box.waitFor();
      if(expectMotion)await p.waitForFunction(()=>window.testMode?.finished);
      await p.waitForTimeout(70);
      const log=await p.evaluate(()=>{
        const scripts=performance.getEntriesByType('resource').filter(r=>r.name.includes('/app/')&&r.name.includes('fgv='));
        return {...testMode,assets:scripts.length,cached:scripts.filter(r=>!r.transferSize&&r.decodedBodySize).length};
      });
      const time=Math.round(performance.now()-old);
      const details=log.animations?.filter(a=>a[0].includes('(root)')||a[0].includes('mode'))||[];
      console.log(reduced?'reduced':'motion',to,time,'ms',log.transition,log.ready,log.start,log.finished,'main',log.main,'rail',log.rail,JSON.stringify(details).slice(0,420));
      assert.equal(await nav(to).getAttribute('aria-current'),'page');
      assert.equal(await p.locator('#studioSpaces [aria-current=page]').count(),1);
      assert.equal(await p.locator('#studioSpaces').count(),1);
      if(log.assets)console.log('cached app assets',log.cached,'/',log.assets);
      if(log.transition)console.log(log.frames,'frames,',log.visibility,log.choice);
      if(log.assets>20 && seen.length>0)assert.ok(log.cached>log.assets*.9,'repeated switches should reuse the versioned interface');
      seen.push(log);
    }
    await c.waitFor();
    await nav('vents').waitFor();
    const a='Revisa el fitxer de proves i explica els canvis.',b='Prepara la invitació per al taller del 15 de maig.';
    await c.fill(a);
    await go('vents');
    assert.equal(await v.inputValue(),'');
    await v.fill(b);
    await go('codi',true);
    assert.equal(await c.inputValue(),a);
    await go('vents');
    assert.equal(await v.inputValue(),b);
    await v.fill('');
    await go('codi');
    assert.equal(await c.inputValue(),a);
    await c.fill('');
    assert.deepEqual(errors,[]);
    if(reduced)assert.ok(seen.every(s=>!s.transition));
    if(expectMotion){
      for(const [i,row] of seen.entries()){
        assert.ok(row.transition&&row.ready&&row.finished&&row.rail&&row.main&&!row.cancelled);
        assert.equal(row.direction,['vents','codi','vents','codi'][i]);
        assert.ok(row.finished-row.start>=200, 'the old screen must stay in place until the new one can move in');
        assert.ok(row.animations.some(a=>a[1].startsWith('gregal-mode')&&a[2]>=220));
        assert.ok(row.animations.some(a=>a[0]==='::view-transition-group(mode-side)'), 'sidebar must stay independent of the working area');
        assert.deepEqual(row.choice,['gregal-mode-choice',row.direction==='codi'?'1':'2','running']);
        assert.ok(row.fitsCell,'the animated selection should cover one button');
      }
    }
}
module.exports={exercisePage};
if(require.main===module)(async()=>{
 const browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
 try{await exercise(browser,false);await exercise(browser,true)}
 finally{await browser.close()}
})().catch(err=>{console.error(err);process.exitCode=1});
