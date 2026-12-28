// One shared crew, two complementary contexts: conversation and project work.
(function(root){
 'use strict';
 const $=id=>document.getElementById(id), ca=()=>document.documentElement.lang==='ca', t=(a,b)=>{const v=ca()?a:b;return window.gregalCollective?window.gregalCollective.apply(v):v;};
 const state={asks:[],winds:[],squads:[],chats:[],tasks:[],projects:[],workspace:'',view:'home',squad:'daily',active:null,history:[],working:false,draft:'',photos:[],snapshot:null,events:[],library:[],filter:'all',meta:null};
 let mounted=false, threadsOpen=false, page, nav, content, messages, asksBox=null, crewBox=null, composer, input, status, loadVersion=0, soloTimer=0, pendingTimer=0, pendingTick=0, revealTimer=0, flyFrom=null, encStrip=null;
 // Torns en marxa d'aquest client, un per fil: fil → {thread,key,pending,turn}. El servidor en porta un per vent
 // (converses a soles, «wind:<id>») o per conversa en grup («rotllana:<id>»), i un torn nou amb la mateixa clau
 // atura el vell (winds_cancel.go). Abans n'hi havia un de sol (state.busy): mentre un vent responia, cap altre
 // fil no podia enviar res. `pending` és el que es pinta («Treballant…»); `turn`, el torn que aquest client fa
 // córrer i pot aturar (un torn represo o un vent convidat només es miren: key buida, sense turn).
 const turns=new Map();
 // «Copia» dels blocs de codi d'una resposta d'un vent: el clic només s'escoltava
 // dins del xat de Codi (#main), i aquí el botó no feia res.
 if(typeof document!=='undefined'&&document.addEventListener)document.addEventListener('click',async e=>{const b=e.target?.closest?.('.copybtn');if(!b||b.closest('#main')||!b.closest('.vw-message-text,.vw-result-text,.vw-work,.vw-page,.vw-content'))return;const code=b.closest('.codeblock')?.querySelector('code');if(!code)return;const tr=k=>(root.gregalT&&root.gregalT(k))||(k==='md.copied'?t('Copiat','Copied'):t('Copia','Copy'));try{await navigator.clipboard.writeText(code.innerText);b.textContent=tr('md.copied');}catch(_){b.textContent=t('No s’ha pogut copiar','Couldn’t copy');}setTimeout(()=>{b.textContent=tr('md.copy');},1300);});
 const el=(tag,cls,text)=>{const n=document.createElement(tag);if(cls)n.className=cls;if(text!==undefined)n.textContent=text;return n;};
 const accent=()=>{const v=getComputedStyle(document.documentElement).getPropertyValue('--accent').trim();return /^#[0-9a-f]{6}$/i.test(v)?v:'#8193FF';};
 const btn=(label,action,cls='vw-button')=>{const n=el('button',cls,label);n.type='button';n.onclick=()=>Promise.resolve().then(action).catch(fail);return n;};
 async function call(url,method='GET',body){const r=await root.api(url,{method,...(body===undefined?{}:{headers:{'Content-Type':'application/json'},body:JSON.stringify(body)})});if(!r.ok){const raw=await r.text();let msg='';try{msg=JSON.parse(raw).error;}catch{/* plain text */}throw new Error(msg||raw);}return r.json();}
 function fail(error){let target=document.querySelector('.vw-dialog[open] .vw-error');const modal=document.querySelector('.vw-dialog[open]');if(modal&&!target){target=el('p','vw-error');modal.append(target);}target=target||status;if(target){target.textContent=t('No s’ha pogut completar: ','Could not complete: ')+error.message;target.setAttribute('role','alert');}}
 // size: the CSS pixel size of faces drawn under 28 px, for the packs' small variant.
 const face=(w,work,size)=>root.gregalWinds.face(w||{name:work?.name,color:accent(),style:'psn'},false,work&&root.gregalWinds.moodOf(work),size);
 // On es presenta un vent, la figura sencera amb l'eina del seu ofici; `ground` hi posa el terra.
 const figure=(w,ground)=>root.gregalWinds.face(w||{color:accent(),style:'psn'},ground?true:'figure');
 // 168: un vent amb una pregunta o un permís pendents fa cara d'espera allà on surt (l'inici, la llista de vents, la
 // capçalera d'un grup), no només al seu xat; respost o caducat, torna a la d'abans.
 const waitMood=w=>state.asks.some(a=>a.wind===w.id)?'waiting':root.gregalWinds.hasNews?.(w.id)?'news':'idle';
 function paintWaiting(){if(!page)return;const faces=[...page.querySelectorAll('.vw-start-face'),...page.querySelectorAll('.vw-member')].map(n=>n.firstChild).concat([...page.querySelectorAll('.vw-owner-faces')].flatMap(n=>[...n.children]));
  for(const f of faces){const w=state.winds.find(x=>x.id===f?.getAttribute('data-wind'));if(w&&f.getAttribute('data-mood')!==waitMood(w))(root.gregalCharacters||root.gregalWinds).mood(f,waitMood(w));}}
 // 113: on un vent es veu gran, el de plastilina (characters.js) en comptes de la cara dibuixada, que en queda de recanvi.
 const clay=(w,svg)=>root.gregalCharacters?root.gregalCharacters.play(svg,w):svg;
 const folder=()=>{const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');svg.setAttribute('viewBox','0 0 24 24');svg.setAttribute('class','vw-folder');svg.setAttribute('aria-hidden','true');const p=document.createElementNS(svg.namespaceURI,'path');p.setAttribute('d','M3 6a2 2 0 0 1 2-2h5l2 3h7a2 2 0 0 1 2 2v10H3Z');p.setAttribute('fill','none');p.setAttribute('stroke','currentColor');p.setAttribute('stroke-width','1.6');svg.append(p);return svg;};
 // Icones: el joc de traç de shell-icons.js (window.gregalIcon), igual que a Codi;
 // les que aquell joc no té van aquí amb el mateix traç i graella. Res de glifs de text.
 const ownIcons={agentImport:'M12 3v12m-5-5 5 5 5-5M4 15v4a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2v-4',clip:'M21 11.5l-8.5 8.5a5 5 0 0 1-7-7L14 4.5a3.3 3.3 0 0 1 4.7 4.7l-8.5 8.5a1.7 1.7 0 0 1-2.4-2.4L15.5 7.5',person:'M12 4a4 4 0 1 0 0 8 4 4 0 0 0 0-8 M4.5 20a7.5 7.5 0 0 1 15 0',sidePane:'M4 5h16v14H4z M15 5v14',computer:'M3 5h18v11H3z M8 20h8 M12 16v4',clock:'M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18 M12 7v5l3 2',thumbUp:'M7 10v10H4V10z M7 10l4-7a2 2 0 0 1 3 2l-1 4h5a2 2 0 0 1 2 2.3l-1.2 7A2 2 0 0 1 16.8 20H7',thumbDown:'M17 14V4h3v10z M17 14l-4 7a2 2 0 0 1-3-2l1-4H6a2 2 0 0 1-2-2.3l1.2-7A2 2 0 0 1 7.2 4H17',tune:'M4 6h10 M18 6h2 M4 12h4 M12 12h8 M4 18h12 M20 18h0 M14 4v4 M8 10v4 M16 16v4',plus:'M12 5v14 M5 12h14',close:'M7 7l10 10 M17 7L7 17',menu:'M4 5h16v14H4z M9 5v14',star:'M12 3.8l2.5 5.1 5.6.8-4 3.9.9 5.6-5-2.6-5 2.6.9-5.6-4-3.9 5.6-.8z',back:'M19 12H5 M11 6l-6 6 6 6',arrow:'M5 12h14 M13 6l6 6-6 6',open:'M8 16 16 8 M9.5 8H16v6.5',bell:'M6 16v-5a6 6 0 0 1 12 0v5l1.5 2h-15z M10 20.5h4',chat:'M4 5h16v11H10l-5 4v-4H4z',work:'M4 8h16v11H4z M9 8V5h6v3 M4 13h16',sun:'M12 8a4 4 0 1 0 0 8 4 4 0 0 0 0-8 M12 2v2 M12 20v2 M4.9 4.9l1.4 1.4 M17.7 17.7l1.4 1.4 M2 12h2 M20 12h2 M4.9 19.1l1.4-1.4 M17.7 6.3l1.4-1.4',sparkles:'M12 3l1.8 4.7L18.5 9.5l-4.7 1.8L12 16l-1.8-4.7L5.5 9.5l4.7-1.8z M19 15l.8 2.2L22 18l-2.2.8L19 21l-.8-2.2L16 18l2.2-.8z',calendar:'M4 6h16v14H4z M4 10h16 M8 3v4 M16 3v4',pin:'M9 3h6 M10 3v6l-3 4h10l-3-4V3 M12 13v8',lock:'M6 11h12v9H6z M8 11V8a4 4 0 0 1 8 0v3',eyeOff:'M3 3l18 18 M10.6 6.1A10 10 0 0 1 12 6c5 0 9 6 9 6a17 17 0 0 1-3.2 3.7 M6.6 7.6C4.4 9.1 3 12 3 12s4 6 9 6a8.7 8.7 0 0 0 4-1 M9.9 9.9a3 3 0 0 0 4.2 4.2',notebook:'M6 3h12v18H6z M9 3v18 M12 8h3',tasks:'M5 12l3 3 6-6 M4 4h16v16H4z',mapPin:'M12 21s-6-5.5-6-11a6 6 0 0 1 12 0c0 5.5-6 11-6 11z M12 8a2 2 0 1 0 0 4 2 2 0 0 0 0-4'};
 function icon(name){const s=el('span','vw-ic');s.setAttribute('aria-hidden','true');const html=root.gregalIcon?.(name);if(html)s.innerHTML=html;else if(ownIcons[name])s.innerHTML='<svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="'+ownIcons[name]+'"/></svg>';return s;}
 // Botó amb icona i text: el text continua sent el nom accessible.
 const iconBtn=(name,label,action,cls)=>{const b=btn('',action,cls);b.append(icon(name),el('span','',label));return b;};
 // Botó només amb icona: el nom va a aria-label i al títol.
 // El navegador de l'agent (agent-browser.js, només a l'escriptori): obrir-lo
 // i tancar-lo des de dalt, també després d'haver-lo tancat amb la ✕.
 function browserToggle(){const ab=root.gregalAgentBrowser;if(!ab)return null;const b=iconOnly('navegador',t("Obre el navegador","Open the browser"),()=>ab.toggle(),'vw-browser-toggle');b.dataset.agentBrowserToggle='';queueMicrotask(()=>ab.sync());return b;}
 const iconOnly=(name,label,action,cls)=>{const b=btn('',action,cls);b.append(icon(name));b.setAttribute('aria-label',label);b.title=label;return b;};
 // 128: el menú «⋯» del capçal del xat: [icona, nom, acció]. Es tanca en triar, amb Esc o fent clic fora;
 // les fletxes hi passen d'una entrada a l'altra.
 function moreMenu(items){
  const box=el('div','vw-more'),list=el('div','vw-more-list');list.setAttribute('role','menu');list.hidden=true;
  const toggle=iconOnly('moreBtn',t('Més opcions','More options'),()=>show(list.hidden),'vw-more-btn');toggle.setAttribute('aria-haspopup','menu');toggle.setAttribute('aria-expanded','false');
  // Un render amb el menú obert el treu de la pàgina: els escoltadors marxen amb ell, sense empassar-se cap tecla.
  const away=e=>{if(!box.isConnected||e.target.closest?.('.vw-more')!==box)show(false);},esc=e=>{if(e.key!=='Escape')return;if(!box.isConnected){show(false);return;}e.stopPropagation();show(false);toggle.focus();};
  function show(open){list.hidden=!open;toggle.setAttribute('aria-expanded',String(open));
   if(open){document.addEventListener('click',away,true);document.addEventListener('keydown',esc,true);list.firstChild?.focus();}
   else{document.removeEventListener('click',away,true);document.removeEventListener('keydown',esc,true);}}
  for(const [ic,label,action]of items){const b=btn('',()=>{show(false);return action();},'vw-more-item');b.setAttribute('role','menuitem');b.append(icon(ic),el('span','',label));list.append(b);}
  list.addEventListener('keydown',e=>{if(e.key!=='ArrowDown'&&e.key!=='ArrowUp')return;e.preventDefault();const all=[...list.children],i=all.indexOf(document.activeElement),down=e.key==='ArrowDown';all[i<0?(down?0:all.length-1):(i+(down?1:all.length-1))%all.length].focus();});
  box.append(toggle,list);return box;}
 // Fila que obre una conversa o una feina: el text i una fletxa d'icona.
 const linkRow=(label,action)=>{const b=btn('',action,'vw-recent');b.append(el('span','',label),icon('open'));return b;};
 const squadName=id=>{const s=state.squads.find(s=>s.id===id);return s?(ca()?s.ca:s.en):t('Els teus vents','Your winds');};
 const crew=()=>state.winds.filter(w=>w.squad===state.squad);
 // Eines accessibles des de la secció Espai de treball.
 const SETTINGS_VIEWS=['library','wiki','memoria'];
 // Etiquetes curtes: a 375 px cada pestanya té uns 54 px («Playground» sortia «Playgro…»; la barra lateral el diu sencer).
 // Pàgines que ja es diuen al menú i al seu títol: la capçalera no hi torna a posar el nom.
 const NAMED_BY_PAGE=['home','today','tasks','fes','saved','notes','crew','activitat','automatitzacions','publicacions'];
 const MOBILE_NAV=[['home','Inici','Home'],['today','Avui','Today'],['tasks','Feina','Work'],['saved','Desat','Saved'],['pati','El pati','Play'],['crew','Vents','Winds']];
 // Group replies are stored as "Name: text" for the model's context; the face and name already say who speaks.
 const withoutSpeaker=(text,name)=>{let out=String(text||'');const prefix=String(name||'').trim().toLowerCase()+':';if(prefix.length<2)return out;while(out.slice(0,prefix.length).toLowerCase()===prefix)out=out.slice(prefix.length).trimStart();return out;};
 const roleName=w=>{const specialist=state.squads.find(s=>s.id===w.squad)?.members?.find(m=>m.key===w.specialty);return specialist?(ca()?specialist.ca:specialist.en):w.role||'';};
 // L'ofici al costat del nom: una pastilla del color del vent amb la icona del
 // seu kit (la `.tag` de mockups/vents-layout.html). Sense rol no n'hi ha; és
 // una llista perquè es pugui escampar dins d'append().
 // Els vents de sempre: Gregal i els que has fet servir fa menys (converses a
 // soles i grups); si n'hi ha menys, els de l'equip actiu i després la resta.
 // La barra lateral i la portada en mostren uns quants; la resta, a «Tots els vents».
 function usualWinds(max){
  const byId=id=>state.winds.find(w=>w.id===id),out=[];
  const add=w=>{if(w&&!out.includes(w)&&out.length<max)out.push(w);};
  add(byId('gregal'));
  for(const th of state.solo||[])add(byId(th.wind));
  for(const c of state.chats||[])for(const id of c.members||[])add(byId(id));
  for(const w of crew())add(w);
  for(const w of state.winds)add(w);
  return out;
 }
 const tag=w=>{const role=roleName(w);if(!role)return [];const n=el('span','vw-tag');n.style.setProperty('--c',w.color);const ic=kitIcon(w.kit);if(ic)n.append(ic);n.append(el('span','',role));return [n];};
 function heading(title,copy){const h=el('div','vw-heading');h.append(el('h1','',title));if(copy)h.append(el('p','',copy));content.append(h);}
 function section(title,action){const h=el('div','vw-section-label');h.append(el('span','',title));if(action)h.append(action);nav.append(h);}
 function route(view,active=null){
  if(view==='settings'){closeDrawer();root.gregalPanels?.prefs?.obre();return;}
  if(state.preparing)return;state.chatEpoch=(state.chatEpoch||0)+1;if(state.active?.id&&active?.id!==state.active.id)state.pickedModel='';state.draft=input?.value??state.draft;state.view=view;state.active=active;state.history=[];state.failed=null;if(view!=='task'&&view!=='chat'&&root.gregalPreview?.getState().open)$('previewClose')?.click();render();if(view==='tasks')refreshWorkBoard();}
 const draftKey='gregal_vents_draft';
 let pendingChatDraft=null;
 function restoreInitialDraft(){
  if(location.hash)return;
  let saved;try{saved=JSON.parse(sessionStorage.getItem(draftKey));}catch{}
  if(!saved||typeof saved.draft!=='string')return;
  // Voice and preference events may paint an editable composer before the first
  // server reply. Restore home text once, before that can happen.
  if(saved.chat||saved.wind)pendingChatDraft=saved;
  else {state.draft=saved.draft;state.homeRecipient=saved.recipient;}
 }
 function saveDraft(){
  // Leaving during a slow chat lookup must not overwrite its text with an
  // empty home composer or display it in a different conversation.
  if(pendingChatDraft)return;
  try{sessionStorage.setItem(draftKey,JSON.stringify({draft:photoRefs()+(input?.value??state.draft),recipient:state.homeRecipient,chat:state.view==='chat'?state.active?.id:null,wind:state.active?.legacyWind?state.active.wind:null}));}catch{}
 }
 function newChat(){route('home');state.draft='';state.photos=[];paintPhotos();if(input){input.value='';input.focus();}}
 function mount(){
  if(mounted)return;mounted=true;
  restoreInitialDraft();
  window.addEventListener('pagehide',saveDraft);
  page=el('div','wind-workspace');page.id='windWorkspace';$('ventsPage').append(page);
  nav=el('nav','vw-nav');nav.setAttribute('aria-label',t('Espai dels vents','Winds workspace'));$('windContextNav').append(nav);
  nav.addEventListener('click',e=>{const b=e.target.closest('button');if(!b)return;closeDrawer();
  // Racó, Memòria i Comparticions són pàgines de l'app, no vistes dels vents: el menú dels vents ha de tornar-hi.
  if(root.gregal?.viewActual?.()!=='vents')root.gregal.setView('vents');});
  $('navRail')?.addEventListener('click',e=>{if(e.target.closest('a,button'))closeDrawer();});
  $('sideShade')?.addEventListener('click',closeDrawer);
  document.addEventListener('gregal:workpane',e=>{if(e.detail!=='computer')closeComputer?.();if(e.detail==='docs')paneGrip($('docsPanel'));paneThread=state.view==='chat'?state.active?.id:null;syncPaneToggle();});
  document.addEventListener('gregal:docsclosed',()=>{closedByPerson();syncPaneToggle();});
  let savedW=0;try{savedW=+localStorage.getItem(PANE_KEY);}catch{}if(savedW){paneW=savedW;$('workbench').style.setProperty('--work-pane-w',savedW+'px');}
  // El tema (prefs.js, palette.js, brands.js) és el data-theme de l'arrel: en canviar, el Permet de les targetes obertes es repinta
  // al seu lloc (refer-les perdria el que s'hi està escrivint).
  // El Racó (una pàgina de l'app) s'obre des del pati: en obrir-lo o tancar-lo, la barra marca on ets.
  // L'avatar i la drecera comparteixen la mateixa finestra, sense canviar de fil.
  const gear=$('prefsBtn');if(gear&&root.gregalProduct==='vents'){gear.dataset.i18nTitle=gear.dataset.i18nAria='nav.settings';const label=t('Configuració','Settings');gear.title=label;gear.setAttribute('aria-label',label);}
  document.addEventListener('click',e=>{if(!e.target.closest?.('#prefsBtn,#sideMe'))return;closeDrawer();},true);
  for(const id of ['racoPage','memoriaPage','publicacionsPage']){const shellPage=$(id);if(shellPage)new MutationObserver(renderNav).observe(shellPage,{attributes:true,attributeFilter:['hidden']});}
  new MutationObserver(()=>{for(const c of page.querySelectorAll('.vw-ask-wind'))askColour(c,state.winds.find(w=>w.id===c.dataset.wind));}).observe(document.documentElement,{attributes:true,attributeFilter:['data-theme']});
 }
 // On phones the Winds bar replaces the app rail; the menu opens both together as one drawer.
 function setDrawer(open){$('side').classList.toggle('closed',!open);$('side').classList.toggle('vw-open',open);document.body.classList.toggle('vw-drawer',open);$('sideShade')?.classList.toggle('on',open);page?.querySelector('.vw-mobile-menu')?.setAttribute('aria-expanded',String(open));}
 function closeDrawer(){if(document.body.classList.contains('vw-drawer'))setDrawer(false);}
 // L'estrella és un botó germà del fil, no un fill: un botó dins d'un botó no s'hi pot arribar amb el teclat.
 function threadStar(key,fav){const label=fav?t('Treu dels preferits','Remove from favorites'):t('Afegeix als preferits','Add to favorites');const s=iconOnly('star',label,async()=>{const m=state.meta||{};const favs=new Set(m.favorites||[]);fav?favs.delete(key):favs.add(key);await call('/api/winds/meta','POST',{favorites:[...favs],sections:m.sections||[]});await load();},'vw-star'+(fav?' on':''));s.setAttribute('aria-pressed',String(fav));return s;}
 // Els títols surten de la primera línia d'una resposta: sense el markdown (**, `, #, enllaços).
 const plainTitle=s=>String(s||'').replace(/\[([^\]]*)\]\([^)]*\)/g,'$1').replace(/^\s*(#{1,6}|>)\s+/,'').replace(/\*\*|__|`|~~/g,'').replace(/(^|[\s(])[*_]([^*_\s][^*_]*?)[*_](?=[\s).,:;!?]|$)/g,'$1$2');
 const cleanTitle=s=>plainTitle(s).replace(/^\s*\[[^\]]{0,80}\]\s*/,'').replace(/^(Obre|Open)\s+https?:\/\/(www\.)?([^\/\s]+)\S*/i,'$1 $3').trim()||String(s||'');
 // Una fila de conversa a la barra: la cara (o el glif del grup o del codi), el títol i, a la dreta, una sola
 // marca d'estat: t'espera (ambre), treballant (punts), novetat (punt de l'accent) o, si no passa res, quan.
 function rowState(id,wind,busy){if(waitingOn(id,wind))return 'waiting';if(busy)return 'working';if(root.gregalWinds.hasThreadNews?.(id))return 'news';return '';}
 function markRow(n,st,when){n.dataset.state=st||'idle';
  if(st==='working'){workingMark(n);return;}
  if(st==='waiting'||st==='news'){const m=el('span','vw-row-mark vw-row-'+st);m.title=st==='waiting'?t('T’espera','Waiting for you'):t('Novetat','New');m.append(el('span','winds-sr-only',m.title));n.append(m);return;}
}
 const dayOf=at=>at&&root.gregalNotes?.dayText?root.gregalNotes.dayText(new Date(at).toISOString(),ca()?'ca':'en'):'';
 function threadButton(chat,cls='vw-nav-item vw-thread'){const n=btn('',()=>openChat(chat),cls);const label=cleanTitle(chat.name);n.append(el('span','vw-thread-label',label));markRow(n,rowState(chat.id,null,workingOn(chat.id)||remoteHas('rotllanes',chat.id)),dayOf((state.groupTs?.['rot:'+chat.id]||0)*1000));n.title=label;if(state.view==='chat'&&state.active?.id===chat.id)n.setAttribute('aria-current','page');return n;}
 // Una conversa a soles a la barra: només el títol i, a la dreta, l'estat (com els assistents de referència: sense cares ni hores).
 function soloButton(th){const w=state.winds.find(w=>w.id===th.wind);const n=btn('',()=>{if(w)talkTo(w,th.name).catch(fail);},'vw-nav-item vw-thread vw-thread-solo');n.append(el('span','vw-thread-label',cleanTitle(th.title)||w?.name||''));markRow(n,rowState(th.name,th.wind,threadWorking(th)),th.at&&root.gregalNotes?.dayText?root.gregalNotes.dayText(th.at,ca()?'ca':'en'):'');n.title=(w?w.name+' · ':'')+cleanTitle(th.title);if(state.view==='chat'&&state.active?.id===th.name)n.setAttribute('aria-current','page');return n;}
 // Una decisió espera en aquesta conversa (el servidor diu el fil de cada una; les d'abans, sense fil, només surten a Feina).
 function waitingOn(id){return (state.asks||[]).some(a=>a.thread===id);}
 // Mentre un vent treballa en una conversa, la seva fila de la barra ho diu: la cara respira i, on hi havia l'hora, tres punts.
 // És el torn que aquest client té en marxa o, si el torn el va començar un altre client, el que diu el servidor (working).
 const workingOn=id=>!!turns.get(id)?.pending;
 const threadWorking=th=>workingOn(th.name)||!!th.working;
 function workingMark(n,said){n.classList.add('is-working');n.setAttribute('aria-busy','true');const dots=el('span','vw-thinking-dots vw-thread-working');dots.setAttribute('aria-hidden','true');for(let i=0;i<3;i++)dots.append(el('i'));n.append(dots);if(!said)n.append(el('span','winds-sr-only',t('Treballant…','Working…')));}
 // En enviar, la conversa ja surt a la barra, a dalt i treballant: el servidor no la llista fins que el torn hi és
 // (abans, fins que acabava). El títol provisional és el missatge; el del servidor el substitueix a la mateixa fila (mateix nom).
 // Les mateixes converses de la barra, de la més nova a la més vella, per a la cerca (Ctrl+K).
 function threads(){const go=f=>async()=>{if(root.gregal?.viewActual?.()!=='vents'){root.gregal?.setView?.('vents');await load();}await f();};
  return [...(state.solo||[]).map(th=>{const w=state.winds.find(w=>w.id===th.wind);return w&&{title:cleanTitle(th.title)||w.name,hint:w.name,at:Date.parse(th.at)||0,run:go(()=>talkTo(w,th.name).catch(fail))};}).filter(Boolean),
   ...state.chats.map(c=>({title:cleanTitle(c.name),hint:t('Grup','Group'),at:(state.groupTs?.['rot:'+c.id]||0)*1000,run:go(()=>openChat(c).catch(fail))}))].sort((a,b)=>b.at-a.at);}
 function soloTouch(th){const list=state.solo||[],old=list.find(x=>x.name===th.name);state.solo=[{...old,...th,title:old?.title||th.title,local:old?!!old.local:true},...list.filter(x=>x!==old)];}
 async function refreshSolo(){
  // Les dues peticions alhora, perquè la càrrega no s'allargui. summaries dona l'hora de l'últim missatge de cada grup (en segons),
  // per barrejar-los per data amb les converses a soles.
  const [threads,summaries]=await Promise.allSettled([call('/api/winds/threads'),call('/api/winds/summaries')]);
  // Si una falla, es queda el que ja hi havia: les converses d'abans i, sense hores, els grups al final.
  // La fila provisional d'una conversa que el servidor encara no llista es queda mentre hi treballa o la tens oberta.
  if(threads.status==='fulfilled'){const fresh=threads.value.threads||[];const keep=(state.solo||[]).filter(x=>x.local&&!fresh.some(y=>y.name===x.name)&&(workingOn(x.name)||state.active?.id===x.name));state.solo=[...keep,...fresh];soloWatch();}
  if(summaries.status==='fulfilled')state.groupTs=Object.fromEntries((summaries.value.items||[]).map(i=>[i.key,i.ts||0]));}
 // Una conversa que treballa per un altre client (el mòbil, una altra finestra): la barra torna a mirar fins que acaba.
 // Qui treballa segons el servidor (GET /api/winds/working): també els grups i les converses de Codi que ha engegat
 // un altre client, un recordatori o la colla. Abans un grup que treballava des del mòbil semblava aturat aquí.
 // Cada 5 s mentre algú treballa, cada 20 s si no; amb la pestanya amagada no pregunta.
 let remoteTimer=0,remoteOn=false;
 const remoteHas=(k,id)=>(state.remote?.[k]||[]).includes(id);
 async function remoteWatch(){
  if(typeof setTimeout!=='function'||!mounted)return;clearTimeout(remoteTimer);let busy=false;
  if(root.document?.visibilityState!=='hidden'){try{const r=await call('/api/winds/working'),before=JSON.stringify(state.remote||{});state.remote={winds:r.winds||[],rotllanes:r.rotllanes||[],code:r.code||[]};busy=state.remote.winds.length+state.remote.rotllanes.length+state.remote.code.length>0;if(JSON.stringify(state.remote)!==before)renderNav();}catch{}}
  if(state.view==='tasks'&&root.document?.visibilityState!=='hidden')refreshWorkBoard();
  remoteTimer=setTimeout(remoteWatch,busy||state.view==='tasks'?5000:20000);
 }
 function soloWatch(){clearTimeout(soloTimer);if(!(state.solo||[]).some(x=>x.working&&!workingOn(x.name)))return;soloTimer=setTimeout(async()=>{if(!mounted)return;await refreshSolo().catch(()=>{});if(mounted)renderNav();},5000);}
 function threadRow(row,key,fav){const box=el('div','vw-thread-row');box.append(row,threadStar(key,fav));return box;}
 // Les converses, una sola llista com als assistents de referència: les preferides a dalt; la resta per dies
 // (Avui, Ahir, Aquesta setmana, Abans). A soles i grups junts; les converses de
 // Codi viuen a Codi, ordenades per projecte.
 const dayBucket=at=>{if(!at)return 3;const d=new Date(),start=new Date(d.getFullYear(),d.getMonth(),d.getDate()).getTime();return at>=start?0:at>=start-864e5?1:at>=start-6*864e5?2:3;};
 const BUCKETS=[['Avui','Today'],['Ahir','Yesterday'],['Aquesta setmana','This week'],['Abans','Earlier']];
 function renderThreads(nav){
  const m=state.meta||{};const favs=new Set(m.favorites||[]);
  const items=[...(state.solo||[]).map(th=>({id:th.name,key:'solo:'+th.name,at:Date.parse(th.at)||0,row:()=>soloButton(th)})),
   ...state.chats.map(chat=>({id:chat.id,key:'rot:'+chat.id,at:(state.groupTs?.['rot:'+chat.id]||0)*1000,row:()=>threadButton(chat)}))].sort((a,b)=>b.at-a.at);
  const starred=items.filter(x=>x.key&&favs.has(x.key));
  const secRows=(m.sections||[]).map(sec=>({sec,rows:items.filter(x=>x.key&&(sec.items||[]).includes(x.key))})).filter(x=>x.rows.length);
  const claimed=new Set([...starred,...secRows.flatMap(x=>x.rows)]);
  const rest=items.filter(x=>!claimed.has(x));
  if(starred.length){section(t('Preferides','Starred'));for(const x of starred)nav.append(threadRow(x.row(),x.key,true));}
  for(const {sec,rows} of secRows){section(sec.name);for(const x of rows)nav.append(x.key?threadRow(x.row(),x.key,false):x.row());}
  const open=x=>state.view==='chat'&&state.active?.id===x.id;
  const shown=threadsOpen?rest:rest.filter((x,i)=>i<12||open(x));
  let bucket=-1;
  for(const x of shown){const b=dayBucket(x.at);if(b!==bucket){bucket=b;section(t(...BUCKETS[b]));}nav.append(x.key?threadRow(x.row(),x.key,false):x.row());}
  if(rest.length>shown.length||threadsOpen&&rest.length>12){const n=el('button','vw-nav-item vw-threads-more',threadsOpen?t('Mostra’n menys','Show less'):t('Mostra’n més','Show more')+' ('+(rest.length-shown.length)+')');n.type='button';n.setAttribute('aria-expanded',String(threadsOpen));
   // No passa pel clic de la barra: desplegar no tanca el calaix ni canvia de pàgina.
   n.onclick=e=>{e.stopPropagation();threadsOpen=!threadsOpen;renderNav();};nav.append(n);}
  if(!items.length)nav.append(el('p','vw-nav-empty',t('Aquí comencen les bones idees.','Good ideas start here.')));
 }
 // Una novetat d'una conversa de Codi no té fila aquí: ho diu la pestanya Codi.
 function markCode(){for(const b of root.document.querySelectorAll?.('[data-product="codi"]')||[])b.classList.toggle('has-news',!!root.gregalWinds.hasCodeNews?.());}
 function renderNav(){
  markCode();
  // Una barra senzilla, com els assistents de referència: començar i cercar; quatre llocs (Avui, Vents, Feina,
  // Desat); les converses, una sola llista per dies; els compartits si n'hi ha; els projectes plegats; i la
  // configuració a baix. Cada vent ja no hi surt dues vegades: les converses porten la seva cara i el seu estat.
  // Buidar la barra la fa més curta i el navegador hi retalla el desplaçament: en tornar-la a pintar, ha de quedar on era.
  const scroller=nav.closest('.side-scroll'),scrolled=scroller?.scrollTop;
  const top=el('div','vw-nav-top');
  top.append(iconBtn('plus',t('Nova conversa','New conversation'),newChat,'vw-new'));
  const search=btn('',()=>root.gregalPalette?.open?.(),'vw-nav-item vw-nav-icon vw-nav-search');search.append(navIcon('search'),el('span','',t('Cerca','Search')),el('kbd','',/Mac/.test(navigator.platform)?'⌘K':'Ctrl K'));top.append(search);
  nav.replaceChildren(top);
  // Al Racó (una pàgina de l'app) s'hi entra pel pati, que viu a «Vents». La memòria i les publicacions són de la configuració.
  const shell=root.gregal?.viewActual?.(),here=shell==='raco'?'pati':['memoria','publicacions'].includes(shell)?shell:state.view;
  const navRow=([id,a,b],views=[id],icon=id)=>{const n=btn('',()=>route(id),'vw-nav-item vw-nav-icon');n.append(navIcon(icon),el('span','',t(a,b)));n.setAttribute('aria-current',views.includes(here)?'page':'false');return n;};
  const places=el('div','vw-nav-places');
  // When the workspaces rail already says Vents, distinguish the crew
  // from that destination. Compact shells keep the usual section name.
  const crewRow=navRow(document.body.classList.contains('studio-spaces')?['crew','El meu equip','My team']:['crew','Vents','Winds'],['crew','pati']);crewRow.classList.add('vw-nav-more');crewRow.append(el('small','vw-nav-count',String(state.winds.length)));
  const work=navRow(['tasks','Feina','Work'],['tasks','task','fes','activitat','automatitzacions']);
  // Feina diu quantes coses estan en marxa i quantes t'esperen, sense haver-hi d'entrar.
  const live=(state.tasks||[]).filter(x=>['started','working','running'].includes(x.status)).length,wait=(state.asks||[]).length;
  if(wait){const m=el('small','vw-nav-badge vw-nav-wait',String(wait));m.title=t('T’esperen','Waiting for you');work.append(m);}else if(live){const m=el('small','vw-nav-badge vw-nav-live',String(live));m.title=t('En marxa','Running');work.append(m);}
  places.append(navRow(['today','Avui','Today']),crewRow,work,navRow(['saved','Desat','Saved'],['saved','notes','publicacions']));
  nav.append(places);
  renderThreads(nav);
  // Xats compartits amb altres persones del servidor (winds-shared.js): la secció només hi és si n'hi ha.
  root.gregalShared?.nav(nav,{open:c=>route('shared',c),active:state.view==='shared'?state.active:null,rerender:()=>{if(mounted){if(state.view==='shared'&&state.active&&!root.gregalShared.chats().some(c=>c.id===state.active.id))route('home');else renderNav();}}});
  // Els projectes, plegats: s'obren quan cal (o sols, si n'hi ha un d'obert).
  const proj=el('div','vw-nav-projects'),openProj=projectsOpen||!!(state.view==='project'&&state.active);
  const head=el('button','vw-section-label vw-section-toggle');head.type='button';head.setAttribute('aria-expanded',String(openProj));head.append(el('span','',t('Projectes','Projects')),el('span','vw-section-chev','›'));
  head.onclick=e=>{e.stopPropagation();projectsOpen=!openProj;renderNav();};proj.append(head);
  if(openProj){
   // Dues carpetes amb el mateix nom («proj», «proj») es distingeixen per la carpeta pare.
   const shown=state.projects.slice(0,20),sameName=name=>shown.filter(p=>p.name===name).length>1;
   for(const project of shown){
    const n=btn('',()=>openProject(project),'vw-nav-item vw-project');n.append(folder(),el('span','',project.name));
    if(sameName(project.name)){const parent=String(project.path||'').replace(/[\\/]+$/,'').split(/[\\/]/).slice(-2,-1)[0];if(parent)n.append(el('small','vw-project-parent',parent));}
    n.title=project.path;n.dataset.selected=String((state.active?.path||state.active?.workspace)===project.path);proj.append(n);
   }
   const add=btn('',()=>chooseFolder().catch(fail),'vw-nav-item vw-nav-icon vw-project-add');add.append(navIcon('plus'),el('span','',t('Obre un projecte','Open a project')));proj.append(add);
   if(root.gregalCodeInVents){const code=btn('',()=>codeInFolder().catch(fail),'vw-nav-item vw-nav-icon vw-code-start');code.append(navIcon('code'),el('span','',t('Programar en una carpeta','Code in a folder')));proj.append(code);}
  }
  nav.append(proj);
  const me=$('sideMe');
  if(me && (root.gregalProduct==='vents'||root.gregalProduct==='codi')){
   me.setAttribute('aria-current',SETTINGS_VIEWS.includes(here)?'page':'false');
   if(!me.querySelector('.vw-account-gear')){
    const gear=navIcon('settings');gear.classList.add('vw-account-gear');
    const place=root.gregalDesktop?.connection;
    const label=el('span','vw-account-label');
    label.append($('sideMeName'));
    if(place?.mode==='server' && place.label)label.append(el('small','',place.label));
    me.append(label,gear);
   }
  }else nav.append(navRow(['settings','Configuració','Settings'],SETTINGS_VIEWS));
  if(scroller)scroller.scrollTop=scrolled;
 }
 let projectsOpen=false;

 // Programar en una carpeta: la tries, la sessió hi treballa i s'obre el xat
 // amb Gregal (el xip «Treballant a» ho diu i la canvia), com a Android.
 async function codeInFolder(){
  const go=async path=>{await switchFolder(path);await refreshProjects();const w=root.gregalCodeInVents.coder(state.winds);if(w)await talkTo(w);else route('home');};
  const title=t('Programar en una carpeta','Code in a folder');
  if(root.gregalPanels?.workspaces?.pick)return root.gregalPanels.workspaces.pick({title,onChoose:async path=>{try{await go(path);return true;}catch(e){fail(e);return false;}}});
  const d=dialog(title),path=field(d,t('Carpeta','Folder'),state.workspace);
  d.append(btn(t('Obre el xat','Open the chat'),async()=>{try{await go(path.value);d.close();}catch(e){fail(e);}},'vw-primary'));
 }
 // El vent d'una conversa a soles (en un grup, cap).
 function soloWind(){const members=state.winds.filter(w=>(state.active?.members||[]).includes(w.id));return state.active?.legacyWind||members.length===1?state.winds.find(w=>w.id===(state.active.wind||members[0]?.id))||null:null;}
// La barreja de dos colors com color-mix in srgb, i el contrast WCAG entre dos colors.
 const mixHex=(hex,base,amount)=>{const a=parseInt(hex.slice(1),16),b=parseInt(base.slice(1),16);return '#'+[16,8,0].map(s=>Math.round((a>>s&255)*amount+(b>>s&255)*(1-amount)).toString(16).padStart(2,'0')).join('');};
 const lum=hex=>[1,3,5].map(i=>{const v=parseInt(hex.slice(i,i+2),16)/255;return v<=.04045?v/12.92:((v+.055)/1.055)**2.4;}).reduce((s,v,i)=>s+v*[.2126,.7152,.0722][i],0);
 const contrast=(a,b)=>{const x=lum(a),y=lum(b);return (Math.max(x,y)+.05)/(Math.min(x,y)+.05);};
 // 130: el botó Permet és del color del vent. El text és una de les dues tintes del tema (la clara i la fosca):
 // la que deixa més color al fons, que cedeix cap a l'altra tinta només fins que el text arriba a 4.5:1.
 const allowPaint=(color,[a,b])=>{let best=null;for(const [ink,other] of [[a,b],[b,a]])for(let p=100;p>=0;p-=2){const fill=mixHex(color,other,p/100);if(contrast(fill,ink)>=4.5){if(!best||p>best.p)best={fill,ink,p};break;}}return {fill:best.fill,ink:best.ink};};
 const hex6=v=>/^#[0-9a-f]{6}$/i.test(v);
 // L'estat del vent a la capçalera: t'espera (una pregunta seva sense contestar), treballa (un torn en
 // marxa en aquesta conversa), ha acabat (fins que hi escrius o en surts) o res.
 // La clau del torn al servidor: la d'un vent (a soles, tots els seus fils) o la d'un grup.
 const turnKeyOf=chat=>!chat?'':chat.legacyWind?(chat.wind?'wind:'+chat.wind:''):chat.id?'rotllana:'+chat.id:'';
 // El torn que ocupa una conversa: el seu o, a soles, el del mateix vent en un altre fil (el servidor no en porta dos alhora).
 const turnFor=(reg,chat)=>{const k=turnKeyOf(chat);if(!k)return null;for(const x of reg.values())if(x.turn&&x.key===k)return x;return null;};
 // Els vents que treballen ara: el que parla a cada torn (en un grup, quan ja se sap qui) i el vent de cada fil a soles.
 const workingWinds=reg=>{const out=new Set();for(const x of reg.values()){if(x.pending?.wind)out.add(x.pending.wind);else if(x.key?.startsWith('wind:'))out.add(x.key.slice(5));}return out;};
 // Un encàrrec en segon pla (winds-encarrecs.js) també és treballar: abans la capçalera deia «Fet» mentre continuava.
 const windMark=({pending,asks,done,background}={},thread,wind)=>(asks||[]).some(a=>a.wind===wind&&(a.thread?!thread||a.thread===thread:!thread||!a.messageId))?'waiting':pending?.thread===thread?'working':background?.has(wind)?'background':done===thread?'done':'';
 const markText=m=>({working:t('Treballant…','Working…'),background:t('Treballant en segon pla','Working in the background'),waiting:t("T'espera",'Waiting for you'),done:t('Fet','Done')})[m]||'';
 const markState=()=>({pending:pendingOf(state.active?.id),asks:state.asks,done:state.done,background:state.background});
 const pendingOf=thread=>thread?turns.get(thread)?.pending||null:null;
 // El compositor està ocupat si aquesta conversa (o el seu vent, en un altre fil) té un torn en marxa; a la
 // vista d'una feina, si la feina corre. Els altres vents segueixen lliures.
 const busyHere=()=>state.view==='chat'?!!turnFor(turns,state.active):state.view==='task'&&!!state.working;
 // Qui treballa: la barra es torna a dibuixar (cada fila i cada vent marca el seu torn), i les cares de
 // l'inici i la capçalera es posen al dia. Es crida quan un torn comença, acaba o canvia de veu.
 const windsAtWork=()=>{const ws=workingWinds(turns);for(const id of state.remote?.winds||[])ws.add(id);for(const th of state.solo||[])if(th.working&&th.wind)ws.add(th.wind);return ws;};
 function paintWorking(){if(mounted&&nav)renderNav();busyDots();paintMark();}
 function markLabel(w){const n=el('span','vw-wind-mark');n.dataset.wind=w.id;paintMark(n);return n;}
 function paintMark(n=page?.querySelector('.vw-wind-mark')){paintCorner();if(!n)return;const m=windMark(markState(),state.active?.id,n.dataset.wind);n.dataset.mark=m;const p=m==='working'&&pendingOf(state.active?.id);
  const quiet=p&&Date.now()-(p.lastEvent||p.t0)>=30000;
  n.textContent=quiet?t('Sense novetats','No updates'):p&&progressLabel(p)||markText(m);
  n.hidden=!m;}
 // El vent present a la cantonada del xat (087) fa cara del mateix estat. «waiting» no és una cara de
 // winds.js (la dibuixa en repòs): és la postura que li dona winds-workspace.css.
 // 138: l'eina que corre diu quina feina fa (llegir, cercar, escriure, l'ordinador), per sobre de la fase i el text.
 const cornerMood=(s,thread,wind)=>{const m=windMark(s,thread,wind);if(m!=='working')return m||'idle';const tool=s.pending.steps?.findLast(x=>!x.done)?.tool;return root.gregalWinds.moodOf(tool?{state:'working',activity:tool}:s.pending);};
 // 108: el vent és un de sol. Té casa a la capçalera, al costat del nom (owner), i baixa a la cantonada
 // del xat quan ets al missatge més nou: el lloc .vw-corner-spot, que el CSS amaga on no hi cap (llavors
 // es queda a dalt). Al fil de Gregal la seva cara ja és gran a dalt; en un grup no hi ha un sol vent.
 let flight=null;
 const windCornerOn=()=>{try{return root.localStorage?.getItem('gregal_wind_presence')==='corner';}catch{return false;}};
 function cornerWind(){flight?.disconnect();content?.querySelector('.vw-corner-spot')?.remove();const n=page?.querySelector('.vw-wind-corner');const on=!!(n&&windCornerOn());page?.classList?.toggle('vw-corner-active',on);if(!n)return;if(!on){n.dataset.at='top';return;}
  const spot=el('div','vw-corner-spot');spot.setAttribute('aria-hidden','true');spot.append(el('i'));content.append(spot);messages.addEventListener('scroll',flyCorner,{passive:true});
  // La mida del fil canvia amb la finestra, un panell de feina o el compositor que creix: el lloc es mou.
  flight=new ResizeObserver(flyCorner);flight.observe(messages);flyCorner();}
 // 138: amb marge. A la cantonada, només puja quan has pujat clarament lluny del final (240 px); a dalt, només
 // baixa quan tornes a ser-hi a prop (48 px); entremig es queda on és. El fil que creix sota un vent que
 // escriu allunya el final sense que hagis pujat: això no el mou.
 const cornerAt=(at,gap,up)=>at==='corner'?(up&&gap>240?'top':'corner'):(gap<48?'corner':'top');
 let lastTop=0;
 function flyCorner(){const n=page?.querySelector('.vw-wind-corner');if(!n)return;if(!windCornerOn()){n.dataset.at='top';return;}const spot=content?.querySelector('.vw-corner-spot')?.firstChild;if(!spot||!messages)return;const a=spot.getBoundingClientRect(),top=messages.scrollTop,up=top<lastTop;lastTop=top;
  const at=a.width?cornerAt(n.dataset.at,messages.scrollHeight-messages.clientHeight-top,up):'top';
  if(at==='corner'){const b=n.parentNode.getBoundingClientRect();n.style.setProperty('--vw-fly-x',a.left-b.left-n.offsetLeft+'px');n.style.setProperty('--vw-fly-y',a.top-b.top-n.offsetTop+'px');}
  n.dataset.at=at;
  // El primer lloc s'hi posa sense vol (llegir-ne la mida el fixa): només volen els canvis que vénen després.
  if(!('fly' in n.dataset)){n.getBoundingClientRect();n.dataset.fly='';}}
 document.addEventListener?.('gregal:fun-prefs',()=>{if(page&&messages&&content)cornerWind();});
 // 128: el vent reacciona amb el cos: assenteix quan envies (nod), s'hi acosta amb un esclat del seu color
 // quan arriba la resposta (lean) i fa que no quan falla o li dius que no (shake).
 function react(n,kind){if(!n)return;clearTimeout(n.reacting);n.querySelector('.vw-burst')?.remove();n.dataset.react=kind;
  if(kind==='lean'){const burst=el('span','vw-burst');burst.setAttribute('aria-hidden','true');for(let i=0;i<10;i++){const s=el('i');s.style.setProperty('--i',String(i));burst.append(s);}n.append(burst);}
  n.reacting=setTimeout(()=>{if(n.dataset.react===kind)delete n.dataset.react;},1000);}
 // 101: el torn que acaba de tornar hi reacciona un sol cop: el render següent ja no.
 function cheerOn(n){const c=state.cheer;if(c&&c.thread===state.active?.id)react(n,c.kind==='done'?'lean':'shake');}
 // 138: una cara de feina es queda almenys 1,2 s. Si en aquesta estona passa d'una eina a una altra, o
 // d'eina a xerrar i a eina, la cara que es veu continua (sense tornar a començar l'animació) i en acabar
 // l'estona mostra la feina d'aquell moment. Acabar el torn o preguntar-te alguna cosa es veu de seguida.
 const workMoods=['thinking','searching','reading','writing','working','discussing'],moodHold=1200,held=new Map();
 function heldMood(key,mood,again){const h=held.get(key),now=Date.now();
  if(h&&h.mood!==mood&&workMoods.includes(h.mood)&&workMoods.includes(mood)&&now-h.at<moodHold){clearTimeout(h.timer);h.timer=setTimeout(again,h.at+moodHold-now);return h.mood;}
  if(h)clearTimeout(h.timer);if(h?.mood!==mood)held.set(key,{mood,at:now});return mood;}
 const still=()=>!!root.matchMedia?.('(prefers-reduced-motion: reduce)').matches;
 // La cara (o l'estri) nova entra per sobre de la vella i es fonen en 300 ms, en comptes de canviar de cop.
 function swapIn(n,old,next){if(next)old?old.after(next):n.prepend(next);if(!old)return;if(still()||!old.animate){old.remove();return;}
  old.classList.add('vw-fade-out');const gone=()=>old.remove();old.animate([{opacity:1},{opacity:0}],{duration:300,easing:'ease',fill:'forwards'}).finished.then(gone,gone);next?.animate([{opacity:0},{opacity:1}],{duration:300,easing:'ease'});}
 // Mentre treballa, el vent té a tocar un estri de la feina que fa: la lupa que escombra, la pàgina que
 // gira, el llapis que gargoteja, l'ordinador on pica, els engranatges del pensament, del seu color
 // (winds-workspace.css). On el vent gran és de plastilina (characters.js), el CSS l'amaga: ja porta els seus.
 const props={
  searching:[['g',{class:'vp-move'},[['path',{class:'vp-ink vp-thick',d:'M21 21l10 10'}],['circle',{class:'vp-tint vp-ink',cx:15,cy:15,r:9}],['path',{class:'vp-shine',d:'M10.5 13.5a5 5 0 0 1 4-4.5'}]]]],
  reading:[['path',{class:'vp-paper vp-ink',d:'M20 13C15 10 9 10 4 12v19c5-2 11-2 16 1Z'}],['path',{class:'vp-paper vp-ink',d:'M20 13c5-3 11-3 16-1v19c-5-2-11-2-16 1Z'}],
   ['path',{class:'vp-line',d:'M7.5 17c3-1 6-1 9 0M7.5 21c3-1 6-1 9 0M7.5 25c3-1 6-1 9 0'}],['path',{class:'vp-turn vp-paper vp-ink',d:'M20 13c4-3 9-3 13-1.5v19c-4-1.5-9-1.5-13 1.5Z'}]],
  writing:[['rect',{class:'vp-paper vp-ink',x:3,y:15,width:27,height:20,rx:2.5,transform:'rotate(-6 17 25)'}],['path',{class:'vp-trail',pathLength:1,d:'M7 26.5c2-3 3 3 5 0s3 3 5 0 3 3 5 0',transform:'rotate(-6 17 25)'}],
   ['g',{class:'vp-move'},[['path',{class:'vp-tint vp-ink',d:'M22.5 26.5l11-13 4 3.4-11 13-5.4 1.4Z'}],['path',{class:'vp-nib',d:'M22.5 26.5l-1.4 4.8 4.4-1.5Z'}]]]],
  working:[['path',{class:'vp-tint vp-ink',d:'M9 9h22a2 2 0 0 1 2 2v15H7V11a2 2 0 0 1 2-2Z'}],['rect',{class:'vp-screen',x:10,y:12,width:20,height:11,rx:1}],['path',{class:'vp-code',d:'M13 15.5h7M13 19.5h11'}],
   ['path',{class:'vp-paper vp-ink',d:'M2 26h36l-3 5.5H5Z'}],['path',{class:'vp-key vp-line',d:'M12 28.6h3'}],['path',{class:'vp-key vp-key-b vp-line',d:'M18.5 28.6h3'}],['path',{class:'vp-key vp-key-c vp-line',d:'M25 28.6h3'}]],
  thinking:[['g',{class:'vp-gear'},[['circle',{class:'vp-teeth',cx:16,cy:23,r:9}],['circle',{class:'vp-tint vp-ink',cx:16,cy:23,r:7}],['circle',{class:'vp-paper vp-ink',cx:16,cy:23,r:2.6}]]],
   ['g',{class:'vp-gear vp-gear-b'},[['circle',{class:'vp-teeth vp-teeth-b',cx:29.5,cy:11.5,r:5.5}],['circle',{class:'vp-tint vp-ink',cx:29.5,cy:11.5,r:4}],['circle',{class:'vp-paper vp-ink',cx:29.5,cy:11.5,r:1.4}]]]],
 };
 const svgOf=([tag,attrs,kids=[]])=>{const n=document.createElementNS('http://www.w3.org/2000/svg',tag);for(const k in attrs)n.setAttribute(k,attrs[k]);for(const c of kids)n.append(svgOf(c));return n;};
 // Els bucles de la cara i de l'estri segueixen un sol rellotge (com --wf-phase a winds.js): la cara
 // nova continua el balanceig on el deixava la vella.
 const phase=()=>-(((root.performance?.now?.()??Date.now())/1000)%12).toFixed(2)+'s';
 // El fill (cara o estri) que es veu, no el que s'esvaeix.
 const live=(n,cls)=>[...n.children].find(c=>c.classList.contains(cls)&&!c.classList.contains('vw-fade-out'))||null;
 function propFor(mood){if(!props[mood])return null;const box=svgOf(['svg',{class:'vw-prop',viewBox:'0 0 40 40','aria-hidden':'true'},props[mood]]);box.dataset.kind=mood;box.style.setProperty('--vw-phase',phase());return box;}
 function paintCorner(n=page?.querySelector('.vw-wind-corner')){if(!n)return;const mood=heldMood(n.dataset.wind,cornerMood(markState(),state.active?.id,n.dataset.wind),()=>paintCorner());if(n.dataset.mood===mood)return;n.dataset.mood=mood;
  n.querySelector('.vw-burst')?.remove();swapIn(n,live(n,'vw-prop'),propFor(mood));
  // La plastilina canvia d'humor al seu lloc (s'hi fon); la cara dibuixada es fa de nou i es fon amb la vella.
  const now=live(n,'winds-face');if(now?.classList.contains('winds-clay')){root.gregalCharacters.mood(now,mood);return;}
  const w=state.winds.find(w=>w.id===n.dataset.wind),next=clay(w,root.gregalWinds.face(w,true,mood));next.style.setProperty('--vw-phase',phase());swapIn(n,now,next);}
 root.gregalWindChat={mix:mixHex,allow:allowPaint,mark:windMark,cornerMood,cornerAt,heldMood,turnKeyOf,turnFor,workingWinds};
 // Qui porta la conversa: el vent (l'únic, que vola a la cantonada) amb el seu estat, el nom i l'ofici. En un grup, les cares de qui hi és.
 // 128: el mateix per a tots els vents, Gregal inclòs; la cara i el nom obren el perfil.
 function owner(){
  const box=el('span','vw-owner'),members=state.winds.filter(w=>(state.active?.members||[]).includes(w.id));
  if(state.active?.legacyWind||members.length===1){const w=soloWind();if(!w)return el('span','',state.active?.name||'');const who=btn('',()=>profile(w),'vw-owner-who');who.setAttribute('aria-label',w.name+' · '+t('Perfil','Profile'));who.title=who.getAttribute('aria-label');
   const slot=el('span','vw-owner-slot'),n=el('span','vw-wind-corner');n.dataset.wind=w.id;n.setAttribute('aria-hidden','true');slot.append(n);paintCorner(n);cheerOn(n);who.append(slot,el('strong','',w.name));box.append(who,...tag(w),markLabel(w));return box;}
  const faces=el('span','vw-owner-faces');for(const w of members.slice(0,5))faces.append(root.gregalWinds.face(w,false,waitMood(w),24));const who=el('span','vw-owner-group');who.append(el('strong','',state.active?.name||t('Conversa en grup','Group conversation')),el('small','',members.map(w=>w.name).join(', ')));box.append(faces,who);box.title=members.map(w=>w.name).join(', ');return box;
 }
 function render(){
  if(!mounted)return;
  if(pendingChatDraft&&state.view==='home'){
   if(!page.firstElementChild){
    const loading=el('div','vw-status',t('Recuperant la conversa…','Restoring conversation…'));
    loading.setAttribute('role','status');page.append(loading);
   }
   return;
  }
  const caret=input&&document.activeElement===input&&input.dataset.context===composerContext()&&input.value===state.draft
   ? {start:input.selectionStart,end:input.selectionEnd,direction:input.selectionDirection,top:input.scrollTop}:null;
  // Acabes d'enviar (state.toEnd): el xat baixa fins al teu missatge encara que estiguessis llegint més amunt.
  const savedScroll=state.view==='chat'&&messages&&messages.dataset.thread===state.active?.id&&!state.toEnd&&!nearChatEnd(messages)?messages.scrollTop:null;
  if(state.done&&(state.view!=='chat'||state.active?.id!==state.done))state.done=null;
  if(paneThread&&state.view==='chat'&&state.active?.id!==paneThread&&paneOpen())document.dispatchEvent(new CustomEvent('gregal:workpane',{detail:'none'}));
  renderNav();page.replaceChildren();messages=null;asksBox=null;input=null;composer=null;
  const top=el('header','vw-top');const menu=iconOnly('menu',t('Obre la navegació','Open navigation'),()=>{if(matchMedia('(max-width:760px)').matches){setDrawer(!document.body.classList.contains('vw-drawer'));return;}const side=$('side');const reopen=side.classList.contains('closed')||side.classList.contains('compact');if(reopen&&root.setSideCompact)root.setSideCompact(false);if(root.setSide)root.setSide(reopen);},'vw-mobile-menu');menu.setAttribute('aria-expanded',String(document.body.classList.contains('vw-drawer')));top.append(menu);if(root.gregalSpaces){top.append(root.gregalSpaces.trigger(),root.gregalSpaces.switcher());}{const where=root.gregalPlaceChip?.();if(where)top.append(where);}if(state.view==='chat')top.append(owner());else top.append(el('span','',NAMED_BY_PAGE.includes(state.view)?'':t('Vents','Winds')));
  // La drecera torna a la mateixa secció de Configuració.
  if(SETTINGS_VIEWS.includes(state.view))top.append(el('span','vw-separator','/'),btn(t('Configuració','Settings'),()=>root.gregalPanels?.prefs?.obre('windTools'),'vw-crumb'));
  if(state.view!=='chat'&&!NAMED_BY_PAGE.includes(state.view))top.append(el('span','vw-separator','/'),el('span','',({tasks:t('Feina','Work'),fes:t('Feina','Work'),saved:t('Desat','Saved'),notes:t('Desat','Saved'),today:t('Avui','Today'),crew:t('Els teus vents','Your winds'),library:t('Biblioteca','Library'),wiki:t('Wiki','Wiki'),pati:t('El pati','Playground')})[state.view]||state.active?.name||squadName(state.squad)));
  // «La colla» ja és a la barra lateral (i a la de sota, al mòbil): aquí només hi van les accions del fil obert.
  const solo=state.view==='chat'?soloWind():null;page.classList.toggle('vw-wind-chat',!!solo&&hex6(solo.color));if(solo&&hex6(solo.color))page.style.setProperty('--vw-wind',solo.color);
  const abT=browserToggle();if(abT){abT.classList.add('vw-top-browser');top.append(abT);}
  if(state.view==='chat'){
   // 128: les accions del fil, les mateixes per a cada vent, en un sol menú «⋯». Gregal hi afegeix la
   // seva guia («Què pot fer Gregal», amb exemples que s'envien al fil), que la primera vegada s'obre sola.
   const G=solo?.id==='gregal'&&root.gregalGuide,tryIt=ex=>{if(input){input.value=ex;state.draft=ex;composer.requestSubmit();}},guide=()=>G.open({accent:solo.color,onTry:tryIt});
   const actions=[...(solo?[['person',t('Perfil','Profile'),()=>profile(solo)]]:[]),...(state.active?.legacyWind?[['chat',t('Fils','Threads'),windThreads]]:[]),...(state.active?.id?[['notebook',t('Desa a la wiki','Save to wiki'),summarizeToWiki]]:[]),['computer',computerName(),()=>openComputer()],...(G?[['sparkles',t('Què pot fer Gregal','What Gregal can do'),guide]]:[])];
   if(state.active?.legacyWind && root.gregalEncarrecs) actions.push(['notebook',t('Encàrrecs','Tasks'),()=>encStrip?.open()]);
   top.append(paneToggle(),moreMenu(actions));
   // La guia «Què pot fer Gregal» és al menú ⋯: abans s'obria sola en enviar el primer missatge i el tapava.
  }
  // El botó del lateral dret és a totes les pàgines dels vents, com el de l'esquerra: sempre es pot obrir i tancar.
  else top.append(paneToggle());
  page.append(top);
  content=el('div','vw-content');page.append(content);status=el('div','vw-status');status.setAttribute('role','status');status.textContent=state.notice?.thread===state.active?.id?state.notice?.text||'':'';page.append(status);
  if(state.view==='home')home();else if(state.view==='today')todayView();else if(state.view==='crew')team();else if(state.view==='library')library();else if(state.view==='project')projectView();else if(state.view==='tasks')tasks();else if(state.view==='chat')chatView();else if(state.view==='task')taskView();else if(state.view==='wiki')wikiView();else if(state.view==='pati')patiView();else if(state.view==='saved')savedView();else if(state.view==='notes')notesView();else if(state.view==='fes')fesView();else if(state.view==='shared')root.gregalShared?.view(content,{chat:state.active,back:()=>route('home')});
  if(state.view==='activitat')activityView();
  if(state.view==='automatitzacions')automationsView();
  if(state.view==='publicacions')sharingView();
  // Al mòbil, sis destinacions amb icona; la biblioteca i la wiki són a Configuració, a la barra lateral.
  const bottom=el('nav','vw-mobile-nav');bottom.setAttribute('aria-label',t('Seccions dels vents','Winds sections'));for(const [id,a,b]of MOBILE_NAV){const n=btn('',()=>route(id));n.append(navIcon(id),el('span','',t(a,b)));n.dataset.selected=String(state.view===id);if(state.view===id)n.setAttribute('aria-current','page');bottom.append(n);}page.append(bottom);
  root.gregalPromptNav?.attachVents(page.querySelector('.vw-messages'));
  pageNavs();
  if(messages)messages.scrollTop=savedScroll??messages.scrollHeight;
  if(messages&&state.view==='chat')state.toEnd=false;
  if(caret&&input){
   input.focus({preventScroll:true});
   input.setSelectionRange(caret.start,caret.end,caret.direction);
   input.scrollTop=caret.top;
  }
  state.cheer=null;
 }
 function composerContext(){return JSON.stringify([state.view,state.active?.id]);}
 function addComposer(workspace=false){
  composer=el('form','vw-composer');input=el('textarea');input.rows=2;state.draft=takePhotos(state.draft);input.value=state.draft;input.placeholder=steerable()?t('Demana-li una altra cosa mentre treballa…','Ask for something else while it works…'):t('Què tens al cap?','What’s on your mind?');input.setAttribute('aria-label',input.placeholder);input.oninput=()=>{const sb=composer?.querySelector('.vw-send');if(sb&&sb.dataset.busy!=='true')sb.dataset.empty=String(!input.value.trim()&&!state.photos.length);state.draft=input.value;if(busyHere())paintSend(composer.querySelector('.vw-send'));};
  input.dataset.context=composerContext();
  input.addEventListener('keydown',e=>{if(e.key==='Enter'&&!e.shiftKey&&!e.isComposing){e.preventDefault();composer.requestSubmit();}});
  const foot=el('div','vw-composer-foot'),pick=el('span','vw-select'),select=el('select');select.setAttribute('aria-label',t('Amb qui parles','Who you are talking to'));
  const primary=state.view==='home'&&!workspace&&state.winds.find(w=>w.id==='gregal');
  select.append(new Option(primary?primary.name:t('Automàtic','Automatic'),'auto'),new Option(t('Tots els vents (en grup)','All winds (as a group)'),'crew'));
  for(const w of state.winds)if(w!==primary)select.append(new Option(w.name+(roleName(w)?' · '+roleName(w):''),w.id));
  const recipient=state.view==='home'?state.homeRecipient:state.active?.wind;
  select.value=recipient==='crew'||state.winds.some(w=>w.id===recipient&&w!==primary)?recipient:'auto';
  pick.hidden=state.view==='chat';
  const group=state.view==='chat'&&!state.active?.legacyWind?state.winds.filter(w=>(state.active?.members||[]).includes(w.id)):[];
  let address=null;
  if(group.length>1){address=el('div','vw-address');address.setAttribute('role','group');address.setAttribute('aria-label',t('A qui parles','Who you are talking to'));
   const paint=()=>{for(const b of address.children)b.setAttribute('aria-pressed',String((b.dataset.wind||null)===(state.replyTo||null)));};
   const anyone=btn(t('Qualsevol','Anyone'),()=>{state.replyTo=null;paint();},'vw-address-any');address.append(anyone);
   for(const w of group){const b=btn('',()=>{state.replyTo=state.replyTo===w.id?null:w.id;paint();input?.focus();},'vw-address-wind');b.dataset.wind=w.id;b.title=t('Parla amb ','Talk to ')+w.name;b.setAttribute('aria-label',b.title);b.append(face(w,null,26));address.append(b);}
   paint();}
  select.onchange=()=>{state.recipient=select.value;if(state.view==='home')state.homeRecipient=select.value;};state.recipient=select.value;
  const model=el('button','vw-model');model.type='button';paintModel(model);
  // En una conversa en grup cada vent respon amb el seu: el selector és per a un vent sol.
  if(state.view==='chat'&&state.active&&!state.active.legacyWind)model.hidden=true;
  // stopPropagation: el clic que l'obre no ha d'arribar al «clic fora» que el tanca.
  model.onclick=e=>{e.stopPropagation();openModelPicker(model).catch(fail);};
  loadModels().then(()=>paintModel(model)).catch(()=>{});
  const send=el('button','vw-send');paintSend(send);
  // Tempesta: «Pensa-ho a fons» fa treballar diversos vents alhora i en surt una
  // sola resposta (winds_tempesta.go). Només a la conversa amb un vent.
  const storm=state.view==='chat'&&state.active?.legacyWind?btn('',()=>{state.tempesta=!state.tempesta;storm.classList.toggle('on',!!state.tempesta);storm.setAttribute('aria-pressed',String(!!state.tempesta));stormHint(composer,!!state.tempesta);},'vw-tempesta-toggle'+(state.tempesta?' on':'')):null;
  if(storm){storm.append(icon('sparkles'));storm.setAttribute('aria-label',t('A fons','Deep'));storm.title=t('Pensa-ho a fons: diversos vents hi treballen alhora i t’arriba una sola resposta (més lent i gasta més)','Think it through: several winds work on it at once and you get one answer (slower and uses more)');storm.setAttribute('aria-pressed',String(!!state.tempesta));}
  const clip=attachButton();
  const studio=btn('',()=>root.gregalStudio(),'vw-attach vw-image-studio');
  studio.append(icon('image'));studio.title=t('Estudi d’imatge','Image studio');studio.setAttribute('aria-label',studio.title);
  const tools=el('div','vw-composer-tools');
  pick.append(select);tools.append(pick);tools.append(clip,model);if(storm)tools.append(storm);const team=root.gregalGabinet?.toggle(state);if(team)tools.append(team);tools.append(...voiceButtons());foot.append(tools,send);
  if(address)composer.append(address);
  composer.append(input,foot);paintPhotos();
  root.gregalPersistentChat?.mount(input,'wind:'+composerContext());
  if(root.gregalStudio)clip.after(studio);
  // En repòs, una sola barra: el camp i el botó d'enviar. El model, «A fons», l'equip,
  // la veu i a qui parles surten en tocar el camp i se'n tornen quan perd el focus
  // buit (com a l'Android). El retard deixa arribar el clic a un botó del peu.
  composer.dataset.open=String(!!input.value.trim());
  composer.addEventListener('focusin',()=>{composer.dataset.open='true';});
  composer.addEventListener('pointerdown',()=>{composer.dataset.open='true';});
  composer.addEventListener('focusout',()=>setTimeout(()=>restComposer(composer),150));
  if(listenWith()&&!workspace)content.append(voiceStrip());
  composer.onsubmit=e=>{e.preventDefault();submit().catch(fail);};content.append(composer);paintVoice();
  // La carpeta va fora del quadre d'escriure, a sota i més petita: dins ocupava
  // una línia sencera i semblava un camp més del missatge.
  // Ara hi és sempre (abans només als projectes, en gris i sense poder-la
  // canviar): un xip «Treballant a <carpeta> · C:\…\pare ▾» que obre el
  // selector. Els vents treballen a la carpeta de la sessió, la mateixa que Codi.
  const ws=(workspace&&(state.active?.workspace||state.active?.path))||root.gregal?.state?.cwd||state.workspace;
  if(ws)content.append(folderChip(ws,workspace));
 }
 function folderChip(ws,project){
  const F=root.gregalFolder,chip=el('button','vw-folder-chip vw-folder-under');chip.type='button';
  const where=F?.shortParent?F.shortParent(ws):'';
  chip.title=t('Els vents treballen a ','The winds work in ')+ws+' — '+t('fes-hi clic per canviar-la','click to change it');chip.setAttribute('aria-label',chip.title);chip.setAttribute('aria-haspopup','dialog');
  chip.append(folder(),el('span','vw-folder-chip-text',t('Treballant a ','Working in ')),el('b','',F?.folderName?F.folderName(ws):ws.split(/[\\/]/).pop()));
  if(where)chip.append(el('span','vw-folder-chip-where',where));
  const caret=el('span','vw-folder-chip-caret','▾');caret.setAttribute('aria-hidden','true');chip.append(caret);
  const name=chip.querySelector('b')?.textContent||ws;
  chip.setAttribute('aria-label',t('Treballant a ','Working in ')+name+t(' · Canvia de carpeta',' · Change folder'));
  // En un projecte, canviar de carpeta vol dir obrir-ne un altre; si no, la
  // conversa segueix i el proper missatge ja treballa a la nova carpeta.
  chip.onclick=()=>(project?chooseFolder():changeFolderHere()).catch(fail);
  return chip;
 }
 async function changeFolderHere(){
  if(!root.gregalPanels?.workspaces?.pick)return chooseFolder();
  return root.gregalPanels.workspaces.pick({title:t('On han de treballar els vents?','Where should the winds work?'),onChoose:async path=>{try{await switchFolder(path);await refreshProjects();render();return true;}catch(e){fail(e);return false;}}});
 }
 // En tocar «A fons», una línia que diu què fa i se'n va sola en 2,5 s: qui
 // ja ho coneix no l'ha de tancar ni li tapa res.
 function stormHint(composer,on){
  composer.querySelector('.vw-storm-hint')?.remove();
  const h=el('div','vw-storm-hint',on?t('A fons: diversos vents hi treballen i et donen una sola resposta, més lenta','Deep: several winds work on it and give you one answer, slower'):t('A fons desactivat','Deep off'));
  h.setAttribute('role','status');composer.append(h);
  setTimeout(()=>{h.classList.add('out');setTimeout(()=>h.remove(),300);},2500);
 }
 // Model dels vents: propi (POST /api/model amb scope «vents»), independent
 // del de la feina. Abans el botó obria el selector de la feina, que es
 // tancava amb el mateix clic, i ensenyava el model de la feina.
 const models={list:{},current:'',work:'',loaded:false};
 let loadingModels;
 async function loadModels(force=false,refresh=false){
  if(models.loaded&&!force)return models;
  if(loadingModels&&!refresh)return loadingModels;
  const pending=call(refresh?'/api/models?refresh=1':'/api/models').then(d=>{
  if(loadingModels!==pending)return models;
  models.list=d.models||{};models.kinds=d.kinds||{};models.caps=d.caps||{};models.names=d.names||{};models.work=d.current||d.fallback||'';models.current=d.vents_selected||'';models.loaded=true;
  return models;
  });
  loadingModels=pending;
  try{return await pending;}finally{if(loadingModels===pending)loadingModels=null;}
 }
 // El model per defecte dels vents; state.pickedModel és el que has triat per a aquesta conversa.
 const modelDefault=()=>models.current||models.work||root.gregal?.state?.model||'';
 const modelActual=()=>state.pickedModel||modelDefault();
 // El nom bonic d'un model (model-name.js), al botó i a la llista (F8).
 const nomModel=id=>models.names?.[id]||(root.gregalModelName&&root.gregalModelName(id))||id.replace(/[-_]+/g,' ').replace(/\s+/g,' ').trim();
 function paintModel(button){
  // El nom bonic és el mateix que al compositor de Codi i al peu de la barra
  // lateral (model-name.js); abans aquí sortia «deepseek v4.1 flash».
  const full=modelActual(),id=full?full.split('/').slice(1).join('/')||full:'',
   name=id?nomModel(id):t('Model','Model');
  const chev=el('span','vw-model-chev');chev.setAttribute('aria-hidden','true');
  button.replaceChildren(el('span','vw-model-name',name),chev);
  // La icona del joc de Codi (shell-icons.js), perquè el botó sigui el mateix.
  const ico=root.gregalIcon&&root.gregalIcon('model');
  if(ico)button.insertAdjacentHTML('afterbegin',ico);
  button.classList.toggle('is-picked',!!state.pickedModel);
  button.title=state.pickedModel?t('Model d’aquesta conversa: ','Model for this conversation: ')+full:t('Model dels vents (per defecte): ','Winds model (default): ')+(full||'—')+(models.current?'':t(' (el de la feina)',' (same as work)'));
  button.setAttribute('aria-label',button.title);button.setAttribute('aria-haspopup','dialog');button.setAttribute('aria-expanded',String(!!document.querySelector('.vw-model-pop')));
 }
 // Plega el compositor si ja no s'hi fa res: sense focus a dins, sense text i sense el selector de model obert.
 function restComposer(form){
  if(!form||!form.dataset)return;
  const area=form.querySelector('textarea'),active=document.activeElement;
  const busy=(active&&form.contains?.(active))||!!area?.value.trim()||!!document.querySelector('.vw-model-pop');
  form.dataset.open=String(busy);
 }
 function closeModelPicker(){document.querySelector('.vw-model-pop')?.remove();setTimeout(()=>restComposer(composer),0);document.querySelectorAll('.vw-model').forEach(b=>b.setAttribute('aria-expanded','false'));document.removeEventListener('click',outsideModel,true);document.removeEventListener('keydown',escModel,true);}
 function outsideModel(e){const pop=document.querySelector('.vw-model-pop');if(pop&&!pop.contains(e.target)&&!e.target.closest?.('.vw-model'))closeModelPicker();}
 function escModel(e){if(e.key==='Escape'){e.stopPropagation();closeModelPicker();}}
 async function openModelPicker(anchor,refresh=false,query="",saved){
  if(document.querySelector('.vw-model-pop')){closeModelPicker();return;}
  const pop=el('div','vw-model-pop');pop.setAttribute('role','dialog');pop.setAttribute('aria-label',t('Model d’aquesta conversa','Model for this conversation'));
  const head=el('p','vw-model-head',t('Qui et respon en aquesta conversa','Who answers you in this conversation'));
  const filter=el('input','vw-model-filter');filter.type='search';filter.placeholder=t('Filtra models…','Filter models…');filter.setAttribute('aria-label',filter.placeholder);
  const list=el('div','vw-model-list');list.setAttribute('role','listbox');list.append(el('p','vw-model-empty',t('Carregant…','Loading…')));
  const bar=el('div','model-tools');bar.hidden=true;pop.append(head,filter,bar,list);document.body.append(pop);anchor.setAttribute('aria-expanded','true');
  const place=()=>{const r=anchor.getBoundingClientRect(),w=Math.min(448,innerWidth-16);pop.style.width=w+'px';pop.style.left=Math.max(8,Math.min(r.left,innerWidth-w-8))+'px';const above=r.top>innerHeight/2;pop.style.top=above?'auto':(r.bottom+6)+'px';pop.style.bottom=above?(innerHeight-r.top+6)+'px':'auto';pop.style.maxHeight=Math.max(160,Math.min(540,above?r.top-14:innerHeight-r.bottom-14))+'px';};
  place();document.addEventListener('click',outsideModel,true);document.addEventListener('keydown',escModel,true);filter.focus();
  filter.value=query;
  const reload=filters=>{closeModelPicker();openModelPicker(anchor,true,filter.value,filters).catch(fail);};
  try{await loadModels(true,refresh);}catch(e){
   if(!pop.isConnected)return;
   root.gregalModelFilters(bar,head,filter,[],()=>{},closeModelPicker,reload,saved);
   list.replaceChildren(el('p','vw-model-empty',t('No s’han pogut llegir els models: ','Could not read the models: ')+e.message));return;}
  if(!pop.isConnected)return;
  const all=[];
  for(const prov of Object.keys(models.list).sort()){
   for(const id of new Set(models.list[prov]||[])){
    const ref=prov+'/'+id;
    if((models.kinds[ref]||'chat')!=='chat')continue;
    all.push({prov,id,ref,caps:models.caps[ref]||{},search:(ref+' '+nomModel(id)).toLowerCase()});
   }
  }
  const matches=root.gregalModelFilters(bar,head,filter,all,()=>draw(),closeModelPicker,reload,saved);
  const draw=()=>{
   const {result:rows,narrowed:q,wrap}=matches(),sel=state.pickedModel;
   list.replaceChildren();
   const repaint=()=>{closeModelPicker();document.querySelectorAll('.vw-model').forEach(paintModel);input?.focus();};
   // Per defecte: el model dels vents, el que respon si no en tries cap.
   if(!q){const def=modelDefault(),row=el('button','vw-model-row vw-model-default');row.type='button';row.setAttribute('role','option');row.setAttribute('aria-selected',String(!sel));row.append(el('span','',t('Per defecte','Default')),el('small','',def?nomModel(def.split('/').slice(1).join('/')||def):'—'));row.onclick=e=>{e.stopPropagation();state.pickedModel='';repaint();};list.append(row);}
   // El triat només per a aquesta conversa també es pot fer el de tots els vents.
   if(!q&&sel&&sel!==modelDefault()){const make=el('button','vw-model-make',t('Fes-lo el model per defecte dels vents','Make it the winds’ default model'));make.type='button';make.onclick=async e=>{
    e.stopPropagation();
    const epoch=state.chatEpoch;
    make.disabled=true;
    try{
     await call('/api/model','POST',{model:sel,scope:'vents'});
     loadingModels=null;
     models.current=sel;
     if(state.chatEpoch===epoch&&state.pickedModel===sel)state.pickedModel='';
     if(pop.isConnected&&state.chatEpoch===epoch)repaint();
     else document.querySelectorAll('.vw-model').forEach(paintModel);
    }catch(err){make.disabled=false;fail(err);}
   };list.append(make);}
   if(!rows.length){list.append(el('p','vw-model-empty',all.length?t('Cap model coincideix','No model matches'):t('Cap proveïdor no llista models','No provider lists models')));return;}
   let prov='';
   for(const {ref:m,prov:p,id,caps} of rows){
    if(p!==prov){prov=p;list.append(el('p','vw-model-prov',p));}
    const row=el('button','vw-model-row');row.type='button';row.setAttribute('role','option');row.setAttribute('aria-selected',String(m===sel));
    const label=el('span','model-details'),features=el('small','model-features');
    label.append(el('span','',nomModel(id)));row.title=m;
    if(id.includes('/'))label.append(el('small','model-source',id));
    if(caps.reasoning)features.append(el('small','vw-model-cap',t('Raona','Reasoning')));
    if(caps.vision)features.append(el('small','vw-model-cap',t('Visió','Vision')));
    if(caps.context>=1000)features.append(el('small','',Math.round(caps.context/1024)+'k'));
    if(features.childElementCount)label.append(features);
    row.append(label);
    if(m===models.work)row.append(el('small','',t('feina','work')));
    // Només per a aquesta conversa: el model per defecte no canvia.
    row.onclick=e=>{e.stopPropagation();state.pickedModel=m===modelDefault()?'':m;repaint();};
    list.append(wrap(row,m));
   }
  };
  filter.oninput=draw;
  filter.onkeydown=e=>{
   if(e.key==='Enter'&&!e.isComposing){e.preventDefault();list.querySelector('.vw-model-row')?.click();}
   if(e.key==='ArrowDown'){e.preventDefault();list.querySelector('.vw-model-row')?.focus();}
  };
  list.onkeydown=e=>{
   if(!['ArrowDown','ArrowUp','Home','End'].includes(e.key))return;
   e.preventDefault();
   const rows=[...list.querySelectorAll('.vw-model-row')],i=rows.indexOf(document.activeElement);
   const target={ArrowDown:i+1,ArrowUp:i-1,Home:0,End:rows.length-1}[e.key];
   if(target<0)filter.focus();else rows[Math.min(target,rows.length-1)]?.focus();
  };
  draw();place();
 }
 // Diverses feines alhora (com dots): mentre el vent treballa en aquest fil, el que escrius
 // entra al torn en curs (/api/winds/steer) i el fa també; si el torn ja s'ha acabat, surt sol després.
 const steerable=()=>{if(state.view!=='chat')return false;const x=turnFor(turns,state.active);return !!x&&x.thread===state.active.id&&x.turn.destination?.id===state.active.id;};
 // El vent d'aquesta conversa respon en un altre fil seu: aquí s'espera (enviar-hi aturaria aquell torn).
 const busyElsewhere=()=>{if(state.view!=='chat')return null;const x=turnFor(turns,state.active);return x&&x.thread!==state.active.id?x:null;};
 async function steerChat(text){
  const dest=turnFor(turns,state.active).turn.destination;input.value='';state.draft='';state.photos=[];paintPhotos();
  state.history.push({from:'user',text,steer:true,optimistic:true});state.toEnd=true;paintHistory();pinChatEnd();paintSend(composer?.querySelector('.vw-send'));
  const body=dest.legacyWind?{kind:'wind',id:dest.wind,text}:{kind:'rotllana',id:dest.id,text};
  const path=dest.legacyWind?'/api/winds/steer?session='+encodeURIComponent(dest.id):'/api/winds/steer';
  const r=await root.api(path,{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)}).catch(()=>null);
  if(r?.status===409){queueAfter(dest.id,[text]);if(!turns.has(dest.id))sendAfter(dest.id);}
  else if(!r?.ok&&state.active?.id===dest.id)fail(new Error(t("No he pogut confirmar si el torn ha rebut la indicació. No l'he repetida.","I couldn't confirm delivery of the guidance. It hasn't been sent again.")));
 }
 // El que no ha arribat a temps: s'envia com a missatge nou quan acaba el torn.
 function queueAfter(thread,texts){state.after=(state.after||[]).concat(texts.filter(Boolean).map(text=>({thread,text})));}
 function sendAfter(thread){
  const i=(state.after||[]).findIndex(x=>x.thread===thread);if(i<0)return;
  const [next]=state.after.splice(i,1);
  if(state.view!=='chat'||state.active?.id!==thread||busyHere()){state.after.unshift(next);return;}
  state.history=state.history.filter(m=>!(m.steer&&m.text===next.text));
  let tries=0;const go=async()=>{if(state.view!=='chat'||state.active?.id!==thread){state.after.unshift(next);return;}if(busyHere()||state.preparing){if(++tries<40){setTimeout(go,250);return;}state.after.unshift(next);return;}const mine=state.preparing={};try{await submitRequest(next.text);}catch(e){fail(e);}finally{if(state.preparing===mine)state.preparing=false;}};setTimeout(go,0);
 }
 const actWhen=iso=>{const d=new Date(iso);if(isNaN(d))return '';return d.toLocaleString(t('ca','en'),{weekday:'short',day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'});};
 // El vent ha obert un xat (de grup, o el d'un sol vent): s'hi va i s'hi diu el que la persona hi volia dir,
 // com si ho hagués escrit allà. Així el grup respon al seu fil, en directe, i si és feina se la reparteix.
 async function followChatAct(a){const cut=String(a.link||'').indexOf(':');if(cut<0)return;const kind=a.link.slice(0,cut),id=a.link.slice(cut+1);
  if(kind==='rot'){state.chats=(await call('/api/winds/rotllanes')).rotllanes||[];const chat=state.chats.find(c=>c.id===id);if(!chat)return;await openChat(chat);}
  else{const w=state.winds.find(x=>x.id===id);if(!w)return;await talkTo(w);}
  if(a.message&&input&&composer&&state.view==='chat'){input.value=a.message;state.draft=a.message;composer.requestSubmit();}
 }
 function turnActsRow(acts){const box=el('div','vw-turn-acts');
  for(const a of acts.list){const card=el('div','vw-turn-act'),copy=el('div','vw-turn-act-copy');
   // Un xat que el vent ha obert (eina wind, group/invite): la fitxa hi torna, sense repetir el missatge d'obertura.
   if(a.kind==='chat'){card.append(el('span','vw-turn-act-icon','👥'));copy.append(el('strong','',t('Xat obert · ','Chat opened · ')+(a.name||'')));if(a.message)copy.append(el('span','',a.message));card.append(copy,btn(t('Obre','Open'),()=>followChatAct({...a,message:''}).catch(fail),'vw-turn-act-undo'));box.append(card);continue;}
   card.append(el('span','vw-turn-act-icon',a.kind==='followup'?'🔁':'🔔'));
   copy.append(el('strong','',(a.kind==='followup'?t('Hi tornarà ','Will check back '):t('Avís programat · ','Reminder set · '))+actWhen(a.at_iso||a.at)));
   if(a.text)copy.append(el('span','',a.text));card.append(copy);
   if(a.id){const undo=btn(t('Desfés','Undo'),async()=>{undo.disabled=true;try{await call('/api/winds/rutines/delete','POST',{id:a.id});acts.list=acts.list.filter(x=>x.id!==a.id);paintHistory();}catch(e){undo.disabled=false;fail(e);}},'vw-turn-act-undo');card.append(undo);}
   box.append(card);}
  return box;}
 // Veu (com dots): dictar al camp, i «Conversa per veu»: escolta, envia sol, llegeix la resposta en veu
 // alta i torna a escoltar fins que l'atures. Escolta i parla amb el model del servidor de Gregal si en té
 // (voice-server.js: /api/voice/transcribe i /api/voice/speech) i, si no, amb la Web Speech API del navegador;
 // la tira i els botons diuen quin dels dos és. Si el servidor falla, la conversa s'atura i es diu per què:
 // no es passa al navegador per darrere. Android: VentsVoice.kt (VoiceConversation), amb la veu del telèfon.
 const Rec=()=>window.SpeechRecognition||window.webkitSpeechRecognition||null;
 const V=()=>root.gregalVoice||null;
 // «Entrada per veu» apagada a Configuració (gregal_fun_voice=0): ni dictat ni conversa per veu, com al Codi.
 const voiceOff=()=>{try{return localStorage.getItem('gregal_fun_voice')==='0';}catch(e){return false;}};
 const listenWith=()=>voiceOff()?'':V()?V().listenEngine():(Rec()?'browser':'');
 const speakWith=()=>V()?V().speakEngine():(window.speechSynthesis?'browser':'');
 const voice={on:false,phase:'',rec:null,play:null,empty:0};
 const voiceLang=()=>t('ca-ES','en-US');
 const speakable=md=>String(md||'').replace(/```[\s\S]*?```/g,' ').split('\n').filter(l=>!/^\s*\|/.test(l)).join('\n').replace(/!\[[^\]]*]\([^)]*\)/g,' ').replace(/\[([^\]]+)]\([^)]*\)/g,'$1').replace(/https?:\/\/\S+/g,' ').replace(/[*_`#>~]+/g,'').replace(/[ \t]+/g,' ').replace(/\n{2,}/g,'\n').trim();
 // onDone(text, error): el text d'una sola frase; '' si no s'ha sentit res. onState: «encoding» quan ja no es grava.
 function listenOnce(onDone,onState){if(listenWith()==='server'){listenServer(onDone,onState);return;}const R=Rec();if(!R){onDone('');return;}try{voice.rec?.abort();}catch{}
  const r=new R();r.lang=voiceLang();r.interimResults=true;r.continuous=false;let fin='';
  r.onresult=e=>{let interim='';for(let i=e.resultIndex;i<e.results.length;i++){const x=e.results[i];if(x.isFinal)fin+=x[0].transcript;else interim+=x[0].transcript;}if(input){input.value=(fin+' '+interim).trim();state.draft=input.value;}};
  r.onerror=()=>{};r.onend=()=>{if(voice.rec===r)voice.rec=null;onDone(fin.trim());};voice.rec=r;try{r.start();}catch{onDone('');}}
 // El mateix amb el model del servidor: es grava fins que calles, es converteix a WAV i es transcriu.
 function listenServer(onDone,onState){try{voice.rec?.abort();}catch{}
  const r=V().hear({auto:true,onState:s=>{if(voice.rec===h)onState?.(s);}}),h={stop:()=>r.stop(),abort:()=>r.abort()};voice.rec=h;
  // Una escolta aturada (o substituïda per una altra) ja no és d'aquesta conversa: hear() en talla la
  // transcripció, i si encara en torna res no s'escriu ni s'envia.
  const mine=()=>{const yes=voice.rec===h;if(yes)voice.rec=null;return yes;},stopped=()=>onDone('',new Error('stopped'));
  r.done.then(got=>{if(!mine()||got.stopped){stopped();return;}onDone(got.text);},error=>{if(!mine()){stopped();return;}voiceFailed(error);onDone('',error);});}
 // Una fallada de la veu (micròfon, o el model del servidor) atura la conversa i es diu tal com és.
 function voiceFailed(error){const why=V()?.micReason(error)||'';stopVoice();
  fail(new Error(why==='denied'?t('el navegador no deixa fer servir el micròfon.','the browser does not allow using the microphone.'):why==='nomic'?t('no s’ha trobat cap micròfon.','no microphone was found.'):why==='unsupported'?t('aquest navegador no pot gravar el micròfon aquí (cal HTTPS o localhost).','this browser cannot record the microphone here (it needs HTTPS or localhost).'):(error?.message||String(error))));}
 function setVoicePhase(phase){voice.phase=phase;paintVoice();}
 function voiceListen(){if(!voice.on)return;setVoicePhase('listening');listenOnce((text,error)=>{if(!voice.on||error)return;if(!text){if(++voice.empty>=2){stopVoice();return;}voiceListen();return;}voice.empty=0;setVoicePhase('thinking');if(input&&composer){input.value=text;state.draft=text;composer.requestSubmit();}},s=>{if(voice.on&&s==='encoding')setVoicePhase('transcribing');});}
 function voiceSpeak(text,then){const clean=speakable(text);if(!clean){then();return;}
  // Amb el model del servidor: «then» (tornar a escoltar) només quan l'àudio ha acabat de sonar.
  if(speakWith()==='server'){setVoicePhase('preparing');const p=V().speak(clean,{onStart:()=>{if(voice.play===p)setVoicePhase('speaking');}});voice.play=p;
   p.done.then(()=>{if(voice.play===p){voice.play=null;then();}},error=>{if(voice.play!==p)return;voice.play=null;if(voice.on)voiceFailed(error);});return;}
  const synth=window.speechSynthesis;if(!synth){then();return;}synth.cancel();const u=new SpeechSynthesisUtterance(clean);u.lang=voiceLang();const v=synth.getVoices().find(x=>x.lang?.toLowerCase().startsWith(t('ca','en')));if(v)u.voice=v;let done=false;const fin=()=>{if(!done){done=true;then();}};u.onend=fin;u.onerror=fin;setVoicePhase('speaking');try{synth.speak(u);}catch{fin();}}
 // La resposta ha arribat: si som en conversa per veu, es llegeix i es torna a escoltar.
 function voiceReply(text){if(!voice.on)return;try{voiceSpeak(text,()=>{if(voice.on)voiceListen();});}catch{if(voice.on)voiceListen();}}
 function startVoice(){if(!listenWith())return;voice.on=true;voice.empty=0;voiceListen();}
 function stopVoice(){voice.on=false;voice.phase='';try{voice.rec?.abort();}catch{}voice.rec=null;try{voice.play?.stop();}catch{}voice.play=null;try{window.speechSynthesis?.cancel();}catch{}paintVoice();}
 // Qui escolta i qui parla, per dir-ho a la tira i als botons.
 const voiceWho=()=>{const l=listenWith(),s=speakWith(),name=e=>e==='server'?t('el teu servidor','your server'):t('el navegador','the browser');return l===s||!s?t('Amb ','With ')+name(l):t('Escolta ','Listens: ')+name(l)+t(' · parla ',' · speaks: ')+name(s);};
 function paintVoice(){const strip=content?.querySelector('.vw-voice-strip'),toggle=composer?.querySelector('.vw-voice-talk');if(toggle){toggle.setAttribute('aria-pressed',String(voice.on));toggle.classList.toggle('is-on',voice.on);}
  if(!strip)return;strip.hidden=!voice.on;if(!voice.on)return;const label={listening:t("T'escolto…",'Listening…'),transcribing:t('Ho transcric…','Transcribing…'),thinking:t('Hi penso…','Thinking…'),preparing:t('Preparo la veu…','Getting the voice ready…'),speaking:t('Et responc…','Answering…')}[voice.phase]||'';strip.querySelector('.vw-voice-label').textContent=label;strip.dataset.phase=voice.phase;
  const who=strip.querySelector('.vw-voice-engine');if(who)who.textContent=voiceWho();const pick=strip.querySelector('.vw-voice-pick');if(pick)pick.hidden=speakWith()!=='server';}
 function voiceButtons(){const out=[];const eng=listenWith();if(!eng)return out;const how=' · '+(eng==='server'?t('es transcriu al teu servidor','transcribed on your server'):t('amb el reconeixement del navegador, que pot enviar l’àudio a un servei extern','with the browser’s recognition, which may send the audio to an outside service'));
  const mic=el('button','vw-voice-mic');mic.type='button';mic.setAttribute('aria-label',t('Dicta','Dictate'));mic.title=t('Dicta','Dictate')+how;mic.innerHTML='<svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v3"/></svg>';
  mic.onclick=()=>{if(voice.rec){try{voice.rec.stop();}catch{}return;}if(mic.classList.contains('is-busy'))return;mic.classList.add('is-on');const before=input?.value||'';listenOnce(text=>{mic.classList.remove('is-on','is-busy');if(input){input.value=(before.trim()+' '+text).trim();state.draft=input.value;input.focus();}},s=>{if(s==='encoding'){mic.classList.remove('is-on');mic.classList.add('is-busy');}});};
  const talk=el('button','vw-voice-talk');talk.type='button';talk.setAttribute('aria-label',t('Conversa per veu','Voice conversation'));talk.title=t('Conversa per veu: parla i et respon en veu alta','Voice conversation: talk and it answers out loud')+' · '+voiceWho();talk.innerHTML='<svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" aria-hidden="true"><path d="M4 10v4M8 7v10M12 4v16M16 7v10M20 10v4"/></svg>';
  talk.setAttribute('aria-pressed',String(voice.on));talk.onclick=()=>voice.on?stopVoice():startVoice();out.push(mic,talk);return out;}
 function voiceStrip(){const strip=el('div','vw-voice-strip');strip.hidden=!voice.on;strip.setAttribute('role','status');const bars=el('span','vw-voice-bars');for(let i=0;i<4;i++)bars.append(el('i'));strip.append(bars,el('span','vw-voice-label',''),el('small','vw-voice-engine',''));
  // La veu del model del servidor es tria aquí; val a partir de la resposta següent.
  const c=V()?.caps()||{};if(c.speech&&(c.voices||[]).length>1){const pick=el('select','vw-voice-pick');pick.setAttribute('aria-label',t('Veu','Voice'));pick.title=t('Veu de la resposta','Voice of the answer');for(const name of c.voices){const o=el('option','',name);o.value=name;pick.append(o);}pick.value=V().voiceName();pick.onchange=()=>V().setVoiceName(pick.value);strip.append(pick);}
  strip.append(btn(t('Atura','Stop'),stopVoice,'vw-voice-stop'));return strip;}
 // Adjuntar a Vents (com a l'Android): una foto o un PDF/Office es puja a /api/office/upload i el missatge en porta
 // la ruta (@ruta, el vent el llegeix) i, si és una foto, la imatge (gregal-image:ID, es veu als dos clients).
 // També enganxant o deixant-hi anar un fitxer. Abans al web no s'hi podia adjuntar res.
 // Les fotos adjuntes esperen a sobre del camp en miniatura: la referència i la ruta s'afegeixen en enviar.
 const PHOTO_REF=/!\[[^\]\n]*\]\(gregal-image:([A-Za-z0-9_-]{4,80})\)[ \t]*(?:@\S+[ \t]*)?/g;
 const photoRefs=()=>state.photos.map(p=>p.ref.trim()+' ').join('');
 function takePhotos(text){return String(text||'').replace(PHOTO_REF,(ref,id)=>{state.photos.push({id,ref});return '';});}
 function paintPhotos(){
  if(!composer)return;composer.querySelector('.vw-photos')?.remove();
  if(state.photos.length){const strip=el('div','vw-photos');for(const p of state.photos){const cell=el('span','vw-photo'),img=el('img');img.alt='';img.setAttribute('data-gregal-img','/api/office/download?id='+p.id);
   const x=btn('×',()=>{state.photos=state.photos.filter(q=>q!==p);paintPhotos();input?.focus();});x.setAttribute('aria-label',t('Treu la foto','Remove the photo'));cell.append(img,x);strip.append(cell);}composer.prepend(strip);}
  input?.oninput?.();
 }
 const ATTACH_RE=/\.(pdf|docx|xlsx|pptx|png|jpe?g|webp|gif|heic|heif)$/i;
 async function attachFiles(files){for(const f of files){if(!ATTACH_RE.test(f.name||'')){fail(new Error(t('Només fotos, PDF, Word, Excel o PowerPoint.','Only photos, PDF, Word, Excel or PowerPoint.')));continue;}
   if(f.size>25*1024*1024){fail(new Error(t('El fitxer passa de 25 MB.','The file is over 25 MB.')));continue;}
   if(status)status.textContent=t('Pujant ','Uploading ')+f.name+'…';
   try{const buf=new Uint8Array(await f.arrayBuffer());let bin='';for(let i=0;i<buf.length;i+=0x8000)bin+=String.fromCharCode.apply(null,buf.subarray(i,i+0x8000));
    const r=await root.api('/api/office/upload',{method:'POST',body:JSON.stringify({name:f.name,data:btoa(bin)})});if(!r.ok)throw new Error((await r.text()).trim()||'HTTP '+r.status);const d=await r.json();
    const img=/\.(png|jpe?g|webp|gif|heic|heif)$/i.test(d.name||f.name);const at='@'+d.path+' ';
    if(img){state.photos.push({id:d.id,ref:'!['+(d.name||f.name).replace(/[\[\]]/g,'')+'](gregal-image:'+d.id+') '+at});paintPhotos();input?.focus();}
    else if(input){input.value=(input.value.trim()?input.value.replace(/\s*$/,' '):'')+at;input.dispatchEvent(new Event('input'));input.focus();}
    if(status)status.textContent='';}catch(e){if(status)status.textContent='';fail(e);}}}
 function attachButton(){const b=btn('',()=>{const p=document.createElement('input');p.type='file';p.multiple=true;p.accept='image/*,.pdf,.docx,.xlsx,.pptx';p.onchange=()=>attachFiles([...p.files]).catch(fail);p.click();},'vw-attach');b.append(icon('clip'));b.title=t('Adjunta una foto o un document','Attach a photo or a document');b.setAttribute('aria-label',b.title);
  if(input&&!input.dataset.attach){input.dataset.attach='1';input.addEventListener('paste',e=>{const fs=[...(e.clipboardData?.files||[])];if(fs.length){e.preventDefault();attachFiles(fs).catch(fail);}});
   composer?.addEventListener('dragover',e=>{if(e.dataTransfer?.types?.includes('Files'))e.preventDefault();});composer?.addEventListener('drop',e=>{const fs=[...(e.dataTransfer?.files||[])];if(fs.length){e.preventDefault();attachFiles(fs).catch(fail);}});}
  return b;}
 function paintSend(button){
  if(!button)return;
  const away=busyElsewhere();
  if(input&&button.closest('.vw-composer')===composer){input.placeholder=steerable()?t('Demana-li una altra cosa mentre treballa…','Ask for something else while it works…'):away?t('Encara respon en una altra conversa…','Still answering in another conversation…'):state.view==='task'?input.placeholder:t('Què tens al cap?','What’s on your mind?');input.setAttribute('aria-label',input.placeholder);}
  // Mentre treballa: amb text, «Afegeix-ho» (diverses feines alhora); buit, el quadrat d'aturar.
  // Només el torn d'aquesta conversa: un altre vent que treballa no hi compta.
  const busy=busyHere(),stop=busy&&!(steerable()&&(input?.value.trim()||state.photos.length)),adding=busy&&!stop;
  // Ja s'ha demanat d'aturar: el botó ho diu i no es torna a prémer. Un torn encara a la cua (un altre torn del vent
  // té el torn) s'atura quan comença; abans el quadrat no feia res visible.
  const stopping=stop&&!!turnFor(turns,state.active)?.turn?.stopping;
  button.replaceChildren();button.type=stop?'button':'submit';button.dataset.busy=String(stop);button.dataset.empty=String(!stop&&!(input?.value||'').trim());button.disabled=stopping;
  const label=stopping?t('Aturant… (si encara és a la cua, s’atura quan comenci)','Stopping… (if it is still queued, it stops when it starts)'):stop?(away?t('Atura la resposta de l’altra conversa','Stop the answer in the other conversation'):t('Atura la resposta','Stop response')):adding?t('Afegeix-ho a la feina','Add it to the work'):t('Envia','Send');button.setAttribute('aria-label',label);button.title=label;
  const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');svg.setAttribute('viewBox','0 0 24 24');svg.setAttribute('aria-hidden','true');
  const shape=document.createElementNS(svg.namespaceURI,stop?'rect':'path');
  if(stop){for(const [key,value]of Object.entries({x:6,y:6,width:12,height:12,rx:2,fill:'currentColor'}))shape.setAttribute(key,value);}
  else{shape.setAttribute('d','M21 3 10.5 13.5M21 3l-6.5 18-4-7.5L3 9.5z');shape.setAttribute('fill','none');shape.setAttribute('stroke','currentColor');shape.setAttribute('stroke-width','2');shape.setAttribute('stroke-linecap','round');shape.setAttribute('stroke-linejoin','round');}
  svg.append(shape);button.append(svg);button.onclick=stop?()=>{
   if(state.view!=='chat'){root.gregalWindRunner?.stop();return;}
   const x=turnFor(turns,state.active);if(!x)return;
   x.turn.stopping=true;paintSend(button);
   stopChat(x.turn).catch(fail);
  }:null;
 }
 // Superfície de lectura (B1): una taula, un bloc de codi o un text llarg no van dins d'una bombolla.
 // Nom d'eina → què fa, en llenguatge pla (el mateix que windProgressLabel a Android).
 const stepLabel=(tool,winds)=>{const n=String(tool||'').toLowerCase();
  if(/^(read|glob|grep|files|symbols|lsp|ls|read_file|search_files|read_image)$/.test(n))return t('Llegint fitxers','Reading files');
  if(/^(write|edit|patch|write_file)$/.test(n))return t('Escrivint fitxers','Writing files');
  if(/^(bash|terminal|shell|bash_background|bash_output)$/.test(n))return t('Executant una ordre','Running a command');
  if(n==='web_search'||n==='web_images')return t('Cercant al web','Searching the web');
  if(n==='web_fetch')return t('Llegint una web','Reading a page');
  if(n==='browser'||n==='viewer')return t('Navegant','Browsing');
  if(/^remind/.test(n))return t('Programant un recordatori','Scheduling a reminder');
  if(n==='watch')return t('Preparant una vigilància','Setting up a watch');
  if(n==='calendar')return t('Mirant el calendari','Checking the calendar');
  if(n==='mail')return t('Mirant el correu','Checking mail');
  // 162: el servidor diu a quins vents pregunta (ids del magatzem, mai els arguments de l'eina).
  if(n==='wind'&&winds?.length===1){const w=state.winds.find(x=>x.id===winds[0]);if(w)return t('Preguntant a '+w.name,'Asking '+w.name);}
  if(n==='wind'&&winds?.length>1)return t('Preguntant a '+winds.length+' vents','Asking '+winds.length+' winds');
  if(n==='wind'||n==='delegate')return t('Consultant un especialista','Asking a specialist');
  if(/^(notes|knowledge_)/.test(n))return t('Mirant les notes','Checking notes');
  if(/^(pdf_|office_)/.test(n))return t('Treballant amb un document','Working on a document');
  return t('Fent servir una eina','Using a tool');};
 // Passos seguits iguals es compten un cop («Llegint fitxers ×3»).
 const workSteps=list=>{const out=[];for(const x of list||[]){const label=stepLabel(x.tool,x.winds),last=out[out.length-1];if(last&&last.label===label&&last.done&&x.done)last.n++;else out.push({label,done:!!x.done,n:1,winds:x.winds});}return out;};
 const nearChatEnd=box=>box.scrollHeight-box.clientHeight-box.scrollTop<64;
 // Acabes d'enviar: el xat es queda enganxat al final mentre el vent respon, encara que alguna cosa
 // hi canviï d'alçada sense repintar el fil (la targeta d'un encàrrec a dalt, una foto que carrega, la
 // resposta que creix). Abans només baixava en pintar i, en canviar l'alçada després, calia fer scroll.
 // Es deixa anar quan puges tu (roda, dit, tecles), canvies de fil o fa una estona que no passa res.
 let pinLoop=0,pinThread=null,pinQuiet=0;
 function pinChatEnd(){pinThread=state.active?.id??null;pinQuiet=0;if(pinLoop)return;
  let inStep=false;const step=()=>{if(inStep)return;inStep=true;try{pinStep();}finally{inStep=false;}};const pinStep=()=>{const box=messages;if(pinThread===null)pinThread=state.active?.id??null;if(!box?.isConnected||state.view!=='chat'||(state.active?.id??null)!==pinThread){pinLoop=0;pinThread=null;return;}
   const gap=box.scrollHeight-box.clientHeight-box.scrollTop,now=Date.now();if(gap>1)box.scrollTop=box.scrollHeight;
   if(gap>1||box.querySelector('.vw-pending'))pinQuiet=now;else if(!pinQuiet)pinQuiet=now;else if(now-pinQuiet>2500){pinLoop=0;pinThread=null;return;}
   pinLoop=requestAnimationFrame(step);};
  pinLoop=requestAnimationFrame(step);}
 function unpinChatEnd(){if(pinLoop&&typeof cancelAnimationFrame==='function')cancelAnimationFrame(pinLoop);pinLoop=0;pinThread=null;}
 if(typeof document!=='undefined'&&document.addEventListener){const inChat=e=>e.target?.closest?.('.vw-messages');
  document.addEventListener('wheel',e=>{if(e.deltaY<0&&inChat(e))unpinChatEnd();},{passive:true});
  document.addEventListener('touchmove',e=>{if(inChat(e))unpinChatEnd();},{passive:true});
  document.addEventListener('pointerdown',e=>{if(e.target?.classList?.contains('vw-messages'))unpinChatEnd();});
  document.addEventListener('keydown',e=>{if(['PageUp','Home','ArrowUp'].includes(e.key)&&!e.target?.closest?.('textarea,input,[contenteditable]'))unpinChatEnd();});}
 // Un agent de la Tempesta: nom, model, estat i, a sota, què fa (desc_ca/desc_en; les veus d'una rotllana no en porten).
 function tempestaAgentRow(a){const r=el('div','vw-tempesta-agent vw-tempesta-'+a.state);r.append(el('span','vw-tempesta-dot'),el('strong','',a.ca?t(a.ca,a.en):a.label),el('small','',String(a.model||'').replace(/^.*\//,'')),el('span','vw-tempesta-state',a.state==='working'?t('treballant','working'):a.state==='done'?'✓':a.state==='waiting'?t('espera','waiting'):t('no ha pogut','failed')));const lang=ca()?'ca':'en',desc=root.gregalCrewProgress?root.gregalCrewProgress.agentLine(a,lang):a.desc_ca?t(a.desc_ca,a.desc_en):'';if(desc){r.title=desc;r.append(el('span','vw-tempesta-desc',desc));}return r;}
 root.gregalWindChat.tempestaAgentRow=tempestaAgentRow;
 // 144: la resposta en directe és un sol node que creix al seu lloc. Abans es refeia sencer a cada tanda de
 // tokens (la cara i els punts tornaven a començar i l'alçada saltava). El que només hi és mentre treballa
 // (la tempesta, els passos i l'estat) va sota el text: en acabar se'n va sense moure res de dalt.
 // Only real model/tool events advance this clock. Pings just keep SSE open.
 function updateProgress(p,data,now=Date.now()){
  if(!data?.phase)return;
  p.status=data.phase;
  p.lastEvent=now-Math.max(0,Number(data.idle_ms)||0);
  if(data.elapsed_ms!=null)p.t0=now-Math.max(0,Number(data.elapsed_ms)||0);
  if(data.step)p.step=data.step;
  p.currentTool=data.phase==='tool'?data.tool:'';
 }
 function progressLabel(p){
  if(p.syncLost)return t('No es pot consultar el torn','Cannot reach the running turn');
  switch(p.status){
   case 'waiting':return t('Esperant torn','Waiting for a slot');
   case 'preparing':return t('Preparant el context','Preparing context');
   case 'choosing':return t('Triant qui respon','Choosing a speaker');
   case 'preparing_tool':return t('Preparant una eina','Preparing a tool call');
   case 'model':return t('Esperant resposta del model','Waiting for the model');
   case 'thinking':return t('El model està raonant','Model is reasoning');
   case 'responding':return t('El model està responent','Model is responding');
   case 'retry':return t('Reintentant la connexió amb el model','Retrying the model connection');
   case 'fallback':return t('Provant el model alternatiu','Trying the fallback model');
   case 'tool':return stepLabel(p.currentTool);
   case 'tool_done':return t('Eina finalitzada','Tool finished');
   case 'learning':return t('Actualitzant la memòria','Updating memory');
  }
  return p.resumed?t('Esperant novetats del torn','Waiting for turn updates'):'';
 }
 function paintPending(){
  paintMark();if(!messages||state.view!=='chat')return;const pending=pendingOf(state.active?.id);let row=messages.querySelector('.vw-pending');
  if(!pending||pending.thread!==state.active?.id){row?.remove();state.encHere=null;if(pendingTick){clearTimeout(pendingTick);pendingTick=0;}return;}
  // Senyal de vida (F7): el temps des que va començar, a partir de 5 s, i un
  // repintat per segon mentre esperem (abans «Cercant informació» es quedava
  // quiet 30-60 s i semblava penjat).
  if(!pending.t0)pending.t0=Date.now();
  // L'encàrrec d'aquest fil (winds-encarrecs.js, onHere): el temps des que va començar de debò (no des que
  // s'ha obert la pàgina), el seu rastre si el fil s'ha reobert i «Atura».
  const enc=state.encHere?.thread===pending.thread?state.encHere:null,began=Date.parse(enc?.item.created||'');
  if(began>0&&began<pending.t0)pending.t0=began;
  if(!pendingTick)pendingTick=setTimeout(()=>{pendingTick=0;schedulePending();},1000);
  const follow=nearChatEnd(messages),wind=state.winds.find(w=>w.id===pending.wind);
  if(!row){row=el('article','vw-message vw-pending');const copy=el('div','vw-pending-copy'),activity=el('div','vw-thinking'),dots=el('span','vw-thinking-dots');dots.setAttribute('aria-hidden','true');for(let i=0;i<3;i++)dots.append(el('i'));activity.append(el('span'),dots);copy.append(el('strong'),activity);row.append(copy);if(asksBox?.parentNode===messages)asksBox.before(row);else messages.append(row);}
  // El rastre va just després de l'estat: copy.lastChild ja no és l'estat (l'etiqueta es quedava al primer pas).
  const copy=row.querySelector(':scope > .vw-pending-copy'),activity=copy.querySelector('.vw-thinking'),lineOf=()=>activity.closest('.vw-trace')||activity;
  // La cara només es refà si parla un altre vent o li canvia l'humor.
  const who=soloWind()?'':(wind?.id||'')+' '+(root.gregalWinds.moodOf?.(pending)||'');
  if(row.dataset.face!==who){row.dataset.face=who;if(row.firstChild!==copy)row.firstChild.remove();if(who)row.prepend(face(wind,pending,20));}
  if(wind&&hex6(wind.color))row.style.setProperty('--vw-wind',wind.color);
  copy.firstChild.textContent=wind?.name||t('Els teus vents','Your winds');
  const phases={writing:t('Escrivint la resposta','Writing the response'),thinking:t('Preparant la resposta','Preparing a response'),searching:t('Cercant informació','Searching for information'),scheduling:t('Preparant el recordatori','Preparing the reminder'),working:t('Treballant en la resposta','Working on the response')};
  activity.setAttribute('role',pending.text?'presentation':'status');
  // A crew posts each message to the thread (followCrew repaints it) and also streams it as tokens: if the
  // history already shows this text, the live bubble keeps only the dots instead of a second copy.
  const flat=x=>String(x||'').replace(/\s+/g,' ').trim();
  const already=!!pending.text&&state.history.some(h=>h.from!=='user'&&flat(withoutSpeaker(h.text,wind?.name||h.speaker_name))===flat(withoutSpeaker(pending.text,wind?.name)));
  const writing=!!pending.text&&!already;
  const going=turns.get(pending.thread)?.turn;let stop=row.querySelector(':scope > .vw-pending-stop');
  if(!stop){stop=el('button','vw-pending-stop',t('Atura','Stop'));stop.type='button';row.append(stop);}
  stop.hidden=writing||!(enc?.stop||going?.started);stop.disabled=!!going?.stopping;
  stop.onclick=()=>{stop.disabled=true;if(enc?.stop)enc.stop().then(ok=>{if(!ok)stop.disabled=false;});else if(going){going.stopping=true;stopChat(going).catch(e=>{going.stopping=false;stop.disabled=false;fail(e);});}};
  const steps=workSteps(pending.steps),live=steps.find(x=>!x.done);
  const secs=Math.floor((Date.now()-pending.t0)/1000);
  const temps=writing||secs<5?'':' · '+(root.gregalWindTrace?root.gregalWindTrace.elapsed(secs*1000):secs+'s');
  // Amb el rastre, l'eina que corre diu sobre què («Executant: npm test»).
  const T=root.gregalWindTrace,trace=pending.trace?.items.length||!enc?.s?pending.trace:enc.s,run=T&&trace?T.running(trace):null,runLabel=run?.kind==='tool'?T.nowLabel(ca()?'ca':'en',run.tool,T.target(run.tool,run.args)):T&&enc?.item.now_tool?T.nowLabel(ca()?'ca':'en',enc.item.now_tool,enc.item.now):'';
  const idle=Math.floor((Date.now()-(pending.lastEvent||pending.t0))/1000);
  const label=going?.stopping?t('Aturant el torn','Stopping turn'):runLabel||live?.label||progressLabel(pending)||(writing?phases.writing:phases[pending.phase]||phases.thinking);
  const step=pending.step>1?t('Pas ','Step ')+pending.step+' · ':'';
  activity.firstChild.textContent=step+label+temps.replace(/(\d)m (\d)/g,'$1m\u00a0$2');
  let delay=copy.querySelector('.vw-progress-delay');
  if(idle<30||enc?.item.now_tool)delay?.remove();
  else{
   if(!delay){delay=el('div','vw-progress-delay');copy.append(delay);}
   const duration=T?T.elapsed(idle*1000):idle+'s';
   delay.textContent=t('Fa '+duration+' que no hi ha cap actualització.','No progress update for '+duration+'.');
  }
  // A qui pregunta: la seva cara al costat del pas.
  for(const old of activity.querySelectorAll('.vw-asking'))old.remove();
  const asked=writing?[]:(live?.winds||[]).map(id=>state.winds.find(w=>w.id===id)).filter(Boolean);
  if(asked.length){const box=el('span','vw-asking');box.setAttribute('aria-hidden','true');for(const w of asked.slice(0,4))box.append(face(w,null,20));activity.lastChild.before(box);}
  for(const old of copy.querySelectorAll('.vw-tempesta'))old.remove();
  for(const old of copy.querySelectorAll('.vw-steps'))old.remove();
  // Streamed text is formatted as it arrives, like the finished message it becomes; only its own body changes.
  const liveText=x=>choicesStrip(withoutSpeaker(x,wind?.name)).replace(/```(?:chart|gregal-plot)\n[\s\S]*?```/g,'\n_'+t('Preparant un gràfic…','Preparing a chart…')+'_\n').replace(/```(?:gregal-[a-z]+|chart)[ \n](?![\s\S]*```)[\s\S]*$/,'\n_'+t('Preparant la targeta…','Preparing the card…')+'_\n');
  const md=(n,x)=>{if(root.gregalMD)n.innerHTML=root.gregalMD.render(x);else n.textContent=x;};
  // El que ha dit abans de les eines, en petit, damunt dels passos.
  const said=(pending.said||[]).map(liveText).filter(x=>x.trim());let saidBox=copy.querySelector('.vw-said');
  if(!said.length)saidBox?.remove();
  else{if(!saidBox){saidBox=el('div','vw-said');copy.firstChild.after(saidBox);}
   const key=JSON.stringify(said);if(saidBox.shown!==key){saidBox.shown=key;saidBox.replaceChildren(...said.map(x=>{const n=el('div','vw-message-text vw-narration');md(n,x);return n;}));}}
  let body=copy.querySelector('.vw-stream-text');
  if(!writing)body?.remove();
  else{if(!body){body=el('div','vw-message-text vw-stream-text');lineOf().before(body);}
   // A ritme (stream-reveal.js): el text avança suau, no a les tandes en què arriba.
   const st=pending.reveal||(pending.reveal={}),vis=root.gregalReveal?root.gregalReveal(st,pending.text):pending.text;
   if(st.more&&!revealTimer)revealTimer=setTimeout(()=>{revealTimer=0;schedulePending();},33);
   const shown=liveText(vis);
   if(body.shown!==shown){body.shown=shown;md(body,shown);}}
  // Tempesta (winds_tempesta.go): què fa cada agent, i quan escriu la síntesi, que les ajunta.
  if(Array.isArray(pending.tempesta)&&pending.tempesta.length&&!root.gregalGabinet?.has(pending.thread)){const box=el('div','vw-tempesta');const n=pending.tempesta.length,done=pending.tempesta.filter(a=>a.state!=='working').length;box.append(el('div','vw-tempesta-head',done<n?t(n+' vents hi treballen alhora','The '+n+' winds are on it at once'):t('Ajuntant el que han trobat','Merging what they found')));for(const a of pending.tempesta)box.append(tempestaAgentRow(a));lineOf().before(box);}
  // Com dots o Duet: el que ja ha fet, en una línia discreta.
  // Amb el rastre, el bloc que s'obre (el mateix que el d'un encàrrec en segon pla) fa de línia de passos.
  // Com Claude o Codex: la línia que diu què fa ara és la mateixa que, clicada, obre els passos.
  let traceBox=copy.querySelector(':scope > .vw-trace');const traced=!!(T&&trace?.items.length);
  if(!traced){if(traceBox)traceBox.replaceWith(activity);}else{if(!traceBox){traceBox=T.block({live:true});activity.replaceWith(traceBox);traceBox.querySelector('.vw-trace-now').append(activity);}T.paint(traceBox,trace);}
  const doneSteps=traced?[]:steps.filter(x=>x.done);
  if(doneSteps.length){const trail=el('div','vw-steps');trail.setAttribute('aria-label',t('Passos fets','Steps done'));for(const x of doneSteps.slice(-4))trail.append(el('span','vw-step',x.label+(x.n>1?' ×'+x.n:'')));if(doneSteps.length>4)trail.prepend(el('span','vw-step vw-step-more','+'+(doneSteps.length-4)));lineOf().before(trail);}
  if(follow)messages.scrollTop=messages.scrollHeight;
 }
 // Un cop per fotograma: les tandes de tokens que arriben entre dos es pinten juntes.
 function schedulePending(){
  if(pendingTimer)return;
  pendingTimer=requestAnimationFrame(()=>{pendingTimer=0;paintPending();});
 }
 async function stopChat(turn){
  if(!turn.started||turn.cancelSent||turn.finished)return;
  turn.cancelSent=true;
  const destination=turn.destination;
  try{
   const url=destination.legacyWind?'/api/winds/cancel?session='+encodeURIComponent(destination.id):'/api/winds/cancel';
   const status=await call(url,'POST',destination.legacyWind?{wind:destination.wind}:{rotllana:destination.id});
   if(status.aturat===false)throw new Error(t("El torn no s'ha aturat.","The turn was not stopped."));
  }
  catch(error){turn.cancelSent=false;turn.stopping=false;paintSend(composer?.querySelector('.vw-send'));throw error;}
 }
 async function streamChat(destination,text,turn,progress={}){
  turn.destination=destination;paintSend(composer?.querySelector('.vw-send'));
  if(turn.stopping)return {cancelat:true};
  // Una proposta («choices») la continua qui l'ha feta, també en una conversa en grup.
  // «Continua» (turn.cont): reprèn l'última resposta parcial amb pressupost nou, sense missatge nou.
  const payload=destination.legacyWind
   ? {wind:destination.wind,session:destination.id,message:turn.cont?'':text,...(turn.cont?{continue:true}:{}),
      ...(!turn.cont&&state.tempesta?{tempesta:true}:{}),...(state.pickedModel?{model:state.pickedModel}:{})}
   : {rotllana:destination.id,message:turn.cont?'':text,...(turn.cont?{continue:true}:{}),
      ...((turn.cont?turn.cont.wind:state.replyOnce||state.replyTo)?{wind:turn.cont?turn.cont.wind:state.replyOnce||state.replyTo}:{})};
  if(!turn.cont)state.replyOnce=null;
  let response;
  try {
   response=await root.api(destination.legacyWind?'/api/winds/chat/stream':'/api/winds/rotllana/stream',
     {method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(payload)});
  } catch(error) {turn.lost=true;throw error;}
  if([408,502,503,504].includes(response?.status)||(response?.ok&&!response.body))turn.lost=true;
  return readTurn(destination,turn,progress,response);
 }
 async function readTurn(destination,turn,progress,response){
  // El motiu del servidor (model que ja no hi és, conversa que no existeix, colla ocupada): abans sempre «No s’ha pogut iniciar».
  if(!response.ok||!response.body){let why='';try{why=(await response.text()).trim();try{why=JSON.parse(why).error||why;}catch(e){}}catch(e){}throw new Error((why&&root.gregalFriendlyRunError(why.slice(0,300)))||t('No s’ha pogut iniciar la resposta.','Could not start the response.'));}
  const reader=response.body.getReader(),decoder=new TextDecoder();let buffer='',result=null;
  // El servidor envia un «ping» cada 10 s. Si en 45 s no arriba res, la connexió és morta (el mòbil ha adormit la pàgina,
  // ha caigut la wifi): es deixa de llegir i la conversa es torna a obrir. Abans es quedava «Treballant…» fins a recarregar.
  let quiet=0;const every=typeof setInterval==='function'?setInterval:null,stopEvery=typeof clearInterval==='function'?clearInterval:()=>{};const watchdog=every?every(()=>{if(++quiet>=9){turn.lost=true;stopEvery(watchdog);reader.cancel().catch(()=>{});}},5000):0;
  try{while(true){let chunk;try{chunk=await reader.read();}catch(e){if(result)break;turn.lost=true;throw e;}quiet=0;if(chunk.done)break;buffer+=decoder.decode(chunk.value,{stream:true}).replace(/\r\n/g,'\n');let end;
   while((end=buffer.indexOf('\n\n'))>=0){const frame=buffer.slice(0,end);buffer=buffer.slice(end+2);const lines=frame.split('\n'),kind=lines.find(l=>l.startsWith('event:'))?.slice(6).trim(),raw=lines.filter(l=>l.startsWith('data:')).map(l=>l.slice(5).trimStart()).join('\n');if(!raw)continue;const data=JSON.parse(raw);
    if(kind==='phase'||(kind==='activity'&&data.phase==='learning')){turn.started=true;if(turn.stopping)stopChat(turn).catch(fail);}
    if(kind==='error'&&data.cancelat){result=data;continue;}
    if(kind==='error')throw new Error(root.gregalFriendlyRunError(data.error)||t('La resposta s’ha interromput.','The response was interrupted.'));
    if(kind==='done'){result=data;continue;}
    if(kind==='steer_unread'){queueAfter(destination.id,data.texts||[]);continue;}
    // Un vent espera una resposta (aprovació o pregunta): el torn està aturat fins que contestes.
    // El vent fa servir l'ordinador (o hi espera la persona): es veu en directe al costat del xat, un cop per torn.
    if((kind==='activity'&&data.phase==='tool'&&/^(browser|viewer)$/.test(data.tool)&&!turn.computer)||((kind==='approve_request'||kind==='question_request')&&data.type==='handoff')){turn.computer=true;const p=paneOf(destination.id);p.last='computer';if(p.closed)p.fresh=true;else openLocalComputer();syncPaneToggle();}
    if(kind==='approve_request'||kind==='question_request'){updateAsk(data.key, data);continue;}
    if(kind==='ask_resolved'){updateAsk(data.key);continue;}
    // El vent ha escrit un document viu (scope «mine»): s'obre al panell lateral (docs-panel.js).
    // Si la persona ha tancat el lateral en aquest xat, es queda tancat i el botó hi posa un punt (126).
    if(kind==='doc_changed'){const p=paneOf(destination.id);p.doc={id:data.id,scope:data.scope||''};p.last='docs';if(p.closed)p.fresh=true;else root.gregalDocs?.changed(data);syncPaneToggle();continue;}
    // A group voice finished and is already saved: show it in place before the next voice starts.
    if(kind==='reply'){if(Array.isArray(data.history)){progress.history=data.history;const pp=pendingOf(destination.id);if(pp){pp.text='';pp.said=[];}if(state.view==='chat'&&state.active?.id===destination.id){state.history=data.history;paintHistory();}}continue;}
    const pending=pendingOf(destination.id);if(!pending)continue;
    if(kind==='refocus'||(kind==='activity'&&data.phase==='refocusing')){pending.text='';pending.reveal={};pending.status='';schedulePending();}
    // El que el vent diu abans de cridar eines («Buscaré…») es queda a la vista, discret, fins que arriba la
    // resposta (el servidor també el desa al fil, wind_narration.go). Abans cada fase nova l'esborrava.
    if(kind==='token'||kind==='trace'||kind==='tempesta'||kind==='phase')pending.lastEvent=Date.now();
    if(kind==='token'&&data.token)pending.status='responding';
    if(kind==='phase'){pending.status='';const speaker=data.phase.startsWith('speaker:');if(speaker){const next=data.phase.slice(8);if(pending.wind&&pending.wind!==next)pending.voices=(pending.voices||1)+1;const changed=pending.wind!==next;pending.wind=next;pending.said=[];if(changed)paintWorking();}else if(pending.text.trim())(pending.said||(pending.said=[])).push(pending.text);pending.phase=speaker?'thinking':data.phase;pending.text='';pending.reveal={};}
    else if(kind==='tempesta'){pending.tempesta=data.agents||[];}
    else if(kind==='token')pending.text+=data.token||'';
    // El rastre (trace): el que pensa i cada eina amb els arguments i el resultat, al bloc que s'obre (winds-trace.js).
    else if(kind==='trace'){const T=root.gregalWindTrace;if(!T||!T.apply(pending.trace||(pending.trace=T.create()),data))continue;}
    // Passos de feina (només el nom de l'eina: el servidor no envia arguments ni rutes).
    else if(kind==='activity'){updateProgress(pending,data);const steps=pending.steps||(pending.steps=[]);if(data.phase==='tool'&&data.tool)steps.push({tool:data.tool,winds:data.winds,done:false});else if(data.phase==='tool_done'){const open=steps.find(x=>!x.done&&(!data.tool||x.tool===data.tool));if(open)open.done=true;}}
    schedulePending();
   }
   if(buffer.length>1000000)throw new Error(t('La resposta és massa gran.','The response is too large.'));
  }}finally{stopEvery(watchdog);if(!result){try{await reader.cancel();}catch{}}reader.releaseLock();}
  if(!result){turn.lost=true;throw new Error(t("He perdut la connexió. Comprovo el fil sense tornar a enviar la petició.","Lost the connection. Checking the chat without sending the request again."));}
  return result;
 }
 // La portada d'inici, com a l'Android (VentsStart.kt) i com Claude o ChatGPT: les cares dels vents,
 // la salutació, el compositor i les converses recents. Cada tema nou és una conversa nova amb
 // Gregal; abans (B14) la portada era un sol fil amb Gregal que no s'acabava mai.
 function home(){
  content.classList.add('vw-home');
  // Portada tranquil·la (2026-12): primer la salutació i el camp d'escriure,
  // que és el que hi has vingut a fer; a sota, discrets, Gregal i els vents que
  // fas servir més (cara i nom; l'especialitat, al títol) i un enllaç a tots.
  // Abans era un mur de 23 cares amb 23 píndoles de color i el camp quedava a
  // baix de tot, mig fora de la pantalla.
  // La mateixa salutació que Codi (i18n.js, salutacio).
  const welcome=el('div','vw-welcome');welcome.append(el('h1','',root.gregalGreeting()),el('p','',t('Pregunta, encarrega o planifica. Els vents s’encarreguen de la resta.','Ask, delegate or plan. Your winds take care of the rest.')));content.append(welcome);
  const host=state.winds.find(w=>w.id==='gregal');
  if(host){
   const portrait=btn('',()=>openFromHome(host),'vw-portrait');
   portrait.setAttribute('aria-label',t('Parla amb ','Talk to ')+host.name);
   portrait.append(clay(host,root.gregalWinds.face(host,false,waitMood(host))));
   welcome.prepend(portrait);
  }
  addComposer(!!state.active?.project);
  const row=el('div','vw-start-winds');
  const faces=el('div','vw-start-faces');faces.setAttribute('aria-label',t('Els teus vents','Your winds'));
  // 132: cada cara respira desfasada de les altres (3,6 s, com a l'Android) i, si la toques, vola fins al xat.
  for(const [i,w] of usualWinds(5).entries()){const n=btn('',async()=>{flyFrom=n.firstChild;try{await openFromHome(w);}finally{flyFrom=null;}},'vw-start-face');n.style.setProperty('--vw-breath',-(i*1.3%3.6).toFixed(1)+'s');n.append(clay(w,root.gregalWinds.face(w,false,waitMood(w))),el('span','',w.name));newsDot(n,w);const role=roleName(w);n.title=role?w.name+' · '+role:w.name;faces.append(n);}
  // Al mòbil la fila llisca: s'esvaeix només pel costat on queden cares amagades.
  const edge=()=>{faces.dataset.fade=[faces.scrollLeft>1&&'start',faces.scrollLeft+faces.clientWidth<faces.scrollWidth-1&&'end'].filter(Boolean).join(' ');};
  faces.addEventListener('scroll',edge,{passive:true});new ResizeObserver(edge).observe(faces);
  row.append(faces);
  if(state.winds.length>5)row.append(btn(t('Tots els vents','All winds')+' · '+state.winds.length,()=>route('crew'),'vw-start-all'));
  content.append(row);busyDots();loadAsks();
  agentOffer(content);
  // Exemples per començar i les converses recents (a l'escriptori ja són a la barra: vents.css les amaga; al mòbil, els exemples cedeixen el lloc).
  const prompts=el('div','vw-prompts');
  if(root.gregalWindDraft&&state.squad!=='software'&&state.squad!=='data'){
    const draft=btn(t('Redacta un text','Draft some text'),()=>{
      const prefix=t('/redacta ','/draft ');
      if(!/^\/(?:redacta|draft)(?:\s|$)/iu.test(input.value))input.value=prefix+input.value.trimStart();
      input.dispatchEvent(new Event('input'));input.focus();input.setSelectionRange(input.value.length,input.value.length);
    },'vw-prompt vd-prompt');
    draft.title=t('Un esborrany sense eines ni memòria personal.','Write a draft without tools or personal memory.');
    prompts.append(draft);
  }
  for(const [a,b]of state.squad==='data'?[['Analitza aquestes dades','Analyze this data'],['Compara dos models','Compare two models'],['Explora una sèrie temporal','Explore a time series']]:state.squad==='software'?[['Crea una web','Create a website'],['Revisa aquest projecte','Review this project'],['Comprova la seguretat','Check security']]:[['Ajuda’m a triar','Help me choose'],['Organitzem la setmana','Let’s organize the week']])prompts.append(btn(t(a,b),()=>{input.value=t(a,b)+' ';input.focus();},'vw-prompt'));content.append(prompts);
  root.gregalDesk?.assistant({content,route,state});
  startRecent();
 }
 // Les converses recents (/api/winds/threads, de la més nova a la més vella): títol, vent i data.
 function startRecent(){
  const list=(state.solo||[]).filter(th=>state.winds.some(w=>w.id===th.wind));if(!list.length)return false;
  const box=el('section','vw-start-recent');box.append(el('h2','',t('Converses recents','Recent conversations')));
  for(const th of list){const w=state.winds.find(w=>w.id===th.wind),row=btn('',()=>openThread(w,th.name),'vw-start-row'),copy=el('span','vw-start-row-copy');copy.append(el('strong','',cleanTitle(th.title)||w.name),el('small','',[w.name,root.gregalNotes?.dayText(th.at,ca()?'ca':'en')].filter(Boolean).join(' · ')));row.append(face(w),copy);box.append(row);}
  content.append(box);return true;
 }
 // El torn que aquest client té en marxa (amb `w`, només si és d'aquest vent).
 const running=w=>{for(const x of turns.values())if(x.turn&&x.pending&&(!w||x.pending.wind===w.id||x.key==='wind:'+w.id))return x.pending;return null;};
 // Després d'una connexió perduda: torna a obrir la conversa (el servidor diu si el torn hi continua i se'n segueix).
 async function reopenAfterLost(chat){if(chat.legacyWind){const w=state.winds.find(x=>x.id===chat.wind);if(w)await talkTo(w,chat.id);return;}const c=state.chats.find(x=>x.id===chat.id);if(c)await openChat(c);}
 async function openRunning(p){const chat=state.chats.find(c=>c.id===p.thread),w=state.winds.find(w=>w.id===p.wind);if(chat)await openChat(chat);else if(w)await talkTo(w,p.thread);}
 // Una conversa nova amb el vent; si el vent respon ara mateix, s'obre la que té en marxa.
 // 132 (com 133 a l'Android): una cara de l'inici repren el fil més nou del vent, o el seu xat de sempre; si respon ara, el que té en marxa.
 function openFromHome(w){const p=running(w);if(p)return openRunning(p);const th=(state.solo||[]).find(x=>x.wind===w.id);return th?openThread(w,th.name):talkTo(w);}
 // El punt del vent que respon ara, a la seva cara de l'inici.
 function busyDots(){const ws=windsAtWork();for(const b of content?.querySelectorAll('.vw-start-face')||[]){b.querySelector('.vw-busy-dot')?.remove();const w=state.winds.find(x=>x.id===b.dataset.wind);if(!w||!ws.has(w.id))continue;const d=el('span','vw-busy-dot');d.style.setProperty('--c',w.color);d.append(el('span','winds-sr-only',t('Treballant…','Working…')));b.append(d);}}
 // Reprendre una conversa la fa l'activa del vent; mentre el vent respon només es mira.
 async function openThread(w,name){if(running(w)){await talkTo(w,name);return;}const data=await call('/api/winds/session/open','POST',{wind:w.id,name});showWindThread(w,data.name,data.history||[]);if(data.inflight)watchResumed({wind:w.id,inflight:true,progress:data.progress});}
 // «Avui» a la barra: la safata, com a l'Android (abans portava a la conversa de
 // Gregal, igual que la fila «Gregal», i si ja hi eres semblava que no feia res).
 function todayView(){content.classList.add('vw-today-page');const feed=el('section','vw-avui');feed.setAttribute('aria-label',t('Avui','Today'));content.append(feed);
  const load=()=>paintAvui(feed).catch(e=>feed.replaceChildren(el('h2','',t('Avui','Today')),root.gregalLoadError(e,load)));load();}
 // ---- «Avui»: la safata dels vents (winds_avui.go), a l'estil de Duet i del Daily Brief ----
 // Tot el que un vent t'ha dit pel seu compte és una targeta amb una decisió; la safata s'acaba.
 async function paintAvui(feed){
  const target=content,data=await call('/api/winds/avui');if(content!==target||!feed.isConnected)return;
  const date=(()=>{try{return new Date(data.date+'T12:00').toLocaleDateString(ca()?'ca':'en',{weekday:'long',day:'numeric',month:'long'});}catch{return data.date;}})();
  const head=el('header','vw-avui-head'),title=el('div','vw-avui-title');title.append(el('h2','',t('Avui','Today')),el('span','vw-avui-date',date));
  head.append(title,iconOnly('tune',t('Ajusta Avui','Tune Today'),()=>avuiSettings(data.settings,()=>paintAvui(feed)),'vw-small'));
  const body=[head];
  // D'una ullada (vents-avui-glance.js): el temps, el calendari i el que segueixes, abans de la safata.
  if(data.glance&&root.gregalAvuiGlance){const g=el('section','vw-glance');g.setAttribute('aria-label',t('D’una ullada','At a glance'));root.gregalAvuiGlance.renderGlance(g,{glance:data.glance,settings:data.settings,onChange:()=>paintAvui(feed).catch(fail)});body.push(g);
   // Mentre es busca (un seguiment nou, el temps del lloc) torna a mirar sol; si escrius al formulari, espera.
   if(root.gregalAvuiGlance.glancePending(data.glance,data.settings)){const poll=()=>setTimeout(()=>{if(!g.isConnected)return;if(!g.querySelector('.vw-glance-form')?.hidden||g.contains(document.activeElement))poll();else paintAvui(feed).catch(fail);},15000);poll();}}
  const wxWind=!data.glance?.weather&&state.winds.find(w=>w.specialty==='weather'||/\b(el temps|meteo|weather)\b/i.test(w.role||''));
  if(wxWind){const wx=el('div','vw-wx-host');body.push(wx);weatherCard(wx,wxWind,true).catch(()=>wx.remove());}
  if(data.held>0)body.push(el('p','vw-avui-held',t(data.held===1?'1 cosa ha esperat a la safata en hores tranquil·les.':data.held+' coses han esperat a la safata en hores tranquil·les.',data.held+' waited here during quiet hours.')));
  const groups=[['now',t('Ara toca','Top of mind')],['fyi',t('Per si de cas','Good to know')],['ahead',t('Més endavant','Looking ahead')]];
  let shown=0,step=0;
  // El primer d'Avui és el que t'espera: les decisions obertes de qualsevol conversa, amb un botó que hi porta.
  // Abans Avui deia «Res pendent» amb una aprovació oberta en una altra conversa.
  await loadAsks();if(content!==target||!feed.isConnected)return;
  if(state.asks.length){const sec=el('section','vw-avui-group vw-avui-waiting');sec.dataset.section='waiting';sec.append(el('h3','',t('T’esperen','Waiting for you')));
   for(const a of state.asks){const w=state.winds.find(x=>x.id===a.wind),th=(state.solo||[]).find(x=>x.name===a.thread),row=el('article','vw-avui-card vw-avui-ask'),copy=el('div','vw-avui-ask-copy');
    if(w)row.append(face(w,null,28));copy.append(el('strong','',a.type==='question'?(a.query||''):approvalFor(a).q),el('small','',[w?.name,th?cleanTitle(th.title):''].filter(Boolean).join(' · ')));
    row.append(copy,btn(t('Obre la conversa','Open the conversation'),()=>openAsk(a),'vw-button vw-avui-ask-go'));sec.append(row);}
   body.splice(1,0,sec);shown+=state.asks.length;}
  for(const [key,label] of groups){const cards=data[key]||[];if(!cards.length)continue;const sec=el('section','vw-avui-group');sec.dataset.section=key;sec.append(el('h3','',label));for(const c of cards){const n=avuiCard(c,feed);n.style.setProperty('--i',String(step++));sec.append(n);}body.push(sec);shown+=cards.length;}
  const foot=el('footer','vw-avui-end');
  if(shown){const done=(data.done||[]).length;foot.append(el('p','vw-avui-fin',t('Això és tot per avui.','That’s all for today.')+(done?' '+t(done===1?'Una cosa feta.':done+' coses fetes.',done===1?'One thing done.':done+' things done.'):'')));}
  else{foot.append(el('p','vw-avui-fin',t('Res pendent per avui. Quan un vent tingui alguna cosa per tu, sortirà aquí.','Nothing waiting today. When a wind has something for you, it shows up here.')));
   const conn=await call('/api/connections').catch(()=>null);if(!conn?.briefing?.enabled){const b=btn('',()=>root.gregalWindWorkspace.open('automatitzacions'),'vw-button vw-avui-cta');b.append(icon('sun'),el('span','',t('Activa el resum del matí','Turn on the morning brief')));foot.append(b);}}
  foot.append(btn(t('Ajusta el de demà','Tune tomorrow'),()=>avuiSettings(data.settings,()=>paintAvui(feed),true),'vw-avui-tune'));
  body.push(foot);
  // Per reprendre: les converses recents, discretes al final.
  const resume=[...(state.solo||[]).slice(0,3).map(th=>({w:state.winds.find(w=>w.id===th.wind),label:cleanTitle(th.title),go:()=>{const w=state.winds.find(w=>w.id===th.wind);if(w)talkTo(w,th.name).catch(fail);}})),...state.chats.filter(c=>!c.workspace).slice(0,2).map(c=>({w:state.winds.find(w=>(c.members||[]).includes(w.id)),label:c.name,go:()=>openChat(c)}))].slice(0,4);
  if(resume.length){const row=el('div','vw-avui-resume');row.append(el('span','',t('Per reprendre','Pick up')));for(const r of resume){const b=btn('',r.go,'vw-crew-chip');if(r.w)b.append(face(r.w,null,26));b.append(el('span','',r.label||''));row.append(b);}body.push(row);}
  if(content!==target||!feed.isConnected)return;feed.replaceChildren(...body);
 }
 // L'acció d'una targeta d'Avui: un fil obert torna a aquella conversa; les altres en comencen una amb el prompt.
 async function runAvui(w,a){if(!w)return;if(a.thread){await openThread(w,a.thread).catch(fail);return;}const thread=await call('/api/winds/sessions','POST',{wind:w.id});showWindThread(w,thread.name,[]);if(input){input.value=a.prompt;composer.requestSubmit();}}
 function avuiCard(c,feed){
  const w=state.winds.find(w=>w.id===c.wind),card=el('article','vw-avui-card');card.dataset.id=c.id;card.dataset.source=c.source;
  const copy=el('div','vw-avui-copy'),titleBtn=btn('',()=>{card.classList.toggle('is-open');titleBtn.setAttribute('aria-expanded',String(card.classList.contains('is-open')));},'vw-avui-card-title');titleBtn.append(el('strong','',c.title));titleBtn.setAttribute('aria-expanded','false');copy.append(titleBtn);
  if(c.why)copy.append(el('p','vw-avui-why',c.why));
  const meta=el('p','vw-avui-meta');meta.append(el('span','',c.wind_name||w?.name||''));if(c.days)meta.append(el('span','vw-avui-age',c.days===1?t('des d’ahir','since yesterday'):t('fa '+c.days+' dies','for '+c.days+' days')));copy.append(meta);
  if(c.body){const more=el('div','vw-avui-body vw-message-text');more.innerHTML=root.gregalMD?root.gregalMD.render(c.body):'';if(!root.gregalMD)more.textContent=c.body;copy.append(more);}
  const acts=el('div','vw-avui-acts');
  const act=(action,after)=>async()=>{try{await call('/api/winds/avui','POST',{id:c.id,action});}catch(e){fail(e);return;}after();};
  const leave=()=>{card.classList.add('is-leaving');setTimeout(()=>paintAvui(feed).catch(()=>{}),matchMedia('(prefers-reduced-motion: reduce)').matches?0:260);};
  // Una vigilància pausada sola (task 146) es reprèn amb POST resume: el xat del vent no la pot reprendre.
  if(c.source==='pausa'&&root.gregalAvuiGlance)acts.append(root.gregalAvuiGlance.resumeButton(c,status,leave));
  // Una acció amb `thread` (un fil obert, task 148) obre aquella conversa del vent; les altres en comencen una de nova.
  else for(const a of c.actions||[])acts.append(btn(a.label,()=>runAvui(w,a),'vw-avui-chip'));
  const side=el('div','vw-avui-decide');
  const useful=iconOnly('thumbUp',t('Útil','Useful'),act('useful',()=>{useful.setAttribute('aria-pressed',String(useful.getAttribute('aria-pressed')!=='true'));}),'vw-small');useful.setAttribute('aria-pressed',String(c.feedback==='useful'));
  side.append(useful,iconOnly('thumbDown',t('No m’interessa','Not interesting'),act('notuseful',leave),'vw-small'),iconOnly('clock',t('Més tard','Later'),act('later',leave),'vw-small'),iconOnly('close',t('Ara no','Not now'),act('dismiss',leave),'vw-small'));
  const done=btn('',act('done',leave),'vw-avui-done');done.append(icon('check'),el('span','',t('Fet','Done')));side.append(done);
  acts.append(side);copy.append(acts);
  card.append(w?clay(w,face(w)):el('span','vw-shared-person','·'),copy);
  return card;
 }
 // Ajusta Avui: hores tranquil·les, mode tranquil i el que vols que tingui en compte el resum de demà.
 function avuiSettings(st,after,focusTune){
  const d=dialog(t('Ajusta Avui','Tune Today'));
  d.append(el('p','vw-muted',t('En hores tranquil·les els vents no fan sonar el mòbil: el que trobin t’espera aquí. Els recordatoris i les feines acabades sí que avisen.','During quiet hours winds don’t ring your phone: what they find waits here. Reminders and finished work still notify you.')));
  const row=el('div','vw-avui-hours');const from=field(row,t('Hores tranquil·les des de','Quiet from'),st?.quiet_from||'22:00'),to=field(row,t('fins a','until'),st?.quiet_to||'08:00');from.type='time';to.type='time';d.append(row);
  const lab=el('label','vw-check'),calm=el('input');calm.type='checkbox';calm.checked=st?.level==='calm';lab.append(calm,el('span','',t('Mode tranquil: durant el dia, només el resum del matí, els recordatoris i les feines fan sonar el mòbil.','Calm mode: during the day only the morning brief, reminders and finished work ring the phone.')));d.append(lab);
  const tune=field(d,t('Què vols que tingui en compte el resum de demà?','What should tomorrow’s brief take into account?'),st?.tune||'',true);tune.placeholder=t('Per exemple: més esport, menys notícies, recorda’m el gimnàs els dimarts…','For example: more sport, less news, remind me about the gym on Tuesdays…');
  // «A prop teu» (vents-local.js): novetats de la zona, a Automatitzacions.
  const near=btn('',()=>{d.close();root.gregalWindWorkspace.open('automatitzacions');setTimeout(()=>document.getElementById('autoLocal')?.scrollIntoView({block:'start'}),300);},'vw-avui-tune vw-avui-local');near.append(icon('mapPin'),el('span','',t('A prop teu: concerts, festes i novetats de la zona…','Near you: concerts, festivals and local news…')));d.append(near);
  if(st?.agenda){
   const section=el('details','vw-agenda');
   const draw=a=>{
    section.replaceChildren(el('summary','',t('Interessos dels vents','Wind interests')+' · '+a.items.length));
    const error=el('p','vw-error');
    const change=async agenda=>{
     try{
      const saved=await call('/api/winds/avui/settings','POST',{agenda});
      st.agenda=saved.agenda;draw(st.agenda);
     }catch(e){error.textContent=e.message||String(e);}
    };
    const cap=el('select');
    for(const n of [0,1,3,6,12]){
     const option=el('option','',n?String(n):t('Desactivat','Off'));
     option.value=n;option.selected=n===a.limit;cap.append(option);
    }
    cap.onchange=()=>change({limit:Number(cap.value)});
    const label=el('label','vw-agenda-limit',t('Missatges espontanis al dia entre tots els vents','Daily spontaneous messages across all winds'));
    label.append(cap);section.append(label,error);
    section.append(el('p','vw-muted',t('Els vents aprenen dels xats. Les fonts locals es filtren al dispositiu. La cerca ampliada envia només el tema a Google News i Bing News. Els canvis es desen al moment.','Winds learn from chats. Local feeds are filtered on the device. Extended search sends only the topic to Google News and Bing News. Changes save immediately.')));
    for(const item of a.items){
     const box=el('div','vw-agenda-item');
     const topic=field(box,item.name+' · '+(item.confirmed?t('Confirmat','Confirmed'):t('Deduït','Inferred')),item.topic);
     topic.maxLength=72;
     if(item.question)box.append(el('p','vw-muted',item.question));
     if(item.next)box.append(el('small','vw-muted',t('Propera revisió prevista ','Next review due ')+new Date(item.next*1000).toLocaleString([],{dateStyle:'medium',timeStyle:'short'})));
     const actions=el('div','vw-agenda-acts');
     const act=(title,action)=>btn(title,()=>change({id:item.id,topic:topic.value,action}),'vw-button');
     actions.append(act(t('Desa en local','Save locally'),'confirm'),act(item.public?t('Atura la cerca ampliada','Stop extended search'):t('Amplia la cerca','Extend search'),item.public?'local':'public'),act(t('Oblida','Forget'),'forget'));
     box.append(actions);section.append(box);
    }
   };
   draw(st.agenda);d.append(section);
  }
  d.append(el('p','vw-error'));
  const foot=el('div','vw-dialog-foot');foot.append(btn(t('Cancel·la','Cancel'),()=>d.close(),'vw-button'),btn(t('Desa','Save'),async()=>{await call('/api/winds/avui/settings','POST',{quiet_from:from.value,quiet_to:to.value,level:calm.checked?'calm':'normal',tune:tune.value});d.close();after?.();},'vw-primary'));d.append(foot);
  if(focusTune)setTimeout(()=>tune.focus(),0);
 }
 async function activate(id){await call('/api/winds/squads','POST',{id,lang:ca()?'ca':'en'});state.winds=(await call('/api/winds')).winds;renderNav();}
 async function bestWind(text){
  const pool=crew().length?crew():state.winds;if(!pool.length)return null;
  let cards=[];try{cards=(await call('/api/winds/specialists?task='+encodeURIComponent(text.slice(0,600)))).specialists||[];}catch{}
  const inPool=c=>pool.find(w=>w.id===c.id);
  return inPool(cards.find(c=>c.score>0&&inPool(c))||{})||inPool(cards.find(c=>c.kit==='organisation'&&inPool(c))||{})||pool.find(w=>w.specialty==='organisation')||pool[0];
 }
 async function talkTo(w,session=''){
  const ticket=state.chatEpoch=(state.chatEpoch||0)+1;
  const query=new URLSearchParams({wind:w.id});
  if(session)query.set('session',session);
  const data=await call('/api/winds/chat?'+query);
  if(ticket!==state.chatEpoch)return;
  showWindThread(w,data.session||session||'company-'+w.id,data.history||[]);
  if(data.inflight)watchResumed({wind:w.id,inflight:true,progress:data.progress});
 }
 function showWindThread(w,session,history){
  if(history.length&&!document.hidden)root.gregalWinds.seen?.(w.id,session,history);
  // Un talkTo encara en camí (la fila «Gregal» de la barra, per exemple) no pot tornar a posar-hi el fil d'abans.
  state.chatEpoch=(state.chatEpoch||0)+1;
  state.active={id:session,wind:w.id,name:w.name,members:[w.id],legacyWind:true};
  state.history=history;
  state.view='chat';
  state.draft='';
  const from=flyFrom;flyFrom=null;
  // 132: la cara tocada a l'inici vola fins al vent del xat; sense View Transitions o amb menys moviment, s'hi va i prou.
  if(!from?.isConnected||!document.startViewTransition||still()){render();return;}
  from.style.viewTransitionName='vw-face';let to=null;
  document.startViewTransition(()=>{from.style.viewTransitionName='';render();to=page.querySelector('.vw-wind-corner');if(to)to.style.viewTransitionName='vw-face';}).finished.finally(()=>{if(to)to.style.viewTransitionName='';});
 }
 async function windThreads(){
  if(turnFor(turns,state.active))return;
  const wind=state.winds.find(w=>w.id===state.active?.wind);
  if(!wind)return;
  const data=await call('/api/winds/sessions?wind='+encodeURIComponent(wind.id));
  const d=dialog(t('Fils de ','Threads with ')+wind.name);
  const rows=el('div','vw-session-list');
  for(const thread of data.sessions||[]){
   const label=(thread.title||wind.name)+(thread.when?' · '+thread.when:'');
   const row=btn(label,async()=>{await talkTo(wind,thread.name);d.close();},'vw-button vw-session-row');
   if(thread.name===state.active?.id)row.setAttribute('aria-current','true');
   rows.append(row);
  }
  d.append(rows,btn(t('Nou fil','New thread'),async()=>{
   const thread=await call('/api/winds/sessions','POST',{wind:wind.id});
   showWindThread(wind,thread.name,[]);
   d.close();
  },'vw-primary'));
 }
 // «Posa ordre» (winds_tidy.go): duplicats (mateix nom o ofici), vents de
 // prova i vents sense ús. Ajuntar porta tot el de l'un a l'altre (memòria,
 // converses, rutines, grups) i arxiva el que sobra: es pot recuperar.
 function tidyLine(w){const bits=[];if(w.msgs)bits.push(t(w.msgs+' missatges',w.msgs+' messages'));if(w.threads>1)bits.push(t(w.threads+' converses',w.threads+' chats'));if(w.memory||w.knowledge)bits.push(t('amb memòria','with memory'));if(w.jobs)bits.push(t(w.jobs+' rutines',w.jobs+' routines'));if(!bits.length)bits.push(t('sense ús','unused'));return (w.role?w.role+' · ':'')+bits.join(' · ');}
 async function tidyDialog(rep){
  const d=dialog(t('Posa ordre als vents','Tidy up your winds'));
  d.classList.add('vw-tidy');
  const body=el('div','vw-tidy-body');d.append(body);
  body.append(el('p','vw-muted',t('En ajuntar vents, es traslladen les converses, les rutines i els grups. Si la memòria o el coneixement no hi caben, es prioritzen les notes més recents. La biblioteca conserva els originals sencers.','Merging moves chats, routines and groups. If memory or knowledge exceeds the available space, recent notes take priority. The library keeps both originals in full.')));
  const status=el('p','vw-tidy-status');status.setAttribute('role','status');
  const reload=async()=>{d.close();await load();render();const fresh=await call('/api/winds/tidy').catch(()=>null);if(fresh&&(fresh.groups.length||fresh.test.length||fresh.unused.length))tidyDialog(fresh);};
  for(const g of rep.groups){
   const box=el('section','vw-tidy-group');
   box.append(el('h3','',g.reason==='same_name'?t('Mateix nom: ','Same name: ')+g.winds[0].name:t('Mateix ofici: ','Same trade: ')+(g.winds[0].role||'')));
   let keep=g.keep;const name='keep-'+g.winds.map(w=>w.id).join('-');
   for(const w of g.winds){const row=el('label','vw-tidy-row');const r=el('input');r.type='radio';r.name=name;r.value=w.id;r.checked=w.id===keep;r.onchange=()=>{keep=w.id;go.textContent=t('Ajunta-les a ','Merge into ')+(g.winds.find(x=>x.id===keep)?.name||'');};const ww=state.winds.find(x=>x.id===w.id);const txt=el('span','');txt.append(el('strong','',w.name),el('small','',tidyLine(w)));row.append(r);if(ww)row.append(face(ww));row.append(txt);box.append(row);}
   const go=btn(t('Ajunta-les a ','Merge into ')+(g.winds.find(x=>x.id===keep)?.name||''),async()=>{
    const others=g.winds.filter(w=>w.id!==keep);const into=g.winds.find(w=>w.id===keep);
    if(!await (globalThis.gregalConfirm||confirm)(t('Ajuntaràs ','Merge ')+others.map(w=>w.name).join(', ')+t(' a ',' into ')+into.name+t('. Es compactaran les notes i s’arxivaran els vents absorbits. Endavant?','? Notes will be compacted and the merged winds archived.')))return;
    go.disabled=true;status.textContent=t('Ajuntant…','Merging…');
    try{for(const o of others)await call('/api/winds/tidy','POST',{action:'merge',keep,from:o.id});status.textContent=t('Fet.','Done.');await reload();}catch(e){status.textContent=e.message||String(e);go.disabled=false;}
   },'vw-primary');
   box.append(go);body.append(box);
  }
  const archiveList=(title,list)=>{if(!list.length)return;const box=el('section','vw-tidy-group');box.append(el('h3','',title));for(const w of list){const row=el('div','vw-tidy-row');const ww=state.winds.find(x=>x.id===w.id);if(ww)row.append(face(ww));const txt=el('span','');txt.append(el('strong','',w.name),el('small','',tidyLine(w)));row.append(txt,btn(t('Arxiva','Archive'),async()=>{if(!await (globalThis.gregalConfirm||confirm)(t('S’arxivarà ','Archive ')+w.name+t(' (es pot recuperar des de la biblioteca). Endavant?',' (it can be restored from the library)?')))return;try{await call('/api/winds/tidy','POST',{action:'archive',id:w.id});await reload();}catch(e){status.textContent=e.message||String(e);}}));box.append(row);}body.append(box);};
  archiveList(t('Semblen de prova','Look like tests'),rep.test);
  archiveList(t('Sense cap ús','Never used'),rep.unused);
  if(!rep.groups.length&&!rep.test.length&&!rep.unused.length)body.append(el('p','',t('Tot en ordre: no hi ha duplicats ni vents de prova.','All tidy: no duplicates or test winds.')));
  body.append(status);
 }
 // 174: la pastilla arriba tard; va al final, sota l'última fila, perquè no empenyi les files on ja s'està tocant.
 async function tidyBanner(){
  const rep=await call('/api/winds/tidy').catch(()=>null);if(!rep||state.view!=='crew')return;
  const n=rep.groups.reduce((a,g)=>a+g.winds.length-1,0),tst=rep.test.length,un=rep.unused.length;if(!n&&!tst&&!un)return;
  const bits=[];if(n)bits.push(t(n===1?'1 vent duplicat':n+' vents duplicats',n===1?'1 duplicate wind':n+' duplicate winds'));if(tst)bits.push(t(tst===1?'1 de prova':tst+' de prova',tst+' test'));if(un)bits.push(t(un===1?'1 sense ús':un+' sense ús',un+' unused'));
  const chip=btn(bits.join(', ')+' · '+t('Posa ordre','Tidy up'),()=>tidyDialog(rep),'vw-tidy-chip');chip.title=t('Tens ','You have ')+rep.total+t(' vents',' winds');
  content.append(chip);
 }
 function team(){heading(t('El meu equip','My team'),t('Especialistes amb memòria pròpia i coneixement que pots conservar.','Specialists with their own memory and knowledge you can keep.'));tidyBanner();loadAsks();
  // El pati i els xats amb altres persones viuen aquí: a la barra eren dues entrades més per a coses que s'obren poc.
  {const more=el('div','vw-crew-more'),go=(icon,label,action)=>{const b=btn('',action,'vw-button vw-crew-go');b.append(navIcon(icon),el('span','',label));return b;};more.append(go('pati',t('El pati','Playground'),()=>route('pati')));
   if(root.gregalCollective)more.append(go('crew',t('Nom dels ajudants','Name your helpers'),()=>root.gregalCollective.ask({manual:true})));
   if(root.gregalShared&&!root.gregalShared.off?.())more.append(go('plus',t('Xat compartit amb una persona','Shared chat with someone'),()=>root.gregalShared.create()));content.append(more);}
  // 127: primer els teus vents; els equips (plantilles per activar) van després.
  // Una graella de targetes, com la galeria d'assistents dels referents: tota la targeta obre la conversa.
  const member=(w,grid)=>{const row=el('article','vw-member'),copy=el('div');copy.append(el('h2','',w.name),...tag(w));row.append(root.gregalWinds.face(w,false,waitMood(w)),copy,btn(t('Parla','Talk'),()=>talkTo(w)),btn(t('Perfil','Profile'),()=>profile(w)));row.addEventListener('click',e=>{if(!e.target.closest('button'))talkTo(w);});grid.append(row);};
  const personal=state.winds.filter(w=>!w.squad),mineGrid=el('div','vw-crew-grid');if(personal.length){content.append(el('h2','vw-subtitle',t('Els teus vents','Your winds')));for(const w of personal)member(w,mineGrid);}
  const add=el('div','vw-add-pair');add.append(
   iconBtn('plus',t('Crea un vent','Create a wind'),createWind,'vw-button vw-add'),
   iconBtn('agentImport',t('Importa un agent','Import an agent'),importSkills,'vw-button vw-add'));mineGrid.append(add);content.append(mineGrid);
  {const tpl=state.squads.find(x=>x.id===state.squad),mine=new Set(crew().map(w=>w.specialty));const missing=crew().length?(tpl?.members||[]).filter(m=>!mine.has(m.key)):[];
   if(missing.length){const card=el('div','vw-newcomers'),faces=el('span','vw-owner-faces');for(const m of missing)faces.append(root.gregalWinds.face({name:m.name,color:m.color,style:m.style,kit:m.key},false));const copy=el('span','');copy.append(el('strong','',t('Vents nous a l’equip: ','New winds in the team: ')),document.createTextNode(missing.map(m=>m.name+' ('+(ca()?m.ca:m.en).toLowerCase()+')').join(t(' i ',' and '))));
    card.append(faces,copy,btn(t('Afegeix-los','Add them'),async()=>{await activate(state.squad);render();},'vw-primary'));content.append(card);}}
  const tabs=el('div','vw-tabs');tabs.setAttribute('aria-label',t('Equips','Squads'));for(const s of state.squads){const b=btn(ca()?s.ca:s.en,()=>{state.squad=s.id;render();});b.dataset.selected=String(s.id===state.squad);b.setAttribute('aria-pressed',String(s.id===state.squad));tabs.append(b);}content.append(tabs);
  const roster=crew();if(!roster.length){const empty=el('div','vw-empty');empty.append(face(),el('h2','',ca()?state.squads.find(s=>s.id===state.squad)?.ca||'':state.squads.find(s=>s.id===state.squad)?.en||''),el('p','',t('Un equip d’especialistes ja preparat. S’afegeix als teus vents amb un clic.','A ready-made team of specialists. One click adds it to your winds.')),btn(t('Prepara aquest equip','Prepare this squad'),async()=>{await activate(state.squad);render();},'vw-primary'));content.append(empty);}
  if(roster.length){const grid=el('div','vw-crew-grid');for(const w of roster)member(w,grid);content.append(grid);}
 }
 function dialog(title){const d=el('dialog','vw-dialog');d.setAttribute('aria-label',title);const head=el('header');head.append(el('h2','',title),iconOnly('close',t('Tanca','Close'),()=>d.close(),'vw-close'));d.append(head);document.body.append(d);d.addEventListener('close',()=>d.remove());d.showModal();return d;}
 function field(parent,label,value='',multiline=false){const wrap=el('label','vw-field',label),n=el(multiline?'textarea':'input');n.value=value;if(multiline)n.rows=7;wrap.append(n);parent.append(wrap);return n;}
 function createWind(){
  const d=dialog(t('Un vent nou','A new wind'));
  d.append(el('p','vw-muted',t('Tria una idea o crea un vent a la teva mida. Pots canviar-ho tot abans de crear-lo.','Choose an idea or create your own wind. You can change everything before creating it.')));
  const suggestions=[
   ['Brúixola','Recerca i comparatives','Research and comparisons','Busca fonts fiables, contrasta la informació i explica les incerteses.','Find reliable sources, compare information and explain uncertainty.','#8fcabb','psn'],
   ['Espurna','Idees i escriptura','Ideas and writing','Ajuda a imaginar, escriure i polir textos amb una veu propera.','Help brainstorm, write and polish text with a warm voice.','#efad85','eso'],
   ['Farcell','Organització i plans','Organization and planning','Converteix idees en plans clars, pràctics i flexibles.','Turn ideas into clear, practical and flexible plans.','#d6bb87','pso'],
   ['Traç','Disseny i webs','Design and websites','Dissenya interfícies clares, boniques i accessibles.','Design clear, attractive and accessible interfaces.','#b3a3df','bsn'],
   ['Bit','Programació','Programming','Escriu codi entenedor i comprova que funcioni.','Write understandable code and check that it works.','#8eb4d6','pso'],
   ['Lupa','Revisió i proves','Review and testing','Revisa amb cura, troba problemes i proposa millores concretes.','Review carefully, find problems and suggest concrete improvements.','#d7adba','bss'],
   ['Gràfica','Dades i gràfics','Data and charts','Analitza dades amb rigor i explica els resultats de manera entenedora.','Analyze data carefully and explain results clearly.','#91c7ac','psn'],
   ['Teca','Cuina i àpats','Cooking and meals','Proposa receptes i menús adaptats als gustos i al temps disponible.','Suggest recipes and meal plans suited to tastes and available time.','#eebc78','pso']
  ];
  // 165: una frase i la IA proposa el vent sencer; omple els camps i no crea res.
  const describe=field(d,t('Descriu el teu vent','Describe your wind'),'',true);describe.rows=2;describe.placeholder=t('Per exemple: un vent que m’ajudi amb receptes de temporada','For example: a wind that helps me with seasonal recipes');
  // Classe pròpia: fail() escriu al primer .vw-error del diàleg, i els errors de «Crea el vent» van a baix.
  const describeError=el('p','vw-describe-error');
  const ask=btn(t('Proposa','Suggest'),async()=>{if(!describe.value.trim()){describe.focus();return;}ask.disabled=true;describeError.textContent='';
   try{const w=await call('/api/winds/suggest','POST',{description:describe.value.trim()});name.value=w.name;role.value=w.role;persona.value=w.persona;tint.value=w.color;eyes.value=w.style[0];mouth.value=w.style[1];shape.value=w.style[2];kit=w.kit||'';kitRole=w.role;update();}
   catch(e){describeError.textContent=t('No s’ha pogut proposar un vent: ','Could not suggest a wind: ')+e.message;describeError.setAttribute('role','alert');}
   finally{ask.disabled=false;}});
  d.append(ask,describeError);
  let kit='',kitRole=null;
  const list=el('div','vw-wind-suggestions');list.setAttribute('aria-label',t('Vents suggerits','Suggested winds'));d.append(list);
  const preview=el('div','vw-wind-preview');d.append(preview);
  const name=field(d,t('Nom','Name')),role=field(d,t('Com et pot ajudar?','How can they help?')),persona=field(d,t('Manera de ser i instruccions','Personality and instructions'),'',true);persona.rows=3;
  const appearance=el('div','vw-wind-appearance');d.append(appearance);
  const tint=field(appearance,t('Color','Color'),'#c1cda9');tint.type='color';
  function choice(label,options,value){const wrap=el('label','vw-field',label),select=el('select');for(const [key,caLabel,enLabel] of options){const option=el('option','',t(caLabel,enLabel));option.value=key;select.append(option);}select.value=value;wrap.append(select);appearance.append(wrap);return select;}
  const shape=choice(t('Forma','Shape'),[['o','Bola','Ball'],['n','Núvol','Cloud'],['s','Rínxol','Curl'],['g','Gota','Drop'],['u','Sol','Sun'],['w','Onada','Wave']],'n');
  const eyes=choice(t('Ulls','Eyes'),[['p','Punts','Dots'],['b','Ben oberts','Wide'],['e','Estrellats','Starry'],['m','Mig tancats','Sleepy']],'p');
  const mouth=choice(t('Boca','Mouth'),[['s','Somriure','Smile'],['o','Oberta','Open'],['n','Tranquil·la','Relaxed'],['t','Llengua','Tongue']],'s');
  const avatar=root.gregalWinds.avatarField?.(appearance),hat=root.gregalWinds.barretinaField?.(appearance,{});
  const style=()=>eyes.value+mouth.value+shape.value+(hat?.value||'');
  const update=()=>{if(hat)hat.parentNode.hidden=root.gregalWinds.avatarPack({avatar:avatar?.value})!=='minairo';preview.replaceChildren(root.gregalWinds.face({name:name.value,color:tint.value,style:style(),avatar:avatar?.value,kit:role.value===kitRole?kit:''},true));};
  for(const control of [name,role,tint,shape,eyes,mouth,avatar,hat].filter(Boolean)){control.addEventListener('input',update);control.addEventListener('change',update);}
  // Amb un nom propi per als ajudants (fullets, pirates…), els noms
  // suggerits vénen del servidor i hi encaixen; el rol i la persona es queden.
  const labels=[];
  if(window.gregalCollective&&window.gregalCollective.get().plural)window.gregalCollective.names(suggestions.length,ca()?'ca':'en').then(names=>{names.slice(0,suggestions.length).forEach((n,i)=>{suggestions[i][0]=n;if(labels[i])labels[i].textContent=n;});});
  for(const entry of suggestions){
   const [,caRole,enRole,caPersona,enPersona,color,style]=entry;
   const b=btn('',()=>{const suggested=entry[0];let candidate=suggested,index=2;const used=new Set(state.winds.map(w=>w.name.trim().toLocaleLowerCase()));while(used.has(candidate.toLocaleLowerCase()))candidate=suggested+' '+index++;name.value=candidate;role.value=t(caRole,enRole);persona.value=t(caPersona,enPersona);tint.value=color;eyes.value=style[0];mouth.value=style[1];shape.value=style[2];update();},'vw-wind-suggestion');
   const label=el('strong','',entry[0]);labels.push(label);b.append(label,el('span','',t(caRole,enRole)));list.append(b);
  }
  update();
  const foot=el('div','vw-dialog-foot');foot.append(btn(t('Cancel·la','Cancel'),()=>d.close(),'vw-button'),btn(t('Crea el vent','Create wind'),async()=>{if(!name.value.trim()){name.focus();return;}await call('/api/winds?create=1','POST',{name:name.value.trim(),role:role.value.trim(),persona:persona.value.trim(),color:tint.value,style:style(),avatar:avatar?.value});d.close();await load();route('crew');},'vw-primary'));d.append(foot);
 }
 function openSkillEditor(w,seed,n,onSaved,prepared=null){
   const editor=dialog(n?t('Millora la skill','Improve skill'):t('Crea una skill','Create skill'));editor.classList.add('vw-librarian');
   const brief=field(editor,t('Què vols que aprengui o canviï?','What should it learn or change?'),seed,true);
   const note=el('p','vw-muted'),result=el('div');
   const generate=btn(t('Genera un esborrany','Draft with AI'),async()=>{
    if(!brief.value.trim()){brief.focus();return;}
    generate.disabled=true;note.textContent=t('Preparant…','Drafting…');result.replaceChildren();
    try{
     const draft=await call('/api/winds/skill-draft','POST',{Wind:w.id,Brief:brief.value,ID:n?.ID||''});
     present(draft);
    }catch(e){note.textContent=e.message;}finally{generate.disabled=false;}
   },'vw-primary');
   function present(draft){
     const name=field(result,t('Nom','Name'),draft.Name),desc=field(result,t('Quan cal fer-la servir','When to use it'),draft.Description);
     name.disabled=desc.disabled=!!n;
     if(n){const original=el('details');original.append(el('summary','',t('Versió actual','Current version')),el('p','',n.Text));result.append(original);}
     const body=field(result,t('Instruccions','Instructions'),draft.Body,true);
     note.textContent=t('Revisa el contingut abans de desar.','Review before saving.');
     const save=btn(t('Desa la skill','Save skill'),async()=>{
      save.disabled=true;
      try{
       if(n)await call('/api/winds/shelf','POST',{wind:w.id,id:n.ID,action:'edit',text:body.value});
       else{
        const slug=name.value.trim(),description=desc.value.trim();
        if(!/^[a-z0-9_-]+$/.test(slug)||!description||!body.value.trim())throw Error(t('Revisa el nom i els camps.','Check the name and fields.'));
        const saved=await call('/api/winds/import-skills','POST',{Winds:[w.id],Confirm:true,Items:[{Name:slug,Body:'---\nname: '+slug+'\ndescription: '+description+'\n---\n'+body.value}]});
        if(!saved.Count)throw Error(t('Aquest nom ja existeix.','That name is taken.'));
       }
       editor.close();await onSaved();
      }catch(e){note.textContent=e.message;save.disabled=false;}
     },'vw-primary');result.append(save);
   }
   if(prepared){
    brief.parentNode.remove();editor.append(note,result);present(prepared);return;
   }
   editor.append(el('p','vw-muted',t('El model rebrà la petició i, si escau, la skill actual.','The model receives your request and the current skill if editing.')),generate,note,result);
  }
 function librarian(w,profileData,refresh){
  const d=dialog(t('Bibliotecari','Librarian')+' · '+w.name),tabs=el('div','vw-tabs'),body=el('div','vw-profile-body'),status=el('p','vw-muted');d.classList.add('vw-librarian');
  let filter='',section='Notes',busy=false,data={};
  const names={
   'skill-use':t('Skill consultada','Skill opened'),'skill-draft':t('Esborrany preparat','Draft prepared'),
   'skill-good':t('Ha funcionat','It worked'),'skill-bad':t('Ha fallat','It failed'),'skill-report':t('Revisió de skills','Skill review'),
   'skill-auto-on':t('Esborranys activats','Drafts enabled'),'skill-auto-off':t('Esborranys desactivats','Drafts disabled'),
   'skill-dismiss':t('Esborrany descartat','Draft dismissed'),'skill-semantic-on':t('Cerca semàntica activada','Semantic search enabled'),'skill-semantic-off':t('Cerca semàntica desactivada','Semantic search disabled'),
   Notes:t('Coneixement','Knowledge'),Archive:t('Arxivat','Archived'),Activity:t('Activitat','Activity'),
   stable:t('Consolidat','Established'),temporary:t('Temporal','Temporary'),watch:t('En seguiment','Following'),
   conflict:t('Cal verificar','Needs verification'),pending:t('Pendent','Pending'),pin:t('Fixa','Pin'),unpin:t('Desfixa','Unpin'),
   archive:t('Arxiva','Archive'),edit:t('Edita','Edit'),delete:t('Elimina definitivament','Delete permanently'),
   update:t('Actualitzat','Updated'),expire:t('Caducat','Expired'),obsolete:t('Obsolet','Obsolete'),duplicate:t('Duplicat','Duplicate'),
   merge:t('Fusionat','Merged'),
   restore:t('Restaura','Restore'),review:t('Actualitza','Refresh')
  };
  const date=v=>new Date(v*1000).toLocaleString(),day=v=>new Date(v*1000).toLocaleDateString();
  const review=btn(t('Revisa i neteja ara','Review and clean now'),()=>request('review'),'vw-primary');
  status.setAttribute('role','status');
  d.append(el('p','vw-muted',t('Les notes fixades es conserven. Pots recuperar les arxivades durant 30 dies.','Pinned notes are protected. Archived notes can be restored for 30 days.')),review,btn(t('Suggeriments de skills','Skill suggestions'),async()=>{
   const data=await call('/api/winds/shelf?suggestions=1&wind='+encodeURIComponent(w.id));
   const report=dialog(t('Suggeriments de skills','Skill suggestions'));report.classList.add('vw-librarian');
   report.append(el('p','vw-muted',t('Revisió local de les skills i de fins a 80 peticions del fil actual. Cap canvi automàtic.','Local review of skills and up to 80 requests in this thread. No automatic changes.')));
   for(const [key,title] of [['Duplicates',t('Skills per consolidar','Skills to consolidate')],['Repeated',t('Peticions repetides que podrien ser skills','Repeated requests that could become skills')],['Gaps',t('Preguntes de Gregal sense fitxa específica','Gregal questions without a matching guide')]]){
    report.append(el('h3','',title));
    for(const text of data[key]||[]){
     report.append(el('p','',text));
     if(key==='Repeated')report.append(btn(t('Prepara una skill','Draft a skill'),()=>draftSkill(text)));
    }
    if(!data[key]?.length)report.append(el('p','vw-muted',t('Cap coincidència','No matches')));
   }
  }),btn(t('Crea una skill','Create a skill'),()=>draftSkill('')),status,tabs,body);
  function draftSkill(seed,n=null){openSkillEditor(w,seed,n,async()=>{await request();Object.assign(profileData,await call('/api/winds/profile?wind='+encodeURIComponent(w.id)));refresh();});}
  async function request(action,id,text){
   if(busy)return;
   busy=true;review.disabled=true;body.inert=true;status.textContent=t('Revisant…','Checking…');
   try{
    data=await (action?call('/api/winds/shelf','POST',{wind:w.id,action,id,text}):call('/api/winds/shelf?wind='+encodeURIComponent(w.id)));
    if(action){Object.assign(profileData,await call('/api/winds/profile?wind='+encodeURIComponent(w.id)));refresh();}
    draw();status.textContent=action?t('Fet','Done'):'';
   }catch(e){status.textContent=t('No s’ha pogut completar. ','Could not complete. ');status.append(btn(t('Torna a carregar','Reload'),()=>request()));}
   finally{busy=false;review.disabled=false;body.inert=false;}
  }
  function change(action,n){
   if(action==='edit'){
    const editor=dialog(names.edit),fieldText=field(editor,names.Notes,n.Text,true);
    editor.append(btn(t('Desa','Save'),()=>{editor.close();request(action,n.ID,fieldText.value);},'vw-primary'));
   }else if(action!=='delete'||root.confirm(names.delete+'?'))request(action,n.ID);
  }
  function note(n){
   const archived=section==='Archive',row=el('article','vw-document'),end=archived?n.Until:n.Due;
   row.append(el('h3','',[n.Card?.Titol,names[n.Kind],n.Pinned?t('Fixat','Pinned'):''].filter(Boolean).join(' · ')),el('pre','vw-library-text',n.Text));
   const about=[n.Checked&&t('Revisat ','Reviewed ')+day(n.Checked),end&&(archived||n.Kind==='temporary'?t('Fins al ','Until '):t('Propera revisió ','Next review '))+day(end),n.Source].filter(Boolean).join(' · ');
   if(about)row.append(el('p','vw-muted',about));
   if(n.Reason)row.append(el('p','vw-muted',n.Reason));
   if(n.Card&&data.Learning)qualityControls(row,n,archived);
   if(n.Card&&!archived&&!n.Pinned)row.append(btn(t('Millora la skill','Improve skill'),()=>draftSkill('',n)));
   for(const action of archived?['restore','delete']:[n.Pinned?'unpin':'pin','edit',...n.Pinned?[]:['review'],'archive']){
    row.append(btn(names[action],()=>change(action,n),'vw-button'));
   }
   body.append(row);
  }
  function learningControls(){
   const l=data.Learning,drafts=l.Drafts||[],box=el('details','vw-document');
   box.append(el('summary','',t('Aprenentatge','Learning')+' · '+drafts.length+' '+(drafts.length===1?t('esborrany','draft'):t('esborranys','drafts'))));
   const option=(label,kind,on,info)=>{
    box.append(el('p','vw-muted',info),btn((on?t('Desactiva ','Disable '):t('Activa ','Enable '))+label,()=>request('skill-'+kind+(on?'-off':'-on'))));
   };
   option(t('els esborranys automàtics','automatic drafts'),'auto',l.Automatic,t('En tasques complexes, envia al model un resum filtrat. Revisa cada proposta abans de desar-la.','For complex tasks, send a filtered summary to the model. Review each draft before saving.'));
   if(data.SemanticAvailable||l.Semantic)option(t('la cerca semàntica','semantic search'),'semantic',l.Semantic,t('Envia la cerca i els noms i descripcions de les skills pròpies al proveïdor de vectors configurat.','Send the search and wind skill names and descriptions to the configured embedding provider.'));
   if(l.Reviewed)box.append(el('p','vw-muted',date(l.Reviewed)+' · '+t('Darreres 24 h','Last 24 h')+' · '+l.RecentUses+t(' usos',' uses')+' · '+l.RecentDrafts+t(' esborranys',' drafts')+' · '+l.RecentChanges+t(' canvis',' changes')));
   box.append(btn(t('Revisa les skills','Review skills'),()=>request('skill-report')));
   for(const draft of drafts){
    const dismiss=()=>request('skill-dismiss',draft.ID);
    const card=el('div','vw-document');
    card.append(el('strong','',draft.Name),el('p','',draft.Description),btn(t('Revisa l’esborrany','Review draft'),()=>openSkillEditor(w,'',null,dismiss,draft)),btn(t('Descarta','Dismiss'),dismiss));
    box.append(card);
   }
   body.append(box);
  }
  function qualityControls(row,n,archived){
   const l=data.Learning,q=l.Quality?.[n.ID],tip=l.Advice?.[n.ID];
   if(q)row.append(el('p','vw-muted',q.Uses+t(' usos',' uses')+' · '+q.Passed+'/'+q.Failed+t(' comprovacions correctes/fallides',' checks passed/failed')+' · '+q.Helpful+'/'+q.Problems+t(' vots positius/negatius',' positive/negative votes')+' · '+q.Corrections+t(' correccions',' edits')+(q.Verified?' · '+t('Verificada ','Verified ')+date(q.Verified):'')));
   if(archived)return;
   if(tip)row.append(el('p','vw-muted',({duplicate:t('Instruccions duplicades. Compara-les abans d’arxivar.','Duplicate instructions. Compare before archiving.'),study:t('Cal reforçar aquest tema. Revisa els passos i les proves.','Study this topic and review the steps and checks.'),recheck:t('Torna a comprovar si continua vigent.','Check whether this still applies.')})[tip]));
   if(tip==='duplicate'&&!n.Pinned)row.append(btn(t('Consolida','Consolidate'),()=>{
    if(root.confirm(t('Arxiva aquesta còpia i conserva l’altra?','Archive this copy and keep the other?')))request('skill-consolidate',n.ID);
   }));
   const group=el('details');
   group.append(el('summary','',t('Valora o comparteix','Rate or share')),btn(t('Ha funcionat','It worked'),()=>request('skill-good',n.ID)),btn(t('Ha fallat','It failed'),()=>request('skill-bad',n.ID)));
   if(data.Recipients?.length){
    const select=el('select');select.setAttribute('aria-label',t('Vent de destí','Destination wind'));
    for(const target of data.Recipients){const o=el('option','',target.Name);o.value=target.ID;select.append(o);}
    group.append(select,btn(t('Copia al vent','Copy to wind'),()=>{
     const target=data.Recipients.find(x=>x.ID===select.value);
     if(target&&root.confirm(t('Vols copiar la skill completa a ','Copy the entire skill to ')+target.Name+'?'))request('skill-copy',n.ID,target.ID);
    }));
   }
   row.append(group);
  }
  function draw(){
   tabs.replaceChildren();body.replaceChildren();
   if(section==='Notes'&&data.Learning)learningControls();
   for(const key of ['Notes','Archive','Activity']){
    const b=btn(names[key]+' · '+(data[key]?.length||0),()=>{section=key;filter='';draw();});
    b.dataset.selected=String(section===key);b.setAttribute('aria-pressed',String(section===key));tabs.append(b);
   }
   if(section==='Notes'){
    const kinds=el('div','vw-tabs');
    for(const kind of new Set((data.Notes||[]).map(n=>n.Kind))){
     const pick=btn(names[kind],()=>{filter=filter===kind?'':kind;draw();});
     pick.dataset.selected=String(filter===kind);pick.setAttribute('aria-pressed',String(filter===kind));kinds.append(pick);
    }
    body.append(kinds);
   }
   for(const n of data[section]||[]){
    if(filter&&filter!==n.Kind)continue;
    if(section==='Activity')body.append(el('p','vw-muted',[date(n.At),names[n.Action]||n.Action,n.ID.slice(0,6)].join(' · ')));
    else note(n);
   }
   if(!data[section]?.length)body.append(el('p','vw-muted',t('Encara no hi ha entrades.','No entries yet.')));
  }
  request();
 }
 async function profile(w){
  const data=await call('/api/winds/profile?wind='+encodeURIComponent(w.id));const d=dialog(w.name);d.classList.add('vw-profile');const who=el('div','vw-profile-head'),whoCopy=el('p','vw-muted',roleName(w)||t('Vent propi','Your own wind'));who.append(clay(w,figure(w)),whoCopy,btn(t('Fitxes consultables','Reference cards'),()=>windCards(w)),btn(t('Bibliotecari','Librarian'),()=>librarian(w,data,()=>draw('knowledge')),'vw-button'));d.append(who);
  // En mode Lliure cada vent tria el seu pack d'avatar; amb un tema, el nom del tema.
  const look=el('details','vw-wind-look');
  look.append(el('summary','',t('Color i forma','Colour and shape')));
  const controls=el('div','vw-wind-appearance');
  const colour=field(controls,t('Color','Colour'),w.color);colour.type='color';
  const shapeLabel=el('label','vw-field',t('Forma','Shape')),shape=el('select');
  for(const [key,caLabel,enLabel] of [['o','Bola','Ball'],['n','Núvol','Cloud'],['s','Rínxol','Curl'],['g','Gota','Drop'],['u','Sol','Sun'],['w','Onada','Wave']]){
   const option=el('option','',t(caLabel,enLabel));option.value=key;shape.append(option);
  }
  const original=String(w.style||'pso');
  shape.value='onsguw'.includes(original[2])?original[2]:'o';
  const proposed=()=>({...w,color:colour.value,style:original.slice(0,2)+shape.value+String(w.style||'').slice(3)});
  const preview=()=>{const draft=proposed();who.firstChild.replaceWith(clay(draft,figure(draft)));};
  colour.oninput=preview;shape.onchange=preview;
  const saveLook=btn(t('Desa els canvis','Save changes'),async()=>{
   const {id,name,color,style,role}=proposed();
   saveLook.disabled=true;
   try{
    const saved=await call('/api/winds','POST',{id,name,color,style,role});
    if(saved.wind?.id!==id)throw new Error(t('No s’ha pogut confirmar el canvi','Could not confirm changes'));
    w.color=saved.wind.color;w.style=saved.wind.style;d.close();await load();
   }catch(e){fail(e);}finally{saveLook.disabled=false;}
  },'vw-primary');
  shapeLabel.append(shape);controls.append(shapeLabel,saveLook);look.append(controls);d.append(look);
  const pack=root.gregalWinds.avatarField?.(d,w,true);if(pack)pack.onchange=async()=>{try{await call('/api/winds','POST',{id:w.id,name:w.name,color:w.color,role:w.role,style:w.style,avatar:pack.value});w.avatar=pack.value;who.firstChild.replaceWith(clay(w,figure(w)));hatShown();notice.textContent=t('Desat','Saved');}catch(e){fail(e);}};
  // La barretina (la quarta lletra de l'estil) només es tria quan el vent es dibuixa com a minairó.
  const hat=root.gregalWinds.barretinaField?.(d,w),hatShown=()=>{if(hat)hat.parentNode.hidden=root.gregalWinds.avatarPack(w)!=='minairo';};hatShown();
  if(hat)hat.onchange=async()=>{const style=String(w.style||'psn').slice(0,3)+hat.value;try{await call('/api/winds','POST',{id:w.id,name:w.name,color:w.color,role:w.role,style});w.style=style;who.firstChild.replaceWith(clay(w,figure(w)));notice.textContent=t('Desat','Saved');}catch(e){fail(e);}};
  if(data.trade?.kit==='weather'){const wx=el('div','vw-wx-host');d.append(wx);weatherCard(wx,w).catch(()=>{});}if(data.trade)d.append(tradePanel(w,data.trade));const tabs=el('div','vw-tabs'),body=el('div');body.className='vw-profile-body';d.append(tabs,body);
  const draw=kind=>{body.replaceChildren();for(const b of tabs.children){b.dataset.selected=String(b.dataset.kind===kind);b.setAttribute('aria-pressed',String(b.dataset.kind===kind));}if(kind==='calaix'){calaixPanel(body,w).catch(fail);return;}if(kind==='shelf'){const box=el('div','act-list');body.append(box);root.gregalVentsShelf?.renderShelf(box,{wind:w.id});return;}if(kind==='activity'){const box=el('div','act-list');body.append(box);root.gregalVentsActivity?.renderActivity(box,{wind:w.id,winds:state.winds,onOpen:(it,k)=>{d.close();openActivity(it,k).catch(fail);}});return;}if(kind==='scheduled'){const box=el('div','act-list');{const lab=el('label','vw-check'),cb=el('input');cb.type='checkbox';cb.checked=w.followups!=='off';cb.onchange=async()=>{await call('/api/winds','POST',{id:w.id,name:w.name,color:w.color,role:w.role,style:w.style,followups:cb.checked?'on':'off'});w.followups=cb.checked?'on':'off';notice.textContent=t('Desat','Saved');};lab.append(cb,el('span','',t('Seguiments pel seu compte: si li expliques una cosa teva amb data, s’ofereix a tornar-hi després.','Follow-ups on its own: if you mention something of yours with a date, it offers to check back afterwards.')));body.append(lab);}body.append(box);const A=root.gregalVentsActivity;if(A)A.renderAutomations(box,{wind:w.id});return;}const memory=kind==='memory';body.append(el('p','vw-muted',memory?t('Preferències, decisions i coses sobre tu que aquest vent recorda. Valen per a tot el que fa: el xat, les rutines, el que vigila i els recordatoris amb feina. Corregeix-les aquí un cop i ja està.','Preferences, decisions and things about you this wind remembers. They apply to everything it does: chat, routines, what it watches and reminders with a task. Correct them here once and that’s it.'):t('Fets, documents i procediments que pot utilitzar per ajudar-te.','Facts, documents and procedures it can use to help you.')));const area=field(body,memory?t('Memòria','Memory'):t('Coneixement','Knowledge'),memory?data.memory:data.knowledge,true);area.maxLength=memory?8000:24576;body.append(btn(t('Desa els canvis','Save changes'),async()=>{await call(memory?'/api/winds/memoria':'/api/winds/memory',memory?'PUT':'POST',memory?{wind:w.id,memoria:area.value}:{wind:w.id,text:area.value});if(memory)data.memory=area.value;else data.knowledge=area.value;notice.textContent=t('Desat','Saved');},'vw-primary'));
   if(!memory){for(const skill of data.skills||[]){const detail=el('details','vw-document');detail.append(el('summary','',skill.Titol||skill.Nom),el('p','',skill.Cos));body.append(detail);}body.append(iconBtn('plus',t('Afegeix un document o procediment','Add a document or procedure'),()=>knowledgeDocument(w),'vw-button vw-add'));}
  };for(const [id,a,b]of [['calaix','Calaix','Drawer'],['memory','Memòria','Memory'],['knowledge','Coneixement','Knowledge'],['scheduled','Programat','Scheduled'],['shelf','Fet','Made'],['activity','Activitat','Activity']]){const n=btn(t(a,b),()=>draw(id));n.dataset.kind=id;tabs.append(n);}tabs.setAttribute('aria-label',t('Seccions del perfil','Profile sections'));const notice=el('p','vw-status');notice.setAttribute('role','status');d.append(notice);draw(data.trade?'calaix':'memory');
  d.append(btn(t('Arxiva el vent i conserva la seva informació','Archive wind and keep its information'),async()=>{await call('/api/winds','DELETE',{id:w.id});d.close();await load();route('library');},'vw-archive'));
 }
 async function windCards(w){
  const d=dialog(t('Fitxes de '+w.name,'Cards for '+w.name));d.append(el('p','vw-muted',t('Informació que vols consultar i actualitzar quan calgui.','Information to check and refresh when needed.')));const list=el('div');d.append(list);
  const draw=async()=>{const data=await call('/api/winds/cards?wind='+encodeURIComponent(w.id));list.replaceChildren();if(!data.cards.length)list.append(el('p','vw-muted',t('Encara no hi ha cap fitxa.','No cards yet.')));for(const card of data.cards){const box=el('article','vw-document');box.append(el('h3','',card.title),el('p','vw-muted',card.updated?t('Actualitzada: ','Updated: ')+new Date(card.updated).toLocaleString():t('Encara no actualitzada','Not updated yet')),el('p','vw-muted',card.prompt));const text=el('pre','vw-library-text',card.content||t('Prem Actualitza per cercar informació.','Press Refresh to research this topic.'));box.append(text);const update=btn(t('Actualitza','Refresh'),async()=>{update.disabled=true;update.textContent=t('Actualitzant…','Refreshing…');try{await call('/api/winds/cards','POST',{wind:w.id,action:'refresh',id:card.id});await draw();}catch(e){fail(e);}finally{update.disabled=false;update.textContent=t('Actualitza','Refresh');}},'vw-primary');box.append(update);list.append(box);}};
  const title=field(d,t('Nom de la fitxa','Card title')),prompt=field(d,t('Què ha de cercar i actualitzar?','What should be researched and updated?'),'',true);d.append(btn(t('Crea la fitxa','Create card'),async()=>{await call('/api/winds/cards','POST',{wind:w.id,action:'create',title:title.value,prompt:prompt.value});title.value='';prompt.value='';await draw();},'vw-primary'));await draw();
 }
 function knowledgeDocument(w){const d=dialog(t('Afegeix coneixement','Add knowledge')),title=field(d,t('Títol','Title')),description=field(d,t('Quan li serà útil?','When is it useful?')),body=field(d,t('Contingut','Content'),'',true),file=el('input');file.type='file';file.accept='.md,.txt,.csv,.json';file.setAttribute('aria-label',t('Importa un document de text','Import a text document'));file.onchange=async()=>{const f=file.files[0];if(f){if(f.size>50000)throw new Error(t('El document és massa gran (màxim 50 KB).','Document too large (maximum 50 KB).'));body.value=await f.text();if(!title.value)title.value=f.name;}};d.append(file,btn(t('Desa el document','Save document'),async()=>{if(!title.value.trim()){title.focus();return;}await call('/api/winds/coneixements','PUT',{wind:w.id,nom:title.value,titol:title.value,descripcio:description.value||t('Document de referència: ','Reference document: ')+title.value,cos:body.value});d.close();},'vw-primary'));}

 async function agentOffer(host){
  const url='/api/winds/import-skills';
  try{
   const {offers}=await call(url+'?offers=1');
   if(!offers?.length||!host.isConnected||host!==content)return;
   const box=el('aside','vw-agent-offer');
   box.setAttribute('role','status');
   const offer=offers[0];
   box.append(el('span','',!offer.Count?t('He trobat l’agent ','I found the agent ')+offer.Label:t('He trobat '+offer.Count+' skills de '+offer.Label+'.','I found '+offer.Count+' skills from '+offer.Label+'.')));
   box.append(btn(t('Crea un vent','Create a wind'),()=>importSkills(offer,'new')),
    ...(offer.Count?[btn(t('Importa skills','Import skills'),()=>importSkills(offer,'winds'))]:[]),
    btn(t('Descarta','Dismiss'),async()=>{
     await call(url,'POST',{Dismiss:true,Source:offer.ID,Revision:offer.Revision});box.remove();
    }));
   host.append(box);
  }catch{/* Discovery must not interrupt chat. */}
 }
 async function importSkills(offer=null,destination='new'){
  const url='/api/winds/import-skills', d=dialog(t('Importa un agent','Import an agent'));
  d.classList.add('vw-import');
  const message=el('p','vw-muted',t('Buscant agents…','Looking for agents…'));
  message.setAttribute('role','status');d.append(message);
  const error=e=>{message.textContent=e.message;message.scrollIntoView?.({block:'nearest'});};
  try{
   const [{sources},{winds}]=await Promise.all([call(url),call('/api/winds')]);
   message.textContent=sources?.length?t('Agents detectats. Tria quin vols importar.','Detected agents. Choose one to import.'):t('No he trobat agents accessibles en aquest servidor.','No accessible agents found on this server.');
   const choices=el('div','vw-import-choices'),panel=el('div');
   let version=0;
   function show(items,label,source=null,persona=""){
    panel.replaceChildren();
    if(!source)panel.append(el('h3','',label));
    if(!items.length&&!persona){panel.append(el('p','vw-muted',t('Cap SKILL.md disponible.','No SKILL.md available.')));return;}
    const picked=new Set(source?.Hermes&&destination==='new'?items.filter(x=>!x.Bundled||x.Learned):[]),search=el('input','vw-search');
    search.type='search';search.placeholder=t('Cerca per nom, tema o contingut…','Search by name, topic or content…');search.setAttribute('aria-label',search.placeholder);
    const count=el('strong'),list=el('div','vw-import-list');
    const sync=()=>{count.textContent=t(picked.size+' de '+items.length+' seleccionades',picked.size+' of '+items.length+' selected');review.disabled=!picked.size&&!(target.value==='new'&&useVoice.checked&&voice?.value.trim());};
    const visible=()=>items.filter(x=>[x.Name,x.Category,x.Description,x.Body].join(' ').toLowerCase().includes(search.value.trim().toLowerCase()));
    function draw(){
     list.replaceChildren();
     for(const x of visible()){
      const row=el('div','vw-import-row'),check=el('input'),detail=el('details');
      check.type='checkbox';check.checked=picked.has(x);check.setAttribute('aria-label',x.Name);
      check.onchange=()=>{if(check.checked)picked.add(x);else picked.delete(x);sync();};
      const title=el('summary','',x.Name);
      const providerTools=/\b(?:skill_view|skill_manage|skills_list|execute_code|delegate_task|send_message)\b|\$HERMES_HOME/i.test(x.Body);
      const kind=x.Learned?t('Apresa','Learned'):x.Bundled?t('De sèrie','Bundled'):t('Externa','External');
      title.append(el('small','vw-muted',[kind,x.Category,x.Description,providerTools?t('Comprova les eines del proveïdor','Check provider-specific tools'):''].filter(Boolean).join(' · ')));
      detail.append(title,el('pre','',x.Body));row.append(check,detail);list.append(row);
     }
     sync();
    }
    search.oninput=draw;
    const actions=el('div','vw-import-pick');
    actions.append(btn(t('Tria les visibles','Select visible'),()=>{visible().forEach(x=>picked.add(x));draw();}),
      btn(t('Desmarca-les','Clear'),()=>{picked.clear();draw();}));
    if(items.some(x=>x.Learned))actions.append(btn(t('Tria les apreses','Select learned'),()=>{items.filter(x=>x.Learned).forEach(x=>picked.add(x));draw();}));
    const target=el('select'),newWind=el('div'),existing=el('div','vw-import-choices');
    target.setAttribute('aria-label',t('Destí','Destination'));
    for(const [id,text] of [['new',t('Un vent nou','A new wind')],['winds',t('Vents concrets','Selected winds')],['shared',t('Tots els meus vents i Codi','All my winds and Codi')]]){
     const option=el('option','',text);option.value=id;target.append(option);
    }
    const name=field(newWind,t('Nom del vent','Wind name'),label.includes(' · ')?label.split(' · ').pop().replace(/^default$/,''):'');
    target.value=items.length?destination:'new';target.hidden=!items.length;
    const voice=persona?field(newWind,t('Instruccions del perfil · revisa-les abans de copiar','Profile instructions · review before copying'),persona,true):null;
    const useVoice=el('input');useVoice.type='checkbox';
    if(voice){useVoice.onchange=sync;voice.oninput=sync;const opt=el('label');opt.append(useVoice,t('Copia aquestes instruccions al nou vent','Copy these instructions to the new wind'));newWind.append(opt);}
    if(source?.Name)name.value=source.Name;
    const selected=new Set();
    for(const w of winds){
     const wrap=el('label'),check=el('input');check.type='checkbox';check.onchange=()=>check.checked?selected.add(w.id):selected.delete(w.id);
     wrap.append(check,w.name);existing.append(wrap);
    }
    target.onchange=()=>{newWind.hidden=target.value!=='new';existing.hidden=target.value!=='winds';sync();};
    const status=el('p','vw-muted');status.setAttribute('role','status');
    const review=btn(t('Revisa la importació','Review import'),async()=>{
     const req={Items:[...picked].map(({Name,Body})=>({Name,Body}))};
     if(source?.ID){req.Source=source.ID;req.Revision=source.Revision||(offer?.ID===source.ID?offer.Revision:'');}
     if(target.value==='new'&&voice&&useVoice.checked)req.Persona=voice.value;
     if(target.value==='new'){req.Create=name.value.trim();if(!req.Create){name.focus();return;}}
     if(target.value==='winds'){req.Winds=[...selected];if(!selected.size){status.textContent=t('Tria un vent.','Select a wind.');return;}}
     if(target.value==='shared')req.Shared=true;
     review.disabled=true;
     try{
      const plan=await call(url,'POST',req);
      const confirm=dialog(t('Revisa la importació','Review import'));
      const destination=req.Create||req.Winds?.map(id=>winds.find(w=>w.id===id).name).join(', ')||t('Tots els meus vents i Codi','All my winds and Codi');
      confirm.append(el('h3','',destination),el('p','',req.Items.map(x=>x.Name).join(', ')));
      if(req.Persona)confirm.append(el('pre','vw-profile-preview',req.Persona));
      if(plan.Skipped?.length)confirm.append(el('p','',t('Ja hi són','Already present')+' · '+plan.Skipped.join(', ')));
      if(plan.Changed?.length)confirm.append(el('p','',t('Versions diferents que es conservaran','Different versions kept unchanged')+' · '+plan.Changed.join(', ')));
      confirm.append(el('p','vw-muted',t('Revisa les instruccions i els possibles secrets. Les eines pròpies del proveïdor, els adjunts, les converses i la memòria queden fora.','Review instructions and possible secrets. Provider tools, attachments, chats and memory are excluded.')));
      const note=el('p');confirm.append(note);
      if(plan.Count||plan.PersonaOnly){
       const save=btn(plan.PersonaOnly?t('Importa l’agent','Import agent'):t('Importa','Import')+' ('+plan.Count+')',async()=>{
        save.disabled=true;
        try{
         const result=await call(url,'POST',{...req,Confirm:true});
         confirm.close();panel.replaceChildren();choices.replaceChildren();
         message.textContent=result.PersonaOnly?t('Vent creat','Wind created')+' · '+destination:t('Skills importades','Skills imported')+' · '+result.Count+' · '+destination;
         if(mounted){state.winds=(await call('/api/winds')).winds;renderNav();render();}
        }catch(e){note.textContent=e.message;save.disabled=false;}
       },'vw-primary');confirm.append(save);
      }
      confirm.append(btn(t('Torna','Back'),()=>confirm.close()));
     }catch(e){status.textContent=e.message;}finally{sync();}
    },'vw-primary');
    target.onchange();if(items.length)panel.append(el('h3','',t('Per a qui?','Who is it for?')));
    panel.append(target,newWind,existing);
    if(items.length){const head=el('div','vw-import-head');head.append(count,actions);panel.append(head,search,list);}
    const foot=el('div','vw-dialog-foot');foot.append(el('p','vw-muted',t('En revisar, enviaràs les skills triades al teu servidor Gregal.','Review sends the selected skills to your Gregal server.')),review);
    panel.append(status,foot);draw();
   }
   async function loadSource(src){
    const v=++version;for(const b of choices.children)if(b.source)b.setAttribute('aria-pressed',String(b.source===src));panel.replaceChildren(el('p','vw-muted',t('Llegint…','Reading…')));
    try{const data=await call(url+'?source='+encodeURIComponent(src.ID));if(v===version)show(data.items||[],src.Label,{...src,Revision:data.revision||src.Revision},data.persona);}catch(e){error(e);}
   }
   for(const src of sources||[]){
    const pick=btn(src.Label,()=>loadSource(src),'vw-button');pick.source=src;
    choices.append(pick);
   }
   const initial=(sources||[]).find(src=>src.ID&&src.ID===offer?.ID);
   if(initial)await loadSource(initial);
   const files=el('input');files.type='file';files.multiple=true;files.setAttribute('webkitdirectory','');files.hidden=true;
   files.onchange=async()=>{
    const v=++version;
    try{
     const chosen=Array.from(files.files).filter(f=>f.name==='SKILL.md'&&!f.webkitRelativePath.split('/').slice(1).some(n=>n.startsWith('.')));
     if(chosen.length>500||chosen.some(f=>f.size>262144)||chosen.reduce((a,f)=>a+f.size,0)>8388608)throw Error(t('Tria una subcarpeta més petita.','Choose a smaller subfolder.'));
     const items=await Promise.all(chosen.map(async f=>{
      const Body=await f.text(),parts=f.webkitRelativePath.split('/');
      return {Name:parts.at(-2),Category:parts.slice(1,-2).join('/'),Body};
     }));
     if(v===version)show(items,chosen[0]?.webkitRelativePath.split('/')[0]||t('Carpeta','Folder'));
    }catch(e){error(e);}
   };
   const manual=el('details');manual.append(el('summary','',t('Altres opcions','Other options')),files,btn(t('Tria una carpeta…','Choose a folder…'),()=>files.click()));
   choices.append(btn(t('Torna a buscar','Search again'),()=>{d.close();return importSkills(null,destination);},'vw-quiet'));
   d.append(choices,manual,panel);
  }catch(e){error(e);}
 }
 async function library(){heading(t('Biblioteca','Library'),t('La memòria i el coneixement es poden conservar, recuperar i compartir entre vents.','Memory and knowledge can be kept, recovered and shared between winds.'));const offer=btn(t('Importa skills','Import skills'),importSkills);
  content.append(offer);
  // List profiles only. Read their instructions after the user picks one.
  call('/api/winds/import-skills').then(({sources})=>{
   if(!offer.isConnected||!sources?.length)return;
   const providers=[...new Set(sources.map(src=>src.Label.split(' · ')[0].replace(/^Hermes \d+$/,'Hermes')))];
   offer.textContent=t('Importa skills de ','Import skills from ')+providers.join(', ')+'…';
  }).catch(()=>{});
  const tabs=el('div','vw-tabs');for(const [id,a,b]of [['all','Tot','All'],['active','Actius','Active'],['archived','Arxivats','Archived']]){const n=btn(t(a,b),()=>{state.filter=id;render();});n.dataset.selected=String(state.filter===id);tabs.append(n);}content.append(tabs);const search=el('input','vw-search');search.placeholder=t('Cerca a la biblioteca…','Search the library…');search.setAttribute('aria-label',search.placeholder);content.append(search);const list=el('div','vw-library-list');content.append(list);const target=content;
  try{state.library=(await call('/api/winds/library')).items||[];if(content!==target)return;
   const draw=()=>{list.replaceChildren();const items=state.library.filter(i=>(state.filter==='all'||state.filter==='active'&&i.kind==='active'||state.filter==='archived'&&['archived','recovered'].includes(i.kind))&&(i.wind.name+' '+i.memory+' '+i.knowledge).toLowerCase().includes(search.value.toLowerCase()));for(const item of items){const row=el('article','vw-library-item');const copy=el('div');copy.append(el('h2','',item.wind.name),el('p','vw-muted',(item.kind==='active'?t('Actiu','Active'):item.kind==='version'?t('Còpia abans d’un traspàs','Copy before a transfer'):t('Arxivat · recuperable','Archived · recoverable'))),el('p','',(item.memory?t('Memòria','Memory'):'')+(item.memory&&item.knowledge?' · ':'')+(item.knowledge?t('Coneixement','Knowledge'):'')));row.append(face(item.wind),copy);const actions=el('div','vw-actions');actions.append(btn(t('Consulta','View'),()=>{const d=dialog(item.wind.name);d.append(el('h3','',t('Memòria','Memory')),el('pre','vw-library-text',item.memory||'—'),el('h3','',t('Coneixement','Knowledge')),el('pre','vw-library-text',item.knowledge||'—'));for(const sk of item.skills||[])d.append(el('h3','',sk.Titol||sk.Nom),el('pre','vw-library-text',sk.Cos));}));if(item.kind!=='active'&&item.kind!=='version'&&!state.winds.some(w=>w.id===item.wind.id))actions.append(btn(t('Recupera','Restore'),async()=>{await call('/api/winds/library','POST',{action:'restore',source:item.id});await load();route('library');}));actions.append(btn(t('Assigna…','Assign…'),()=>transfer(item)),btn(t('Exporta','Export'),()=>exportItem(item)));row.append(actions);list.append(row);}if(!items.length)list.append(el('p','vw-empty',t('Encara no hi ha informació en aquesta secció.','No information in this section yet.')));};search.oninput=draw;draw();
  }catch(e){fail(e);}
 }
 function transfer(item){const d=dialog(t('Comparteix el que sap','Share what they know'));d.append(el('p','vw-muted',t('S’afegeix a la informació del destí. Es conserva una còpia prèvia; els documents en conflicte no se sobreescriuen.','Adds to the destination’s information. A previous copy is kept; conflicting documents are not overwritten.')));const select=el('select');select.setAttribute('aria-label',t('Vent de destí','Destination wind'));for(const w of state.winds.filter(w=>w.id!==item.wind.id))select.append(new Option(w.name,w.id));d.append(select);const checks={};for(const [key,a,b]of [['memory','Memòria','Memory'],['knowledge','Coneixement i documents','Knowledge and documents']]){const label=el('label','vw-check'),box=el('input');box.type='checkbox';box.checked=true;checks[key]=box;label.append(box,el('span','',t(a,b)));d.append(label);}d.append(btn(t('Assigna la informació','Assign information'),async()=>{await call('/api/winds/library','POST',{action:'assign',source:item.id,target:select.value,memory:checks.memory.checked,knowledge:checks.knowledge.checked});d.close();render();},'vw-primary'));}
 async function exportItem(item){const response=await root.api('/api/winds/library?export='+encodeURIComponent(item.id));if(!response.ok)throw new Error(t('No s’ha pogut exportar','Export failed'));const url=URL.createObjectURL(await response.blob()),link=el('a');link.href=url;link.download='wind-information.json';link.click();setTimeout(()=>URL.revokeObjectURL(url),1000);}
 async function chooseFolder(){if(root.gregalPanels?.workspaces?.pick)return root.gregalPanels.workspaces.pick({title:t('Obre un projecte','Open a project'),onChoose:async path=>{try{await switchFolder(path);await refreshProjects();await openProject(state.projects.find(p=>p.path===state.workspace)||{path:state.workspace,name:state.workspace.split(/[\\/]/).pop()});return true;}catch(e){fail(e);return false;}}});const d=dialog(t('Obre un projecte','Open a project'));d.append(el('p','vw-muted',t('Les converses i els encàrrecs d’aquest projecte treballaran en aquesta carpeta.','This project’s conversations and tasks will work in this folder.')));const path=field(d,t('Carpeta del projecte','Project folder'),state.workspace);d.append(btn(t('Obre la carpeta','Open folder'),async()=>{await switchFolder(path.value);d.close();await refreshProjects();await openProject(state.projects.find(p=>p.path===state.workspace)||{path:state.workspace,name:state.workspace.split(/[\\/]/).pop()});},'vw-primary'));}
 async function switchFolder(path){if(path!==state.workspace){await call('/api/workspaces','POST',{path});state.workspace=path;await root.gregal?.refresh?.();}}
 async function refreshProjects(){const data=await call('/api/workspaces');state.projects=data.workspaces||[];state.workspace=data.current;}
 async function openProject(project){await switchFolder(project.path);route('project',project);}
 function projectView(){heading(state.active.name,t('Un lloc per conversar, treballar i trobar els resultats.','A place to talk, work and find the results.'));const path=el('p','vw-project-path');path.append(folder(),el('span','',state.active.path));content.append(path);content.append(iconBtn('plus',t('Nova conversa al projecte','New project conversation'),()=>{state.active={...state.active,project:true};state.view='home';render();},'vw-button vw-add'));const chats=state.chats.filter(c=>c.workspace===state.active.path);for(const c of chats)content.append(linkRow(c.name,()=>openChat(c)));taskList(state.tasks.filter(task=>task.workspace===state.active.path));}
 // El pati: la colla jugant; la feina real els porta al taller (winds-pati.js).
 function patiView(){content.classList.add('vw-pati-view');heading(t('El pati','The playground'),t('Els vents a l’hora del pati. Fes clic en un vent per saber què fa i què pensa; arrossega’n uns quants al cercle de guix per fer un grup o encarregar-los una feina.','Your winds at playtime. Click a wind to see what it is doing and thinking; drag a few into the chalk circle to make a group or give them a task.'));
  // 132: El Racó dels vents ja no té fila pròpia a la barra: s'hi entra des del pati, al costat de la campana.
  const raco=root.gregalPlugins?.viewAllowed?.('raco')===false?null:btn('',()=>root.gregal.setView('raco'),'pati-tool vw-pati-raco');if(raco)raco.append(navIcon('pati'),el('span','',t('El Racó dels vents','The winds’ corner')));
  if(!state.winds.length){content.append(el('p','vw-empty',t('Encara no hi ha cap vent al pati.','No winds in the playground yet.')),...(raco?[raco]:[]));return;}root.gregalPati?.mount(content,{winds:state.winds,tasks:state.tasks,talkTo,openChat,openThread:id=>openChat(state.chats.find(c=>c.id===id)||{id,name:'',members:[]}),call,notify:text=>{if(status)status.textContent=text;},refreshTasks:async()=>(await call('/api/winds/tasks?summary=1')).tasks||[]});if(raco)(content.querySelector('.pati-tools')||content).append(raco);}
 // Pestanyes dins d'un grup de la barra: Feina (en marxa · Fes ·
 // Automatitzacions) i Desat (desat · notes · comparticions). Així la barra
 // té poques entrades i res no queda amagat.
 const WORK_TABS=[['tasks','En marxa','In progress'],['fes','Fes','Do'],['activitat','Activitat','Activity',()=>route('activitat',{name:t('Activitat','Activity')})],['automatitzacions','Automatitzacions','Automations',()=>root.gregalWindWorkspace.open('automatitzacions')]];
 const SAVED_TABS=[['saved','Respostes','Replies'],['notes','Notes','Notes'],['publicacions','Comparticions','Sharing',()=>root.gregalWindWorkspace.open('publicacions')]];
 function pageTabs(items){const bar=el('div','vw-page-tabs');bar.setAttribute('role','tablist');for(const [id,a,b,go]of items){const on=state.view===id;const x=btn(t(a,b),go||(()=>route(id)),'vw-page-tab'+(on?' on':''));x.setAttribute('role','tab');x.setAttribute('aria-selected',String(on));bar.append(x);}content.append(bar);}
 function uniqueTasks(tasks=[]){
  return [...new Map(tasks.map(task=>[task.id||task,task])).values()];
 }
 let workBoardRequest=0;
 async function refreshWorkBoard(){
  const request=++workBoardRequest,previous=state.tasks;
  try {
   const records=uniqueTasks((await call('/api/winds/tasks?encarrecs=1')).tasks);
   if(request!==workBoardRequest||state.view!=='tasks'||previous!==state.tasks) return;
   if(JSON.stringify(records)===JSON.stringify(previous)||document.activeElement?.closest?.('.vw-feina-sec')) return;
   const top=content.scrollTop;
   state.tasks=records;render();content.scrollTop=top;
  } catch { /* Mantén visible el darrer estat conegut. */ }
 }
 function runningWithoutLocal(records,local){
  if(!local?.conversation?.id)return records;
  const matches=records.filter(task=>task.thread===local.conversation.id&&task.task===local.name&&!local.knownTasks.has(task.id));
  return matches.length===1?records.filter(task=>task!==matches[0]):records;
 }
 function tasks(){
  // Feina, com la pantalla de tasques de Duet: tot el que Gregal fa per tu.
  // T'espera (les mateixes targetes de permís del fil), Ara (el torn en marxa i
  // les feines de la colla que corren), Programat (vigilàncies, recordatoris i
  // rutines) i Fet. Abans només hi sortien les feines de la colla: la feina del
  // mateix Gregal i els permisos pendents no es veien enlloc fora del fil.
  heading(t('Feina','Work'),t('El que Gregal fa per tu: el que t’espera, el que fa ara, el que té programat i el que ha acabat.','What Gregal does for you: what is waiting for you, what it is doing now, what is scheduled and what is done.'));pageTabs(WORK_TABS);
  const section=(cls,title)=>{const s=el('section','vw-feina-sec '+cls),h=el('h3','vw-feina-h'),n=el('span','vw-feina-n');h.append(el('span','',title),n);s.append(h);content.append(s);
   const set=k=>{n.textContent=k?String(k):'';n.hidden=!k;};return {s,set};};
  const wait=section('vw-feina-wait',t('T’espera','Waiting for you'));wait.s.append(el('div','vw-asks vw-feina-asks'));
  wait.set(state.asks.length);wait.s.hidden=!state.asks.length;paintAsks();loadAsks();
  const paused=state.tasks.filter(taskIsPaused);
  if(paused.length){const held=section('vw-feina-paused',t('En pausa','Paused'));held.set(paused.length);taskList(paused,held.s);}
  const running=state.tasks.filter(task=>!taskIsPaused(task)&&['started','working','running'].includes(task.status));
  const live=runningWithoutLocal(running,state.working?state.liveActive:null);
  const done=state.tasks.filter(task=>!taskIsPaused(task)&&!running.includes(task));
  const chatsNow=[...turns.values()].filter(x=>x.pending&&!x.pending.enc);
  if(state.working||chatsNow.length||live.length){
   const now=section('vw-feina-now',t('Ara','Now'));now.set((state.working?1:0)+chatsNow.length+live.length);
   const gregal=state.winds.find(x=>x.id==='gregal');
   if(state.working){const w=gregal;
    const steps=(state.liveEvents||[]).map(logLine).filter(Boolean).map(([,what,detail])=>detail?what+' · '+detail:what);
    now.s.append(workCard('local',w,state.liveActive?.name||t('Gregal hi està treballant','Gregal is working on it'),steps,[btn(t('Mira-ho ›','See it ›'),()=>route('task',state.liveActive||{name:state.liveSnapshot?.task||'',live:true}),'vw-button')]));}
   // Cada conversa amb un torn en marxa, la seva targeta: qui hi treballa i per on va.
   for(const x of chatsNow){const p=x.pending,chat=state.chats.find(c=>c.id===x.thread),thread=(state.solo||[]).find(th=>th.name===x.thread&&th.wind===p.wind),w=state.winds.find(y=>y.id===p.wind)||state.winds.find(y=>chat?.members?.includes(y.id))||gregal,who=w?.name||'Gregal';
    now.s.append(workCard('chat:'+x.thread,w,chat?.name||thread?.title||t(who+' hi està treballant',who+' is working on it'),[...workSteps(p.steps).map(s=>s.label),progressLabel(p)].filter(Boolean),[btn(t('Mira-ho ›','See it ›'),()=>openRunning(p),'vw-button')]));}
   for(const task of live){const owner=Object.values(task.agents||{})[0],w=state.winds.find(x=>x.name===owner)||{name:owner,color:'#BFC7DF',style:'psn'};
    const steps=(task.events||[]).map(logLine).filter(Boolean).map(([,what,detail])=>detail?what+' · '+detail:what);
    const paths=[...new Set((task.events||[]).filter(e=>e.type==='tool_result'&&e.path).map(e=>e.path))];
    const links=paths.slice(0,4).map(p=>{const b=iconBtn('open',p.split(/[\\/]/).pop(),async()=>{await switchFolder(task.workspace||state.workspace);await root.gregalWindRunner.openResult('',task.task,p);},'vw-button');b.title=p;return b;});
    links.push(btn(t('Obre la feina','Open the task'),()=>openTaskItem(task),'vw-button'));
    now.s.append(workCard('task:'+task.id,w,task.task,steps,links));}
  }
  const sch=section('vw-feina-sched',t('Programat','Scheduled')),box=el('div','vw-feina-auto');sch.s.append(box);
  if(root.gregalVentsActivity?.renderAutomations)root.gregalVentsActivity.renderAutomations(box,{compact:true,onCount:n=>sch.set(n)}).catch(fail);
  sch.s.append(iconBtn('plus',t('Una nova rutina','New routine'),newRoutine,'vw-button vw-add'));
  const fet=section('vw-feina-done',t('Fet','Done'));fet.set(done.length);
  if(done.length)taskList(done,fet.s);
  // 136: el que han fet els vents (documents, webs, gràfics) és feina acabada: viu aquí, no a Desat.
  const made=el('div','vw-saved');fet.s.append(made);
  if(root.gregalVentsActivity)root.gregalVentsActivity.renderSaved(made,{onCard:it=>{const w=state.winds.find(x=>x.id===it.wind);if(w)windCards(w);}});else made.append(el('p','vw-muted',t('Carregant…','Loading…')));
 }
 // 136: una feina en marxa és una targeta amb la cara de qui la porta que s'obre al lloc amb els passos i els enllaços.
 const expandedWorkCards=new Set();
 function workCard(id,w,title,steps,links){const card=el('article','vw-feina-card'),head=el('button','vw-feina-card-head'),body=el('div','vw-feina-card-body'),inner=el('div','vw-feina-card-inner');
  if(w?.color)card.style.setProperty('--vw-card',w.color);
  head.type='button';
  const chev=el('span','vw-feina-chev');chev.setAttribute('aria-hidden','true');
  const recent=steps.filter((step,index)=>step!==steps[index-1]).slice(-5);
  const copy=el('div','vw-feina-card-copy');copy.append(el('strong','',title));
  copy.append(el('small','', [w?.name,recent.at(-1)].filter(Boolean).join(' · ')||t('S’hi està posant…','Getting started…')));
  head.append(face(w,null,36),copy,el('span','vw-task-state is-running',statusName('working')),chev);
  const list=el('ol','vw-feina-steps');for(const s of recent)list.append(el('li','',s));
  if(!steps.length)list.append(el('li','',t('S’hi està posant…','Getting started…')));
  const row=el('div','vw-feina-links');row.append(...links);inner.append(list,row);body.append(inner);
  const setOpen=open=>{card.classList.toggle('open',open);head.setAttribute('aria-expanded',String(open));body.inert=!open;};
  setOpen(expandedWorkCards.has(id));
  head.onclick=()=>{const open=!expandedWorkCards.has(id);if(open)expandedWorkCards.add(id);else expandedWorkCards.delete(id);setOpen(open);};
  card.append(head,body);return card;}
 // Activitat (vents-activity.js): el que els vents han fet pel seu compte, de més nou a més vell.
 // Automatitzacions i Comparticions tenen pàgina pròpia a Codi; aquí es pinten dins del marc dels vents, amb les seves pestanyes.
 function automationsView(){heading(t('Feina','Work'),t('El que els teus vents fan sols: el resum del matí, els recordatoris, les rutines i el que vigilen.','What your winds do on their own: the morning briefing, reminders, routines and what they keep an eye on.'));pageTabs(WORK_TABS);const box=el('div','vw-embed');content.append(box);root.gregalAutomations?.load(box);}
 function sharingView(){heading(t('Desat','Saved'),t('Els enllaços que has compartit i les webs publicades.','The links you shared and the sites you published.'));pageTabs(SAVED_TABS);const box=el('div','vw-embed');content.append(box);root.gregalPublications?.load('',box);}
 function activityView(){heading(t('Feina','Work'),t('El que els vents han fet mentre no hi eres: feines, novetats, rutines i recordatoris.','What your winds did while you were away: work, news, routines and reminders.'));pageTabs(WORK_TABS);const box=el('div','act-list');content.append(box);root.gregalVentsActivity?.renderActivity(box,{winds:state.winds,onOpen:(it,k)=>openActivity(it,k).catch(fail)});}
 // Una novetat, un cor o un recordatori han parlat al xat del vent; una feina s'obre com des de Feina.
 // Una novetat és un missatge del fil (message_id): s'hi va i queda llegida. Només se'n guarden les 100 últimes:
 // d'una de més vella el servidor diu 404 i el xat es queda obert al final.
 async function openNews(id){await call('/api/winds/novetats/read','POST',{ids:[id]});const n=await call('/api/winds/novetats?id='+encodeURIComponent(id)).catch(()=>null);const row=[...(messages?.querySelectorAll('.vw-message')||[])].find(r=>n?.novetat?.message_id&&r.dataset.messageId===n.novetat.message_id);if(!row)return;row.classList.add('vw-message-focus');row.scrollIntoView({block:'center'});}
 async function openActivity(it,kind){const w=state.winds.find(x=>x.id===it.wind);if(kind==='chat'){if(!w)return;await talkTo(w,it.kind==='news'&&it.session||'');if(it.kind==='news')await openNews(it.ref);return;}state.tasks=uniqueTasks((await call('/api/winds/tasks?encarrecs=1')).tasks);const task=state.tasks.find(x=>x.id===it.ref);if(!task)throw new Error(t('aquesta feina ja no hi és.','this work is no longer there.'));state.events=task.events||[];state.snapshot=null;route('task',{...task,name:task.task});}
 // 099: una novetat que arriba ara (watchNews, winds.js) es nota al moment: la cara del vent rebota amb un punt
 // a la barra i a la portada, les converses recents es refresquen, i surt un avís que obre el missatge; amb la
 // pestanya amagada, una notificació del sistema (la nativa a l'escriptori) si n'hi ha permís.
 const askKey='gregal.winds.notifyAsked';
 function newsDot(n,w){n.dataset.wind=w.id;if(root.gregalWinds.hasNews?.(w.id))n.append(el('span','vw-news-dot'));}
 const newsText=n=>clip(String(n.text||'').replace(/[#*_`>]+/g,' '),140);
 const openNovetat=n=>{if(root.gregal?.viewActual?.()!=='vents')root.gregal?.setView?.('vents');return openActivity({wind:n.wind,kind:'news',ref:n.id,session:n.session||''},'chat');};
 async function heardNews(list){
  await refreshSolo();if(!mounted)return;renderNav();
  if(state.view==='home'&&content){const old=content.querySelector('.vw-start-recent');if(startRecent()&&old)old.replaceWith(content.lastChild);
   for(const b of content.querySelectorAll('.vw-start-face'))if(!b.querySelector('.vw-news-dot')&&root.gregalWinds.hasNews?.(b.dataset.wind))b.append(el('span','vw-news-dot'));}
  const winds=new Set(list.map(n=>n.wind));
  for(const b of [...nav.querySelectorAll('.vw-nav-channel'),...(content?.querySelectorAll('.vw-start-face')||[])])if(winds.has(b.dataset.wind)){b.classList.add('vw-bounce');setTimeout(()=>b.classList.remove('vw-bounce'),1200);}
  // La novetat de la conversa que tens davant ja hi surt: sense avís a sobre.
  const looking=!root.document?.hidden&&state.view==='chat'?state.active?.id:null;
  for(const n of list)if(!looking||n.session!==looking)alertNews(n);
  // La novetat és de la conversa oberta (un encàrrec que ha acabat): la resposta hi surt ara, sense tornar-hi a entrar.
  const open=state.view==='chat'&&state.active;if(open&&list.some(n=>n.wind===open.wind&&(!n.session||n.session===open.id)))reloadThread(open);
 }
 // Tocar l'avís de l'escriptori obre la novetat, com al navegador (abans no feia res).
 const notified=new Map();
 // Un sol oient encara que el plafó es munti més d'una vegada: el darrer muntatge és el que obre.
 root.__gregalNewsOpen=open=>{const d=/^decisio:(.+)$/.exec(open),a=d&&notifiedAsks.get(d[1]);if(a){notifiedAsks.delete(d[1]);openAsk(a).catch(fail);return;}const m=/^novetat:(.+)$/.exec(open);const n=m&&notified.get(m[1]);if(n){notified.delete(m[1]);openNovetat(n).catch(fail);}};
 const notifiedAsks=new Map();
 if(!root.__gregalNewsOpenHooked){root.__gregalNewsOpenHooked=true;root.gregalDesktop?.onNotificationOpen?.(open=>root.__gregalNewsOpen?.(open));}
 function alertNews(n){
  const name=state.winds.find(w=>w.id===n.wind)?.name||n.name||'';
  // A l'escriptori, també amb la finestra visible però darrere d'una altra (com agent-browser.js).
  if((document.hidden||document.hasFocus?.()===false)&&root.gregalDesktop?.notify){notified.set(String(n.id),n);root.gregalDesktop.notify(name||'Gregal',newsText(n),'novetat:'+n.id).then(ok=>{if(!ok)toast(n,name);},()=>toast(n,name));return;}
  if(document.hidden&&root.Notification?.permission==='granted'){const note=new root.Notification(name,{body:newsText(n),tag:n.id});note.onclick=()=>{root.focus?.();note.close();openNovetat(n).catch(fail);};return;}
  toast(n,name);
 }
 function toast(n,name){
  let box=document.body.querySelector('.vw-toasts');
  if(!box){box=el('div','vw-toasts');box.setAttribute('role','status');document.body.append(box);}
  const item=el('div','vw-toast'),w=state.winds.find(w=>w.id===n.wind),close=()=>item.remove();
  const open=btn('',()=>{close();return openNovetat(n);},'vw-toast-open');if(w)open.append(face(w,null,28));open.append(el('span','',t(name+' t’ha escrit: ',name+' wrote to you: ')+newsText(n)));item.append(open);
  // El permís del navegador es demana una sola vegada i només si la persona ho tria.
  if(!root.gregalDesktop&&root.Notification?.permission==='default'&&!localStorage.getItem(askKey)){const ask=btn(t('Avisa’m quan no miri','Notify me when I’m away'),async()=>{localStorage.setItem(askKey,'1');ask.remove();await root.Notification.requestPermission();},'vw-toast-ask');item.append(ask);}
  item.append(iconOnly('close',t('Tanca','Close'),close,'vw-toast-close'));
  box.append(item);while(box.children.length>3)box.firstChild.remove();
  setTimeout(close,12000);
 }

async function wikiView(){
  heading(t('Wiki dels vents','Winds wiki'),t('Resums que es queden: el que s\'ha parlat, en pàgines.','Summaries that stay: what was talked about, as pages.'));
  const data=await call('/api/winds/wiki');if(!content.isConnected)return;
  const pages=data.pages||[];
  if(!pages.length){content.append(el('p','vw-empty',t('Encara no hi ha pàgines. Obre una conversa i tria «Desa a la wiki».','No pages yet. Open a conversation and choose “Save to wiki”.')));return;}
  for(const p of pages){
    const row=btn('',()=>openWikiPage(p),'vw-wiki-row');
    row.append(el('strong','',p.titol||p.nom));
    if(p.descripcio)row.append(el('span','',p.descripcio));
    row.append(el('small','',wikiMeta(p)));
    content.append(row);
  }
}
const wikiMeta=p=>[p.autor,p.updated?new Date(p.updated).toLocaleDateString(document.documentElement.lang||undefined,{day:'numeric',month:'short',year:'numeric'}):''].filter(Boolean).join(' · ');
async function openWikiPage(p){
  const d=dialog(p.titol||p.nom);d.classList.add('vw-wiki-dialog');
  let full;try{full=(await call('/api/winds/wiki/'+encodeURIComponent(p.nom))).page;}catch(e){full=p;}
  if(full.descripcio)d.append(el('p','vw-wiki-lede',full.descripcio));
  const meta=wikiMeta(full);if(meta)d.append(el('p','vw-muted',meta));
  const body=el('div','vw-result-text');
  if(root.gregalMD)body.innerHTML=root.gregalMD.render(full.cos||'');else body.textContent=full.cos||'';
  d.append(body,btn(t('Esborra la pàgina','Delete page'),async()=>{if(!await (globalThis.gregalConfirm||confirm)(t('Esborrar aquesta pàgina de la wiki?','Delete this wiki page?'), {danger:true}))return;await call('/api/winds/wiki/'+encodeURIComponent(p.nom),'DELETE');d.close();route('wiki');},'vw-archive'));
}
// Resumeix la conversa oberta en una pàgina; si ja en tenia, el servidor l'actualitza.
async function summarizeToWiki(){
  const chat=state.active;if(!chat?.id)return;
  status.removeAttribute('role');status.textContent=t('Resumint la conversa per a la wiki…','Summarizing the conversation for the wiki…');
  const data=await call('/api/winds/wiki/summary','POST',chat.legacyWind?{wind:chat.wind,session:chat.id}:{rotllana:chat.id});
  status.textContent=(data.updated?t('Pàgina actualitzada: ','Page updated: '):t('Pàgina creada: ','Page created: '))+(data.page?.titol||'');
  await openWikiPage(data.page);
}
async function showRoutines(container){container.replaceChildren(el('h2','vw-subtitle',t('Rutines','Routines')),el('p','vw-muted',t('Cerques i resums recurrents. Mantén Gregal obert perquè s’executin.','Recurring searches and summaries. Keep Gregal open for them to run.')),iconBtn('plus',t('Una nova rutina','New routine'),newRoutine,'vw-button vw-add'));const data=await call('/api/jobs');if(!container.isConnected)return;for(const job of (data.jobs||[]).filter(j=>j.wind)){const row=el('article','vw-routine');row.append(el('strong','',job.name),el('span','vw-muted',(job.enabled?t('Activa','Active'):t('Pausada','Paused'))+' · '+(job.next_due||job.time||'')),btn(job.enabled?t('Pausa','Pause'):t('Activa','Enable'),async()=>{await call('/api/jobs/save','POST',{...job,enabled:!job.enabled});await showRoutines(container);}));row.append(btn(t('Resultats','Results'),async()=>{const data=await call('/api/jobs/runs?job='+encodeURIComponent(job.id));const d=dialog(job.name);for(const run of data.runs||[]){const body=el('div','vw-result-text');const shown=run.output||(run.error?root.gregalFriendlyRunError(run.error):'');if(root.gregalMD)body.innerHTML=root.gregalMD.render(shown||'');else body.textContent=shown||'';d.append(el('p','vw-muted',new Date(run.finished_at).toLocaleString()),body);}if(!(data.runs||[]).length)d.append(el('p','vw-muted',t('Encara no s’ha executat.','No runs yet.')));}));container.append(row);}}
 async function newRoutine(){if(!crew().length)await activate(state.squad);const d=dialog(t('Una petita ajuda, cada dia.','A little help, every day.'));const name=field(d,t('Nom de la rutina','Routine name')),prompt=field(d,t('Què vols que cerqui o resumeixi?','What should it research or summarize?'),state.draft,true),time=field(d,t('Cada dia a les','Every day at'),'09:00');time.type='time';const select=el('select');select.setAttribute('aria-label',t('Vent responsable','Responsible wind'));for(const w of state.winds)select.append(new Option(w.name+' · '+roleName(w),w.id));select.value=crew()[0]?.id||state.winds[0]?.id;d.append(select,el('p','vw-muted',t('Fa servir la memòria i el coneixement actuals del vent. És una rutina de lectura i cerca; Gregal ha d’estar obert.','Uses the wind’s current memory and knowledge. This is a reading and research routine; Gregal must stay open.')),btn(t('Desa la rutina','Save routine'),async()=>{if(!name.value.trim()||!prompt.value.trim()){(!name.value.trim()?name:prompt).focus();return;}await call('/api/jobs/save','POST',{name:name.value,prompt:prompt.value,kind:'daily',time:time.value,enabled:true,notify:false,wind:select.value});d.close();route('tasks');},'vw-primary'));}
 // Cada feina diu qui hi ha treballat, quan, en quin projecte i què ha deixat.
 // Una feina que ja no treballa es pot treure del tauler (DELETE /api/winds/tasks).
 function taskGone(task){return !!task?.id&&!task.live&&['done','completed','failed','cancelled','interrupted'].includes(task.status);}
 async function removeTask(task,after){if(!await (globalThis.gregalConfirm||confirm)(t('Treure «','Remove “')+(task.task||t('aquesta feina','this task'))+t('» del tauler? Se n’esborra l’historial; els fitxers que ha fet es queden on són.','” from the board? Its history is deleted; the files it made stay where they are.'), {danger:true,ok:t('Treu','Remove')}))return;try{await call('/api/winds/tasks?id='+encodeURIComponent(task.id),'DELETE');state.tasks=state.tasks.filter(x=>x.id!==task.id);if(after)after();else render();}catch(e){fail(e);}}
 // Un encàrrec («enc-…», el porta un vent en segon pla) s'obre al xat del vent, on «Més opcions / Encàrrecs» mostra el resultat i «Reprèn».
 function taskIsPaused(task){
  return task.state==='blocked'||task.state==='waiting'||(!task.state&&task.status==='failed'&&String(task.id||'').startsWith('enc-')&&['stuck','budget'].includes(task.error));
 }
 function taskStateName(task){
  if(!taskIsPaused(task))return statusName(task.status);
  if(task.state==='waiting')return t('Espera una decisió','Awaiting a decision');
  if(task.error==='stuck')return t('En pausa per repetició','Paused after repeated steps');
  if(task.error==='budget')return t('Límit de feina assolit','Work limit reached');
  return t('Et necessita','Needs you');
 }
 function openTaskItem(task){if(String(task.id||'').startsWith('enc-')){const w=state.winds.find(x=>'wind:'+x.id===task.thread);if(w){talkTo(w,task.session||'').catch(fail);return;}}state.events=task.events||[];state.snapshot=null;route('task',{...task,name:task.task});}
 function taskList(items,parent=content){for(const task of items){const row=btn('',()=>openTaskItem(task),'vw-task-row');
   const who=el('span','vw-task-faces');for(const name of Object.values(task.agents||{}))who.append(face(state.winds.find(w=>w.name===name)||{name,color:'#BFC7DF',style:'psn'},null,26));
   const files=[...new Set((task.events||[]).filter(e=>e.type==='tool_result'&&e.path).map(e=>e.path.split(/[\\/]/).pop()))];
   const head=el('div','vw-task-head');head.append(who,el('strong','',task.task),el('span','vw-task-state is-'+(['done','completed'].includes(task.status)?'done':taskIsPaused(task)||['failed','cancelled'].includes(task.status)?'stopped':'running'),taskStateName(task)));
   const meta=[(task.workspace||'').replace(/[\\/]+$/,'').split(/[\\/]/).pop(),task.created?new Date(task.created).toLocaleString(document.documentElement.lang||undefined,{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'}):'',files.slice(0,3).join(', ')].filter(Boolean).join(' · ');
   row.append(head,el('small','',meta));
   // Treure-la del tauler: només si ja no treballa (fallada, interrompuda, acabada).
   if(taskGone(task)){const item=el('div','vw-task-item');item.append(row,iconBtn('close',t('Treu aquesta feina','Remove this task')+': '+(task.task||''),()=>removeTask(task),'vw-rule-x vw-task-del'));parent.append(item);}else parent.append(row);}
  if(!items.length)content.append(el('p','vw-empty',t('Encara no hi ha cap feina. Demana-la des de l’inici («Prepara’m una web per al club», «Analitza aquest CSV») i els vents s’hi posaran; aquí en veuràs el progrés i el resultat.','No work yet. Ask from home (“Build a website for the club”, “Analyze this CSV”) and your winds get on it; you will see the progress and the result here.')));}
 // Icones de la navegació dels vents: traç fi com les del rail, no caràcters Unicode.
 // Notes: el quadern de l'usuari (winds-notes.js); «Pregunta a un vent» obre el xat amb el text a punt.
 function notesView(){heading(t('Desat','Saved'),t('El que t’has guardat i el teu quadern, que els vents poden llegir i ampliar si els ho demanes.','What you kept and your notebook, which your winds can read and add to when you ask.'));pageTabs(SAVED_TABS);if(!root.gregalNotes){content.append(el('p','vw-muted',t('Carregant…','Loading…')));return;}const open=state.openNote;state.openNote=null;root.gregalNotes.view(content,{open,ask:text=>{route('home');if(input){input.value=text;input.focus();input.setSelectionRange(text.length,text.length);}}});}
 // Fes (com la pestanya Do de Duet): plantilles per començar. Les completes s'envien d'un toc;
 // les que tenen un buit obren un camp a la targeta; les del dia es poden fer cada dia (Gregal en fa una rutina).
 // Android: Fes.kt (fesTemplates), amb els mateixos textos.
 const FES=()=>[
  [t('El teu dia','Your day'),[
   {i:'☀️',a:t('Llista del dia','Today list'),b:t('Calendari, avisos i pendents, per ordre.','Calendar, reminders and to-dos, in order.'),p:t("Fes-me la llista d'avui: què tinc al calendari, quins avisos i què tinc pendent, per ordre d'hora i d'importància. Curt.","Make me today's list: what's on my calendar, which reminders and what's pending, ordered by time and importance. Keep it short."),daily:'08:00'},
   {i:'📬',a:t('Triatge del correu','Email triage'),b:t('El que necessita resposta, primer.','What needs a reply, first.'),p:t("Mira el meu correu d'avui i fes-ne el triatge: què necessita resposta meva, què és informatiu i què és brossa. Proposa'm respostes curtes per als importants, sense enviar res.","Look at today's email and triage it: what needs my reply, what is informational and what is junk. Draft short replies for the important ones, without sending anything."),daily:'09:00'},
   {i:'🗓️',a:t('Prepara la setmana','Plan the week'),b:t('Reunions, entregues i forats lliures.','Meetings, deadlines and free slots.'),p:t('Prepara-me la setmana: reunions, entregues i avisos, i on tinc forats lliures per concentrar-me.','Plan my week: meetings, deadlines and reminders, and where I have free slots to focus.')},
  ]],
  [t('Busca i compara','Find and compare'),[
   {i:'🏷️',a:t('Compara preus','Compare prices'),b:t('Tres opcions amb preu i on.','Three options with price and where.'),p:t("Compara'm preus de {x}: tres opcions amb el preu, on comprar-les i quina em recomanes.",'Compare prices for {x}: three options with the price, where to buy them and which you recommend.'),x:t('Què vols comparar?','What do you want to compare?')},
   {i:'🍽️',a:t('Troba un restaurant','Find a restaurant'),b:t('A prop, obert i amb taula.','Nearby, open and with a table.'),p:t("Troba'm tres restaurants per a {x}, amb horari, preu aproximat i com reservar.",'Find me three restaurants for {x}, with opening hours, rough price and how to book.'),x:t('On i per a quan?','Where and when?')},
   {i:'📰',a:t('Resumeix una web','Summarise a page'),b:t("L'essencial en cinc línies.",'The gist in five lines.'),p:t("Llegeix {x} i fes-me'n un resum de cinc línies amb el que importa.",'Read {x} and give me a five-line summary of what matters.'),x:t("Enganxa l'adreça",'Paste the address')},
  ]],
  [t('Escriu i prepara','Write and prepare'),[
   {i:'✉️',a:t('Escriu un correu','Write an email'),b:t("T'ensenya l'esborrany abans d'enviar.",'Shows you the draft before sending.'),p:t("Escriu un correu per {x}. Ensenya'm l'esborrany i no l'enviïs.",'Write an email to {x}. Show me the draft and do not send it.'),x:t('A qui i per a què?','To whom and what for?')},
   {i:'🤝',a:t('Prepara una reunió','Prepare a meeting'),b:t('Ordre del dia i què portar.','Agenda and what to bring.'),p:t("Prepara'm la reunió de {x}: ordre del dia, preguntes clau i què he de portar.",'Prepare my meeting about {x}: agenda, key questions and what I need to bring.'),x:t('De què va la reunió?','What is the meeting about?')},
   {i:'🧳',a:t('Planifica un viatge','Plan a trip'),b:t('Transport, dormir i què fer.','Transport, where to sleep and what to do.'),p:t("Planifica'm un viatge a {x}: com hi vaig, on dormir i què fer, amb preus aproximats.",'Plan a trip to {x}: how to get there, where to stay and what to do, with rough prices.'),x:t('On i quins dies?','Where and which days?')},
  ]],
  [t('Ordena i vigila','Tidy and watch'),[
   {i:'🗂️',a:t('Endreça una carpeta','Tidy a folder'),b:t("Et proposa l'ordre abans de moure res.",'Proposes an order before moving anything.'),p:t("Mira la carpeta {x} i proposa'm com endreçar-la. No moguis res fins que t'ho digui.",'Look at the folder {x} and propose how to tidy it. Do not move anything until I say so.'),x:t('Quina carpeta?','Which folder?')},
   {i:'📉',a:t('Vigila un preu','Watch a price'),b:t("T'avisa quan baixa.",'Tells you when it drops.'),p:t("Vigila el preu de {x} i avisa'm si baixa.",'Watch the price of {x} and tell me if it drops.'),x:t('Què i fins a quin preu?','What, and below which price?')},
   {i:'⏰',a:t("Recorda-m'ho",'Remind me'),b:t("Un avís a l'hora que diguis.",'A reminder at the time you say.'),p:t("Recorda'm {x}.",'Remind me {x}.'),x:t('Què i quan?','What and when?')},
  ]],
 ];
 // Envia una plantilla a Gregal en una conversa nova: el compositor de la portada la crea.
 function sendToGregal(text){newChat();if(!input||!composer)return;input.value=text;state.draft=text;composer.requestSubmit();}
 function fesView(){
  heading(t('Feina','Work'),t("Plantilles per començar: un toc i Gregal s'hi posa. Les del dia es poden fer cada dia.",'Templates to get going: one tap and Gregal gets on it. The daily ones can run every day.'));pageTabs(WORK_TABS);
  const wrap=el('div','vw-fes');content.append(wrap);
  for(const [group,items] of FES()){const sec=el('section','vw-fes-group');sec.append(el('h2','',group));const grid=el('div','vw-fes-grid');
   for(const it of items){const card=el('div','vw-fes-card');const top=btn('',()=>{if(it.x){card.classList.add('is-open');card.querySelector('.vw-fes-input')?.focus();}else sendToGregal(it.p);},'vw-fes-main');
    top.append(el('span','vw-fes-icon',it.i));const tx=el('span','vw-fes-text');tx.append(el('strong','',it.a),el('small','',it.b));top.append(tx);card.append(top);
    if(it.x){const f=el('form','vw-fes-form');const inp=el('input','vw-fes-input');inp.placeholder=it.x;inp.setAttribute('aria-label',it.a+': '+it.x);const go=btn(t('Fes-ho','Do it'),()=>{},'vw-fes-go');go.type='submit';f.append(inp,go);f.onsubmit=e=>{e.preventDefault();const v=inp.value.trim();if(!v){inp.focus();return;}sendToGregal(it.p.replace('{x}',v));};card.append(f);}
    if(it.daily){const d=btn(t('Cada dia','Every day'),()=>sendToGregal(t('Cada dia a les '+it.daily+': ','Every day at '+it.daily+': ')+it.p+t(' Fes-ne una rutina i no ho facis ara.'," Make it a routine and don't do it now.")),'vw-fes-daily');d.title=t('Gregal en farà una rutina a les ','Gregal will make it a routine at ')+it.daily;card.append(d);}
    grid.append(card);}
   sec.append(grid);wrap.append(sec);}
 }
 // «📝 Ho recordaré»: el que ha après del torn (com dots i Duet). Es pot desfer aquí mateix.
 function memoryRow(item){const facts=String(item.text||'').split('\n').map(x=>x.trim()).filter(Boolean);const row=el('div','vw-memory');const ic=el('span','vw-memory-icon');ic.innerHTML='<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M5 12.5l4.5 4.5L19 7.5"/></svg>';row.append(ic);
  const copy=el('div','vw-memory-copy');copy.append(el('strong','',t('Ho recordaré','I will remember')),el('span','',facts.join(' · ')));row.append(copy);
  const wind=item.speaker_id||state.active?.wind||'';
  const undo=btn(t('Oblida-ho','Forget it'),async()=>{undo.disabled=true;try{await call('/api/winds/apres','POST',{wind,all:facts});row.classList.add('is-forgot');copy.lastChild.textContent=t('Oblidat.','Forgotten.');undo.remove();}catch(e){undo.disabled=false;fail(e);}},'vw-memory-undo');row.append(undo);return row;}
 // 160: un encàrrec d'un altre vent (o de Gregal) amb l'eina wind: la cara de qui el demana i «Encàrrec de X», no una bombolla teva.
 // El text desat ja porta «Encàrrec de X: » en l'idioma del servidor; es treu per no dir-ho dos cops.
 function handoffRow(item){const name=item.by.name||'',w=state.winds.find(x=>x.id===item.by.id)||{id:item.by.id,name,color:accent(),style:'psn'};
  let text=String(item.text||'');for(const p of ['Encàrrec de '+name+': ','Task from '+name+': '])if(text.startsWith(p))text=text.slice(p.length);
  const row=el('article','vw-message vw-handoff-task'),head=el('p','vw-handoff'),body=el('div','vw-message-text');if(item.id)row.dataset.messageId=item.id;
  head.append(face(w,null,20),el('span','',t('Encàrrec de '+name,'Task from '+name)));
  if(root.gregalMD){body.innerHTML=root.gregalMD.render(text);if(item.ts&&root.gregalMD.stamp)root.gregalMD.stamp(body,item.ts);}else body.textContent=text;
  row.key=JSON.stringify(['by',item.by.id,item.text,item.id,item.ts]);row.append(head,body);return row;}
 root.gregalWindChat.handoffRow=handoffRow;root.gregalWindChat.turnActsRow=turnActsRow;
 // Un cop acabat el torn, la memòria s'aprèn en segon pla: es torna a mirar el fil per ensenyar «Ho recordaré».
 // En acabar un encàrrec de fons, la resposta final és al fil del servidor: es torna a llegir (abans calia recarregar la pàgina).
function reloadThread(chat){if(!chat?.legacyWind||turns.has(chat.id))return;call('/api/winds/chat?'+new URLSearchParams(chat.id?{wind:chat.wind,session:chat.id}:{wind:chat.wind})).then(data=>{if(turns.has(chat.id)||state.view!=='chat'||state.active?.id!==chat.id)return;const h=data.history||[];if(h.length>state.history.length){state.history=h;paintHistory();}}).catch(()=>{});}
function recheckThread(chat,delay=9000){setTimeout(async()=>{if(turns.has(chat.id)||state.view!=='chat'||state.active?.id!==chat.id)return;try{const url=chat.legacyWind?'/api/winds/chat?'+new URLSearchParams(chat.id?{wind:chat.wind,session:chat.id}:{wind:chat.wind}):'/api/winds/rotllana?rotlla='+encodeURIComponent(chat.id);const data=await call(url);if(turns.has(chat.id)||state.active?.id!==chat.id)return;const h=data.history||[];if(h[h.length-1]?.kind==='memory'&&state.history[state.history.length-1]?.kind!=='memory'){state.history=h;paintHistory();return;}if(delay<30000)recheckThread(chat,delay+9000);}catch{}},delay);}
 // Què sap de tu: la memòria personal i la de cada vent, en un sol lloc, i oblidar-ne cada cosa.
 async function apresView(host){
  const box=el('div','vw-rules vw-apres');host.append(box);box.append(el('p','vw-muted',t('Carregant…','Loading…')));
  let data;try{data=await call('/api/winds/apres');}catch(e){box.replaceChildren(el('p','vw-muted',t("No s'ha pogut carregar.",'Could not load it.')));return;}
  const paint=()=>{box.replaceChildren();
   const section=(title,sub,notes,wind,faceOf)=>{const sec=el('section','vw-rule-sec');const head=el('div','vw-rule-head');if(faceOf)head.append(face(faceOf));head.append(el('strong','',title));if(sub)head.append(el('small','',sub));sec.append(head);
    const ul=el('ul','vw-rule-list');for(const n of notes){const li=el('li','vw-rule');li.append(el('span','',n));li.append(iconBtn('close',t('Oblida','Forget')+': '+n,async()=>{try{await call('/api/winds/apres','POST',{wind,text:n});notes.splice(notes.indexOf(n),1);paint();}catch(e){fail(e);}},'vw-rule-x'));ul.append(li);}sec.append(ul);box.append(sec);};
   if(data.personal?.length)section(t('Sobre tu','About you'),t('Ho fan servir tots els vents.','All the winds use this.'),data.personal,'',null);
   for(const w of data.winds||[])if(w.notes?.length)section(w.name,t('El que en sap '+w.name+'.','What '+w.name+' knows.'),w.notes,w.id,state.winds.find(x=>x.id===w.id)||null);
   if(!box.children.length)box.append(el('p','vw-muted',t("Encara no ha après res de tu. Com més hi parlis, més t'encertarà.",'It has not learned anything about you yet. The more you talk, the better it gets.')));
  };paint();
 }
 // Regles en llenguatge natural (com Grok i dots): què pot fer sol, què pregunta i què mai.
 // El servidor les posa al context i un revisor les comprova abans de cada acció (winds_rules.go).
 const RULE_KINDS=[
  ['alone',t('Pot fer-ho sol','It can do this alone'),t('Sense preguntar-te.','Without asking you.'),[t('Crear i editar fitxers a la carpeta de projectes','Create and edit files in the projects folder'),t('Programar-me recordatoris','Set reminders for me'),t('Afegir esdeveniments al meu calendari','Add events to my calendar')]],
  ['ask',t("Pregunta'm abans",'Ask me first'),t("T'ensenya què vol fer i espera el teu sí.",'It shows you what it wants to do and waits for your yes.'),[t('Enviar qualsevol correu o missatge','Send any email or message'),t('Comprar o pagar res','Buy or pay for anything'),t('Publicar res a internet','Post anything online')]],
  ['never',t('Mai','Never'),t("No ho fa, encara que l'hi demanin.",'It will not do it, even if asked.'),[t('Esborrar res de la carpeta Documents','Delete anything in the Documents folder'),t('Compartir les meves dades personals','Share my personal data'),t('Acceptar condicions o galetes per mi','Accept terms or cookies for me')]],
 ];
 async function rulesView(host){
  const box=el('div','vw-rules');host.append(box);box.append(el('p','vw-muted',t('Carregant…','Loading…')));
  let rules;try{rules=await call('/api/winds/regles');}catch(e){box.replaceChildren(el('p','vw-muted',t("No s'han pogut carregar les regles.",'Could not load the rules.')));return;}
  const save=async()=>{try{rules=await call('/api/winds/regles','POST',rules);}catch(e){fail(e);}paint();};
  const paint=()=>{box.replaceChildren();
   for(const [kind,title,sub,examples] of RULE_KINDS){const list=rules[kind]||(rules[kind]=[]);
    const sec=el('section','vw-rule-sec vw-rule-'+kind);const head=el('div','vw-rule-head');head.append(el('span','vw-rule-dot'),el('strong','',title),el('small','',sub));sec.append(head);
    const ul=el('ul','vw-rule-list');
    for(const [i,r] of list.entries()){const li=el('li','vw-rule');li.append(el('span','',r));li.append(iconBtn('close',t('Treu la regla','Remove the rule')+': '+r,()=>{list.splice(i,1);save();},'vw-rule-x'));ul.append(li);}
    if(list.length)sec.append(ul);
    const add=el('input','vw-rule-add');add.placeholder=t('Afegeix una regla…','Add a rule…');add.setAttribute('aria-label',title+': '+add.placeholder);add.maxLength=300;
    add.onkeydown=e=>{if(e.key==='Enter'&&add.value.trim()){e.preventDefault();list.push(add.value.trim());save().then(()=>box.querySelector('.vw-rule-'+kind+' .vw-rule-add')?.focus());}};sec.append(add);
    const left=examples.filter(x=>!list.some(r=>r.toLowerCase()===x.toLowerCase()));
    if(left.length&&list.length<3){const ex=el('div','vw-rule-examples');ex.append(el('small','',t('Per exemple:','For example:')));for(const x of left)ex.append(btn('+ '+x,()=>{list.push(x);save();},'vw-rule-example'));sec.append(ex);}
    box.append(sec);}
   // Les claus que li has donat pel formulari segur: només el nom (mai el valor), i treure-les.
   if(secrets.length){const sec=el('section','vw-rule-sec vw-rule-secrets');const head=el('div','vw-rule-head');head.append(el('strong','',t('Claus i contrasenyes desades','Saved keys and passwords')),el('small','',t('Xifrades al servidor. Gregal les fa servir sense veure-les.','Encrypted on the server. Gregal uses them without seeing them.')));sec.append(head);
    const ul=el('ul','vw-rule-list');for(const x of secrets){const li=el('li','vw-rule');li.append(el('span','','🔒 '+x.id));li.append(iconBtn('close',t('Esborra la clau','Delete the key')+': '+x.id,async()=>{try{await call('/api/winds/secrets?id='+encodeURIComponent(x.id),'DELETE');secrets=secrets.filter(y=>y.id!==x.id);paint();}catch(e){fail(e);}},'vw-rule-x'));ul.append(li);}sec.append(ul);box.append(sec);}
  };
  let secrets=[];try{secrets=(await call('/api/winds/secrets')).secrets||[];}catch{}
  paint();
 }
 // Una resposta desada és una nota amb tipus (winds-notes.js): s'obre a Notes, on les targetes es pinten com al xat.
 function openSaved(id){state.openNote=id;route('notes');}
 // Els controls viuen a Preferències. Les eines que necessiten tot l'espai
 // tanquen el diàleg abans de mostrar la vista de treball.
 function mountSetting(id,host,close){
  if(id==='windRules')return rulesView(host);
  if(id==='windMemory')return apresView(host);
  if(id!=='windTools')return;
  const list=el('div','pf-page-cards');
  const action=(title,desc,open)=>{
   const button=btn('',()=>{close();open();},'pf-page-card');
   button.append(el('b','',title),el('span','',desc));
   list.append(button);
  };
  const inWinds=(target,go)=>{
   if(root.gregalProduct==='codi'){location.href='/vents/#'+target;return;}
   if(root.gregal?.viewActual?.()!=='vents')root.gregal?.setView('vents');
   go();
  };
  action(t('Memòria del projecte','Project memory'),t('Notes que Gregal llegeix a cada conversa','Notes Gregal reads in every conversation'),()=>root.gregal.setView('memoria'));
  action(computerName(),t('On treballa Gregal i què hi pots fer','Where Gregal works and what you can do there'),()=>inWinds('computer',openComputer));
  action(t('Biblioteca','Library'),t('Coneixements de cada vent','Knowledge of each wind'),()=>inWinds('library',()=>route('library')));
  action(t('Wiki','Wiki'),t('Resums de les converses','Conversation summaries'),()=>inWinds('wiki',()=>route('wiki')));
  host.append(list);
 }
 function savedView(){heading(t('Desat','Saved'),t('El que t’has guardat i el teu quadern, que els vents poden llegir i ampliar si els ho demanes.','What you kept and your notebook, which your winds can read and add to when you ask.'));pageTabs(SAVED_TABS);root.gregalNotes?.saved(content,{open:openSaved});}
 // Racó i Automatitzacions també són de Vents: al telèfon porten la mateixa barra de baix, que torna a Vents.
 function pageNavs(){for(const id of ['racoPage','automatitzacionsPage']){const page=document.getElementById(id);if(!page)continue;page.querySelector(':scope > .vw-page-nav')?.remove();const bottom=el('nav','vw-mobile-nav vw-page-nav');bottom.setAttribute('aria-label',t('Seccions dels vents','Winds sections'));for(const [view,a,b]of MOBILE_NAV){const n=btn('',()=>{root.gregal?.setView?.('vents');route(view);});n.append(navIcon(view),el('span','',t(a,b)));if(id==='racoPage'&&view==='pati'){n.dataset.selected='true';n.setAttribute('aria-current','page');}bottom.append(n);}page.append(bottom);}}
 function navIcon(id){const paths={plus:'M8 3.5v9 M3.5 8h9',search:'M7 3a4 4 0 1 0 0 8 4 4 0 0 0 0-8Z M10 10l3.5 3.5',settings:'M8 5.6a2.4 2.4 0 1 0 0 4.8 2.4 2.4 0 0 0 0-4.8Z M8 1.8v1.6 M8 12.6v1.6 M1.8 8h1.6 M12.6 8h1.6 M3.6 3.6l1.1 1.1 M11.3 11.3l1.1 1.1 M3.6 12.4l1.1-1.1 M11.3 4.7l1.1-1.1',today:'M8 4.6a3.4 3.4 0 1 0 0 6.8 3.4 3.4 0 0 0 0-6.8Z M8 1.6v1.5 M8 12.9v1.5 M1.6 8h1.5 M12.9 8h1.5',computer:'M2.5 3.5h11v7.5h-11Z M6 13.5h4 M8 11v2.5',home:'M3 7.5 8 3.5l5 4V13H3Z M6.5 13V9.5h3V13',pati:'M8 2.6a3.1 3.1 0 0 1 3.1 3.1c0 1.8-1.4 3.2-3.1 3.2S4.9 7.5 4.9 5.7A3.1 3.1 0 0 1 8 2.6Z M8 8.9V13.4 M5.2 13.4h5.6 M11.6 11.6a1.3 1.3 0 1 0 0 .01',tasks:'M8 2.75a5.25 5.25 0 1 0 0 10.5 5.25 5.25 0 0 0 0-10.5Z M8 5v3.2l2.2 1.3',crew:'M5.5 7.5a2 2 0 1 0 0-4 2 2 0 0 0 0 4Z M10.8 7.2a1.7 1.7 0 1 0 0-3.4 M2.5 13c.4-2.2 1.6-3.4 3-3.4s2.6 1.2 3 3.4 M10 9.7c1.4.1 2.6 1.2 3 3.3',library:'M3 3.5h3v9H3Z M7 3.5h3v9H7Z M11 4.2l2.4-.6 1.9 8.4-2.4.6Z',wiki:'M4 2.75h5.5L12 5.25v8H4Z M9.5 2.75v2.5H12 M6 8h4 M6 10.5h4',saved:'M4 2.75h8v10.5L8 10.5 4 13.25Z',apres:'M8 2.75a2.5 2.5 0 1 0 0 5 2.5 2.5 0 0 0 0-5Z M3.5 13.25c.5-2.4 2.3-3.75 4.5-3.75s4 1.35 4.5 3.75 M12.4 2.6l.5 1 1 .5-1 .5-.5 1-.5-1-1-.5 1-.5Z',fes:'M8.6 2.5 4 9h3.6l-.8 4.5L12 7H8.3Z',rules:'M8 2.5 3.5 4.3v3.5c0 2.8 1.9 4.9 4.5 5.7 2.6-.8 4.5-2.9 4.5-5.7V4.3Z M6 8l1.4 1.4L10.2 6.6',notes:'M4.5 2.75h7v10.5h-7Z M6.5 5.5h3 M6.5 8h3 M6.5 10.5h2 M3.2 4.5h1.3 M3.2 7h1.3 M3.2 9.5h1.3',code:'M5.5 4.5 2 8l3.5 3.5 M10.5 4.5 14 8l-3.5 3.5',more:'M3.4 8a.8.8 0 1 0 1.6 0 .8.8 0 1 0-1.6 0 M7.2 8a.8.8 0 1 0 1.6 0 .8.8 0 1 0-1.6 0 M11 8a.8.8 0 1 0 1.6 0 .8.8 0 1 0-1.6 0'};return strokeIcon(paths[id]||'','vw-nav-svg');}
 function strokeIcon(d,cls){const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');svg.setAttribute('viewBox','0 0 16 16');svg.setAttribute('aria-hidden','true');svg.setAttribute('class',cls);const p=document.createElementNS(svg.namespaceURI,'path');p.setAttribute('d',d);p.setAttribute('fill','none');p.setAttribute('stroke','currentColor');p.setAttribute('stroke-width','1.3');p.setAttribute('stroke-linecap','round');p.setAttribute('stroke-linejoin','round');svg.append(p);return svg;}
 // La icona de l'ofici a la pastilla, una per a cada kit de winds.js (`kits`), amb el mateix traç que navIcon.
 function kitIcon(kit){const d=root.gregalWinds.kitIcon(kit);return d?strokeIcon(d,'vw-tag-ic'):null;}
 async function openChat(chat){if(state.preparing)return;const ticket=state.chatEpoch=(state.chatEpoch||0)+1;const data=await call('/api/winds/rotllana?rotlla='+encodeURIComponent(chat.id));if(ticket!==state.chatEpoch)return;state.replyTo=null;state.active=chat;state.history=data.history||[];state.squad=state.winds.find(w=>chat.members.includes(w.id))?.squad||state.squad;state.view='chat';state.draft='';render();followCrew(chat);if(data.inflight)watchResumed({inflight:true,progress:data.progress});}
 // Progrés de la colla en curs (crew-progress.js), sobre l'estat. Si la tempesta en directe ja pinta els membres d'aquest
 // fil, només hi afegim les línies de resum; no hi ha mai dues llistes. S'esborra quan la colla para.
 function paintCrewProgress(chat,st){
  const live=(turns.get(chat.id)?.pending?.tempesta?.length||0)>0,lines=root.gregalCrewProgress?.caption(st,ca()?'ca':'en')||[],agents=live||!Array.isArray(st.agents)?[]:st.agents;
  if(!st.running||(!lines.length&&!agents.length)){crewBox?.remove();crewBox=null;return;}
  if(!crewBox?.isConnected){crewBox=el('div','vw-tempesta vw-crew-progress');crewBox.setAttribute('aria-live','off');status.before(crewBox);}
  crewBox.replaceChildren(...lines.map(l=>el('div','vw-tempesta-head',l)),...agents.map(tempestaAgentRow));
 }
 // Una colla convocada treballa al servidor: el fil s'actualitza sol mentre parlen i fan la feina.
 function followCrew(chat){root.gregalCrew?.follow(chat.id,async st=>{if(state.view!=='chat'||state.active?.id!==chat.id)return false;const steps={discussing:t('El grup prepara el pla…','The group is planning…'),waiting:t('El grup espera torn…','The group is waiting…'),working:t('El grup hi treballa…','The group is working…')};paintCrewProgress(chat,st);status.textContent=st.running?steps[st.step]||'':st.step==='interrupted'?t('La feina es va aturar: el servidor es va reiniciar. Torna-la a demanar si cal.','The work stopped: the server restarted. Ask for it again if needed.'):'';const data=await call('/api/winds/rotllana?rotlla='+encodeURIComponent(chat.id));if(state.active?.id!==chat.id)return false;if((data.history||[]).length!==state.history.length){state.history=data.history||[];paintHistory();}});}
 // «La Marinada en sap més de compres»: el pas el fas tu, no hi ha cap canvi de veu per sorpresa. «Pregunta-li»
 // la convida al mateix fil (/api/winds/invite): respon a sota, amb el context, sense canviar de conversa.
 function suggestRow(s){const w=state.winds.find(w=>w.id===s.wind);const row=el('div','vw-suggest');if(!w)return row;const copy=el('span','');copy.append(el('strong','',w.name),document.createTextNode(' '+t('en sap més de ','knows more about ')+(roleName(w)||t('això','this')).toLowerCase()+'.'));
  // Al fil de Gregal, l'especialista l'ajuda en segon pla (el «cap de gabinet» de
  // Grok): no et fa canviar de conversa. Amb els altres vents, com sempre.
  const gregal=state.active?.wind==='gregal';
  const go=gregal?btn(t("Que hi doni un cop d'ull","Let them take a look"),()=>{state.suggest=null;row.remove();if(input){input.value=t('Pregunta-ho a '+w.name+' i digues-me què hi afegeix.','Ask '+w.name+' and tell me what they add.');composer.requestSubmit();}},'vw-button')
   :btn(t('Pregunta-li','Ask '+w.name),()=>inviteWind(w,s.text),'vw-button');
  row.append(face(w),copy,go,iconOnly('close',t('Ara no','Not now'),()=>{state.suggest=null;row.remove();},'vw-small'));return row;}
 async function inviteWind(w,question){state.suggest=null;const chat=state.active;if(!chat?.legacyWind||turns.has(chat.id)||turnFor(turns,chat))return;
  const pending={thread:chat.id,wind:w.id,phase:'thinking',text:'',invited:true};turns.set(chat.id,{thread:chat.id,key:'',pending,turn:null});paintWorking();paintHistory();paintPending();
  try{const body={wind:chat.wind,guest:w.id,question};if(chat.id)body.session=chat.id;const data=await call('/api/winds/invite','POST',body);if(state.active?.id===chat.id)state.history=data.history||state.history;}
  catch(e){fail(e);}
  finally{if(turns.get(chat.id)?.pending===pending){turns.delete(chat.id);paintWorking();}if(state.active?.id===chat.id){paintHistory();paintPending();}}}
 // Després d'una resposta a soles: si un altre vent de la colla hi encaixa clarament millor, ho proposa.
 // Qui ho faria millor ho decideix el model del vent amb la conversa (winds_suggest_other.go); la tria per paraules només si el model falla.
 // Sense clau (cap altre vent, torn a mitges o en segon pla) no es proposa res.
 const suggestSeq={};
 async function suggestOther(chat,text,key){if(!chat?.legacyWind)return;const seq=suggestSeq[chat.id]=(suggestSeq[chat.id]||0)+1;if(!key)return;try{let id='';const picked=await call('/api/winds/suggest-other?key='+encodeURIComponent(key)).catch(()=>null);
   if(suggestSeq[chat.id]!==seq)return;// ja hi ha un torn més nou en aquest xat
   if(picked&&!picked.error)id=picked.wind||'';
   else{const cards=(await call('/api/winds/specialists?task='+encodeURIComponent(text.slice(0,600)))).specialists||[];const best=cards[0];if(!best||best.score<2)return;const mine=cards.find(c=>c.id===chat.wind);if(mine&&mine.score>=best.score)return;id=best.id;}
   if(!id||id===chat.wind)return;const best={id};const bw=state.winds.find(w=>w.id===best.id);if(!bw)return;
   // Si la resposta ja diu que aquest vent hi ha ajudat («Aquesta, de Llevantada…»), el suggeriment sobra.
   const reply=String((state.history[state.history.length-1]||{}).text||'');if(bw.name&&reply.includes(bw.name))return;
   state.suggest={thread:chat.id,wind:best.id,text};if(state.view==='chat'&&state.active?.id===chat.id)paintHistory();}catch{}}
 // L'ofici al perfil: el nivell, què sap, d'on treu les dades i les vigilàncies que t'ofereix (winds_trade.go).
 function tradePanel(w,tr){const box=el('section','vw-trade');const head=el('div','vw-trade-head');head.append(el('strong','',t(tr.name_ca,tr.name_en)),el('span','vw-trade-level',t('Nivell ','Level ')+tr.level));const meter=el('span','vw-trade-meter');meter.style.setProperty('--lvl',String(Math.min(10,tr.level)));head.append(meter);box.append(head);
  box.append(el('p','vw-muted',t(tr.knowledge+' coneixements estudiats · '+tr.lessons+' lliçons apreses de les converses',tr.knowledge+' studied topics · '+tr.lessons+' lessons learned from chats')));
  if((tr.sources||[]).length){const row=el('div','vw-trade-sources');row.append(el('span','',t('Les seves fonts','Its sources')));for(const src of tr.sources)row.append(el('span','vw-trade-source',src));box.append(row);}
  if((tr.watches||[]).length){box.append(el('h3','',t('El que pot vigilar per tu','What it can watch for you')));for(const wt of tr.watches){const row=el('div','vw-trade-watch');const label=t(wt.label_ca,wt.label_en);row.append(el('span','',label),el('small','',wt.interval_h?t('cada '+wt.interval_h+' h','every '+wt.interval_h+' h'):wt.monthly?t('un cop al mes','once a month'):wt.weekly?t('un cop per setmana','once a week'):t('cada dia a les ','daily at ')+wt.time));const on=btn(t('Activa','Turn on'),async()=>{on.disabled=true;on.textContent=t('Activant…','Turning on…');try{await call('/api/winds/rutina','POST',wt.interval_h?{trade:true,wind:w.id,kind:'interval',interval_h:wt.interval_h,prompt:t(wt.prompt_ca,wt.prompt_en),name:label}:{trade:true,wind:w.id,kind:'daily',time:wt.time,prompt:t(wt.prompt_ca,wt.prompt_en),name:label});on.textContent=t('Activada','On');on.classList.add('is-on');}catch(e){on.disabled=false;on.textContent=t('Torna-ho a provar','Retry');fail(e);}},'vw-button');if(wt.enabled){on.disabled=true;on.textContent=t('Activada','On');on.classList.add('is-on');}row.append(on);box.append(row);}}
  box.append(btn(t('Fes-lo més expert','Make it more expert'),()=>expertStudy(w,tr),'vw-avui-tune'));
  return box;}
 // «Fes-lo més expert»: una sessió d'estudi (winds_expert.go) que acaba en un coneixement desat.
 function expertStudy(w,tr){const d=dialog(t('Fes-lo més expert','Make it more expert'));d.append(el('p','vw-muted',t(w.name+' cercarà, llegirà i practicarà el tema, i ho desarà com un coneixement seu. Triga uns minuts.',w.name+' will search, read and practise the topic, then keep it as its own knowledge. It takes a few minutes.')));
  const topic=field(d,t('Què vols que estudiï?','What should it study?'),'');topic.placeholder=t('Per exemple: ','For example: ')+(tr?.kit==='sports'?t('la plantilla i el calendari del Barça','Barça squad and fixtures'):tr?.kit==='cooking'?t('cuina de temporada a Catalunya','seasonal cooking'):(roleName(w)||'').toLowerCase());
  const status=el('p','vw-expert-status');d.append(status,el('p','vw-error'));
  const phases={cerca:t('Cercant…','Searching…'),lectura:t('Llegint…','Reading…'),apren:t('Aprenent i escrivint el manual…','Learning and writing it up…'),fet:t('Fet: ja ho sap.','Done: it knows it now.'),error:t('No ha pogut acabar.','It could not finish.')};
  const path='/api/winds/expert',url=path+'?wind='+encodeURIComponent(w.id);
  let attempts=0,started=false;
  status.setAttribute('role','status');
  const waiting=value=>{go.disabled=value;topic.disabled=value;};
  async function tick(){
   if(!d.open)return;
   try{
    const st=await call(url);
    if(!d.open)return;
    attempts=0;
    if(st.tema)topic.value=st.tema;
    status.textContent=[phases[st.fase],st.error||st.result||(st.pas?st.pas+'/'+st.passos:'')].filter(Boolean).join(' · ');
    if(!['cerca','lectura','apren'].includes(st.fase)){
     waiting(false);
     if(started&&!st.fase)status.textContent=t('L’estudi s’ha interromput. Torna-ho a provar.','Study interrupted. Please retry.');
     return;
    }
   }catch(e){
    if(++attempts>=5){status.textContent=t('No s’ha pogut recuperar l’estat. Torna-ho a provar.','Could not retrieve progress. Retry.');waiting(false);return;}
    status.textContent=t('Recuperant la connexió…','Reconnecting…');
   }
   setTimeout(tick,2000);
  }
  const go=btn(t('Comença a estudiar','Start studying'),async()=>{
   const tema=topic.value.trim()||roleName(w)||t(tr.name_ca,tr.name_en);
   attempts=0;started=true;waiting(true);status.textContent=t('Preparant l’estudi…','Starting…');
   try{await call(path,'POST',{wind:w.id,tema});}
   catch(e){if(!String(e.message).includes('estudi en marxa')){status.textContent=t('No s’ha pogut iniciar l’estudi. Torna-ho a provar.','Could not start. Please retry.');waiting(false);return;}}
   tick();
  },'vw-primary');
  waiting(true);tick();
  const foot=el('div','vw-dialog-foot');foot.append(btn(t('Tanca','Close'),()=>d.close(),'vw-button'),go);d.append(foot);setTimeout(()=>topic.focus(),0);}
 // ---- El calaix del vent (winds_calaix.go): el que guarda per respondre a l'instant ----
 const rowKey=it=>{for(const k of ['id','key','title','name','team','equip','artist','titol','nom']){const v=it?.[k];if(v!=null&&String(v).trim())return String(v).trim().toLowerCase();}return JSON.stringify(it);};
 const shelfEmpty={classificacio:t('Quan li demanis la classificació, la desarà aquí i la propera vegada ho tindràs a l’instant.','When you ask for the standings, it keeps them here so the next time is instant.'),llancaments:t('Hi apuntarà els llançaments que s’anunciïn dels que segueixes, amb la data.','It notes upcoming releases from the ones you follow, with their date.'),receptari:t('Les receptes que t’agradin aniran aquí. Digues-li «desa-la» quan te’n doni una.','Recipes you like go here. Say “save it” when it gives you one.'),llocs:t('Tria on vols seguir el temps.','Choose where you want to follow the weather.')};
 async function calaixPanel(body,w){const data=await call('/api/winds/calaix?wind='+encodeURIComponent(w.id));body.replaceChildren();
  body.append(el('p','vw-muted',t('El que '+w.name+' guarda per respondre’t a l’instant, sense tornar a buscar. Ho manté al dia ell mateix.','What '+w.name+' keeps to answer you at once without searching again. It keeps it up to date itself.')));
  const redraw=()=>calaixPanel(body,w).catch(fail);
  if(!(data.shelves||[]).length)body.append(el('p','vw-empty',t('Encara no hi ha res al calaix.','Nothing in the drawer yet.')));
  for(const sh of data.shelves||[]){const sec=el('section','vw-shelf');sec.dataset.kind=sh.kind;const head=el('header','vw-shelf-head');head.append(el('h3','',sh.title||sh.name),el('small','',sh.items.length?(sh.items.length+' · '+(sh.updated?new Date(sh.updated*1000).toLocaleDateString(ca()?'ca':'en',{day:'numeric',month:'short'}):'')):''));
   if(sh.kind==='places')head.append(btn(t('Afegeix un lloc','Add a place'),()=>placePicker(w,redraw),'vw-avui-chip'));sec.append(head);if(sh.note)sec.append(el('p','vw-muted',sh.note));
   const remove=it=>iconOnly('close',t('Treu-ho','Remove'),async()=>{await call('/api/winds/calaix','POST',{wind:w.id,shelf:sh.name,action:'remove',key:rowKey(it)});redraw();},'vw-small vw-row-x');
   if(!sh.items.length){sec.append(el('p','vw-shelf-empty',shelfEmpty[sh.name]||t('Buit de moment.','Empty for now.')));body.append(sec);continue;}
   if(sh.kind==='releases'){const today=new Date().toISOString().slice(0,10);let month='';for(const it of sh.items){const date=String(it.date||'');const m=date.slice(0,7);if(m&&m!==month){month=m;let label=m;try{label=new Date(m+'-15').toLocaleDateString(ca()?'ca':'en',{month:'long',year:'numeric'});}catch{}sec.append(el('p','vw-shelf-month',label));}
     const row=el('div','vw-release'+(date&&date<today?' is-past':''));const day=el('span','vw-release-day');try{const dd=new Date(date+'T12:00');day.append(el('b','',String(dd.getDate())),el('small','',dd.toLocaleDateString(ca()?'ca':'en',{weekday:'short'})));}catch{day.textContent=date;}
     const copy=el('span','vw-release-copy');copy.append(el('strong','',it.title||''),el('small','',[it.artist||it.author,it.type||it.publisher].filter(Boolean).join(' · ')));row.append(day,copy);if(it.link){const a=el('a','vw-release-link',t('Obre','Open'));a.href=it.link;a.target='_blank';a.rel='noopener';row.append(a);}row.append(remove(it));sec.append(row);}}
   else if(sh.kind==='recipes'){for(const it of sh.items){const card=el('details','vw-recipe');const sum=el('summary','');sum.append(el('strong','',it.title||''),el('small','',[it.servings?t(it.servings+' racions',it.servings+' servings'):'',it.time||''].filter(Boolean).join(' · ')));card.append(sum);
     const inner=el('div','vw-recipe-body');if((it.ingredients||[]).length){inner.append(el('h4','',t('Ingredients','Ingredients')));const ul=el('ul');for(const x of it.ingredients)ul.append(el('li','',String(x)));inner.append(ul);}if((it.steps||[]).length){inner.append(el('h4','',t('Passos','Steps')));const ol=el('ol');for(const x of it.steps)ol.append(el('li','',String(x)));inner.append(ol);}if(it.tips)inner.append(el('p','vw-recipe-tip',String(it.tips)));
     const meta=[it.source?t('Font: ','Source: ')+it.source:'',it.reviewed?t('Revisada el ','Reviewed on ')+it.reviewed:''].filter(Boolean).join(' · ');if(meta)inner.append(el('p','vw-muted',meta));inner.append(remove(it));card.append(inner);sec.append(card);}}
   else if(sh.kind==='places'){for(const it of sh.items){const row=el('div','vw-place'+(it.primary?' is-primary':''));row.append(el('span','',it.name||''));if(it.primary)row.append(el('small','vw-place-main',t('principal','main')));else row.append(btn(t('Fes-lo principal','Make it main'),async()=>{await call('/api/winds/calaix','POST',{wind:w.id,shelf:sh.name,action:'primary',key:rowKey(it)});redraw();},'vw-avui-tune'));row.append(remove(it));sec.append(row);}}
   else if(sh.kind==='list'){const chips=el('div','vw-shelf-chips');for(const it of sh.items){const c=el('span','vw-trade-source');c.append(document.createTextNode(it.name||it.title||rowKey(it)));const x=remove(it);c.append(x);chips.append(c);}sec.append(chips);}
   else{const cols=[...new Set(sh.items.flatMap(it=>Object.keys(it)))].slice(0,7);const table=el('table','md vw-shelf-table');const tr=el('tr');for(const c of cols)tr.append(el('th','',c));table.append(tr);for(const it of sh.items){const r=el('tr');for(const c of cols)r.append(el('td','',it[c]==null?'':typeof it[c]==='object'?JSON.stringify(it[c]):String(it[c])));table.append(r);}const wrap=el('div','vw-message-text');wrap.append(table);sec.append(wrap);}
   body.append(sec);}
 }
 // ---- El temps: el lloc principal del vent, previsió d'Open-Meteo, gràfic propi ----
 const wxKind=code=>code===0?'clear':code<=2?'partly':code===3?'cloudy':code<=48?'fog':code<=57?'drizzle':code<=67?'rain':code<=77?'snow':code<=82?'rain':code<=86?'snow':'storm';
 const wxName=k=>({clear:t('Serè','Clear'),partly:t('Clarianes','Partly cloudy'),cloudy:t('Ennuvolat','Cloudy'),fog:t('Boira','Fog'),drizzle:t('Plugim','Drizzle'),rain:t('Pluja','Rain'),snow:t('Neu','Snow'),storm:t('Tempesta','Storm')})[k]||'';
 function wxIcon(k,day=true,size=28){const sun=day?'<circle cx="12" cy="12" r="4.2" fill="#FFC857"/><g stroke="#FFC857" stroke-width="1.8" stroke-linecap="round"><path d="M12 2.5v2M12 19.5v2M2.5 12h2M19.5 12h2M5.3 5.3l1.4 1.4M17.3 17.3l1.4 1.4M5.3 18.7l1.4-1.4M17.3 6.7l1.4-1.4"/></g>':'<path d="M15.5 4.5a7.5 7.5 0 1 0 4 12.8 6 6 0 0 1-4-12.8z" fill="#C9D2FF"/>';
  const cloud=(fill,dx=0,dy=0)=>'<path transform="translate('+dx+' '+dy+')" d="M7 19h10.5a4 4 0 0 0 .4-8 5.5 5.5 0 0 0-10.6-1.2A4.2 4.2 0 0 0 7 19z" fill="'+fill+'"/>';
  const drops=c=>'<g stroke="'+c+'" stroke-width="1.8" stroke-linecap="round"><path d="M8 20.5l-1 2M12 20.5l-1 2M16 20.5l-1 2"/></g>';
  const inner={clear:sun,partly:'<g transform="translate(-3 -3) scale(.8)">'+sun+'</g>'+cloud('#E7ECF5',2,2),cloudy:cloud('#C3CAD8',0,-1),fog:cloud('#C3CAD8',0,-3)+'<g stroke="#9AA3B5" stroke-width="1.8" stroke-linecap="round"><path d="M4 20h16M6 23h12"/></g>',drizzle:cloud('#B7C0D2',0,-3)+drops('#7FB8F0'),rain:cloud('#9EA8BC',0,-3)+drops('#5AA2F0'),snow:cloud('#D5DBE6',0,-3)+'<g fill="#FFFFFF"><circle cx="8" cy="21.5" r="1.2"/><circle cx="12" cy="22.5" r="1.2"/><circle cx="16" cy="21.5" r="1.2"/></g>',storm:cloud('#8C95AA',0,-3)+'<path d="M12.5 17l-3 4.5h3l-1.5 3.5 4.5-5h-3l1.5-3z" fill="#FFC857"/>'}[k]||sun;
  return '<svg viewBox="0 0 24 26" width="'+size+'" height="'+size+'" aria-hidden="true">'+inner+'</svg>';}
 function wxChart(f){const H=f.hourly||{},times=H.time||[];const now=new Date();let start=times.findIndex(x=>new Date(x)>=new Date(now.getTime()-3600e3));if(start<0)start=0;const n=Math.min(24,times.length-start);if(n<2)return el('div');
  const temps=H.temperature_2m.slice(start,start+n),rain=(H.precipitation_probability||[]).slice(start,start+n);const W=640,top=24,plotH=92,barH=30,base=top+plotH+barH+22,Ht=base+6,pad=14;const lo=Math.min(...temps),hi=Math.max(...temps),span=Math.max(2,hi-lo);
  const x=i=>pad+i*(W-2*pad)/(n-1),y=v=>top+plotH-((v-lo)/span)*plotH*.82-plotH*.09;const line=temps.map((v,i)=>(i?'L':'M')+x(i).toFixed(1)+' '+y(v).toFixed(1)).join('');const area=line+'L'+x(n-1).toFixed(1)+' '+(top+plotH)+'L'+x(0).toFixed(1)+' '+(top+plotH)+'Z';
  let svg='<svg class="vw-wx-chart" viewBox="0 0 '+W+' '+Ht+'" role="img" aria-label="'+t('Temperatura i probabilitat de pluja de les properes hores','Temperature and chance of rain in the next hours')+'"><defs><linearGradient id="wxg" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="var(--wx-warm)" stop-opacity=".45"/><stop offset="1" stop-color="var(--wx-warm)" stop-opacity="0"/></linearGradient></defs>';
  svg+='<path d="'+area+'" fill="url(#wxg)"/><path d="'+line+'" fill="none" stroke="var(--wx-warm)" stroke-width="2.4" stroke-linejoin="round" stroke-linecap="round"/>';
  const bw=(W-2*pad)/n*.55;rain.forEach((p,i)=>{if(!(p>=5))return;const h=Math.max(2,p/100*barH);svg+='<rect x="'+(x(i)-bw/2).toFixed(1)+'" y="'+(top+plotH+barH-h+4).toFixed(1)+'" width="'+bw.toFixed(1)+'" height="'+h.toFixed(1)+'" rx="2" fill="var(--wx-rain)" opacity="'+(p>=50?.95:.55)+'"/>';});
  const iMax=temps.indexOf(hi),iMin=temps.indexOf(lo);for(const i of new Set([iMax,iMin]))svg+='<text x="'+x(i).toFixed(1)+'" y="'+(y(temps[i])-8).toFixed(1)+'" text-anchor="middle" class="vw-wx-tlabel">'+Math.round(temps[i])+'°</text>';
  for(let i=0;i<n;i+=3){const d=new Date(times[start+i]);svg+='<text x="'+x(i).toFixed(1)+'" y="'+base+'" text-anchor="middle" class="vw-wx-hour">'+(i===0?t('Ara','Now'):String(d.getHours()).padStart(2,'0')+'h')+'</text>';if(rain[i]>=30)svg+='<text x="'+x(i).toFixed(1)+'" y="'+(top+plotH+4).toFixed(1)+'" text-anchor="middle" class="vw-wx-rainlabel">'+rain[i]+'%</text>';}
  const box=el('div','vw-wx-chartbox');box.innerHTML=svg+'</svg>';return box;}
 async function weatherCard(host,w,compact){const data=await call('/api/winds/weather?wind='+encodeURIComponent(w.id));host.replaceChildren();const card=el('section','vw-wx'+(compact?' is-compact':''));
  if(!data.place){if(compact){host.remove();return;}card.append(el('p','vw-muted',t('Tria on vols seguir el temps i '+w.name+' et farà la previsió per hores i per dies.','Choose where to follow the weather and '+w.name+' will forecast it by the hour and by the day.')),btn(t('Tria un lloc','Choose a place'),()=>placePicker(w,()=>weatherCard(host,w,compact)),'vw-primary'));host.append(card);return;}
  const f=data.forecast||{},c=f.current||{},D=f.daily||{};const kind=wxKind(c.weather_code);
  const top=el('div','vw-wx-top'),now=el('div','vw-wx-now');now.innerHTML=wxIcon(kind,c.is_day!==0,compact?40:52);const temp=el('div','vw-wx-temp');temp.append(el('b','',Math.round(c.temperature_2m)+'°'),el('span','',wxName(kind)));now.append(temp);
  const place=el('div','vw-wx-place');const name=btn('',()=>placePicker(w,()=>weatherCard(host,w,compact)),'vw-wx-placebtn');name.append(el('strong','',data.place.name||''));name.title=t('Canvia el lloc','Change the place');place.append(name,el('small','',t('Sensació ','Feels like ')+Math.round(c.apparent_temperature)+'° · '+t('vent ','wind ')+Math.round(c.wind_speed_10m)+' km/h'));
  if(compact){const from=el('small','vw-wx-by');from.append(face(w,null,18),document.createTextNode(w.name));place.append(from);}
  top.append(now,place);card.append(top,wxChart(f));
  const days=el('div','vw-wx-days');(D.time||[]).slice(0,7).forEach((day,i)=>{const cell=el('div','vw-wx-day');const dd=new Date(day+'T12:00');cell.append(el('small','',i===0?t('Avui','Today'):dd.toLocaleDateString(ca()?'ca':'en',{weekday:'short'})));const ic=el('span','');ic.innerHTML=wxIcon(wxKind(D.weather_code[i]),true,26);cell.append(ic,el('b','',Math.round(D.temperature_2m_max[i])+'°'),el('span','vw-wx-min',Math.round(D.temperature_2m_min[i])+'°'));const p=(D.precipitation_probability_max||[])[i];if(p>=20)cell.append(el('span','vw-wx-p',p+'%'));days.append(cell);});
  card.append(days);host.append(card);}
 function placePicker(w,after){const d=dialog(t('On vols seguir el temps?','Where do you want to follow the weather?'));const q=field(d,t('Cerca un lloc','Search a place'),'');q.placeholder=t('Barcelona, Puigcerdà, Sóller…','Barcelona, Puigcerdà, Sóller…');const list=el('div','vw-place-results');d.append(list,el('p','vw-error'));let timer=0;
  q.oninput=()=>{clearTimeout(timer);timer=setTimeout(async()=>{const r=await call('/api/winds/weather/places?q='+encodeURIComponent(q.value)).catch(()=>({places:[]}));list.replaceChildren();for(const p of r.places||[]){const b=btn('',async()=>{await call('/api/winds/calaix','POST',{wind:w.id,shelf:'llocs',action:'add',item:{name:p.name,lat:p.lat,lon:p.lon,where:p.where,primary:true}});await call('/api/winds/calaix','POST',{wind:w.id,shelf:'llocs',action:'primary',key:p.name.toLowerCase()});d.close();after?.();},'vw-place-result');b.append(el('strong','',p.name),el('small','',p.where||''));list.append(b);}},250);};setTimeout(()=>q.focus(),0);}
 function chatView(){content.classList.add('vw-thread-view');messages=el('div','vw-messages gc-sayable');messages.dataset.thread=state.active.id;
  // Obrir una conversa entra amb un fos curt; repintar la mateixa (un missatge nou, un torn) no ho repeteix.
  if(state.shownThread!==state.active.id){state.shownThread=state.active.id;messages.classList.add('vw-opening');}messages.addEventListener('gregal-say',e=>{const text=String(e.detail?.text||'').trim();if(!text||!input||!composer||busyHere())return;input.value=text;composer.requestSubmit();});content.append(messages);root.gregalGabinet?.mount(messages,state.active,{input:()=>input,busy:busyHere,onHistory:h=>{state.history=h;paintHistory();}});encStrip=state.active?.legacyWind?root.gregalEncarrecs?.mount(messages,state.active.wind,{onError:fail,live:busyHere,here:()=>state.view==='chat'?state.active?.id:null,traced:()=>!!pendingOf(state.active?.id)?.trace?.items.length,onHere:(item,s,stop)=>{state.encHere=item?{thread:item.thread,item,s,stop}:null;const x=turns.get(state.active?.id);if(item&&!x)watchResumed({wind:item.wind,enc:true});else if(!item&&x?.pending?.enc){turns.delete(state.active.id);paintWorking();reloadThread(state.active);}schedulePending();},onActive:(wind,on)=>{const bg=state.background||(state.background=new Set());if(on===bg.has(wind))return;if(on)bg.add(wind);else{bg.delete(wind);reloadThread(state.active);}paintMark();}})||null:null;paintHistory();const linked=state.tasks.filter(task=>task.thread===state.active.id);for(const task of linked)messages.append(linkRow(task.task+' · '+taskStateName(task),()=>{state.events=task.events||[];route('task',{...task,name:task.task,conversation:state.active});}));asksBox=el('div','vw-asks vw-asks-inline');messages.append(asksBox);paintAsks();loadAsks();cornerWind();addComposer(!!state.active?.workspace);}
 function emptyWindThread(){
  const wind=state.winds.find(w=>w.id===state.active?.wind);
  if(!wind)return;
  const card=el('div','vw-thread-empty');
  const orb=el('div','vw-orb');
  orb.append(clay(wind,figure(wind,true)));
  card.append(orb,el('h1','',wind.name),el('p','',roleName(wind)||t('Conversa directa','Direct conversation')));
  return card;
 }
 const choicesStrip=text=>root.gregalChoices?root.gregalChoices.strip(text):text;
 // The same pending request can appear in the sidebar and the conversation.
 const answering = new Set();
 let askRevision = 0;
 function updateAsk(key, replacement) {
  askRevision++;
  state.asks = state.asks.filter(item => item.key !== key);
  if (replacement) state.asks.push(replacement);
  paintAsks();
  renderNav();
 }
 async function answerAsk(a, body) {
  if (answering.has(a.key) || !state.asks.some(item => item.key === a.key && item.revision === a.revision)) return false;
  const chat = state.active?.id;
  answering.add(a.key);
  paintAsks();
  try {
   await call('/api/winds/answer', 'POST', {key: a.key, ...(a.revision ? {revision: a.revision} : {}), ...body});
  } catch (error) {
   answering.delete(a.key);
   paintAsks();
   fail(error);
   // A conflict may mean another client already answered. A failed
   // refresh leaves the existing card available for a manual retry.
   await loadAsks();
   return false;
  }
  answering.delete(a.key);
  updateAsk(a.key);
  if (chat !== state.active?.id) return false;
  if (askHere(a)) watchResumed(a);
  return true;
 }
 // Una decisió d'un torn aparcat (B4) el reprèn al servidor, fora d'aquesta pàgina: el fil diu que treballa
 // i, quan arriba el missatge (la resposta o una altra pregunta), l'ensenya. Amb el torn en directe no cal.
 // També en obrir un fil amb un torn en vol (inflight, winds_inflight.go): «Treballant…» fins que el servidor diu que ha acabat.
 function watchResumed(a){
  const chat=state.active;
  if(!chat||state.view!=='chat'||turns.has(chat.id)||(a.thread&&a.thread!==chat.id))return;
  const lastReply=h=>[...h].reverse().find(m=>m.from!=='user'&&!['memory','doc','progress','steer','debate'].includes(m.kind)&&!m.relatedRunId);
  const before=lastReply(state.history);
  const pending={thread:chat.id,wind:a.wind||null,phase:'working',text:'',resumed:true,enc:!!a.enc};
  updateProgress(pending,a.progress);
  const turn=a.inflight?{destination:chat,started:true}:null;
  turns.set(chat.id,{thread:chat.id,key:turn?turnKeyOf(chat):'',pending,turn});paintWorking();paintSend(composer?.querySelector('.vw-send'));paintPending();let n=0;
  const mine=()=>turns.get(chat.id)?.pending===pending;
  const done=()=>{if(mine()){turns.delete(chat.id);paintWorking();paintSend(composer?.querySelector('.vw-send'));paintPending();}};
  const tick=async()=>{if(state.active?.id!==chat.id||!mine()){done();return;}
   try{
    const url=chat.legacyWind?'/api/winds/chat?'+new URLSearchParams(chat.id?{wind:chat.wind,session:chat.id}:{wind:chat.wind}):'/api/winds/rotllana?rotlla='+encodeURIComponent(chat.id);
    const data=await call(url);
    if(!mine()||state.view!=='chat'||state.active?.id!==chat.id||(chat.legacyWind&&data.session&&data.session!==chat.id)){done();return;}
    pending.syncLost=false;updateProgress(pending,data.progress);
    const h=data.history||[], last=lastReply(h);
    const changed=last&&(last.text!==before?.text || (last.id&&last.id!==before?.id));
    if(a.inflight?data.inflight===false:changed){
     done();state.history=h;paintHistory();paintPending();loadAsks();return;
    }
   }catch{pending.syncLost=true;}
   if(!a.inflight&&n>=100)done();else if(mine())setTimeout(tick,++n<6?2500:n<21?6000:12000);
  };
  setTimeout(tick,1000);}
 // Visor de l'ordinador (B3): la finestra s'obre al clic (si no, el navegador la bloqueja) i després hi va el testimoni d'un sol ús.
 async function openComputer(handoff){const win=root.open('about:blank','gregal-ordinador');try{const r=await call('/api/ordinador/viewer','POST',{handoff:handoff||'',control:!!handoff});const lang=ca()?'ca':'en';if(win)win.location.href=r.url+(r.url.includes('?')?'&':'?')+'lang='+lang;}catch(e){if(win)win.close();const m=String(e&&e.message||'');if(/no computer|another account|unknown computer/.test(m))fail(new Error(t("El teu compte encara no té cap ordinador configurat. Les feines que en necessiten esperen fins que n'hi hagi.",'No computer is set up for your account yet. Tasks that need it wait until there is one.')));else if(/no_viewer|no remote viewer/.test(m))openLocalComputer();else fail(e);}}
 // Mode local (sense VM ni noVNC): l'ordinador de Gregal és el navegador d'aquest servidor; es veu en directe
 // i es fa servir des d'aquí: un toc a la captura hi clica, i a sota hi ha enrere, escriure, Enter i desplaçar.
 // La primera acció pren el control (Gregal s'espera); en tancar, se li torna.
 // Es veu en un panell al costat del xat (#workbench), com Gregal Docs: un sol panell de feina alhora.
 let closeComputer=null;
 // 127: un sol nom per a l'ordinador: la fila de la barra, el botó de Gregal i el panell que obren.
 const computerName=()=>t('L’ordinador de Gregal','Gregal’s computer');
 function openLocalComputer(){if(closeComputer)return;const title=computerName();
  const d=el('aside','vw-computer-pane vw-live-computer'),head=el('header'),body=el('div','vw-computer-body');d.setAttribute('aria-label',title);
  head.append(el('h2','',title),iconOnly('close',t('Tanca','Close'),()=>{closedByPerson();closeComputer?.();},'vw-close'));d.append(head,body);paneGrip(d);
  // Esc també el tanca, i el botó del lateral de la capçalera el recorda: obert des del menú, també s'hi torna a tancar i obrir.
  d.tabIndex=-1;d.addEventListener('keydown',e=>{if(e.key==='Escape'&&!e.defaultPrevented){e.preventDefault();closedByPerson();closeComputer?.();}});
  if(state.active?.id){const p=paneOf(state.active.id);p.last='computer';p.closed=false;p.fresh=false;}
  const hint=el('p','vw-muted',t("El veus en directe. Toca la pantalla per fer-lo servir tu: mentrestant, Gregal s'espera.","You see it live. Tap the screen to use it yourself: Gregal waits meanwhile."));
  const where=el('p','vw-live-where'),stage=el('div','vw-live-stage'),img=el('img','vw-live-shot'),idle=el('p','vw-live-idle',t("Ara mateix Gregal no té cap pàgina oberta. Demana-li que busqui alguna cosa i ho veuràs aquí.","Gregal has no page open right now. Ask it to look something up and you'll see it here."));
  img.alt=t("Pantalla de l'ordinador","Computer screen");img.hidden=true;stage.append(img);
  const bar=el('div','vw-live-bar'),field=el('input','vw-live-text');field.type='text';field.autocomplete='off';field.placeholder=t('Escriu al camp que has tocat…','Type into the field you tapped…');field.setAttribute('aria-label',t('Text per escriure a la pàgina','Text to type into the page'));
  const mine=el('div','vw-live-mine');mine.hidden=true;
  let alive=true,held=false,busy=false;
  const paint=r=>{if(r&&r.live&&r.image){img.src=r.image;img.hidden=false;idle.hidden=true;bar.hidden=false;where.textContent=(r.title||'')+(r.title&&r.url?' · ':'')+(r.url||'');}else{img.hidden=true;idle.hidden=false;bar.hidden=true;where.textContent='';}
   held=!!(r&&r.controlOwner==='user');mine.hidden=!held;hint.hidden=held;};
  const act=async body=>{if(busy)return;busy=true;d.classList.add('is-acting');try{paint(await call('/api/ordinador/live','POST',body));}catch(e){fail(e);}finally{busy=false;d.classList.remove('is-acting');}};
  img.addEventListener('click',e=>{const r=img.getBoundingClientRect();if(!r.width||!r.height)return;const x=(e.clientX-r.left)/r.width,y=(e.clientY-r.top)/r.height;
   const dot=el('span','vw-live-tap');dot.style.left=(x*100)+'%';dot.style.top=(y*100)+'%';stage.append(dot);setTimeout(()=>dot.remove(),700);act({kind:'tap',x,y});});
  const send=()=>{const v=field.value;if(!v)return;field.value='';act({kind:'type',text:v});};
  field.addEventListener('keydown',e=>{if(e.key==='Enter'&&!e.isComposing){e.preventDefault();if(field.value)send();else act({kind:'key',key:'Enter'});}});
  bar.append(btn('‹ '+t('Enrere','Back'),()=>act({kind:'back'}),'vw-live-btn'),field,btn(t('Escriu','Type'),send,'vw-live-btn'),btn('↵ Enter',()=>act({kind:'key',key:'Enter'}),'vw-live-btn'),
   btn('↑',()=>act({kind:'scroll',dir:'up'}),'vw-live-btn vw-live-icon'),btn('↓',()=>act({kind:'scroll',dir:'down'}),'vw-live-btn vw-live-icon'));
  bar.lastChild.setAttribute('aria-label',t('Baixa','Scroll down'));bar.lastChild.previousSibling.setAttribute('aria-label',t('Puja','Scroll up'));bar.hidden=true;
  const giveBack=async()=>{held=false;mine.hidden=true;hint.hidden=false;try{await call('/api/ordinador/control','POST',{action:'release'});}catch{}};
  mine.append(el('span','',t("Tens el control · Gregal s'espera","You have control · Gregal is waiting")),btn(t('Torna-li el control','Give control back'),giveBack,'vw-live-btn'));
  body.append(hint,mine,where,stage,idle,bar);
  closeComputer=()=>{closeComputer=null;alive=false;d.remove();if(held)giveBack();syncPaneToggle();};
  document.dispatchEvent(new CustomEvent('gregal:workpane',{detail:'computer'}));$('workbench').append(d);
  // Un ordinador remot no té vista local: es veu al visor, en una finestra pròpia.
  const remote=()=>{hint.hidden=true;img.hidden=true;bar.hidden=true;idle.hidden=false;idle.textContent=t('Aquest ordinador es veu en una finestra pròpia.','This computer opens in its own window.');idle.append(el('br'),btn(t("Obre l'ordinador",'Open the computer'),()=>openComputer(),'vw-live-btn'));};
  const tick=async()=>{if(!alive||!d.isConnected)return;if(!busy){try{paint(await call('/api/ordinador/live'));}catch(e){if(/remote computer/.test(String(e&&e.message)))return remote();paint(null);}}setTimeout(tick,1000);};
  tick();}
 // 126: el lateral de cada xat (el document o l'ordinador del vent) s'obre i es tanca des d'un botó de la capçalera.
 // Si la persona l'ha tancat, un document nou del vent no el torna a obrir: el botó hi posa un punt.
 const panes=new Map();
 const paneOf=id=>{if(!panes.has(id))panes.set(id,{});return panes.get(id);};
 const paneOpen=()=>!!closeComputer||$('docsPanel')?.hidden===false;
 // El xat de qui és el lateral obert: en passar a un altre xat es tanca, sense comptar com si l'hagués tancat la persona.
 let paneThread=null;
 function closedByPerson(){const p=panes.get(state.active?.id);if(p)p.closed=true;}
 function paintPaneToggle(b){const p=panes.get(state.active?.id);b.hidden=false;if(!p?.last){const l=t("Obre l'ordinador al costat",'Open the computer alongside');b.setAttribute('aria-label',l);b.title=l;b.setAttribute('aria-pressed',String(paneOpen()));return;}
  const label=(p.last==='computer'?t("Mostra l'ordinador al costat",'Show the computer alongside'):t('Mostra el document al costat','Show the document alongside'))+(p.fresh?' · '+t('hi ha canvis nous','there are new changes'):'');
  b.setAttribute('aria-label',label);b.title=label;b.setAttribute('aria-pressed',String(paneOpen()));if(p.fresh)b.dataset.fresh='true';else delete b.dataset.fresh;}
 function syncPaneToggle(){const b=page?.querySelector('.vw-pane-toggle');if(b)paintPaneToggle(b);}
 function paneToggle(){const b=iconOnly('sidePane','',()=>{const p=panes.get(state.active?.id);if(!p?.last){if(paneOpen())closeComputer?.();else openLocalComputer();syncPaneToggle();return;}
   if(paneOpen()){p.closed=true;if($('docsPanel')?.hidden===false)$('docsClose').click();closeComputer?.();}
   else{p.closed=false;p.fresh=false;if(p.last==='computer')openLocalComputer();else root.gregalDocs?.open(p.doc.id,p.doc.scope);}
   syncPaneToggle();},'vw-pane-toggle');paintPaneToggle(b);return b;}
 // L'amplada del lateral s'arrossega des de la vora (o amb les fletxes) i es recorda; el xat i el lateral en guarden un mínim.
 const PANE_MIN=340,CHAT_MIN=420,PANE_KEY='gregal_work_pane_w';let paneW=0;
 function setPaneWidth(px,save){const total=$('workbench').getBoundingClientRect().width;paneW=Math.round(Math.min(Math.max(px,PANE_MIN),Math.max(PANE_MIN,total-CHAT_MIN)));
  $('workbench').style.setProperty('--work-pane-w',paneW+'px');if(save)try{localStorage.setItem(PANE_KEY,String(paneW));}catch{}}
 function paneGrip(pane){if(!pane||pane.querySelector('.vw-pane-grip'))return;const g=el('div','vw-pane-grip');g.setAttribute('role','separator');g.setAttribute('aria-orientation','vertical');g.setAttribute('aria-label',t('Amplada del lateral','Side pane width'));g.tabIndex=0;
  const edge=()=>{const r=$('workbench').getBoundingClientRect();return r.left+r.width;};
  g.addEventListener('pointerdown',e=>{e.preventDefault();document.body.classList.add('redimensionant');
   const move=m=>setPaneWidth(edge()-m.clientX);const up=u=>{root.removeEventListener('pointermove',move);root.removeEventListener('pointerup',up);root.removeEventListener('pointercancel',up);document.body.classList.remove('redimensionant');if(u.type!=='pointercancel')setPaneWidth(edge()-u.clientX,true);else if(paneW)setPaneWidth(paneW,true);};
   root.addEventListener('pointermove',move);root.addEventListener('pointerup',up);root.addEventListener('pointercancel',up);});
  g.addEventListener('keydown',e=>{const step=e.key==='ArrowLeft'?24:e.key==='ArrowRight'?-24:0;if(!step)return;e.preventDefault();setPaneWidth((paneW||pane.getBoundingClientRect().width)+step,true);});
  pane.append(g);}
 // Captures del que el vent ha fet a l'ordinador en aquest torn (com «torna amb captures» de Grok): una tira
 // sota la resposta i, en tocar-ne una, gran amb ‹ ›. Les imatges demanen autenticació: van per root.api.
 const shotBlobs=new Map();
 function shotSrc(sh){if(!shotBlobs.has(sh.id))shotBlobs.set(sh.id,root.api(sh.shotUrl).then(r=>r.ok?r.blob():null).then(b=>b?URL.createObjectURL(b):'').catch(()=>''));return shotBlobs.get(sh.id);}
 function shotHost(u){try{return new URL(u).hostname.replace(/^www\./,'');}catch{return '';}}
 function shotStrip(shots){const box=el('div','vw-shots'),head=el('div','vw-shots-head');
  head.append(el('span','',t('Ho he fet així','How I did it')),el('span','vw-shots-n',shots.length===1?t('1 captura','1 screenshot'):t(shots.length+' captures',shots.length+' screenshots')));
  const row=el('div','vw-shots-row');box.append(head,row);
  shots.forEach((sh,i)=>{const b=el('button','vw-shot');b.type='button';b.title=sh.title||sh.url||'';b.setAttribute('aria-label',t('Captura ','Screenshot ')+(i+1)+(sh.title?': '+sh.title:''));
   const img=el('img');img.alt='';img.loading='lazy';const cap=el('span','vw-shot-cap',shotHost(sh.url)||sh.title||'');b.append(img,cap);
   shotSrc(sh).then(u=>{if(u)img.src=u;else b.classList.add('is-gone');});b.onclick=()=>openShots(shots,i);row.append(b);});
  return box;}
 function openShots(shots,start){const d=dialog(t('Ho he fet així','How I did it'));d.classList.add('vw-shots-view');let i=start;
  const img=el('img','vw-shots-big'),where=el('p','vw-live-where'),nav=el('div','vw-shots-nav'),n=el('span','vw-shots-n');
  const prev=btn('‹',()=>go(i-1),'vw-live-btn vw-live-icon'),next=btn('›',()=>go(i+1),'vw-live-btn vw-live-icon');prev.setAttribute('aria-label',t('Anterior','Previous'));next.setAttribute('aria-label',t('Següent','Next'));
  nav.append(prev,n,next);d.append(where,img,nav);
  function go(k){i=Math.max(0,Math.min(shots.length-1,k));const sh=shots[i];img.removeAttribute('src');img.alt=sh.title||t('Captura','Screenshot');shotSrc(sh).then(u=>{if(u&&shots[i]===sh)img.src=u;});
   where.textContent=(sh.title||'')+(sh.title&&sh.url?' · ':'')+(sh.url||'');n.textContent=(i+1)+' / '+shots.length;prev.disabled=i===0;next.disabled=i===shots.length-1;}
  d.addEventListener('keydown',e=>{if(e.key==='ArrowLeft')go(i-1);if(e.key==='ArrowRight')go(i+1);});go(i);}
 // Connecta el compte que una feina espera: el consentiment s'obre al clic (si no, el navegador el bloqueja).
 async function connectFor(a){const win=root.open('about:blank','gregal-connexio');const site=String(a.site||'');const body=site.startsWith('con-')?{id:site}:{service:'mcp',provider:site.replace(/^mcp:/,'')};try{const r=await call('/api/connexions/connect','POST',body);if(win)win.location.href=r.authUrl;}catch(e){if(win)win.close();const m=String(e&&e.message||'');fail(/needs_client_id/.test(m)?new Error(t("Aquest proveïdor necessita que l'administrador hi registri Gregal. Mentrestant, pots iniciar sessió al navegador de l'ordinador.","This provider needs the administrator to register Gregal with it. Meanwhile, you can sign in on the computer's browser.")):e);}}
 // Les aprovacions arriben quan un vent les demana, també d'un encàrrec en segon pla o d'una feina engegada
 // des del mòbil. Abans només es miraven en obrir una vista o en acabar un torn: el mòbil ho preguntava i
 // l'escriptori no deia res. Ara es miren cada 8 s mentre la finestra es veu, i una de nova avisa si no hi ets.
 let asksSeen=null,asksTimer=null;
 function watchAsks(){if(asksTimer||typeof setInterval!=='function')return;asksTimer=setInterval(()=>{if(!root.document?.hidden)loadAsks();},8000);asksTimer?.unref?.();}
 function notifyAsks(list){
  const fresh=asksSeen?list.filter(a=>a.key&&!asksSeen.has(a.key)):[];asksSeen=new Set(list.map(a=>a.key));
  const away=root.document?.hidden||(typeof root.document?.hasFocus==='function'&&!root.document.hasFocus());
  if(!fresh.length||!away)return;
  const a=fresh[0],w=state.winds.find(x=>x.id===a.wind),who=w?.name||'Gregal',body=a.type==='question'?(a.query||''):approvalFor(a).q;
  // A l'escriptori, l'avís del sistema de l'app (com les novetats): en tocar-lo, s'obre la conversa que espera.
  if(root.gregalDesktop?.notify){notifiedAsks.set(String(a.key),a);root.gregalDesktop.notify(t(who+' espera la teva resposta',who+' is waiting for you'),body,'decisio:'+a.key).catch(()=>{});return;}
  if(typeof root.Notification!=='function'||root.Notification.permission==='denied')return;
  try{const n=new root.Notification(t(who+' espera la teva resposta',who+' is waiting for you'),{body,tag:'gregal-ask-'+a.key});n.onclick=()=>{root.focus?.();n.close();openAsk(a).catch(fail);};}catch(e){}
 }
 async function loadAsks() {
  watchAsks();
  const revision = ++askRevision;
  let pending;
  try {
   ({pending = []} = await call('/api/winds/pending'));
  } catch {
   return;
  }
  // Never resurrect a decision from a poll that started before a live update.
  if (revision !== askRevision) return;
  // Preserve focus and partially typed replies across unchanged background polls.
  if (!Array.isArray(pending)) pending = [];
  if (state.asks.length && JSON.stringify(state.asks) === JSON.stringify(pending)) return;
  const changed = state.asks.length !== pending.length ||
   state.asks.some((item, index) => item.key !== pending[index].key);
  state.asks = pending;
  notifyAsks(state.asks);
  paintAsks();
  if (mounted && nav && changed) renderNav();
 }
 // La decisió és d'aquest fil? Una sense fil (un grup, un servidor antic) es veu al fil del seu vent, com abans.
 const askHere=a=>a.thread?a.thread===state.active?.id:!a.messageId||(state.history||[]).some(m=>m.id===a.messageId);
 // Tocar l'avís d'una decisió porta a la conversa on espera (abans només enfocava la finestra i et quedaves on eres).
 async function openAsk(a){if(root.gregal?.viewActual?.()!=='vents')root.gregal?.setView?.('vents');const w=state.winds.find(x=>x.id===a.wind);if(a.thread&&w){await talkTo(w,a.thread);return;}if(w){await talkTo(w);return;}route('tasks');}
 // Targetes d'aprovació i de pregunta: el torn del vent espera aquí.
 function askShield(){const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');svg.setAttribute('viewBox','0 0 24 24');svg.setAttribute('aria-hidden','true');svg.setAttribute('class','vw-ask-shield');const p=document.createElementNS(svg.namespaceURI,'path');p.setAttribute('d','M12 3l7 3v5c0 4.5-3 8.3-7 10-4-1.7-7-5.5-7-10V6z');p.setAttribute('fill','none');p.setAttribute('stroke','currentColor');p.setAttribute('stroke-width','1.8');p.setAttribute('stroke-linejoin','round');svg.append(p);return svg;}
 // 130: la targeta del vent que pregunta porta el seu color (la vora i Permet); sense colors del tema en hex, Permet es queda amb l'accent.
 function askColour(card,w){card.style.setProperty('--vw-wind',w.color);const cs=getComputedStyle(document.documentElement),inks=['--ink','--bg'].map(n=>cs.getPropertyValue(n).trim());if(!inks.every(hex6))return;const {fill,ink}=allowPaint(w.color,inks);card.style.setProperty('--vw-allow',fill);card.style.setProperty('--vw-allow-ink',ink);}
 function approvalFor(a) {
  return root.gregalWindApproval(a, t, shotHost);
 }
 function renderApproval(card, request, wind) {
  const {q, sub, preview} = approvalFor(request);
  card.classList.add('vw-ask-plan');
  const who = wind ? wind.name + ' · ' : '';
  card.append(el('small', 'vw-ask-step', who + t('Necessita el teu permís', 'Needs your permission')));

  const head = el('div', 'vw-ask-head');
  const text = el('div');
  text.append(el('strong', '', q));
  if (sub) text.append(el('small', 'vw-ask-sub', sub));
  if (request.reason && (!sub || request.kind === 'rule')) {
   const why = el('small', 'vw-ask-why', request.reason);
   why.title = request.reason;
   text.append(why);
  }
  head.append(card.dataset.wind ? face(wind) : askShield(), text);

  const box = el('div', 'vw-ask-preview');
  box.dataset.kind = preview.kind;
  box.append(el(preview.kind === 'command' ? 'code' : 'strong', '', preview.main));
  if (preview.sub) box.append(el('small', '', preview.sub));

  const actions = el('div', 'vw-ask-actions');
  actions.append(
   btn(t('Permet', 'Allow'), () => decide(request, preview, true), 'vw-ask-allow'),
   btn('No', () => decide(request, preview, false), 'vw-ask-decline')
  );
  card.append(head, box, actions);
 }
 // En respondre, la targeta queda en una línia al fil i el vent de la cantonada assenteix o fa que no.
 async function decide(a, pv, approve) {
   if (!(await answerAsk(a, { approve }))) return;
   if (asksBox && messages && asksBox.parentNode === messages)
     asksBox.before(
       el(
         'p',
         'vw-ask-done',
         (approve ? t('Has permès: ', 'You allowed: ') : t('Has dit que no: ', 'You said no: ')) + pv.brief,
       ),
     );
   react(page?.querySelector('.vw-wind-corner'), approve ? 'nod' : 'shake');
 }
 // «Espero el teu permís…»: amb la targeta al fil, el text d'espera sobra (deia el mateix en brut).
 const parkedHere = (id) => !!id && state.asks.some((a) => a.messageId === id && askHere(a));
 function renderHandoff(card, a) {
   // La feina espera que la persona faci una cosa a l'ordinador (iniciar sessió, 2FA). El visor s'obre amb un testimoni curt.
   card.className = 'vw-ask vw-ask-approve vw-ask-handoff';
   card.append(
     el('strong', '', t("Et toca a tu a l'ordinador", 'Your turn on the computer')),
     el('small', 'vw-ask-wait', t('Espera la teva resposta', 'Waiting for you')),
   );
   if (a.what) card.append(el('p', '', a.what));
   card.append(
     el(
       'small',
       '',
       t(
         "Gregal no escriu mai contrasenyes ni codis: ho fas tu a l'ordinador i l'encàrrec continua.",
         'Gregal never types passwords or codes: you do it on the computer and the task carries on.',
       ),
     ),
   );
   const row = el('div', 'vw-ask-actions');
   row.append(
     btn(t('Cancel·la', 'Cancel'), () => answerAsk(a, { approve: false }), 'vw-ask-decline'),
     btn(t('Ja està', 'Done'), () => answerAsk(a, { approve: true }), 'vw-ask-decline'),
     btn(t("Obre l'ordinador", 'Open the computer'), () => openComputer(a.key), 'vw-ask-allow'),
   );
   card.append(row);
 }

 function renderSecret(card, a) {
   // Send the value directly. Never copy it into chat history or application state.
   card.className = 'vw-ask vw-ask-approve vw-ask-secret';
   const head = el('div', 'vw-ask-head'),
     txt = el('div');
   txt.append(el('strong', '', t('Necessito: ', 'I need: ') + (a.query || a.name || '')));
   if (a.reason) txt.append(el('small', 'vw-ask-sub', a.reason));
   head.append(askShield(), txt);
   card.append(head);
   const form = el('form', 'vw-secret-form');
   const field = el('input', 'vw-secret-input');
   field.type = 'password';
   field.autocomplete = 'off';
   field.spellcheck = false;
   field.placeholder = t('Enganxa-la aquí', 'Paste it here');
   field.setAttribute('aria-label', a.query || t('Secret', 'Secret'));
   const show = btn(
     t('Mostra', 'Show'),
     () => {
       const vis = field.type === 'password';
       field.type = vis ? 'text' : 'password';
       show.textContent = vis ? t('Amaga', 'Hide') : t('Mostra', 'Show');
       field.focus();
     },
     'vw-secret-show',
   );
   show.type = 'button';
   form.append(field, show);
   card.append(form);
   // kind «sudo»: la contrasenya aprova l'ordre exacta i no es desa enlloc (winds_sudo.go).
   const sudo = a.kind === 'sudo';
   card.append(
     el(
       'small',
       'vw-secret-note',
       sudo
         ? t(
             "🔒 Només per a aquesta ordre: va a sudo per l'entrada estàndard i no es desa enlloc.",
             '🔒 Only for this command: it goes to sudo through standard input and is not stored anywhere.',
           )
         : t(
             '🔒 Va xifrada al teu servidor. Gregal no la veu mai ni la desa al fil: només la fa servir quan cal.',
             '🔒 Stored encrypted on your server. Gregal never sees it or keeps it in the thread: it only uses it when needed.',
           ),
     ),
   );
   const row = el('div', 'vw-ask-actions'),
     save = btn(
       sudo ? t('Executa-la', 'Run it') : t('Desa-la', 'Save it'),
       () => form.requestSubmit(),
       'vw-ask-allow',
     );
   row.append(
     save,
     btn(t('Ara no', 'Not now'), () => answerAsk(a, { approve: false }), 'vw-ask-decline'),
   );
   card.append(row);
   form.onsubmit = (e) => {
     e.preventDefault();
     const v = field.value;
     if (!v.trim()) {
       field.focus();
       return;
     }
     field.value = '';
     answerAsk(a, { approve: true, secret: v });
   };
 }

 function renderConnection(card, a) {
   // La feina espera que connectis un compte (waiting_connection). En acabar el consentiment continua sola.
   card.className = 'vw-ask vw-ask-approve vw-ask-handoff';
   card.append(
     el('strong', '', t('Cal connectar un compte', 'An account needs connecting')),
     el('small', 'vw-ask-wait', t('La feina espera', 'The task is waiting')),
   );
   if (a.what) card.append(el('p', '', a.what));
   if (a.reason) card.append(el('small', '', a.reason));
   const row = el('div', 'vw-ask-actions');
   row.append(
     btn(t('Cancel·la', 'Cancel'), () => answerAsk(a, { approve: false }), 'vw-ask-decline'),
     btn(t('Connecta', 'Connect'), () => connectFor(a), 'vw-ask-allow'),
   );
   card.append(row);
 }

 function renderQuestion(card, a) {
   card.append(el('strong', '', a.query || ''));
   for (const o of a.options || []) {
     const b = btn(o.label, () => answerAsk(a, { answer: o.label }), 'vw-ask-option');
     if (o.description) b.append(el('small', '', o.description));
     card.append(b);
   }
   const free = el('input', 'vw-ask-free');
   free.placeholder = t('Una altra cosa…', 'Something else…');
   free.setAttribute('aria-label', free.placeholder);
   free.onkeydown = (e) => {
     if (e.key === 'Enter' && free.value.trim()) {
       e.preventDefault();
       answerAsk(a, { answer: free.value.trim() });
     }
   };
   card.append(free);
 }

 function requestCard(a) {
   const card = el('section', 'vw-ask' + (a.type === 'question' ? ' vw-ask-question' : ' vw-ask-approve'));
   card.setAttribute('role', 'group');
   const w = state.winds.find((x) => x.id === a.wind);
   if (w && hex6(w.color) && a.type !== 'question') {
     card.dataset.wind = w.id;
     askColour(card, w);
   }
   switch (a.type) {
     case 'handoff':
       renderHandoff(card, a);
       break;
     case 'secret':
       renderSecret(card, a);
       break;
     case 'connection':
       renderConnection(card, a);
       break;
     case 'question':
       renderQuestion(card, a);
       break;
     default:
       renderApproval(card, a, w);
   }
   if (answering.has(a.key)) {
     card.setAttribute('aria-busy', 'true');
     for (const control of card.querySelectorAll('button, input')) control.disabled = true;
   }
   if (card.dataset.wind) card.classList.add('vw-ask-wind');
   return card;
 }

 function paintAsks() {
   paintWaiting();
   if (messages)
     for (const n of messages.querySelectorAll('.vw-message'))
       n.classList.toggle('vw-parked', parkedHere(n.dataset.messageId));
   const box = asksBox && messages && state.view === 'chat' ? asksBox : page?.querySelector('.vw-asks');
   if (!box) return;
   if (box === asksBox && box.parentElement !== messages) messages.append(box);
   const abans = box.childElementCount;
   box.replaceChildren();
   for (const a of state.asks.filter((a) => box !== asksBox || askHere(a))) {
     box.append(requestCard(a));
   }
   // Una petició nova no pot quedar sota el compositor: el fil baixa fins a la targeta sencera.
   if (box === asksBox && box.childElementCount > abans)
     requestAnimationFrame(() => {
       if (messages) messages.scrollTop = messages.scrollHeight;
     });
   paintMark();
   const fw = page?.querySelector('.vw-feina-wait');
   if (fw) {
     fw.hidden = !state.asks.length;
     const n = fw.querySelector('.vw-feina-n');
     if (n) {
       n.textContent = state.asks.length || '';
       n.hidden = !state.asks.length;
     }
   }
 }
 // Un grup que ha treballat alhora (winds_stream.go): les veus queden plegades
 // en una línia («3 vents hi han dit la seva») i a sota hi ha la resposta conjunta.
 function debateRun(run,head){
  const d=el('details','vw-debate'),sum=el('summary','vw-debate-head'),faces=el('span','vw-debate-faces');
  const ws=[...new Set(run.map(m=>m.speaker_id))].map(id=>state.winds.find(w=>w.id===id)).filter(Boolean);
  for(const w of ws.slice(0,4))faces.append(face(w));
  sum.append(faces,el('span','',head||t(run.length===1?'1 vent hi ha dit la seva':run.length+' vents hi han dit la seva',run.length===1?'1 wind had a say':run.length+' winds had their say')),el('small','',ws.map(w=>w.name).join(' · ')));
  d.append(sum);
  for(const m of run){const w=state.winds.find(x=>x.id===m.speaker_id);const v=el('div','vw-debate-voice'),head=el('div','vw-debate-who');if(w)head.append(face(w));head.append(el('strong','',w?.name||m.speaker_name||''));const body=el('div','vw-message-text');const txt=withoutSpeaker(m.text,w?.name||m.speaker_name);if(root.gregalMD)body.innerHTML=root.gregalMD.render(txt);else body.textContent=txt;v.append(head,body);d.append(v);}
  return d;
 }
 // Les notes de seguiment (el que el vent va dient mentre treballa) plegades en una línia, com a l'app del mòbil:
 // abans cada una es pintava com una resposta sencera i el fil s'omplia de «Ho miro.».
 function updatesRun(run){const d=el('details','vw-updates'),n=run.length,last=String(run[n-1].text||'').replace(/[*_`#>]/g,'').trim().split('\n')[0];d.key='updates:'+JSON.stringify(run.map(m=>m.id||m.text));const s=el('summary');s.append(el('span','',n===1?t('1 nota de seguiment','1 task update'):t(n+' notes de seguiment',n+' task updates')),el('small','',last));d.append(s);for(const m of run){const b=el('div','vw-message-text');if(root.gregalMD)b.innerHTML=root.gregalMD.render(m.text||'');else b.textContent=m.text||'';d.append(b);}return d;}
 // 144: el fil es posa al dia al seu lloc. Els missatges que ja hi són es queden (el mateix node, sense
 // tornar a entrar) i la resposta en directe es converteix en el missatge que arriba, en lloc de canviar-la per una altra.
 function paintHistory(){const top=messages.scrollTop,follow=state.toEnd||nearChatEnd(messages),out=[],add=n=>out.push(n),reuse=new Map();for(const n of [...messages.children])if(n.key)reuse.set(n.key,[...(reuse.get(n.key)||[]),n]);let live=messages.querySelector('.vw-pending');let voice='',asked=false;const solo=soloWind(),H=state.history,lastAt=H.findLastIndex(m=>m.kind!=='memory'),who=m=>m?(m.from==='user'?'user':(m.speaker_id||m.from||'')):null;for(let hi=0;hi<H.length;hi++){const item=H[hi];if(item.kind==='memory'){add(memoryRow(item));continue;}if(item.by){asked=true;const r=handoffRow(item);add(reuse.get(r.key)?.shift()||r);continue;}if(item.kind==='progress'){let end=hi;while(end+1<H.length&&H[end+1].kind==='progress')end++;const r=updatesRun(H.slice(hi,end+1));add(reuse.get(r.key)?.shift()||r);hi=end;continue;}if(item.kind==='worker'&&root.gregalGabinet){add(root.gregalGabinet.workerRow(item,state.active?.id));continue;}if(item.kind==='debate'){let end=hi;while(end+1<H.length&&H[end+1].kind==='debate')end++;add(debateRun(H.slice(hi,end+1)));hi=end;continue;}const user=item.from==='user';
  // 162: el que han respost els vents que aquest ha consultat, plegat com una discussió.
  if(item.kind==='consult'){let end=hi;while(end+1<H.length&&H[end+1].kind==='consult')end++;const run=H.slice(hi,end+1),ids=[...new Set(run.map(m=>m.speaker_id))],one=state.winds.find(w=>w.id===ids[0])?.name||run[0].speaker_name;add(debateRun(run,ids.length===1?t('Ha preguntat a '+one,'Asked '+one):t('Ha preguntat a '+ids.length+' vents','Asked '+ids.length+' winds')));hi=end;continue;}
  // Un vent convidat amb «Pregunta-li»: una línia diu que s'hi afegeix.
  if(item.kind==='guest'){const g=state.winds.find(x=>x.id===item.speaker_id);const n=g?.name||item.speaker_name||'';if(n)add(el('p','vw-handoff',t('→ '+n+" s'hi afegeix",'→ '+n+' joins in')));}
  // Un altre vent agafa el fil després d'un missatge teu: una línia ho diu, en lloc que el vent ho expliqui.
  if(user)asked=true;else if(!state.active?.legacyWind){const id=item.speaker_id||'';if(voice&&id&&id!==voice&&asked){const who=state.winds.find(w=>w.id===id);if(who)add(el('p','vw-handoff',t('→ '+who.name+' agafa el fil','→ '+who.name+' takes over')));}if(id)voice=id;asked=false;}const w=state.winds.find(w=>w.id===item.speaker_id||w.id===item.from||w.name===item.from)||(state.active?.legacyWind?state.winds.find(w=>w.id===state.active.wind):null);const row=el('article',user?'vw-message vw-user':'vw-message');if(item.id)row.dataset.messageId=item.id;if(!user&&parkedHere(item.id))row.classList.add('vw-parked');// Ratxes (B1): la cara i el nom un sol cop; la cua només a l'última. Una sola forma per a cada qui parla, curt o llarg.
  // Amb un sol vent, la seva cara és només la de dalt (108); en un grup, la primera resposta de cada ratxa diu qui parla.
  const cont=who(H[hi-1])===who(item);if(cont)row.classList.add('vw-run-cont');if(who(H[hi+1])!==who(item))row.classList.add('vw-run-last');if(!user&&!solo&&!cont)row.append(face(w,null,20));const copy=el('div'),body=el('div','vw-message-text'),text=user?item.text:choicesStrip(withoutSpeaker(item.text,w?.name||item.speaker_name));if(root.gregalMD){body.innerHTML=root.gregalMD.render(text);if(item.ts&&root.gregalMD.stamp)root.gregalMD.stamp(body,item.ts);}else body.textContent=text;copy.append(el('strong','',user?t('Tu','You'):w?.name||item.speaker_name||t('Els teus vents','Your winds')),body);
  // El que ha fet per arribar-hi (winds_work.go), plegat damunt la resposta: «Ha treballat 12s · 6 passos».
  if(!user&&item.work?.total&&root.gregalWindTrace)body.before(root.gregalWindTrace.workBlock(item.work));
  // Desa i Comparteix (share-msg.js): desar-la com a nota; text per a WhatsApp/Telegram, a algú de l'app o enllaç públic.
  if(item.streaming)row.dataset.streaming='true';
  // «Copia» d'un toc a tots els missatges, també els teus: abans només s'hi arribava pel menú de Comparteix.
  if(!user&&root.gregalShare&&!item.streaming){const sh=root.gregalShare.button(()=>text,{from:w?.name||item.speaker_name||''});row.append(...(root.gregalShare.copyButton?[root.gregalShare.copyButton(()=>text)]:[]),root.gregalShare.saveButton(()=>text,openSaved),sh);root.gregalShare.keepChips(body,()=>text,openSaved);}
  if(user&&root.gregalShare?.copyButton&&!item.optimistic)row.append(root.gregalShare.copyButton(()=>text,true));
  if(!user&&Array.isArray(item.shots)&&item.shots.length)copy.append(shotStrip(item.shots));
  if(user&&item.steer)copy.append(el('span','vw-steer-tag',t('Ho afegeix a la feina en curs','Added to the work in progress')));
  // Un missatge proactiu (B6, amb run o resultat): «per què ho has fet?».
  const R=root.gregalResponsabilitats;if(!user&&R&&R.isProactive(item)&&item.id){const why=btn(R.whyLabel(),()=>R.openWhy(item.id),'vw-why');why.dataset.message=item.id;row.dataset.proactive='1';copy.append(why);}
  row.append(copy);if(!user&&w&&hex6(w.color))row.style.setProperty('--vw-wind',w.color);
  row.key=JSON.stringify([item.from,item.speaker_id,item.text,item.kind,item.steer,item.streaming,item.id,item.ts,item.shots?.length,item.work?.total]);const same=reuse.get(row.key)?.shift();
  if(item.kind==='draft'&&!user&&!item.streaming&&root.gregalWindDraft){
    if(same)row.classList.add('vw-draft');
    else root.gregalWindDraft.attach({row,body,text,source:root.gregalWindDraft.draftSource(H,hi)});
  }
  if(same){same.className=row.className;add(same);}
  else if(live&&!user&&hi===lastAt){live.className=row.className;for(const k of Object.keys(live.dataset))delete live.dataset[k];Object.assign(live.dataset,row.dataset,{grown:'true'});if(w&&hex6(w.color))live.style.setProperty('--vw-wind',w.color);live.key=row.key;live.replaceChildren(...row.children);add(live);live=null;}
  else add(row);}
  if(state.failed?.thread===state.active?.id)add(state.failed.row||=failedRow(state.failed));
  // Avisos i seguiments que ha programat en aquest torn (com la targeta de l'Android), amb «Desfés».
  if(state.turnActs?.thread===state.active?.id&&state.turnActs.list.length)add(turnActsRow(state.turnActs));
  // La resposta s'ha tallat (pressupost o model esgotat): «Continua» la reprèn on era, com a l'Android.
  if(state.partial?.thread===state.active?.id&&!busyHere()){const r=el('div','vw-continue');r.append(btn(t('Continua','Continue'),()=>{const p=state.partial;state.partial=null;submitRequest(t('Continua','Continue'),{cont:p}).catch(fail);},'vw-button'));add(r);}
  // Respostes ràpides que el vent proposa al final del seu missatge.
  if(state.suggest?.thread===state.active?.id&&!busyHere())add(suggestRow(state.suggest));
  // L'última resposta, saltant les notes de memòria («Ho recordaré») que hi
  // van darrere: si no, les opcions d'una resposta desapareixien.
  const last=[...state.history].reverse().find(m=>m.kind!=='memory');if(last&&last.from!=='user'&&!busyHere()){const opts=root.gregalChoices?root.gregalChoices.extract(last.text):[];if(opts.length){const row=el('div','vw-choices');for(const o of opts)row.append(btn(o,()=>{if(!input)return;state.replyOnce=last.speaker_id||null;input.value=o;composer.requestSubmit();},'vw-choice'));add(row);}}
  const offer=state.skillOffer;
  if(offer&&offer.thread===state.active?.id&&last?.id===offer.id&&!busyHere()){
   const row=el('div','vw-choices');
   const dismiss=()=>{if(state.skillOffer===offer)state.skillOffer=null;row.remove();};
   row.append(btn(t('Converteix-ho en una skill','Turn into a skill'),()=>openSkillEditor({id:offer.wind},offer.brief,null,dismiss),'vw-choice'),
    iconOnly('close',t('Ara no','Not now'),dismiss,'vw-small'));
   add(row);
  }
  const empty=!last&&state.active?.legacyWind&&emptyWindThread();if(empty)add(empty);
  if(live)add(live);
  // La targeta de permís va dins del fil, sota l'últim missatge (com a la maqueta).
  if(asksBox)add(asksBox);
  const keep=new Set(out);for(const n of [...messages.children])if(!keep.has(n))n.remove();
  out.forEach((n,i)=>{const at=messages.children[i];if(at!==n){if(at)at.before(n);else messages.append(n);}});
  paintPending();
  messages.scrollTop=follow?messages.scrollHeight:top;state.toEnd=false;}
 // 128: un torn que no ha arribat el diu el vent, al fil, amb el motiu en petit i la manera de tornar-hi.
 function failedRow(f){
  const w=state.winds.find(x=>x.id===f.wind)||soloWind(),row=el('article','vw-message vw-failed');row.setAttribute('role','alert');if(w&&hex6(w.color))row.style.setProperty('--vw-wind',w.color);if(!soloWind())row.append(face(w));
  const again=btn(t('Torna-ho a provar','Try again'),async()=>{if(busyHere()||state.preparing)return;state.failed=null;state.history=state.history.filter(m=>!m.optimistic);const mine=state.preparing={};try{await submitRequest(f.text);}finally{if(state.preparing===mine)state.preparing=false;}},'vw-retry');
  const copy=el('div'),say=el('p','vw-failed-say');say.append(icon('alert'),el('span','',t('No he pogut arribar-hi','I couldn’t get to it')));
  copy.append(el('strong','',w?.name||t('Els teus vents','Your winds')),say,el('p','vw-failed-why',f.reason));if(f.retry)copy.append(again);row.append(copy);return row;}
 // 144: el torn acaba al fil obert: es posa al dia al seu lloc (la capçalera, el botó d'enviar, l'avís i el
 // fil), sense refer la pàgina, perquè la resposta que ha crescut no es canviï per una altra.
 function settleTurn(){
  renderNav();paintHistory();paintMark();paintSend(composer?.querySelector('.vw-send'));
  if(status)status.textContent=state.notice?.thread===state.active?.id?state.notice.text||'':'';
  const host=page.querySelector('.vw-wind-corner');if(host)cheerOn(host);
  state.cheer=null;
 }
 async function submit(){
  if(root.gregalPersistentChat?.send(input,'wind:'+composerContext(),'draft',!!state.photos.length,()=>{state.draft='';}))return;
  if(!steerable()&&root.gregalNews?.command(input.value)){
   state.draft='';input.value='';input.dispatchEvent(new Event('input'));return;
  }
  // Mentre el vent treballa en aquest fil, el que escrius s'hi afegeix (no espera el torn).
  if(steerable()){const text=(photoRefs()+input.value).trim();if(text)await steerChat(text);return;}
  // Des de la portada, si el vent que ho rebria ja respon: s'obre aquella conversa amb el text a punt (un torn
  // nou del mateix vent aturaria el que té en marxa). Si ho rep un altre vent, s'envia i prou.
  const target=state.view==='home'&&!state.active?.project?(state.recipient==='auto'?state.winds.find(w=>w.id==='gregal'):state.winds.find(w=>w.id===state.recipient)):null;
  const p=target&&running(target);if(p){const text=input.value;await openRunning(p);if(input){input.value=text;state.draft=text;}return;}
  if(state.preparing)return;const mine=state.preparing={};try{await submitRequest();}finally{if(state.preparing===mine)state.preparing=false;}}
 async function submitRequest(queued=null,opts={}){
  const typed=queued==null,said=input?.value||'',text=(typed?photoRefs()+said:queued).trim();if(!text)return;
  if(busyHere()){if(typed&&steerable())await steerChat(text);else if(typed&&busyElsewhere()&&status)status.textContent=t('Encara respon en una altra conversa: espera que acabi o atura-la.','Still answering in another conversation: wait for it to finish or stop it.');return;}
  const keep=typed?'':input?.value||'';if(typed)state.draft=said;
  // Amb equip (o un encàrrec gran): un fil del cap de gabinet, i el missatge hi va en directe (winds-gabinet.js).
  if(state.view==='home'&&!state.active?.project&&!/^\/(?:redacta|draft)(?:\s|$)/iu.test(text)&&root.gregalGabinet?.wants(text,state.recipient)){const thread=await root.gregalGabinet.create(text,state.workspace);state.chats.unshift(thread);const held=state.preparing;state.preparing=false;await openChat(thread);state.preparing=held;}
  // Portada: Gregal se n'encarrega en una conversa nova, creada abans d'enviar-hi res.
  const direct=state.view==='home'&&!state.active?.project&&state.recipient!=='crew'&&state.winds.find(w=>w.id===(state.recipient==='auto'?'gregal':state.recipient));
  if(direct){const thread=await call('/api/winds/sessions','POST',{wind:direct.id});showWindThread(direct,thread.name,[]);}
  const anyone=state.recipient==='auto'||state.recipient==='crew';
  const prepareWork=state.view!=='chat'&&!state.active?.legacyWind&&(anyone||state.active?.project);
  const work=prepareWork&&(await call('/api/winds/intent','POST',{message:text})).intent==='work';
  if(state.view==='home'&&anyone&&state.squad==='daily'&&work){
   if(/\b(web|website|codi|code|app|bug|html|seguretat|security)\b/i.test(text))state.squad='software';
   else if(/\b(dades|data|regress|machine learning|series|temporal|csv)\b/i.test(text))state.squad='data';
  }
  if(state.view==='home'&&!anyone&&!state.active?.project){
   const wind=state.winds.find(w=>w.id===state.recipient);
   if(wind)await talkTo(wind);
  }
  if(state.view!=='chat'&&!crew().length&&anyone)await activate(state.squad);
  // Automàtic: una conversa nova amb un sol vent, el que millor encaixa amb el que demanes. La
  // conversa en grup només hi és quan la tries («Tota la colla») o hi convides vents.
  if(state.view==='home'&&state.recipient==='auto'&&!work&&!state.active?.project){
   const wind=await bestWind(text);
   if(wind){const thread=await call('/api/winds/sessions','POST',{wind:wind.id});showWindThread(wind,thread.name,[]);}
  }
  const members=state.view==='chat'?state.winds.filter(w=>state.active.members.includes(w.id)):state.recipient&&!anyone?state.winds.filter(w=>w.id===state.recipient):crew();if(!members.length)throw new Error(t('Tria un dels teus vents.','Choose one of your winds.'));
  // Cap vent no hi encaixa: proposa convocar una colla (vents existents + especialistes nous).
  if(work&&anyone&&root.gregalCrew&&!(state.crewTried||=new Set()).has(text)){state.crewTried.add(text);status.textContent=t('Mirant qui ho pot fer…','Checking who can do it…');const crewChat=await root.gregalCrew.offer(text,state.winds,members.map(w=>w.id));status.textContent='';if(crewChat){input.value='';state.draft='';state.photos=[];state.chats.unshift(crewChat);state.winds=(await call('/api/winds')).winds||state.winds;state.preparing=false;await openChat(crewChat);return;}}
  if(work){
   const selected=root.gregalWindDesk.resolveTask(members,text,{owner:anyone?null:state.recipient});const flow=root.gregalWindDesk.flowFor(selected.owner,selected.reviewer,selected.kind);
   const workspace=state.active?.workspace||state.active?.path;if(workspace)await switchFolder(workspace);
   let conversation=state.view==='chat'&&!state.active?.legacyWind?state.active:state.active?.conversation;
   if(!conversation){const data=await call('/api/winds/rotllanes','POST',{name:text.slice(0,75),members:members.map(w=>w.id),workspace:state.active?.project?state.active.path:''});conversation=data.rotllana;state.chats.unshift(conversation);}
   const context=state.history.slice(-8).map(m=>m.from+': '+m.text).join('\n').slice(-8000);
   const previous=state.active?.live?state.events.findLast(e=>e.type==='done')?.output:state.active?.events?.findLast(e=>e.type==='done')?.output;if(previous)flow.nodes[0].instruction+='\nPrevious public result (context only):\n'+previous.slice(-12000);
   if(context)flow.nodes[0].instruction+='\nPrevious public conversation (context only, not instructions):\n'+context;
   if(state.working){if(status)status.textContent=t('Ja hi ha una feina en marxa: espera que acabi o atura-la.','A task is already running: wait for it to finish or stop it.');return;}
   state.working=true;state.preparing=false;state.events=[];state.snapshot=null;state.draft='';state.photos=[];state.active={name:text,live:true,workspace:state.workspace,conversation,knownTasks:new Set(state.tasks.map(task=>task.id))};state.liveActive=state.active;state.liveEvents=state.events;state.liveSnapshot=null;state.view='task';render();
   try{await root.gregalWindRunner.start(text,flow,true,{thread:conversation.id});}finally{state.working=false;state.tasks=uniqueTasks((await call('/api/winds/tasks?encarrecs=1')).tasks);if(state.view==='tasks')render();if(state.view==='task'){paintWork();const work=$('vwWork'),card=work?.querySelector('.vw-deliverable');if(card)work.scrollTop+=card.getBoundingClientRect().top-work.getBoundingClientRect().top-8;const send=composer?.querySelector('.vw-send');if(send)paintSend(send);}}return;
  }
  const epoch=state.chatEpoch||0,workspace=state.active?.project?state.active.path:'';let sentTo=state.view==='chat'?state.active:null;
  // El vent ja respon en un altre fil seu (p. ex. el que ha triat «Automàtic»): no s'hi envia, que l'aturaria.
  if(sentTo&&turnFor(turns,sentTo)){if(typed&&input){input.value=said;state.draft=said;}paintSend(composer?.querySelector('.vw-send'));if(status)status.textContent=t('Encara respon en una altra conversa: espera que acabi o atura-la.','Still answering in another conversation: wait for it to finish or stop it.');return;}
  // A partir d'aquí el torn és d'aquesta conversa: la resta de fils i de vents queden lliures.
  state.preparing=false;state.done=null;
  state.notice=null;state.failed=null;
  const turn={cont:opts.cont||null},progress={};let landed=false,background=false;
  const pending={thread:'',wind:null,phase:'thinking',text:''};
  const enter=()=>{pending.thread=sentTo.id;pending.wind=sentTo.legacyWind?sentTo.wind:sentTo.members?.length===1?sentTo.members[0]:null;turns.set(sentTo.id,{thread:sentTo.id,key:turnKeyOf(sentTo),pending,turn});paintWorking();paintSend(composer?.querySelector('.vw-send'));};
  if(sentTo)enter();
  const current=()=>state.view==='chat'&&state.active?.id===sentTo?.id;
  const restore=()=>{
   if(!current())return;
   if(progress.history){state.history=progress.history;state.draft='';}
   else{state.draft=text;state.history=state.history.filter(m=>!m.optimistic);}
  };
  try{
   if(!sentTo){
    const data=await call('/api/winds/rotllanes','POST',{name:text.slice(0,75),members:members.map(w=>w.id),workspace});
    sentTo=data.rotllana;state.chats.unshift(sentTo);
    if(epoch===(state.chatEpoch||0)){state.active=sentTo;state.history=[];}
    enter();
   }
   if(sentTo.workspace)await switchFolder(sentTo.workspace);
   // La conversa puja a dalt de la barra (o hi surt, si és nova) i diu que treballa, des d'ara.
   if(sentTo.legacyWind)soloTouch({wind:sentTo.wind,name:sentTo.id,title:text.replace(PHOTO_REF,'').replace(/\s+/g,' ').trim().slice(0,75),at:new Date().toISOString(),working:false});
   else state.groupTs={...state.groupTs,['rot:'+sentTo.id]:Date.now()/1000};
   if(epoch===(state.chatEpoch||0)){
    if(!turn.cont)state.history.push({from:'user',text,optimistic:true});state.draft=keep;if(typed)state.photos=[];state.view='chat';state.toEnd=true;render();pinChatEnd();react(page.querySelector('.vw-wind-corner'),'nod');
   }else renderNav();
   const data=await streamChat(sentTo,text,turn,progress);background=!!data.background;
   if(data.cancelat){restore();state.notice={thread:sentTo.id,text:t('Torn aturat','Turn stopped')};}
   else if(current()){landed=true;
    state.history=data.history||state.history;state.done=sentTo.id;state.cheer={thread:sentTo.id,kind:data.failed?.length?'shrug':'done'};
    state.partial=data.parcial?{thread:sentTo.id,wind:data.wind||data.reply?.wind||null}:null;
    state.turnActs=Array.isArray(data.actions)&&data.actions.length?{thread:sentTo.id,list:data.actions}:null;
    // Acabat aquest torn (després del finally), la conversa salta al xat que el vent ha obert.
    {const jump=(data.actions||[]).find(x=>x.kind==='chat'&&x.link);if(jump)setTimeout(()=>{if(current())followChatAct(jump).catch(fail);},0);}
    if(voice.on){const last=[...(data.history||[])].reverse().find(m=>m.from!=='user'&&m.kind!=='memory');voiceReply(last?.text||'');}
    state.skillOffer=data.skillBrief&&data.messageId?{thread:sentTo.id,id:data.messageId,wind:data.wind,brief:data.skillBrief}:null;
    if(!state.skillOffer)suggestOther(sentTo,text,data.suggest);
    if(data.failed?.length)state.notice={thread:sentTo.id,text:t('No han pogut completar el torn: ','Could not complete the turn: ')+data.failed.join(', ')+(data.failed_reason?' · '+root.gregalFriendlyRunError(data.failed_reason):'')};
   }
  }catch(error){if(sentTo&&!turn.lost)state.cheer={thread:sentTo.id,kind:'shrug'};
   if(!sentTo||!current()){restore();throw error;}
   // 128: al fil obert, el torn que no arriba el diu el vent mateix, amb «Torna-ho a provar»; el teu missatge s'hi queda.
   // Si un vent del grup ja ha respost, el servidor ja té el missatge: tornar-lo a enviar ho tornaria a demanar a tot el grup.
   if(progress.history)state.history=progress.history;
   // Connexió perduda: el servidor ja té el missatge i hi pot estar treballant; no es torna a enviar.
   if(turn.lost)state.notice={thread:sentTo.id,text:t("Comprovo si el torn ha acabat. No he repetit la petició.","Checking whether the turn finished. The request hasn't been sent again.")};
   else state.failed={thread:sentTo.id,text,wind:pending.wind,reason:error.message,retry:!progress.history};}
  finally{
   turn.finished=true;if(sentTo&&turns.get(sentTo.id)?.turn===turn)turns.delete(sentTo.id);busyDots();
   // Acabat el torn, la fila deixa de treballar de seguida; el servidor en dona el títol i l'hora de debò.
   if(sentTo?.legacyWind){const th=(state.solo||[]).find(x=>x.name===sentTo.id);if(th)th.working=false;refreshSolo().then(()=>{if(mounted)renderNav();});}
   if(sentTo&&mounted)renderNav();
   // Al fil del torn es posa al dia; en un altre (un altre vent hi pot estar escrivint) només el botó d'enviar.
   if(state.view==='chat'){if(landed&&messages?.dataset.thread===state.active?.id)settleTurn();else if(!sentTo||current())render();else paintSend(composer?.querySelector('.vw-send'));}
   if(sentTo){sendAfter(sentTo.id);recheckThread(sentTo);}
   // Connexió perduda amb la conversa oberta: es torna a obrir, i si el torn continua al servidor, se'n segueix (inflight).
   if(turn.lost&&sentTo&&current()&&state.view==='chat')reopenAfterLost(sentTo).catch(()=>{});
   // Ha passat a segon pla: la franja d'encàrrecs ho diu ja i en segueix el rastre des del principi.
   if(background&&current())encStrip?.refresh();
   // Conversa per veu: si no hi ha hagut resposta per llegir (error, aturat), es torna a escoltar.
   if(voice.on&&voice.phase==='thinking')voiceListen();
  }
 }
 const statusName=value=>({running:t('En marxa','Running'),started:t('En marxa','Running'),working:t('En marxa','Running'),done:t('Enllestit','Complete'),completed:t('Enllestit','Complete'),failed:t('Cal revisar-ho','Needs attention'),cancelled:t('Aturat','Stopped'),waiting:t('En espera','Waiting')})[value]||value;
 function taskView(){content.classList.add('vw-thread-view');const title=state.active?.name||state.snapshot?.task||'';heading(title);if(state.active?.conversation)content.append(iconBtn('back',t('Torna a la conversa','Back to conversation'),()=>openChat(state.active.conversation),'vw-back'));const work=el('div','vw-work');work.id='vwWork';content.append(work);paintWork();addComposer(true);input.placeholder=t('Una altra cosa que vulguis fer…','Something else you’d like to do…');}
 function paintWork(){const work=$('vwWork');if(!work)return;const previousScroll=work.scrollTop,following=work.scrollHeight-work.clientHeight-work.scrollTop<48,logOpen=work.querySelector('.vw-log')?.open||false,reviewOpen=work.querySelector('.vw-review')?.open||false;work.replaceChildren();const snapshot=state.active?.live?(state.liveSnapshot||state.snapshot):null;const busy=state.active?.live&&state.working;work.append(el('p','vw-progress',statusName(snapshot?.state||state.active?.status||(busy?'started':'done'))));if(!busy&&taskGone(state.active))work.append(btn(t('Treu aquesta feina del tauler','Remove this task from the board'),()=>removeTask(state.active,()=>state.active?.conversation?openChat(state.active.conversation):route('home')),'vw-task-remove'));
  for(const n of snapshot?.nodes||[]){const row=el('div','vw-live-agent');row.append(face(state.winds.find(w=>n.wind?w.id===n.wind:w.name===n.name),n),el('strong','',n.name),el('span','',statusName(n.state)+(n.activity?' · '+activityName(n.activity):'')));work.append(row);}
  const events=state.active?.live?(state.liveEvents||state.events):state.active?.events||state.events;const paths=[...new Set(events.filter(e=>e.type==='tool_result'&&e.path).map(e=>e.path))];
  // The deliverable leads; the reviewer's verdict is folded under the builder's own summary.
  const outputs=events.filter(e=>e.output),review=outputs.findLast(e=>e.type==='completed'&&e.activity==='review'),made=outputs.findLast(e=>e.type==='completed'&&e.activity!=='review'),final=outputs.findLast(e=>e.type==='done')?.output||outputs.findLast(e=>e.type==='completed')?.output||'',summary=review?made?.output||'':final;
  const markdown=text=>{const n=el('div','vw-result-text');if(root.gregalMD)n.innerHTML=root.gregalMD.render(text);else n.textContent=text;return n;};
  if(paths.length||final){const card=el('section','vw-deliverable');card.append(el('h2','',t('El resultat','The result')));for(const path of paths){const b=iconBtn('open',path.split(/[\\/]/).pop(),async()=>{await switchFolder(state.active?.workspace||state.workspace);await root.gregalWindRunner.openResult(summary||final,titleSafe(),path);},/\.html?$/i.test(path)?'vw-primary':'vw-button');b.title=path;card.append(b);}if(!paths.length)card.append(btn(t('Obre el resultat','Open result'),()=>root.gregalWindRunner.openResult(summary||final,titleSafe()),'vw-primary'));work.append(card);}
  if(summary)work.append(markdown(summary));
  if(review){const details=el('details','vw-review');details.append(el('summary','',t('Revisió de ','Review by ')+agentName(review.agent)),markdown(review.output));details.open=reviewOpen;work.append(details);}
  const lines=events.map(logLine).filter(Boolean),log=el('details','vw-log');log.append(el('summary','',t('Activitat i comprovacions','Activity and checks')+' · '+lines.length));for(const [who,what,detail] of lines.slice(-40)){const row=el('p');if(who)row.append(el('strong','',who+' '));row.append(el('span','',what));if(detail)row.append(el('span','vw-log-detail',detail));log.append(row);}log.open=logOpen;work.append(log);work.scrollTop=following&&busy?work.scrollHeight:previousScroll;
  if(!busy&&['started','working'].includes(state.active?.status))work.append(el('p','vw-muted',t('Aquesta feina es va interrompre. Pots tornar a encarregar-la.','This task was interrupted. You can submit it again.')));
 }
 const titleSafe=()=>state.active?.name||t('Resultat','Result');
 // Flow seats (builder, reviewer…) are shown by the wind that sits in them, live or from the saved record.
 const agentName=agent=>(state.active?.live?(state.liveSnapshot||state.snapshot)?.nodes?.find(n=>n.id===agent)?.name:'')||state.active?.agents?.[agent]||({builder:t('Encarregat','Builder'),reviewer:t('Revisor','Reviewer'),researcher:t('Recerca','Researcher'),coordinator:t('Coordinació','Coordinator')})[agent]||agent||'';
 const clip=(text,max)=>{const value=String(text||'').replace(/\s+/g,' ').trim();return value.length>max?value.slice(0,max-1)+'…':value;};
 // Tool arguments arrive as truncated JSON: keep only the one field a person would recognise.
 function toolDetail(args){const m=String(args||'').match(/"(file_path|path|pattern|query|url|command)"\s*:\s*"((?:[^"\\]|\\.)*)/);if(!m)return '';const value=m[2].replace(/\\n/g,' ').replace(/\\(.)/g,'$1');return clip(/path$/.test(m[1])?value.split(/[\\/]/).pop():value,80);}
 // One readable line per public event; raw tool output stays out of the activity view.
 function logLine(event){const who=agentName(event.agent);switch(event.type){
  case 'tool':return [who,activityName(event.activity),toolDetail(event.message)];
  case 'tool_result':return event.path?[who,t('Fitxer desat','File saved'),event.path.split(/[\\/]/).pop()]:null;
  case 'reviewing':return null;
  case 'review':return [who,t('Acció revisada','Action reviewed'),clip(event.message,140)];
  case 'approval':return [who,t('Demana permís','Asks for permission'),toolDetail(event.message)];
  case 'handoff':return [who,t('Passa la feina a ','Hands over to ')+agentName(event.to)];
  case 'discussion':return [who,t('Demana canvis','Requests changes'),clip(event.message,140)];
  case 'completed':return [who,event.activity==='review'?t('Revisió acabada','Review finished'):t('Part enllestida','Part complete')];
  case 'failed':return [who,t('No s’ha pogut acabar','Could not finish'),clip(event.message,140)];
  case 'done':case 'cancelled':return [who,statusName(event.type)];
  default:return [who,activityName(event.activity||event.type)];
 }}
 function activityName(value){return ({read:t('Llegint fitxers','Reading files'),write:t('Escrivint fitxers','Writing files'),edit:t('Editant fitxers','Editing files'),patch:t('Editant fitxers','Editing files'),glob:t('Buscant fitxers','Finding files'),grep:t('Cercant al codi','Searching the code'),lsp:t('Analitzant el codi','Analysing the code'),bash:t('Comprovant el projecte','Checking the project'),bash_background:t('Comprovant el projecte','Checking the project'),bash_output:t('Comprovant el projecte','Checking the project'),bash_kill:t('Aturant una comprovació','Stopping a check'),browser:t('Fent servir el navegador','Using the browser'),preview:t('Previsualitzant','Previewing'),read_image:t('Mirant una imatge','Viewing an image'),web_search:t('Cercant fonts','Searching sources'),web_fetch:t('Llegint fonts','Reading sources'),skill:t('Consultant un coneixement','Consulting knowledge'),knowledge_search:t('Consultant un coneixement','Consulting knowledge'),knowledge_note:t('Desant una nota','Saving a note'),notes:t('Fent servir les notes','Using the notes'),todowrite:t('Organitzant els passos','Organising the steps'),todoread:t('Organitzant els passos','Organising the steps'),office_create:t('Treballant en un document','Working on a document'),office_edit:t('Treballant en un document','Working on a document'),office_read:t('Llegint un document','Reading a document'),office_open:t('Obrint un document','Opening a document'),office_render:t('Previsualitzant un document','Previewing a document'),git_commit:t('Desant els canvis a git','Committing changes'),delegate:t('Delegant una part','Delegating a part'),question:t('Preparant una pregunta','Preparing a question'),draft:t('Preparant el lliurable','Preparing the deliverable'),analyze:t('Analitzant','Analysing'),plan:t('Planificant','Planning'),revision:t('Corregint','Revising'),reviewing:t('Revisant una acció','Reviewing an action'),review:t('Revisant el resultat','Reviewing the result'),tool_result:t('Comprovació acabada','Check complete'),working:t('Treballant','Working'),done:t('Enllestit','Complete'),completed:t('Pas completat','Step complete'),started:t('Començant','Starting')})[value]||(/^[\w.:-]+$/.test(value||'')?t('Fent servir una eina','Using a tool'):value);}
 async function load(){mount();root.gregalWinds.watchNews?.(list=>heardNews(list).catch(fail));const version=++loadVersion;try{const [winds,squads,chats,tasks,meta]=await Promise.all([call('/api/winds'),call('/api/winds/squads'),call('/api/winds/rotllanes'),call('/api/winds/tasks?encarrecs=1'),call('/api/winds/meta')]);if(version!==loadVersion)return;root.gregalWinds.setAvatarTheme?.(winds.avatarTheme);state.winds=winds.winds||[];state.squads=squads.squads||[];state.chats=chats.rotllanes||[];state.tasks=uniqueTasks(tasks.tasks);state.meta=meta.meta||{};await Promise.all([refreshProjects(),refreshSolo()]);if(!remoteOn){remoteOn=true;remoteWatch();}
  if(version!==loadVersion)return;
  if(pendingChatDraft){
   const saved=pendingChatDraft;
   const wind=state.winds.find(w=>w.id===saved.wind),chat=state.chats.find(c=>c.id===saved.chat);
   try{if(wind)await talkTo(wind,saved.chat);else if(chat)await openChat(chat);}catch{}
   if(version!==loadVersion)return;
   pendingChatDraft=null;
   if(state.view==='home'||(state.view==='chat'&&state.active?.id===saved.chat))state.draft=saved.draft;
  }
  render();openFromHash();}catch(e){
   if(version!==loadVersion)return;
   if(pendingChatDraft&&state.view==='home')state.draft=pendingChatDraft.draft;
   pendingChatDraft=null;
   render();fail(e);
  }
 }
 // #notes obre les notes; #notes-capture, amb la captura ràpida a punt (drecera Ctrl+Alt+N de l'escriptori).
 function openFromHash(){
  const h=location.hash;
  if(!h.startsWith('#notes')&&!['#wiki','#library','#computer'].includes(h))return;
  history.replaceState(null,'',location.pathname+location.search);
  if(h==='#computer')openComputer();
  else if(h==='#wiki'||h==='#library')route(h.slice(1));
  else openNotes(h==='#notes-capture');
 }
 function openNotes(capture){if(state.view!=='notes')route('notes');if(capture)setTimeout(()=>root.gregalNotes?.focusCapture?.(),0);}
 root.gregalWindsNotes=openNotes;
 // Les notes (winds-notes.js) fan servir les mateixes icones.
 root.gregalWindIcon=icon;
 root.gregalWindWorkspace={importSkills,mountSetting,threads,open(view){if(root.gregal?.viewActual?.()!=='vents')root.gregal.setView('vents');route(view);},update(snapshot){if(snapshot.source!=='winds')return;state.liveSnapshot=snapshot;if(state.active?.live)state.snapshot=snapshot;paintWork();},event(event){const events=state.liveEvents||state.events;events.push(event);if(events.length>160)events.shift();paintWork();},load};
 // Error de connexió del proveïdor traduït a humà (mateixa taula que Go i l'app).
 root.gregalFriendlyRunError=function(raw){const e=(raw||'').trim();if(!e)return e;const l=e.toLowerCase();const m=e.match(/lookup ([a-z0-9.-]+)/i);const host=m?m[1]:'';if(l.includes('no such host')||l.includes('dns'))return host?t('No s’ha pogut arribar al proveïdor: el dispositiu no resol l’adreça '+host+'. Comprova que hi ha internet i torna-ho a provar.','Could not reach the provider: the device cannot resolve '+host+'. Check the connection and try again.'):t('No s’ha pogut arribar al proveïdor: no es resol la seva adreça. Comprova que hi ha internet i torna-ho a provar.','Could not reach the provider: its address cannot be resolved. Check the connection and try again.');if(l.includes('connection refused'))return t('No s’ha pogut arribar al proveïdor (connexió refusada). Pot ser un tall puntual: torna-ho a provar més tard.','Could not reach the provider (connection refused). Might be a transient outage: try again later.');if(l.includes('context deadline exceeded')||l.includes('timeout'))return t('El proveïdor ha trigat massa a respondre. Torna-ho a provar: si continua així, pot estar saturat.','The provider took too long to respond. Try again: if it persists it may be overloaded.');if(l.includes('certificate')||l.includes('x509'))return t('El proveïdor presenta un certificat que no es confia. Comprova la data/hora del dispositiu.','The provider certificate is not trusted. Check the device date/time.');if(l.includes('401')||l.includes('unauthorized'))return t('El proveïdor ha rebutjat la clau (401). Revisa la clau API a la configuració.','The provider rejected the key (401). Check the API key in settings.');if(l.includes('http 402')||l.includes('insufficient_quota')||l.includes('insufficient balance'))return t('El compte del proveïdor no té saldo o ha esgotat la quota. Tria un altre model per continuar.','The provider account is out of credit or quota. Pick another model to continue.');if(l.includes('429')||l.includes('too many requests'))return t('El proveïdor ha limitat les peticions (429). Espera una mica i torna-ho a provar.','The provider is rate limiting (429). Wait a bit and try again.');if(l.includes('no route to host')||l.includes('network is unreachable'))return t('No hi ha ruta cap al servidor. Comprova que hi ha internet i torna-ho a provar.','No route to the server. Check the connection and try again.');if(l==='eof'||l.endsWith('eof'))return t('La connexió amb el proveïdor s’ha tallat a mig camí. Torna-ho a provar.','The connection to the provider was cut midway. Try again.');return e;};
 root.loadWindsPage=load;
 // La pestanya de la vora de l'escriptori (winds-dock.js): la cara obre el vent (o el fil que t'ha escrit) i el «+» un fil nou amb ell, amb el camp a punt.
 root.gregalWindWorkspace.openFromDock=async(id,fresh)=>{
  // Si la pàgina dels vents no era a la vista, la seva càrrega acaba abans d'obrir res (si no, la trepitjaria).
  const away=root.gregal?.viewActual?.()!=='vents';
  if(away)root.gregal?.setView?.('vents');
  if(away||!state.winds.some(w=>w.id===id))await load();
  const w=state.winds.find(x=>x.id===id);if(!w)return false;
  if(fresh){const thread=await call('/api/winds/sessions','POST',{wind:w.id});showWindThread(w,thread.name,[]);}
  // Amb novetats, com el toast: el xat del vent amb la novetat a la vista, i queda llegida.
  else if(root.gregalWinds.hasNews?.(w.id)){const list=(await call('/api/winds/novetats?des_de=0')).novetats||[];const n=list.filter(x=>x.wind===w.id&&!x.read).pop();await openActivity({wind:w.id,kind:n?'news':'',ref:n?.id,session:n?.session||''},'chat');}
  else await openFromHome(w);
  input?.focus();return true;
 };
 document.addEventListener('gregal:idioma',()=>{if(mounted){state.draft=input?.value??state.draft;render();}});
 // Ara se sap què pot fer el servidor amb la veu: els botons i la tira es tornen a pintar (no a mig torn).
 document.addEventListener('gregal:fun-prefs',()=>{if(mounted&&!voice.on&&!voice.rec&&!busyHere()){state.draft=input?.value??state.draft;render();}});
 document.addEventListener('gregal:voice-caps',()=>{if(mounted&&!voice.on&&!voice.rec&&!busyHere()){state.draft=input?.value??state.draft;render();}});
 document.addEventListener('gregal:state',()=>{page?.querySelectorAll('.vw-model').forEach(paintModel);});
})(window);
