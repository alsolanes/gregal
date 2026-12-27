// Authoring shell for the live deck, shared by the separate document window.
(function(root) {
  'use strict';
  function mount({box,edit,render,ctl,slides,els,list,bar,images,tx:t,empty,insert}){
    const {element:el,button}=root.gregalDocWorkspace;
    const abort=new AbortController(),{signal}=abort;
    const thumbs=new Map();
    const tools=el('div','dx-tools'),tray=el('nav','dx-tray'),body=el('div','dx-main');
    const page=el('div','dx-editor'),stage=el('div','dx-canvas'),foot=el('div','dx-foot');
    const card=el('div','dx-notes'),notes=el('textarea','dx-notes-input'),count=el('output','dx-total');
    let position=0,current='',playback,popup,zoom=100,lastOrder='';
    let localEdit=null,notesBase='',notesDirty=false,timer,flight,changedWhileBusy=false;
    const safe=fn=>async(...args)=>{
      try{return await fn(...args);}
      catch(e){if(!signal.aborted)edit.error(e.message||String(e));return false;}
    };
    const flag=(b,on)=>b.setAttribute('aria-pressed',String(!!on));
    const make=(key,title,run,text,icon=key)=>{
      const b=button(icon,title,safe(run),text);
      if(text&&!title.toLowerCase().includes(text.toLowerCase()))b.setAttribute('aria-label',text+' · '+title);
      b.dataset.dx=key;return b;
    };
    const paint=(host,slide)=>{
      host.innerHTML=root.gregalDeckView.slideHTML(slide,render);
      return images(host);
    };
    // Les mostres fan servir el tema i el mateix renderitzador que les diapositives reals.
    function firstSlide(){
      const label=t('Tria la primera diapositiva','Choose the first slide');
      const choices=el('div','dx-layouts');
      for(const [name,slide] of [
        [t('Portada','Title slide'),{layout:'title',title:t('Títol de la presentació','Presentation title'),subtitle:t('Subtítol','Subtitle')}],
        [t('Contingut','Content'),{layout:'content',title:t('Idees clau','Key ideas'),bullets:[t('Punt de partida','Starting point'),t('Proposta','Proposal'),t('Propers passos','Next steps')]}],
        [t('Xifra gran','Big number'),{layout:'big_number',title:t('Resultats','Results'),number:'75%',caption:t('Objectiu assolit','Goal reached')}],
      ]){
        const b=el('button','dx-layout'),sample=el('div','dx-sample');
        b.type='button';b.onclick=()=>insert(slide.layout);
        sample.setAttribute('aria-hidden','true');sample.inert=true;paint(sample,slide);
        b.append(sample,el('span','',name));choices.append(b);
      }
      empty.replaceChildren(el('strong','dx-start',label),choices);
    }
    const size=new ResizeObserver(()=>fit());
    const live=()=>slides.get(ctl.current)?.slide;
    function fit(){
      const room=stage.clientWidth-(stage.clientWidth<520?24:60);
      const toolbar=els.get(ctl.current)?.querySelector('.deck-tools');
      const h=stage.clientHeight-42-(toolbar?toolbar.offsetHeight+parseFloat(getComputedStyle(toolbar).marginBottom):0);
      list.style.setProperty('--dx-size',Math.max(240,Math.min(room,h*16/9)*zoom/100)+'px');
    }
    const showPreview=new IntersectionObserver(events=>{
      for(const row of events){
        if(!row.isIntersecting)continue;
        const id=row.target.dataset.slide;
        const tab=thumbs.get(id);
        if(tab)drawMiniature(tab,id);
      }
    },{root:tray,rootMargin:'240px'});
    function drawMiniature(tab,id){
      const slide=slides.get(id)?.slide;
      if(tab.slide===slide||!slide)return;
      tab.slide=slide;paint(tab.pic,slide);
    }
    function newThumb(id){
      const b=el('button','dx-thumb'),idx=el('span','dx-index'),pic=el('span','dx-thumb-pic');
      b.dataset.slide=id;b.type='button';b.draggable=true;
      pic.setAttribute('aria-hidden','true');pic.inert=true;b.append(idx,pic);
      b.onclick=()=>goto(id);
      b.ondragstart=e=>{
        if(!e.dataTransfer)return;
        e.dataTransfer.effectAllowed='move';e.dataTransfer.setData('application/x-gregal-slide',id);
      };
      b.ondragover=e=>{
        if(!e.dataTransfer?.types.includes('application/x-gregal-slide'))return;
        e.preventDefault();e.dataTransfer.dropEffect='move';b.classList.add('dx-drop');
      };
      b.ondragleave=()=>b.classList.remove('dx-drop');
      b.ondrop=e=>{
        const src=e.dataTransfer?.getData('application/x-gregal-slide');
        b.classList.remove('dx-drop');
        if(!src||!slides.has(src)||src===id)return;
        e.preventDefault();ctl.arrange(src,ctl.order.indexOf(id));
      };
      b.onkeydown=e=>{
        const n={ArrowUp:-1,ArrowDown:1,ArrowLeft:-1,ArrowRight:1}[e.key];
        if(!n)return;
        e.preventDefault();e.stopPropagation();
        const pos=ctl.order.indexOf(id)+n;
        if(e.altKey)ctl.arrange(id,pos);
        else if(ctl.order[pos])goto(ctl.order[pos],true);
      };
      showPreview.observe(b);
      return {b,idx,pic};
    }
    function sync(){
      if(signal.aborted)return;
      const order=ctl.order;
      const id=ctl.current;
      if(order.length&&!slides.has(id)){
        // A remote deletion must not discard an unsaved draft.
        if(notesDirty||localEdit){announceConflict();return;}
        ctl.setFocus(order[Math.min(order.length-1,position)]);return;
      }
      const changed=current!==id;
      current=id;
      const sequence=order.join('/');
      if(lastOrder!==sequence){
        for(const [key,tab] of thumbs)if(!slides.has(key)){
          showPreview.unobserve(tab.b);tab.b.remove();thumbs.delete(key);
        }
        const items=order.map((key,i)=>{
          const tab=thumbs.get(key)||newThumb(key);
          thumbs.set(key,tab);
          tab.idx.textContent=String(i+1);
          return tab.b;
        });
        tray.replaceChildren(...items);lastOrder=sequence;
      }
      position=Math.max(0,order.indexOf(id));
      for(const [key,tab] of thumbs){
        const slide=slides.get(key)?.slide;
        const label=tab.idx.textContent+' · '+(slide?.title||t('Diapositiva','Slide'));
        if(tab.b.title!==label){tab.b.title=label;tab.b.setAttribute('aria-label',label);}
        if(key===id||tab.slide)drawMiniature(tab,key);
        tab.b.setAttribute('aria-current',key===id?'true':'false');
        const host=els.get(key);
        if(host)host.hidden=key!==id;
      }
      const cur=els.get(id);
      if(cur?.dataset.stale)ctl.draw(id);
      if(changed){
        stage.scrollTop=stage.scrollLeft=0;
        requestAnimationFrame(()=>thumbs.get(id)?.b.scrollIntoView({block:'nearest',inline:'nearest'}));
      }
      const available=!!live();
      if(!available && !empty.querySelector('.dx-layouts'))firstSlide();
      tools.classList.toggle('dx-empty',!available);
      if(!notesDirty){
        const value=live()?.notes||'';
        if(notes.value!==value)notes.value=value;
        notesBase=value;
      }
      for(const b of [play,copy,backward,forward,detailsButton,data,notesButton,remove])b.disabled=!available||ctl.busy;
      backward.disabled||=position===0;forward.disabled||=position===order.length-1;
      undo.disabled=!ctl.canUndo(id);redo.disabled=!ctl.canUndo(id,'redo');
      count.textContent=(available?position+1:0)+' / '+order.length;
      card.hidden=!available||notesButton.getAttribute('aria-pressed')==='false';
      foot.hidden=!available;
      tray.hidden=!available||trayButton.getAttribute('aria-pressed')==='false';
      fit();
    }
    const goto=safe(async(id,focus=false)=>{
      if(!slides.has(id)||!await ctl.flush())return false;
      ctl.setFocus(id);
      if(focus)thumbs.get(id)?.b.focus();
      return true;
    });
    const details=safe(async id=>{
      if(!await ctl.flush())return false;
      if(id!==ctl.current)ctl.setFocus(id);
      if(slides.has(id))ctl.open(id);
      return true;
    });
    const present=safe(async (start=false)=>{
      if(playback||!await ctl.flush())return;
      const items=ctl.order.map(id=>({id,slide:slides.get(id).slide}));
      playback=root.gregalDeckPlayer.play({box,items,at:start?0:position,paint,t,done:id=>{
        playback=null;
        if(!signal.aborted)ctl.setFocus(id);
      }});
    });
    async function print(){
      const out=el('div');
      await Promise.all(ctl.order.map(id=>{
        const p=el('div','gd-slide-page');out.append(p);
        return paint(p,slides.get(id).slide);
      }));
      return out;
    }
    const warning=el('div','dx-warning'),warnText=el('span'),keep=make('keep',t('Aplica els meus canvis','Apply my changes'),applyMine,t('Aplica els meus canvis','Apply my changes'),'done');
    warning.setAttribute('role','alert');warning.hidden=true;
    const discard=make('discard',t('Descarta els canvis locals','Discard local changes'),cancel,t('Descarta','Discard'),'close');
    warning.append(warnText,keep,discard);
    function announceConflict(){
      const slide=live();
      keep.hidden=!slide;warning.hidden=false;
      const text=slide&&(localEdit?slide[localEdit.field]:slide.notes);
      warnText.textContent=slide?(t('La versió desada ha canviat.','The saved version has changed.')+' '+String(text||'').slice(0,200)):t('S’ha suprimit la diapositiva. Copia el text abans de descartar els canvis.','Slide deleted. Copy your text before discarding the changes.');
      ctl.status('conflict');
    }
    function applyMine(){
      if(!live())return;
      if(localEdit)localEdit.base=live()[localEdit.field];
      if(notesDirty)notesBase=live().notes||'';
      warning.hidden=true;
      return flush();
    }
    function cancel(){
      clearTimeout(timer);
      notesDirty=false;localEdit=null;warning.hidden=true;
      ctl.clear();ctl.draw(current);sync();ctl.status('saved');
    }
    const fieldText=state=>state.node.innerText.replace(/\r/g,'').trim();
    const same=(lhs,rhs)=>JSON.stringify(lhs)===JSON.stringify(rhs);
    async function apply(){
      if(!warning.hidden)return false;
      if(!localEdit&&!notesDirty)return true;
      if(!live()){announceConflict();return false;}
      const note=notes.value,state=localEdit,saveNote=notesDirty;
      const text=state?fieldText(state):null;
      const value=state?.field==='bullets'?text.split('\n').filter(l=>l.trim()):text;
      const edited=!!state&&!same(value,state.base);
      const noteChanged=saveNote&&note!==notesBase;
      const id=current;
      if(edited||noteChanged){
        const ok=await ctl.update(id,slide=>{
          if((edited&&!same(slide[state.field],state.base))||(noteChanged&&(slide.notes||'')!==notesBase)){
            announceConflict();return null;
          }
          const next={...slide};
          if(edited){
            if(value.length)next[state.field]=value;
            else delete next[state.field];
          }
          if(noteChanged){
            if(note.trim())next.notes=note;
            else delete next.notes;
          }
          return next;
        },t('No s’ha desat la diapositiva','Slide could not be saved'));
        if(!ok||signal.aborted||id!==current)return false;
      }
      if(state&&localEdit===state){
        if(fieldText(state)===text)localEdit=null;
        else{state.base=live()?.[state.field];changedWhileBusy=true;}
      }
      if(saveNote){
        notesBase=live()?.notes||'';
        notesDirty=notes.value!==note;
        if(notesDirty)changedWhileBusy=true;
      }
      if(state&&!localEdit){ctl.clear();ctl.draw(id);}
      sync();
      ctl.status(changedWhileBusy?'pending':'saved');
      return true;
    }
    function flush(){
      clearTimeout(timer);
      if(flight)return flight;
      flight=safe(async()=>{
        do{
          changedWhileBusy=false;
          if(!await apply())return false;
        }while(changedWhileBusy&&!signal.aborted);
        return true;
      })().finally(()=>{flight=null;});
      return flight;
    }
    function inline(node,id){
      if(localEdit||popup||ctl.busy||id!==current)return false;
      let field=node.dataset.box;
      const s=live();
      if(field==='visual'){chart();return true;}
      if(field==='body'&&!s.body&&s.bullets?.length)field='bullets';
      if(field==='subtitle'&&!s.subtitle&&s.body)field='body';
      if(field==='body'&&s.bullets?.length)return false;
      if(!['body','bullets','title','subtitle','caption','number'].includes(field))return false;
      const base=s[field];
      if(!base)return false;
      ctl.clear();
      els.get(id).querySelector('.ds-frame')?.remove();
      localEdit={id,node,field,base};
      node.textContent=Array.isArray(base)?base.join('\n'):base;
      node.classList.add('dx-inline');node.contentEditable='plaintext-only';
      node.setAttribute('role','textbox');
      node.setAttribute('aria-label',t('Text de la diapositiva','Slide text'));
      node.tabIndex=0;
      node.oninput=()=>ctl.status('pending');
      node.onkeydown=e=>{
        if(e.isComposing)return;
        if(e.key==='Escape'){e.preventDefault();e.stopPropagation();cancel();}
        if(e.key==='Enter'&&(e.ctrlKey||e.metaKey||!['body','bullets'].includes(field))){
          e.preventDefault();e.stopPropagation();flush();
        }
      };
      node.onblur=()=>{if(localEdit?.node===node&&!signal.aborted)flush();};
      node.focus({preventScroll:true});
      const selection=getSelection(),range=document.createRange();
      range.selectNodeContents(node);selection.removeAllRanges();selection.addRange(range);
      return true;
    }
    notes.oninput=()=>{
      notesDirty=true;ctl.status('pending');clearTimeout(timer);
      timer=setTimeout(()=>{if(!localEdit)flush();},650);
    };
    notes.onblur=()=>{if(notesDirty&&!signal.aborted)flush();};
    function dismiss(me){
      if(popup&&popup.querySelector('form')===me.form){
        popup.close();popup.remove();popup=null;
      }
    }
    function form(me){
      const pop=popup=el('dialog','dx-form-dialog');
      const preview=el('aside','dx-form-preview'),livePreview=el('div','dx-proof');
      const header=el('header','dx-pop-head');
      const cancel=()=>{
        if(me.saving)return;
        if(ctl.dirty&&!confirm(t('Descartes els canvis de la diapositiva?','Discard slide changes?')))return;
        ctl.cancel();
      };
      const title=t('Edita la diapositiva','Edit slide')+' '+(position+1);
      header.append(el('h2','',title),button('close',t('Tanca','Close'),cancel));
      pop.setAttribute('aria-label',title);
      preview.append(livePreview);
      pop.append(header,preview,me.form);box.append(pop);
      pop.oncancel=e=>{e.preventDefault();cancel();};
      pop.onkeydown=e=>{
        if(e.key.toLowerCase()==='s'&&(e.metaKey||e.ctrlKey)){e.preventDefault();e.stopPropagation();ctl.save();}
      };
      let frame;
      const update=()=>{
        if(frame)return;
        frame=requestAnimationFrame(()=>{
          frame=0;if(!pop.open)return;
          paint(livePreview,ctl.read(me));
          if(!me.saving)ctl.status(ctl.dirty?'pending':'saved');
        });
      };
      for(const type of ['input','change','click'])me.form.addEventListener(type,update);
      const row=me.form.querySelector('.deck-form-buttons');
      if(row)row.querySelector('button:nth-child(2)').onclick=cancel;
      const toggle=el('details','dx-advanced');
      toggle.append(el('summary','',t('Fons i formes','Background and shapes')),...me.form.querySelectorAll('fieldset'));
      me.form.insertBefore(toggle,row);
      // The form rebuilds ordinary fields before this anchor when changing layout.
      me.extrasAt=toggle;
      paint(livePreview,ctl.read(me));
      pop.showModal();
    }
    const duplicate=safe(async()=>{
      if(await ctl.flush()&&live())return ctl.insert('',structuredClone(live()));
    });
    const chart=safe(async()=>{
      if(!await ctl.flush()||!live())return;
      popup=root.gregalSlideData.open({box,edit,t,ctl,slides,paint,onclose:()=>{popup=null;}});
    });
    const perform=fn=>async()=>{if(await ctl.flush())return fn();};
    const trayButton=make('rail',t('Miniatures','Thumbnails'),()=>{flag(trayButton,tray.hidden);sync();});
    const undo=make('undo',t('Desfés','Undo')+' (Ctrl+Z)',perform(()=>ctl.travel(current)));
    const redo=make('redo',t('Refés','Redo')+' (Ctrl+Y)',perform(()=>ctl.travel(current,'redo')));
    const backward=make('up',t('Mou la diapositiva abans','Move slide up'),()=>ctl.arrange(current,position-1));
    const forward=make('down',t('Mou la diapositiva després','Move slide down'),()=>ctl.arrange(current,position+1));
    const copy=make('duplicate',t('Duplica la diapositiva','Duplicate slide')+' (Ctrl+D)',duplicate);
    const remove=make('delete',t('Suprimeix la diapositiva','Delete slide'),perform(async()=>{
      if(!await (globalThis.gregalConfirm||confirm)(t('Vols suprimir la diapositiva?','Delete this slide?'), {danger:true}))return;
      await ctl.drop();
    }));
    const playText=t('Presenta','Present');
    const play=make('play',playText+' (Shift+F5)',()=>present(false),playText);
    const data=make('data',t('Insereix o edita una taula o gràfic','Insert or edit a table or chart'),chart,t('Dades','Data'));
    const detailsButton=make('rename',t('Edita la diapositiva','Edit slide'),()=>details(current),t('Edita','Edit'));
    const notesButton=make('notes',t('Notes del presentador','Speaker notes'),()=>{
      flag(notesButton,card.hidden);sync();
      if(!card.hidden)notes.focus();
    },t('Notes','Notes'));
    const scale=el('select','dx-zoom');
    scale.setAttribute('aria-label',t('Zoom de la diapositiva','Slide zoom'));
    for(const n of [60,80,100,120,150,200])scale.append(new Option(n===100?t('Ajusta','Fit'):n+'%',String(n)));
    scale.value='100';scale.onchange=()=>{zoom=Number(scale.value);fit();};
    const prev=make('left',t('Anterior','Previous'),()=>goto(ctl.order[position-1]));
    const next=make('right',t('Següent','Next'),()=>goto(ctl.order[position+1]));
    const row=el('div','dx-nav');
    row.append(trayButton,undo,redo);
    const adjust=el('div','dx-nav');
    adjust.append(copy,backward,forward,remove);
    const actions=el('div','dx-action-strip');actions.append(row,bar,adjust,detailsButton,data);
    tools.append(actions,play);
    tray.setAttribute('aria-label',t('Diapositives','Slides'));
    flag(trayButton,true);flag(notesButton,true);
    const navi=el('div','dx-nav');
    navi.append(prev,count,next);
    const view=el('div','dx-nav');view.append(scale,notesButton);
    foot.append(navi,el('span','dx-hint',t('Doble clic per editar el text','Double-click to edit text')),view);
    notes.placeholder=t('Escriu les notes del presentador…','Add speaker notes…');
    notes.setAttribute('aria-label',t('Notes del presentador','Speaker notes'));notes.rows=2;
    card.append(notes);
    stage.append(list);page.append(warning,stage,foot,card);body.append(tray,page);
    box.classList.add('dx-deck');
    box.replaceChildren(tools,body);
    size.observe(stage);
    root.addEventListener('keydown',e=>{
      if(signal.aborted||box.closest('#docsPanel')?.hidden||e.isComposing||e.defaultPrevented||document.querySelector('dialog[open]'))return;
      if(!box.closest('#docsPanel')?.classList.contains('studio')&&!box.contains(e.target))return;
      if(e.key==='F5'&&!e.altKey&&!e.ctrlKey&&!e.metaKey){
        e.preventDefault();e.stopPropagation();present(!e.shiftKey);return;
      }
      if(e.target.closest('input,textarea,[contenteditable=true],[contenteditable=plaintext-only],select'))return;
      const mod=e.ctrlKey||e.metaKey,k=e.key.toLowerCase();
      const run=mod?{
        d:duplicate,m:()=>ctl.insert('content'),y:()=>redo.click(),z:()=>e.shiftKey?redo.click():undo.click()
      }[k]:{pageup:()=>prev.click(),pagedown:()=>next.click()}[k];
      if(run&&!e.altKey){e.preventDefault();e.stopPropagation();run();}
    },{signal,capture:true});
    return {
      get dirty(){return !!(localEdit||notesDirty);},
      hold:id=>localEdit?.id===id,
      print,sync,goto,details,form,dismiss,inline,flush,
      destroy(){
        abort.abort();clearTimeout(timer);
        size.disconnect();showPreview.disconnect();
        if(popup){popup.close();popup.remove();}
        playback?.close();
        box.classList.remove('dx-deck');
      }
    };
  }
  root.gregalDeckWorkspace={mount};
})(window);
