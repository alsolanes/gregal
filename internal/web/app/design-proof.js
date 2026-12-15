import { createSeries } from './design-compose.js';
import { paint } from './design-render.js';
import { missingDetails } from './design-text.js';

const baseFields=['eyebrow','title','subtitle','detail'];

export function copyOf(direction){
  const copies=[direction,...(direction.following||[])].map(page=>
    Object.fromEntries(baseFields.map(k=>[k,String(page[k]||'')])));
  direction.items?.forEach((value,i)=>{copies[0]['item'+i]=value;});
  return copies;
}

// Keep the entire sequence local until the user explicitly requests a proof.
// A model change, omission or altered numeric detail must not erase the draft.
export function reviewCopy(t,state,model,send,save){
  const copy=copyOf(state.cards[state.index].direction);
  const fields=Object.keys(copy[0]);
  const title=t('Revisa els textos','Review copy');
  const dlg=document.createElement('dialog');
  dlg.className='design-copy design-series design-proof';
  dlg.setAttribute('aria-label',title);
  dlg.innerHTML=`<div class="dc-top"><strong>${title}</strong><button data-close aria-label="${t('Tanca','Close')}">×</button></div>
    <div class="dc-grid">
      <div class="dc-preview">
        <canvas></canvas>
        <div class="se-nav" ${copy.length===1?'hidden':''}>
          <button data-prev aria-label="${t('Anterior','Previous')}">←</button><span></span>
          <button data-next aria-label="${t('Següent','Next')}">→</button>
        </div>
      </div>
      <div class="dc-fields">
        <div class="dc-check" hidden><button data-propose>${t('Corregeix amb IA','Proofread with AI')}</button><small></small></div>
        <nav aria-label="${t('Pàgines','Pages')}"></nav>
        <div class="dc-inputs"></div>
      </div>
    </div>
    <div class="dc-foot"><span role="status"></span>
      <button data-apply>${t('Aplica els canvis','Apply changes')}</button>
    </div>`;
  document.body.append(dlg);
  const $=sel=>dlg.querySelector(sel);
  const next=$('[data-next]'),prev=$('[data-prev]'),canvas=$('canvas'),apply=$('[data-apply]');
  const check=$('[data-propose]'),status=$('[role=status]'),nav=$('nav');
  const labels=[t('Antetítol','Eyebrow'),t('Títol','Title'),t('Subtítol','Subtitle'),t('Detalls','Details')];
  let at=state.page,request=null,original=null,frame;
  function paintPage(){
    const d=createSeries({...state.options,copy})[state.index].pages[at];
    paint(canvas,d,state.assets,Math.max(1,Math.round(Math.min(820,1040*d.width/d.height))));
    canvas.setAttribute('aria-label',d.title);
  }
  function modified(i,k){return original&&original[i][k]!==copy[i][k];}
  function refresh(){
    prev.disabled=at===0;next.disabled=at===copy.length-1;
    $('.se-nav span').textContent=(at+1)+' / '+copy.length;
    const valid=copy.every(page=>page.title.trim());
    check.disabled=!!request||!valid;apply.disabled=!!request||!valid;
    Array.from(nav.children).forEach((b,i)=>{
      b.toggleAttribute('data-changed',fields.some(k=>modified(i,k)));
      b.setAttribute('aria-pressed',String(at===i));
    });
    cancelAnimationFrame(frame);frame=requestAnimationFrame(paintPage);
  }
  function show(i){
    at=i;$('.dc-inputs').replaceChildren();
    fields.forEach((key,j)=>{
      const label=document.createElement('label');
      label.textContent=labels[j]||t('Fila ','Row ')+(j-3)+t(' · Nom | Valor',' · Name | Value');
      const input=document.createElement('textarea');
      input.value=copy[i][key];input.rows=key==='detail'?3:key==='eyebrow'?1:2;
      input.maxLength=key.startsWith('item')?Math.max(input.value.length,160):Math.max(input.value.length,600);input.required=key==='title';
      input.readOnly=!!request;input.dataset.key=key;
      input.oninput=()=>{
        copy[i][key]=input.value;
        input.setAttribute('aria-invalid',String(input.required&&!input.value.trim()));
        refresh();
      };
      label.append(input);
      const group=document.createElement('div');group.append(label);
      if(modified(i,key)){
        const before=document.createElement('div'),action=document.createElement('button');
        before.className='dc-before';
        before.append(t('Abans · ','Before · ')+original[i][key]);
        action.textContent=t('Recupera','Restore');
        action.onclick=()=>{copy[i][key]=original[i][key];show(i);};
        action.disabled=!!request;
        before.append(action);group.append(before);
      }
      $('.dc-inputs').append(group);
    });
    refresh();
  }
  if(model){
    $('.dc-check').hidden=false;
    $('.dc-check small').textContent=t('Envia només el text de les pàgines a ','Send just the page text to ')+model.provider+' / '+model.model;
  }
  check.onclick=async()=>{
    if(request)return;
    const refs=copy.flatMap((page,i)=>fields.filter(k=>page[k]?.trim()).map(k=>[i,k]));
    const slots=refs.map(([i,k])=>({text:copy[i][k],capacity:Math.min(480,copy[i][k].length),
      kind:k==='title'?'heading':k==='subtitle'?'subtitle':'detail'}));
    if(slots.some(s=>s.text.length>600)||slots.reduce((a,s)=>a+s.text.length,0)>4800){
      status.textContent=t('Hi ha massa text per al corrector. Pots editar-lo aquí.','Too much text to proofread. Edit it here.');
      return;
    }
    request=new AbortController();
    const {signal}=request;
    status.textContent=t('Revisant l’ortografia i la gramàtica…','Checking spelling and grammar…');show(at);
    try{
      const response=await send('text',{target:model.target,proofread:true,slots},signal);
      const {texts}=await response.json();
      if(signal.aborted)return;
      if(!Array.isArray(texts)||texts.length!==refs.length||texts.some(s=>typeof s!=='string'||s.length>1200))throw Error('422');
      original=copy.map(page=>({...page}));
      let changes=0,unsafe=0;
      refs.forEach(([i,k],j)=>{
        const proposed=texts[j].trim(),old=copy[i][k];
        const digits=v=>JSON.stringify(v.match(/\d+/g)||[]);
        if(digits(old)!==digits(proposed)||(k.startsWith('item')&&(old.split('|').length!==proposed.split('|').length||proposed.length>160))){unsafe++;return;}
        if(!proposed||missingDetails(old,[proposed]).length||missingDetails(proposed,[old]).length){unsafe++;return;}
        if(old!==proposed){if(!changes)at=i;changes++;copy[i][k]=proposed;}
      });
      status.textContent=(changes?changes+t(' canvis proposats. Revisa les pàgines marcades.',' proposed changes. Check the marked pages.'):
        t('Sense canvis proposats.','No changes suggested.'))+
        (unsafe?t(' S’han conservat les dades originals.',' Original details kept.'):'');
    }catch(e){
      if(!signal.aborted)status.textContent=e.message==='409'?t('El model ha canviat. Torna a obrir l’Estudi d’idees.','The model changed. Reopen the idea studio.'):
        t('No s’ha pogut completar la revisió. Pots continuar editant.','Could not finish proofreading. You can continue editing.');
    }finally{
      if(!signal.aborted){request=null;show(at);}
    }
  };
  if(copy.length>1)copy.forEach((_,i)=>{
    const b=document.createElement('button');
    b.textContent=String(i+1);b.onclick=()=>show(i);
    b.setAttribute('aria-label',t('Pàgina ','Page ')+(i+1));nav.append(b);
  });
  next.onclick=()=>show(at+1);prev.onclick=()=>show(at-1);
  apply.onclick=()=>{if(!request){save(copy,at);dlg.close();}};
  $('[data-close]').onclick=()=>dlg.close();
  dlg.onclose=()=>{request?.abort();cancelAnimationFrame(frame);dlg.remove();};
  dlg.onkeydown=e=>e.stopPropagation();
  dlg.showModal();show(at);
}
