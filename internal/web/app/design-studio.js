import { editedFrom, openProjects, projectState, projectLink, saveLinkedProject } from './design-projects.js';
import { saveQueue } from './design-save.js';
import { backgroundPhoto, FORMATS, SHAPES, LIMITS, clamp, layer, newDesign, readDesign, historyOf, patchLayer, changeFormat, hitLayer, resizeLayer, angleTo, styleOf, withStyle, groupOf, grouped, ungrouped, snapped, recolor, addLayer, moveInStack, moveToEdge, projectFile, assetBudget } from './design-model.js';
import { paint, canvasFile, embedImage, preparePhotos, arcFrame } from './design-render.js';
import { templates, PALETTES } from './design-templates.js';
import { controls } from './design-controls.js';
import { discover } from './design-discover.js';
import { layerClipboard } from './design-clipboard.js';
import { editPhoto } from './design-crop.js';
import { keepColor, dropColor } from './design-colors.js';
import { loadFonts } from './design-fonts.js';
import { arrange, boxOf, cloneInPlace, marks, pickedLayers, scaleSelection, stackChange, translate, inMarquee } from './design-selection.js';
import { editTexts, textSlots, textChanges } from './design-text.js';
import { asBook, changePage, insertPages, pageCount, pageIndex, pagesOf, viewPage } from './design-pages.js';
import { filmstrip, presentPages } from './design-film.js';

// The working copy is private to this tab. The saved design is portable and
// self contained. No browser storage, user directory or network is required.
let session=null,currentQueue=null;
const localEdits=new WeakSet(),downloaded=new WeakSet();
window.addEventListener('beforeunload',event=>{
  const d=session?.current;
  if(!d||downloaded.has(d))return;
  const state=projectState(d);
  if(currentQueue?.dirty()||state==='edited'||(state!=='saved'&&localEdits.has(d))){
    event.preventDefault();
    event.returnValue='';
  }
});
const savedName=d=>(d.title.trim().replace(/[\\/:*?"<>|\u0000-\u001f]/g,'-')||'Gregal').slice(0,85);
function download(blob,name) {
  const link=document.createElement('a');
  link.href=URL.createObjectURL(blob);link.download=name;
  link.click();
  setTimeout(()=>URL.revokeObjectURL(link.href),30000);
}

function showDesign(source,templateIndex,onUse,draft) {
  if(document.querySelector('.design-studio'))return;
  const ca=document.documentElement.lang==='ca',t=(a,b)=>ca?a:b;
  const items=templates(ca), ui=controls(t,items,!!onUse);
  const dlg=document.createElement('dialog');
  dlg.className='design-studio';
  dlg.classList.toggle('ds-insert-mode',!!onUse);
  dlg.classList.toggle('ds-offline-tools',!window.gregalStudio);
  dlg.setAttribute('aria-label',ui.label);
  dlg.innerHTML=ui.frame;
  document.body.append(dlg);
  const $=sel=>dlg.querySelector(sel);
  const button=id=>$(`[data-do="${id}"]`);
  const paper=$('.ds-paper'),canvas=$('.ds-paper canvas'),outline=$('.ds-outline');
  const ghosts=$('.ds-members'),marquee=$('.ds-marquee');
  let multi=false,ids=new Set(),look=null;
  const viewport=$('.ds-viewport'),props=$('.ds-properties'),stack=$('.ds-layers');
  const title=$('[data-title]'),format=$('[data-format]'),status=$('.ds-status');
  const guideX=$('.ds-guide-x'),guideY=$('.ds-guide-y'),menu=$('.ds-export');
  const hist=session??=historyOf(items[source?items.length-1:0]);
  const doc=()=>hist.current, selected=()=>doc().layers.find(l=>l.id===active);
  const narrow=()=>window.matchMedia('(max-width: 860px)').matches;
  let active=null,scale=1,zoom=1,drag=null,replaceId=null,assets=new Map();
  const film=filmstrip(dlg,t,doc,()=>assets);
  const inspiration=discover(dlg,t,items.length);
  let busy=false,scheduled=0,toastTimer=0,suspended=false;
  const help=narrow()?t('Toca una capa per editar-la · Tria’n més des de Capes','Tap a layer to edit · Select more in Layers'):
    t('Maj + clic per seleccionar més capes · Doble clic per editar · Arrossega una foto per afegir-la','Shift-click for more layers · Double-click to edit · Drop in a photo');
  const autosave=saveQueue({save:saveLinkedProject,notify:()=>{
    if(!dlg.isConnected)return;
    clearTimeout(toastTimer);
    idle();draw();
  }});
  currentQueue=autosave;
  function idle(){
    const state=autosave.state();
    button('projects').dataset.autosave=state;
    status.textContent=({
      off:help,
      saved:t('Desament automàtic · Al dia','Autosave · Up to date'),
      pending:t('Desament automàtic · Canvis pendents','Autosave · Changes pending'),
      saving:t('Desant al perfil…','Saving to profile…'),
      failed:t('No s’ha desat. Obre Projectes per revisar el canvi o descarrega el disseny.',
        'Could not save. Open Projects to review or download the design.'),
    })[state];
    status.toggleAttribute('data-error',state==='failed');
  }
  function notice(msg,error=false) {
    clearTimeout(toastTimer);
    status.textContent=msg;status.toggleAttribute('data-error',error);
    toastTimer=setTimeout(idle,error?9000:3700);
  }
  function report(e){
    notice(({
      'file-limit':t('El disseny és massa gran. Redueix les fotos abans de desar.','Design too large. Reduce the photos before saving.'),
      'layer-limit':t('Màxim de 80 capes.','Maximum of 80 layers.'),
      'qr-long':t('Massa text per a un codi QR: fins a 213 caràcters senzills.','Too much text for a QR code: up to 213 plain characters.'),
      'page-limit':t('Cada projecte admet fins a 64 pàgines.','Each project supports up to 64 pages.'),
      'photo-size':t('Tria PNG, JPEG o WebP de fins a 16 Mpx i 24 MB. Màxim de 32 Mpx en total.','Choose PNG, JPEG or WebP up to 16 MP and 24 MB. Maximum 32 MP in total.'),
      'clipboard':t('No s’ha pogut copiar. Pots descarregar el PNG.','Could not copy. You can download the PNG.'),
      'export':t('No s’ha pogut exportar.','Could not export.'),
      'large':t('El disseny pesa massa per inserir-lo. Redueix les fotos o la mida de la pàgina.','The design is too heavy to insert. Reduce the photos or the page size.'),
      'dimensions':t('Cada costat ha de tenir entre 128 i 4096 px, amb un màxim de 16 Mpx.','Use 128–4096 px per side, up to 16 MP.'),
    })[e?.message]||t('No s’ha pogut obrir. Comprova el format del fitxer.','Could not open. Check the file format.'),true);
  }
  function panel(name){
    dlg.dataset.panel=name;
    for(const b of dlg.querySelectorAll('.ds-mobile button'))b.setAttribute('aria-pressed',String(b.dataset.do===name));
  }
  function outlineBox(el,l){
    Object.assign(el.style,{width:l.w*scale+'px',height:l.h*scale+'px',
      left:l.x*scale+'px',top:l.y*scale+'px',transform:`rotate(${l.angle||0}deg)`});
  }
  function position(l){
    const members=pickedLayers(doc(),ids);
    while(ghosts.childElementCount>members.length)ghosts.lastChild.remove();
    members.forEach((item,i)=>{
      if(!ghosts.children[i])ghosts.append(document.createElement('i'));
      outlineBox(ghosts.children[i],item);
    });
    const target=members.length?boxOf(members):l;
    outline.hidden=!target||target.hidden;
    if(outline.hidden)return;
    outline.classList.toggle('ds-fixed',!!target.locked);
    outline.classList.toggle('ds-multi',members.length>0);
    outlineBox(outline,target);
  }
  function setIDs(items){
    const list=[...items];
    active=list.at(-1)??null;
    ids=list.length>1?new Set(list):new Set();
  }
  function selectMany(items){
    hist.end();
    setIDs(items);
    inspector();layers();draw();
  }
  function toggle(id){
    const l=doc().layers.find(x=>x.id===id);
    if(!l||l.locked||l.hidden){
      notice(t('Desbloca i mostra la capa per afegir-la a la selecció.','Unlock and show the layer before selecting it.'));
      return;
    }
    const items=new Set(ids),primary=selected();
    if(primary&&!primary.locked&&!primary.hidden)items.add(active);
    if(items.has(id))items.delete(id);else items.add(id);
    selectMany(items);
  }
  function render(){
    scheduled=0;
    const d=doc(),l=selected();
    // Bound interactive raster size independently of the full export.
    const width=Math.round(Math.min(d.width,Math.max(1,paper.clientWidth*(window.devicePixelRatio||1)*1.25)));
    const sizes=paint(canvas,d,assets,width);
    film.schedule();
    position(l);
    const fit=$('[data-fit]');
    if(fit){
      const size=sizes.get(l?.id);
      fit.hidden=!size||size>l.size-.5;
      if(!fit.hidden)fit.textContent=t('Text ajustat a ','Type fitted to ')+Math.round(size)+' px';
    }
    button('projects').dataset.state=projectState(d);
    button('rewrite').disabled=!textSlots(d).length;
    button('series').disabled=button('rewrite').disabled;
    button('undo').disabled=!hist.canUndo;
    button('redo').disabled=!hist.canRedo;
  }
  function draw(){
    if(!scheduled)scheduled=requestAnimationFrame(render);
  }
  function fit(){
    const d=doc(),padding=narrow()?38:76;
    const w=viewport.clientWidth-padding,h=viewport.clientHeight-padding;
    scale=Math.max(.02,Math.min(w/d.width,h/d.height))*zoom;
    paper.style.width=d.width*scale+'px';paper.style.height=d.height*scale+'px';
    button('fit').textContent=Math.round(scale*100)+'%';
    draw();
  }
  function layers(){
    const scroll=stack.querySelector('.ds-stack-list')?.scrollTop||0;
    stack.innerHTML=ui.stack(doc(),selected(),ids,multi);
    const list=stack.querySelector('.ds-stack-list');
    list.scrollTop=scroll;
    const row=list.querySelector('[data-active="true"]');
    if(row){
      const r=row.getBoundingClientRect(),b=list.getBoundingClientRect();
      if(r.top<b.top)list.scrollTop-=b.top-r.top;
      if(r.bottom>b.bottom)list.scrollTop+=r.bottom-b.bottom;
    }
  }
  function inspector(keep=false){
    const wasOpen=keep&&props.querySelector('details[data-position]')?.open;
    const effectsOpen=keep&&props.querySelector('details[data-effects]')?.open;
    const scroll=keep?props.scrollTop:0;
    props.innerHTML=ui.properties(doc(),selected(),ids);
    if(wasOpen&&props.querySelector('[data-position]'))props.querySelector('[data-position]').open=true;
    if(effectsOpen&&props.querySelector('[data-effects]'))props.querySelector('[data-effects]').open=true;
    props.scrollTop=scroll;
  }
  function refresh(keep=false){
    const d=doc();
    if(ids.size)setIDs(pickedLayers(d,ids).map(l=>l.id));
    if(!selected())active=null;
    title.value=d.title;
    format.value=FORMATS.find(([,w,h])=>d.width===w&&d.height===h)?.[0]||'custom';
    $('[data-dim]').textContent=`${d.width} × ${d.height} px`;
    film.update();inspector(keep);layers();fit();
  }
  function select(id,edit=false){
    hist.end();
    multi=false;ids.clear();active=id;
    inspector();layers();draw();
    if(edit){
      panel('edit');
      const text=$('textarea[data-field=text]');
      if(text){text.focus();text.select();}
    }
  }
  function update(next,gesture){
    if(next===doc())return;
    hist.commit(editedFrom(doc(),next),gesture);
    localEdits.add(next);
    autosave.update(projectLink(next),next,assets);
  }
  function commit(d,id=active,gesture=null,fresh=false){
    if(d===doc())return;
    if(d.width!==doc().width||d.height!==doc().height)zoom=1;
    const keep=id===active;
    if(fresh){autosave.disable();hist.commit(d);}else update(d,gesture);
    if(id instanceof Set)setIDs(id);
    else{
      if(fresh||id==null||id!==active){ids.clear();multi=false;}
      active=id;
    }
    refresh(keep);
  }
  function patch(changes){
    const l=selected();if(!l||l.locked)return;
    commit(patchLayer(doc(),l.id,changes));
  }
  function insert(item){
    const d=addLayer(doc(),item);
    if(item.kind==='photo')assetBudget(d);
    commit(d,d.layers.at(-1).id);panel('canvas');
  }
  function dimensions(width,height){
    if(![width,height].every(n=>Number.isInteger(n)&&n>=128&&n<=LIMITS.side)||width*height>LIMITS.pixels)throw Error('dimensions');
    commit(changeFormat(doc(),width,height));
    panel('canvas');
  }
  function design(index){
    const next=items[index]||inspiration.get(index);if(!next)return;
    if(pageCount(doc())>1){
      const d=doc(),pages=pagesOf(d);
      pages[pageIndex(d)]=changeFormat(next,d.width,d.height);
      assets=new Map();commit(asBook(pages,pageIndex(d),d.title),null);panel('canvas');
      return;
    }
    commit({...next},null,null,true);panel('canvas');assets.clear();
  }
  async function turnPage(d,index,op){
    if(!op&&(!Number.isInteger(index)||index<0||index>=pageCount(d)))return;
    const next=op?changePage(d,op):viewPage(d,index);
    if(next===d)return;
    assetBudget(next);
    const images=await preparePhotos(next,assets);
    if(!dlg.open||doc()!==d)return;
    assets=images;
    if(op)commit(next,null);
    else{
      if(localEdits.has(d))localEdits.add(next);
      if(downloaded.has(d))downloaded.add(next);
      hist.view(editedFrom(d,next));ids.clear();multi=false;active=null;refresh();
    }
    panel('canvas');
  }
  async function run(fn){
    if(busy)return false;
    busy=true;dlg.setAttribute('aria-busy','true');
    // Only explicit transitions wait. Normal background saves leave the
    // controls editable, including while a previous version is in flight.
    const fields=dlg.querySelectorAll('input:enabled,textarea:enabled,select:enabled');
    fields.forEach(field=>{field.disabled=true;});
    try{await fn();return true;}
    catch(e){report(e);return false;}
    finally{
      busy=false;dlg.removeAttribute('aria-busy');
      fields.forEach(field=>{if(field.isConnected)field.disabled=false;});
    }
  }
  async function image(input,replace){
    const pic=await embedImage(input);
    const d=doc();
    const l=d.layers.find(i=>i.id===replace&&i.kind==='photo'&&!i.locked);
    const ratio=.76*Math.min(d.width/pic.w,d.height/pic.h);
    const w=pic.w*ratio,h=pic.h*ratio;
    const updated=l?patchLayer(d,l.id,{source:pic.source,zoom:1,panX:.5,panY:.5}):
      addLayer(d,layer('photo',{source:pic.source,x:(d.width-w)/2,y:(d.height-h)/2,w,h}));
    assetBudget(updated);
    assets=await preparePhotos(updated,assets);
    commit(updated,l?l.id:updated.layers.at(-1).id);
    panel('canvas');
  }
  function flux(l){
    const original=l&&assets.get(l.source);
    window.gregalStudio(original,async result=>run(()=>image(result,l?.id)));
  }
  async function openFile(input){
    if(!input)return;
    if(!await autosave.flush()){idle();return;}
    if(input.size>LIMITS.file)throw Error('file-limit');
    const d=readDesign(await input.text());
    assets=await preparePhotos(d,assets);
    commit(d,null,null,true);panel('canvas');
    notice(t('Disseny obert.','Design opened.'));
  }
  const receive=input=>run(()=>/\.json$/i.test(input.name)?openFile(input):image(input));
  async function travel(action){
    const d=hist[action]();
    try {assets=await preparePhotos(d,assets);}
    catch(e){hist[action==='undo'?'redo':'undo']();throw e;}
    if(!autosave.enabled(projectLink(d)))autosave.disable();
    else autosave.update(projectLink(d),d,assets);
    refresh(true);
  }
  function exportMenu(open){
    menu.hidden=!open;
    button('export').setAttribute('aria-expanded',String(open));
  }
  async function exportFile(kind){
    const d=doc(),temp=document.createElement('canvas');
    const clear=kind!=='jpeg'&&$('[data-transparent]').checked;
    paint(temp,d,assets,d.width,clear);
    const file=canvasFile(temp,kind==='jpeg'?'image/jpeg':'image/png');
    if(kind==='copy'){
      try{
        await navigator.clipboard.write([new ClipboardItem({'image/png':file})]);
        notice(t('Imatge copiada.','Image copied.'));
      }catch{throw Error('clipboard');}
    }else{
      download(await file,`${savedName(d)}.${kind==='jpeg'?'jpg':'png'}`);
      notice(t('Imatge exportada.','Image exported.'));
    }
  }
  async function insertInDocs(){
    const d=doc(),temp=document.createElement('canvas');
    const transparent=$('[data-transparent]').checked;
    // Keep the editable design intact. Docs embeds a local PNG snapshot.
    let width=d.width,blob;
    do{
      paint(temp,d,assets,width,transparent);
      blob=await canvasFile(temp);
      if(blob.size<=10*1024*1024)break;
      width=Math.floor(width*.75);
    }while(width>=128);
    if(blob.size>10*1024*1024)throw Error('large');
    const file=new File([blob],savedName(d)+'.png',{type:'image/png'});
    if(await onUse(file,{design:true,caption:d.title})===false){
      notice(t('No s’ha pogut inserir. El disseny continua aquí.','Could not insert the image. Your design is still here.'),true);
      return;
    }
    dlg.close();
  }
  function save(){
    const d=doc();
    download(projectFile(d),savedName(d)+'.gregal-design.json');
    downloaded.add(d);
    notice(t('Disseny descarregat. Torna’l a obrir per editar les capes.','Design downloaded. Reopen to edit its layers.'));
  }
  function insertText(text=t('El teu text','Your text')){
    const {width:w,height:h}=doc();
    insert(layer('text',{text,x:w*.15,y:h*.42,w:w*.7,h:h*.16,
      size:Math.min(w,h)*.095,align:'center',weight:700,fill:'#131f3a'}));
    select(active,true);
  }
  function insertShape(shape){
    const {width:w,height:h}=doc();
    const s=Math.min(w,h)*.32;
    const height=shape==='line'?Math.max(4,s*.036):s;
    insert(layer('shape',{x:(w-s)/2,y:(h-height)/2,w:s,h:height,shape,fill:'#f1754d'}));
  }
  function centerCanvas(){
    viewport.scrollLeft=(viewport.scrollWidth-viewport.clientWidth)/2;
    viewport.scrollTop=(viewport.scrollHeight-viewport.clientHeight)/2;
  }
  function zoomBy(factor){
    zoom=factor?clamp(zoom*factor,.45,4):1;
    fit();centerCanvas();panel('canvas');
  }
  function act(key,extend=false){
    const [action,value]=key.split('-');
    const id=Number(value),d=doc(),l=selected();
    if(action!=='export')exportMenu(false);
    if(busy||drag)return;
    // Undo within this project can simply replace the pending snapshot.
    // Moving to a different project must drain the previous queue first.
    const exploring=['ideas','ideasMobile','surprise'].includes(action);
    const leaving=exploring||['projects','design','close','open','insert','series','myTemplates'].includes(action)||
      ((action==='undo'||action==='redo')&&!autosave.enabled(projectLink(hist.peek(action))));
    if(autosave.dirty()&&!autosave.error&&leaving){
      run(()=>autosave.flush()).then(()=>{
        if(!dlg.open)return;
        if(autosave.error)act('projects');else act(key,extend);
      });
      return;
    }
    if(['edit','library','canvas','layers'].includes(action)){panel(action);return;}
    if(action==='pages'){
      if(!value)film.update(true);else run(()=>turnPage(d,null,value));
      return;
    }
    if(action==='goto'){run(()=>turnPage(d,id));return;}
    if(action==='present'){presentPages(d,assets,t);return;}
    if(action==='myTemplates'){
      if(autosave.error){act('projects');return;}
      run(async()=>{
        const {openTemplates}=await import('./design-library.js');
        if(!dlg.open)return;
        openTemplates(d,assets,t,(next,pictures)=>{
          if(!dlg.open||doc()!==d)return;
          assets=pictures;localEdits.add(next);
          commit(next,null,null,true);panel('canvas');
          notice(t('Còpia nova · Fes servir «Adapta els textos» per personalitzar-la.',
            'New copy · Use Adapt the text to personalize it.'));
        },()=>act('ideas'));
      });
      return;
    }
    if(action==='series'){
      if(autosave.error){act('projects');return;}
      run(async()=>{
        const {seriesDialog}=await import('./design-series-view.js');
        if(!dlg.open)return;
        seriesDialog(d,assets,t,next=>{
          localEdits.add(next);
          commit(next,null,null,true);panel('canvas');
          notice(pageCount(next)+t(' pàgines creades en un projecte nou.',' pages created in a new project.'));
        });
      });
      return;
    }
    if(exploring){
      if(autosave.error){act('projects');return;}
      run(async()=>{
        const {openIdeas}=await import('./design-ideas.js');
        if(!dlg.open)return;
        openIdeas(d,t,(next,pictures,append)=>{
          if(!dlg.open||doc()!==d)return;
          if(append){
            const book=insertPages(d,pagesOf(next).map(page=>changeFormat(page,d.width,d.height)));
            assetBudget(book);assets=pictures;
            commit(book,null);panel('canvas');return;
          }
          assets=pictures;localEdits.add(next);
          commit(next,null,null,true);panel('canvas');
          notice(t('Disseny nou · Desfés per recuperar l’anterior.','New design · Undo to restore the previous one.'));
        },action==='surprise');
      });
      return;
    }
    if(action==='undo'||action==='redo'){run(()=>travel(action));return;}
    if(ids.size>1&&['up','down','delete','duplicate'].includes(action)){
      const result=stackChange(d,ids,action);
      commit(result.doc,result.ids);
      return;
    }
    if(action==='pdf'){
      run(async()=>{
        const {printDialog}=await import('./design-print.js');
        if(!dlg.open)return;
        const pdf=await printDialog(d,assets,t);
        if(pdf)download(pdf,savedName(d)+'.pdf');
        if(dlg.open)button('export').focus();
      });
      return;
    }
    if(['pptx','pptxFlat','zip'].includes(action)){
      run(async()=>{
        const {exportPackage}=await import('./design-package.js');
        const file=await exportPackage(d,assets,t,action,$('[data-transparent]').checked);
        if(file)download(file,savedName(d)+(action==='pptxFlat'?'-visual.pptx':'.'+action));
        if(dlg.open)button('export').focus();
      });
      return;
    }
    if(['png','jpeg','copy'].includes(action)){run(()=>exportFile(action));return;}
    switch(action){
      case 'close':dlg.close();break;
      case 'save':save();break;
      case 'insert':if(onUse)run(insertInDocs);break;
      case 'projects':openProjects(d,assets,t,{
        autosave,changed:draw,
        load:(next,pictures)=>{assets=pictures;commit(next,null,null,true);panel('canvas');},
      });break;
      case 'background':commit(backgroundPhoto(d,active));panel('canvas');break;
      case 'export':exportMenu(menu.hidden);break;
      case 'open':$('[data-load]').click();break;
      case 'in':zoomBy(1.25);break;
      case 'out':zoomBy(.8);break;
      case 'fit':zoomBy(0);break;
      case 'page':select(null);panel('edit');break;
      case 'flip':dimensions(d.height,d.width);break;
      case 'design':design(id);break;
      case 'earlierIdeas':inspiration.previous();break;
      case 'laterIdeas':inspiration.next();break;
      case 'remix':if(l?.kind==='art'&&l.seed!==undefined)patch({seed:crypto.getRandomValues(new Uint32Array(1))[0]});break;
      case 'copyLayers':clip.copy();break;
      case 'copyStyle':
        if(l){look=styleOf(l);notice(t('Estil copiat. Selecciona un altre element i enganxa’l.','Style copied. Select another element and paste it.'));}
        break;
      case 'pasteStyle':{
        if(!look){notice(t('Primer copia l’estil d’un element.','Copy the style of an element first.'));break;}
        const targets=ids.size?pickedLayers(d,ids):l&&!l.locked?[l]:[];
        if(targets.length)commit({...d,layers:d.layers.map(i=>targets.includes(i)?withStyle(i,look):i)});
        break;
      }
      case 'pasteLayers':clip.paste();break;
      case 'repeatLayers':clip.repeat();break;
      case 'text':insertText();break;
      case 'rewrite':editTexts(d,assets,t,next=>{commit(next,null);panel('canvas');});break;
      case 'qr':
        (async()=>{
          const text=(await window.gregalAsk(t('Enllaç o text del codi QR','Link or text for the QR code'),'https://'))?.trim();
          if(!text||!dlg.open)return;
          const {qrPicture}=await import('./design-qr.js');
          const pic=qrPicture(text),d=doc(),side=Math.min(d.width,d.height)*.3;
          const next=addLayer(d,layer('photo',{source:pic.source,x:(d.width-side)/2,y:(d.height-side)/2,w:side,h:side}));
          assetBudget(next);
          const images=await preparePhotos(next,assets);
          if(!dlg.open||doc()!==d)return;
          assets=images;commit(next,next.layers.at(-1).id);panel('canvas');
        })().catch(report);
        break;
      case 'data':
        (async()=>{
          const {askData}=await import('./design-data-view.js');
          const answer=await askData(t);
          if(!answer||!dlg.open)return;
          const {series,tableLayers,barLayers,pieSlices,piePicture,pieLayers}=await import('./design-data.js');
          const d=doc(),art=d.layers.find(i=>i.kind==='art');
          const colors=(art?.colors?.length?art.colors:PALETTES[0].slice(1)).filter(c=>c.toLowerCase()!==d.background.toLowerCase());
          const rect={x:d.width*.12,y:d.height*.3,w:d.width*.76,h:d.height*.4};
          let items;
          if(answer.kind==='table')items=tableLayers(answer.rows,{...rect,h:Math.min(rect.h,d.height*.07*answer.rows.length)},d.background,colors[0]);
          else if(answer.kind==='bars')items=barLayers(series(answer.rows),rect,d.background,colors);
          else{
            const slices=pieSlices(series(answer.rows));
            items=pieLayers(slices,piePicture(slices,colors),rect,d.background,colors);
          }
          let next=d;
          const added=new Set();
          for(const item of items){next=addLayer(next,item);added.add(next.layers.at(-1).id);}
          next=grouped(next,added);
          assetBudget(next);
          const images=await preparePhotos(next,assets);
          if(!dlg.open||doc()!==d)return;
          assets=images;commit(next,null);selectMany([...added]);panel('canvas');
        })().catch(report);
        break;
      case 'elements':case 'moreElements':
        run(async()=>{
          const {elements}=await import('./design-elements.js');
          if(dlg.open)elements(t,ui.names,item=>{if(dlg.open)insert(item);},d);
        });break;
      case 'toggleGradient':
        if(l){
          const gradient=l.gradient?'':(l.fill.toLowerCase()==='#ee6655'?'#704eee':'#ee6655');
          patch({gradient,direction:l.direction??30});
        }
        break;
      case 'shape':if(SHAPES.includes(value))insertShape(value);break;
      case 'photo':case 'replace':
        replaceId=action==='replace'?l?.id:null;$('[data-file]').click();break;
      case 'flux':flux();break;
      case 'crop':
        if(l?.kind==='photo')editPhoto(l,assets.get(l.source),t,next=>{
          if(doc()===d)commit(patchLayer(d,l.id,next));
        });
        break;
      case 'retouch':if(l?.kind==='photo')flux(l);break;
      case 'cutout':
        if(l?.kind==='photo'&&!l.locked)run(async()=>{
          const {cutout}=await import('./design-cutout.js');
          if(!dlg.open||doc()!==d)return;
          const source=await cutout(assets.get(l.source),t,download);
          if(!source||!dlg.open||doc()!==d)return;
          const next=patchLayer(d,l.id,{source});
          assetBudget(next);
          const pictures=await preparePhotos(next,assets);
          if(!dlg.open||doc()!==d)return;
          assets=pictures;commit(next,l.id);
          notice(t('Fons eliminat. Pots desfer el canvi.','Background removed. You can undo this change.'));
        });
        break;
      case 'multi':multi=!multi;layers();break;
      case 'finishset':multi=false;layers();panel('edit');break;
      case 'clearset':select(null);panel('canvas');break;
      case 'arrange':commit(arrange(d,ids,value),ids);break;
      case 'select':
        if(multi||extend)toggle(id);
        else{select(id);panel('edit');}
        break;
      case 'lock':case 'hide':{
        const layer=d.layers.find(i=>i.id===id);
        const attr=action==='lock'?'locked':'hidden';
        if(layer)commit(patchLayer(d,id,{[attr]:!layer[attr]}),id);
        break;
      }
      case 'delete':if(l&&!l.locked)commit({...d,layers:d.layers.filter(i=>i!==l)},null);break;
      case 'duplicate':if(l){const {group,...copy}=l;insert({...copy,locked:false,hidden:false,x:l.x+26,y:l.y+26});}break;
      case 'group':if(ids.size>1)commit(grouped(d,ids),ids);break;
      case 'ungroup':if(ids.size)commit(ungrouped(d,ids),ids);break;
      case 'up':case 'down':commit(moveInStack(d,active,action==='up'?1:-1));break;
      case 'front':case 'back':commit(moveToEdge(d,active,action==='front'));break;
      case 'bold':if(l)patch({weight:l.weight>=700?400:700});break;
      case 'italic':if(l)patch({italic:!l.italic});break;
      case 'underline':case 'caps':case 'bullets':if(l?.kind==='text')patch({[action]:!l[action]});break;
      case 'textfx':
        if(l?.kind==='text'){
          const fx={plain:{outline:0,shadow:0},lift:{outline:0,shadow:.06},edge:{outline:.04,shadow:0},pop:{outline:.03,shadow:.07}}[value];
          if(fx)patch({...fx,accent:l.accent||(l.fill==='#ffffff'?'#153b59':'#ffffff')});
        }
        break;
      case 'textv':if(l?.kind==='text')patch({valign:value});break;
      case 'toggleHighlight':
        if(l?.kind==='text')patch({highlight:l.highlight?'':(l.fill.toLowerCase()==='#ffe27a'?'#16344f':'#ffe27a')});
        break;
      case 'pickColor':
        new globalThis.EyeDropper().open().then(({sRGBHex})=>{
          if(dlg.open&&/^#[0-9a-f]{6}$/i.test(sRGBHex))act('swatch-'+sRGBHex.toLowerCase());
        },()=>{});
        break;
      case 'keepColor':case 'dropColor':
        (action==='keepColor'?keepColor:dropColor)(l?l.fill:d.background);inspector();break;
      case 'mirrorX':case 'mirrorY':
        if(l&&l.kind!=='text'){
          const flip=action==='mirrorX'?'flipX':'flipY',pan=action==='mirrorX'?'panX':'panY';
          // A mirrored photo keeps the same part of the picture in its frame.
          patch(l.kind==='photo'?{[flip]:!l[flip],[pan]:1-l[pan]}:{[flip]:!l[flip]});
        }
        break;
      case 'shortcuts':import('./design-help.js').then(m=>{if(dlg.open)m.showShortcuts(t);}).catch(report);break;
      case 'thirds':{
        const on=paper.classList.toggle('ds-thirds');
        $('[data-do=thirds]').setAttribute('aria-pressed',String(on));
        break;
      }
      case 'dash':if(l&&(l.kind==='shape'||l.kind==='photo'))patch({dash:!l.dash});break;
      case 'hollow':
        // A shape with no fill and no border would vanish: give it a border.
        if(l?.kind==='shape')patch(l.hollow?{hollow:false}:{hollow:true,stroke:l.stroke||Math.max(2,Math.round(Math.min(l.w,l.h)/30)),strokeColor:l.strokeColor||l.fill});
        break;
      case 'textalign':patch({align:value});break;
      case 'ax':if(l)patch({x:(d.width-l.w)/2});break;
      case 'ay':if(l)patch({y:(d.height-l.h)/2});break;
      case 'swatch':if(l)patch({fill:value});else commit({...d,background:value});break;
      case 'palette':commit(recolor(d,PALETTES[id]));break;
    }
  }
  dlg.addEventListener('click',e=>{
    if(!e.target.closest('.ds-menu'))exportMenu(false);
    const b=e.target.closest('button[data-do]');
    if(!b)return;
    const key=b.dataset.do;
    const focus=e.detail===0;
    try{act(key,e.shiftKey||e.ctrlKey||e.metaKey);}catch(err){report(err);}
    // Keep keyboard navigation stable when a property re-renders its group.
    if(focus&&!b.isConnected&&dlg.open){
      const replacement=button(key);
      if(replacement)replacement.focus({preventScroll:true});
      else paper.focus({preventScroll:true});
    }
  });
  dlg.addEventListener('input',e=>{
    if(busy)return;
    const el=e.target,d=doc(),l=selected();
    if(el===title){update({...d,title:title.value},el);draw();return;}
    const field=el.dataset.field;
    if(!field||field==='width'||field==='height')return;
    if(el.type==='number'&&(el.value===''||el.validity.rangeUnderflow||el.validity.rangeOverflow))return;
    if(field==='font'&&el.value==='local:load'){
      loadFonts().catch(()=>notice(t('No s’han pogut llegir les tipografies de l’ordinador. Potser cal donar-hi permís.','Could not read this computer’s fonts. Permission may be needed.')))
        .finally(()=>{if(dlg.open)inspector();});
      return;
    }
    const num=el.type==='number'||el.type==='range';
    let value=num?el.valueAsNumber:el.value;
    if(num&&!Number.isFinite(value))return;
    if(el.type==='range'){
      const percent=!['radius','stroke','shade'].includes(field);
      el.nextElementSibling.textContent=value+(percent?'%':field==='radius'?'':' px');
      if(percent)value/=100;
    }
    if(field==='background')update({...d,background:value},el);
    else if(l&&!l.locked){
      let changes={[field]:value};
      if((field==='outline'||field==='shadow')&&!l.accent)changes.accent=l.fill==='#ffffff'?'#153b59':'#ffffff';
      if(field==='font')changes=value.startsWith('face:')?{face:value.slice(5)}:{font:value,face:''};
      if(field==='curve'&&value&&l.text.trim()){
        // Make room for the arc around the same centre, within the page.
        const need=arcFrame(canvas.getContext('2d'),{...l,curve:value});
        const w=Math.max(l.w,Math.min(need.w,d.width)),h=Math.max(l.h,Math.min(need.h,d.height));
        Object.assign(changes,{w,h,x:l.x-(w-l.w)/2,y:l.y-(h-l.h)/2});
      }
      if(field.startsWith('ink-')){
        const colors=l.colors.slice();
        colors[Number(field.split('-')[1])]=value;
        changes={colors};
      }
      if(field==='text'){
        const slots=textSlots(d);
        const texts=slots.map(s=>s.id===l.id?value:s.text);
        const next=l.hidden?patchLayer(d,l.id,changes):textChanges(d,slots,texts);
        update(next,el);title.value=next.title;layers();
      }else update(patchLayer(d,l.id,changes),el);
    }
    if(el.type==='color'&&['fill','background'].includes(field)&&$('[data-hex]'))$('[data-hex]').textContent=value.toUpperCase();
    draw();
  });
  dlg.addEventListener('focusout',e=>{
    hist.end();
    const el=e.target;
    if(el.type==='number'&&el.dataset.field&&!['width','height'].includes(el.dataset.field)){
      const v=selected()?.[el.dataset.field];
      if(Number.isFinite(v))el.value=+v.toFixed(2);
    }
  });
  dlg.addEventListener('change',e=>{
    hist.end();
    const el=e.target;
    if(el===format){
      const dims=FORMATS.find(([id])=>id===el.value);
      if(dims)dimensions(dims[1],dims[2]);
      else{select(null);panel('edit');$('[data-field=width]').focus();}
    }
    if(el.type==='file'){
      const input=el.files[0];el.value='';
      if(input)run(()=>el.hasAttribute('data-load')?openFile(input):image(input,replaceId));
    }
  });
  dlg.addEventListener('submit',e=>{
    e.preventDefault();
    try{dimensions($('[data-field=width]').valueAsNumber,$('[data-field=height]').valueAsNumber);}
    catch(err){report(err);}
  });
  const clip=layerClipboard(dlg,t,{
    blocked:()=>busy||!!drag,doc,assets:()=>assets,ids:()=>ids.size?ids:new Set([active]),
    notice,receive,run,text:insertText,remove:()=>act('delete'),
    apply:(next,selected,pictures)=>{
      assets=pictures;commit(next,selected);panel('canvas');paper.focus({preventScroll:true});
    },
  });
  dlg.addEventListener('dragover',e=>{e.preventDefault();e.stopPropagation();});
  dlg.addEventListener('drop',e=>{
    e.preventDefault();e.stopPropagation();
    const input=e.dataTransfer?.files?.[0];
    if(input)receive(input);
  });

  function point(e){
    const rect=paper.getBoundingClientRect();
    return {x:(e.clientX-rect.left)/scale,y:(e.clientY-rect.top)/scale};
  }
  function guide(el,side,at){
    el.hidden=at===null;
    if(!el.hidden)el.style[side]=at*scale+'px';
  }
  function endDrag(cancel=false){
    if(!drag)return;
    const {changed,region,start,cursor,copied}=drag;
    drag=null;hist.end();guideX.hidden=guideY.hidden=marquee.hidden=true;
    if(region&&changed&&!cancel)selectMany(inMarquee(doc(),start,cursor));
    else if(changed){inspector(true);if(copied)layers();draw();}
  }
  paper.addEventListener('pointerdown',e=>{
    if(busy||drag||!e.isPrimary||e.button!==0)return;
    const start=point(e),handle=e.target.dataset.handle;
    let l=handle?selected():hitLayer(doc(),start);
    paper.focus({preventScroll:true});
    if(!handle&&l&&(e.shiftKey||e.ctrlKey||e.metaKey||multi)){toggle(l.id);return;}
    if(l?.id!==active&&!ids.has(l?.id)){
      // One click takes the whole group; a double click reaches one member.
      const members=handle?[]:groupOf(doc(),l).filter(i=>!i.locked&&!i.hidden);
      if(members.length>1)selectMany(members.map(i=>i.id));
      else select(l?.id??null);
    }
    if(l?.locked)return;
    if(ids.size)l=boxOf(pickedLayers(doc(),ids));
    drag={start,l,handle,changed:false,pointer:e.pointerId,base:doc(),region:!l,copy:e.altKey&&!handle&&!!l};
    paper.setPointerCapture(e.pointerId);
  });
  paper.addEventListener('pointermove',e=>{
    if(!drag||drag.pointer!==e.pointerId){
      if(!drag)canvas.style.cursor=hitLayer(doc(),point(e))?'move':'crosshair';
      return;
    }
    const {start,l,handle,base}=drag;
    const p=point(e),dx=p.x-start.x,dy=p.y-start.y;
    if(!drag.changed&&Math.hypot(dx,dy)*scale<2)return;
    drag.changed=true;
    if(drag.copy){
      // Alt and drag pulls a copy away and leaves the original where it was.
      drag.copy=false;drag.copied=true;
      try{
        const made=cloneInPlace(base,ids.size?pickedLayers(base,ids):[l]);
        drag.base=made.doc;
        if(ids.size){setIDs(made.copies.map(i=>i.id));drag.l=boxOf(made.copies);}
        else{active=made.copies[0].id;drag.l=made.copies[0];}
        drag.marks=null;
        return;
      }catch(err){report(err);}
    }
    if(drag.region){
      drag.cursor=p;
      marquee.hidden=false;
      outlineBox(marquee,{x:Math.min(start.x,p.x),y:Math.min(start.y,p.y),w:Math.abs(dx),h:Math.abs(dy)});
      return;
    }
    let next;
    if(handle==='rot'){
      next=patchLayer(base,l.id,{angle:angleTo(l,p,e.shiftKey)});
    }else if(handle){
      const lock=l.kind==='text'||l.kind==='photo'||l.kind==='art';
      const hx=handle[1]==='e'?1:-1,hy=handle[0]==='s'?1:-1;
      next=ids.size?scaleSelection(base,ids,dx,dy,hx,hy):
        patchLayer(base,l.id,resizeLayer(l,dx,dy,hx,hy,lock!==e.shiftKey));
    }else{
      const threshold=e.ctrlKey||e.metaKey||l.angle?-1:6/scale;
      if(!drag.marks){
        const moving=ids.size?ids:new Set([l.id]);
        drag.marks=[marks(base,moving,true),marks(base,moving,false)];
      }
      const [x,xGuide]=snapped(l.x+dx,l.w,base.width,threshold,drag.marks[0]);
      const [y,yGuide]=snapped(l.y+dy,l.h,base.height,threshold,drag.marks[1]);
      guide(guideX,'left',xGuide);guide(guideY,'top',yGuide);
      next=ids.size?translate(base,ids,x-l.x,y-l.y):patchLayer(base,l.id,{x,y});
    }
    update(next,drag);
    draw();
  });
  for(const name of ['pointerup','pointercancel','lostpointercapture'])paper.addEventListener(name,e=>{
    if(drag?.pointer===e.pointerId)endDrag(name==='pointercancel');
  });
  paper.addEventListener('dblclick',e=>{
    const l=hitLayer(doc(),point(e));
    if(l&&!e.shiftKey&&!multi){
      select(l.id,true);
      if(l.kind==='photo')act('crop');
    }
  });
  $('.ds-mat').addEventListener('click',e=>{if(e.target===$('.ds-mat'))select(null);});
  dlg.addEventListener('keydown',e=>{
    e.stopPropagation();
    if(e.isComposing)return;
    if(e.key==='Escape'){
      if(!menu.hidden){e.preventDefault();exportMenu(false);button('export').focus();}
      else if(narrow()&&dlg.dataset.panel!=='canvas'){e.preventDefault();panel('canvas');}
      else if(ids.size||multi){e.preventDefault();select(null);}
      return;
    }
    const cmd=(e.ctrlKey||e.metaKey)&&!e.altKey;
    const key=e.key.toLowerCase();
    if(cmd&&key==='p'){e.preventDefault();act('pdf');return;}
    if(cmd&&key==='s'){e.preventDefault();try{act('save');}catch(err){report(err);}return;}
    if(e.target.matches('input,textarea,select,[contenteditable=true]')||busy||drag)return;
    if(cmd&&key==='a'){
      e.preventDefault();
      selectMany(doc().layers.filter(l=>!l.hidden&&!l.locked).map(l=>l.id));
      paper.focus({preventScroll:true});return;
    }
    if(!cmd&&(key==='pageup'||key==='pagedown')){
      e.preventDefault();act('goto-'+Math.max(0,pageIndex(doc())+(key==='pageup'?-1:1)));return;
    }
    if(!cmd&&!e.altKey&&key==='?'){e.preventDefault();act('shortcuts');return;}
    // Single letters add an element, as long as no field is being typed in.
    const add=!cmd&&!e.altKey&&!e.shiftKey&&({t:'text',r:'shape-rect',c:'shape-circle',l:'shape-line'})[key];
    if(add){e.preventDefault();try{act(add);}catch(err){report(err);}return;}
    const l=ids.size?boxOf(pickedLayers(doc(),ids)):selected();
    const shortcut=cmd&&e.altKey?({c:'copyStyle',v:'pasteStyle'})[key]:cmd?({z:e.shiftKey?'redo':'undo',y:'redo',d:'duplicate',o:'open','+':'in','=':'in','-':'out','0':'fit',
      g:e.shiftKey?'ungroup':'group',']':e.shiftKey?'front':'up','[':e.shiftKey?'back':'down','}':'front','{':'back',
      b:selected()?.kind==='text'?'bold':'',i:selected()?.kind==='text'?'italic':''})[key]:
      ({delete:'delete',backspace:'delete'})[key];
    if(shortcut){e.preventDefault();try{act(shortcut);}catch(err){report(err);}return;}
    if(e.target===paper&&key==='enter'){
      e.preventDefault();if(ids.size)panel('edit');else select(active,true);return;
    }
    if(!l||l.locked)return;
    const direction={ArrowUp:[0,-1],ArrowDown:[0,1],ArrowLeft:[-1,0],ArrowRight:[1,0]}[e.key];
    if(!direction)return;
    e.preventDefault();
    const n=e.shiftKey?10:1;
    const d=doc();
    const x=snapped(l.x+direction[0]*n,l.w,d.width,-1)[0],y=snapped(l.y+direction[1]*n,l.h,d.height,-1)[0];
    if(ids.size)commit(translate(d,ids,x-l.x,y-l.y),ids,e.key);
    else commit(patchLayer(d,l.id,{x,y}),l.id,e.key);
  });
  dlg.addEventListener('keyup',()=>hist.end());
  const observer=new ResizeObserver(()=>fit());
  dlg.addEventListener('cancel',e=>{
    if(busy)e.preventDefault();
    else if(autosave.dirty()&&!autosave.error){e.preventDefault();act('close');}
  });
  // Flux can open the shared model settings, which live outside dialogs.
  // Suspend this dialog while those settings are active and keep the draft.
  dlg.addEventListener('gregal-studio-suspend',()=>{suspended=true;dlg.close();});
  dlg.addEventListener('gregal-studio-resume',()=>{suspended=false;dlg.showModal();fit();});
  dlg.addEventListener('close',()=>{
    if(suspended||dlg.open)return;
    observer.disconnect();film.dispose();hist.end();autosave.disable();
    if(currentQueue===autosave)currentQueue=null;
    clearTimeout(toastTimer);cancelAnimationFrame(scheduled);
    dlg.remove();
  });
  function gallery(){
    dlg.querySelectorAll('.ds-classics canvas').forEach((el,i)=>paint(el,items[i],null,232));
    const fill=getComputedStyle(dlg).getPropertyValue('--ink').trim()||'#222222';
    dlg.querySelectorAll('.ds-shapes canvas').forEach((el,i)=>{
      const shape=SHAPES[i];
      paint(el,newDesign('',48,48,'#ffffff',[layer('shape',{shape,x:2,y:shape==='line'?21:2,w:44,h:shape==='line'?6:44,fill})]),null,48,true);
    });
  }
  dlg.showModal();panel('canvas');idle();refresh();gallery();observer.observe(viewport);
  paper.focus({preventScroll:true});
  document.fonts?.ready.then(()=>{if(dlg.open){draw();gallery();inspiration.render();}});
  if(draft)commit(draft,null,null,true);
  else if(items[templateIndex])design(templateIndex);
  if(source||doc().layers.some(l=>l.kind==='photo'))run(async()=>{
    assets=await preparePhotos(doc());
    draw();
    if(source)await image(source);
  });

}

window.gregalDesign=showDesign;
window.gregalDesignPreview=(canvas,index=0)=>{
  const d=templates(document.documentElement.lang==='ca')[index];
  if(d)paint(canvas,d,null,Math.max(200,canvas.width));
};
window.dispatchEvent(new Event('gregal-design-ready'));
