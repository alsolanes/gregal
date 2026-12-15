import { clamp, LIMITS } from './design-model.js';
import { paint } from './design-render.js';

export function textSlots(doc) {
  const layers=doc.layers.filter(l=>l.kind==='text'&&!l.locked&&!l.hidden).sort((a,b)=>a.y-b.y||a.x-b.x);
  const max=Math.max(0,...layers.map(l=>l.size));
  return layers.map(l=>({
    id:l.id,
    text:l.text,
    kind:l.size===max?'heading':l.size>=max*.4?'subtitle':'detail',
    capacity:clamp(Math.round(l.w/(l.size*.54))*Math.max(1,Math.floor(l.h/(l.size*l.leading))),1,480),
  }));
}

export function textChanges(doc,slots,values) {
  let changed=false;
  const byId=new Map(slots.map((s,i)=>[s.id,values[i]]));
  const layers=doc.layers.map(l=>{
    if(l.hidden||l.locked||l.kind!=='text'||!byId.has(l.id))return l;
    const updated=byId.get(l.id);
    if(typeof updated!=='string'||updated.length>LIMITS.text||updated===l.text)return l;
    changed=true;
    return {...l,text:updated};
  });
  if(!changed)return doc;
  const normalized=s=>s.trim().replace(/\s+/gu,' ').toLocaleLowerCase();
  const heading=slots.find(s=>s.kind==='heading'&&normalized(s.text)===normalized(doc.title));
  const next=heading&&layers.find(l=>l.id===heading.id)?.text.trim().replace(/\s+/gu,' ');
  const title=next!==undefined&&next.length<=100?next:doc.title;
  return {...doc,title,layers};
}

// Preserve one unambiguous heading explicitly supplied by the author.
// Leave instructions with multiple alternatives under manual review.
export function respectBrief(brief,slots,proposed) {
  const titles=[...brief.matchAll(/(?:^|[\n.;!?])\s*(?:(?:el\s+)?t[ií]tol(?:\s+exacte)?(?:\s+(?:és|es|ha de ser))?|(?:the\s+)?(?:exact\s+)?title(?:\s+(?:is|should be|must be))?|(?:el\s+)?título(?:\s+(?:es|debe ser))?)\s*[:=]?\s*(?:«([^»\n]{1,160})»|“([^”\n]{1,160})”|"([^"\n]{1,160})")(?=\s*(?:[.,;!?\n]|$))/giu)];
  if(titles.length!==1)return proposed;
  const title=(titles[0][1]||titles[0][2]||titles[0][3]).trim();
  const headings=slots.flatMap((s,i)=>s.kind==='heading'?[i]:[]);
  if(!title||headings.length!==1)return proposed;
  return proposed.map((s,i)=>i===headings[0]?title:s);
}

// Flag specific details for review without inventing copy. Dates and
// times may change punctuation or acquire a leading zero.
export function missingDetails(brief,values) {
  const tokens=s=>(s.toLocaleLowerCase().match(/https?:\/\/[^\s,;!?]+|[\p{L}\d._%+-]+@[\p{L}\d.-]+\.\p{L}{2,}|\d+|places limitades|plazas limitadas|limited (?:seats|places|availability)|entrada (?:gratuïta|lliure|libre)|free entry/gu)||[])
    .map(value=>value.replace(/\.$/,'').replace(/^0+(?=\d)/,''));
  const output=new Set(tokens(values.join(' ')));
  return [...new Set(tokens(brief).filter(value=>!output.has(value)))].slice(0,6);
}

// In a replacement request, the old price or date isn't a missing fact.
// Only narrow the edit for a single, fully specified layer when the model
// confirms the replacement. Duplicate prices need the surrounding context.
export function reviewTextEdit(brief,slots,proposed) {
  const copy=respectBrief(brief,slots,proposed);
  const keep={copy,check:brief};
  if(!/\b(?:canvia|substitueix|actualitza|cambia|sustituye|actualiza|change|replace|update)\b/iu.test(brief))return keep;
  const pairs=[...brief.matchAll(/[«“"]([^»”"\n]{1,600})[»”"]\s+(?:per|a|por|con|with|to)\s+[«“"]([^»”"\n]{1,600})[»”"]/giu),
    ...brief.matchAll(/\b(?:de|from)\s+(\d{1,8}(?:[.,:]\d+)?(?:\s?[€$%£h])?)\s+(?:a|per|por|to)\s+(\d{1,8}(?:[.,:]\d+)?(?:\s?[€$%£h])?)(?=\s|[.,;!?](?!\d)|$)/giu)];
  if(pairs.length!==1)return keep;
  const [match,old,next]=pairs[0],at=pairs[0].index;
  const indices=slots.flatMap((s,i)=>s.text===old?[i]:[]);
  if(indices.length!==1||old===next||copy[indices[0]]!==next)return keep;
  const head=brief.slice(0,at),tail=brief.slice(at+match.length);
  const single=/(?:^|\s)(?:només|sols|solo|sólo|únicamente|only|just)\s/iu.test(brief)
    &&/^\s*[.!]?\s*(?:(?:conserva|mantén|deixa|la resta|el resto|keep|leave|preserve|everything else)\s+[^.!?]*)?[.!]?\s*$/iu.test(tail);
  return {copy:single?slots.map((s,i)=>i===indices[0]?next:s.text):copy,check:head+next+tail};
}

export function editTexts(doc,assets,t,apply) {
  const slots=textSlots(doc);
  if(!slots.length)return;
  const modal=document.createElement('dialog');
  modal.className='design-copy';
  const title=t('Adapta els textos','Adapt the text');
  modal.setAttribute('aria-label',title);
  modal.innerHTML=`<div class="dc-top"><strong>${title}</strong>
    <button data-close aria-label="${t('Tanca','Close')}">×</button></div>
    <div class="dc-grid">
      <div class="dc-preview"><canvas></canvas></div>
      <div class="dc-fields">
        <div class="dc-brief">
          <label>${t('Què vols anunciar o canviar?','What are you announcing or changing?')}
            <textarea rows="3" maxlength="1600" placeholder="${t('Ex. Taller de fotografia al port de Roses, 6 de maig a les 10 h. Places limitades.','E.g. Photography workshop at the marina, May 6 at 10 am. Limited places.')}"></textarea>
          </label>
          <p data-target></p>
          <button data-propose disabled>${window.gregalIcon?.('sparkles')||''}<span></span></button>
        </div>
        <div class="dc-head">
          <div class="dc-tabs"><button data-all></button><button data-changes></button></div>
          <button data-original>${t('Restaura','Reset all')}</button>
        </div>
        <div class="dc-inputs"></div>
      </div>
    </div>
    <div class="dc-foot"><span role="status"></span>
      <button data-apply>${t('Aplica els canvis','Apply changes')}</button>
    </div>`;
  document.body.append(modal);
  const $=sel=>modal.querySelector(sel);
  const info=$('[role=status]'), brief=$('.dc-brief textarea');
  const controls=[], canvas=$('canvas'), generate=$('[data-propose]');
  const all=$('[data-all]'),changes=$('[data-changes]');
  let filtered=false,check=null;
  all.textContent=t('Tots','All')+' · '+slots.length;
  all.onclick=()=>{filtered=false;preview();};
  changes.onclick=()=>{filtered=true;preview();};
  const names={heading:t('Títol','Title'),subtitle:t('Subtítol','Subtitle'),detail:t('Detall','Detail')};
  const preview=()=>{
    const size=Math.round(Math.min(630,840*doc.width/doc.height));
    const values=controls.map(input=>input.value);
    const updated=textChanges(doc,slots,values);
    const count=values.filter((value,i)=>value!==slots[i].text).length;
    if(!count)filtered=false;
    changes.disabled=!count;
    changes.textContent=t('Canvis','Changes')+' · '+count;
    changes.setAttribute('aria-pressed',String(filtered));
    all.setAttribute('aria-pressed',String(!filtered));
    controls.forEach((c,i)=>{
      const row=c.closest('.dc-row'),modified=values[i]!==slots[i].text;
      row.hidden=filtered&&!modified&&document.activeElement!==c;
      row.querySelector('.dc-before').hidden=!modified;
      row.querySelector('button').disabled=!!pending;
    });
    if(check!==null&&!pending){
      const review=missingDetails(check,values);
      info.textContent=review.length?t('Revisa si hi falten aquestes dades · ','Check for missing details · ')+review.join(' · '):
        count?t('Revisa els canvis abans d’aplicar-los.','Review changes before applying.'):t('Els textos coincideixen amb els originals.','All text matches the original.');
    }
    paint(canvas,updated,assets,size);
    $('[data-apply]').disabled=!!pending||updated===doc;
    return updated;
  };
  let target='', pending=null;
  const init=new AbortController();
  const refresh=()=>{
    generate.disabled=!target||(!pending&&!brief.value.trim());
    generate.querySelector('span').textContent=pending?t('Atura','Stop'):t('Proposa els textos','Suggest text');
    brief.disabled=!!pending;
    controls.forEach(el=>{el.disabled=!!pending;});
    $('[data-original]').disabled=!!pending;
    preview();
  };
  const setValues=values=>{controls.forEach((c,i)=>{c.value=values[i];});preview();};
  slots.forEach((s,i)=>{
    const label=document.createElement('label');
    label.textContent=String(i+1).padStart(2,'0')+'  ·  '+names[s.kind];
    const input=document.createElement('textarea');
    input.rows=clamp(s.text.split('\n').length,1,4);
    input.value=s.text;input.maxLength=LIMITS.text;
    input.addEventListener('input',preview);
    const row=document.createElement('div'),before=document.createElement('div'),restore=document.createElement('button');
    row.className='dc-row';before.className='dc-before';
    restore.textContent=t('Recupera','Restore');
    restore.setAttribute('aria-label',restore.textContent+' · '+label.textContent);
    restore.onclick=()=>{
      input.value=s.text;preview();
      (row.hidden?changes:input).focus();
    };
    before.append(t('Abans · ','Before · ')+s.text,restore);
    controls.push(input);label.append(input);row.append(label,before);$('.dc-inputs').append(row);
  });
  $('[data-close]').onclick=()=>modal.close();
  $('[data-original]').onclick=()=>{check=null;setValues(slots.map(s=>s.text));info.textContent='';};
  $('[data-apply]').onclick=()=>{const d=preview();modal.close();apply(d);};
  modal.onclose=()=>{init.abort();pending?.abort();modal.remove();};
  brief.oninput=()=>{check=null;info.textContent='';generate.disabled=!target||!brief.value.trim();};
  async function connect(){
    try{
      if(slots.length>32)throw Error('limit');
      const r=await window.gregal.api('/api/design/text',{signal:init.signal});
      if(!r.ok)throw Error('connection');
      const model=await r.json();
      target=model.target;
      $('[data-target]').textContent=t('En demanar una proposta s’envien la descripció i els textos a ','Suggestions send the brief and text to ')+model.provider+' / '+model.model+'.';
      refresh();
    }catch{
      $('[data-target]').textContent=slots.length>32?t('Les propostes admeten fins a 32 textos.','Suggestions support up to 32 text fields.'):
        t('Pots editar els textos a mà. Configura un model de conversa per rebre propostes.','Edit text manually or configure a chat model for suggestions.');
    }
  }
  generate.onclick=async()=>{
    if(pending){pending.abort();return;}
    if(!target||!brief.value.trim())return;
    check=null;
    const current=slots.map(({kind,capacity},i)=>({kind,capacity,text:controls[i].value}));
    if(current.some(l=>l.text.length>600)||current.reduce((n,l)=>n+l.text.length,0)>4800){
      info.textContent=t('Prepara textos més curts per demanar una proposta.','Shorten the text to request suggestions.');return;
    }
    pending=new AbortController();
    info.textContent=t('Preparant la proposta…','Preparing a suggestion…');refresh();
    try{
      const r=await window.gregal.api('/api/design/text',{
        method:'POST',signal:pending.signal,headers:{'Content-Type':'application/json'},
        body:JSON.stringify({target,brief:brief.value.trim(),slots:current}),
      });
      if(!r.ok){
        if(r.status===409)target='';
        info.textContent=(await r.text()).slice(0,200);return;
      }
      const {texts}=await r.json();
      if(!Array.isArray(texts)||texts.length!==slots.length||texts.some(s=>typeof s!=='string'||s.length>LIMITS.text))throw Error('invalid');
      const edit=reviewTextEdit(brief.value,current,texts);
      check=edit.check;
      filtered=true;
      setValues(edit.copy);
      $('.dc-head').scrollIntoView({block:'start'});
    }catch{
      info.textContent=pending.signal.aborted?t('Proposta aturada.','Suggestion stopped.'):t('No s’ha pogut obtenir una proposta.','Could not get a suggestion.');
    }finally{pending=null;refresh();}
  };
  modal.showModal();refresh();connect();brief.focus();
}
