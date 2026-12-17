import { compareVersions, spans } from './docs-diff.js';

const el=(tag,cls,label)=>{
  const n=document.createElement(tag);if(cls)n.className=cls;
  if(label!=null)n.textContent=label;
  return n;
};
const button=(label,cls,fn)=>{
  const b=el('button',cls,label);b.type='button';b.onclick=fn;return b;
};
const fold=value=>String(value||'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
const clock=(time,t)=>new Date(time).toLocaleString(t('ca-ES','en-GB'),{
  day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'
});
function highlighted(was,now,t){
  const pair=el('div','gvc-pair'),a=el('div','gvc-was'),b=el('div','gvc-now');
  a.setAttribute('data-prefix',t('Abans','Before'));
  b.setAttribute('data-prefix',t('Ara','Now'));
  for(const part of spans(was,now)){
    if(part.op==='same'){a.append(part.text);b.append(part.text);}
    else if(part.op==='old')a.append(el('del','',part.text));
    else b.append(el('ins','',part.text));
  }
  for(const n of [a,b])if(!n.hasChildNodes())n.append(el('span','gvc-muted','—'));
  pair.append(a,b);
  return pair;
}

// Compare server snapshots locally. Recovery sends only block and cell
// identifiers, and first saves a recovery point at the selected version.
export async function compareDialog({api,revision,t,flush,signal,reopen}){
  if(signal.aborted||document.querySelector('.gd-compare[open]'))return;
  const dialog=el('dialog','gd-compare');
  const title=t('Compara versions','Compare versions');
  dialog.setAttribute('aria-label',title);
  const header=el('header'),hgroup=el('div'),tools=el('div','gvc-controls');
  const search=el('input');search.type='search';search.placeholder=t('Cerca als canvis','Search changes');
  search.setAttribute('aria-label',search.placeholder);
  const select=el('select');select.setAttribute('aria-label',t('Filtra els canvis','Filter changes'));
  const close=button('×','gvc-close',()=>dialog.close());
  close.setAttribute('aria-label',t('Tanca la comparació','Close comparison'));
  const subtitle=el('small','gvc-muted');
  hgroup.append(el('h2','',title),subtitle);header.append(hgroup,close);
  const stats=el('div','gvc-stats');
  tools.append(stats,select,search);
  const labels=el('div','gvc-labels');
  const list=el('div','gvc-list');
  list.tabIndex=0;
  list.setAttribute('role','region');list.setAttribute('aria-label',t('Diferències','Differences'));
  const bottom=el('footer'),message=el('p','gvc-message');
  message.setAttribute('role','status');
  const actions=el('div','gvc-buttons');
  const update=button(t('Actualitza','Refresh'),'gvc-refresh',()=>load());
  const copy=button(t('Recupera','Recover'),'gvc-primary',()=>commit());
  bottom.append(message,actions);actions.append(update,copy);
  dialog.append(header,tools,labels,list,bottom);
  const kinds={
    all:t('Tots els canvis','All changes'),
    edited:t('Modificats','Changed'),added:t('Afegits','Added'),removed:t('Suprimits','Removed'),calculated:t('Recalculats','Recalculated')
  };
  const selection=new Set();
  let current,diff,locked=false,writing=false,feedback='',visible=[],page=0,frame=0;
  const lock=busy=>{
    locked=busy;
    dialog.setAttribute('aria-busy',String(busy));
    for(const n of [select,search,update])n.disabled=busy;
    close.disabled=writing;
    list.inert=busy;
    status();
  };
  function status(){
    const n=selection.size;
    copy.disabled=!n||locked;
    copy.textContent=t('Recupera','Recover')+(n?' · '+n:'');
    message.classList.toggle('is-error',!!feedback&&!locked);
    message.textContent=feedback||(
      n?t('Primer es desarà una versió del contingut actual.','The current version will be saved first.'):
      t('Tria blocs, diapositives o cel·les per recuperar-los.','Select blocks, slides or cells to recover.'));
  }
  function card(row){
    const wrapper=el('article');
    const caption=el(row.part?'label':'div','gvc-caption');
    wrapper.dataset.kind=row.kind;
    if(row.part){
      const check=el('input');check.type='checkbox';
      check.setAttribute('aria-label',t('Recupera ','Recover ')+row.label);
      check.checked=selection.has(row);
      wrapper.classList.toggle('is-picked',check.checked);
      check.onchange=()=>{
        feedback='';
        if(check.checked&&selection.size>=256){
          check.checked=false;feedback=t('Recupera fins a 256 canvis alhora.','Recover up to 256 changes at a time.');
        }
        if(check.checked)selection.add(row);else selection.delete(row);
        wrapper.classList.toggle('is-picked',check.checked);
        status();
      };
      caption.append(check);
    }
    caption.append(el('strong','',row.label),el('small','gvc-tag',kinds[row.kind]));
    wrapper.append(caption,highlighted(row.from,row.to,t));
    if(row.clipped||row.reason){
      const extra=row.reason||t('Es mostra un fragment.','Showing an excerpt.')+(row.part?t(' Es recuperarà el contingut complet.',' The entire item will be recovered.'):'');
      wrapper.append(el('p','gvc-aside',extra));
    }
    return wrapper;
  }
  function more(){
    list.querySelector('.gvc-more')?.remove();
    const chunk=visible.slice(page,page+40);
    page+=chunk.length;
    const batch=document.createDocumentFragment();
    for(const row of chunk)batch.append(card(row));
    if(page<visible.length)batch.append(button(t('Mostra’n més','Show more')+' · '+(visible.length-page),'gvc-more',more));
    list.append(batch);
  }
  function refresh(){
    frame=0;if(!diff||locked)return;
    const target=select.value||'all',needle=fold(search.value.trim());
    visible=diff.items.filter(row=>(target==='all'||target===row.kind)&&(!needle||[row.label,row.from,row.to].some(x=>fold(x).includes(needle))));
    list.replaceChildren();page=0;
    stats.textContent=visible.length+(visible.length===diff.total?'':' / '+diff.total)+' '+t('canvis','changes');
    if(diff.truncated)list.append(el('p','gvc-aside',t('Comparació limitada als primers 6.000 canvis.','Comparison is limited to the first 6,000 changes.')));
    if(!visible.length)list.append(el('p','gvc-empty',diff.total?t('Cap canvi coincideix amb la cerca.','No changes match your search.'):t('Les dues versions tenen el mateix contingut.','Both versions have the same content.')));
    else more();
    list.scrollTop=0;status();
  }
  async function load(){
    if(locked)return;
    feedback=t('Carregant les versions…','Loading versions…');lock(true);
    try{
      if(!await flush())throw Error(t('Desa primer els canvis pendents.','Save pending changes first.'));
      if(signal.aborted||!dialog.open)return;
      const [was,now]=await Promise.all([api('/versions?version='+encodeURIComponent(revision.id)),api('')]);
      if(signal.aborted||!dialog.open)return;
      diff=compareVersions(was,now,t);
      current=now;selection.clear();
      subtitle.textContent=now.title;
      const left=el('div'),right=el('div');
      left.append(el('strong','',revision.label),el('small','gvc-muted','v'+was.version+' · '+clock(revision.at,t)));
      right.append(el('strong','',t('Versió actual','Current version')),el('small','gvc-muted','v'+now.version+' · '+clock(now.updated,t)));
      labels.replaceChildren(left,right);
      select.replaceChildren();
      for(const [id,label] of Object.entries(kinds)){
        const count=id==='all'?diff.total:diff.counts[id];
        if(count||id==='all')select.append(new Option(label+' · '+count,id));
      }
      feedback='';lock(false);refresh();
    }catch(err){
      feedback=err.message;lock(false);
    }
  }
  async function commit(){
    if(!selection.size||locked)return;
    const n=selection.size;
    const query=t('Recuperes només els canvis seleccionats','Recover only the selected items')+' ('+n+')? '+
      t('Es desarà una versió abans de continuar.','A recovery point will be saved first.');
    if(!await (globalThis.gregalConfirm||confirm)(query))return;
    writing=true;feedback=t('Recuperant els canvis…','Recovering changes…');lock(true);
    try{
      if(!await flush())throw Error(t('Desa primer els canvis pendents.','Save pending changes first.'));
      if(signal.aborted)return;
      const base_version=current.version;
      await api('/versions',{base_version,label:t('Abans de recuperar fragments','Before partial recovery')+' · v'+base_version});
      if(signal.aborted)return;
      await api('/recover',{version:revision.id,base_version,parts:[...selection].map(item=>item.part)});
      if(signal.aborted)return;
      dialog.close();reopen();
    }catch(err){
      feedback=err.message;
    }finally{
      writing=false;lock(false);
    }
  }
  select.onchange=refresh;
  search.oninput=()=>{if(!frame)frame=requestAnimationFrame(refresh)};
  dialog.addEventListener('keydown',e=>e.stopPropagation());
  dialog.addEventListener('cancel',e=>{if(writing)e.preventDefault()});
  const stop=()=>dialog.close();
  signal.addEventListener('abort',stop,{once:true});
  dialog.addEventListener('close',()=>{
    signal.removeEventListener('abort',stop);
    cancelAnimationFrame(frame);dialog.remove();
  },{once:true});
  document.body.append(dialog);
  dialog.showModal();
  await load();
}
