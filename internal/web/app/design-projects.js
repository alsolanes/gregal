  import { readDesign, projectFile } from './design-model.js';
  import { paint, preparePhotos } from './design-render.js';
  import { sameDesign } from './design-pages.js';

  // An immutable snapshot belongs to one project lineage. Undoing across
  // open/template actions must never offer to overwrite an unrelated project.
  const bindings=new WeakMap();
  export function editedFrom(previous,next) {
    const link=bindings.get(previous);
    if(link&&previous!==next)bindings.set(next,link);
    return next;
  }
  export function projectState(d){
    const link=bindings.get(d);
    return !link?.id?'new':sameDesign(link.saved,d)?'saved':'edited';
  }

  const url='/api/design/projects';
  const at=id=>id?url+'?id='+encodeURIComponent(id):url;
  const revision=link=>link?{'If-Match':'"'+link.revision+'"'}:{};
  export const designAPI=async(path,options)=>{
    const res=await window.gregal.api(path,options);
    if(!res.ok)throw Error(String(res.status));
    return res;
  };

  export const projectLink=d=>bindings.get(d);
  export function projectUpload(d,canvas){
    const preview=canvas.toDataURL('image/jpeg',.84).split(',')[1];
    const body=new Blob(['{"preview":',JSON.stringify(preview),',"document":',projectFile(d),'}'],{type:'application/json'});
    return body;
  }
  const api=designAPI;
  async function persist(d,link,canvas,signal){
    const body=projectUpload(d,canvas);
    const response=await api(at(link?.id),{method:'POST',headers:{...revision(link),'Content-Type':'application/json'},body,signal});
    return response.json();
  }
  export async function saveLinkedProject(link,d,assets){
    if(!link?.id||!link.revision||projectLink(d)!==link)throw Error('revision');
    const canvas=document.createElement('canvas');
    const width=Math.max(1,Math.floor(Math.min(288,320*d.width/d.height)));
    paint(canvas,d,assets,width);
    return persist(d,link,canvas,AbortSignal.timeout(30000));
  }

  export function openProjects(d,assets,t,{load,changed,autosave}) {
    const modal=document.createElement('dialog');
    modal.className='design-copy design-projects';
    const heading=t('Els meus dissenys','My designs');
    const anonymous=t('Sense títol','Untitled');
    modal.setAttribute('aria-label',heading);
    modal.innerHTML=`<div class="dc-top"><strong>${heading}</strong>
      <button data-close aria-label="${t('Tanca','Close')}">×</button></div>
      <div class="dp-main">
        <div class="dp-current">
          <canvas></canvas><div><h3></h3><span data-state></span></div>
          <div class="dp-actions"><button data-copy>${t('Desa una còpia','Save a copy')}</button>
          <button data-save></button></div>
        </div>
        <p>${t('Quan deses al perfil, el disseny i les fotos queden al servidor de Gregal. Per tenir-los només al teu dispositiu, descarrega el fitxer editable des de l’Estudi.',
          'Saving to your profile stores the design and photos on your Gregal server. To keep them on your device only, download the editable file in the studio.')}</p>
        <label class="dp-automatic" hidden><input type="checkbox" data-automatic>
          ${t('Desa automàticament els canvis en aquest projecte mentre el tingui obert','Automatically save changes to this project while it is open')}
        </label>
        <div class="dp-section"><strong>${t('Desats al perfil','Saved to profile')}</strong>
          <input type="search" aria-label="${t('Cerca dissenys','Search designs')}" placeholder="${t('Cerca per títol','Search by title')}" hidden></div>
        <div class="dp-grid"></div><p data-empty hidden></p>
      </div>
      <div class="dc-foot"><span role="status" aria-live="polite"></span><span data-space></span></div>`;
    document.body.append(modal);
    const $=sel=>modal.querySelector(sel);
    const grid=$('.dp-grid'), msg=$('[role=status]'), search=$('input[type=search]');
    const save=$('[data-save]'), copy=$('[data-copy]'), canvas=$('canvas');
    const project=()=>bindings.get(d)?.id?bindings.get(d):null;
    const automatic=$('[data-automatic]');
    const controller=new AbortController();
    const signal=controller.signal;
    let items=[],pending=false,conflict=['412','404'].includes(autosave.error?.message),deleting='';
    const px=item=>`${item.width} × ${item.height} px`;
    const dimensions=Math.max(1,Math.floor(Math.min(288,320*d.width/d.height)));
    paint(canvas,d,assets,dimensions);
    $('.dp-current h3').textContent=d.title.trim()||anonymous;
    const say=(text,error=false)=>{
      msg.textContent=text;msg.toggleAttribute('data-error',error);
    };
    const sync=()=>{
      const state=projectState(d);
      const label=state==='edited'?t('Canvis pendents','Unsaved changes'):
        state==='saved'?t('Al dia','Up to date'):t('Disseny actual','Current design');
      $('[data-state]').textContent=px(d)+' · '+label;
      save.textContent=project()?t('Desa els canvis','Save changes'):t('Desa al perfil','Save to profile');
      save.disabled=pending||state==='saved'||conflict;
      automatic.parentNode.hidden=state!=='saved'||conflict;
      automatic.disabled=pending;
      automatic.checked=autosave.enabled(project());
      copy.hidden=!project();
      copy.disabled=pending;
      grid.inert=pending;
      modal.setAttribute('aria-busy',String(pending));
    };
    async function run(status,job){
      if(pending)return;
      pending=true;say(status);sync();
      try{
        await job();
      }catch(e){
        if(signal.aborted)return;
        if(e.message==='412'||e.message==='404'){
          conflict=!!project();
          await list().catch(()=>{});
          say(t('Hi ha canvis en una altra finestra. Desa una còpia o torna a obrir el disseny.',
            'The project has changed elsewhere. Save a copy or reopen it.'),true);
        }else if(e.message==='507'){
          say(t('No queda espai al perfil. Descarrega un fitxer o esborra un disseny antic.',
            'Profile storage is full. Download a file or delete an old design.'),true);
        }else if(['413','file-limit','photo-size'].includes(e.message)){
          say(t('Redueix la mida de les fotos i torna-ho a provar.','Reduce photo sizes and try again.'),true);
        }else if(['400','422','design-format'].includes(e.message)){
          say(t('El format d’aquest disseny no és vàlid.','This design has an invalid format.'),true);
        }else{
          say(t('No hi ha connexió amb la galeria. Pots descarregar el disseny a l’Estudi.',
            'Cannot reach the gallery. You can download your design in the studio.'),true);
        }
      }finally{pending=false;sync();}
    }
    function render(){
      const term=search.value.trim().toLocaleLowerCase();
      const filtered=items.filter(item=>(item.title||anonymous).toLocaleLowerCase().includes(term));
      grid.replaceChildren();
      $('[data-empty]').hidden=!!filtered.length;
      $('[data-empty]').textContent=term?t('Cap disseny amb aquest nom.','No design with that name.'):
        t('Quan desis el primer disseny, apareixerà aquí.','Your first saved design will appear here.');
      for(const m of filtered){
        const card=document.createElement('div'), label=m.title.trim()||anonymous;
        card.className='dp-card';
        card.toggleAttribute('data-current',m.id===project()?.id);
        card.innerHTML=`<button data-open><span></span><strong></strong><small></small></button>
          <button data-delete>${window.gregalIcon?.('trash')||'×'}</button>
          <div data-confirm hidden><strong>${t('Esborres el disseny?','Delete design?')}</strong>
            <button data-remove>${t('Esborra','Delete')}</button>
            <button data-cancel>${t('Cancel·la','Cancel')}</button></div>`;
        const part=sel=>card.querySelector(sel);
        part('[data-open] strong').textContent=label;
        part('[data-open]').title=label;
        const pages=m.pages>1?' · '+m.pages+t(' pàgines',' pages'):'';
        part('small').textContent=px(m)+pages+' · '+new Date(m.updated).toLocaleDateString(document.documentElement.lang||'ca',{day:'numeric',month:'short'});
        if(m.preview){
          const image=new Image();image.alt='';image.src='data:image/jpeg;base64,'+m.preview;
          part('[data-open] span').append(image);
        }
        part('[data-open]').onclick=()=>run(t('Obrint…','Opening…'),async()=>{
          const res=await api(at(m.id),{signal});
          const doc=readDesign(await res.text());
          const pictures=await preparePhotos(doc,assets);
          if(signal.aborted)return;
          const tag=res.headers.get('etag')?.replaceAll('"','');
          bindings.set(doc,{id:m.id,revision:tag||m.revision,saved:doc});
          load(doc,pictures);
          modal.close();
        });
        const remove=part('[data-delete]'), confirm=part('[data-confirm]');
        remove.setAttribute('aria-label',t('Esborra ','Delete ')+label);
        const confirmMode=active=>{
          confirm.hidden=!active;part('[data-open]').inert=active;remove.hidden=active;
          if(active){deleting=m.id;part('[data-cancel]').focus();}
          else {deleting='';remove.focus();}
        };
        remove.onclick=()=>{if(deleting)grid.querySelector('[data-confirm]:not([hidden]) [data-cancel]')?.click();confirmMode(true);};
        part('[data-cancel]').onclick=()=>confirmMode(false);
        part('[data-remove]').onclick=()=>run(t('Esborrant…','Deleting…'),async()=>{
          await api(at(m.id),{method:'DELETE',headers:revision(m),signal});
          if(project()?.id===m.id){autosave.disable();project().id=null;conflict=false;changed();}
          deleting='';await list();say(t('Disseny esborrat del perfil.','Removed from profile.'));
        });
        grid.append(card);
      }
    }
    async function list(){
      const res=await api(url,{signal});
      const data=await res.json();
      items=data.projects;
      const used=(data.used/1048576).toLocaleString(document.documentElement.lang||'ca',{maximumFractionDigits:1});
      $('[data-space]').textContent=`${items.length} / ${data.max}  ·  ${used} / ${data.limit/1048576} MB`;
      search.hidden=items.length<5&&!search.value;
      deleting='';render();
    }
    function store(asCopy){
      return run(t('Desant…','Saving…'),async()=>{
        const link=asCopy?null:project();
        const item=await persist(d,link,canvas,signal);
        if(signal.aborted)return;
        autosave.disable();
        bindings.set(d,Object.assign(link||{},{id:item.id,revision:item.revision,saved:d}));
        conflict=false;search.value='';changed();
        await list();
        say(t('Desat al perfil.','Saved to your profile.'));
      });
    }
    automatic.onchange=()=>{
      if(automatic.checked)autosave.enable(project());else autosave.disable();
      sync();changed();
    };
    save.onclick=()=>store(false);
    copy.onclick=()=>store(true);
    search.oninput=render;
    $('[data-close]').onclick=()=>modal.close();
    modal.oncancel=e=>{
      if(deleting){e.preventDefault();grid.querySelector('[data-confirm]:not([hidden]) [data-cancel]')?.click();}
    };
    modal.onclose=()=>{controller.abort();modal.remove();};
    modal.showModal();
    run(t('Carregant la galeria…','Loading gallery…'),async()=>{
      await list();
      if(conflict)say(t('S’ha aturat el desament automàtic perquè una altra finestra ha canviat el projecte. Desa una còpia o torna’l a obrir.',
        'Autosave stopped because the project changed elsewhere. Save a copy or reopen it.'),true);
      else if(autosave.error)say(t('El darrer canvi no s’ha desat. Torna-ho a provar o descarrega el fitxer.',
        'The last change was not saved. Retry or download the file.'),true);
      else say('');
    });
  }
