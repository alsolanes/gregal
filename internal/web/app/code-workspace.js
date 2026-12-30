import {$,G,t,el,button,say,icon} from './code-ui.js';
import {explorer} from './code-explorer.js';
import {fileLanguage,parseSource,rawSource,snippet} from './code-model.js';
import {readProjectText,review,saveCopy,nameDraft} from './code-review.js';

// Keep buffers in memory and separate by conversation + working directory.
// Retain undo history and scroll positions when switching files, but mount
// exactly one editor. The syntax engine is loaded only on first file open.
function split(dock){
  const desk=$('workbench'),grip=el('div','cp-grip');
  grip.setAttribute('role','separator');
  grip.setAttribute('aria-orientation','vertical');
  grip.setAttribute('aria-controls','toolDockBody');
  grip.setAttribute('aria-label',t('Amplada del panell','Panel width'));
  grip.tabIndex=0;
  let dragging=false,ratio=47;
  try{ratio=Math.max(24,Math.min(80,Number(localStorage.getItem('gregal_editor_width'))||ratio))}catch{}
  function apply(value,save=false){
    ratio=Math.max(24,Math.min(80,value));
    dock.style.setProperty('--cx-width',ratio+'%');
    if(save)try{localStorage.setItem('gregal_editor_width',String(ratio))}catch{}
  }
  const metrics=()=>{
    // Reserve room for both the composer and the tool. Folding the conversation
    // list here does not change the user's saved sidebar width or preference.
    const side=$('side'),menu=$('menu');
    const preferred=parseFloat(document.documentElement.style.getPropertyValue('--side-w'))||272;
    const narrow=!dock.hidden && innerWidth>=761 && innerWidth-preferred<896;
    document.body.classList.toggle('dock-focus',narrow);
    if(menu&&side) menu.setAttribute('aria-expanded',String(!narrow&&!side.classList.contains('closed')));
    const r=desk.getBoundingClientRect();
    const relative=w=>Math.round(100*w/Math.max(1,r.width));
    grip.setAttribute('aria-valuenow',String(relative(dock.offsetWidth)));
    grip.setAttribute('aria-valuemin',String(Math.max(24,relative(345))));
    grip.setAttribute('aria-valuemax',String(Math.min(80,relative(r.width-440))));
    if(r.top>0)dock.style.setProperty('--cx-inset',Math.round(r.top)+'px');
  };
  apply(ratio);
  grip.onpointerdown=e=>{
    if(e.button!==0)return;
    e.preventDefault();dragging=true;
    grip.dataset.drag='1';grip.setPointerCapture(e.pointerId);
  };
  grip.onpointermove=e=>{
    if(!dragging)return;
    const r=desk.getBoundingClientRect();
    apply(100*(r.right-e.clientX)/Math.max(1,r.width));
  };
  grip.onlostpointercapture=()=>{dragging=false;delete grip.dataset.drag;apply(ratio,true)};
  const reset=()=>apply(47,true);
  grip.ondblclick=reset;
  grip.onkeydown=e=>{
    if(e.key==='Home')reset();
    else if(e.key==='ArrowRight'||e.key==='ArrowLeft'){
      const width=dock.getBoundingClientRect().width+(e.key==='ArrowRight'?-24:24);
      apply(100*width/Math.max(1,desk.getBoundingClientRect().width),true);
    }else return;
    e.preventDefault();
  };
  const measure=new ResizeObserver(metrics);
  measure.observe(desk);measure.observe(dock);measure.observe(document.documentElement);
  dock.prepend(grip);
}

function install(){
  const page=$('fitxersPage'),pane=$('fileView');
  if(!page||!pane||window.gregalProduct&&window.gregalProduct!=='codi')return;
  const dock=$('toolDock');
  split(dock);
  const projects=new Map();
  let active,project,view,kit,popup,version=0,selectionTick=0;
  let identity='',expanded=false,previewing=true;
  const visible=()=>G()?.viewActual()==='fitxers';
  const context=()=>JSON.stringify([window.gregalSession||'default',G()?.state?.cwd||'']);
  const root=page.querySelector('.page-inner'),head=page.querySelector('.page-head');
  const stripe=el('div','cp-stripe'),tabs=el('div','cp-tabs'),toolbar=el('div','cp-toolbar');
  const status=el('p','cp-msg'),body=el('div','cp-code'),footer=el('div','cp-footer');
  const label=el('span','cp-breadcrumb'),position=el('button','cp-position');
  const mode=el('span'),size=el('span'),dirty=el('span','cp-edited');
  const tool=(name,title,click,text)=>{const b=button(name,title,click,text);toolbar.append(b);return b};
  const goTree=button('folder',t('Explorador de fitxers','File explorer'),()=>{showTree(previewing);paintTabs()});
  const expand=button('expand',t('Amplia l’editor','Expand editor'),()=>full(!expanded));
  // Each file has two native controls (activate and close). A tablist
  // would forbid the separate close button.
  tabs.setAttribute('role','group');tabs.setAttribute('aria-label',t('Fitxers oberts','Open files'));
  stripe.append(goTree,tabs,expand);
  root.insertBefore(stripe,head);
  status.setAttribute('role','status');status.hidden=true;
  root.insertBefore(status,head);
  const files=explorer(page,{addPath:path=>addText('@'+path+' '),create:initial=>createFile(initial)});
  const announce=(message,bad)=>say(status,message,bad);
  toolbar.append(label);
  const undo=tool('undo',t('Desfés','Undo')+' · Ctrl Z',()=>view?.undo());
  const redo=tool('redo',t('Refés','Redo')+' · Ctrl Y',()=>view?.redo());
  const wrap=tool('wrap',t('Ajusta les línies','Wrap lines'),()=>{view?.wrap();sync()});
  tool('find',t('Cerca i substitueix','Find and replace')+' · Ctrl F',()=>view?.search());
  const mention=tool('send',t('Afegeix al missatge','Add to message')+' · Ctrl Enter',share);
  tool('download',t('Baixa una còpia','Download a copy'),()=>{if(active&&view)saveCopy(active.path,rawSource(active.format,view.doc().toString()))});
  const saveButton=tool('save',t('Desa','Save')+' · Ctrl S',save,t('Desa','Save'));
  saveButton.classList.add('cp-primary');
  position.type='button';position.title=t('Ves a la línia','Go to line')+' · Ctrl G';
  position.onclick=()=>view?.go();
  footer.append(mode,size,dirty,position);
  pane.replaceChildren(toolbar,body,footer);
  page.classList.add('cp-workspace');

  function sync(){
    if(!view||!active)return;
    const loc=view.selection();
    position.textContent=t('Lín. ','Ln ')+loc.line+t(' · Col. ',' · Col ')+loc.column;
    position.setAttribute('aria-label',position.title+' · '+position.textContent);
    undo.disabled=!loc.undo;redo.disabled=!loc.redo;
    wrap.setAttribute('aria-pressed',String(!!active.wrap));
    saveButton.disabled=!active.dirty||!active.revision;
    dirty.textContent=!active.revision?t('Lectura','Read only'):active.conflict?t('Canvi extern','Changed on disk'):
      active.fresh?t('Fitxer nou','New file'):active.dirty?t('Sense desar','Unsaved'):t('Desat','Saved');
    dirty.classList.toggle('cp-warning',active.conflict||active.dirty);
    const description=loc.length?t('Afegeix la selecció al missatge','Add selection to message'):t('Afegeix el fitxer al missatge','Add file to message');
    mention.setAttribute('aria-label',mention.title=description+' · Ctrl Enter');
    for(const n of tabs.querySelectorAll('.cp-tab'))n.classList.toggle('cp-dirty',!!project.tabs.find(x=>x.path===n.dataset.path)?.dirty);
  }
  function change(tab){
    if(tab!==active)return;
    cancelAnimationFrame(selectionTick);
    selectionTick=requestAnimationFrame(sync);
  }
  function addText(text){
    const input=$('in');
    if(!input||context()!==identity)return;
    const prefix=input.value;
    input.value=prefix+(prefix&&!prefix.endsWith('\n')?'\n':'')+text;
    input.dispatchEvent(new Event('input',{bubbles:true}));
    if(expanded||innerWidth<761){full(false);G().setView('agent')}
    input.focus();input.setSelectionRange(input.value.length,input.value.length);
    input.scrollTop=input.scrollHeight;
  }
  function share(){
    if(!active||!view)return;
    const sel=view.selection(true);
    if(sel.length>32000){announce(t('Selecciona com a màxim 32.000 caràcters.','Select at most 32,000 characters.'),true);return}
    if(active.dirty&&!sel.selection){
      announce(t('Desa primer el fitxer o selecciona les línies que vols enviar.','Save first or select the lines to share.'),true);return;
    }
    announce('');
    addText(snippet(active.path,sel));
  }
  function full(wide){
    expanded=wide;
    dock.classList.toggle('cp-expanded',wide);
    expand.replaceChildren(icon(wide?'smaller':'expand'));
    expand.setAttribute('aria-pressed',String(wide));
    expand.setAttribute('aria-label',expand.title=wide?t('Torna al xat','Restore chat'):t('Amplia l’editor','Expand editor'));
  }
  function showTree(show,focus=true){
    previewing=!!active&&!show;
    page.classList.toggle('cp-open',previewing);
    head.hidden=previewing;
    pane.hidden=!previewing;
    goTree.setAttribute('aria-pressed',String(!previewing));
    stripe.hidden=!active&&(!project||!project.tabs.length);
    if(previewing){if(focus)view?.focus()}
    else if(visible()){files.load();if(focus)files.focus()}
  }
  function unmount(){
    cancelAnimationFrame(selectionTick);
    view?.destroy();view=null;active=null;
    body.replaceChildren();
  }
  function paintTabs(){
    tabs.replaceChildren(...project.tabs.map(tab=>{
      const slot=el('div','cp-tab');
      const selected=tab===active&&previewing;
      const name=fileLanguage(tab.path).filename;
      slot.dataset.path=tab.path;
      const pick=button('code',tab.path,()=>switchTo(tab),name);
      pick.classList.add('cp-tab-name');
      pick.setAttribute('aria-pressed',String(selected));
      pick.setAttribute('aria-keyshortcuts','Delete');
      const close=button('close',t('Tanca','Close')+' '+name,()=>remove(tab));
      close.classList.add('cp-tab-close');
      slot.append(pick,close);slot.classList.toggle('cp-dirty',!!tab.dirty);
      return slot;
    }));
    stripe.hidden=!project.tabs.length;
    tabs.querySelector('[aria-pressed=true]')?.scrollIntoView?.({block:'nearest',inline:'nearest'});
  }
  tabs.addEventListener('keydown',e=>{
    if(e.ctrlKey||e.altKey||e.metaKey||!project)return;
    const slot=e.target.closest('.cp-tab');
    if(!slot)return;
    const slots=[...tabs.children], at=slots.indexOf(slot);
    const target={ArrowLeft:at-1,ArrowRight:at+1,Home:0,End:slots.length-1}[e.key];
    if(e.key==='Delete'){
      e.preventDefault();e.stopPropagation();
      const tab=project.tabs[at];if(!tab)return;
      const wasActive=active===tab;
      remove(tab);
      if(!wasActive&&!slot.isConnected)tabs.children[Math.min(at,tabs.children.length-1)]?.querySelector('.cp-tab-name')?.focus();
    }else if(Number.isInteger(target)){
      e.preventDefault();e.stopPropagation();
      slots[(target+slots.length)%slots.length]?.querySelector('.cp-tab-name')?.focus();
    }
  });
  function remove(tab){
    if(tab.dirty&&!confirm(t('Descartes els canvis sense desar de ','Discard unsaved changes in ')+tab.path+'?'))return;
    version++;
    const index=project.tabs.indexOf(tab);if(index<0)return;
    project.tabs.splice(index,1);
    if(active===tab){
      unmount();
      const next=project.tabs[Math.max(0,index-1)];
      if(next){switchTo(next);return}
      project.path='';
      files.mark('');announce('');
      showTree(true);
    }
    paintTabs();
  }
  function mount(tab,start,end,focus=true){
    unmount();active=tab;project.path=tab.path;
    label.textContent=label.title=tab.path;
    const f=fileLanguage(tab.path);
    mode.textContent=f.label;
    size.textContent='UTF-8'+(tab.format.bom?' BOM':'')+' · '+(tab.format.mixed?t('Mixt','Mixed'):tab.format.eol==='\r\n'?'CRLF':tab.format.eol==='\r'?'CR':'LF');
    announce('');
    files.mark(tab.path);showTree(false,false);
    view=kit.editor(body,tab,{save,mention:share,change});
    paintTabs();
    if(start)view.range(start,end||start);
    else if(focus)view.focus();
    sync();
  }
  function switchTo(tab){
    if(popup||context()!==identity)return;
    version++;
    if(tab===active){showTree(false);paintTabs()}
    else mount(tab);
    refresh();
  }
  function reload(tab,file){
    const same=active===tab;
    if(same)unmount();
    Object.assign(tab,file,{dirty:false,conflict:false,state:null,original:null});
    if(same)mount(tab,0,0,false);
  }
  async function refresh(){
    if(!active||active.fresh||!visible()||popup||document.hidden||context()!==identity)return;
    const token=version,tab=active,old=tab.revision;
    try{
      const data=await readProjectText(tab.path);
      if(token!==version||active!==tab||old!==tab.revision||popup||context()!==identity)return;
      if(data.revision===old&&(old||data.format.text===tab.format.text))return;
      if(tab.dirty){
        tab.conflict=true;sync();
        announce(t('Hi ha canvis al disc. Desa per comparar-los amb el teu text.','File changed on disk. Save to compare it with your draft.'),true);
      }else reload(tab,data);
    }catch(e){if(token===version&&active===tab)announce(e.message,true)}
  }
  function save(){
    const tab=active;
    if(popup||context()!==identity||!tab?.revision||!tab.dirty||!view||!visible())return;
    const doc=view.doc(),before=identity;
    const stillCurrent=()=>active===tab&&before===identity&&context()===identity&&view?.doc()===doc;
    popup=review(tab,doc,kit,{
      current:stillCurrent,
      saved(data){
        const same=stillCurrent();
        Object.assign(tab,data,{original:doc,conflict:false,fresh:false});
        tab.dirty=!same&&!tab.state?.doc.eq(doc);
        if(same){
          announce('');sync();
          files.load(true);
          G().refresh()?.catch?.(()=>{});
          document.dispatchEvent(new CustomEvent('gregal:project-edited'));
        }
      },
      merge(data,merged){
        reload(tab,data);
        view.replace(merged);
        announce(t('Canvis combinats. Revisa el resultat i desa’l quan estigui a punt.','Changes combined. Review the result and save when ready.'));
      },
      reload:data=>reload(tab,data),
      closed(rename){
        popup=null;sync();
        if(visible()&&active===tab){
          if(rename)createFile(tab.path,tab);
          else view?.focus();
        }
      }
    });
  }
  function connect(){
    const key=context();
    if(identity===key)return;
    version++;unmount();files.reset();announce('');
    popup?.close();
    identity=key;
    if(!projects.has(key))projects.set(key,{tabs:[],path:''});
    project=projects.get(key);
    // Keep an inactive editor only if it has unsaved changes.
    for(const [id,p] of projects)if(id!==key&&!p.tabs.some(tab=>tab.dirty))projects.delete(id);
    const last=project.tabs.find(x=>x.path===project.path);
    if(last&&kit)mount(last,0,0,false);
    else {paintTabs();showTree(true,false)}
  }
  function reserveTab(){
    if(project.tabs.length<10)return;
    const free=project.tabs.findIndex(tab=>tab!==active&&!tab.dirty);
    if(free<0)throw Error(t('Desa o tanca una pestanya abans de continuar.','Save or close a tab before continuing.'));
    project.tabs.splice(free,1);
  }
  function createFile(initial='',existing){
    if(popup||!visible())return;
    connect();
    const id=identity,token=++version;
    const dlg=nameDraft(initial,async(path,revision)=>{
      if(project.tabs.some(x=>x!==existing&&x.path===path))throw Error(t('Ja tens aquesta pestanya oberta.','This file is open already.'));
      kit??=await import('./code-editor.js');
      if(!dlg.open||token!==version||context()!==id||identity!==id)return;
      const tab=existing||{format:parseSource(''),wrap:false};
      if(!existing){reserveTab();project.tabs.push(tab)}
      Object.assign(tab,{path,revision,dirty:true,fresh:true,conflict:false,lang:null});
      mount(tab,0,0,false);
    },()=>{
      if(popup===dlg)popup=null;
      if(context()===id&&visible()&&previewing)view?.focus();
    });
    popup=dlg;
  }
  async function open(path,line,end){
    if(popup)return;
    if(!visible())G()?.setView('fitxers');
    if(!visible())return;
    connect();
    const old=project.tabs.find(tab=>tab.path===path);
    if(old){
      switchTo(old);
      if(line)view?.range(line,end||line);
      return;
    }
    const token=++version;
    announce(t('Obrint ','Opening ')+path+'…');
    try{
      const [editor,file]=await Promise.all([kit||import('./code-editor.js'),readProjectText(path)]);
      if(token!==version||context()!==identity)return;
      kit=editor;
      reserveTab();
      const tab={path,...file,dirty:false,conflict:false,wrap:false};
      project.tabs.push(tab);
      mount(tab,line,end);
    }catch(e){
      if(token!==version)return;
      announce(e.message||t('No s’ha pogut obrir el fitxer.','Could not open file.'),true);
    }
  }

  page.addEventListener('keydown',e=>{
    if((e.metaKey||e.ctrlKey)&&e.key.toLowerCase()==='p'){
      e.preventDefault();showTree(true);paintTabs();
    }
    if(e.key==='Escape'&&expanded&&!e.defaultPrevented)full(false);
    if(e.target.closest('.cm-editor')||e.ctrlKey||e.metaKey||e.defaultPrevented)e.stopPropagation();
  });
  document.addEventListener('gregal:state',connect);
  document.addEventListener('gregal:idioma',()=>{
    files.localize();
    if(active)paintTabs();
  });
  window.addEventListener('beforeunload',e=>{
    if([...projects.values()].some(p=>p.tabs.some(tab=>tab.dirty))){
      e.preventDefault();e.returnValue=true;
    }
  });
  document.addEventListener('visibilitychange',()=>{if(!document.hidden)refresh()});
  window.addEventListener('focus',refresh);
  window.gregalCode={
    open,refresh,
    load(force=false){
      connect();
      if(force)refresh();
      return visible()?files.load(force):undefined;
    },
    view(name){
      if(name!=='fitxers'){
        full(false);
        if(!visible())version++;
      }else if(active)refresh();
    }
  };
  connect();
}
install();
