(function(root,factory){
  const api=factory();
  if (typeof module==='object'&&module.exports) module.exports=api;
  else root.gregalTextTools=api;
})(typeof self!=='undefined'?self:this,function(){
  'use strict';
  function measure(doc) {
    const headings=[];
    let words=0, chars=0;
    doc.descendants((node,pos)=>{
      if(!node.isTextblock)return true;
      if (node.attrs.directive && node.textContent===node.attrs.directive) return false;
      const s=node.textContent;
      chars+=[...s].length;
      words+=(s.match(/[\p{L}\p{N}]+(?:[’'·-][\p{L}\p{N}]+)*/gu)||[]).length;
      if(node.type.name==='heading'&&s.trim())headings.push({level:node.attrs.level, text:s, pos:pos+1});
      return false;
    });
    return {words,chars,headings};
  }

  // Text positions are UTF-16 offsets in ProseMirror. Marks can split a
  // word into several nodes. Objects and paragraph boundaries stop a match.
  function matches(doc, text, sensitive=false) {
    const rows=[];
    if(!text || text.includes('\ufffc'))return rows;
    const pattern=new RegExp(text.replace(/[.*+?^${}()|[\]\\]/g,'\\$&'),sensitive?'gu':'giu');
    doc.descendants((node,pos)=>{
      if(!node.isTextblock)return true;
      const s=node.textBetween(0,node.content.size,'','\ufffc');
      pattern.lastIndex=0;
      for(let hit;(hit=pattern.exec(s));){
        const from=pos+1+hit.index;
        rows.push({from,to:from+hit[0].length});
      }
      return false;
    });
    return rows;
  }
  function replaceMatches(state,rows,replacement) {
    const tr=state.tr;
    for(let i=rows.length-1;i>=0;i--){
      const {from,to}=rows[i];
      if(replacement)tr.replaceWith(from,to,state.schema.text(replacement,state.doc.resolve(from).marksAcross(state.doc.resolve(to))||[]));
      else tr.delete(from,to);
    }
    return tr;
  }

  function editor({box,bar,page,ed,pv,pm,edit,commands,insertAfter,tools}) {
    const {button,element}=window.gregalDocWorkspace;
    const t=edit.tx, main=box.closest('#docsMain'), pane=box.closest('#docsPanel');
    const abort=new AbortController(),signal=abort.signal;
    pv.dom.spellcheck=true;
    pv.dom.setAttribute('data-keep-ctrl-k','');
    pv.dom.setAttribute('lang',t('ca','en'));
    let lastDoc, timer, headings=[], stats, index=0, rows=[], caseSensitive=false;
    const outline=element('nav','gd-outline');
    outline.setAttribute('aria-label',t('Índex del document','Document outline'));
    const ohead=element('div','gd-outline-head');
    const links=element('div','gd-outline-links');
    outline.append(ohead,links);main.prepend(outline);

    const foot=element('footer','gd-foot'), counts=element('span','gd-counts'), selected=element('span','gd-selected');
    const wordButton=button(null,t('Recompte de paraules','Word count'),()=>{counts.classList.toggle('gd-show-chars');});
    wordButton.append(counts);
    const toggle=button('outline',t('Mostra o amaga l’índex','Toggle document outline'),()=>toggleOutline());
    const findBtn=button('search',t('Cerca i substitueix','Find and replace')+' (Ctrl+F)',()=>find());
    const zoom=element('select','gd-zoom');
    zoom.title=t('Escala de la pàgina','Page zoom');zoom.setAttribute('aria-label',zoom.title);
    for(const n of [60,75,90,100,110,125,150,175,200])zoom.append(new Option(n+'%',String(n)));
    zoom.value='100';
    zoom.onchange=()=>{page.style.zoom=String(Number(zoom.value)/100);};
    foot.append(toggle,findBtn,wordButton,selected,zoom);
    pane.append(foot);
    function toggleOutline(open) {
      outline.hidden=open===undefined?!outline.hidden:!open;
      toggle.setAttribute('aria-pressed',String(!outline.hidden));
      main.classList.toggle('gd-outline-open',!outline.hidden);
    }
    ohead.append(element('h2','',t('Índex','Outline')),button('close',t('Tanca l’índex','Hide outline'),()=>toggleOutline(false)));
    toggleOutline(pane.classList.contains('studio')&&window.innerWidth>=1270&&!!page.querySelector('h1,h2,h3'));
    function focusAt(from,to=from) {
      if(from<0||to>ed.state.doc.content.size)return;
      ed.dispatch(ed.state.tr.setSelection(pm.TextSelection.create(ed.state.doc,from,to)).scrollIntoView());
      pv.focus();
    }
    function jump(pos) {
      focusAt(pos);
      pv.domAtPos(pos).node.parentElement?.scrollIntoView?.({block:'center',behavior:'instant'});
      if(main.offsetWidth<900)toggleOutline(false);
    }
    function activeHeading(state) {
      let i=headings.findLastIndex(h=>h.pos<=state.selection.head);
      links.querySelector('[aria-current]')?.removeAttribute('aria-current');
      links.children[i]?.setAttribute('aria-current','location');
    }
    function metrics() {
      if(signal.aborted)return;
      stats=measure(ed.state.doc);
      headings=stats.headings;
      const fmt=n=>n.toLocaleString(t('ca-ES','en-GB'));
      const words=fmt(stats.words)+' '+(stats.words===1?t('paraula','word'):t('paraules','words'));
      const chars=fmt(stats.chars)+' '+t('caràcters','characters');
      counts.replaceChildren(element('span','',words),element('span','',chars));
      wordButton.title=words+' · '+chars;
      wordButton.setAttribute('aria-label',wordButton.title+' · '+t('Recompte de paraules','Word count'));
      links.replaceChildren();
      if(!headings.length)links.append(element('p','gd-empty',t('Aplica un estil de títol perquè aparegui aquí.','Apply a heading style to add it here.')));
      headings.forEach(h=>{
        const link=button(null,h.text,()=>jump(h.pos),h.text);
        link.dataset.level=h.level;
        link.style.setProperty('--level',Math.min(h.level,4)-1);
        links.append(link);
      });
      activeHeading(ed.state);
    }
    const toolbar=element('div','gd-tools');
    const group=(...children)=>{const container=element('div','gd-group');container.append(...children);toolbar.append(container);};
    const select=element('select','gd-block');
    select.title=t('Tipus de paràgraf','Paragraph style');select.setAttribute('aria-label',select.title);
    const styles=['paragraph','h1','h2','h3'];
    for(const name of styles)select.append(new Option(tools[name].getAttribute('aria-label'),name));
    select.onchange=()=>{pv.focus();ed.run(commands[select.value]);};
    const parts=key=>bar.querySelector('.doc-pick-'+key)||toolbar.querySelector('.doc-pick-'+key);
    const insert=key=>bar.querySelector('[data-insert="'+key+'"]');
    group(tools.undo,tools.redo);
    group(select,parts('font'),parts('size'));
    const sizes=parts('size').querySelector('select'),fonts=parts('font').querySelector('select');
    sizes.options[0].textContent='11';fonts.options[0].textContent=t('Del tema','Theme');
    group(tools.bold,tools.italic,tools.underline,tools.strike,parts('color'),parts('bg'));
    group(parts('align'),tools.bullets,tools.numbers,tools.quote);
    const tableButton=insert('table');
    group(tools.link,insert('image'),tableButton);
    const inserts=window.gregalDocInserts?.mount({pane,page,tools,tableButton,pm,ed,pv,edit,signal});
    const cells=element('div','gd-group gd-cells');
    cells.append(...['rowAdd','rowDelete','colAdd','colDelete'].map(insert));toolbar.append(cells);
    const more=element('div','gd-more');
    more.hidden=true;
    const moreBtn=button('more',t('Més eines','More tools'),()=>{more.hidden=!more.hidden;moreBtn.setAttribute('aria-expanded',String(!more.hidden));});
    moreBtn.setAttribute('aria-haspopup','true');moreBtn.setAttribute('aria-expanded','false');
    function hideMenu(){more.hidden=true;moreBtn.setAttribute('aria-expanded','false');}
    const action=(text,run)=>{ const b=button(null,text,()=>{hideMenu();run();},text);b.onmousedown=e=>e.preventDefault();more.append(b); };
    const directive=marker=>{
      pv.focus();
      const schema=ed.state.schema;
      ed.run(insertAfter(schema.nodes.paragraph.create({directive:marker},schema.text(marker)),1+marker.length));
    };
    if(inserts)action(t('Ajusta la imatge seleccionada…','Edit selected image…'),inserts.editImage);
    action(t('Insereix la data','Insert date'),()=>{
      pv.focus();ed.dispatch(ed.state.tr.insertText(new Date().toLocaleDateString(t('ca-ES','en-GB'),{dateStyle:'long'})));
    });
    if(window.gregalPaper && edit.pageSetup)action(t('Configuració de pàgina…','Page setup…'),edit.pageSetup);
    action(t('Salt de pàgina','Page break'),()=>directive('[pagebreak]'));
    action(t('Índex automàtic per a Word','Automatic table of contents for Word'),()=>directive('[TOC]'));
    for(const name of ['rule','code'])action(tools[name].getAttribute('aria-label'),()=>tools[name].click());
    action(t('Esborra el format del text','Clear text formatting'),()=>{
      pv.focus();
      const {from,to,empty}=ed.state.selection;
      ed.dispatch(empty?ed.state.tr.setStoredMarks([]):ed.state.tr.removeMark(from,to));
    });
    action(t('Cerca i substitueix','Find and replace'),()=>find(true));
    document.addEventListener('pointerdown',e=>{if(!more.contains(e.target)&&!moreBtn.contains(e.target))hideMenu();},{signal});
    document.addEventListener('keydown',e=>{if(e.key==='Escape'&&!more.hidden){hideMenu();moreBtn.focus();}},{signal});
    for(const child of [...bar.children]){
      // Keep native colour inputs and the image chooser mounted.
      for(const field of child.querySelectorAll('input[type=color],input[type=file]'))bar.append(field);
      child.remove();
    }
    bar.classList.add('gd-toolbar');
    const controls=element('div','gd-controls');
    controls.append(toolbar,moreBtn);bar.append(controls,more);
    const search=element('form','gd-find'), term=element('input'), value=element('input');
    const result=element('output'), replacement=element('div','gd-row'), caseButton=button(null,t('Distingeix majúscules','Match case'),()=>{
      caseSensitive=!caseSensitive;caseButton.setAttribute('aria-pressed',String(caseSensitive));scan();
    },'Aa');
    search.onsubmit=e=>{e.preventDefault();step(1);};
    search.hidden=true;search.setAttribute('role','search');
    term.type='search';term.autocomplete='off';term.placeholder=t('Cerca al document','Find in document');
    value.type='text';value.autocomplete='off';value.placeholder=t('Substitueix per…','Replace with…');
    term.maxLength=1000;value.maxLength=4000;
    for(const f of [term,value])f.setAttribute('aria-label',f.placeholder);
    const toggleReplace=button(null,t('Mostra o amaga la substitució','Toggle replace'),()=>{replacement.hidden=!replacement.hidden;if(!replacement.hidden)value.focus();},t('Substitueix','Replace'));
    const row=element('div','gd-row');
    row.append(term,result,caseButton,button('left',t('Anterior','Previous match'),()=>step(-1)),button('right',t('Següent','Next match'),()=>step(1)),toggleReplace,button('close',t('Tanca la cerca','Close search'),closeSearch));
    replacement.append(value,button(null,t('Substitueix la coincidència','Replace match'),()=>replace(false),t('Una','One')),
      button(null,t('Substitueix-ho tot','Replace all'),()=>replace(true),t('Totes','All')));
    search.append(row,replacement);bar.append(search);
    search.onkeydown=e=>{
      if(e.key==='Escape'){ e.stopPropagation();e.preventDefault();closeSearch(); }
      else if(e.key==='Enter'){e.preventDefault();if(e.target===value)replace(false);else step(e.shiftKey?-1:1);}
    };
    let correction;
    function showSuggestion(item) {
      if(!correction&&!item)return;
      if(item&&correction?.id===item.id&&correction.doc===ed.state.doc)return;
      const selection=item&&!item.stale&&ed.checkSuggestion(item);
      correction=selection?{...selection,id:item.id,doc:ed.state.doc}:null;
      pv.setProps({decorations});
    }
    const oldDecorations=pv.props.decorations;
    function decorations(state) {
      const defs=oldDecorations?.(state)?.find()||[];
      state.doc.forEach((node,pos)=>{
        if(node.attrs.directive&&node.textContent===node.attrs.directive){
          const br=node.attrs.directive.toLowerCase()==='[pagebreak]';
          defs.push(pm.Decoration.node(pos,pos+node.nodeSize,{class:br?'gd-pagebreak':'gd-toc','data-label':br?t('Salt de pàgina','Page break'):t('Índex automàtic','Table of contents')}));
        }
      });
      if(correction?.doc===state.doc){
        defs.push(pm.Decoration.inline(correction.from,correction.to,{class:'gd-proposed-range'}));
      }
      if(!search.hidden&&rows.length){
        // Keep the number of DOM decorations bounded on broad searches.
        const start=Math.max(0,index-240);
        for(let i=start;i<Math.min(rows.length,start+500);i++) {
          const r=rows[i];
          if (r.to<=state.doc.content.size)defs.push(pm.Decoration.inline(r.from,r.to,{class:i===index?'gd-current':'gd-hit'}));
        }
      }
      return defs.length?pm.DecorationSet.create(state.doc,defs):null;
    }
    function mark(scroll) {
      result.value=term.value?((rows.length?index+1:0)+' / '+rows.length):'';
      pv.setProps({decorations});
      if(scroll&&rows.length)page.querySelector('.gd-current')?.scrollIntoView({block:'center',inline:'nearest'});
    }
    function scan(scroll=true) {
      rows=matches(ed.state.doc,term.value,caseSensitive);
      index=0;mark(scroll);
    }
    function step(direction){if(rows.length){index=(index+direction+rows.length)%rows.length;mark(true);}}
    function replace(all) {
      if(!rows.length)return;
      const changes=all?rows:[rows[index]];
      if(changes.length>5000 || changes.length*value.value.length>2000000){
        edit.error(t('Hi ha massa coincidències. Concreta més la cerca.','Too many matches. Narrow your search.'));return;
      }
      const next=changes.at(-1).from+value.value.length;
      ed.dispatch(replaceMatches(ed.state,changes,value.value));
      rows=matches(ed.state.doc,term.value,caseSensitive);
      index=all?0:Math.max(0,rows.findIndex(r=>r.from>=next));
      mark(true);
    }
    term.oninput=()=>scan();
    function find(showReplace=false) {
      const {from,to}=ed.state.selection;
      if(to>from&&to-from<160)term.value=ed.state.doc.textBetween(from,to,' ');
      search.hidden=false;replacement.hidden=!showReplace;
      term.focus();term.select();scan();
    }
    function closeSearch(){
      search.hidden=true;
      const match=rows[index];
      rows=[];mark(false);
      if (match) focusAt(match.from,match.to);
      else pv.focus();
    }

    function selection(){
      const st=ed.state, {from,to,$head}=st.selection;
      return {block:st.doc.maybeChild($head.index(0))?.attrs.id||'',quote:st.doc.textBetween(from,to,' ').trim()};
    }
    function locateSuggestion(item){
      const target=ed.checkSuggestion(item);
      if(!target)return false;
      focusAt(target.from,target.to);
      return true;
    }
    function locate({block,quote}){
      const found=matches(ed.state.doc,quote,true);
      const hit=found.find(r=>{const p=ed.state.doc.resolve(r.from);return ed.state.doc.maybeChild(p.index(0))?.attrs.id===block;})||found[0];
      if(!hit)return false;
      focusAt(hit.from,hit.to);
      return true;
    }
    function update(state){
      if(correction&&correction.doc!==state.doc)correction=null;
      if(lastDoc!==state.doc){
        lastDoc=state.doc;
        clearTimeout(timer);timer=setTimeout(metrics,180);
        if(!search.hidden)scan(false);
      }
      const head=state.selection.$head.parent;
      select.value=head.type.name==='heading'&&head.attrs.level<=3?'h'+head.attrs.level:'paragraph';
      cells.hidden=head.type.name!=='table_cell';
      const {from,to}=state.selection;
      selected.textContent=to===from?'':t(`${to-from} seleccionats`,`${to-from} selected`);
      activeHeading(state);
    }
    function print() {
      const copy=page.cloneNode(true);
      for(const node of copy.querySelectorAll('.gd-proposed-range'))node.classList.remove('gd-proposed-range');
      for(const helper of copy.querySelectorAll('.ProseMirror-separator,.ProseMirror-gapcursor'))helper.remove();
      for(const node of copy.querySelectorAll('.ProseMirror-selectednode'))node.classList.remove('ProseMirror-selectednode');
      const {headings}=measure(ed.state.doc);
      for(const node of copy.querySelectorAll('.gd-toc')){
        const toc=element('div','gd-print-toc');
        for(const h of headings){
          const entry=element('p','',h.text); entry.style.marginLeft=(h.level-1)*12+'pt';toc.append(entry);
        }
        node.replaceWith(toc);
      }
      return copy;
    }
    lastDoc=ed.state.doc;
    metrics();update(ed.state);mark(false);
    return { selection,locate,locateSuggestion,showSuggestion,find,update,print,toggleOutline,
      destroy(){clearTimeout(timer);abort.abort();outline.remove();foot.remove();main.classList.remove('gd-outline-open');},
    };
  }
  return {editor,matches,measure,replaceMatches};
});
