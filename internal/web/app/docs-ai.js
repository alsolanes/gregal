// L'assistent de Gregal Docs: el xat del costat del document obert, que el
// canvia amb POST /api/docs/{id}/ask (docs_ask.go) mentre el veus a la
// pàgina. Script clàssic (UMD): window.gregalDocAI al navegador, require()
// als tests de Node.
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.gregalDocAI = api;
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';

  const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
  const withScope = (url, scope) => (scope ? url + (url.includes('?') ? '&' : '?') + 'scope=' + scope : url);

  // parseSSE treu els events complets de buf: torna [events, la resta].
  function parseSSE(buf) {
    const out = [];
    let at;
    while ((at = buf.indexOf('\n\n')) >= 0) {
      const frame = buf.slice(0, at);
      buf = buf.slice(at + 2);
      let name = 'message', data = '';
      for (const line of frame.split('\n')) {
        if (line.startsWith('event:')) name = line.slice(6).trim();
        else if (line.startsWith('data:')) data += (data ? '\n' : '') + line.slice(5).replace(/^ /, '');
      }
      try { out.push({ name, data: data ? JSON.parse(data) : {} }); } catch (e) { out.push({ name, data: { raw: data } }); }
    }
    return [out, buf];
  }

  const SUGGEST = {
    doc: [['Millora la redacció', 'Polish the writing'], ['Afegeix un resum executiu al principi', 'Add an executive summary at the top'],
      ['Escurça\'l a la meitat', 'Cut it in half'], ['Tradueix-lo a l\'anglès', 'Translate it into Catalan'], ['Afegeix una taula amb les xifres clau', 'Add a table with the key figures']],
    deck: [['Crea un tema inspirat en el Mediterrani al capvespre', 'Create a theme inspired by a Mediterranean sunset'], ['Tria i incorpora fotos reals on aportin context', 'Choose and add real photos where they add context'], ['Fes els títols més potents', 'Make the titles punchier'], ['Afegeix una diapositiva de conclusions', 'Add a conclusions slide'],
      ['Converteix-la en 5 diapositives', 'Tighten it to 5 slides'], ['Afegeix una xifra destacada', 'Add a big-number slide']],
    sheet: [['Afegeix una fila de totals', 'Add a totals row'], ['Calcula la mitjana de cada columna', 'Average each column'],
      ['Afegeix una columna de percentatge', 'Add a percentage column']],
  };
  // The API limits fields in UTF-8 bytes. Never cut a multi-byte character.
  function excerpt(s,max=8000){
    if(!s)return '';
    const bytes=new TextEncoder().encode(s);
    if(bytes.length<=max)return s;
    let end=max-3;
    while(end>0&&(bytes[end]&192)===128)end--;
    return new TextDecoder().decode(bytes.subarray(0,end))+'…';
  }
  const threads = new Map(); // scope:id → [{role, text, changed}]

  // ai munta l'assistent a box per al document ctx {id, scope, kind, title}.
  // act: {api, tx, lang, selection() → text seleccionat al document}.
  // Torna {send(text), focus()}.
  function ai(box, ctx, act) {
    const { tx, lang } = act;
    const en = lang === 'en';
    const key = ctx.scope + ':' + ctx.id;
    const thread = threads.get(key) || [];
    threads.delete(key);
    threads.set(key,thread);
    while(threads.size>24)threads.delete(threads.keys().next().value);
    let ctrl=null, picked='', disposed=false, skipSelection=false, pic=null;
    const lifetime=new AbortController();
    const formats = { doc: 'Word', sheet: 'Excel', deck: 'PowerPoint' };
    const actions = {
      photo_unavailable:tx('Fotos no disponibles. Continuo sense imatges.','Photos unavailable. Continuing without images.'),
      duplicate:tx('Repetició evitada','Duplicate skipped'),theme: tx('Aplica el tema','Apply theme'), photo: tx('Cerca una foto','Find photo'), insert: tx('Afegeix', 'Insert'), replace: tx('Reescriu', 'Rewrite'),
      delete: tx('Elimina', 'Delete'), read: tx('Llegeix', 'Read'), set_cells: tx('Edita cel·les', 'Edit cells'),
    };
    box.innerHTML = '<div class="dai-head"><span class="dai-mark" aria-hidden="true"></span><div class="dai-name"><strong>Gregal</strong><small>' +
      esc(formats[ctx.kind] + ' · ' + tx('Edició en directe','Live editing')) + '</small></div>' +
      '<button type="button" class="dai-icon dai-new" title="' + esc(tx('Conversa nova', 'New conversation')) + '" aria-label="' + esc(tx('Conversa nova', 'New conversation')) + '"></button></div>' +
      '<div class="dai-log" role="log" aria-live="polite"></div>' +
      '<form class="dai-form"><div class="dai-sel" hidden><span></span><button type="button" aria-label="' + esc(tx('Treu la selecció', 'Drop the selection')) + '">×</button></div>' +
      '<textarea rows="1" placeholder="' + esc(tx('Demana un canvi o pregunta…', 'Ask for a change or a question…')) + '" aria-label="' + esc(tx('Missatge per a Gregal', 'Message to Gregal')) + '"></textarea>' +
      '<div class="dai-row"><span class="dai-hint">' + esc(tx('Retorn per enviar', 'Enter to send')) + '</span>' +
      '<button type="submit" class="dai-send" aria-label="' + esc(tx('Envia', 'Send')) + '"></button></div></form>';
    const log = box.querySelector('.dai-log'), input = box.querySelector('textarea'), form = box.querySelector('.dai-form');
    const sel = box.querySelector('.dai-sel'), sendBtn = box.querySelector('.dai-send');
    if(ctx.kind!=='sheet' && act.images) {
      pic=document.createElement('button');
      pic.type='button';pic.className='dai-photo';pic.textContent=tx('＋ Imatge','＋ Image');
      pic.onclick=()=>act.images.pickImage(async f=>{
        if(disposed||ctrl||action.value==='ask')return;
        const r=await act.images.upload(f);
        if(r.status!==200)throw new Error(r.body.error||String(r.status));
        if(disposed||box.dataset.doc!==key)return;
        input.value+=(input.value?'\n':'')+tx('Insereix aquesta imatge','Insert this image')+' ('+r.body.path+') ';
        input.dispatchEvent(new Event('input'));
        input.focus();
      });
      box.querySelector('.dai-row').prepend(pic);
    }
    const profile=box.querySelector('.dai-name small');
    const apiPath=withScope('/api/docs/'+encodeURIComponent(ctx.id)+'/ask',ctx.scope);
    async function model(){
      try{
        const r=await act.api(apiPath,{signal:lifetime.signal});
        const j=await r.json();
        if(!r.ok||!j.target||!j.model)throw Error();
        profile.textContent=(j.local?tx('Local','Local'):j.provider)+' · '+j.model;
        profile.title=profile.textContent;
        return j;
      }catch{
        profile.textContent=tx('Model no disponible','Model unavailable');
        return null;
      }
    }
    let ready=model();
    const options=document.createElement('div'),action=document.createElement('select');
    options.className='dai-mode';
    const modeTitle=tx('Permisos del xat','Chat permissions');
    action.setAttribute('aria-label',modeTitle);
    action.title=modeTitle;
    action.append(new Option(tx('Edita el fitxer','Edit the file'),'edit'),new Option(tx('Només consulta','Ask only'),'ask'));
    const photoLabel=document.createElement('label'),allow=document.createElement('input');
    allow.type='checkbox';
    photoLabel.title=tx('Permet a Gregal buscar fotografies públiques a Wikimedia Commons per a aquest fitxer.','Allow Gregal to find public photos on Wikimedia Commons for this file.');
    photoLabel.append(allow,document.createTextNode(tx('Fotos web','Web photos')));
    options.append(action);
    if(ctx.kind!=='sheet')options.append(photoLabel);
    const updateMode=()=>{
      const read=action.value==='ask';
      photoLabel.hidden=read;
      if(pic)pic.hidden=read;
      box.classList.toggle('dai-read',read);
      input.placeholder=read?tx('Pregunta sense canviar el fitxer…','Ask without changing the file…'):tx('Demana un canvi o pregunta…','Ask a question or request an edit…');
      paint();
    };
    action.onchange=updateMode;
    form.before(options);
    const md = typeof self !== 'undefined' ? self.gregalMD : null;
    const render = t => (md ? md.render(t) : esc(t).replace(/\n/g, '<br>'));

    function activity({steps,completed}) {
      if (!steps?.length) return '';
      const rows = '<div class="dai-steps">' + steps.map(x=>'<span class="' + (x.ok ? 'ok':'failed') + '">' + (x.ok ? '✓ ' : '× ') + esc(actions[x.action] || x.action) + (x.source && x.source.startsWith('https://commons.wikimedia.org/') ? ' <a href="'+esc(x.source)+'" target="_blank" rel="noopener noreferrer">'+tx('Font','Source')+'</a>' : '') + '</span>').join('') + '</div>';
      if (!completed || steps.length === 1) return rows;
      const warnings = steps.filter(x=>!x.ok).length;
      const note = warnings === 1 ? tx('1 avís','1 warning') : tx(warnings+' avisos',warnings+' warnings');
      const label = tx(steps.length+' passos',steps.length+' steps') + (warnings ? ' · '+note : '');
      return '<details class="dai-activity"><summary>'+esc(label)+'</summary>'+rows+'</details>';
    }

    function paint() {
      if (disposed || box.dataset.doc !== key || input !== box.querySelector('textarea')) return;
      if (!thread.length) {
        const ask=action.value==='ask';
        const start=!ask && act.emptyDeck?.();
        const tips=start?[
          ['Crea 4 diapositives sobre…','Create 4 slides about…'],
          ['Fes una presentació amb fotos sobre…','Make a presentation with photos about…'],
          ['Converteix aquestes notes en diapositives…','Turn these notes into slides…']
        ]:ask?[
          ['Resumeix els punts clau','Summarise the main points'],
          ['Què podria millorar?','What could I improve?'],
          ['Hi ha dades contradictòries?','Are any figures inconsistent?']
        ]:(SUGGEST[ctx.kind]||SUGGEST.doc);
        const greeting=start?tx('Què vols explicar i a qui? Tria un inici o escriu la teva idea.','What’s your topic and audience? Choose a starting point or write your own idea.'):ask?tx('Pregunta sobre el contingut. El fitxer queda en mode de lectura per a Gregal.','Ask about this file. Gregal only has permission to read it.'):
          tx('Treballa amb Gregal en aquest fitxer. Revisa els canvis a mesura que es desen o desfés el torn sencer.','Work with Gregal on this file. Review edits as they are saved or undo the entire turn.');
        log.innerHTML='<div class="dai-empty"><p>'+esc(greeting)+'</p><div class="dai-chips">'+tips.map(s=>'<button type="button">'+esc(s[en?1:0])+'</button>').join('')+'</div></div>';
        log.querySelectorAll('.dai-chips button').forEach(b=>b.onclick=()=>{
          const photos=/(?:fotos|photos)/i.test(b.textContent)&&!allow.checked;
          if(start||photos){
            const prefix=b.textContent.slice(0,-1)+' ';
            const typed=input.value.trim();
            const prior=tips.find(s=>typed.startsWith(s[en?1:0].slice(0,-1)));
            const topic=prior?typed.slice(prior[en?1:0].length-1).trim():typed;
            input.value=start?prefix+topic:b.textContent;
            input.dispatchEvent(new Event('input'));
            photoLabel.classList.toggle('dai-request',photos);
            if(photos){
              allow.focus();
              allow.onchange=()=>{photoLabel.classList.remove('dai-request');input.focus();};
            }else input.focus();
            return;
          }
          send(b.textContent);
        });
        return;
      }
      log.innerHTML = thread.map(m => m.role === 'user'
        ? '<div class="dai-msg dai-user">' + (m.source ? '<span class="dai-quote">↳ ' + esc(m.source.title) + '</span>' : '') + (m.selection ? '<span class="dai-quote">«' + esc(m.selection.slice(0, 140)) + (m.selection.length > 140 ? '…' : '') + '»</span>' : '') + esc(m.text) + '</div>'
        : '<div class="dai-msg dai-bot' + (m.error ? ' dai-error' : '') + '">' +
          activity(m) +
          (m.changed ? '<span class="dai-edits">' + esc(m.changed === 1 ? tx('1 canvi al document', '1 change to the document') : tx(m.changed + ' canvis al document', m.changed + ' changes to the document')) + '</span>' : '') +
          (!m.changed && m.completed && !m.undone ? '<span class="dai-unchanged">' + esc(m.readOnly ? tx('Només consulta','Ask only') : tx('Sense canvis al fitxer','No changes to the file')) + '</span>' : '') +
          (m.undo && !ctrl ? '<button type="button" class="dai-undo">↶ ' + esc(tx('Desfés el torn','Undo turn')) + '</button>' : '') +
          (m.undone ? '<span class="dai-edits">' + esc(tx('Desfet','Undone')) + '</span>' : '') +
          (m.text ? '<div class="dai-text">' + render(m.text) + '</div>' : (m.busy ? '<span class="dai-dots" aria-label="' + esc(tx('Escrivint', 'Writing')) + '"><i></i><i></i><i></i></span>' : '')) + '</div>').join('');
      const undo = log.querySelector('.dai-undo');
      if (undo) undo.onclick = async () => {
        const change = thread.find(m=>m.undo);
        if (!change || ctrl) return;
        undo.disabled = true;
        try {
          if(act.beforeSend&&!await act.beforeSend())throw Error(tx('Resol els canvis pendents abans de desfer.','Resolve pending changes before undoing.'));
          if(disposed||ctrl||!change.undo)return;
          const r = await act.api(withScope('/api/docs/' + encodeURIComponent(ctx.id) + '/undo',ctx.scope), {
            method:'POST', signal:lifetime.signal, headers:{'Content-Type':'application/json'}, body:JSON.stringify({token:change.undo}),
          });
          if (!r.ok) {
            if (r.status===409) delete change.undo;
            throw new Error(r.status===409 ? tx('El document ha canviat o el torn ja no està disponible.', 'The file changed or undo has expired.') : tx('No s’ha pogut desfer.', 'Could not undo.'));
          }
          delete change.undo;
          change.undone = true;
          change.changed = 0;
        } catch(e) { thread.push({role:'assistant', error:true, text:e.message}); }
        paint();
      };
      log.scrollTop = log.scrollHeight;
    }

    // Only the active answer changes while streaming. Render Markdown on
    // completion and keep the reader's scroll position when looking back.
    let frame=0;
    function stream(bot) {
      if(frame||disposed)return;
      frame=requestAnimationFrame(()=>{
        frame=0;
        if(!bot.busy||!bot.text||thread.at(-1)!==bot||disposed)return;
        const stick=log.scrollHeight-log.scrollTop-log.clientHeight<60;
        const row=log.lastElementChild;
        if(!row?.classList.contains('dai-bot'))return;
        let line=row.querySelector('.dai-text');
        if(!line){
          row.querySelector('.dai-dots')?.remove();
          line=document.createElement('div');
          line.className='dai-text dai-streaming';
          row.append(line);
        }
        line.textContent=bot.text;
        if(stick)log.scrollTop=log.scrollHeight;
      });
    }
    function setBusy(on) {
      box.classList.toggle('dai-busy', on);
      action.disabled=allow.disabled=on;
      if(pic)pic.disabled=on;
      sendBtn.setAttribute('aria-label', on ? tx('Atura', 'Stop') : tx('Envia', 'Send'));
    }

    async function send(text, source, create = false) {
      text = String(text || '').trim();
      if (!text || ctrl || disposed) return;
      photoLabel.classList.remove('dai-request');
      if(thread.length>98)thread.splice(0,thread.length-98);
      const selection = picked;
      const base=act.version?.();
      picked = ''; sel.hidden = true;
      const history = thread.filter(m => !m.error && !m.partial && m.text).slice(-12).map(m => ({ role: m.role, text: m.undone ? '[Edit undone by user]' : excerpt(m.text,4200) }));
      const previous=thread.at(-2);
      const resume=previous?.partial && previous.role==='user' && action.value!=='ask' && !thread.at(-1)?.readOnly && /^(segueix|continua|continue|retry|torna-ho a provar)[.!]?$/i.test(text);
      const message=resume && ctx.kind==='deck' && !previous.source && !thread.at(-1).changed ? previous.message||previous.text : text;
      const own={ role:'user',text:message,selection,source,message };
      thread.push(own);
      const bot = { role: 'assistant', text: '', changed: 0, busy:true,readOnly:action.value==='ask',steps:[] };
      thread.push(bot);
      const my = ctrl = new AbortController();
      paint();
      setBusy(true);
      try {
        if(excerpt(text)!==text){
          input.value ||= text;
          throw Error(tx('El missatge supera els 8.000 bytes. Envia’l en parts.','The message is over 8,000 bytes. Split it into parts.'));
        }
        if (act.beforeSend && !await act.beforeSend()) {
          if (!input.value && !create) input.value = text;
          throw new Error(tx('Resol els canvis pendents abans d’enviar la petició.', 'Resolve the pending changes before sending your request.'));
        }
        if (my.signal.aborted) return;
        const chosen=await ready;
        if(!chosen){
          input.value ||= text;
          ready=model();
          throw Error(tx('Revisa la connexió i el model actiu.','Check your connection and active model.'));
        }
        if(my.signal.aborted)return;
        const r = await act.api(apiPath, {
          method: 'POST', headers: { 'Content-Type': 'application/json' }, signal: my.signal,
          body: JSON.stringify({message,history,selection,base_version:act.version?.()||base,target:chosen.target,
            read_only:action.value==='ask',photos:action.value!=='ask'&&allow.checked,source:source&&{id:source.id,scope:source.scope},create}),
        });
        if (!r.ok) {
          if(r.status===409){ready=model();input.value ||= text;}
          const j = await r.json().catch(() => ({}));
          throw new Error(j.error || r.statusText);
        }
        const rd = r.body.getReader(), dec = new TextDecoder();
        let buf = '', streamed = '', complete = false;
        for (;;) {
          const x = await rd.read();
          if (x.done) break;
          let evs;
          [evs, buf] = parseSSE(buf + dec.decode(x.value, { stream: true }));
          let repaint=false;
          for (const ev of evs) {
            if (ev.name === 'token') { streamed += ev.data.token || ''; bot.text = streamed; stream(bot); }
            else if(ev.name==='reset'){streamed='';bot.text='';repaint=true;}
            else if (ev.name === 'undo') { for (const m of thread) delete m.undo; bot.undo = ev.data.token; }
            else if (ev.name === 'tool') {
              bot.steps.push(ev.data);
              bot.changed=ev.data.changed ?? (bot.changed+Number(ev.data.ok&&!['read','photo'].includes(ev.data.action)));
              streamed='';bot.text='';repaint=true;
            }
            else if (ev.name === 'done') { complete = bot.completed = true; bot.changed = ev.data.changed ?? bot.changed; bot.text = ev.data.text || streamed || (bot.changed ? tx('Fet.', 'Done.') : ''); }
            else if (ev.name === 'error') throw new Error(ev.data.error || 'error');
          }
          if(repaint)paint();
        }
        if (!complete) throw new Error(tx('Connexió interrompuda.', 'Connection interrupted.'));
      } catch (e) {
        if (my.signal.aborted) {bot.text=tx('Aturat.', 'Stopped.');bot.error=true;}
        else { bot.error = true; bot.text = e.message || String(e); }
      } finally {
        if(!bot.completed){own.partial=true;bot.partial=true;}
        bot.busy = false;
        if (ctrl === my) ctrl = null;
        if (box.dataset.doc === key && input === box.querySelector('textarea')) setBusy(false);
        paint();
      }
    }

    form.addEventListener('submit', e => {
      e.preventDefault();
      if (ctrl) { ctrl.abort(); return; }
      const t = input.value;
      input.value = '';
      input.style.height = '';
      send(t);
    });
    input.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); form.requestSubmit(); } });
    input.addEventListener('input', () => { input.style.height = ''; input.style.height = Math.min(input.scrollHeight, 180) + 'px'; });
    // El que tinguis seleccionat a la pàgina en entrar al camp: «sobre la selecció».
    input.addEventListener('focus', () => {
      if(skipSelection){skipSelection=false;return;}
      const s=excerpt(act.selection?.());
      if(!s){picked='';sel.hidden=true;}
      if (s) { picked = s; sel.querySelector('span').textContent = tx('Fragment «', 'Selection “') + s.slice(0, 80) + (s.length > 80 ? '…' : '') + tx('»','”'); sel.hidden = false; }
    });
    sel.querySelector('button').addEventListener('click', () => { picked='';sel.hidden=true;skipSelection=true;input.focus(); });
    box.querySelector('.dai-new').addEventListener('click', () => { if (ctrl) ctrl.abort(); picked = ''; sel.hidden = true; thread.length = 0; paint(); input.focus(); });
    updateMode();
    return { send, focus:()=>input.focus(),refreshHints(){if(!thread.length)paint();},destroy(){disposed=true;ctrl?.abort();lifetime.abort();if(frame)cancelAnimationFrame(frame);} };
  }

  return { ai, parseSSE, excerpt };
});
