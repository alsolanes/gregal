import { newsIntent, shownStories, articleLink, thumbnail, pressReview } from './news-model.js';
import { cover } from './news-art.js';

const t=(ca,en)=>document.documentElement.lang==='ca'?ca:en;
const lang=()=>t('ca-ES','en-GB');
const ui={
  doc:'M5 3h10l4 4v14H5z M14 3v6h5 M9 13h6 M9 17h4',
  x:'M6 6l12 12M6 18 18 6',
  plus:'M5 12h14M12 5v14',
  save:'M6 3h12v18l-6-4-6 4Z',
  search:'M18 10.5A7.5 7.5 0 1 1 3 10.5a7.5 7.5 0 1 1 15 0Zm-2 5.5 5 5',
  reload:'M20 5v5h-5M4 19v-5h5M4.6 9a7.9 7.9 0 0 1 14.8-.5l.6 1.5M4 14l.6 1.5A7.9 7.9 0 0 0 19.4 15',
  tune:'M3 7h3m5 0h10M3 17h10m5 0h3M11 7a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0Zm7 10a2.5 2.5 0 1 1-5 0 2.5 2.5 0 0 1 5 0Z',
  read:'m5 12 4 4L19 6',
  arrow:'M5 18 18 5M6 5h12v12',
  photos:'M3 4h18v16H3z M3 16l5-5 5 5 3-3 5 5M16 8a1 1 0 1 0 .1 0',
  more:'M5 10a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm7 0a2 2 0 1 0 0 4 2 2 0 0 0 0-4Zm7 0a2 2 0 1 0 0 4 2 2 0 0 0 0-4Z',
  copy:'M9 8h11v13H9z M15 5V3H4v13h2',
  play:'M7 4v16l13-8Z',pause:'M8 5v14M16 5v14',
};
const node=(tag,cls='',text)=>{
  const e=document.createElement(tag);e.className=cls;if(text!=null)e.textContent=text;return e;
};
const pack=(e,...children)=>{e.append(...children);return e};
const icon=key=>{
  const e=node('span','nw-icon');
  e.innerHTML='<svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+ui[key]+'"/></svg>';
  return e;
};
function button(label,run,key='',cls='',compact=false){
  const b=node('button','nw-btn '+cls);b.type='button';
  if(key)b.append(icon(key));
  b.title=label;b.setAttribute('aria-label',label);
  if(!compact)b.append(node('span','nw-label',label));
  if(run)b.onclick=run;
  return b;
}
const field=(label,control)=>pack(node('label','nw-field'),node('span','',label),control);
const date=(v,extra={})=>new Date(v).toLocaleString(lang(),{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit',...extra});
const clock=sec=>new Date(sec*1000).toLocaleTimeString(lang(),{hour:'2-digit',minute:'2-digit'});
const interval=n=>n===60?t('Cada hora','Hourly'):n===1440?t('Cada dia','Daily'):t('Cada ','Every ')+(n<60?n+' min':n/60+' h');
function options(items,value){
  const e=node('select');
  for(const [k,v] of items)e.append(new Option(v,k));
  e.value=value;
  return e;
}
const editionName=key=>({
  ca:t('Català','Catalan'),es:t('Castellà','Spanish'),en:t('Anglès','English'),local:t('Mitjans catalans · filtre local','Catalan press · local filter')
})[key];
const styleName=key=>({
  auto:t('Automàtica','Automatic'),city:t('Ciutat','City'),world:t('Món','World'),
  tech:t('Tecnologia','Technology'),nature:t('Natura','Nature'),sport:t('Esport','Sports'),culture:t('Cultura','Culture')
})[key];
const errText=code=>({
  changed:t('La secció ha canviat. Torna a obrir-ne les opcions.','This section changed. Reopen its settings.'),
  duplicate:t('Ja segueixes aquest tema en aquesta edició.','This edition already includes that topic.'),
  invalid:t('Escriu un tema de fins a 100 caràcters.','Enter a topic up to 100 characters long.'),
  full:t('Has arribat al límit de 12 seccions o 160 desats.','You reached the limit of 12 sections or 160 saved links.'),
  cooldown:t('Espera mig minut entre actualitzacions manuals.','Wait 30 seconds between manual refreshes.'),
  missing:t('Aquest element ja no està disponible.','This item is no longer available.'),
})[code]||t('No s’ha pogut actualitzar la portada.','Could not update the front page.');

async function request(action,etag,signal){
  const init=action?{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(action)}:
    {signal,headers:etag?{'If-None-Match':etag}:{}};
  const r=await window.gregal.api('/api/news',init);
  if(!action&&r.status===304)return null;
  if(!r.ok){
    const code=(await r.text()).trim();
    throw Object.assign(new Error(errText(code)),{code});
  }
  return {data:await r.json(),etag:r.headers.get('ETag')};
}

let activeDesk;
function open(term=null){
  if(activeDesk?.open)return;
  const panel=node('dialog','nw');
  activeDesk=panel;
  panel.setAttribute('aria-label',t('Notícies','News'));
  const close=button(t('Tanca les notícies','Close news'),()=>panel.close(),'x','nw-square nw-close',true);
  const title=button(t('Notícies','News'),()=>show('front'),'','nw-logo');
  title.append(node('i'));
  const top=node('header','nw-top');
  const stamp=node('time','nw-date',new Date().toLocaleDateString(lang(),{weekday:'long',day:'numeric',month:'long',year:'numeric'}));
  const search=node('input');search.type='search';search.placeholder=t('Cerca a la portada','Search headlines');
  search.setAttribute('aria-label',search.placeholder);
  const searchBar=pack(node('label','nw-search'),icon('search'),search);
  const library=button(t('Desades','Saved'),()=>show('saved'),'save','nw-library');
  const add=button(t('Afegeix un tema','Add topic'),()=>edit(),'plus','nw-cta');
  const brand=pack(node('div','nw-brand'),title,stamp);
  top.append(brand,searchBar,library,add,close);
  const nav=node('nav','nw-tabs');
  nav.setAttribute('aria-label',t('Seccions de notícies','News sections'));
  const alert=node('div','nw-alert');alert.hidden=true;alert.setAttribute('role','alert');
  const body=node('main','nw-body');
  const inner=pack(node('div','nw-inner'),top,nav,alert,body);
  panel.append(inner);
  document.body.append(panel);panel.showModal();
  panel.addEventListener('keydown',e=>e.stopPropagation());
  const life=new AbortController();
  document.addEventListener('visibilitychange',()=>{
    if(!document.hidden&&panel.open&&!sheet?.open)read(!desk);
  },{signal:life.signal});
  let validator,stale=false;
  let desk,selected='front',q='',unread=false,timer,changing=false,sheet,photos=false,cut=16,epoch=0,staleAt=0;
  panel.addEventListener('close',()=>{epoch++;life.abort();clearTimeout(timer);sheet?.close();panel.remove();if(panel===activeDesk)activeDesk=null},{once:true});
  search.oninput=()=>{q=search.value;cut=16;render()};
  const section=()=>desk?.sections.find(s=>s.id===selected);
  const notify=e=>{alert.hidden=!e;alert.textContent=e?.message||''};
  function show(id){
    if(!desk)return;
    selected=id;search.value=q='';unread=false;cut=16;notify(null);panel.scrollTop=0;render();
  }
  function schedule(){
    clearTimeout(timer);
    if(!panel.open||changing||sheet?.open||document.hidden)return;
    const busy=desk?.sections.some(s=>s.busy);
    // Keep an idle front page in sync with topics added in other windows.
    timer=setTimeout(()=>read(),busy?1600:desk?60000:10000);
  }
  async function read(first=false){
    if(document.hidden&&!first||changing||sheet?.open){schedule();return}
    const mine=++epoch;
    try{
      const result=await request(null,validator,life.signal);
      if(mine!==epoch||!panel.open||sheet?.open)return;
      if(!result){
        if(!alert.hidden&&alert.dataset.network){notify(null);delete alert.dataset.network;}
        if(Date.now()-staleAt>240000)render();
        return;
      }
      const {data,etag}=result;
      validator=etag;
      const signature=x=>x?.revision+'-'+x?.sections?.filter(s=>s.busy).map(s=>s.id).join();
      const changed=signature(data)!==signature(desk);
      desk=data;
      if(first&&term!=null){
        const exists=desk.sections.find(s=>s.term.toLowerCase()===term.toLowerCase());
        if(exists)show(exists.id);
        else if(term)edit(null,term);
      }
      if(changed||Date.now()-staleAt>240000){notify(null);render()}
    }catch(e){if(mine===epoch&&!life.signal.aborted){alert.dataset.network='1';notify(e);if(!desk)body.replaceChildren(button(t('Torna-ho a provar','Retry'),()=>read(true),'reload'))}}
    finally{schedule()}
  }
  async function act(command,selectNext,onError){
    if(changing||!desk)return;
    changing=true;epoch++;clearTimeout(timer);
    try{
      const {data,etag}=await request(command);
      if(!panel.open)return;
      validator=etag;
      desk=data;
      notify(null);
      if(selectNext)show(selectNext===true?data.sections.at(-1)?.id||'front':selectNext);
      else render();
      return true;
    }catch(e){if(e.code==='changed'||e.code==='missing')stale=true;(onError||notify)(e);return false}
    finally{changing=false;schedule()}
  }
  panel.addEventListener('keydown',e=>{
    if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='f'&&!searchBar.hidden){e.preventDefault();search.focus();search.select()}
  });
  const illustration=(term,style,variant=0)=>{
    const scene=node('div','nw-illustration');
    scene.innerHTML=cover(term,style,variant);
    return scene;
  };
  function edit(sec=null,initial=''){
    if(!desk||sheet?.open||changing)return;
    const id=sec?.id;
    const revision=desk.revision;
    clearTimeout(timer);
    const dialog=node('dialog','nw-edit');
    sheet=dialog;
    dialog.setAttribute('aria-label',sec?t('Edita la secció','Edit section'):t('Afegeix un tema','Add topic'));
    const form=node('form','nw-form');
    const error=node('p','nw-error');error.setAttribute('role','alert');error.hidden=true;
    const heading=pack(node('div','nw-edit-head'),node('h2','',sec?t('Edita la secció','Edit section'):t('Què vols seguir?','What are you following?')),button(t('Tanca','Close'),()=>dialog.close(),'x','nw-square',true));
    const input=node('input');input.type='text';input.required=true;input.maxLength=100;input.placeholder=t('Per exemple, energia solar','For example, solar energy');
    input.value=sec?.term||initial;
    const edition=options(['ca','es','en','local'].map(x=>[x,editionName(x)]),sec?.edition||t('ca','en'));
    const freq=options([15,30,60,180,360,1440].map(x=>[x,interval(x)]),sec?.minutes||60);
    const style=options(['auto','world','tech','nature','culture','sport','city'].map(x=>[x,styleName(x)]),sec?.style||'auto');
    const privacy=node('p','nw-privacy');
    const hint=node('div','nw-sample');
    const preview=()=>{
      hint.replaceChildren(illustration(input.value,style.value));
      privacy.textContent=edition.value==='local'?t('Gregal descarrega els canals RSS de l’ARA i VilaWeb. El filtre s’aplica aquí i el tema no surt del servidor.','Gregal reads ARA and VilaWeb RSS feeds. Filtering stays on this server and the topic stays private.'):
        t('La cerca envia el tema a Google News i Bing News. Cada titular enllaça amb la font.','The search sends your topic to Google News and Bing News. Each headline links to its source.');
    };
    edition.onchange=style.onchange=preview;
    let frame;
    input.oninput=()=>{cancelAnimationFrame(frame);frame=requestAnimationFrame(preview)};
    const row=pack(node('div','nw-edit-row'),field(t('Edició','Edition'),edition),field(t('Freqüència','Frequency'),freq));
    const styleRow=pack(node('div','nw-edit-style'),hint,field(t('Il·lustració','Illustration'),style));
    const footer=node('div','nw-edit-bottom');
    const publish=button(sec?t('Desa els canvis','Save changes'):t('Crea la secció','Create section'),null,'','nw-cta');
    publish.type='submit';
    const err=e=>{error.hidden=false;error.textContent=e.message};
    if(sec){
      const remove=button(t('Elimina la secció','Remove section'),async()=>{
        if(!remove.dataset.confirm){
          remove.dataset.confirm='yes';remove.textContent=t('Confirma que vols eliminar-la','Confirm removal');remove.setAttribute('aria-label',remove.textContent);return;
        }
        if(await act({action:'remove',id,revision},'front',err))dialog.close();
      },'','nw-remove');
      footer.append(remove);
    }else{
      const topics=pack(node('div','nw-examples'),...[t('Intel·ligència artificial','Artificial intelligence'),'Girona',t('Clima','Climate')].map(topic=>button(topic,()=>{input.value=topic;input.focus();preview()})));
      form.append(heading,field(t('Tema','Topic'),input),topics);
    }
    footer.append(publish);
    if(sec)form.append(heading,field(t('Tema','Topic'),input));
    form.append(row,styleRow,privacy,error,footer);
    form.onsubmit=async e=>{
      e.preventDefault();
      if(!input.value.trim())return err(Error(errText('invalid')));
      publish.disabled=true;
      const ok=await act({action:sec?'edit':'add',id,term:input.value.trim(),edition:edition.value,minutes:Number(freq.value),style:style.value,revision},id||true,err);
      publish.disabled=false;if(ok)dialog.close();
    };
    dialog.append(form);document.body.append(dialog);
    dialog.onclose=()=>{cancelAnimationFrame(frame);dialog.remove();sheet=null;if(stale&&panel.open){stale=false;read()}else schedule()};
    dialog.addEventListener('keydown',e=>e.stopPropagation());
    preview();dialog.showModal();input.focus();
  }

  function emptyWelcome(){
    const hero=node('div','nw-welcome');
    const words=node('div','nw-intro');
    const start=button(t('Tria el primer tema','Choose your first topic'),()=>edit(),'plus','nw-cta');
    words.append(node('p','nw-kicker',t('Gregal · Edició personal','Gregal · Personal edition')),
      node('h1','',t('La teva portada','Your front page')),
      node('p','nw-desc',t('Segueix els temes que t’interessen. Cada secció es renova al ritme que triïs i conserva els enllaços als mitjans.','Follow the topics that interest you. Each section refreshes at your chosen pace and retains links to the publishers.')),start);
    hero.append(words,illustration('Girona','city'));
    const picks=node('div','nw-picks');
    for(const [name,style] of [[t('Intel·ligència artificial','Artificial intelligence'),'tech'],[t('Canvi climàtic','Climate change'),'nature'],[t('Cultura','Culture'),'culture'],[t('Esport','Sports'),'sport']]){
      const pick=button(name,()=>edit(null,name),'plus','nw-pick');
      pick.prepend(illustration(name,style));picks.append(pick);
    }
    body.append(hero,node('h2','nw-line',t('Idees per començar','A few ideas')),picks);
  }
  function digest(name,items){
    if(sheet?.open||changing||!items.length)return;
    const stories=items.filter(a=>articleLink(a.url));
    if(!stories.length)return notify(Error(t('No hi ha enllaços disponibles.','There are no links available.')));
    const dialog=node('dialog','nw-edit nw-digest');
    sheet=dialog;
    clearTimeout(timer);
    const heading=t('Recull de premsa','Press review');
    dialog.setAttribute('aria-label',heading);
    const form=node('form','nw-form');
    const cancel=button(t('Tanca','Close'),()=>dialog.close(),'x','nw-square',true);
    const header=pack(node('div','nw-edit-head'),node('h2','',heading),cancel);
    const title=node('input');title.type='text';title.required=true;title.maxLength=160;
    title.value=(heading+' · '+(q.trim()||name)).slice(0,160);
    const note=node('p','nw-privacy',t(
      'Desa un document personal amb els titulars, les dates i els enllaços a les fonts. Pots editar-lo i afegir-hi notes. No s’envia res al model.',
      'Create a personal document with headlines, publication dates and source links. You can edit it and add notes. Nothing is sent to a model.'));
    const list=node('div','nw-digest-list'),error=node('p','nw-error'),status=node('output','nw-count');
    status.setAttribute('aria-live','polite');
    error.setAttribute('role','alert');error.hidden=true;
    const submit=button(t('Crea el document','Create document'),null,'doc','nw-cta');
    submit.type='submit';
    const clear=button(t('Treu la selecció','Select none'),()=>choose(0));
    const all=button(stories.length<=32?t('Totes','All'):t('Primeres 32','First 32'),()=>choose(32));
    const top=pack(node('div','nw-digest-actions'),status,clear,all);
    const picks=stories.map(a=>{
      const check=node('input');check.type='checkbox';
      const text=pack(node('span',''),node('small','',a.source+' · '+date(a.published)),node('span','',a.title));
      list.append(pack(node('label','nw-pick-story'),check,text));
      check.onchange=update;
      return check;
    });
    function update(){
      const n=picks.filter(c=>c.checked).length;
      status.textContent=n+' / '+Math.min(stories.length,32);
      for(const check of picks)check.disabled=n>=32&&!check.checked;
      submit.disabled=n===0||!title.value.trim();
    }
    function choose(n){picks.forEach((v,i)=>{v.checked=i<n});update();}
    title.oninput=update;
    choose(6);
    let busy=false;
    form.onsubmit=async e=>{
      e.preventDefault();
      if(busy||submit.disabled)return;
      const data=pressReview(title.value,stories.filter((_,i)=>picks[i].checked),lang());
      if(!data)return;
      error.hidden=true;
      form.inert=busy=true;
      dialog.setAttribute('aria-busy','true');
      try{
        const r=await window.gregal.api('/api/docs?scope=mine',{method:'POST',
          headers:{'Content-Type':'application/json'},body:JSON.stringify(data)});
        const doc=await r.json();
        if(!r.ok||!doc.id)throw Error();
        if(!panel.open||!dialog.open)return;
        dialog.close();panel.close();
        window.gregalDocs.open(doc.id,'mine',true,{studio:true});
      }catch{
        error.hidden=false;
        error.textContent=t('No s’ha pogut confirmar el desament. Revisa els teus documents abans de tornar-ho a provar.',
          'Could not confirm the save. Check your documents before retrying.');
      }finally{
        form.inert=busy=false;
        dialog.removeAttribute('aria-busy');
      }
    };
    dialog.oncancel=e=>{if(busy)e.preventDefault()};
    dialog.onclose=()=>{dialog.remove();sheet=null;schedule()};
    dialog.addEventListener('keydown',e=>e.stopPropagation());
    const footer=pack(node('div','nw-edit-bottom'),button(t('Cancel·la','Cancel'),()=>dialog.close()),submit);
    form.append(header,field(t('Títol del document','Document title'),title),note,top,list,error,footer);
    dialog.append(form);document.body.append(dialog);dialog.showModal();title.focus();
  }
  function article(a,index,cls){
    const sec=a.topic;
    const link=articleLink(a.url);
    const card=node('article','nw-story '+cls+(a.read?' is-read':''));
    const thumb=photos&&thumbnail(a.image);
    if(cls==='nw-lead'||thumb&&cls==='nw-small'){
      const media=node('div','nw-cover');
      const art=()=>media.replaceChildren(illustration(sec?.term||a.title,sec?.style,index));
      if(thumb){
        const img=node('img');img.alt='';img.loading='lazy';img.referrerPolicy='no-referrer';
        img.onerror=art;img.src=thumb;media.append(img);
      }else art();
      card.append(media);
    }
    const meta=node('div','nw-story-meta');
    const isSaved=desk.saved.some(x=>x.id===a.id);
    const save=button(isSaved?t('Treu de les desades','Unsave story'):t('Desa la notícia','Save story'),
      ()=>act({action:isSaved?'unsave':'save',id:sec?.id,article:a.id}),'save','nw-square nw-save',true);
    save.setAttribute('aria-pressed',String(isSaved));
    const when=node('time','',date(a.published));when.dateTime=a.published;
    meta.append(node('span','nw-source',a.source),when,save);
    const anchor=node('a','',a.title);
    if(link){
      anchor.href=link;anchor.target='_blank';anchor.rel='noopener noreferrer';
      anchor.title=t('Obre a ','Open on ')+a.source;
      anchor.addEventListener('click',()=>{
        if(!a.read)act({action:'read',id:selected==='saved'?'':sec?.id,article:a.id});
      });
    }
    const title=pack(node(cls==='nw-lead'?'h2':'h3','nw-story-title'),anchor);
    const content=pack(node('div','nw-text'),meta,title);
    if(a.description&&cls!=='nw-small')content.append(node('p','nw-desc',a.description));
    const bottom=node('div','nw-story-base');
    if(sec&&(selected==='front'||selected==='saved')){
      bottom.append(button(sec.term,()=>show(sec.id),'','nw-section-ref'));
    }else if(cls!=='nw-small')bottom.append(node('small','',a.via));
    if(cls!=='nw-small'){
      const copy=button(t('Copia l’enllaç','Copy link'),async()=>{
        try{await navigator.clipboard.writeText(link);copy.replaceChildren(icon('read'))}catch(e){notify(e)}
      },'copy','nw-square',true);
      bottom.append(copy);
      if(sec||selected==='saved'){
        const read=button(a.read?t('Marca com a pendent','Mark unread'):t('Marca com a llegida','Mark read'),()=>act({action:a.read?'unread':'read',id:selected==='saved'?'':sec.id,article:a.id}),'read','nw-square nw-read',true);
        read.setAttribute('aria-pressed',String(!!a.read));bottom.append(read);
      }
    }
    if(bottom.childElementCount)content.append(bottom);
    card.append(content);
    return card;
  }
  function sectionBar(sec,items){
    const head=node('div','nw-section');
    const title=node('h1','',sec?sec.term:selected==='saved'?t('Desades','Saved'):t('Portada','Front page'));
    const context=node('p','nw-context');
    const count=items.length+' '+(items.length===1?t('notícia','story'):t('notícies','stories'));
    const info=sec?[count,editionName(sec.edition),sec.paused?t('En pausa','Paused'):interval(sec.minutes),
      sec.busy?t('Actualitzant…','Updating…'):sec.updated?t('Actualitzat ','Updated ')+date(sec.updated*1000):'']:
      [count,selected==='front'?desk.sections.length+' '+(desk.sections.length===1?t('secció','section'):t('seccions','sections')):''];
    context.textContent=info.filter(Boolean).join(' · ');
    context.setAttribute('role','status');
    head.append(pack(node('div','nw-section-name'),title,context));
    const controls=node('div','nw-controls');
    if(selected!=='saved'){
      const toggle=button(t('Pendents','Unread'),()=>{unread=!unread;render()},'','nw-filter');
      toggle.setAttribute('aria-pressed',String(unread));controls.append(toggle);
    }
    if(items.length&&window.gregalDocs?.open){
      const review=button(t('Recull a Docs','Send to Docs'),()=>digest(title.textContent,items),'doc','nw-to-docs');
      review.title=t('Tria titulars i crea un recull de premsa a Gregal Docs','Choose headlines to create a press review in Gregal Docs');
      controls.append(review);
    }
    const showPhotos=button(t('Fotos dels canals externs','External feed photos'),()=>{photos=!photos;render()},'photos','nw-square',true);
    showPhotos.setAttribute('aria-pressed',String(photos));
    controls.append(showPhotos);
    if(sec){
      const refresh=button(t('Actualitza ara','Refresh now'),()=>act({action:'refresh',id:sec.id}),'reload','nw-square',true);
      refresh.disabled=!!sec.busy;
      const manage=button(t('Edita la secció','Edit section'),()=>edit(sec),'tune','nw-square',true);
      const pause=button(sec.paused?t('Reprèn les actualitzacions','Resume updates'):t('Posa en pausa les actualitzacions','Pause updates'),
        ()=>act({action:sec.paused?'resume':'pause',id:sec.id}),sec.paused?'play':'pause','nw-square',true);
      controls.append(refresh,pause,manage);
    }
    head.append(controls);body.append(head);
    if(sec&&!sec.paused&&!sec.busy&&sec.next)context.title=t('Proper intent cap a les ','Next refresh around ')+clock(sec.next);
    const incomplete=(sec?[sec]:selected==='front'?desk.sections:[]).filter(s=>s.unavailable?.length);
    if(incomplete.length){
      const failed=[...new Set(incomplete.flatMap(s=>s.unavailable))];
      body.append(node('p','nw-feedback',t('Sense resposta de ','No response from ')+failed.join(', ')+t('. Mostrem les últimes dades disponibles.','. Showing the last available results.')));
    }
  }
  function render(){
    if(!desk)return;
    stamp.textContent=new Date().toLocaleDateString(lang(),{weekday:'long',day:'numeric',month:'long',year:'numeric'});
    staleAt=Date.now();
    const oldFocus=panel.contains(document.activeElement)?document.activeElement:null;
    const focusID=oldFocus?.dataset?.section;
    const oldTop=panel.scrollTop;
    if(!['front','saved'].includes(selected)&&!section())selected='front';
    const sec=section(),empty=!desk.sections.length;
    const first=selected==='front'&&empty;
    add.hidden=false;searchBar.hidden=first;library.hidden=empty&&!desk.saved.length;
    library.setAttribute('aria-pressed',String(selected==='saved'));
    const buttons=[{id:'front',term:t('Portada','Front page')},...desk.sections].map(s=>{
      const b=button(s.term,()=>show(s.id),'','nw-tab');
      b.dataset.section=s.id;b.setAttribute('aria-current',s.id===selected?'page':'false');
      if(s.busy||s.paused)b.append(s.busy?node('i','nw-refreshing'):icon('pause'));
      return b;
    });
    const offset=nav.scrollLeft;
    nav.replaceChildren(...buttons);nav.hidden=empty;nav.scrollLeft=offset;
    const current=buttons.find(b=>b.dataset.section===selected);
    if(current) {
      if(current.offsetLeft<nav.scrollLeft)nav.scrollLeft=current.offsetLeft;
      else if(current.offsetLeft+current.offsetWidth>nav.scrollLeft+nav.clientWidth)nav.scrollLeft=current.offsetLeft+current.offsetWidth-nav.clientWidth;
    }
    if(focusID)buttons.find(b=>b.dataset.section===focusID)?.focus({preventScroll:true});
    body.replaceChildren();
    if(first){emptyWelcome();return}
    const items=shownStories(desk,selected,q,unread);
    sectionBar(sec,items);
    if(!items.length){
      const waiting=sec?sec.busy:desk.sections.some(x=>x.busy);
      const msg=waiting?t('Buscant titulars…','Looking for headlines…'):q?t('Cap resultat per a aquesta cerca.','No matches for this search.'):
        selected==='saved'?t('Desa notícies amb la icona del marcador.','Save stories using the bookmark icon.'):
        unread?t('Ja ho has llegit tot.','You’re all caught up.'):t('Cap titular recent per a aquest tema.','No recent headlines for this topic.');
      const emptyState=pack(node('div','nw-blank'),illustration(sec?.term||'Portada',sec?.style),node('h2','',msg));
      if(q.trim()&&!waiting&&q.trim().length<=100)emptyState.append(button(t('Segueix «'+q.trim()+'»','Follow “'+q.trim()+'”'),()=>edit(null,q.trim()),'plus','nw-cta'));
      if(sec&&!waiting&&!q&&!unread)emptyState.append(button(t('Ajusta el tema','Adjust topic'),()=>edit(sec),'tune'));
      body.append(emptyState);return;
    }
    const main=node('section','nw-feature');
    main.setAttribute('aria-label',t('Destacades','Top stories'));
    main.append(article(items[0],0,'nw-lead'));
    if(items.length>1){
      const side=node('div','nw-sidebar');
      side.append(node('p','nw-kicker',t('També a portada','Also in the news')));
      items.slice(1,4).forEach((a,i)=>side.append(article(a,i+1,'nw-small')));
      main.append(side);
    }
    body.append(main);
    if(items.length>4){
      const header=pack(node('div','nw-line'),node('h2','',t('Més titulars','More headlines')));
      if(sec){
        header.append(button(t('Marca-ho tot com a llegit','Mark all as read'),()=>act({action:'read_all',id:sec.id}),'read'));
      }
      const grid=node('div','nw-grid');
      items.slice(4,cut).forEach((a,i)=>grid.append(article(a,i+4,'nw-standard')));
      body.append(header,grid);
      if(items.length>cut)body.append(button(t('Més notícies','More stories'),()=>{cut+=18;render()},'plus','nw-load'));
    }
    const footer=node('footer','nw-footer');
    footer.append(node('span','',t('Titulars i dates dels canals RSS. Les imatges dibuixades són il·lustracions de secció.','Headlines and dates from RSS feeds. Drawings illustrate the section.')));
    if(sec){
      const pin=button(t('Mou al primer lloc','Move to first position'),()=>act({action:'pin',id:sec.id}));pin.disabled=desk.sections[0].id===sec.id;
      footer.append(pin);
    }
    body.append(footer);panel.scrollTop=oldTop;
  }
  add.disabled=true;
  body.append(node('p','nw-feedback',t('Carregant la portada…','Loading headlines…')));
  read(true).finally(()=>{add.disabled=false});
}

window.gregalNews={open,command:text=>{
  const term=newsIntent(text);if(term===null)return false;
  open(term);return true;
}};