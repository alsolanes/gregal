import {G,t,el,button,say} from './code-ui.js';
import {fileLanguage,rawSource,parseSource} from './code-model.js';

const endpoint=path=>'/api/file?editor=1&path='+encodeURIComponent(path);
export async function readProjectText(path){
  const r=await G().api(endpoint(path),{cache:'no-store'});
  if(!r.ok)throw Error(r.status===404?t('El fitxer ja no existeix.','File no longer exists.'):t('No es pot llegir aquest fitxer.','Unable to read this file.'));
  const data=await r.json();
  if(data.binary)throw Error(t('És un fitxer binari.','This is a binary file.'));
  if(data.too_big)throw Error(t('El fitxer supera els 2 MiB.','File exceeds 2 MiB.'));
  return {format:parseSource(data.content),revision:data.revision||''};
}

// Check name availability without reserving or writing a path. The
// server revalidates the workspace and publishes exclusively on confirm.
export function nameDraft(initial,accept,closed){
  const dlg=el('dialog','cp-review cp-new');
  const top=el('div','cp-review-title'),heading=el('h2','',t('Fitxer nou','New file'));
  heading.id='cpNewHeading';dlg.setAttribute('aria-labelledby',heading.id);
  top.append(heading,button('close',t('Tanca','Close'),()=>dlg.close()));
  const form=el('form'),label=el('label','',t('Ruta dins del projecte','Path in this project'));
  const input=el('input');input.type='text';input.value=initial;
  input.placeholder='src/notes.md';input.maxLength=1024;input.required=true;
  input.spellcheck=false;input.autocomplete='off';
  label.append(input);
  const help=el('p','',t('Tria una carpeta existent. El fitxer es crearà quan revisis i confirmis el desament.',
    'Use an existing folder. The file will be created after you review and confirm the save.'));
  const note=el('p','cp-msg');note.hidden=true;note.setAttribute('role','alert');
  const foot=el('div','cp-review-actions'),action=t('Obre l’esborrany','Open draft');
  const start=button('new',action,null,action);start.classList.add('cp-primary');start.type='submit';
  foot.append(start);form.append(label,help,note,foot);dlg.append(top,form);
  dlg.onkeydown=e=>e.stopPropagation();
  dlg.onclose=()=>{dlg.remove();closed()};
  form.onsubmit=async e=>{
    e.preventDefault();if(start.disabled)return;
    const path=input.value.trim().replaceAll('\\','/');
    if(!path||path.startsWith('/')||path.split('/').some(x=>!x||x==='..'||x==='.')){
      say(note,t('Escriu una ruta relativa.','Enter a relative path.'),true);return;
    }
    input.disabled=start.disabled=true;
    try{
      const r=await G().api(endpoint(path)+'&draft=1',{cache:'no-store'});
      if(!r.ok)throw Error(r.status===409?t('Aquest nom ja existeix. Tria’n un altre.','That name exists. Choose a different one.'):
        r.status===404?t('La carpeta no existeix.','The folder does not exist.'):t('No es permet aquesta ruta.','That path is not allowed.'));
      const data=await r.json();
      if(!data.draft)throw Error(t('Cal actualitzar el servidor.','Update your server first.'));
      if(dlg.open)await accept(path,data.draft);
      dlg.close();
    }catch(err){
      input.disabled=start.disabled=false;
      say(note,err.message||t('No s’ha pogut obrir.','Unable to open.'),true);
      if(dlg.open)input.focus();
    }
  };
  document.body.append(dlg);dlg.showModal();input.focus();input.select();return dlg;
}

export function saveCopy(path,text){
  const link=el('a');
  link.href=URL.createObjectURL(new Blob([text],{type:'text/plain;charset=utf-8'}));
  link.download=fileLanguage(path).filename;
  link.rel='noopener';
  link.click();
  setTimeout(()=>URL.revokeObjectURL(link.href),30000);
}

// Changes are local until an explicit decision on a read-only comparison.
// The server also checks the exact file revision at commit time.
export function review(tab,doc,kit,actions){
  const dlg=el('dialog','cp-review');
  dlg.setAttribute('aria-labelledby','cpQuestion');
  const top=el('div','cp-review-title'),text=el('div'),heading=el('h2','',t('Revisa els canvis','Review changes'));
  heading.id='cpQuestion';
  if(tab.fresh)heading.textContent=t('Revisa el fitxer nou','Review new file');
  const sub=el('div','cp-caption',tab.path);
  text.append(heading,sub);
  const close=button('close',t('Tanca','Close'),()=>dlg.close());
  top.append(text,close);
  const note=el('p','cp-msg');note.setAttribute('role','status');
  const diff=el('div','cp-diff');
  const foot=el('div','cp-review-actions');
  const cancel=button(null,t('Torna a editar','Back to editing'),()=>dlg.close(),t('Torna a editar','Back to editing'));
  cancel.classList.add('cp-subtle');
  const next=doc.toString();
  const raw=rawSource(tab.format,next);
  const copy=button('download',t('Baixa una còpia','Download copy'),()=>saveCopy(tab.path,raw));
  const ok=button('check',t('Confirma i desa','Confirm save'),commit,t('Confirma i desa','Confirm save'));
  ok.classList.add('cp-primary');
  if(tab.fresh)foot.append(button('file',t('Canvia la ruta','Change path'),()=>dlg.close('rename'),t('Canvia la ruta','Change path')));
  foot.append(copy,cancel,ok);dlg.append(top,note,diff,foot);
  let busy=false,preview;
  const showDiff=(original)=>{
    preview?.destroy();
    preview=kit.comparison(diff,tab.path,original,doc);
    const n=preview.count;
    sub.textContent=tab.path+'  ·  '+n+' '+(n===1?t('canvi','change'):t('canvis','changes'));
  };
  const working=value=>{
    busy=value;
    for(const ctrl of dlg.querySelectorAll('button:not(.cm-button)'))ctrl.disabled=value;
  };
  dlg.oncancel=e=>{if(busy)e.preventDefault()};
  dlg.onkeydown=e=>e.stopPropagation();
  dlg.onclose=()=>{preview?.destroy();dlg.remove();actions.closed(dlg.returnValue==='rename')};
  document.body.append(dlg);dlg.showModal();
  showDiff(tab.original);
  if(new TextEncoder().encode(raw).length>2*1024*1024){
    ok.disabled=true;
    say(note,t('Supera els 2 MiB. Pots baixar una còpia.','Over 2 MiB. You can download a copy.'),true);
  }else if(tab.conflict)conflict();
  else say(note,tab.format.mixed?t('El fitxer combina diversos tipus de salt de línia.','This file has mixed line endings.'):'');
  async function conflict(){
    if(!actions.current())return;
    if(tab.fresh){
      ok.hidden=true;
      heading.textContent=t('No s’ha creat el fitxer','File was not created');
      say(note,t('La ruta ja està ocupada o ha canviat el projecte. Tria una altra ruta per a l’esborrany.',
        'The path is taken or the project changed. Choose a different path for this draft.'),true);
      return;
    }
    heading.textContent=t('El fitxer ha canviat al disc','File changed on disk');
    say(note,t('El teu esborrany continua obert. Comparant les versions…','Your draft is safe. Comparing versions…'),true);
    working(true);ok.hidden=true;
    try{
      const latest=await readProjectText(tab.path);
      if(!actions.current()||!dlg.open)return;
      if(latest.revision===tab.revision){
        tab.conflict=false;ok.hidden=false;heading.textContent=t('Revisa els canvis','Review changes');
        say(note,'');return;
      }
      if(raw===rawSource(latest.format,latest.format.text)&&latest.revision){
        actions.saved(latest);dlg.close();return;
      }
      showDiff(latest.format.text);
      say(note,t('En vermell, la versió del disc. En verd, el teu esborrany. Baixa’n una còpia abans de carregar el fitxer nou si vols conservar les dues versions.',
        'Red is the current file. Green is your draft. Download a copy before opening the new file to keep both versions.'),true);
      const reload=button('reload',t('Carrega la versió del disc','Use disk version'),()=>{
        if(!actions.current())return;
        if(!confirm(t('Descartes el teu esborrany i obres la versió del disc?','Discard your draft and load the disk version?')))return;
        actions.reload(latest);dlg.close();
      },t('Carrega del disc','Load from disk'));
      foot.append(reload);
      const merged=latest.revision?kit.mergeSeparate(tab.format.text,next,latest.format.text):null;
      if(merged!==null&&merged!==latest.format.text){
        say(note,t('Els canvis són en línies diferents. Pots combinar-los en un esborrany i revisar-lo abans de desar.','The edits are on different lines. Combine them in a draft and review it before saving.'));
        const label=t('Combina els canvis','Merge changes');
        const combine=button(null,label,()=>{
          if(!actions.current())return;
          actions.merge(latest,merged);dlg.close();
        },label);
        combine.classList.add('cp-primary');
        foot.append(combine);
      }
    }catch(e){say(note,e.message,true)}
    finally{working(false)}
  }
  async function commit(){
    if(busy||!actions.current()||!tab.revision)return;
    const expected=tab.revision;
    working(true);say(note,t('Desant…','Saving…'));
    try{
      const response=await G().api(endpoint(tab.path),{method:'PUT',body:raw,headers:{
        'Content-Type':'text/plain; charset=UTF-8',
        ...(tab.fresh?{'If-None-Match':'*','X-Gregal-Confirm':'create','X-Gregal-Draft':expected}:
          {'If-Match':'"'+expected+'"','X-Gregal-Confirm':'save'})
      }});
      if(response.status===412){
        tab.conflict=true;
        await conflict();
        return;
      }
      if(!response.ok){
        say(note,response.status===403?t('Ara el fitxer és de només lectura.','This file is now read only.'):
          t('No s’ha pogut desar. Conserves l’esborrany.','Save failed. The draft is still open.'),true);
        return;
      }
      const result=await response.json();
      if(!result.revision)throw Error();
      actions.saved({format:parseSource(raw),revision:result.revision});
      dlg.close();
    }catch{
      say(note,t('No hi ha confirmació del servidor. Torna-ho a provar.','The server has not confirmed the save. Try again.'),true);
    }finally{working(false)}
  }
  return dlg;
}
