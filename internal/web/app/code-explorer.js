import {$,G,t,el,icon,button} from './code-ui.js';
import {fileLanguage,pathsForSearch} from './code-model.js';
const current=()=>window.gregalPanels?.files;
const msg=(root,text)=>root.replaceChildren(el('p','cp-info',text));

export function explorer(page,actions){
  const tree=$('treeBody');
  let epoch=0,searchEpoch=0,folder='',loaded=false,active='',pending;
  const open=new Set();
  const head=page.querySelector('header.page-head');
  const search=el('label','cp-filter');
  const input=el('input');input.type='search';input.autocomplete='off';input.spellcheck=false;
  const list=el('div','cp-hits');list.hidden=true;
  const banner=el('div','cp-tree-title');
  const title=el('strong'),meta=el('span'),count=el('span','cp-count');
  const refresh=$('treeRefresh'),ws=$('wsBtn');
  search.append(icon('find'),input,count);
  const fresh=button('new',t('Fitxer nou','New file'),()=>actions.create(input.value.trim()));
  fresh.classList.add('cp-create');
  banner.append(title,meta,fresh,ws,refresh);
  head.replaceChildren(banner,search);
  tree.after(list);
  const localize=()=>{
    fresh.setAttribute('aria-label',fresh.title=t('Fitxer nou','New file'));
    input.placeholder=t('Cerca per nom o ruta','Find by name or path');
    input.setAttribute('aria-label',input.placeholder);
    refresh.removeAttribute('data-i18n');
    refresh.replaceChildren(icon('reload'));
    refresh.setAttribute('aria-label',refresh.title=t('Actualitza els fitxers','Refresh files'));
  };
  localize();
  const mark=path=>{
    active=path;
    for(const n of page.querySelectorAll('.cp-entry'))n.classList.toggle('cp-selected',path!==''&&path===n.dataset.path);
  };
  function row(item,matched=false){
    const wrapper=el('div','cp-tree-node');
    const entry=el('div','cp-entry');
    const info=fileLanguage(item.path);
    entry.dataset.path=item.path;entry.classList.toggle('cp-selected',item.path===active);
    const b=button(null,item.path);b.classList.add('cp-path');
    const label=el('span','cp-label',matched?item.path:item.name);
    b.title=item.path;
    if(item.dir){
      const kids=el('div','cp-children');
      const arrow=el('span','cp-arrow');
      b.append(arrow,icon('folder'),label);
      b.classList.add('cp-dir');
      async function expand(show){
        kids.hidden=!show;
        b.setAttribute('aria-expanded',String(show));
        arrow.replaceChildren(icon(show?'down':'right'));
        if(!show){open.delete(item.path);return}
        open.add(item.path);
        if(kids.childElementCount)return;
        if(!item.children){
          const version=epoch;
          msg(kids,t('Carregant…','Loading…'));
          try{
            const data=await get(item.path);
            if(version!==epoch||data.root!==folder)return;
            item.children=data.entries||[];
          }catch{
            msg(kids,t('No es pot llegir aquesta carpeta.','Cannot read folder.'));
            return;
          }
        }
        paint(kids,item.children);
      }
      b.onclick=()=>expand(kids.hidden);
      expand(open.has(item.path));
      entry.append(b);wrapper.append(entry,kids);
    }else{
      const type=icon(info.mode?'code':'file');
      type.dataset.language=info.mode;
      b.append(type,label);
      if(item.status){
        const status=el('span','cp-git',item.status);
        if(item.status.includes('A')||item.status.includes('?'))status.classList.add('cp-added');
        b.append(status);
      }
      b.onclick=()=>current()?.view(item.path);
      const attach=button('send',t('Afegeix al missatge','Add to message')+' · '+item.path,()=>actions.addPath(item.path));
      attach.classList.add('cp-mention');
      b.ondblclick=attach.onclick;
      entry.append(b,attach);wrapper.append(entry);
    }
    return wrapper;
  }
  function paint(parent,entries,matched=false){
    if(!entries?.length){
      msg(parent,matched?t('Cap coincidència.','No matches.'):t('Carpeta buida','Empty folder'));
      return;
    }
    parent.replaceChildren(...entries.map(n=>row(n,matched)));
  }
  async function filter(){
    const token=++searchEpoch;
    const q=input.value.trim();
    list.hidden=!q;tree.hidden=!!q;count.textContent='';
    if(!q)return;
    const files=current();
    if(!files)return;
    const paths=await files.paths();
    if(token!==searchEpoch)return;
    const result=pathsForSearch(paths,q);
    count.textContent=result.total>result.paths.length?result.paths.length+' / '+result.total:String(result.total);
    paint(list,result.paths.map(path=>({path})),true);
  }
  input.addEventListener('input',filter);
  input.addEventListener('keydown',e=>{
    if(e.key==='Escape'){
      e.stopPropagation();e.preventDefault();
      input.value='';filter();
    }else if(e.key==='Enter'||e.key==='ArrowDown'){
      e.preventDefault();
      const first=(input.value.trim()?list:tree).querySelector('.cp-path');
      if(e.key==='Enter')first?.click();else first?.focus();
    }
  });
  const move=e=>{
    if(!['ArrowDown','ArrowUp','ArrowLeft','ArrowRight','Home','End'].includes(e.key))return;
    if(!e.target.matches('.cp-path'))return;
    const rows=[...e.currentTarget.querySelectorAll('.cp-path')].filter(n=>!n.closest('[hidden]'));
    const index=rows.indexOf(e.target);
    if(index<0)return;
    e.preventDefault();
    let next;
    if(e.key==='ArrowLeft'||e.key==='ArrowRight'){
      const expanded=e.target.getAttribute('aria-expanded'),right=e.key==='ArrowRight';
      if(expanded===String(!right)){e.target.click();return}
      next=right?rows[index+1]:e.target.closest('.cp-children')?.parentElement.querySelector('.cp-path');
    }else next=e.key==='Home'?rows[0]:e.key==='End'?rows.at(-1):rows[index+(e.key==='ArrowUp'?-1:1)];
    (next||input).focus();
  };
  tree.addEventListener('keydown',move);list.addEventListener('keydown',move);
  async function get(path=''){
    const r=await G().api('/api/tree?depth=1&path='+encodeURIComponent(path));
    if(!r.ok)throw Error('tree');
    return await r.json();
  }
  function reset(){
    epoch++;searchEpoch++;folder='';loaded=false;pending=null;
    open.clear();input.value='';list.hidden=true;tree.hidden=false;count.textContent='';
    list.replaceChildren();tree.replaceChildren();title.textContent='';meta.textContent='';
    if(current())current().cache=null;
  }
  async function load(force=false){
    if(loaded&&!force||pending)return pending;
    const version=++epoch;
    if(!loaded)msg(tree,t('Carregant…','Loading…'));
    pending=(async()=>{
      try{
        const data=await get();
        if(version!==epoch)return;
        if(folder&&folder!==data.root)open.clear();
        folder=data.root;
        title.textContent=data.project||folder.split(/[\\/]/).pop();title.title=folder;
        meta.textContent=data.truncated?t('Vista parcial','Partial list'):'';
        paint(tree,data.entries);
        loaded=true;
        if(input.value.trim())filter();
      }catch{if(version===epoch)msg(tree,t('No s’ha pogut obrir la carpeta.','Could not open folder.'))}
      finally{if(version===epoch)pending=null}
    })();
    return pending;
  }
  return {load,mark,reset,focus(){input.focus();input.select()},localize};
}
