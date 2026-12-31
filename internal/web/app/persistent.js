import { t, active, tag, button, append, option, scopeName, stateName, explain, startForm, taskDetail, progressLine, liveActivity } from './persistent-view.js';

// Approvals exist only for the lifetime of a single, live tool request.
async function request(query='',body,cache){
  const r=await window.gregal.api('/api/persistent'+query,body?{
    method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify(body)
  }:cache?.tag?{headers:{'If-None-Match':cache.tag}}:undefined);
  if(r.status===304)return null;
  if(!r.ok){
    const code=(await r.text()).trim();
    throw new Error(explain(code)||t("No s’ha pogut completar l’acció.","This action could not be completed."));
  }
  if(cache)cache.tag=r.headers.get('ETag');
  return r.status===204?null:r.json();
}

let opened=null,watcher,lastActive=false,turn=0,openFromAlert;
let observed=new Map(),announced;
// Native banners carry only a generic state and an opaque ID. Never include
// file paths, commands or the text the user asked the model to work on.
function inform(id,status){
  if(document.hasFocus()&&!document.hidden)return;
  const message={
    approval:t('Cal el teu permís per continuar.','Your permission is needed to continue.'),
    done:t('La revisió ha acabat. Ja pots obrir el resultat.','Review complete. The result is ready.'),
    blocked:t('Cal la teva intervenció per continuar.','A task needs your input.'),
    stalled:t('El model no avança. Revisa el pas proposat.','A task stopped making progress. Check the proposed step.'),
    limit:t('S’ha assolit un límit. Pots revisar i reprendre la tasca.','A limit was reached. You can review and resume the task.'),
    error:t('S’ha interromput una tasca.','A task was interrupted.')
  }[status];
  if(message){
    try{window.gregalDesktop?.notify?.('Gregal · Persistent',message,'persistent:'+id)?.catch?.(()=>{})}catch{}
  }
}
function observe(tasks,running){
  const desk=window.gregalDesktop;
  if(!desk)return;
  if(announced!==lastActive){
    try{desk.persistentRunning?.(lastActive)}catch{}
    announced=lastActive;
  }
  const next=new Map(running.map(x=>[x.id,!!x.approval]));
  for(const [id,asking] of next){
    if(asking&&!observed.get(id))inform(id,'approval');
  }
  for(const id of observed.keys()){
    if(next.has(id))continue;
    const known=tasks.find(x=>x.id===id);
    if(known)inform(id,known.status);
    else if(document.hidden||!document.hasFocus()){
      request('?id='+encodeURIComponent(id)).then(d=>{
        if(!observed.has(id))inform(id,d.result.status);
      }).catch(()=>{});
    }
  }
  observed=next;
}
window.gregalDesktop?.onNotificationOpen?.(key=>{
  const id=/^persistent:([a-f0-9]{32})$/.exec(key)?.[1];
  if(id)showPersistent({taskID:id});
});
function statusBadge(tasks){
  const running=tasks.filter(x=>active(x.status));
  const approval=running.some(x=>x.approval);
  document.querySelectorAll('#persistentEntry,[data-rail=persistent]').forEach(b=>{
    if(b.id==='persistentEntry')b.hidden=!running.length;
    b.classList.toggle('pr-live',running.length>0);
    b.classList.toggle('pr-wait',approval);
    b.title='Persistent'+(approval?' · '+stateName('approval'):running.length?' · '+running.length+' '+stateName('running').toLowerCase():'');
    b.setAttribute('aria-label',b.title);
  });
  updateChatTasks(tasks);
  lastActive=running.length>0;
  observe(tasks,running);
  if(lastActive&&document.hidden&&window.gregalDesktop&&!watcher)watcher=setTimeout(watch,4600);
}
function needsWatch(){
  return document.hidden?lastActive&&!!window.gregalDesktop:!opened;
}
async function watch(){
  clearTimeout(watcher);watcher=null;
  const epoch=++turn;
  if(needsWatch()&&window.gregal?.api){
    try{
      const data=await request('?active=1');
      if(epoch===turn&&needsWatch())statusBadge(data.tasks);
    }catch{}
  }
  if(epoch!==turn)return;
  clearTimeout(watcher);watcher=null;
  if(needsWatch())watcher=setTimeout(watch,lastActive?4600:45000);
}
document.addEventListener('visibilitychange',watch);
if(document.getElementById('persistentEntry')){
  document.getElementById('persistentEntry').addEventListener('click',()=>showPersistent());
  watcher=setTimeout(watch,3000);
}

// A continuous path mirrors the task/review loop. No task information is
// used in the markup, all labels and messages stay in ordinary text nodes.
function nightfall(){
  const art=tag('div','pr-nightfall');
  art.setAttribute('aria-hidden','true');
  art.innerHTML=`<svg viewBox="0 0 220 104" width="220" height="104" fill="none">
    <circle cx="145" cy="47" r="30" fill="#f3a05d"/>
    <path d="M-5 53 Q43 16 93 47 T225 48 V104 H-5" fill="#82c7bc"/>
    <path d="M-6 61 Q48 80 114 60 T234 66 L240 104 H-5" fill="#269399"/>
    <path d="M-4 90 Q59 50 126 80 Q174 98 226 70 V105 H-4" fill="#1b5666"/>
    <path d="M-6 64 Q33 88 102 66 Q178 39 230 72 M-6 98 Q63 59 123 85 T225 79" stroke="#fff" opacity=".6"/>
    <g transform="translate(48 14) rotate(-8)">
      <path d="M0 39 L16 4 L16 39Z M19 0 L36 39 H19Z M-4 42 H41 L35 48 H3Z" fill="#fdf7e4"/>
      <path d="M19 11 L30 39 H19Z" fill="#ffe2aa"/>
    </g>
    <path d="M84 23 q5-3 9 2 q3-7 9-6 M106 13 q4-2 7 2 q3-5 7-5" stroke="#236173" stroke-width="1.7" stroke-linecap="round"/>
  </svg>`;
  return art;
}
function mark(){
  const el=tag('span','pr-mark');
  el.innerHTML='<svg viewBox="-2 0 38 24" fill="none" stroke="currentColor" stroke-width="2.4" aria-hidden="true"><path d="M17 12Q11 4 7.7 4a8 8 0 0 0 0 16Q11 20 17 12T26.3 4a8 8 0 1 1 0 16Q23 20 17 12Z"/></svg>';
  return el;
}
// Time is the limit people set. The round cap only stops a runaway loop.
const MAX_ROUNDS=60;
function showPersistent({compose=false,taskID='',seed}={}) {
  if(opened?.open){if(taskID)openFromAlert?.(taskID);return;}
  // The dialog's close event runs in a later task. An alert can arrive
  // synchronously after close() and must open its own live dialog.
  turn++;clearTimeout(watcher);watcher=null;
  const dlg=tag('dialog','pr-panel');opened=dlg;
  dlg.setAttribute('aria-label','Persistent');
  const bar=tag('header','pr-bar');
  const title=append(tag('div','pr-title'),mark(),tag('strong','','Persistent'));
  const close=button('×',()=>dlg.close(),'pr-close');
  close.setAttribute('aria-label',t('Tanca el panell','Close panel'));
  const fresh=button(t('＋ Nova tasca','＋ New task'),()=>form(),'pr-new');
  // Don't accept a new task until the initial selection is known.
  fresh.disabled=true;
  const history=tag('nav','pr-history');
  history.setAttribute('aria-label',t('Tasques persistents','Persistent tasks'));
  const picker=tag('select','pr-picker');
  picker.setAttribute('aria-label',history.getAttribute('aria-label'));
  picker.onchange=()=>picker.value?openItem(picker.value):form();
  bar.append(title,picker,fresh,close);
  const view=tag('div','pr-body');
  const message=tag('div','pr-alert');message.setAttribute('role','alert');message.hidden=true;
  const clear=()=>{message.textContent='';message.hidden=true};
  const report=e=>{message.textContent=e.message||t('No hi ha connexió.','No connection.');message.hidden=false};
  let info,timer,selected='',revision=0,changing=false,current;
  const drafts=new Map(),cache={};
  let lastList=0,localList=[];
  const attach=data=>{
    data.locals=localList;
    data.discover=async()=>{
      const next=await request('?local=1');
      localList=next.models||[];
      if(info)info.locals=localList;
      return next;
    };
    return data;
  };
  const baseScope=seed||document.documentElement.dataset.product==='vents'?'draft':'code';
  const baseText=baseScope==='draft'?document.querySelector('.vw-welcome textarea,.vw-composer textarea')?.value:document.getElementById('in')?.value;
  const draft={scope:baseScope,task:seed?.task||(compose?baseText||'':''),criteria:seed?.criteria||'',rounds:MAX_ROUNDS,minutes:120,reviewer:false};
  const pane=append(tag('div','pr-main'),message,view);
  dlg.append(bar,append(tag('div','pr-layout'),history,pane));
  document.body.append(dlg);dlg.showModal();
  dlg.addEventListener('close',()=>{revision++;clearTimeout(timer);dlg.remove();if(opened===dlg){opened=null;openFromAlert=null;watch()}},{once:true});
  dlg.addEventListener('keydown',e=>e.stopPropagation());
  function list(){
    if(!info)return;
    const contents=[tag('h3','',t('Les teves tasques','Your tasks'))];
    const options=[option(t('Nova tasca','New task'),'')];
    for(const entry of info.tasks){
      const row=button('',()=>openItem(entry.id),'pr-task');
      row.setAttribute('aria-current',String(entry.id===selected));
      const status=entry.approval?'approval':entry.status;
      row.append(tag('span','pr-task-label',entry.task),
        append(tag('small',''),tag('i','pr-dot '+status),document.createTextNode(stateName(status)+' · '+scopeName(entry.scope))));
      contents.push(row);options.push(option(entry.task,entry.id));
    }
    if(!info.tasks.length)contents.push(nightfall(),tag('p','pr-muted',t('Les rondes i els resultats quedaran desats aquí.','Rounds and results will appear here.')));
    history.replaceChildren(...contents);picker.replaceChildren(...options);picker.value=selected;
    const foot=tag('p','pr-history-foot',t('Pots tancar aquest panell. Si treballes en local, deixa Gregal obert o minimitzat. Quan el servidor es reinicia, la tasca queda en pausa.','You can close this panel. For local work, leave Gregal open or minimized. Restarting the server pauses the task.'));
    history.append(foot);
    statusBadge(info.tasks);
  }
  function select(id){
    clearTimeout(timer);revision++;selected=id;current=null;cache.tag='';lastList=Date.now();
    clear();list();view.replaceChildren();view.scrollTop=0;
    return revision;
  }
  function form(){
    if(!info||changing)return;
    select('');
    view.replaceChildren(startForm(info,draft,change));view.querySelector('textarea').focus();
    schedule();
  }
  function schedule(){
    clearTimeout(timer);
    if(!dlg.open||changing||document.hidden)return;
    const interval=current&&active(current.result.status)?(current.approval?3500:1500):6500;
    timer=setTimeout(()=>poll(revision),interval);
  }
  const activity=new AbortController();
  dlg.addEventListener('close',()=>activity.abort(),{once:true});
  document.addEventListener('visibilitychange',()=>{
    clearTimeout(timer);
    if(!document.hidden&&dlg.open&&info&&!changing){lastList=0;poll(revision);}
  },{signal:activity.signal});
  function render(d,force=false){
    if(d.id!==selected)return;
    const previous=current;
    current=d;
    const item=info.tasks.find(x=>x.id===d.id);
    if(!item||item.status!==d.result.status||!!item.approval!==!!d.approval){
      const entry={id:d.id,scope:d.spec.scope,task:d.spec.task.slice(0,110),status:d.result.status,approval:!!d.approval,updated:d.updated};
      if(item)Object.assign(item,entry);else info.tasks.unshift(entry);
      list();
    }
    if(!force&&previous&&previous.updated===d.updated&&previous.result.status===d.result.status&&previous.approval?.token===d.approval?.token){
      if(previous.activity?.at(-1)?.at!==d.activity?.at(-1)?.at){
        const log=view.querySelector('.pr-activity');
        if(log)liveActivity(d,log);
      }
      if(previous.phase!==d.phase||previous.step!==d.step||previous.round!==d.round||previous.tools?.join()!==d.tools?.join()){
        view.querySelector('.pr-status')?.replaceWith(progressLine(d));
      }
      return;
    }
    const pos=view.scrollTop;
    const logFocus=document.activeElement?.matches('.pr-activity summary');
    const focus=view.querySelector('.pr-note textarea:focus');
    const toggled=new Map(Array.from(view.querySelectorAll('details[data-round]'),el=>[el.dataset.round,el.open]));
    view.replaceChildren(taskDetail(d,info,drafts,change,report));
    for(const box of view.querySelectorAll('details[data-round]'))if(toggled.has(box.dataset.round))box.open=toggled.get(box.dataset.round);
    if(logFocus)view.querySelector('.pr-activity summary')?.focus({preventScroll:true});
    if(focus){
      const hint=view.querySelector('.pr-note textarea');
      hint?.focus({preventScroll:true});hint?.setSelectionRange(focus.selectionStart,focus.selectionEnd);
    }
    view.scrollTop=d.approval&&!previous?.approval?0:pos;
  }
  async function poll(epoch){
    if(!dlg.open||changing||epoch!==revision)return;
    try{
      if(document.hidden)return;
      if(selected){
        const etag={...cache};
        const d=await request('?id='+encodeURIComponent(selected),null,etag);
        if(epoch!==revision)return;
        cache.tag=etag.tag;
        if(d)render(d);
      }
      if(!selected||!active(current?.result.status)||Date.now()-lastList>6000){
        lastList=Date.now();
        const data=await request('?active=1');
        if(epoch!==revision)return;
        statusBadge(data.tasks);
        const live=info?.tasks.filter(x=>active(x.status))||[];
        if(data.tasks.length!==live.length||data.tasks.some(x=>!live.some(y=>x.id===y.id&&!!x.approval===!!y.approval&&y.status===x.status))){
          const next=await request();
          if(epoch===revision){info=attach(next);list();}
        }
      }
      if(message.dataset.network){clear();delete message.dataset.network;}
    }catch(e){if(epoch===revision){message.dataset.network='1';report(e)}}
    if(epoch===revision)schedule();
  }
  openFromAlert=id=>{
    if(!info){taskID=id;return}
    if(selected!==id&&info.tasks.some(x=>x.id===id))openItem(id);
  };
  function openItem(id){
    if(changing)return;
    const epoch=select(id);
    view.append(tag('p','pr-muted',t('Carregant…','Loading…')));
    poll(epoch);
  }
  async function change(body){
    if(changing)return;
    clearTimeout(timer);clear();changing=true;fresh.disabled=true;
    const epoch=++revision;
    dlg.setAttribute('aria-busy','true');
    try{
      const data=await request('',body);
      cache.tag='';
      if(!dlg.open||epoch!==revision)return;
      if(body.action==='note')drafts.delete(body.id);
      if(body.action==='delete'){
        info.tasks=info.tasks.filter(x=>x.id!==body.id);
        drafts.delete(body.id);changing=false;form();
      }else{
        if(body.action==='start'){
          draft.task='';draft.criteria='';draft.check='';draft.verify=false;
          select(data.id);
        }
        render(data,true);
      }
    }catch(e){report(e)}
    finally{changing=false;fresh.disabled=false;dlg.removeAttribute('aria-busy');schedule()}
  }
  view.append(tag('p','pr-muted',t('Carregant…','Loading…')));
  request().then(data=>{
    if(!dlg.open)return;
    info=attach(data);fresh.disabled=false;
    const showing=!seed&&(data.tasks.find(x=>x.id===taskID)||data.tasks.find(x=>x.approval||active(x.status))||(!compose&&data.tasks[0]));
    if(showing)openItem(showing.id);else form();
  }).catch(e=>{view.replaceChildren();report(e)});
}
window.gregalPersistent=showPersistent;


// Mode belongs to the composer thread. Changing it never stops submitted work.
const chatModes=new Map();
const mountedChat=new WeakMap();
// Remember the explicit Codi choice in this window only. No messages,
// queued requests, task IDs or permissions are stored here.
function codeMode(key){
  const mode={enabled:false};
  if(!key.startsWith('code:'))return mode;
  mode.storageKey='gregal_mode:'+key;
  try{
    const choice=sessionStorage.getItem(mode.storageKey);
    mode.inline=choice==='persistent';mode.enabled=choice==='goal';
  }catch{}
  return mode;
}
function mountChat(input,key,allowInline=true){
  if(!input)return;
  const previous=mountedChat.get(input);
  if(previous?.key===key)return;
  if(previous){
    const stale=chatModes.get(previous.key);
    if(stale?.node===previous.node){
      stale.node=null;
      if(!stale.inline&&!stale.enabled&&!stale.sending)chatModes.delete(previous.key);
    }
    previous.node.closeMenu?.();
    previous.node.receipt?.remove();
    previous.node.remove();
  }
  const node=document.createElement('button');
  node.type='button';node.className='pr-inline';node.hidden=true;
  const row=key.startsWith('code:')&&input.closest('#composer')?.querySelector('.composer-row');
  if(row){
    node.classList.add('pr-mode');
    node.setAttribute('aria-haspopup','menu');
    node.setAttribute('aria-expanded','false');
  }
  const tools=input.closest('.vw-composer')?.querySelector('.vw-composer-tools');
  if(row)row.prepend(node);else if(tools)tools.prepend(node);else input.before(node);
  mountedChat.set(input,{key,node,allowInline});
  const mode=chatModes.get(key)||codeMode(key);
  chatModes.set(key,mode);
  mode.node=node;
  node.onclick=()=>{
    if(mode.sending)return;
    if(row)return modeMenu(node,mode,input);
    switchMode(mode,mode.enabled?'normal':mode.inline||!allowInline?'goal':'persistent');
    input.focus();
    input.dispatchEvent(new Event('input'));
  };
  paintMode(mode);
}
// Show the scope and side effects before the user chooses a mode. Keep
// keyboard focus inside the menu until selection, Tab, or Escape.
function modeMenu(node,mode,input){
  if(node.closeMenu){node.closeMenu();return}
  const current=mode.enabled?'goal':mode.inline?'persistent':'normal';
  const menu=tag('div','pr-mode-menu');
  menu.setAttribute('role','menu');
  menu.setAttribute('aria-label',t('Mode de treball','Work mode'));
  const close=()=>{
    menu.remove();node.setAttribute('aria-expanded','false');node.closeMenu=null;
    document.removeEventListener('pointerdown',outside,true);
    document.removeEventListener('focusin',outside,true);
    window.removeEventListener('resize',close);
  };
  const outside=e=>{if(!menu.contains(e.target)&&!node.contains(e.target))close()};
  const choices=[
    ['normal','Normal',t('Treballa en aquest fil i espera el següent missatge.','Work in this thread and wait for the next message.')],
    ['persistent','Persistent',t('Revisa la feina i continua en aquest fil si queda feina pendent.','Review the work and continue in this thread if more is needed.')],
    ['goal',t('Objectiu','Goal'),t('Crea una tasca independent que pots seguir a Feina.','Start an independent task you can track in Work.')],
  ];
  const entries=choices.map(([id,label,help])=>{
    const item=tag('button','pr-choice');
    item.type='button';item.setAttribute('role','menuitemradio');
    item.setAttribute('aria-checked',String(id===current));
    const ico=tag('span','pr-mode-ic');ico.setAttribute('aria-hidden','true');ico.innerHTML=modeIcon(id);
    item.append(ico,tag('b','',label),tag('small','',help));
    item.onclick=()=>{
      if(current!==id)switchMode(mode,id);
      close();input.focus();input.dispatchEvent(new Event('input'));
    };
    menu.append(item);return item;
  });
  menu.onkeydown=e=>{
    if(e.key==='Escape'){e.preventDefault();e.stopPropagation();close();node.focus();return}
    const i=entries.indexOf(document.activeElement);
    const next={ArrowDown:(i+1)%3,ArrowUp:(i+2)%3,Home:0,End:2}[e.key];
    if(next!==undefined){e.preventDefault();e.stopPropagation();entries[next].focus()}
  };
  document.body.append(menu);
  const rect=node.getBoundingClientRect();
  menu.style.left=Math.max(8,Math.min(rect.left,innerWidth-menu.offsetWidth-8))+'px';
  menu.style.bottom=Math.max(8,innerHeight-rect.top+8)+'px';
  menu.style.maxHeight=Math.max(120,rect.top-16)+'px';
  node.setAttribute('aria-expanded','true');node.closeMenu=close;
  document.addEventListener('pointerdown',outside,true);
  document.addEventListener('focusin',outside,true);
  window.addEventListener('resize',close);
  entries[choices.findIndex(([id])=>id===current)].focus();
}
function switchMode(mode,command){
  const inline=command==='persistent'&&!mode.inline;
  const enabled=(command==='goal'||command==='objectiu')&&!mode.enabled;
  Object.assign(mode,{inline,enabled,pending:null,error:'',label:'',id:''});
  if(mode.storageKey)try{
    if(inline||enabled)sessionStorage.setItem(mode.storageKey,inline?'persistent':'goal');
    else sessionStorage.removeItem(mode.storageKey);
  }catch{}
  paintMode(mode);
}
const MODE_LABELS={
  normal:t('Normal','Normal'),
  persistent:t('Persistent','Persistent'),
  goal:t('Objectiu','Goal'),
};
const MODE_ICONS={normal:'modeNormal',persistent:'modePersistent',goal:'modeGoal'};
const modeIcon=name=>window.gregalIcon?.(MODE_ICONS[name])||'';
const modeHelp=mode=>mode.error||(mode.sending?t('Enviant…','Sending…'):
  mode.inline?t('Persistent · Continua al fil','Persistent · Stay in thread'):
  mode.enabled?t('Objectiu · Feina independent a Feina','Goal · Independent task in Work'):
  t('Normal · Treballa en aquest fil','Normal · Work in this thread'));
function paintMode(mode){
  const node=mode.node;
  if(!node)return;
  node.hidden=false;
  const current=mode.enabled?'goal':mode.inline?'persistent':'normal';
  node.dataset.mode=current;
  const label=MODE_LABELS[current];
  if(!node.classList?.contains('pr-mode'))node.setAttribute?.('aria-pressed',String(current!=='normal'));
  const text=mode.error||(mode.sending?t('Enviant…','Sending…'):label);
  node.replaceChildren();
  const ico=document.createElement('span');ico.className='pr-mode-ic';ico.setAttribute('aria-hidden','true');
  ico.innerHTML=modeIcon(current);
  node.icon=ico;
  node.append(ico,document.createTextNode(text));
  if(mode.id&&!node.receipt&&node.after){
    const receipt=document.createElement('button');
    receipt.className='pr-inline';receipt.type='button';
    receipt.onclick=()=>showPersistent({taskID:mode.id});
    if(node.classList?.contains('pr-mode'))node.closest('#composer').querySelector('#in').before(receipt);
    else node.after(receipt);
    node.receipt=receipt;
  }
  if(node.receipt){
    node.receipt.hidden=!mode.id;
    node.receipt.textContent=mode.label||t('Veure la feina','View task');
  }
  if(node.classList?.contains('pr-mode')){
    node.title=t('Mode de treball','Work mode')+' · '+modeHelp(mode);
    node.setAttribute('aria-label',node.title);
    return;
  }
  node.title=modeHelp(mode)+(current==='normal'?t(' · Clica per canviar el mode',' · Click to change mode'):t(' · Clica per tornar a Normal',' · Click for Normal'));
}
function updateChatTasks(tasks){
  for(const mode of chatModes.values()){
    const item=tasks.find(x=>x.id===mode.id);
    if(!item){
      if(mode.id)mode.label=t('Veure la feina','View task');
      paintMode(mode);continue;
    }
    mode.label=stateName(item.approval?'approval':item.status);paintMode(mode);
  }
}
// The visible action and submit must agree even if the wind is in the middle of a turn.
function chatIntent(key,value){
  const text=value.trim();
  if(/^\/(persistent|goal|objectiu|normal)$/i.test(text))return 'toggle';
  return text&&chatModes.get(key)?.enabled?'draft':'';
}
function sendChat(input,key,scope,attachments,clearDraft,wind=''){
  const hasAttachments=()=>typeof attachments==='function'?attachments():attachments;
  const text=input.value.trim(),toggle=chatIntent(key,text)==='toggle';
  let mode=chatModes.get(key);
  if(!toggle&&!mode?.enabled)return false;
  mountChat(input,key,scope==='code'||!!wind);
  mode=chatModes.get(key);
  const mount=mountedChat.get(input);
  mode.node=mount.node;
  const current=()=>mountedChat.get(input)===mount&&input.isConnected&&input.value.trim()===text;
  const clear=()=>{
    if(!current())return;
    input.value='';clearDraft?.();input.dispatchEvent(new Event('input'));
  };
  if(toggle){
    const command=text.slice(1).toLowerCase();
    if(command==='persistent'&&!mount.allowInline){
      mode.error=t('Persistent requereix un fil privat','Persistent requires a private thread');paintMode(mode);return true;
    }
    switchMode(mode,command);clear();
    return true;
  }
  if(mode.sending||!text)return true;
  if(hasAttachments()||text.length>6000){
    mode.error=t('Objectiu admet text de fins a 6.000 caràcters, sense adjunts.','Goal takes up to 6,000 characters of text without attachments.');
    paintMode(mode);return true;
  }
  const pending=mode.pending={};
  mode.sending=true;mode.error='';paintMode(mode);
  (async()=>{
    try{
      const info=await request(),worker=info.models[scope];
      if(mode.pending!==pending||!current())return;
      if(hasAttachments())throw new Error(t('Treu els adjunts per enviar en mode Objectiu.','Remove attachments to send in Goal mode.'));
      const assigned=scope==='draft'&&wind;
      if(assigned&&!info.windDrafts)throw new Error(explain('wind_unsupported'));
      if(info.gated||!worker?.allowed||scope==='code'&&!info.workspace)throw new Error(explain(info.gated?'setup':!worker?.allowed?'model':'workspace'));
      const task=await request('',{action:'start',target:worker.target,reviewTarget:worker.target,
        workspace:scope==='draft'?'':info.workspace,...(scope==='draft'&&info.draftRecovery?{autoRecover:true}:{}),...(assigned?{wind}:{}),
        spec:{task:text,scope,criteria:[],reviewer:false,rounds:Math.min(MAX_ROUNDS,info.maxRounds),minutes:Math.min(120,info.maxMinutes)}});
      mode.id=task.id;mode.label=t('Veure la feina','View task');
      if(mode.pending===pending)clear();
      watch();
    }catch(e){if(mode.pending===pending)mode.error=e.message;}
    finally{
      mode.sending=false;mode.pending=null;paintMode(mode);

    }
  })();
  return true;
}
function inherit(key){
  const mode=chatModes.get(key)||{};
  if(!mode.enabled&&!mode.inline){chatModes.set(key,mode);switchMode(mode,'persistent');}
}
mountChat(document.getElementById('in'),'code:'+(window.gregalSession||'default'));
window.gregalPersistentChat={inherit,mount:mountChat,send:sendChat,intent:chatIntent,active:key=>!!chatModes.get(key)?.inline};
document.addEventListener('gregal:session',e=>mountChat(document.getElementById('in'),'code:'+e.detail.id));
document.addEventListener('gregal:session-closed',e=>{
  const key='code:'+e.detail.id;
  chatModes.delete(key);
  try{sessionStorage.removeItem('gregal_mode:'+key)}catch{}
});
