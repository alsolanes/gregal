  import { choosePoster, draftParts } from './draft-poster.js';
  const t=(ca,en)=>document.documentElement.lang==='ca'?ca:en;

  // Surface literal additions separately from the copy. This is a review
  // hint, not a verdict on either the user's facts or the model's answer.
  export function extraDetails(request,text){
    const tokens=s=>s.match(/https?:\/\/[^\s,;!?]+|[\p{L}\d._%+-]+@[\p{L}\d.-]+\.\p{L}{2,}|\d+(?:[.,:]\d+)*|\b(?:dilluns|dimarts|dimecres|dijous|divendres|dissabte|diumenge|gener|febrer|març|abril|maig|juny|juliol|agost|setembre|octubre|novembre|desembre|monday|tuesday|wednesday|thursday|friday|saturday|sunday|january|february|april|june|july|august|september|october|november|december|lunes|martes|miércoles|jueves|viernes|sábado|domingo|enero|febrero|marzo|mayo|junio|julio|agosto|septiembre|octubre|noviembre|diciembre|places limitades|plazas limitadas|limited seats|limited places|entrada gratuïta|entrada lliure|entrada libre|free entry)\b/giu)||[];
    const key=s=>/^\d/u.test(s)?s.replace(/^0+(?=\d)/,'').replace(/[,.:]/gu,':').replace(/:00$/u,''):s.toLowerCase().replace(/\.$/u,'');
    const known=new Set(tokens(request).map(key));
    const extra=[];
    for(const term of tokens(text)){
      const k=key(term);
      if(known.has(k))continue;
      extra.push(term);known.add(k);if(extra.length===6)break;
    }
    return extra;
  }

  export function draftSource(history,i){
    const source=[];
    while(i>0&&history[i].kind==='draft'&&history[i-1].from==='user'&&source.length<5){
      source.unshift(history[i-1].text.replace(/^\/(?:redacta|draft)\s+/iu,''));
      i-=2;
    }
    return source.join('\n');
  }

  function button(icon,title,run) {
    const b=document.createElement('button');b.type='button';
    b.innerHTML=window.gregalIcon?.(icon)||'';
    b.append(document.createTextNode(title));b.onclick=run;
    return b;
  }

  function attach({row,body,text,source}){
    row.classList.add('vw-draft');
    const caption=document.createElement('span');caption.className='vd-tag';
    caption.textContent=t('Esborrany','Draft');
    body.before(caption);
    const box=document.createElement('div');box.className='vd-tools';
    const notices=document.createElement('p');notices.setAttribute('role','status');
    const hints=extraDetails(source,text);
    if(hints.length)notices.textContent=t('Comprova aquests detalls afegits al text','Check these additions to your text')+' · '+hints.join(' · ');
    const title=[...draftParts(text).heading].slice(0,82).join('');
    if(window.gregalDocs?.open){
      let id='';
      const doc=button('office',t('Crea a Docs','Create in Docs'),async()=>{
        if(id){window.gregalDocs.open(id,'mine',true,{studio:true});return}
        doc.disabled=true;
        try{
          const resp=await window.gregal.api('/api/docs?scope=mine',{method:'POST',headers:{'Content-Type':'application/json'},
            body:JSON.stringify({kind:'doc',title:title||t('Esborrany','Draft'),md:text.replace(/([^\n])\n(?!\n)/g,'$1  \n')})});
          const result=await resp.json();
          if(!resp.ok||!result.id)throw Error();
          id=result.id;
          doc.lastChild.textContent=t('Obre a Docs','Open in Docs');
          window.gregalDocs.open(id,'mine',true,{studio:true});
        }catch{
          notices.textContent=t('No s’ha pogut obrir el document. Revisa la biblioteca abans de tornar-ho a provar.','Could not open this document. Check your library before trying again.');
        }finally{doc.disabled=false}
      });
      box.append(doc);
    }
    if(window.gregalDesign)box.append(button('palette',t('Fes-ne un cartell','Make a poster'),()=>choosePoster(text,t)));
    const task=t('Revisa i millora aquest esborrany. Retorna només la versió final. Conserva les dades de la petició i elimina les que no hi consten.','Review and improve this draft. Return only the final version. Keep the facts from the brief and remove unsupported details.')+
      '\n\n'+t('Petició','Brief')+'\n'+source+'\n\n'+t('Esborrany','Draft')+'\n'+text;
    if(task.length<=6000&&window.gregalPersistent)box.append(button('task',t('Revisa amb Persistent','Review with Persistent'),()=>{
      const criteria=t('Es respecten els noms, els imports i les dates facilitats.','The supplied names, amounts and dates are respected.');
      window.gregalPersistent({compose:true,seed:{task,criteria}});
    }));
    box.append(notices);
    body.after(box);
  }
  if(typeof window!=='undefined')window.gregalWindDraft={attach,draftSource};
