import { readDesign } from './design-model.js';
import { pagesOf, asBook } from './design-pages.js';
import { preparePhotos, paint } from './design-render.js';
import { projectUpload, designAPI } from './design-projects.js';

const url='/api/design/templates';
const at=id=>url+'?id='+encodeURIComponent(id);
const pixels=d=>d.width+' × '+d.height;

function libraryModal(t,name,kind,html){
  const dialog=document.createElement('dialog');
  dialog.className='design-copy '+kind;
  dialog.setAttribute('aria-label',name);
  dialog.innerHTML=`<div class="dc-top"><strong>${name}</strong><button data-close aria-label="${t('Tanca','Close')}">×</button></div>${html}`;
  const $=s=>dialog.querySelector(s);
  $('[data-close]').onclick=()=>dialog.close();
  dialog.onkeydown=e=>e.stopPropagation();
  const controller=new AbortController();
  dialog.onclose=()=>{controller.abort();dialog.remove();};
  document.body.append(dialog);
  dialog.showModal();
  function say(message,error=false){
    $('[role=status]').textContent=message;
    $('[role=status]').toggleAttribute('data-error',error);
  }
  return {dialog,$,say,signal:controller.signal};
}

// Saving never binds the source document to the template. Even a template
// saved while editing a linked project cannot change its autosave target.
export function saveTemplate(d,assets,t,name,done){
  const title=t('Desa la plantilla','Save as template');
  const {dialog,$,say,signal}=libraryModal(t,title,'design-save-template',`
    <div class="dc-fields">
      <div class="dl-snapshot"><canvas></canvas></div>
      <label>${t('Nom de la plantilla','Template name')}<input type="text" maxlength="100"></label>
      <p>${t('Es desaran les pàgines, les capes i les fotos al teu perfil de Gregal. Quan l’obris treballaràs sobre una còpia.',
        'Pages, layers and pictures will be saved to your Gregal profile. Opening it makes a separate copy.')}</p>
    </div>
    <div class="dc-foot"><span role="status" aria-live="polite"></span><button data-apply disabled>${t('Desa plantilla','Save template')}</button></div>`);
  const input=$('input'),confirm=$('[data-apply]'),canvas=$('canvas');
  const cover=asBook(pagesOf(d));
  input.value=(name||d.title||'').trim().slice(0,100);
  input.focus();input.select();
  let ready=false,pending=false;
  const sync=()=>{confirm.disabled=pending||!ready||!input.value.trim();};
  input.oninput=sync;
  input.onkeydown=e=>{if(e.key==='Enter'&&!e.isComposing)confirm.click();};
  preparePhotos(cover,assets).then(pictures=>{
    if(signal.aborted)return;
    const width=Math.max(1,Math.floor(Math.min(288,320*d.width/d.height)));
    paint(canvas,cover,pictures,width);
    ready=true;sync();say(pixels(d));
  }).catch(()=>say(t('No s’ha pogut preparar la portada.','Could not prepare the cover.'),true));
  confirm.onclick=async()=>{
    pending=true;sync();say(t('Desant…','Saving…'));
    try{
      const body=projectUpload({...cover,title:input.value.trim()},canvas);
      const response=await designAPI(url,{method:'POST',headers:{'Content-Type':'application/json'},body,signal});
      const result=await response.json();
      if(!dialog.open)return;
      dialog.close();done(result);
    }catch(error){
      if(signal.aborted)return;
      if(error.message==='507')say(t('La biblioteca és plena. Descarrega una còpia o allibera espai.','Library full. Download a copy or free up space.'),true);
      else say(t('No s’ha pogut desar la plantilla.','Could not save this template.'),true);
    }finally{pending=false;sync();}
  };
}

function galleryCard(t,item,open,remove,edit){
  const card=document.createElement('div');
  card.className='dp-card';
  card.innerHTML=`<button data-open><span></span><strong></strong><small></small></button>
    <button data-delete>${window.gregalIcon?.('trash')||'×'}</button>
    <div data-confirm hidden><strong>${t('Esborres la plantilla?','Delete template?')}</strong>
      <button data-remove>${t('Esborra','Delete')}</button>
      <button data-cancel>${t('Cancel·la','Cancel')}</button></div>`;
  const $=s=>card.querySelector(s);
  if(item.preview){
    const pic=new Image();pic.alt='';pic.loading='lazy';
    pic.src='data:image/jpeg;base64,'+item.preview;
    $('[data-open] span').append(pic);
  }
  const label=item.title||t('Sense títol','Untitled');
  $('strong').textContent=label;
  const pages=item.pages>1?' · '+item.pages+t(' pàgines',' pages'):'';
  $('small').textContent=pixels(item)+pages;
  $('[data-open]').title=t('Fes servir ','Use ')+label;
  $('[data-delete]').setAttribute('aria-label',t('Esborra ','Delete ')+label);
  $('[data-open]').onclick=()=>open(item);
  function confirm(active){
    $('[data-confirm]').hidden=!active;$('[data-delete]').hidden=active;
    $('[data-open]').inert=active;
    $(active?'[data-cancel]':'[data-delete]').focus();
  }
  $('[data-delete]').onclick=()=>{edit();confirm(true);};
  $('[data-cancel]').onclick=()=>confirm(false);
  $('[data-remove]').onclick=()=>remove(item);
  return card;
}

export function openTemplates(d,assets,t,load,create){
  const title=t('Les meves plantilles','My templates');
  const {dialog,$,say,signal}=libraryModal(t,title,'design-projects design-library',`
    <div class="dp-main">
      <div class="dl-toolbar">
        <input type="search" maxlength="100" aria-label="${t('Cerca plantilles','Search templates')}" placeholder="${t('Cerca per nom','Search by name')}">
        <button data-save>${t('Desa el disseny actual','Save current design')}</button>
        <button data-apply>${t('Crea amb IA','Create with AI')}</button>
      </div>
      <p>${t('Tria una plantilla per fer-ne una còpia editable. Podràs canviar els textos, les imatges i els colors.',
        'Pick a template to open an editable copy. Customize its text, images and colors.')}</p>
      <div class="dp-grid"></div><p data-empty hidden></p>
    </div>
    <div class="dc-foot"><span role="status" aria-live="polite"></span><span data-space></span>
      <button data-more hidden>${t('Mostra’n més','Show more')}</button></div>`);
  const search=$('input'),grid=$('.dp-grid'),more=$('[data-more]'),save=$('[data-save]');
  let term='',offset=0,timer,generation=0,request;
  function busy(value){
    search.disabled=save.disabled=more.disabled=grid.inert=value;
    dialog.setAttribute('aria-busy',String(value));
  }
  function stopSearching(){
    generation++;
    request?.abort();clearTimeout(timer);
  }
  function error(){
    say(t('No s’ha pogut accedir a les plantilles. Torna-ho a provar.','Could not access templates. Try again.'),true);
  }
  const cancel=()=>grid.querySelector('[data-confirm]:not([hidden]) [data-cancel]')?.click();
  async function open(item){
    stopSearching();busy(true);say(t('Preparant la còpia…','Preparing a copy…'));
    try{
      const res=await designAPI(at(item.id),{signal});
      const copy=readDesign(await res.text());
      const pictures=await preparePhotos(copy,assets);
      if(!dialog.open)return;
      load(copy,pictures);dialog.close();
    }catch{if(!signal.aborted)error();}
    finally{busy(false);}
  }
  async function remove(item){
    stopSearching();busy(true);
    try{
      await designAPI(at(item.id),{method:'DELETE',signal,headers:{'If-Match':'"'+item.revision+'"'}});
      await list();
    }catch{if(!signal.aborted)error();}
    finally{busy(false);}
  }
  async function list(append=false){
    stopSearching();
    const id=generation;
    request=new AbortController();
    term=search.value.trim();
    if(!append){offset=0;grid.replaceChildren();$('.dp-main').scrollTop=0;}
    more.hidden=$('[data-empty]').hidden=true;
    say(t('Carregant…','Loading…'));
    try{
      const query=new URLSearchParams({q:term,offset:String(offset)});
      const res=await designAPI(url+'?'+query,{signal:request.signal});
      const page=await res.json();
      if(id!==generation||!dialog.open)return;
      for(const item of page.templates)grid.append(galleryCard(t,item,open,remove,cancel));
      offset+=page.templates.length;
      more.hidden=offset>=page.matches;
      $('[data-empty]').hidden=offset>0;
      $('[data-empty]').textContent=term?t('Cap plantilla amb aquest nom.','No templates with that name.'):
        t('Desa una proposta de la IA o el disseny que estàs editant per reutilitzar-lo aquí.',
          'Save an AI proposal or your current design to reuse it here.');
      $('[data-space]').textContent=Math.ceil(page.used/1048576)+' / '+Math.round(page.limit/1048576)+' MB';
      say(page.matches===1?t('1 plantilla','1 template'):page.matches+t(' plantilles',' templates'));
    }catch{if(id===generation)error();}
  }
  search.oninput=()=>{
    stopSearching();more.hidden=true;
    timer=setTimeout(()=>list(),170);
  };
  save.onclick=()=>saveTemplate(d,assets,t,'',()=>{search.value='';list();});
  $('[data-apply]').onclick=()=>{dialog.close();create();};
  more.onclick=()=>list(true);
  dialog.oncancel=e=>{if($('[data-confirm]:not([hidden])')){e.preventDefault();cancel();}};
  signal.addEventListener('abort',stopSearching,{once:true});
  list();
}
