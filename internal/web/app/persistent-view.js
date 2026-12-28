import {showApproval} from './persistent-approval.js';

export const t=(ca,en)=>document.documentElement.lang==='ca'?ca:en;
export const active=status=>['queued','running','stopping'].includes(status);
export const tag=(name,cls,value)=>{
  const e=document.createElement(name);if(cls)e.className=cls;
  if(value!=null)e.textContent=value;
  return e;
};
export const button=(text,action,cls='')=>{
  const e=tag('button',cls,text);e.type='button';if(action)e.addEventListener('click',action);return e;
};
export const append=(parent,...children)=>{parent.append(...children);return parent};
export const option=(label,value)=>{const el=tag('option','',label);el.value=value;return el};
const field=(label,control)=>append(tag('label','pr-field'),tag('span','',label),control);
const basename=path=>path?.split(/[\\/]/).filter(Boolean).pop()||'';
export const date=v=>new Date(v).toLocaleString(t('ca-ES','en-GB'),{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'});
export const scopeName=s=>({code:t('Codi','Code'),inspect:t('Inspecció','Inspect'),draft:t('Redacció','Writing')})[s]||s;
export function stateName(s) {
  return ({
    queued:t('A la cua','Queued'),running:t('En marxa','Running'),stopping:t('Aturant…','Stopping…'),
    done:t('A punt','Ready'),paused:t('En pausa','Paused'),stopped:t('Aturada','Stopped'),
    stalled:t('Sense avenços','No progress'),blocked:t('Cal intervenir','Needs attention'),
    limit:t('Límit assolit','Limit reached'),error:t('Interrompuda','Interrupted'),
    work:t('Treballant','Working'),review:t('Revisant','Reviewing'),approval:t('Cal permís','Needs approval'),
    summarize:t('Resumint la resposta','Shortening the answer'),
    MET:t('Assolit','Met'),OPEN:t('Pendent','Open'),BLOCKED:t('Cal intervenir','Needs attention'),CONTINUE:t('Cal continuar','Continue')
  })[s]||s;
}
export function explain(code){
  const messages={
    check:t('Tria una prova de la llista.','Choose a check from the list.'),
    source_changed:t('El fitxer ha canviat durant la revisió. Cal verificar-ne la versió actual.', 'A file changed during review. Its current version needs verification.'),
    pending_check:t('Cal tornar a passar les proves pendents abans de canviar la regla de terminal.', 'Resolve pending checks before changing the shell rule.'),
    required_check:t('Cal passar la prova obligatòria després de l’última edició.','The required check must pass after the last edit.'),
    invalid:t('Revisa la tasca i els límits.','Check the task and limits.'),
    worker:t('El model no ha acabat la ronda. Revisa la connexió.','The model could not finish this round. Check the connection.'),
    review:t('No s’ha pogut completar la revisió.','The review could not be completed.'),
    model:t('El model no està disponible per a tasques llargues.','This model is unavailable for long tasks.'),
    local_changed:t('El servidor local ja no ofereix aquest model. Comprova la connexió i torna a triar-lo.','The local model is no longer available. Check the connection and select the model again.'),
    wind_changed:t('El vent original ja no està disponible. Tria un altre vent per començar una feina nova.','The original wind is no longer available. Choose another wind to start a new task.'),
    wind_unsupported:t('Actualitza el servidor per fer servir aquest vent en mode persistent. El text es conserva.','Update the server to use this wind in persistent mode. Your text is safe.'),
    model_changed:t('El model ha canviat. Torna a obrir el panell per confirmar el destí.','The model changed. Reopen this panel to confirm the destination.'),
    workspace:t('Obre primer la carpeta d’aquesta tasca a Codi.','First open the task’s folder in Code.'),
    changed:t('La tasca ha canviat en una altra finestra. Actualitza la vista.','The task changed in another window. Refresh the view.'),
    full:t('Ja tens 40 tasques. Elimina’n una d’antiga per fer lloc.','You have 40 tasks. Remove an old one to make space.'),
    setup:t('Connecta primer un model a Gregal.','Connect a model to Gregal first.'),
    criteria:t('Escriu fins a sis criteris, de 500 caràcters com a màxim cadascun.','Enter up to six criteria, at most 500 characters each.'),
    budget:t('Comprova el nombre de rondes i la durada.','Check the round count and duration.'),
    notes_full:t('La tasca ja té dotze indicacions.','The task already has twelve instructions.'),
    storage:t('No s’ha pogut desar el progrés. Comprova l’espai disponible.','Progress could not be saved. Check free disk space.'),
    invalid_review:t('La revisió no ha aportat un veredicte vàlid amb cites comprovables.','The review did not supply a valid verdict with verifiable quotes.'),
    denied:t('Has denegat una acció. Pots indicar un altre camí abans de reprendre.','An action was denied. You can suggest an alternative before resuming.'),
    timeout:t('Ha caducat la petició de permís.','The approval request expired.'),
    restart:t('El servidor es va reiniciar. S’ha recuperat l’últim punt desat.','The server restarted. The last checkpoint was restored.'),
    unchanged:t('Dues rondes han obtingut les mateixes evidències. Afegeix una pista per continuar.','Two rounds produced the same evidence. Give a hint to continue.'),
    guidance:t('Hi ha noves indicacions per aplicar.','New guidance is waiting to be applied.'),
    evidence:t('Cal consultar el projecte per justificar el resultat.','The result needs evidence from the project.'),
    readback:t('Cal rellegir els fitxers modificats.','The changed files must be read back.'),
    checks:t('Encara hi ha comprovacions fallides.','Some checks are still failing.'),
    context:t('Aquesta petició supera el context del model. Redueix-la o tria un model amb una finestra més gran.','This request exceeds the model context. Shorten it or choose a model with a larger context window.'),
    oversize:t('El resultat és massa llarg. Divideix la feina.','The result is too long. Split up the work.'),
    minutes:t('S’ha esgotat el temps.','Time allowance used up.'),rounds:t('S’han esgotat les rondes.','Round allowance used up.'),
    steps:t('S’ha arribat al límit de passos.','Step allowance used up.'),cost:t('Cost màxim assolit o desconegut.','Cost limit reached or price unknown.')
  };
  return messages[code]||'';
}

// A choice belongs to this task. Loading the LAN catalogue is explicit
// and never changes the default model used by Code or Winds.
function leaseControls(info,draft,notify,previous){
  const node=tag('div','pr-lease');
  const amount=(initial,max,key)=>{
    const el=tag('input');el.type='number';el.min='1';el.max=String(max);el.required=true;
    el.value=String(Math.min(initial,max));el.oninput=()=>{draft[key]=el.valueAsNumber||1;notify()};return el;
  };
  const rounds=amount(draft.rounds,info.maxRounds,'rounds');
  const minutes=amount(draft.minutes,info.maxMinutes,'minutes');
  const worker=tag('select','pr-worker'),reviewer=tag('select','pr-reviewer');
  const choices=new Map();
  const status=tag('p','pr-muted pr-lookup');status.setAttribute('role','status');
  const discover=button(t('Models locals','Local models'),async()=>{
    discover.disabled=true;
    status.textContent=t('Consultant els servidors locals configurats…','Checking configured local servers…');
    try{
      const data=await info.discover();
      for(const m of data.models||[])choices.set(m.target,m);
      sync();
      status.textContent=data.models?.length?
        (data.offline?t('Hi ha servidors sense resposta.','Some servers are offline.'):t('Tria un model local per a aquesta tasca.','Choose a local model for this task.')):
        t('No hem trobat cap model local de xat disponible.','No local chat models are available.');
      worker.focus();
    }catch{status.textContent=t('No s’ha pogut obtenir la llista.','Could not load the list.')}
    finally{discover.disabled=false;}
  },'pr-discover');
  discover.title=t('Consulta els models de xat dels teus servidors locals','List chat models on your local servers');
  const localLabel=m=>(m.local?t('Local','Local'):t('Servidor','Server'))+' · '+m.name;
  for(const m of [previous?.worker,previous?.reviewer,...(info.locals||[])]){
    if(m?.local&&m.allowed)choices.set(m.target,m);
  }
  if(previous){
    if(previous.worker.local&&(previous.worker.catalog||info.models[draft.scope].target!==previous.worker.target))draft.workerID=previous.worker.target;
    if(draft.reviewer&&previous.reviewer.local&&(previous.reviewer.catalog||info.models.reviewer.target!==previous.reviewer.target))draft.reviewID=previous.reviewer.target;
  }
  function sync(){
    const main=info.models[draft.scope],check=info.models.reviewer;
    const earlierChoice=draft.workerID&&choices.has(draft.workerID);
    worker.replaceChildren(option(localLabel(main),'default'));
    reviewer.replaceChildren(option(t('Mateix model, context nou','Same model, fresh context'),'same'));
    if(check.allowed)reviewer.append(option(t('Revisor','Reviewer')+' · '+check.name,'other'));
    for(const entry of choices.values()){
      if(entry.target!==main.target||draft.workerID===entry.target)worker.append(option(localLabel(entry),entry.target));
      if(entry.target!==check.target||draft.reviewID===entry.target||!check.allowed)reviewer.append(option(localLabel(entry),entry.target));
    }
    worker.value=earlierChoice?draft.workerID:'default';
    reviewer.value=draft.reviewID&&choices.has(draft.reviewID)?draft.reviewID:draft.reviewer&&check.allowed?'other':'same';
    worker.title=worker.selectedOptions[0].textContent;
    reviewer.title=reviewer.selectedOptions[0].textContent;
  }
  function values(){
    const main=info.models[draft.scope],same=reviewer.value==='same';
    const w=choices.get(worker.value)||main;
    const r=same?w:choices.get(reviewer.value)||info.models.reviewer;
    const limit={rounds:rounds.valueAsNumber,minutes:minutes.valueAsNumber,reviewer:!same};
    const targets={workspace:info.workspace,target:w.target,reviewTarget:r.target,
      localWorker:choices.has(worker.value),localReviewer:!same&&choices.has(reviewer.value)};
    const allowed=w.allowed&&r.allowed&&(!targets.localWorker||main.selectable!==false)&&
      (!targets.localReviewer||info.models.reviewer.selectable!==false);
    return {worker:w,reviewer:r,allowed,limit,targets};
  }
  worker.onchange=()=>{draft.workerID=worker.value;worker.title=worker.selectedOptions[0].textContent;notify()};
  reviewer.onchange=()=>{
    draft.reviewID=reviewer.value;draft.reviewer=reviewer.value!=='same';
    reviewer.title=reviewer.selectedOptions[0].textContent;notify();
  };
  const model=field(t('Model de treball','Worker model'),worker);
  const line=append(tag('div','pr-model-row'),model);
  if(info.hasLocal)line.append(discover);
  const settings=append(tag('div','pr-settings'),field(t('Rondes','Rounds'),rounds),field(t('Minuts','Minutes'),minutes),field(t('Revisió','Review'),reviewer));
  node.append(line,status,settings);sync();
  return {node,values,sync,minutes,valid:()=>rounds.reportValidity()&&minutes.reportValidity()};
}

function shellChoice(info,spec){
  const shell=tag('select','pr-shell');
  if(!spec.verify_only)shell.append(option(t('Les que calguin','Whatever it needs'),''),
    option(t('Sense terminal','No shell'),'none'));
  for(const name of info.checks||[])shell.append(option(t('Exigeix','Require')+' · '+name,name));
  shell.value=spec.check||'';
  return shell;
}

// The one limit people think in: how long it may take.
function timeChoice(info,draft,lease){
  const node=tag('div','pr-switch pr-time');
  node.setAttribute('role','group');node.setAttribute('aria-label',t('Temps màxim','Time limit'));
  const choices=[[30,'30 min'],[120,'2 h'],[480,t('Tota la nit','Overnight')]].filter(([m])=>m<=info.maxMinutes);
  const sync=()=>{for(const b of node.children)b.setAttribute('aria-pressed',String(Number(b.dataset.minutes)===draft.minutes))};
  for(const [minutes,label] of choices){
    const b=button(label,()=>{draft.minutes=minutes;lease.minutes.value=String(minutes);sync()});
    b.dataset.minutes=String(minutes);node.append(b);
  }
  return {node,sync};
}
export function startForm(info,draft,submit){
  const form=tag('form','pr-form');
  const headline=tag('div','pr-headline');
  headline.append(tag('h2','',t('Què vols que faci o millori?','What should I make or improve?')),
    tag('p','pr-muted',t('Gregal ho fa, ho revisa amb ulls nous i ho millora, una versió darrere l’altra, fins que no troba res més que valgui la pena o s’acaba el temps.','Gregal makes it, reviews it with fresh eyes and improves it, version after version, until nothing worthwhile is left or the time is up.')));
  const scopes=tag('div','pr-switch');
  scopes.setAttribute('role','group');scopes.setAttribute('aria-label',t('Àmbit','Scope'));
  const help=tag('p','pr-help');
  const task=tag('textarea','pr-objective');task.required=true;task.maxLength=6000;task.rows=3;task.value=draft.task;
  const criteria=tag('textarea');criteria.maxLength=3010;criteria.rows=2;criteria.value=draft.criteria;
  task.oninput=()=>{draft.task=task.value;task.setCustomValidity('')};
  criteria.oninput=()=>{draft.criteria=criteria.value;criteria.setCustomValidity('')};
  const shell=shellChoice(info,draft);
  const shellRule=field(t('Terminal i verificació','Shell and verification'),shell);
  const verify=tag('input');verify.type='checkbox';verify.checked=!!draft.verify;
  const verifyRule=append(tag('label','pr-check-only'),verify,document.createTextNode(t('Verifica sense eines d’edició','Verify without editing tools')));
  const scopeRow=append(tag('div','pr-scope-row'),scopes);
  const lease=leaseControls(info,draft,()=>choose(draft.scope));
  const time=timeChoice(info,draft,lease);
  const look=tag('input');look.type='checkbox';
  const more=append(tag('label','pr-check-only'),look,document.createTextNode(t('Només mirar, sense canviar res','Only look, change nothing')));
  const meta=tag('div','pr-destination');
  const begin=button(t('Comença la tasca','Start task'),null,'pr-primary');
  begin.type='submit';
  const limits=t('Fins a','Up to')+' '+info.maxSteps+' '+t('passos','steps')+(info.maxCost?' · $'+info.maxCost:'');
  const bottom=append(tag('div','pr-row pr-submit'),tag('span','pr-muted'),begin);
  const choose=scope=>{
    draft.scope=scope;lease.sync();
    for(const b of scopes.children)b.setAttribute('aria-pressed',String((b.dataset.scope==='draft')===(scope==='draft')));
    const writing=scope==='draft';
    shellRule.hidden=scope!=='code'||!info.checks?.length;
    verifyRule.hidden=shellRule.hidden||!info.verify_only||!shell.value||shell.value==='none';
    const checking=!verifyRule.hidden&&verify.checked;
    scopeRow.classList.toggle('has-shell',!shellRule.hidden);
    const {worker:model,reviewer,allowed}=lease.values();
    task.placeholder=writing?t('Escriu una proposta per a…','Write a proposal for…'):scope==='inspect'||checking?t('Comprova per què…','Investigate why…'):t('Implementa el canvi i comprova que…','Implement the change and verify that…');
    criteria.placeholder=writing?t('Conserva totes les dates\nMenys de 300 paraules','Keep all dates\nFewer than 300 words'):t('Una prova per a cada cas límit\nCap canvi d’API','A test for each edge case\nNo API changes');
    help.textContent=writing?t('Només treballa amb el text que hi escriguis. Sense eines ni fitxers.','Only the text you enter. No tools or files.'):
      (scope==='inspect'?t('Només lectura','Read only'):t('Fa els canvis amb el nivell de permís que tens triat','Works with the permission level you chose'));
    if(!shellRule.hidden&&shell.value){
      const detail=checking?t('Només lectura i aquesta prova amb permís. La prova pot executar codi del projecte i escriure fitxers.','Only inspection and this check with approval. The check can run project code and write files.'):shell.value==='none'?t('Terminal desactivada.','Shell disabled.'):
        t('Només es pot demanar aquesta ordre. Cal autoritzar-la i ha de passar després de l’últim canvi.', 'Only this command can be requested. It needs your approval and must pass after the last change.');
      help.textContent=basename(info.workspace)+' · '+detail;
    }
    help.title=writing?'':info.workspace;
    more.hidden=writing;look.checked=scope==='inspect';time.sync();
    meta.replaceChildren();
    if(model.target!==reviewer.target)meta.append(tag('p','',t('El revisor també rebrà la tasca, el resultat i les evidències.','The reviewer will also receive the task, result and evidence.')));
    const err=info.gated?'setup':!allowed?'model':!writing&&!info.workspace?'workspace':'';
    begin.disabled=!!err;
    if(err)meta.append(tag('p','',explain(err)));
  };
  // Two everyday choices. Looking without changing anything is an extra.
  for(const s of ['code','draft']){
    const b=button(s==='code'?t('El projecte','The project')+(info.workspace?' · '+basename(info.workspace):''):t('Un text','A text'),()=>choose(s));b.dataset.scope=s;scopes.append(b);
  }
  look.onchange=()=>choose(look.checked?'inspect':'code');
  verify.onchange=()=>{draft.verify=verify.checked;choose(draft.scope)};
  shell.onchange=()=>{draft.check=shell.value;choose(draft.scope)};
  choose(draft.scope);
  task.setAttribute('aria-label',t('Què vols','What you want'));
  const extra=append(tag('details','pr-extra'),tag('summary','',t('Més opcions','More options')),
    field(t('Què no pot faltar · un per línia','Must have · one per line'),criteria),more,shellRule,verifyRule,lease.node,tag('p','pr-muted',limits));
  form.append(headline,task,append(tag('div','pr-basics'),scopeRow,time.node),help,extra,meta,bottom);
  form.onsubmit=async e=>{
    e.preventDefault();
    const checks=criteria.value.split('\n').map(s=>s.trim()).filter(Boolean);
    task.setCustomValidity(task.value.trim()?'':t('Descriu la tasca.','Describe the task.'));
    criteria.setCustomValidity(checks.length>6||checks.some(x=>x.length>500)?explain('criteria'):'');
    if(!form.reportValidity()||begin.disabled)return;
    const {limit,targets}=lease.values();
    const spec={task:task.value.trim(),criteria:checks,scope:draft.scope,...limit};
    begin.disabled=true;
    if(!shellRule.hidden&&shell.value)spec.check=shell.value;
    if(!verifyRule.hidden&&verify.checked)spec.verify_only=true;
    await submit({action:'start',spec,...targets});
    begin.disabled=false;
  };
  return form;
}

function roundSection(row,spec,first){
  const box=tag('details','pr-round');box.open=first;box.dataset.round=row.n;
  const verdict=row.review?.verdict||'OPEN';
  const heading=append(tag('summary',''),tag('strong','',t('Ronda ','Round ')+row.n),
    tag('span','pr-muted',[row.seconds+' s',...(row.tools||[])].join(' · ')),
    tag('b','pr-state '+verdict,stateName(verdict)));
  box.append(heading);
  const items=tag('div','pr-criteria');
  const check=row.check_command||spec.check;
  if(row.check&&check&&check!=='none'){
    const label={
      passed:t('Prova superada','Check passed'),failed:t('Prova fallida','Check failed'),
      stale:t('Cal tornar a passar la prova','Check needs to run again'),pending:t('Prova pendent','Check pending')
    }[row.check];
    items.append(append(tag('div','pr-test '+row.check),tag('i','pr-dot '+(row.check==='passed'?'MET':'OPEN')),
      tag('b','',label),tag('code','',check)));
  }
  for(const item of row.review?.criteria||[]){
    const goal=item.id===1?t('Objectiu principal','Main goal'):spec.criteria[item.id-2];
    const entry=tag('div','pr-criterion');
    entry.append(append(tag('strong',''),tag('i','pr-dot '+item.status),document.createTextNode(goal)),
      tag('p','',item.detail));
    if(item.quote){
      const source=row.sources?.[item.id-1];
      if(source)entry.append(tag('small','pr-source',source==='bash'?t('Sortida de la prova','Check output'):source));
      entry.append(tag('blockquote','',item.quote));
    }
    items.append(entry);
  }
  if(row.reason)items.append(tag('p','',explain(row.reason)));
  if(!first&&row.review?.next)items.append(tag('p','pr-next',row.review.next));
  box.append(items);return box;
}

export function progressLine(d) {
  const result=d.result,live=active(result.status);
  const phase=live&&result.status!=='stopping'?d.phase||result.status:result.status;
  const line=append(tag('div','pr-row pr-status'),append(tag('b','pr-state '+phase),tag('i','pr-dot '+phase),document.createTextNode(stateName(phase))));
  const counters=live?[t('Ronda ','Round ')+d.round+' / '+(d.first+d.spec.rounds-1),
    d.step&&t('pas ','step ')+d.step,...(d.tools||[]),
    d.expires&&d.expires[0]!=='0'&&t('fins a les ','until ')+new Date(d.expires).toLocaleTimeString(t('ca-ES','en-GB'),{hour:'2-digit',minute:'2-digit'})]:
    [result.rounds+' '+(result.rounds===1?t('ronda','round'):t('rondes','rounds')),result.calls+' '+(result.calls===1?t('crida','call'):t('crides','calls')),result.tokens.toLocaleString(t('ca-ES','en-GB'))+' tokens',result.cost_usd>0?'$'+result.cost_usd.toFixed(3):''];
  line.append(tag('span','pr-muted',counters.filter(Boolean).join(' · ')));
  if(live&&result.status!=='queued'&&result.status!=='stopping'){
    const track=tag('div','pr-phases');
    for(const [name,label] of [['work',t('Treball','Work')],['review',t('Revisió','Review')],['done',t('Resultat','Result')]]){
      const step=append(tag('span',''),tag('i'),document.createTextNode(label));
      if(name===(['approval','summarize'].includes(phase)?'work':phase))step.setAttribute('aria-current','step');
      if(phase==='review'&&name==='work')step.classList.add('complete');
      track.append(step);
    }
    line.append(track);
  }
  line.setAttribute('role','status');
  return line;
}

const activityClock=at=>new Date(at).toLocaleTimeString(t('ca-ES','en-GB'),{hour:'2-digit',minute:'2-digit',second:'2-digit'});
function activityText(entry){
  if(entry.kind==='retry'){
    const next=entry.attempt+' / '+entry.total;
    const when=activityClock(Date.parse(entry.at)+entry.wait_ms);
    return t(`Reintent ${next} a les ${when}`,`Retry ${next} at ${when}`);
  }
  const action={
    work:t('Inici de la ronda','Round started'),review:t('Inici de la revisió','Review started'),
    summarize:t('Resum de les conclusions','Condensing the findings'),
    read:t('Lectura','Read'),glob:t('Llista de fitxers','Find files'),grep:t('Cerca de text','Text search'),
    symbols:t('Cerca de símbols','Symbol search'),write:t('Escriptura','Write'),
    edit:t('Edició','Edit'),patch:t('Aplicació de canvis','Patch'),bash:t('Ordre de terminal','Shell command')
  }[entry.kind];
  return entry.file?`${action} · ${entry.file}`:action;
}
function activityDuration(ms){
  return ms<1000?ms+' ms':(ms/1000).toLocaleString(t('ca-ES','en-GB'),{maximumFractionDigits:1})+' s';
}
// Keep the summary node, keyboard focus and the expanded log while polling.
// Only the live API contains this history, scoped to the current run.
export function liveActivity(d,box=tag('details','pr-activity')){
  const entries=(d.activity||[]).slice().reverse();
  if(!entries.length||!active(d.result.status)){box.hidden=true;return box;}
  box.hidden=false;
  box.dataset.round='activity';
  const latest=entries[0];
  const summary=box.querySelector('summary')||tag('summary');
  const current=tag('span','pr-current');
  current.dir='auto';
  const titles={
    ok:t('Fet','Done'),failed:t('Ha fallat','Failed'),running:t('En curs','Running')
  };
  current.textContent=[activityText(latest),titles[latest.state]].filter(Boolean).join(' · ');
  current.title=current.textContent;
  summary.replaceChildren(tag('b','',t('Activitat','Activity')),current);
  const timeline=tag('ol');
  for(const entry of entries){
    const row=tag('li');
    row.dataset.step=entry.kind;
    row.dataset.outcome=entry.state||entry.kind;
    const at=tag('time','',activityClock(entry.at));at.dateTime=entry.at;
    const label=tag('span','',activityText(entry));label.dir='auto';
    const status=titles[entry.state]||t('Ronda ','Round ')+entry.round;
    row.append(at,tag('i'),label,tag('small','',[status,entry.elapsed_ms&&activityDuration(entry.elapsed_ms)].filter(Boolean).join(' · ')));
    timeline.append(row);
  }
  const old=box.querySelector('ol');
  if(old){
    if(old.scrollTop>0) {
      const offset=old.scrollHeight-old.scrollTop;
      old.replaceWith(timeline);timeline.scrollTop=timeline.scrollHeight-offset;
    }else old.replaceWith(timeline);
  }else box.append(summary,timeline);
  return box;
}

export function taskDetail(d,info,drafts,change,report){
  const box=tag('article','pr-detail');
  const {result:r,spec,id}=d;
  const act=(action,data={})=>change({action,id,...data});
  const live=active(r.status);
  const ended=r.status==='done'||r.status==='stopped';
  const title=tag('h2','',spec.task);
  const long=spec.task.length>200;
  if(long){title.classList.add('pr-long');title.tabIndex=0}
  const owner=[scopeName(spec.scope),d.windName,basename(d.workspace),d.worker.name];
  if(d.reviewer.target!==d.worker.target)owner.push(t('Revisa','Reviewer')+' · '+d.reviewer.name);
  box.append(progressLine(d),liveActivity(d),title,tag('p','pr-muted',owner.filter(Boolean).join(' · ')));
  if(r.skills?.length)box.append(tag('p','pr-muted',t('Ha consultat ','Read ')+r.skills.join(' · ')));
  if(spec.criteria?.length){
    const criteria=tag('ul','pr-checks');
    for(const c of spec.criteria)criteria.append(tag('li','',c));
    box.append(criteria);
  }
  if(spec.check)box.append(tag('p','pr-shell-label',spec.check==='none'?t('Sense terminal','No shell'):
    (spec.verify_only?t('Sense eines d’edició','Editing tools off'):t('Prova obligatòria','Required check'))+' · '+spec.check));
  if(d.approval){
    const {token,tool,args}=d.approval;
    const ask=tag('section','pr-permission');
    ask.append(tag('h3','',t('Autoritzes aquesta acció?','Allow this action?')),
      tag('p','',tool+' · '+(d.workspace||'')));
    showApproval(ask,tool,args,t,tag);
    if(tool==='bash')ask.append(tag('p','pr-muted',t('L’ordre s’executarà amb els permisos del teu compte del sistema.','The command will run with your system account permissions.')));
    const yes=button(t('Permet un cop','Allow once'),()=>act('answer',{token,approve:true}),'pr-primary');
    const no=button(t('Denega','Deny'),()=>act('answer',{token,approve:false}));
    ask.append(append(tag('div','pr-row'),no,yes));
    box.append(ask);
  }
  const msg=explain(r.reason);
  if(msg)box.append(tag('p','pr-next',msg));
  if(r.improved?.length){
    const better=append(tag('ul','pr-improved'),...r.improved.map(text=>tag('li','',text)));
    box.append(append(tag('section','pr-better'),tag('h3','',t('Millores','Improvements')),better));
  }
  if(r.next&&r.status!=='done'){
    const gap=r.history?.at(-1)?.reason;
    box.append(append(tag('div','pr-next'),tag('b','',t('Pas proposat','Proposed next step')),tag('p','',explain(gap)||r.next)));
  }
  if(d.notes?.length){
    const guidance=tag('details','pr-notes');
    guidance.append(tag('summary','',t('Indicacions','Guidance')+' · '+d.notes.length));
    for(const note of d.notes)guidance.append(tag('p','',note));
    box.append(guidance);
  }
  if(!ended&&r.status!=='stopping'){
    const prompt=tag('form','pr-note');
    const hint=tag('textarea');hint.rows=1;hint.maxLength=1000;hint.value=drafts.get(id)||'';
    hint.placeholder=t('Orienta la ronda següent…','Guide the next round…');
    hint.setAttribute('aria-label',t('Nova indicació','New guidance'));
    hint.oninput=()=>{drafts.set(id,hint.value);send.disabled=!hint.value.trim()};
    const send=button(t('Afegeix','Add'));send.type='submit';send.disabled=!hint.value.trim();
    prompt.append(hint,send);
    prompt.onsubmit=e=>{e.preventDefault();if(hint.value.trim())act('note',{note:hint.value.trim()})};
    box.append(prompt);
  }
  const actions=tag('div','pr-row pr-actions');
  const confirm=(label,action)=>{
    const b=button(label,()=>{
      if(b.dataset.sure){act(action);return}
      b.dataset.sure='1';b.textContent=t('Confirma','Confirm')+' · '+label.toLowerCase();
      const reset=()=>{delete b.dataset.sure;b.textContent=label};
      b.addEventListener('blur',reset,{once:true});setTimeout(reset,6000);
    },'pr-danger');
    return b;
  };
  if(live){
    if(r.status!=='stopping')actions.append(confirm(t('Atura','Stop'),'stop'),button(t('Posa en pausa','Pause'),()=>act('pause')));
  }else{
    actions.append(confirm(t('Esborra la tasca','Delete task'),'delete'));
    if(!ended){
      const wrongFolder=d.workspace&&d.workspace!==info.workspace;
      const more=tag('details','pr-renew'),notice=tag('p','pr-next');
      more.append(tag('summary','',t('Límits i models de la represa','Resume limits and models')));
      const shell=spec.scope==='code'&&info.checks?.length?shellChoice(info,spec):null;
      const resume=button('',()=>{
        if(!lease.valid()){more.open=true;return;}
        const {targets,limit}=lease.values();
        if(shell&&shell.value!==(spec.check||''))limit.check=shell.value;
        act('resume',{...targets,renew:limit});
      },'pr-primary');
      const lease=leaseControls(info,{...spec},sync,d);
      function sync(){
        const {worker,reviewer,allowed,limit}=lease.values();
        const changed=worker.target!==d.worker.target||reviewer.target!==d.reviewer.target;
        const models=[...new Set([worker.name,reviewer.name])].join(' · ');
        const reason=wrongFolder?explain('workspace')+' '+d.workspace:
          info.gated?explain('setup'):!allowed?explain('model'):changed?
          t('En reprendre, la tasca i el resultat anterior s’enviaran a ','Resuming will send this task and the previous result to ')+models:'';
        const changedCheck=shell&&shell.value!==(spec.check||'');
        const detail=changedCheck?t('En reprendre canviarà la regla de terminal. Continuaràs confirmant cada acció.', 'Resuming changes the shell rule. You will still approve each action.'):'';
        notice.textContent=[reason,detail].filter(Boolean).join(' ');notice.hidden=!notice.textContent;
        const rounds=limit.rounds===1?t('ronda','round'):t('rondes','rounds');
        resume.textContent=(changed?t('Canvia i reprèn','Switch and resume'):t('Reprèn','Resume'))+' · +'+(limit.rounds||0)+' '+rounds+' · '+(limit.minutes||0)+' min';
        resume.disabled=!!wrongFolder||!allowed||info.gated;
      }
      more.append(lease.node);
      if(shell){
        const control=field(t('Terminal i verificació','Shell and verification'),shell);
        more.append(control);shell.onchange=sync;
        if(r.failed_checks?.length){
          shell.disabled=true;more.append(tag('p','pr-muted',explain('pending_check')));
        }
      }
      sync();
      if(!notice.hidden)more.open=true;
      box.append(more,notice);
      actions.append(resume);
    }else actions.append(tag('small','pr-muted',date(d.updated)));
  }
  if(!ended)box.append(actions);
  if(r.answer){
    const result=tag('section','pr-product');
    const copy=button(t('Copia','Copy'),async()=>{
      try{await navigator.clipboard.writeText(r.answer);copy.textContent=t('Copiat','Copied')}catch(e){report(e)}
    });
    const output=tag('div','pr-answer');output.tabIndex=0;
    formatted(output,r.answer);
    result.append(append(tag('div','pr-row'),tag('h3','',r.status==='done'?t('Resultat','Result'):t('Últim resultat','Latest result')),copy),output);
    if(spec.scope==='draft'&&window.gregalDocs?.open){
      const open=button(t('Crea un document','Create document'),async()=>{
        open.disabled=true;
        try{
          const title=[...spec.task.replace(/\s+/gu,' ').trim()].slice(0,82).join('');
          const resp=await window.gregal.api('/api/docs?scope=mine',{method:'POST',headers:{'Content-Type':'application/json'},
            body:JSON.stringify({kind:'doc',title,md:r.answer})});
          const doc=await resp.json();
          if(!resp.ok||!doc.id)throw Error(doc.error||t('No s’ha pogut crear el document.','Could not create document.'));
          open.closest('dialog')?.close();window.gregalDocs.open(doc.id,'mine',true,{studio:true});
        }catch(e){open.disabled=false;report(e)}
      });
      result.firstChild.insertBefore(open,copy);
    }
    box.append(result);
  }
  if(r.history?.length){
    const rounds=tag('section','pr-rounds');
    rounds.append(tag('h3','',t('Revisions i evidències','Reviews and evidence')));
    if(r.history.length<r.rounds)rounds.append(tag('p','pr-muted',t('Es conserven les 16 últimes rondes.','The last 16 rounds are retained.')));
    [...r.history].reverse().forEach((row,i)=>rounds.append(roundSection(row,spec,i===0)));
    box.append(rounds);
  }else if(live)box.append(tag('p','pr-muted',t('Aquí veuràs el resultat i les evidències de cada revisió.','The result and review evidence will appear here.')));
  if(ended)box.append(actions);
  return box;
}
// Render a passive subset of the existing Markdown renderer. Rebuild safe
// nodes from a template without copying attributes, URLs or tool actions.
function formatted(target,text){
  if(!window.gregalMD||text.length>90000||/gregal-[a-z]+|\!\[/i.test(text)){
    target.textContent=text;return;
  }
  const allowed=new Set('P B STRONG EM I CODE PRE BR H1 H2 H3 H4 H5 H6 BLOCKQUOTE OL UL LI HR S TABLE THEAD TBODY TR TD TH'.split(' '));
  const copy=(node,dest)=>{
    for(const child of node.childNodes){
      if(child.nodeType===3){dest.append(child.nodeValue);continue}
      if(child.nodeType!==1||child.matches('button,svg,style,script,iframe,canvas,video,audio,form,header,summary,.codehead,.codebar'))continue;
      if(!allowed.has(child.tagName)){copy(child,dest);continue}
      const item=tag(child.tagName.toLowerCase());
      copy(child,item);dest.append(item);
    }
  };
  const template=tag('template');
  template.innerHTML=window.gregalMD.render(text);
  copy(template.content,target);
  if(!target.textContent.trim())target.textContent=text;else target.classList.add('pr-formatted');
}
