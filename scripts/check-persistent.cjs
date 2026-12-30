// node scripts/check-persistent.cjs <gregal executable>
// Actual Go backend, keyless local profile, deterministic loopback models.
'use strict';
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const {chromium}=require('playwright');
const {startGregal,waitFor}=require('./isolated-gregal.cjs');
const {once}=require('node:events');
const target='El far de Roses';
const changed='El far de Cadaqués';
const opening='Afegeix el dia 17 de maig.';
const later='Acaba amb una pregunta.';
const message='Ens hi trobem el 17 de maig?';
const yes=JSON.stringify({verdict:'MET',criteria:[{id:1,status:'MET',quote:target,detail:'Inclou el nom del lloc i les indicacions rebudes.'}],next:''});
const next='Indica que el far és a Roses.';
const more=JSON.stringify({verdict:'CONTINUE',criteria:[{id:1,status:'OPEN',quote:'',detail:'Falta el municipi.'}],next});
const tool=(id,name,args)=>({content:'',tool_calls:[{id,type:'function',function:{name,arguments:JSON.stringify(args)}}]});
async function test(){
  let stage='draft',review=0,work=0,steps=0;
  let release,continueReview;
  const onHold=new Promise(resolve=>{continueReview=resolve});
  const gate=new Promise(resolve=>{release=resolve});
  const fixture=await startGregal(process.argv[2],{
    async chat(req,calls,response){
      const combined=JSON.stringify(req.messages);
      if(stage==='retry'){
        const busy=()=>{response.writeHead(503,{'Retry-After':'1','Content-Type':'application/json'}).end(JSON.stringify({error:{message:'do-not-display-upstream-data'}}))};
        if(req.model==='local-review'){
          if(++review===1)return busy();
          assert.ok(JSON.parse(req.messages[1].content).evidence.includes(target));
          await onHold;
          return yes;
        }
        assert.equal(req.model,'local-writer');
        if(++steps===1)return busy();
        if(steps===2)return tool('once','read',{path:'salutacio.txt'});
        return 'He comprovat el nom del far al fitxer.';
      }
      if(req.model==='local-review'){
        assert.equal(req.messages.length,2);
        assert.equal(req.tools?.length||0,0);
        const prompt=JSON.parse(req.messages[1].content);
        if(stage==='drift'){
          review++;
          const observed=review===1?target:changed;
          assert.ok(prompt.evidence.includes(observed));
          if(review===1)fs.writeFileSync(path.join(fixture.cwd,'observat.txt'),changed);
          return yes.replace(target,observed);
        }
        if(stage==='check'){
          assert.match(prompt.evidence,/El far de Roses/);
          assert.match(prompt.evidence,/node --test/);
          return yes;
        }
        if(stage==='code'){
          assert.match(prompt.evidence,/El far de Roses/);
          assert.match(prompt.evidence,/salutacio\.txt/);
          return yes;
        }
        assert.equal(stage,'draft');
        assert.equal(prompt.later_user_guidance[0],opening);
        review++;
        if(review===1)return more;
        if(review===2)await gate;
        if(review===3)assert.equal(prompt.later_user_guidance[1],later);
        return yes;
      }
      assert.equal(req.model,'local-writer');
      if(stage==='drift'){
        steps++;
        if(steps%2)return tool('read','read',{path:'observat.txt'});
        return steps===2?target:changed;
      }
      if(stage==='draft'){
        assert.equal(req.tools?.length||0,0);
        work++;
        if(work===1){await once(response,'close');return}
        assert.ok(combined.includes(opening));
        if(work===2)return 'El far ens espera el 17 de maig.';
        if(work===3){
          assert.ok(combined.includes(next));
          return `# ${target}\n\nVine el 17 de maig.`;
        }
        assert.ok(combined.includes(later));
        return `# ${target}\n\n${message}`;
      }
      if(stage==='check'){
        assert.ok(!req.tools.some(x=>['write','edit','patch'].includes(x.function.name)));
        assert.match(combined,/Verification only/);
        const spec=req.tools.find(x=>x.function.name==='bash');
        assert.deepEqual(spec.function.parameters.properties.command.enum,['node --test']);
        steps++;
        if(steps===1)return tool('wrong','bash',{command:'git status'});
        if(steps===2){
          assert.match(combined,/Only this exact command/);
          return tool('read','read',{path:'salutacio.txt'});
        }
        if(steps===3)return tool('check','bash',{command:'node --test'});
        return 'He llegit salutacio.txt i he passat la prova de Node.';
      }
      const filename=stage==='code'?'salutacio.txt':'descarta.txt';
      steps++;
      if(steps===1)return tool('save','write',{path:filename,content:target});
      if(stage==='code'&&steps===2)return tool('check','read',{path:filename});
      return `He comprovat el contingut de ${filename}.`;
    }
  });
  const errors=[];
  let browser,p;
  try{
    browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
    p=await browser.newPage({viewport:{width:1376,height:890}});
    p.on('pageerror',e=>errors.push(e.message));
    p.setDefaultTimeout(11800);
    // Stand in for the native notification API. Keep messages in memory and
    // exercise the real page callbacks without showing OS banners on the host.
    await p.addInitScript(()=>{
      const opened=[];
      const original=document.hasFocus.bind(document);
      window.qa={away:false,banners:[],states:[],click:key=>opened.forEach(cb=>cb(key))};
      document.hasFocus=()=>!window.qa.away&&original();
      window.gregalDesktop={
        notify:(title,text,open)=>{window.qa.banners.push({title,text,open});return Promise.resolve(true)},
        persistentRunning:state=>window.qa.states.push(state),
        onNotificationOpen:cb=>{opened.push(cb)}
      };
    });
    const panel=p.locator('.pr-panel');
    const openTasks=async()=>{
      await p.locator('.space-trigger:visible').first().click();
      await p.locator('#spaceMenu [data-rail=persistent]').click();
    };
    const ui=s=>panel.locator(s);
    const btn=name=>panel.getByRole('button',{name,exact:true});
    const options=async()=>{
      await ui('.pr-form').waitFor();
      const more=ui('.pr-extra:not([open]) > summary');
      if(await more.count())await more.click();
    };
    const newTask=async()=>{await ui('.pr-new').click();await options()};
    const post=async(button,action)=>{
      const response=p.waitForResponse(r=>r.url().endsWith('/api/persistent')&&r.request().method()==='POST'&&r.request().postDataJSON().action===action);
      await button.click();
      const r=await response;
      assert.equal(r.status(),200,await r.text());
      const item=await r.json();
      await p.locator('.pr-panel:not([aria-busy])').waitFor();
      return item;
    };
    const note=async text=>{
      await ui('.pr-note textarea').fill(text);
      const item=await post(ui('.pr-note button'),'note');
      assert.equal(item.notes.at(-1),text);
    };
    const choose=async()=>{
      await ui('.pr-discover').click();
      for(const [selector,model] of [['.pr-worker','local-writer'],['.pr-reviewer','local-review']]){
        const dropdown=ui(selector);
        const opt=dropdown.locator('option').filter({hasText:model}).first();
        const value=await opt.getAttribute('value');
        assert.doesNotMatch(await dropdown.textContent(),/flux2/);
        await dropdown.selectOption({value});
      }
    };
    const inspect=()=>ui('.pr-form').getByRole('checkbox',{name:'Només mirar, sense canviar res'}).check();
    const start=async(scope,task,check)=>{
      await ui(scope==='draft'?'[data-scope=draft]':'[data-scope=code]').click();
      if(scope==='inspect')await inspect();
      if(check){
        await ui('.pr-shell').selectOption({value:check});
        await ui('.pr-form').getByRole('checkbox',{name:'Verifica sense eines d’edició'}).check();
        assert.match(await ui('.pr-help').textContent(),/pot executar codi/);
        for(const w of [320,390,1360])await resize(w,880);
      }
      await ui('.pr-objective').fill(task);
      await choose();
      const item=await post(ui('.pr-form .pr-primary'),'start');
      assert.ok(item.worker.name.includes('local-writer')&&item.reviewer.name.includes('local-review'));
      return item;
    };
    const shot=async label=>{
      if(!process.env.GREGAL_QA_SHOTS)return;
      await p.screenshot({path:path.resolve(process.env.GREGAL_QA_SHOTS,label+'.png'),animations:'disabled'});
    };
    const resize=async(width,height=800)=>{
      await p.setViewportSize({width,height});
      const bad=await panel.evaluate(el=>[el,...el.querySelectorAll('.pr-layout,.pr-body,.pr-form,.pr-detail')].filter(o=>o.scrollWidth>o.clientWidth+2&&o.clientWidth).map(o=>[o.className,o.scrollWidth,o.clientWidth]));
      assert.deepEqual(bad,[],`Horizontal overflow at ${width}px: ${JSON.stringify(bad)}`);
    };
    const api=async(path='',extra={})=>fetch(fixture.origin+'/api/persistent'+path,{...extra,headers:{Origin:fixture.origin,...extra.headers}});
    await p.goto(fixture.origin+'/codi/');
    // The top indicator is only shown for a running task.
    await openTasks();
    await options();
    await ui('[data-scope=draft]').click();
    await ui('.pr-objective').fill('Redacta una invitació per visitar el far de Roses.');
    await choose();
    for(const w of [320,390,700,822,1080,1440])await resize(w,w===1440?960:768);
    await shot('56-persistent-crea');
    const draft=await post(ui('.pr-form .pr-primary'),'start');
    await waitFor(()=>work===1,'first worker');
    await post(btn('Posa en pausa'),'pause');
    await ui('.pr-state.paused').waitFor();
    await note(opening);
    await ui('.pr-renew summary').click();
    const fields=ui('.pr-renew .pr-settings input');
    await fields.first().fill('4');
    await fields.last().fill('7');
    assert.match(await ui('.pr-renew .pr-worker option:checked').textContent(),/local-writer/);
    const resumed=await post(ui('.pr-actions .pr-primary'),'resume');
    assert.equal(resumed.spec.rounds,4);
    assert.equal(resumed.spec.minutes,7);
    assert.equal(resumed.id,draft.id);
    await waitFor(()=>review===2,'second review');
    await ui('.pr-state.review').waitFor();
    assert.match(await ui('.pr-detail').textContent(),/Falta el municipi/);
    await note(later);
    release();
    await ui('.pr-status .pr-state.done').waitFor();
    assert.deepEqual([work,review],[4,3]);
    assert.match(await ui('.pr-product').textContent(),/Ens hi trobem el 17 de maig/);
    assert.equal(await ui('blockquote').first().textContent(),target);
    assert.equal(await ui('.pr-round').count(),3);
    const read=await api('?id='+draft.id);
    const tag=read.headers.get('etag');
    assert.ok(tag);
    const detail=await read.json();
    assert.equal(detail.result.history[1].reason,'guidance');
    assert.equal(detail.result.history[1].review,undefined);
    assert.equal((await api('?id='+draft.id,{headers:{'If-None-Match':tag}})).status,304);
    await shot('57-persistent-fet');
    await btn('Crea un document').click();
    const doc=p.locator('#docsPanel .ProseMirror');
    await doc.waitFor();
    assert.ok((await doc.textContent()).includes(message));
    await p.locator('#docsClose').click();
    console.log('OK local worker and fresh reviewer, pause and renew, explicit CONTINUE, mid-review steering, proof, conditional GET and handoff to Docs.');
    stage='code';
    // Hold the initial list request so an early click cannot be silently lost.
    let releaseList;
    const pendingList=new Promise(resolve=>{releaseList=resolve});
    await p.route('**/api/persistent',async route=>{await pendingList;await route.continue()},{times:1});
    await openTasks();
    try {assert.equal(await ui('.pr-new').isDisabled(),true);}
    finally {releaseList();}
    await newTask();
    await p.evaluate(()=>{window.qa.away=true});
    const code=await start('code','Escriu la salutació al fitxer salutacio.txt i comprova-la.');
    const saved=path.join(fixture.cwd,'salutacio.txt');
    await ui('.pr-permission').waitFor();
    assert.equal(fs.existsSync(saved),false);
    assert.equal(await ui('.pr-hunk code').textContent(),target);
    assert.match(await ui('.pr-proposal').textContent(),/tot el contingut/);
    assert.ok((await ui('.pr-permission pre').textContent()).includes('salutacio.txt'));
    const notice=await p.evaluate(()=>window.qa.banners.at(-1));
    assert.equal(notice.open,'persistent:'+code.id);
    assert.doesNotMatch(JSON.stringify(notice),/salutacio|Roses|Tramuntana/);
    assert.equal(await p.evaluate(()=>window.qa.states.at(-1)),true);
    const item=await (await api('?id='+code.id)).json();
    const record=path.join(fixture.home,'persistent',code.id+'.json');
    const onDisk=fs.readFileSync(record,'utf8');
    assert.ok(!onDisk.includes(item.approval.token)&&!onDisk.includes(target));
    await ui('.pr-close').click();
    await p.locator('[data-rail=persistent].pr-wait').first().waitFor({state:'attached'});
    await p.evaluate(key=>{window.qa.away=false;window.qa.click(key)},notice.open);
    await ui('.pr-permission').waitFor();
    for(const w of [320,375,720,1360])await resize(w,880);
    await shot('58-persistent-permis');
    await p.evaluate(()=>{window.qa.away=true});
    await post(btn('Permet un cop'),'answer');
    await ui('.pr-status .pr-state.done').waitFor();
    assert.equal(fs.readFileSync(saved,'utf8'),target);
    const done=await p.evaluate(()=>({banners:window.qa.banners.filter(x=>x.open.startsWith('persistent:')),states:window.qa.states}));
    assert.equal(done.states.at(-1),false);
    assert.equal(done.banners.filter(m=>m.open===notice.open).length,2);
    assert.match(done.banners.at(-1).text,/revisió/);
    await p.evaluate(key=>{
      document.querySelector('.pr-panel[open] .pr-close').click();
      window.qa.away=false;window.qa.click(key);
    },notice.open);
    await ui('.pr-status .pr-state.done').waitFor();
    assert.ok((await ui('.pr-round summary').textContent()).includes('read'));
    const duplicate=()=>api('',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({action:'answer',id:code.id,approve:true,token:item.approval.token})});
    assert.equal((await duplicate()).status,409);
    assert.equal(steps,3);
    const all=await (await api()).json();
    assert.ok(all.models.code.name.includes('local-default'),'the normal chat model changed');
    console.log('OK sidebar badge and reopen, explicit one-shot approval, no credentials on disk, file verified, replay refused.');
    assert.match(await ui('.pr-source').textContent(),/salutacio\.txt:1/);
    stage='check';steps=0;
    await newTask();
    await ui('[data-scope=code]').click();
    await ui('.pr-shell').selectOption({value:'none'});
    assert.match(await ui('.pr-help').textContent(),/Terminal desactivada/);
    await inspect();
    assert.equal(await ui('.pr-shell').isVisible(),false);
    fs.writeFileSync(path.join(fixture.cwd,'check.test.cjs'),`const test=require('node:test');test('text',()=>{require('node:assert').equal(require('node:fs').readFileSync('salutacio.txt','utf8'),'El far de Roses');});`);
    const checked=await start('code','Comprova la salutació de salutacio.txt i valida el resultat amb Node.','node --test');
    assert.equal(checked.spec.check,'node --test');
    assert.equal(checked.spec.verify_only,true);
    await ui('.pr-permission').waitFor();
    assert.equal(await ui('.pr-hunk code').textContent(),'node --test');
    for(const w of [320,390,1360])await resize(w,880);
    await post(btn('Permet un cop'),'answer');
    await ui('.pr-status .pr-state.done').waitFor();
    assert.match(await ui('.pr-round .pr-test.passed').textContent(),/node --test/);
    await shot('93-persistent-prova');
    assert.equal(steps,4);
    console.log('OK editing tools disabled, only required command requested, file and line evidence, successful real test.');
    stage='retry';steps=0;review=0;
    await newTask();
    const reconnect=await start('inspect','Comprova el nom del far que hi ha a salutacio.txt.');
    await waitFor(()=>review===2,'second review attempt');
    const live=await (await api('?id='+reconnect.id)).json();
    const events=live.activity||[];
    assert.equal(events.filter(x=>x.kind==='retry'&&x.attempt===2&&x.total>=2).length,2);
    assert.equal(events.filter(x=>x.kind==='read'&&x.file==='salutacio.txt'&&x.state==='ok').length,1,'no repeated read on retry');
    assert.doesNotMatch(JSON.stringify(live),/do-not-display-upstream-data/);
    const transient=fs.readFileSync(path.join(fixture.home,'persistent',reconnect.id+'.json'),'utf8');
    assert.doesNotMatch(transient,/"activity"|do-not-display-upstream-data/);
    await ui('.pr-activity summary').click();
    await ui('.pr-activity li[data-step=retry]').nth(1).waitFor();
    assert.match(await ui('.pr-activity').textContent(),/Reintent/);
    assert.match(await ui('.pr-activity').textContent(),/salutacio\.txt/);
    for(const w of [320,390,780,1360])await resize(w,880);
    await shot('105-persistent-activitat');
    continueReview();
    await ui('.pr-status .pr-state.done').waitFor();
    assert.equal(steps,3);
    assert.equal((await (await api('?id='+reconnect.id)).json()).activity,undefined);
    console.log('OK retries visible during work and review, no repeated actions, private details omitted.');
    stage='drift';steps=0;review=0;
    fs.writeFileSync(path.join(fixture.cwd,'observat.txt'),target);
    await newTask();
    const drift=await start('inspect','Llegeix observat.txt i digues el nom del far.');
    await ui('.pr-status .pr-state.done').waitFor();
    assert.equal(await ui('.pr-round').count(),2);
    const freshFile=await (await api('?id='+drift.id)).json();
    assert.equal(freshFile.result.answer,changed);
    assert.equal(freshFile.result.history[0].reason,'source_changed');
    assert.equal(freshFile.result.history[0].review,undefined);
    assert.ok((await ui('.pr-round blockquote').textContent()).includes(changed));
    console.log('OK file changed after read and before review, stale MET ignored and new file verified.');
    stage='deny';steps=0;
    await newTask();
    const refused=await start('code','Desa un altre text a descarta.txt.');
    assert.equal(refused.spec.verify_only,undefined);
    assert.equal(refused.spec.check,undefined);
    await ui('.pr-permission').waitFor();
    const pending=await (await api('?id='+refused.id)).json();
    await p.goto('about:blank');
    await fixture.stop();await fixture.start();
    await p.goto(fixture.origin+'/codi/');
    await openTasks();
    await ui('.pr-task').filter({hasText:'descarta.txt'}).first().click();
    await ui('.pr-status .pr-state.paused').waitFor();
    assert.equal(await ui('.pr-permission').count(),0);
    const notSaved=path.join(fixture.cwd,'descarta.txt');
    assert.equal(fs.existsSync(notSaved),false);
    steps=0;
    await ui('.pr-renew summary').click();
    await ui('.pr-shell').selectOption({value:'none'});
    await post(ui('.pr-actions .pr-primary'),'resume');
    await ui('.pr-permission').waitFor();
    const fresh=await (await api('?id='+refused.id)).json();
    assert.notEqual(fresh.approval.token,pending.approval.token);
    assert.equal(fresh.spec.check,'none');
    await post(btn('Denega'),'answer');
    await ui('.pr-status .pr-state.blocked').waitFor();
    assert.equal(fs.existsSync(notSaved),false);
    const stopped=await (await api('?id='+refused.id)).json();
    assert.equal(stopped.result.reason,'denied');
    assert.deepEqual(fixture.faults,[]);
    assert.deepEqual(errors,[]);
    console.log('OK restart pauses work, new token required, denial blocks execution, 320-1440px.');
  }catch(e){
    if(p){
      console.error((await p.locator('.pr-panel').allTextContents().catch(()=>[])).join('').slice(-650));
      console.error(await p.locator('dialog[open]').evaluateAll(ds=>ds.map(d=>d.id||d.className)).catch(()=>[]));
    }
    throw fixture.faults[0]||e;
  }finally{continueReview();release();await browser?.close();await fixture.dispose()}
}
test().catch(e=>{console.error(e);process.exitCode=1});
