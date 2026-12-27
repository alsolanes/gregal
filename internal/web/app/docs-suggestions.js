// Loaded only inside the Review panel of a text document.
export function reviewChanges({saved,view,active,t,api,flush,button,element,labelDate,
  safe,reviews,error,closePanel,refresh,request,signal}) {
  const hint=t('Tria fins a 480 caràcters amb el mateix format i prem Ctrl+Alt+J.',
    'Select up to 480 characters with matching formatting and press Ctrl+Alt+J.');
  const stale=t('Aquest fragment ha canviat. Torna’l a seleccionar.',
    'This passage has changed. Select it again.');
  const form=element('div','gd-review-form gd-propose');
  const list=element('div','gd-review-list gd-corrections');
  const focus=element('div','gd-suggestion-status');
  focus.setAttribute('role','status');
  const make=(key,label,run,icon=null)=>{
    const b=button(icon,label,run,label);
    b.dataset.suggest=key;
    return b;
  };
  let generation=0, working=false;
  async function send(body) {
    if(working||!active())return false;
    working=true;
    ++generation;
    try {
      const result=await api('/suggestions',body);
      if(!active())return false;
      paint(result.items);
      return true;
    } catch(e) {
      if(active())reload();
      throw e;
    } finally { working=false; }
  }
  const reselect=make('select',t('Fes servir la selecció','Use current selection'),()=>{
    if(!view.captureSuggestion()){
      if(innerWidth<780)closePanel(false);
      view.focus();
      error(hint);
      return;
    }
    refresh();
  },'rename');
  if(saved) {
    const original=element('blockquote','',saved.quote);
    const field=element('textarea','gd-proposed-text');
    field.rows=Math.min(5,Math.max(1,Math.ceil(saved.quote.length/28)));
    field.spellcheck=true;
    field.maxLength=1200;
    field.setAttribute('aria-label',t('Text proposat','Suggested text'));
    field.value=saved.quote;
    const note=element('textarea','gd-proposed-note');
    note.placeholder=t('Motiu del canvi (opcional)','Reason for the change (optional)');
    note.setAttribute('aria-label',note.placeholder);
    note.rows=2;
    note.maxLength=1200;
    const add=make('add',t('Proposa el canvi','Suggest change'),safe(async()=>{
      if(!field.value.trim()||saved.quote===field.value){field.focus();return;}
      if(!await flush()||!active())return;
      const change=view.propose(saved,field.value);
      if(!change) {
        error(t('Comprova la selecció i el format. La proposta ha de canviar només el text seleccionat.',
          'Check your selection and formatting. The suggestion must change only the selected text.'));
        return;
      }
      if(await send({op:'propose',...change,note:note.value})) {
        help.open=false;
        form.replaceChildren(reselect);
        focus.textContent=t('Proposta desada. El text original es manté fins que s’accepti.',
          'Suggestion saved. The original stays in place until accepted.');
      }
    }));
    add.classList.add('gd-primary');
    const help=rephrase({element,t,button,request,signal,field,saved,view,flush,active,stale});
    const title=element('label','gd-suggestion-edit',t('Text proposat','Suggested text'));
    title.append(field);
    const changed=()=>{
      if(field.value.includes('\n'))field.value=field.value.replace(/[\r\n]+/g,' ');
      add.disabled=!field.value.trim()||saved.quote===field.value;
      field.rows=Math.min(6,Math.max(1,Math.ceil(field.value.length/28)));
    };
    field.oninput=changed;
    changed();
    form.append(original,title,help,note,add);
    form.onkeydown=e=>{
      if(e.isComposing)return;
      if(e.key==='Enter'&&(e.target===field||e.ctrlKey||e.metaKey)) {e.preventDefault();add.click();}
    };
  } else form.append(element('p','gd-empty',hint),reselect);
  reviews.append(form,focus,list);
  if(saved){const field=form.querySelector('.gd-proposed-text');field.focus();field.select();}
  else reviews.querySelector('[data-section="suggestions"]')?.focus();

  const labels={
    pending:t('Per revisar','Pending'),accepted:t('Acceptada','Accepted'),
    undone:t('Desfeta','Undone'),declined:t('Descartada','Declined')
  };
  function card(it) {
    const wrap=element('article','gd-review-card gd-suggestion');
    wrap.dataset.state=it.state;
    const head=element('small','',labelDate(it.at,t));
    head.prepend(element('b','',labels[it.state]));
    const pair=element('div','gd-swap');
    for(const [tag,value,label] of [['del',it.quote,t('Original','Original')],['ins',it.text,t('Proposta','Suggestion')]]) {
      const part=element(tag,'',value);
      part.prepend(element('small','',label));
      pair.append(part);
    }
    wrap.append(head,pair);
    if(it.note)wrap.append(element('p','',it.note));
    const actions=element('div','gd-row');
    const change=op=>safe(async()=>{
      if(op==='delete'&&!await (globalThis.gregalConfirm||confirm)(t('Esborres aquesta proposta de la llista?','Remove this suggestion from the list?'), {danger:true}))return;
      if(op==='accept'||op==='undo') {
        if(!await flush()||!active())return;
        if(op==='accept'&&!view.checkSuggestion(it)) {error(stale);return;}
      }
      if(await send({op,id:it.id})) {
        focus.textContent=({accept:t('S’ha aplicat el canvi.','Change applied.'),decline:t('Proposta descartada.','Suggestion declined.'),
          delete:t('Proposta esborrada.','Suggestion removed.'),undo:t('S’ha recuperat el text anterior.','Previous text restored.')})[op];
      }
    });
    if(it.state==='pending') {
      if(it.stale)wrap.append(element('p','gd-stale-suggestion',stale));
      else {
        wrap.onmouseenter=wrap.onfocusin=()=>view.showSuggestion(it);
        const jump=button('search',t('Ves al fragment','Go to passage'),()=>{
          if(!view.locateSuggestion(it))error(stale);
          else if(innerWidth<780)closePanel(false);
        });
        jump.dataset.suggest='locate';
        const accept=make('accept',t('Accepta','Accept'),change('accept'),'done');
        accept.classList.add('gd-primary');
        actions.append(accept,jump);
      }
      actions.append(make('decline',t('Descarta','Decline'),change('decline')));
    } else {
      if(it.state==='accepted'&&!it.stale)actions.append(make('undo',t('Desfés el canvi','Undo change'),change('undo'),'undo'));
      actions.append(button('delete',t('Esborra la proposta','Delete suggestion'),change('delete')));
    }
    wrap.append(actions);
    return wrap;
  }
  function paint(items) {
    const open=items.filter(i=>i.state==='pending').reverse();
    const done=items.filter(i=>i.state!=='pending').reverse();
    const more=element('details','gd-suggested-done');
    view.showSuggestion(open.find(i=>!i.stale));
    const expanded=!!list.querySelector('details[open]');
    list.replaceChildren(...open.map(card));
    if(!open.length)list.append(element('p','gd-empty',t('Cap proposta pendent.','No pending suggestions.')));
    if(done.length) {
      more.append(element('summary','',t(`Resoltes (${done.length})`,`Resolved (${done.length})`)));
      more.ontoggle=()=>{
        if(more.open&&more.childElementCount===1)more.append(...done.map(card));
      };
      list.append(more);
      more.open=expanded||!open.length;
    }
  }
  const reload=safe(async()=>{
    const ticket=++generation;
    const {items}=await api('/suggestions');
    if(ticket===generation&&active()&&!working)paint(items);
  });
  return reload;
}
function rephrase({element,t,button,request,signal,field,saved,view,flush,active,stale}) {
  const box=element('details','gd-rephrase');
  const label=t('Reescriu amb Gregal','Rewrite with Gregal');
  const summary=element('summary','',label);
  const model=element('small');
  const styles=element('select');
  const hint=element('p','gd-rephrase-status');
  hint.setAttribute('role','status');
  styles.setAttribute('aria-label',t('Tipus de revisió','Review style'));
  for(const [key,ca,en] of [['correct','Corregeix la llengua','Proofread'],['clear','Fes-ho més clar','Clarify'],
    ['short','Escurça','Shorten'],['formal','To formal','Formal tone']])styles.append(new Option(t(ca,en),key));
  let chosen,controller,loading=false;
  const alt=element('div','gd-alternative');
  alt.hidden=true;
  const alternative=element('p');
  const useLabel=t('Fes servir el text','Use this text');
  const use=button(null,useLabel,()=>{
    field.value=alternative.textContent;
    field.dispatchEvent(new Event('input',{bubbles:true}));
    field.focus();
    hint.textContent=t('Revisa el text abans de proposar-lo.','Check the text before suggesting it.');
    alt.hidden=true;
  },useLabel);
  use.dataset.suggest='use';
  alt.append(alternative,use);
  const unavailable=t('No hi ha cap model disponible. Pots fer la proposta a mà.','No model is available. You can still suggest your own change.');
  const load=async()=>{
    if(!box.open||chosen||loading)return;
    loading=true;
    model.textContent=t('Comprovant el model…','Checking the model…');
    try {
      const r=await request('/ask','GET',undefined,signal);
      if(!active())return;
      if(r.status!==200||!r.body.target)throw Error();
      chosen=r.body;
      const name=(chosen.local?t('Local','Local'):chosen.provider)+' · '+chosen.model;
      model.textContent=name+'. '+t('Només s’envia el fragment seleccionat.','Only the selected text is sent.');
      run.disabled=false;
    } catch {model.textContent=unavailable;}
    finally {loading=false;}
  };
  const propose=t('Prova','Try');
  const run=button(null,propose,async()=>{
    if(controller){controller.abort();return;}
    if(!chosen||!active())return;
    controller=new AbortController();
    const turn=AbortSignal.any([controller.signal,signal]);
    const stop=t('Atura','Stop');
    const toggle=running=>{
      const text=running?stop:propose;
      run.title=text;run.setAttribute('aria-label',text);run.textContent=text;
      styles.disabled=running;
    };
    toggle(true);
    alt.hidden=true;
    hint.textContent=t('Preparant una alternativa…','Preparing an alternative…');
    try {
      if(!await flush()||turn.aborted)return;
      const now=view.captureSuggestion();
      if(!now?.base_version||now.quote!==saved.quote||now.position!==saved.position||
        (saved.base_version&&saved.base_version!==now.base_version)||
        (saved.block&&!saved.block.startsWith('new:')&&saved.block!==now.block)) {
        hint.textContent=stale;
        return;
      }
      const {block,base_version,quote}=now;
      const r=await request('/rephrase','POST',{block,base_version,quote,style:styles.value,target:chosen.target},turn);
      if(turn.aborted||!active()||!box.isConnected)return;
      if(r.status!==200||!r.body.text) {
        hint.textContent=r.body?.error||unavailable;
        return;
      }
      const changed=r.body.text!==quote;
      hint.textContent=changed?t('Alternativa del model','Model alternative'):t('El model mantindria el text actual.','The model would keep the current wording.');
      alternative.textContent=r.body.text;
      alt.hidden=!changed;
    } catch {
      hint.textContent=turn.aborted?'':unavailable;
    } finally {
      if(turn.aborted)hint.textContent='';
      controller=null;
      toggle(false);
    }
  },propose);
  run.disabled=true;
  run.dataset.suggest='rewrite';
  const actions=element('div','gd-row');
  actions.append(styles,run);
  box.append(summary,model,actions,hint,alt);
  box.ontoggle=()=>{
    if(box.open)load();
    else controller?.abort();
  };
  return box;
}
