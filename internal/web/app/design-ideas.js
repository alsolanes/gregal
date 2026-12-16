import { FORMATS, assetBudget, colorCode } from './design-model.js';
import { asBook } from './design-pages.js';
import { paint, embedImage, preparePhotos } from './design-render.js';
import { missingDetails, textSlots } from './design-text.js';
import { createSeries, randomSeed } from './design-compose.js';
import { briefFormat, keepPlace } from './design-brief.js';
import { ideasView, styleHints } from './design-ideas-view.js';
import { referencePicker } from './design-references.js';
import { copyOf, reviewCopy } from './design-proof.js';
import { headlineStyle, layoutInput, preserveLayout, typeRequest } from './design-layout.js';
import { refineDialog } from './design-refine.js';
import { saveTemplate } from './design-library.js';

const endpoint='/api/design/';
const visualKeys=['title','eyebrow','subtitle','detail'];
const provider=m=>m.provider+' / '+m.model;

function isPlan(p,count){
  const following=p?.following||[];
  if(p?.items&&(!Array.isArray(p.items)||p.items.length>12||count>1||p.items.some(x=>typeof x!=='string'||x.length>320)))return false;
  if(!Array.isArray(following)||following.length!==count-1)return false;
  if(following.some(f=>!f?.title?.trim()||!visualKeys.every(k=>typeof f[k]==='string'&&f[k].length<=720)))return false;
  return typeof p?.title==='string'&&p.title.trim()&&Array.isArray(p.colors)&&p.colors.length>=3&&p.colors.every(colorCode)
    &&[...visualKeys,'illustration'].every(k=>typeof p[k]==='string'&&p[k].length<=1440);
}

async function modelCall(kind,body,signal){
  const r=await window.gregal.api(endpoint+kind,{
    method:'POST',signal,headers:{'Content-Type':'application/json'},body:JSON.stringify(body),
  });
  if(!r.ok)throw Error(String(r.status));
  return r;
}

function shapeFor({placement,blueprint},width,height){
  const pic=blueprint?.picture;
  const scale=pic?.[2]>0&&pic[3]>0?pic[2]/pic[3]:placement==='cover'?1:['left','right'].includes(placement)?.5:1.75;
  const ratio=width/height*scale;
  return ratio<.8?'portrait':ratio>1.3?'landscape':'square';
}

export function openIdeas(doc,t,apply,showResults=false){
  const dialog=ideasView(t);
  document.body.append(dialog);
  const $=sel=>dialog.querySelector(sel);
  const all=sel=>[...dialog.querySelectorAll(sel)];
  const brief=$('#di-brief'),style=$('#di-style'),format=$('#di-format');
  const pages=$('#di-pages'),nav=$('.di-paging'),append=$('[data-append]');
  const paging=()=>$('.di-actions [data-with] span').textContent=+pages.value>1?
    t('Portada amb IA','AI cover image'):t('Imatge amb IA','AI image');
  const prompt=$('.di-art textarea'),illustrate=$('#di-art-mode');
  const progress=$('.di-progress');
  const status=$('[role=status]'),generate=$('[data-generate]'),save=$('[data-apply]');
  const choices=all('[data-index]'),canvas=$('.di-hero canvas');
  // A single proof is redrawn many times. Keep the raster path stable even
  // if the browser switches its GPU heuristics after canvas readbacks.
  canvas.getContext('2d',{willReadFrequently:true});
  const language=t('ca','en');
  const alive=new AbortController();
  const history=[];
  let reference=null,photo=null,at=-1,pending=null,chat,artist;
  const entry=()=>history[at];
  const active=()=>entry().cards[entry().index];

  function tab(name){
    dialog.dataset.tab=name;
    for(const b of all('[data-tab] button[data-tab]'))b.setAttribute('aria-pressed',String(name===b.dataset.tab));
    if(name==='results'&&document.activeElement?.matches('textarea,input'))document.activeElement.blur();
  }
  function message(value,error=false){
    status.textContent=value;status.toggleAttribute('data-error',error);
  }
  function stage(i,text){
    progress.hidden=false;
    const draw=i===2||(!progress.children[2].hidden&&i===3);
    progress.children[2].hidden=!draw&&(i!==0||photo||!artist||illustrate.value==='never');
    for(const [j,label] of [...progress.children].entries()){
      label.className=j===i?'current':j<i?'done':'';
    }
    message(text);
  }
  function refresh(){
    const busy=!!pending;
    dialog.setAttribute('aria-busy',String(busy));
    if(!busy)progress.hidden=true;
    $('[data-tune]').hidden=!chat?.layout||!entry()?.options.plan?.colors;
    $('[data-tune]').disabled=$('[data-pin]').disabled=busy;
    $('fieldset').disabled=busy;
    generate.disabled=busy||!chat;
    $('[data-surprise-ai]').disabled=busy||!chat;
    $('[data-stop]').hidden=!busy;
    save.hidden=$('[data-append]').hidden=busy;
    $('[data-draw]').disabled=busy||!artist||!prompt.value.trim();
    $('[data-with]').hidden=!!photo||!artist||!chat;
    illustrate.disabled=busy;
    $('[data-back]').disabled=busy||at<=0;
    $('[data-forward]').disabled=busy||at>=history.length-1;
    for(const b of all('[data-random],[data-repeat],[data-more],[data-proof],[data-index]'))b.disabled=busy;
  }
  function targetLabels(){
    $('[data-model]').textContent=chat?t('Descripció, estil i pistes visuals a ','Brief, style and visual cues to ')+provider(chat)+
      (!photo&&illustrate.value!=='never'&&artist?t(' · Imatge a ',' · Image to ')+provider(artist):''):
      t('Pots crear variants locals amb «Sorprèn-me». Configura un model de xat per crear amb IA.','Use Surprise me for local variations. Configure a chat model to create with AI.');
    $('[data-artist]').textContent=artist?t('Envia aquesta descripció a ','Send this description to ')+provider(artist):
      t('Cal configurar un model d’imatges al servidor.','Configure an image model on your server.');
  }
  async function connect(){
    try{
      const response=await window.gregal.api(endpoint+'ideas',{signal:alive.signal});
      if(!response.ok)throw Error('models');
      const models=await response.json();
      chat=models.chat?.target?models.chat:null;
      artist=models.image?.target?models.image:null;
    }catch{chat=null;artist=null;}
    if(dialog.open){targetLabels();refresh();}
  }

  function review(){
    const {plan,brief:input}=entry().options;
    const copy=copyOf(active().direction);
    const missing=plan?missingDetails(briefFormat(input).check,copy.flatMap(p=>Object.values(p))):[];
    if(missing.length)message(t('Comprova si hi falta ','Check for missing ')+missing.join(' · '),true);
    else if(plan)message(t('Revisa els textos i les dades abans de publicar.','Check the text and details before publishing.'));
    else message(t('Variants locals. Pots editar cada capa i desfer el canvi.','Local variants. Edit each layer or undo the change.'));
  }
  function choose(i){
    const state=entry();state.index=i;
    const sequence=active().pages;
    const multi=sequence.length>1;
    const d=sequence[state.page];
    nav.hidden=!multi;
    $('[data-prev-page]').disabled=state.page===0;
    $('[data-next-page]').disabled=state.page===sequence.length-1;
    $('.di-paging span').textContent=(state.page+1)+' / '+sequence.length;
    append.textContent='+ '+(multi?t('Afegeix les pàgines','Append pages'):t('Afegeix com a pàgina','Add as page'));
    save.textContent=(multi?t('Edita el carrusel','Edit carousel'):t('Edita el disseny','Edit design'))+' →';
    const width=Math.max(1,Math.round(Math.min(1400,d.width/d.height*1540)));
    paint(canvas,d,state.assets,width);
    canvas.setAttribute('aria-label',d.title);
    choices.forEach((b,j)=>{
      b.setAttribute('aria-pressed',String(i===j));
      if(state.rendered!==state.page){
        const preview=Math.max(1,Math.round(Math.min(280,300*d.width/d.height)));
        paint(b.querySelector('canvas'),state.cards[j].pages[state.page],state.assets,preview);
      }
    });
    state.rendered=state.page;
    $('[data-title]').textContent=d.title;
    $('[data-meta]').textContent=d.width+' × '+d.height+' · '+d.layers.length+t(' capes',' layers');
    const master=active().directed&&active().direction.blueprint?.name;
    const label=state.options.blueprints&&!active().directed?t('Variació local','Local variation'):state.label;
    const origin=$('[data-origin]');
    origin.textContent=(master?master+' · ':'')+label+' · '+(i+1)+'/4';
    origin.title=origin.textContent;
    const tagged=state.pinned?.has(i);
    $('[data-pin]').setAttribute('aria-pressed',String(!!tagged));
    $('[data-pin] span').textContent=tagged?t('Desada','Saved'):t('Desa plantilla','Save template');
  }
  function display(index){
    at=index;
    const state=entry();
    if(state.options.plan?.title||state.options.pages)pages.value=String(state.cards[0].pages.length);
    state.rendered=null;paging();
    prompt.value=state.prompt;
    if(state.format==='brief')showSize([state.options.width,state.options.height]);
    format.value=state.format;
    choose(state.index);review();refresh();
    if(!pending)tab('results');
  }
  function push(options,label,assets=new Map(),index=0,direction='',page=0,replace=false){
    const cards=createSeries(options);
    assetBudget(asBook(cards[0].pages));
    history.splice(replace?at:at+1);
    history.push({page,options,label,assets,cards,index,prompt:direction,format:format.value});
    // Alternatives share a single bitmap. Hold at most two generated images.
    while(history.length>10||new Set(history.map(s=>s.options.artwork?.source).filter(Boolean)).size>2)history.shift();
    display(history.length-1);
  }
  function input(){
    const [,width,height]=format.value==='brief'?['brief',...suggestedSize]:
      FORMATS.find(([k])=>k===format.value)||['current',doc.width,doc.height];
    return {width,height,brief:brief.value.trim(),style:style.value.trim(),language,reference};
  }
  function local(){
    const args=input();
    const previous=entry()?.options;
    if(args.brief&&previous?.plan&&args.brief===previous.brief){
      const copy=Object.fromEntries(visualKeys.map(k=>[k,previous.plan[k]]));
      if(previous.plan.following?.length===+pages.value-1)copy.following=previous.plan.following;
      if(previous.plan.items&&+pages.value===1)copy.items=previous.plan.items;
      args.plan=copy;
    }
    push({...args,seed:randomSeed(),artwork:photo?.artwork},t('Local','Local'),photo?.assets);
  }
  function similar(){
    const {options,assets,prompt:direction}=entry();
    const plan=active().direction;
    push({...options,plan,blueprints:undefined,reference:null,seed:randomSeed()},t('Variació','Variation'),assets,0,direction);
  }

  async function illustrateSeries(signal){
    const state=entry(),{width,height}=state.options;
    const cover=state.options.surprise&&!state.options.plan?.items?.length;
    const shape=shapeFor(cover?{placement:'cover'}:active().direction,width,height);
    stage(2,t('Generant la imatge amb ','Generating the image with ')+artist.model+'…');
    const res=await modelCall('illustration',{target:artist.target,prompt:prompt.value.trim(),shape},signal);
    const artwork=await embedImage(await res.blob());
    if(signal.aborted)return;
    const options={...state.options,artwork};
    const cards=createSeries(options);
    const assets=await preparePhotos(cards[0].doc);
    if(!signal.aborted)push(options,t('Imatge IA','AI image'),assets,cover?0:state.index,prompt.value);
  }
  async function arrange(signal,change){
    const state=entry(),current=active().direction;
    const request=layoutInput(state.options,current,change?.note);
    stage(1,t('Situant els elements i triant tipografies…','Placing elements and choosing type…'));
    let items;
    try{
      const data=await modelCall('layout',{...request,target:chat.target},signal);
      const result=await data.json();
      if(!Array.isArray(result.designs)||!result.designs.length)throw Error('422');
      items=result.designs.slice(0,4).map(b=>headlineStyle(b,change?.note||typeRequest(state.options)));
    }catch(error){
      if(signal.aborted||change||error.message==='409')throw error;
      return false;
    }
    if(signal.aborted)return false;
    const options={...state.options,blueprints:items};
    if(change){
      options.surprise=false;
      const base=active().directed&&{...current.blueprint,colors:current.colors};
      options.blueprints=items.map(d=>preserveLayout(base,d,change.keep));
      options.plan={...options.plan,motif:current.motif,font:current.font,align:current.align,placement:current.placement};
      options.refine=change.keep.colors?'':change.note;
      if(!change.keep.font)options.typeRequest=change.note;
    }
    const cards=createSeries(options);
    if(!cards.some(c=>c.directed)){
      if(change)throw Error('422');
      return false;
    }
    push(options,change?t('Revisió IA','AI revision'):t('Maqueta IA','AI layout'),state.assets,
      cards.findIndex(c=>c.directed),state.prompt,0,!change);
    return true;
  }
  async function run(drawOnly=false,change=null,surprise=false){
    if(pending||(!drawOnly&&!chat)||(drawOnly&&(!artist||!prompt.value.trim())))return;
    pending=new AbortController();
    const {signal}=pending;
    refresh();tab('results');
    let drawing=drawOnly;
    let adapted=false;
    try{
      if(change){
        await arrange(signal,change);
      }else if(!drawOnly){
        const count=+pages.value,args={...input(),pages:count},seed=randomSeed();
        const canDraw=artist&&!photo&&illustrate.value!=='never';
        if(chat.layout||surprise)args.art=canDraw?(surprise?'always':illustrate.value):'never';
        if(surprise)args.surprise=true;
        stage(0,count>1?t(`Preparant el fil de les ${count} pàgines…`,`Planning the ${count}-page story…`):
          t('Creant els textos i la paleta…','Designing the copy and palette…'));
        const res=await modelCall('ideas',{...args,target:chat.target,variation:seed},signal);
        const draft=await res.json();
        if(signal.aborted)return;
        if(!isPlan(draft,count))throw Error('422');
        const plan=keepPlace(draft,args.brief);
        push({...args,plan,seed,artwork:photo?.artwork},t('Disseny IA','AI design'),photo?.assets,0,plan.illustration);
        if(chat.layout)adapted=!await arrange(signal,null);
        if(signal.aborted)return;
        drawing=canDraw&&(surprise||illustrate.value==='always'||(chat.layout&&active().direction.visual==='image'));
      }
      if(drawing){
        if(!prompt.value.trim())throw Error('no-prompt');
        await illustrateSeries(signal);
      }
      if(signal.aborted)return;
      stage(3,t('Comprovant els textos i l’encaix…','Checking text and fit…'));
      await new Promise(resolve=>requestAnimationFrame(resolve));
      if(signal.aborted)return;
      if(adapted)message(t('He fet servir una composició local amb el text i la paleta de la IA.','Used a local layout with AI copy and colors.'));
      else review();
    }catch(e){
      if(signal.aborted)return;
      if(e.message==='409'){
        message(t('Ha canviat el model. Revisa’l abans de tornar-ho a provar.','Model changed. Check the new model before trying again.'),true);
        chat=artist=null;illustrate.value='never';connect();
      }else if(change)message(t('No s’ha pogut ajustar la plantilla. Es conserva la versió anterior.','Could not refine this template. Previous version kept.'),true);
      else if(drawing)message(t('No s’ha pogut il·lustrar. Pots ajustar la descripció o editar la versió actual.','Illustration unavailable. Adjust its description or edit this version.'),true);
      else if(e.message==='422')message(t('La resposta ha quedat incompleta. Torna-ho a provar amb una descripció més breu.','Incomplete response. Try a shorter brief.'),true);
      else message(t('No s’ha pogut crear amb IA. Torna-ho a provar o fes servir «Sorprèn-me».','AI unavailable. Try again or use Surprise me.'),true);
    }finally{
      if(pending?.signal===signal){pending=null;refresh();}
    }
  }

  format.options[0].textContent=t('Actual','Current')+' · '+doc.width+' × '+doc.height;
  for(const opt of [...format.options].slice(1)){
    const [,w,h]=FORMATS.find(([k])=>k===opt.value);
    opt.hidden=w===doc.width&&h===doc.height;
  }
  const suggested=new Option('','brief');
  format.append(suggested);suggested.hidden=true;
  let suggestedSize=null,manualSize=false;
  function showSize(size){
    suggestedSize=size;
    suggested.hidden=!size;
    suggested.textContent=size?t('Encàrrec','Brief')+' · '+size.join(' × '):'';
  }
  brief.oninput=()=>{
    const {size}=briefFormat(brief.value);
    showSize(size);
    if(!manualSize||format.value==='brief')format.value=size?'brief':'current';
  };
  format.onchange=()=>{
    manualSize=format.value!=='brief';
    const {width,height}=input();
    const state=entry();
    push({...state.options,width,height},state.label,state.assets,state.index,prompt.value);
  };
  const existing=textSlots(doc).sort((a,b)=>Number(b.kind==='heading')-Number(a.kind==='heading')).map(l=>l.text).filter(Boolean).join('\n');
  $('[data-existing]').hidden=!existing||existing.length>brief.maxLength;
  $('[data-existing]').onclick=()=>{brief.value=existing;brief.oninput();brief.focus();};
  for(const b of all('button[data-tab]'))b.onclick=()=>tab(b.dataset.tab);
  $('[data-close]').onclick=()=>dialog.close();
  $('[data-generate]').onclick=()=>run();
  $('[data-surprise-ai]').onclick=()=>run(false,null,true);
  $('[data-draw]').onclick=()=>run(true);
  $('[data-random]').onclick=$('[data-repeat]').onclick=local;
  $('[data-proof]').onclick=()=>{
    if(pending)return;
    const state=entry();
    reviewCopy(t,state,chat,modelCall,(copy,i)=>{
      push({...state.options,copy},t('Text revisat','Reviewed text'),state.assets,state.index,state.prompt,i);
    });
  };
  $('[data-more]').onclick=similar;
  $('[data-tune]').onclick=()=>{
    if(!pending)refineDialog(t,active(),provider(chat),change=>run(false,change));
  };
  $('[data-pin]').onclick=()=>{
    if(pending)return;
    const state=entry(),card=active();
    saveTemplate(asBook(card.pages),state.assets,t,card.directed?card.direction.blueprint.name:'',()=>{
      (state.pinned??=new Set()).add(state.index);
      choose(state.index);message(t('Desada a «Les meves plantilles».','Saved to My templates.'));
    });
  };
  $('[data-back]').onclick=()=>display(at-1);
  $('[data-forward]').onclick=()=>display(at+1);
  $('[data-stop]').onclick=()=>{
    pending?.abort();pending=null;refresh();message(t('Generació aturada.','Generation stopped.'));
  };
  choices.forEach((b,i)=>{b.onclick=()=>choose(i);});
  function turn(delta){
    const state=entry();
    if(!active().pages[state.page+delta])return;
    state.page+=delta;choose(state.index);
  }
  $('[data-prev-page]').onclick=()=>turn(-1);
  $('[data-next-page]').onclick=()=>turn(1);
  pages.onchange=paging;
  prompt.oninput=()=>{entry().prompt=prompt.value;refresh();};
  illustrate.onchange=targetLabels;
  function use(append){
    if(pending)return;
    try{
      apply(asBook(active().pages),entry().assets,append);
      dialog.close();
    }catch{message(t('No hi ha prou espai al projecte. Obre la proposta com a disseny nou.','Project full. Open the idea as a new design.'),true);}
  }
  save.onclick=()=>use(false);
  $('[data-append]').onclick=()=>use(true);
  dialog.onkeydown=e=>{
    e.stopPropagation();
    if(e.isComposing)return;
    if((e.ctrlKey||e.metaKey)&&e.key==='Enter'){e.preventDefault();run(e.target===prompt);}
    if(!e.target.matches('input,textarea,select')&&active().pages.length>1&&['ArrowLeft','ArrowRight'].includes(e.key)){
      e.preventDefault();turn(e.key==='ArrowRight'?1:-1);
    }
  };
  dialog.onclose=()=>{pending?.abort();alive.abort();dialog.remove();};
  styleHints($('.di-controls .di-tags'),style,t);
  referencePicker(dialog,t,(ref,input)=>{
    reference=ref;photo=input||null;
    targetLabels();local();
  },()=>!pending);
  dialog.showModal();
  local();tab(showResults?'results':'brief');
  if(!showResults&&!window.matchMedia('(max-width:760px)').matches)brief.focus();
  connect();
}
