import { inspectReference } from './design-inspiration.js';
import { embedImage, preparePhotos } from './design-render.js';

function source(a,hit){
  a.hidden=!hit;
  if(!hit){a.removeAttribute('href');return;}
  a.href=hit.Page;a.target='_blank';a.rel='noopener noreferrer';
  a.textContent=hit.Title+' ↗';a.title=hit.Title;
}

function browse(t,select){
  const modal=document.createElement('dialog');
  modal.className='design-ideas di-search';
  const label=t('Cerca cartells','Find posters');
  modal.setAttribute('aria-label',label);
  modal.innerHTML=`<div class="di-head"><strong>${label}</strong>
    <button data-close aria-label="${t('Tanca','Close')}">×</button></div>
    <div class="di-find">
      <form><input type="search" maxlength="100" required aria-label="${label}" placeholder="${t('Tema o estil','Subject or style')}">
      <button class="di-primary">${t('Cerca','Search')}</button></form>
      <div class="di-tags"></div>
      <p>${t('La cerca s’envia a Wikimedia Commons. Tria una imatge per inspirar-te en la paleta i la composició.','The search goes to Wikimedia Commons. Pick an image to inspire colors and composition.')}</p>
    </div>
    <div class="di-results"></div>
    <div class="di-foot"><button data-prev disabled>← ${t('Anterior','Previous')}</button>
      <span role="status"></span><button data-next disabled>${t('Següent','Next')} →</button></div>`;
  document.body.append(modal);
  const $=sel=>modal.querySelector(sel);
  const query=$('input'),grid=$('.di-results'),feedback=$('[role=status]');
  const urls=new Set();
  let active,last='',page=0;
  function clear(){
    active?.abort();
    for(const url of urls)URL.revokeObjectURL(url);
    urls.clear();grid.replaceChildren();
  }
  async function get(parameters,signal){
    const res=await window.gregal.api('/api/design/references?'+new URLSearchParams(parameters),{signal});
    if(!res.ok)throw Error('references');
    return res;
  }
  async function thumbnail(hit,signal){
    const article=document.createElement('article');
    const link=document.createElement('a'),choice=document.createElement('button');
    choice.disabled=true;choice.textContent='…';
    choice.setAttribute('aria-label',t('Inspira’m amb ','Use as inspiration ')+hit.Title);
    source(link,hit);article.append(choice,link);grid.append(article);
    try{
      const blob=await (await get({img:hit.Img},signal)).blob();
      if(signal.aborted)return;
      const img=new Image();
      img.src=URL.createObjectURL(blob);img.alt='';urls.add(img.src);
      await img.decode();
      if(signal.aborted)return;
      choice.replaceChildren(img);choice.disabled=false;
      choice.onclick=()=>{modal.close();select(blob,hit);};
    }catch{article.remove();}
  }
  async function search(q,index){
    if(!q)return;
    clear();active=new AbortController();
    const {signal}=active;
    last=q;page=index;query.value=q;
    $('[data-prev]').disabled=$('[data-next]').disabled=true;
    feedback.textContent=t('Buscant cartells…','Finding posters…');
    try{
      const hits=await (await get({q,page},signal)).json();
      if(signal.aborted)return;
      const safe=hits.filter(h=>typeof h.Title==='string'&&typeof h.Img==='string'&&
        /^https:\/\/commons\.wikimedia\.org\//.test(h.Page)).slice(0,8);
      $('[data-next]').disabled=!hits.length||page>=100;
      grid.scrollTop=0;
      await Promise.all(safe.map(h=>thumbnail(h,signal)));
      if(signal.aborted)return;
      feedback.textContent=grid.children.length?t('Pàgina ','Page ')+(page+1):t('Sense resultats. Prova un altre estil.','No results. Try a different style.');
    }catch{
      if(!signal.aborted)feedback.textContent=t('No s’ha pogut fer la cerca. Torna-ho a provar.','Search failed. Please try again.');
    }finally{if(!signal.aborted)$('[data-prev]').disabled=page===0;}
  }
  for(const [name,q] of [[t('Viatges','Travel'),'vintage travel poster'],['Art déco','art deco posters'],
    [t('Concerts','Concerts'),'concert poster'],[t('Modernisme','Art nouveau'),'art nouveau poster']]){
    const b=document.createElement('button');
    b.textContent=name;b.onclick=()=>search(q,0);
    $('.di-tags').append(b);
  }
  $('form').onsubmit=e=>{e.preventDefault();search(query.value.trim(),0);};
  $('[data-prev]').onclick=()=>search(last,page-1);
  $('[data-next]').onclick=()=>search(last,page+1);
  $('[data-close]').onclick=()=>modal.close();
  modal.onclose=()=>{clear();modal.remove();};
  modal.showModal();query.focus();
}

export function referencePicker(modal,t,update,accepting){
  const $=sel=>modal.querySelector(sel);
  const file=$('[data-di-file]'),card=$('.di-source'),image=card.querySelector('img');
  const prompt=$('.di-drop p'),hint=prompt.textContent;
  let revision=0,currentURL='';
  const use=$('[data-use-photo]'),checkbox=use.querySelector('input');
  let chosen=null;
  function clear(){
    if(currentURL)URL.revokeObjectURL(currentURL);
    currentURL='';image.removeAttribute('src');card.hidden=true;
    chosen=null;use.hidden=true;checkbox.checked=false;checkbox.disabled=false;
    prompt.textContent=hint;
  }
  async function select(blob,hit){
    if(!accepting()||!blob)return;
    const seq=++revision;
    prompt.textContent=t('Analitzant els colors…','Sampling colors…');
    try{
      const ref=await inspectReference(blob);
      if(!modal.open||seq!==revision||!accepting())return;
      clear();
      currentURL=URL.createObjectURL(blob);image.src=currentURL;
      source(card.querySelector('a'),hit);
      card.hidden=false;
      const names={left:t('Esquerra','Left'),right:t('Dreta','Right'),top:t('Dalt','Top'),
        bottom:t('Baix','Bottom'),center:t('Centre','Center'),cover:t('A sang','Full bleed')};
      const density={quiet:t('Airejada','Airy'),balanced:t('Equilibrada','Balanced'),dense:t('Densa','Dense')};
      card.querySelector('small').textContent=names[ref.placement]+' · '+density[ref.density];
      card.querySelector('.di-inks').replaceChildren(...ref.colors.map(c=>{
        const dot=document.createElement('i');dot.style.backgroundColor=c;dot.title=c;return dot;
      }));
      if(!hit&&['image/png','image/webp','image/jpeg'].includes(blob.type)){
        chosen={ref,blob};use.hidden=false;
      }
      update(ref);
    }catch{
      if(seq===revision)prompt.textContent=t('Tria una imatge PNG, JPEG, GIF o WebP de fins a 16 Mpx i 24 MB.','Choose a PNG, JPEG, GIF or WebP up to 16 MP and 24 MB.');
    }
  }
  checkbox.onchange=async()=>{
    if(!accepting()||!chosen)return;
    const seq=++revision,{ref,blob}=chosen;
    if(!checkbox.checked){prompt.textContent=hint;update(ref);return;}
    checkbox.disabled=true;
    prompt.textContent=t('Preparant la foto…','Preparing the photo…');
    try{
      const artwork=await embedImage(blob);
      const assets=await preparePhotos({layers:[{kind:'photo',source:artwork.source}]});
      if(!modal.open||seq!==revision)return;
      if(!accepting()){checkbox.checked=false;prompt.textContent=hint;return;}
      update(ref,{artwork,assets});
      prompt.textContent=t('La foto serà una capa editable. No es generarà cap imatge.','Your photo will be editable. Image generation is off.');
    }catch{
      if(seq!==revision)return;
      checkbox.checked=false;
      prompt.textContent=t('No he pogut afegir la foto. Es manté com a referència.','Could not add this photo. Kept it as a reference.');
    }finally{if(seq===revision)checkbox.disabled=false;}
  };
  $('[data-reference]').onclick=()=>file.click();
  file.onchange=()=>{select(file.files[0]);file.value='';};
  $('[data-find]').onclick=()=>browse(t,select);
  $('[data-remove]').onclick=()=>{revision++;clear();update(null);};
  modal.addEventListener('paste',e=>{
    const f=e.clipboardData?.files?.[0];
    if(f){e.preventDefault();e.stopPropagation();select(f);}
  });
  modal.addEventListener('dragover',e=>{
    if(!e.dataTransfer.types.includes('Files'))return;
    e.preventDefault();e.stopPropagation();
    modal.classList.toggle('di-drag',accepting());
  });
  modal.addEventListener('dragleave',e=>{
    if(!modal.contains(e.relatedTarget))modal.classList.remove('di-drag');
  });
  modal.addEventListener('drop',e=>{
    e.preventDefault();e.stopPropagation();modal.classList.remove('di-drag');
    select(e.dataTransfer?.files?.[0]);
  });
  modal.addEventListener('close',()=>{revision++;clear();});
}
