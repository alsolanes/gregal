// Account-scoped snapshots. Summaries live only as long as this view and
// instructions are fetched by revision only when somebody opens a skill.
'use strict';
window.gregalWindLibrary=function({content,t,el,btn,dialog,face,call,fail,normalize,importSkills,filter,onFilter,reload,refreshWinds}){
 const libraryApi='/api/winds/library';
 const libraryKind=k=>k==='active'?t('Actiu','Active'):k==='version'?t('Còpia prèvia','Earlier copy'):t('Arxivat','Archived');
 const libraryChanged=()=>new Error(t('La informació ha canviat. Torna a obrir la fitxa.','The information changed. Reopen this entry.'));
 function libraryCaption(i){
  const n=i.skillCount??i.skills?.length??0;
  const date=i.kind!=='active'&&i.kind!=='recovered'&&Date.parse(i.created)?new Date(i.created).toLocaleString(t('ca','en'),{dateStyle:'medium',timeStyle:'short'}):'';
  return [libraryKind(i.kind),date,i.memory||i.hasMemory?t('Memòria','Memory'):'',i.knowledge||i.hasKnowledge?t('Coneixement','Knowledge'):'',n?n+(n===1?' skill':' skills'):''].filter(Boolean).join(' · ');
 }
 async function library(){
  const bar=el('div','vw-library-bar'),list=el('div','vw-library-list');
  const tabs=el('div','vw-tabs'),search=el('input','vw-search'),line=el('div','vw-library-find');
  search.type='search';search.maxLength=128;search.placeholder=t('Cerca per nom o ofici','Search by name or role');search.setAttribute('aria-label',search.placeholder);
  const scope=[['all','Tot','All'],['active','Actius','Active'],['archived','Arxivats','Archived'],['version','Còpies','Copies']];
  for(const [id,ca,en] of scope){
   const b=btn(t(ca,en),()=>{filter=id;onFilter(id);draw();});
   b.dataset.kind=id;tabs.append(b);
  }
  let items=[],matches=null,epoch=0;
  const deep=btn(t('Cerca al contingut','Search contents'),async()=>{
   const query=search.value.trim();
   if(!query||deep.disabled||deep.hidden)return;
   const turn=++epoch;
   deep.disabled=true;
   try{
    const data=await call(libraryApi,'POST',{action:'search',query});
    if(turn!==epoch||!list.isConnected)return;
    matches=new Set(data.matches);draw();
   }catch(e){if(turn===epoch&&list.isConnected)fail(e);}
   finally{if(turn===epoch)deep.disabled=false;}
  });
  const result=el('p','vw-muted');result.setAttribute('role','status');
  const heading=content.querySelector('.vw-heading');
  heading.classList.add('vw-library-heading');
  heading.append(btn(t('Importa skills','Import skills'),importSkills));
  bar.append(tabs);line.append(search,deep);
  const receipt=el('section','vw-library-receipt');receipt.setAttribute('role','status');receipt.hidden=true;
  deep.hidden=true;content.append(receipt,bar,line,result,list);
  function transferred(rows,dest,restored){
   if(!list.isConnected)return;
   epoch++;matches=null;deep.disabled=false;items=rows;draw();
   const title=restored?t('Vent recuperat','Wind restored'):t('Informació comprovada','Information verified');
   const copy=el('span'),open=btn(t('Obre la fitxa','Open record'),()=>libraryCard(dest,items,transferred));
   copy.append(el('strong','',title),el('span','vw-muted',dest.wind.name+' · '+libraryCaption(dest)));
   receipt.replaceChildren(face(dest.wind,null,42),copy,open);
   receipt.hidden=false;open.focus();
   if(restored)refreshWinds();
  }
  result.textContent=t('Obrint la biblioteca…','Opening the library…');
  function draw(){
   for(const b of tabs.children){b.dataset.selected=String(filter===b.dataset.kind);b.setAttribute('aria-pressed',b.dataset.selected);}
   const term=normalize(search.value.trim());
   deep.hidden=!term||matches!==null||!items.some(i=>i.compact);
   const visible=items.filter(i=>{
    const kind=i.kind==='recovered'?'archived':i.kind;
    if(filter!=='all'&&kind!==filter)return false;
    return !term||matches?.has(i.id)||normalize([i.wind.name,i.wind.role,i.memory,i.knowledge].filter(Boolean).join(' ')).includes(term);
   });
   list.replaceChildren();
   result.textContent=!visible.length?(term?t('No hi ha coincidències.','No matches.'):t('No hi ha cap fitxa en aquesta secció.','No entries in this section.')):matches?t('Resultats per nom, ofici, memòria i coneixement','Results by name, role, memory and knowledge'):'';
   for(const item of visible){
    const row=btn('',()=>libraryCard(item,items,transferred),'vw-library-row'),copy=el('span');
    copy.append(el('strong','',item.wind.name),el('span','vw-muted',libraryCaption(item)));
    row.append(face(item.wind,null,44),copy,el('span','vw-library-go','›'));list.append(row);
   }
  }
  search.oninput=()=>{epoch++;matches=null;deep.disabled=false;draw();};
  try{
   const data=await call(libraryApi+'?compact=1');if(!list.isConnected)return;
   items=data.items||[];draw();
  }catch(e){if(list.isConnected){result.textContent=t('No s’ha pogut obrir la biblioteca.','Library unavailable.');list.append(btn(t('Torna-ho a provar','Try again'),reload));}}
 }
 const detailPath=summary=>libraryApi+'?compact=1&item='+encodeURIComponent(summary.id);
 async function detail(summary){
  if(!summary.compact)return summary;
  const rows=(await call(detailPath(summary))).items,item=rows?.[0];
  if(rows?.length!==1||!item?.compact||item.id!==summary.id||item.wind?.id!==summary.wind.id||item.kind!==summary.kind||
    !item.revision||item.wind.created!==summary.wind.created||item.skillCount!==(item.skillKeys||[]).length||
    item.skillCount!==(item.skills||[]).length||item.skillKeys?.some(k=>!k))throw libraryChanged();
  return item;
 }
 async function libraryCard(summary,items,transferred){
  const d=dialog(summary.wind.name),body=el('div','vw-library-body'),message=el('p','vw-muted',t('Carregant…','Loading…'));
  message.setAttribute('role','status');d.classList.add('vw-library-card');d.append(body,message);
  const path=detailPath(summary);
  try{
   const item=await detail(summary);
   if(!d.open)return;
   message.textContent='';message.hidden=true;
   const facts=el('div','vw-library-facts');
   facts.append(face(item.wind,null,42),el('span','vw-muted',libraryCaption(item)));body.append(facts);
   const docs=item.skills||[];
   const group=(title,text)=>{
    if(!text)return;
    const block=el('details','vw-library-block');
    block.append(el('summary','',title),el('pre','vw-library-text',text));body.append(block);
   };
   group(t('Personalitat','Personality'),item.wind.persona);
   group(t('Memòria','Memory'),item.memory);group(t('Coneixement','Knowledge'),item.knowledge);
   if(docs.length)librarySkills(body,item,path);
   if(body.children.length===1)body.append(el('p','vw-muted',t('Encara no hi ha contingut.','No content yet.')));
   const actions=el('div','vw-dialog-foot'),active=items.filter(i=>i.kind==='active');
   const targets=active.filter(i=>i.wind.id!==item.wind.id);
   actions.append(btn(t('Exporta','Export'),()=>exportItem(item)));
   if(targets.length&&(item.memory?.trim()||item.knowledge?.trim()||docs.length))actions.append(btn(t('Assigna…','Assign…'),()=>libraryTransfer(d,item,targets,transferred)));
   if(['archived','recovered'].includes(item.kind)&&targets.length===active.length)actions.append(btn(t('Recupera…','Restore…'),()=>libraryTransfer(d,item,[],transferred),'vw-primary'));
   d.append(actions);
  }catch(e){message.hidden=false;message.textContent=t('No s’ha pogut llegir aquesta versió. Actualitza la biblioteca.','Could not read this version. Refresh the library.');}
 }
 function librarySkills(body,item,path){
  const list=el('div','vw-library-skills'),find=el('input','vw-search');
  find.placeholder=t('Cerca una skill','Find a skill');find.setAttribute('aria-label',find.placeholder);find.type='search';
  body.append(el('h3','','Skills · '+item.skills.length));if(item.skills.length>5)body.append(find);body.append(list);
  let page=0,turn=0;
  const rows=item.skills.map((sk,i)=>({sk,key:item.skillKeys?.[i]}));
  function draw(){
   const term=normalize(find.value.trim()),shown=rows.filter(({sk})=>normalize([sk.Titol,sk.Descripcio,sk.Nom].join(' ')).includes(term));
   turn++;list.replaceChildren();
   for(const {sk,key} of shown.slice(0,20*(page+1))){
    const title=sk.Titol||sk.Nom;
    const open=btn('',async()=>{
     if(open.disabled)return;
     const id=++turn;open.disabled=true;
     try{
      if(item.compact&&!key)throw libraryChanged();
      const data=item.compact?await call(path+'&name='+encodeURIComponent(sk.Nom)+'&skill='+encodeURIComponent(key)):{text:sk.Cos};
      if(!open.isConnected||id!==turn)return;
      if((item.compact&&(data.item!==item.id||data.skill!==key))||typeof data.text!=='string')throw libraryChanged();
      const reader=dialog(title);reader.classList.add('vw-shelf-reader');
      const text=el('pre','vw-library-text',data.text);text.tabIndex=0;
      reader.append(el('p','vw-muted',sk.Descripcio),text);text.focus();
     }catch(e){if(open.isConnected&&id===turn)throw libraryChanged();}
     finally{open.disabled=false;}
    },'vw-library-skill');
    open.append(el('strong','',title),el('span','vw-muted',sk.Descripcio||sk.Nom));list.append(open);
   }
   if(!shown.length)list.append(el('p','vw-muted',t('No hi ha coincidències.','No matches.')));
   if(shown.length>list.children.length)list.append(btn(t('Mostra’n més','Show more'),()=>{page++;draw();}));
  }
  find.oninput=()=>{page=0;draw();};draw();
 }
 // Verify the identity and the selected information in a fresh read. Never
 // replay a write to find out whether a previous response reached the client.
 async function confirmTransfer(source,dest,req){
  const restore=req.action==='restore',expected=restore?source:dest;
  const rows=(await call(libraryApi+'?compact=1')).items;
  const active=rows.filter(i=>i.kind==='active'&&i.wind.id===expected.wind.id);
  if(active.length!==1||expected.wind.created&&expected.wind.created!==active[0].wind.created)throw libraryChanged();
  const got=await detail(active[0]);
  if(restore&&got.wind.name!==source.wind.name)throw libraryChanged();
  for(const field of ['memory','knowledge']){
   const text=source[field]?.trim();
   if((restore||req[field])&&text&&!got[field]?.includes(text))throw libraryChanged();
  }
  if(restore||req.knowledge){
   const key=(i,n)=>i.compact?i.skillKeys[n]:JSON.stringify([i.skills[n].Titol,i.skills[n].Descripcio,i.skills[n].Cos]);
   const actual=new Map((got.skills||[]).map((sk,n)=>[sk.Nom,key(got,n)]));
   if(source.skills?.some((sk,n)=>actual.get(sk.Nom)!==key(source,n)))throw libraryChanged();
  }
  return {rows,record:active[0]};
 }
 function libraryTransfer(parent,item,targets,transferred){
  const restore=!targets.length,action=restore?'restore':'assign';
  const d=dialog(restore?t('Recupera el vent','Restore wind'):t('Assigna informació','Assign information'));
  d.classList.add('vw-library-transfer');
  d.append(el('strong','vw-library-source',item.wind.name));
  d.append(el('p','vw-muted',restore?t('Es recuperarà aquest vent amb la seva memòria, coneixement i skills.','This restores the wind with its memory, knowledge and skills.'):t('Se’n desa una còpia prèvia. Si hi ha conflictes, no se sobreescriu cap document.','A copy is saved first. Conflicting documents will not be overwritten.')));
  const select=el('select'),checks={},message=el('p','vw-error');
  message.setAttribute('role','alert');message.hidden=true;
  const cancel=btn(t('Cancel·la','Cancel'),()=>d.close()),ok=btn(restore?t('Recupera','Restore'):t('Assigna','Assign'),submit,'vw-primary');
  let pending=false,checking=false;
  if(!restore){
   select.setAttribute('aria-label',t('Vent de destí','Destination wind'));
   select.append(new Option(t('Tria un vent','Choose a wind'),''));
   for(const i of targets)select.append(new Option(i.wind.name+(i.wind.role?' · '+i.wind.role:''),i.wind.id));
   select.value='';d.append(select);
   const ready=()=>{ok.disabled=!select.value||!Object.values(checks).some(box=>box.checked);};
   select.onchange=ready;
   for(const [key,label]of [['memory',t('Memòria','Memory')],['knowledge',t('Coneixement i skills','Knowledge and skills')]]){
    if(!item[key]?.trim()&&!(key==='knowledge'&&item.skills?.length))continue;
    const row=el('label','vw-check'),box=el('input');box.type='checkbox';box.checked=false;checks[key]=box;
    box.onchange=ready;
    row.append(box,el('span','',label));d.append(row);
   }
   ready();
  }
  const foot=el('div','vw-dialog-foot');foot.append(cancel,ok);d.append(message,foot);
  d.dismiss=()=>{if(!pending)d.close();};d.addEventListener('cancel',e=>{if(pending)e.preventDefault();});
  async function submit(){
   if(pending||ok.disabled||!d.open)return;
   const dest=targets.find(i=>i.wind.id===select.value);
   if(!restore&&(!dest||!Object.values(checks).some(box=>box.checked)))return;
   const req={action,source:item.id,review:item.revision};
   if(dest)Object.assign(req,{target:dest.wind.id,memory:!!checks.memory?.checked,knowledge:!!checks.knowledge?.checked});
   if(dest?.compact)req.targetCreated=dest.wind.created??'';
   const controls=[ok,cancel,select,...Object.values(checks)];
   pending=true;message.hidden=true;for(const c of controls)c.disabled=true;
   const submitLabel=ok.textContent;
   ok.textContent=t('Comprovant…','Checking…');
   if(!checking){
    try{
     if(!(await call(libraryApi,'POST',req)).ok)throw new Error();
    }catch(e){
     if(e.status>=400&&e.status<500){
      pending=false;for(const c of controls)c.disabled=false;
      ok.textContent=submitLabel;message.hidden=false;
      message.textContent=e.message.includes('library_changed')?libraryChanged().message:
       e.message.includes('knowledge conflict')?t('Hi ha dues skills diferents amb el mateix nom. Canvia el nom d’una abans de copiar-la.','Two different skills have the same name. Rename one before copying it.'):
       t('No es pot fer aquest canvi. Revisa les dades i els permisos.','This change was rejected. Check your information and permissions.');
      return;
     }
     // The server might have completed the operation before the link failed.
    }
    checking=true;
   }
   let verified;
   try{verified=await confirmTransfer(item,dest,req);}
   catch{
    pending=false;cancel.disabled=ok.disabled=false;
    ok.textContent=t('Comprova','Check again');cancel.textContent=t('Tanca','Close');
    message.hidden=false;message.textContent=t('No he pogut comprovar el resultat. Pots tornar-lo a consultar sense repetir el canvi.','Could not verify the result. You can check again without repeating the change.');
    return;
   }
   if(!d.open)return;
   d.close();parent.close();
   transferred(verified.rows,verified.record,restore);
  }
 }
 async function exportItem(item){const response=await window.api(libraryApi+'?export='+encodeURIComponent(item.id));if(!response.ok)throw new Error(t('No s’ha pogut exportar','Export failed'));const url=URL.createObjectURL(await response.blob()),link=el('a');link.href=url;link.download='wind-information.json';link.click();setTimeout(()=>URL.revokeObjectURL(url),1000);}
 return library();
};
