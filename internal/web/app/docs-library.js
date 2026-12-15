// Opening the library never fetches individual documents or calls a model.
const pageSize=60;
const normalize=s=>String(s||'').trim().normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
const byDate=d=>Date.parse(d.removed||d.updated||d.updated_at||'')||0;
export function visibleFiles({items,folder,query,kind,sort,files},locale='ca'){
  const tokens=normalize(query).split(/\s+/).filter(Boolean);
  const alpha=new Intl.Collator(locale,{sensitivity:'base',numeric:true});
  return items.filter(d=>{
    const f=files[d.id]||{};
    if(kind&&kind!==(d.kind||'doc'))return false;
    if(folder==='star'&&!f.starred||folder==='none'&&f.folder)return false;
    if(!['all','star','none','bin'].includes(folder)&&f.folder!==folder)return false;
    const title=normalize(d.title);
    return tokens.every(v=>title.includes(v));
  }).sort((a,b)=>{
    const date=byDate(b)-byDate(a);
    const name=alpha.compare(a.title,b.title);
    return sort==='title'?name||date:sort==='old'?-date||name:date||name;
  });
}

export function openLibrary({pane,t,open,home,api,signal,project,ui,initial='all',startScope='mine'}){
  if(signal.aborted||document.querySelector('.gl-library[open]'))return;
  const {element:el,button,icon}=ui;
  const locale=t('ca-ES','en-GB');
  const shortDate=new Intl.DateTimeFormat(locale,{day:'numeric',month:'short',year:'numeric'});
  const fullDate=new Intl.DateTimeFormat(locale,{dateStyle:'long',timeStyle:'short'});
  const docKinds={doc:t('Document','Document'),sheet:t('Full de càlcul','Spreadsheet'),deck:t('Presentació','Presentation')};
  const names={all:t('Tots els fitxers','All files'),star:t('Preferits','Starred'),none:t('Sense carpeta','Unfiled'),bin:t('Paperera','Trash')};
  const selected=new Set();
  let items=[],trashed=[],catalog={revision:0,folders:[],files:{}},scope=project?startScope:'mine',folder=initial;
  let changed=false,opening=false,busy=false,loaded=false,limit=pageSize,dragging=null;
  const session=new AbortController();
  const stopped=()=>session.signal.aborted||signal.aborted;
  const dlg=el('dialog','gl-library');dlg.setAttribute('aria-labelledby','gl-title');
  const top=el('div','gl-top');
  const title=el('h2','',t('Biblioteca','Library'));title.id='gl-title';
  const close=button('close',t('Tanca la biblioteca','Close library'),()=>{if(!busy)dlg.close();});
  const refresh=button('retry',t('Actualitza la llista','Refresh list'),()=>run(load));
  const select=(label,choices,fn)=>{
    const x=el('select');x.setAttribute('aria-label',label);x.title=label;
    for(const [code,name] of choices)x.append(new Option(name,code));
    x.onchange=()=>{if(!busy)fn(x.value);};
    return x;
  };
  const where=select(t('Ubicació','Location'),[['mine',t('Els meus documents','My documents')],...(project?[['',project]]:[])],next=>{
    scope=next;folder='all';query.value='';filter.value='';run(load);
  });
  where.value=scope;
  const narrow=window.matchMedia('(max-width:525px)');
  const resizeScope=()=>{where.options[0].text=narrow.matches?t('Personal','Personal'):t('Els meus documents','My documents');};
  narrow.addEventListener('change',resizeScope,{signal:session.signal});resizeScope();
  top.append(title,where,refresh,close);
  const body=el('div','gl-box'),side=el('nav','gl-nav'),right=el('div','gl-contents');
  side.setAttribute('aria-label',t('Carpetes i filtres','Folders and filters'));
  const line=el('div','gl-tools'),filters=el('div','gl-filters'),query=el('input');
  query.type='search';query.placeholder=t('Cerca per títol…','Search by title…');
  query.setAttribute('aria-label',t('Cerca a la biblioteca','Search library'));
  const find=el('label','gl-find');find.append(icon('search'),query);
  const filter=select(t('Tipus de fitxer','File type'),[['',t('Tots els tipus','All types')],...Object.entries(docKinds)],()=>reset());
  const sort=select(t('Ordena','Sort'),[['new',t('Més recents','Newest first')],['title',t('Nom A–Z','Name A–Z')],['old',t('Més antics','Oldest first')]],()=>reset());
  filters.append(find,filter,sort);
  const message=el('div','gl-message');message.setAttribute('role','status');message.hidden=true;
  const rows=el('div','gl-rows');
  const foot=el('div','gl-foot');
  right.append(filters,line,message,rows,foot);
  body.append(side,right);dlg.append(top,body);pane.append(dlg);
  function show(text,error=false){
    message.hidden=!text;message.classList.toggle('gl-error',error);message.textContent=text;
  }
  async function request(route,data,method){
    const path='/api/docs'+route+(scope?(route.includes('?')?'&':'?')+'scope=mine':'');
    const r=await api(path,{method:method||(data?'POST':'GET'),signal:session.signal,
      ...(data?{headers:{'Content-Type':'application/json'},body:JSON.stringify(data)}:{})});
    if(r.status===409||r.status===404){
      const err=Error(t('La llista ha canviat en una altra finestra. Revisa-la i torna-ho a provar.','The list changed in another window. Review it and try again.'));
      err.stale=true;throw err;
    }
    if(!r.ok)throw Error(t('No s’ha pogut completar l’acció.','The action could not be completed.')+' (HTTP '+r.status+')');
    return await r.json();
  }
  async function run(fn){
    if(busy||stopped())return;
    const oldFocus=document.activeElement;
    busy=true;show('');
    dlg.setAttribute('aria-busy','true');body.inert=true;where.disabled=refresh.disabled=close.disabled=true;
    try{await fn();}
    catch(e){
      if(stopped())return;
      if(e.stale)await load().catch(()=>{});
      show(e.message,true);
      if(!loaded)rows.replaceChildren();
    }finally{
      busy=false;dlg.removeAttribute('aria-busy');body.inert=false;where.disabled=refresh.disabled=close.disabled=false;
      if(!stopped()&&dlg.open){
        if(oldFocus?.isConnected&&dlg.contains(oldFocus))oldFocus.focus({preventScroll:true});
        else query.focus({preventScroll:true});
      }
    }
  }
  async function load(){
    loaded=false;selected.clear();limit=pageSize;
    rows.replaceChildren(el('div','gl-empty',t('Carregant…','Loading…')));
    line.replaceChildren();side.replaceChildren();foot.replaceChildren();
    const [docs,info,bin]=await Promise.all([request(''),request('/library'),request('/trash')]);
    if(stopped())return;
    items=docs.items||[];catalog=info;trashed=bin.items||[];
    if(!names[folder]&&!catalog.folders.some(f=>f.id===folder))folder='all';
    loaded=true;paint();
  }
  const action=(glyph,label,fn)=>button(glyph,label,fn,label);
  function closeToDoc(d){
    if(busy||stopped())return;
    opening=true;dlg.close();open(d.id,scope,false,{studio:true});
  }
  const folders=()=>catalog.folders.slice().sort((a,b)=>a.name.localeCompare(b.name,locale,{numeric:true}));
  // A second native modal keeps keyboard focus and Escape in the current
  // confirmation. Files are never removed by deleting their folder.
  function prompt(title,submit,accept,{content,focus,danger=false,validate}={}){
    const modal=el('dialog','gd-files gl-prompt');
    const heading=el('h2','',title);heading.id='gl-prompt-title';
    modal.setAttribute('aria-labelledby',heading.id);
    const form=el('form'),buttons=el('div','gf-actions');
    const cancel=action(null,t('Cancel·la','Cancel'),()=>modal.close());
    const commit=action(null,submit,null);commit.type='submit';commit.classList.add('gd-primary');
    if(danger)commit.classList.add('gl-danger');
    buttons.append(cancel,commit);
    form.append(heading);if(content)form.append(content);
    const err=el('div','gl-error');err.setAttribute('role','alert');err.hidden=true;
    form.append(err,buttons);
    form.onsubmit=e=>{
      e.preventDefault();
      const reason=validate?.();
      if(reason){err.textContent=reason;err.hidden=false;return;}
      modal.close();run(accept);
    };
    modal.append(form);dlg.append(modal);
    modal.onclose=()=>modal.remove();
    modal.showModal();(focus||cancel).focus();
  }
  async function organize(op,extra,text){
    catalog=await request('/library',{op,base_revision:catalog.revision,...extra});
    if(!names[folder]&&!catalog.folders.some(f=>f.id===folder))folder='all';
    selected.clear();paint();if(text)show(text);
  }
  function star(ids,value){
    run(()=>organize('star',{ids,starred:value},value?t('Afegit als preferits','Added to favorites'):t('Tret dels preferits','Removed from favorites')));
  }
  function editFolder(current,ids=[]){
    const input=el('input');input.type='text';input.maxLength=72;input.value=current?.name||'';
    input.setAttribute('aria-label',t('Nom de la carpeta','Folder name'));
    input.placeholder=t('Nom de la carpeta','Folder name');
    const title=current?t('Canvia el nom de la carpeta','Rename folder'):t('Crea una carpeta','New folder');
    prompt(title,current?t('Desa','Save'):t('Crea','Create'),async()=>{
      await organize(current?'rename':'create',{name:input.value.trim(),...(current?{folder:current.id}:{ids})});
      if(!current){folder=catalog.folders.at(-1).id;reset(true);}
    },{content:input,focus:input,validate:()=>{
      const name=input.value.trim();
      if(!name)return t('Escriu un nom.','Enter a name.');
      if(catalog.folders.some(f=>f.id!==current?.id&&f.name.toLowerCase()===name.toLowerCase()))return t('Ja hi ha una carpeta amb aquest nom.','This folder already exists.');
    }});
    input.select();
  }
  function move(ids,target){
    run(()=>organize('move',{ids,folder:target},t('Canvis desats','Changes saved')));
  }
  function moveDialog(ids){
    const dest=select(t('Carpeta de destinació','Destination folder'),[['',names.none],...folders().map(f=>[f.id,f.name])],()=>{});
    const area=el('div','gl-move');
    const create=action('insert',t('Nova carpeta','New folder'),()=>{
      const current=area.closest('dialog');current.close();current.remove();
      editFolder(null,ids);
    });
    area.append(dest,create);
    prompt(t('Mou a una carpeta','Move to folder'),t('Mou','Move'),()=>organize('move',{folder:dest.value,ids},t('Canvis desats','Changes saved')),{content:area,focus:dest});
  }
  function trash(d){
    const body=el('p','gf-note',t(`«${d.title}» deixarà de sortir a la llista. El podràs recuperar des de la paperera.`,`“${d.title}” will leave the list. You can restore it from Trash.`));
    if(!scope)body.append(' '+t('Afecta tothom que utilitza el projecte.','This affects everyone using the project.'));
    prompt(t('Mou a la paperera?','Move to trash?'),t('Mou a la paperera','Move to trash'),async()=>{
      await request('/'+encodeURIComponent(d.id)+'?version='+d.version,null,'DELETE');
      changed=true;await load();show(t('Fitxer a la paperera','File moved to trash'));
    },{content:body,danger:true});
  }
  function restore(d){
    run(async()=>{
      await request('/trash',{key:d.key});
      changed=true;await load();
      show(t('S’ha recuperat el document.','Document restored.'));
      message.append(action('right',t('Obre','Open'),()=>closeToDoc(d)));
    });
  }
  function removeFolder(f){
    const text=t(`Si elimines «${f.name}», tots els fitxers es conservaran a «Sense carpeta».`,`Removing “${f.name}” keeps all the files under “Unfiled”.`);
    prompt(t('Elimina aquesta carpeta?','Remove this folder?'),t('Elimina','Remove'),async()=>{
      await organize('remove',{folder:f.id});reset(true);
    },{content:el('p','gf-note',text),danger:true});
  }
  function reset(clear){
    if(clear){query.value='';filter.value='';}
    selected.clear();limit=pageSize;rows.scrollTop=0;show('');paint();
  }
  function nav(){
    const count={all:items.length,star:0,bin:trashed.length,none:0};
    for(const d of items){
      const f=catalog.files[d.id]||{};
      if(f.starred)count.star++;
      const key=f.folder||'none';count[key]=(count[key]||0)+1;
    }
    function entry(id,label,glyph,tint){
      const b=action(glyph,label,()=>{
        folder=id;reset(true);
        Array.from(side.querySelectorAll('[data-folder]')).find(x=>x.dataset.folder===id)?.focus({preventScroll:true});
      });
      b.dataset.folder=id;
      b.setAttribute('aria-pressed',String(folder===id));
      b.append(el('small','',count[id]||0));
      // The visible count is also part of the button's spoken name.
      b.removeAttribute('aria-label');
      if(tint)b.classList.add('gl-tint-'+tint);
      if(!names[id]||id==='none'){
        b.ondragover=e=>{if(!dragging)return;e.preventDefault();e.dataTransfer.dropEffect='move';b.classList.add('gl-target');};
        b.ondragleave=()=>b.classList.remove('gl-target');
        b.ondrop=e=>{if(!dragging)return;e.preventDefault();move(dragging,id==='none'?'':id);dragging=null;};
      }
      return b;
    }
    const add=action('insert',t('Nova carpeta','New folder'),()=>editFolder(null,[...selected]));
    add.classList.add('gl-new');
    const tabs=el('div','gl-tabs');
    tabs.append(entry('all',names.all,'paper'),entry('star',names.star,'star'),entry('none',names.none,'blank'),entry('bin',names.bin,'delete'));
    const tree=el('div','gl-folders');
    const choices=folders();
    choices.forEach((f,i)=>tree.append(entry(f.id,f.name,'folder',1+i%4)));
    const choose=select(t('Carpetes','Folders'),[['',t('Carpetes','Folders')+' · '+choices.length],...choices.map(f=>[f.id,f.name+' · '+(count[f.id]||0)])],id=>{
      folder=id||'all';reset(true);side.querySelector('.gl-switch')?.focus();
    });
    choose.className='gl-switch';choose.value=names[folder]?'':folder;
    choose.disabled=!choices.length;
    side.replaceChildren(tabs,add,tree,choose,el('p','gl-private',t('Només tu veus les teves carpetes i els teus preferits.','Only you can see your folders and favorites.')));
  }
  function tools(list){
    const trashView=folder==='bin',current=catalog.folders.find(f=>f.id===folder);
    line.replaceChildren();
    if(!trashView&&list.length){
      const all=el('input');all.type='checkbox';
      all.setAttribute('aria-label',t('Selecciona els fitxers visibles','Select visible files'));
      const visible=list.slice(0,Math.min(limit,200));
      all.checked=visible.every(d=>selected.has(d.id));
      all.indeterminate=!all.checked&&selected.size>0;
      all.onchange=()=>{
        selected.clear();
        if(all.checked)visible.forEach(d=>selected.add(d.id));
        paint();
        line.querySelector('input')?.focus({preventScroll:true});
      };
      line.append(all);
    }
    const name=el('h3','',selected.size?t(`Selecció · ${selected.size}`,`Selected · ${selected.size}`):current?.name||names[folder]);
    name.title=name.textContent;line.append(name);
    if(selected.size){
      const ids=[...selected];
      const add=ids.some(id=>!catalog.files[id]?.starred);
      line.append(action('folder',t('Mou','Move'),()=>moveDialog(ids)),
        button('star',add?t('Afegeix als preferits','Add to favorites'):t('Treu dels preferits','Unstar'),()=>star(ids,add)),
        button('close',t('Desfés la selecció','Clear selection'),()=>{selected.clear();paint();}));
    }else if(current){
      line.append(button('rename',t('Canvia el nom de la carpeta','Rename folder'),()=>editFolder(current)),
        button('delete',t('Elimina la carpeta','Remove folder'),()=>removeFolder(current)));
    }
  }
  function file(d,bin,labels,list){
    const f=catalog.files[d.id]||{},name=d.title;
    const row=el('div','gl-file');
    const kind=d.kind||'doc';
    if(!bin){
      const check=el('input');check.type='checkbox';check.checked=selected.has(d.id);
      check.setAttribute('aria-label',t(`Selecciona ${name}`,`Select ${name}`));
      row.classList.toggle('gl-marked',check.checked);
      check.onchange=()=>{
        if(check.checked&&selected.size>=200){check.checked=false;show(t('Pots seleccionar fins a 200 fitxers.','Select up to 200 files.'),true);return;}
        if(check.checked)selected.add(d.id);else selected.delete(d.id);
        row.classList.toggle('gl-marked',check.checked);tools(list);
      };
      row.append(check);
      row.draggable=true;
      row.ondragstart=e=>{
        dragging=selected.has(d.id)?[...selected]:[d.id];
        e.dataTransfer.effectAllowed='move';e.dataTransfer.setData('application/x-gregal-docs','move');
      };
      row.ondragend=()=>{dragging=null;side.querySelectorAll('.gl-target').forEach(b=>b.classList.remove('gl-target'));};
    }
    const label=el(bin?'div':'button','gl-name');
    if(!bin){label.type='button';label.onclick=()=>closeToDoc(d);}
    const symbol=icon(({doc:'paper',sheet:'data',deck:'play'})[kind]||'paper');
    const tile=el('span','gl-symbol');tile.dataset.kind=kind;tile.append(symbol);
    const text=el('span','gl-text'),date=byDate(d),stamp=date?shortDate.format(date):'';
    const sub=[docKinds[kind],labels.get(f.folder),bin?stamp:''].filter(Boolean).join(' · ');
    text.append(el('strong','',name),el('small','',sub));label.title=name;label.append(tile,text);
    const when=el('time','',stamp);when.title=date?fullDate.format(date):'';
    row.append(label);
    if(bin){
      const back=action('undo',t('Recupera','Restore'),()=>restore(d));
      back.setAttribute('aria-label',t(`Recupera ${name}`,`Restore ${name}`));row.append(back);
    }else{
      const favorite=button('star',t(`Preferit · ${name}`,`Favorite · ${name}`),()=>star([d.id],!f.starred));
      favorite.setAttribute('aria-pressed',String(!!f.starred));favorite.classList.add('gl-star');
      const place=button('folder',t(`Mou ${name}`,`Move ${name}`),()=>moveDialog([d.id]));
      const remove=button('delete',t(`Mou ${name} a la paperera`,`Move ${name} to trash`),()=>trash(d));
      row.append(when,favorite,place,remove);
    }
    return row;
  }
  function paint(){
    if(!loaded||stopped())return;
    const bin=folder==='bin',labels=new Map(catalog.folders.map(f=>[f.id,f.name]));
    const list=visibleFiles({items:bin?trashed:items,folder,query:query.value,kind:filter.value,sort:sort.value,files:catalog.files},locale);
    const pos=side.scrollTop,first=rows.scrollTop,left=side.querySelector('.gl-folders')?.scrollLeft||0;
    nav();tools(list);
    side.scrollTop=pos;side.querySelector('.gl-folders').scrollLeft=left;
    rows.replaceChildren(...list.slice(0,limit).map(d=>file(d,bin,labels,list)));
    if(!list.length){
      const empty=el('div','gl-empty');
      empty.append(icon(bin?'delete':'folder'),el('strong','',query.value||filter.value?t('Cap resultat','No results'):bin?t('La paperera és buida','Trash is empty'):t('Encara no hi ha fitxers','No files here yet')));
      if(query.value||filter.value)empty.append(action('close',t('Esborra els filtres','Clear filters'),()=>reset(true)));
      else if(!names[folder])empty.append(action('back',names.all,()=>{folder='all';reset(true);}));
      rows.append(empty);
    }
    const shown=Math.min(list.length,limit);
    const total=t(`${shown} de ${list.length} fitxers`,`${shown} of ${list.length} files`);
    foot.replaceChildren(el('span','',total));
    if(shown<list.length)foot.append(action('down',t('Mostra’n més','Show more'),()=>{limit+=pageSize;paint();}));
    rows.scrollTop=first;
  }
  query.oninput=()=>reset();
  dlg.oncancel=e=>{if(busy)e.preventDefault();};
  dlg.onkeydown=e=>{
    if(e.key==='Escape'&&selected.size&&!dlg.querySelector('dialog[open]')){
      e.preventDefault();e.stopPropagation();selected.clear();paint();
    }
  };
  const dispose=()=>{session.abort();dlg.close();dlg.remove();};
  signal.addEventListener('abort',dispose,{once:true});
  dlg.onclose=e=>{
    if(e.target!==dlg)return;
    signal.removeEventListener('abort',dispose);dispose();
    if(changed&&!opening&&!signal.aborted)home();
  };
  dlg.showModal();run(load);
}
