// node scripts/check-code-workspace.cjs <gregal executable>
const fs=require('node:fs');
const path=require('node:path');
const assert=require('node:assert/strict');
const cp=require('node:child_process');
const {chromium}=require('playwright');
const {startGregal}=require('./isolated-gregal.cjs');
const source=`package vent

import "math"

// Estacio resumeix les dades del sensor.
type Estacio struct {
    Nom      string
    Mesures  []float64
}

func (e Estacio) Mitjana() float64 {
    if len(e.Mesures) == 0 {
        return 0
    }

    var suma float64
    for _, v := range e.Mesures {
        suma += v
    }

    total := suma / float64(len(e.Mesures))
    return math.Round(total * 10) / 10
}
`;
function init({cwd,options}){
  fs.mkdirSync(path.join(cwd,'estacions'));
  fs.writeFileSync(path.join(cwd,'estacions','vent.go'),source);
  fs.writeFileSync(path.join(cwd,'estacions','dades.json'),'{"port":"Roses","vent":"Tramuntana"}\n');
  fs.writeFileSync(path.join(cwd,'notes.md'),'\uFEFF# Tramuntana\r\n\r\nEstació de Roses\r\n');
  fs.writeFileSync(path.join(cwd,'go.mod'),'module tramuntana\n\ngo 1.25\n');
  cp.execFileSync('git',['init','-b','main'],options);
  cp.execFileSync('git',['-c','core.autocrlf=false','add','--','go.mod','notes.md','estacions'],options);
}
async function run(){
 const app=await startGregal(process.argv[2],{init});
 let browser,p;
 const shots=process.env.GREGAL_QA_SHOTS;
 try{
  const log=[],errors=[];
  browser=await chromium.launch({channel:process.env.BENCH_BROWSER||'msedge'});
  p=await browser.newPage({viewport:{width:1460,height:910},acceptDownloads:true});
  p.setDefaultTimeout(7500);
  p.on('pageerror',e=>errors.push(e.message));
  p.on('request',req=>log.push(req.method()+' '+new URL(req.url()).pathname));
  const take=name=>shots?p.screenshot({path:path.resolve(shots,name+'.png'),animations:'disabled'}):null;
  const ui=selector=>p.locator('#fitxersPage '+selector);
  const keys=key=>p.keyboard.press(key);
  const editor=ui('.cp-code .cm-content');
  const dialog=p.locator('.cp-review');
  const file=path.join(app.cwd,'estacions','vent.go');
  const active=()=>p.evaluate(()=>window.gregal.viewActual());
  const disk=()=>fs.readFileSync(file,'utf8');
  const open=name=>ui('[data-path="'+name+'"] .cp-path:visible').click();
  const tree=()=>ui('.cp-stripe > button:first-child').click();
  const tab=path=>ui(`.cp-tab[data-path="${path}"] .cp-tab-name`).click();
  const button=(name)=>p.getByRole('button',{name,exact:true});
  const save=async()=>{
    await keys('Control+s');
    await dialog.waitFor();
    assert.equal(await dialog.locator('.cm-content').getAttribute('contenteditable'),'false');
    assert.equal(await dialog.locator('.cm-merge-revert').count(),0);
  };
  const submit=async(status=200)=>{
    const resp=p.waitForResponse(r=>r.request().method()==='PUT'&&r.url().includes('/api/file?'));
    await button('Confirma i desa').click();
    const res=await resp;
    assert.equal(res.status(),status);
    if(status===200)await dialog.waitFor({state:'hidden'});
  };
  async function checkLayout(width,height=810){
    await p.setViewportSize({width,height});
    await p.evaluate(()=>new Promise(r=>requestAnimationFrame(()=>requestAnimationFrame(r))));
    const [chat,offenders]=await p.evaluate(()=>{
      const broken=[];
      for(const node of document.querySelectorAll('#fileView,.cp-stripe,.cp-toolbar,.cp-footer,.cp-review,.cp-review-actions,#toolDockBody,#composer .composer-row')){
        if(node.offsetWidth&&node.scrollWidth>node.clientWidth+3)broken.push([node.id||node.className,node.scrollWidth,node.clientWidth]);
      }
      return [document.querySelector('#conversationPane').offsetWidth,broken];
    });
    if(width>1100)assert.ok(chat>=428,`Chat crushed at ${width} (${chat}px)`);
    assert.deepEqual(offenders,[],`Clipped at ${width} (${JSON.stringify(offenders)})`);
  }

  await p.goto(app.origin+'/codi/');
  await p.locator('#workspaceMeta [data-space=fitxers]').click();
  await open('estacions');
  await ui('[data-path="estacions/vent.go"]').waitFor();
  assert.ok(!log.some(q=>q.includes('editor.min.js')),'editor loaded before first file');
  await take('65-fitxers');
  await open('estacions/vent.go');
  await editor.waitFor();
  assert.equal(await active(),'fitxers');
  assert.equal(await p.locator('#docPane').isVisible(),false);
  assert.equal(log.filter(q=>q.includes('editor.min.js')).length,1);
  assert.ok(await editor.locator('span').count()>5);
  await keys('Control+p');
  const search=ui('input[type=search]');
  await search.fill('dades');
  await ui('.cp-hits .cp-path').first().waitFor();
  await keys('Enter');
  await ui('.cp-tab[data-path="estacions/dades.json"]').waitFor();
  const tabs=ui('.cp-tab-name');
  await tabs.nth(1).focus();
  await keys('ArrowRight');
  assert.equal(await tabs.nth(0).evaluate(n=>n===document.activeElement),true);
  await keys('End');
  assert.equal(await tabs.nth(1).evaluate(n=>n===document.activeElement),true);
  await keys('Home');await keys('Enter');
  await ui('.cp-tab[data-path="estacions/vent.go"] [aria-pressed=true]').waitFor();
  await take('66-codi-editor');
  await keys('Control+g');
  const go=ui('[name=line]');
  await go.fill('11');
  await keys('Enter');
  await ui('.cp-position').filter({hasText:'11'}).waitFor();
  await keys('Home');await keys('Shift+End');
  await keys('Control+Enter');
  const prompt=p.locator('#in');
  assert.match(await prompt.inputValue(),/@estacions\/vent\.go:11\n```go\nfunc \(e Estacio\) Mitjana/);
  assert.equal(await active(),'fitxers');
  await prompt.fill('');
  await editor.click();
  await keys('Control+f');
  await ui('[name=search]').fill('suma');
  await ui('input[name=replace]').fill('acumulat');
  await ui('[name=replaceAll]').click();
  await ui('.cp-edited').filter({hasText:'Sense desar'}).waitFor();
  await keys('Escape');
  await tab('estacions/dades.json');
  await tab('estacions/vent.go');
  assert.match(await editor.textContent(),/acumulat/);
  await keys('Control+z');
  await ui('.cp-edited').filter({hasText:'Desat'}).waitFor();
  await keys('Control+y');
  await save();
  assert.equal(disk(),source);
  assert.equal(log.filter(q=>q==='PUT /api/file').length,0);
  await take('67-revisio-codi');
  await button('Torna a editar').click();
  await editor.focus();await save();
  await submit();
  const saved=source.replaceAll('suma','acumulat');
  assert.equal(disk(),saved);
  console.log('OK lazy local editor, search, line range to chat, replace all, tabs, undo/redo, diff, confirmed save.');

  const grip= p.locator('#toolDock .cp-grip');
  const before=await p.locator('#toolDock').boundingBox();
  await grip.focus();
  await keys('ArrowLeft');
  assert.ok((await p.locator('#toolDock').boundingBox()).width>before.width);
  await keys('Home');
  await ui('.cp-stripe>button:last-child').click();
  assert.equal(await p.locator('#conversationPane').isVisible(),false);
  await ui('.cp-stripe>button:last-child').click();
  for(const w of [1200,1101,1040,780,520,390,320])await checkLayout(w);
  await take('68-editor-mobil');
  await checkLayout(1420,902);
  await editor.focus();await keys('Control+End');await p.keyboard.insertText('// nova proposta\n');
  await save();
  const external=saved.replace('return 0','return -1');
  fs.writeFileSync(file,external);
  await submit(412);
  await dialog.getByText('El fitxer ha canviat al disc').waitFor();
  await button('Carrega la versió del disc').waitFor();
  assert.equal(disk(),external);
  await take('69-editor-conflicte');
  const download=p.waitForEvent('download');
  await dialog.getByRole('button',{name:'Baixa una còpia'}).click();
  const copy=await download;
  assert.equal(fs.readFileSync(await copy.path(),'utf8'),saved+'// nova proposta\n');
  await button('Combina els canvis').click();
  await dialog.waitFor({state:'hidden'});
  assert.equal(disk(),external);
  assert.match(await editor.textContent(),/return -1[\s\S]+nova proposta/);
  await editor.focus();await save();await submit();
  const combined=external+'// nova proposta\n';
  assert.equal(disk(),combined);
  await editor.focus();await keys('Control+End');await keys('ArrowUp');await keys('End');
  await p.keyboard.insertText(' local');
  await save();
  const newer=combined.replace('nova proposta','nova proposta externa');
  fs.writeFileSync(file,newer);
  await submit(412);
  await button('Carrega la versió del disc').waitFor();
  assert.equal(await button('Combina els canvis').count(),0);
  p.once('dialog',d=>d.accept());
  await button('Carrega la versió del disc').click();
  await dialog.waitFor({state:'hidden'});
  assert.equal(disk(),newer);
  await tree();await search.fill('');await open('notes.md');
  await ui('.cp-tab[data-path="notes.md"]').waitFor();
  await editor.focus();await keys('Control+End');await p.keyboard.insertText('Temperatura 14 °C\n');
  await save();
  await checkLayout(320,680);
  await submit();
  assert.equal(fs.readFileSync(path.join(app.cwd,'notes.md'),'utf8'),'\uFEFF# Tramuntana\r\n\r\nEstació de Roses\r\nTemperatura 14 °C\r\n');
  await checkLayout(1440);
  await p.evaluate(()=>window.gregal.openFileRef('estacions/vent.go:11-13'));
  await ui('.cp-toolbar button').filter({has:p.locator('svg')}).first().waitFor();
  await keys('Control+Enter');
  assert.match(await prompt.inputValue(),/@estacions\/vent\.go:11-13[\s\S]+return -1/);
  assert.equal(log.filter(q=>q==='PUT /api/file').length,5);
  await tree();
  await ui('.cp-create').click();
  const draft=p.locator('dialog.cp-new');
  const name=draft.locator('input');
  const enter=async path=>{await name.fill(path);await name.press('Enter')};
  await enter('notes.md');
  await draft.locator('[role=alert]').getByText(/ja existeix/).waitFor();
  await checkLayout(320,680);
  await enter('estacions/girona.ts');
  await draft.waitFor({state:'detached'});
  const conflict=path.join(app.cwd,'estacions','girona.ts');
  assert.equal(fs.existsSync(conflict),false);
  await editor.focus();await p.keyboard.insertText('export const lloc = "Girona";');
  await save();
  assert.equal(fs.existsSync(conflict),false);
  await checkLayout(320,680);
  fs.writeFileSync(conflict,'canvi extern');
  await submit(412);
  await button('Canvia la ruta').click();
  await enter('estacions/girona-nova.ts');
  await draft.waitFor({state:'detached'});
  await checkLayout(1360,890);
  await editor.focus();await save();
  await submit();
  assert.equal(fs.readFileSync(conflict,'utf8'),'canvi extern');
  assert.equal(fs.readFileSync(path.join(app.cwd,'estacions','girona-nova.ts'),'utf8'),'export const lloc = "Girona";');
  console.log('OK new draft, exclusive publish conflict, rename and confirm without losing contents.');
  assert.deepEqual(errors,[]);
  assert.deepEqual(app.faults,[]);
  assert.equal(app.calls.length,0);
  console.log('OK layout from 320-1460px, split and expand, external conflict, draft copy, merge, reload, CRLF and BOM retained. No model calls.');
 }catch(e){
   if(p){
    console.error((await p.locator('#fitxersPage .cp-msg,.cp-review .cp-msg,.cp-footer').allTextContents()).join(' ').slice(-380));
    if(shots)await p.screenshot({path:path.resolve(shots,'qa-code-issue.png')});
   }
   throw e;
 }finally{await browser?.close();await app.dispose()}
}
run().catch(e=>{console.error(e);process.exitCode=1;});
