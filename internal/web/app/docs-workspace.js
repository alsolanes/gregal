// Shared review tools in the panel, full screen and separate document window.
(function(root) {
  'use strict';
  const paths = {
    star:'M12 2.8 15 9l6.8 1-4.9 4.7 1.1 6.7-6-3.1-6 3.1 1.2-6.7L2.3 10 9 9z',
    check:'M2 14a5 5 0 0 1 4-5 7 7 0 0 1 13 1 5 5 0 0 1-1 10H7a5 5 0 0 1-5-6 M8 14l3 3 5-6',
    history:'M3 11a9 9 0 1 1 2 7M3 4v7h7M12 7v5l3 2',
    comment:'M4 4h16v13H9l-5 4zM8 9h8M8 13h5',
    rename:'M14 5l5 5M4 20l5-1L21 7l-4-4L5 15z',
    close:'M6 6l12 12M6 18 18 6',
    paper:'M5 2h10l4 4v16H5zM14 2v5h5M8 11h8M8 15h8M8 19h5',
    print:'M6 9V3h12v6M6 17H3V9h18v8h-3M6 14h12v7H6zM17 11.5h1',
    save:'M5 3h12l4 4v14H3V3h2M8 3v6h8V3M7 21v-7h10v7',
    delete:'M4 7h16M9 7V4h6v3M6 7l1 14h10l1-14M10 10v7M14 10v7',
    done:'M4 12l5 5L20 6',
    search:'M18 10a7.5 7.5 0 1 1-15 0 7.5 7.5 0 0 1 15 0M16 16l5 5',
    outline:'M4 5h16M4 10h10M4 15h13M4 20h8',
    more:'M5 12h.2M12 12h.2M19 12h.2',
    left:'M15 5l-7 7 7 7', right:'M9 5l7 7-7 7',
    back:'M4 12h16M10 5l-7 7 7 7',
    insert:'M12 4v16M4 12h16',
    retry:'M20 5v6h-6M4 19v-6h6M5 10a7.5 7.5 0 0 1 14-2l1 3M4 13l1 3a7.5 7.5 0 0 0 14-2',
    folder:'M3 5h6l2 2h10v13H3zM4 11h16',
    play:'M3 4h18v13H3zM8 21h8M12 17v4M10 8l5 2.5L10 13z',
    duplicate:'M8 8h13v13H8zM3 15V3h12',
    up:'M6 14l6-6 6 6',down:'M6 10l6 6 6-6',
    rail:'M3 4h18v16H3zM9 4v16M3 12h6',
    undo:'M9 5l-6 6 6 6M4 11h10a6 6 0 0 1 6 6v2',
    redo:'M15 5l6 6-6 6M20 11H10a6 6 0 0 0-6 6v2',
    fullscreen:'M4 9V4h5M15 4h5v5M20 15v5h-5M9 20H4v-5',
    laser:'M4 20l9-9M9 20l6-6-5-5-6 6zM15 3v3M21 9h-3M21 3l-3 3',
    notes:'M4 4h16v12l-4 4H4zM16 20v-4h4M8 8h8M8 12h6',
    pause:'M7 5h3v14H7zM14 5h3v14h-3z',
    resume:'M7 4v16l13-8z',
    blank:'M3 5h18v14H3zM7 9h10v6H7z',
    data:'M4 4h16v16H4zM4 9h16M9 4v16M4 14h16',
  };
  function element(tag, cls, text) {
    const e = document.createElement(tag);
    if (cls) e.className = cls;
    if (text !== undefined) e.textContent = text;
    return e;
  }
  function icon(name) {
    const e = document.createElementNS('http://www.w3.org/2000/svg', 'svg');
    e.setAttribute('viewBox','0 0 24 24');
    e.setAttribute('class','gd-icon');
    e.setAttribute('aria-hidden','true');
    const p = document.createElementNS(e.namespaceURI,'path');
    p.setAttribute('d',paths[name]);
    if (name==='more') p.setAttribute('stroke-width','3.5');
    e.append(p);
    return e;
  }
  function button(name, text, run, label) {
    const b = element('button','gd-button');
    b.type = 'button'; b.title = text; b.setAttribute('aria-label', text);
    if (name) b.append(icon(name));
    if (label) b.append(element('span','',label));
    b.onclick = run;
    return b;
  }
  function labelDate(iso, t) {
    const d = new Date(iso);
    return isNaN(d) ? '' : d.toLocaleString(t('ca-ES','en-GB'),{ day:'numeric', month:'short', year:'numeric', hour:'2-digit', minute:'2-digit' });
  }

  // Print a copy without changing the open editor or its selection. Isolate
  // native print CSS and keep page breaks or one wide page per slide.
  // Electron prints its top-level WebContents. Mount just the prepared
  // document in a shadow tree for the duration of the native save dialog.
  // Its editor IDs and borrowed classes cannot collide with the workspace.
  async function nativePDF(target, pageRule, name, t) {
    if (document.querySelector('[data-gregal-pdf]')) return;
    const host=element('div');
    host.dataset.gregalPdf='true';
    const shadow=host.attachShadow({mode:'closed'});
    const rules=element('style');
    rules.textContent=[...target.styleSheets].map(sheet=>{
      try{return [...sheet.cssRules].map(rule=>rule.cssText).join('\n');}
      catch{return '';}
    }).join('\n');
    const printed=target.body.cloneNode(true);
    shadow.append(rules,printed);
    const isolate=element('style');
    isolate.textContent=`
      [data-gregal-pdf]{display:none!important}
      @media print {
        ${pageRule}
        html,body,html body [data-gregal-pdf]{
          display:block!important;position:static!important;overflow:visible!important;
          height:auto!important;min-height:0!important;max-height:none!important;
          width:auto!important;min-width:0!important;max-width:none!important;
          transform:none!important;border:none!important;margin:0!important;padding:0!important;
          background:#fff!important;color:#202d38!important;print-color-adjust:exact;-webkit-print-color-adjust:exact
        }
        html body>:not([data-gregal-pdf]),html body::before,html body::after{display:none!important}
      }`;
    const original=document.title;
    document.head.append(isolate);
    document.body.append(host);
    try {
      document.title=name;
      await Promise.all([...shadow.querySelectorAll('img')].map(img=>img.decode?.().catch(()=>{})));
      const reply=await window.gregalDesktop.saveDocPDF(name);
      if(reply?.error==='changed')throw Error(t('El fitxer de destinació ha canviat. Tria un altre nom.','The destination file changed. Choose a new name.'));
      if(reply?.error==='extension')throw Error(t('Desa el fitxer amb l’extensió .pdf.','Use a .pdf extension.'));
      if(!reply?.ok&&!reply?.canceled)throw Error(t('No s’ha pogut desar el PDF. Revisa la carpeta i torna-ho a provar.','Could not save the PDF. Check the folder and try again.'));
    } finally {
      host.remove();isolate.remove();
      if(document.title===name)document.title=original;
    }
  }
  async function printPages(source, name, kind, pageCSS, toPDF, t) {
    const frame = element('iframe','gd-print-frame');
    frame.title = name;
    document.body.append(frame);
    const target = frame.contentDocument;
    target.title = name;
    target.documentElement.dataset.theme='light';
    const ready = [];
    for (const style of document.querySelectorAll('style, link[rel="stylesheet"]')) {
      const copy = style.cloneNode(true);
      if (copy.tagName === 'LINK') ready.push(new Promise(done => { copy.onload = copy.onerror = done; }));
      target.head.append(copy);
    }
    const size = kind === 'deck' ? '280mm 157.5mm' : kind === 'sheet' ? 'A4 landscape' : 'A4';
    const margin = kind === 'deck' ? '0' : kind === 'sheet' ? '12mm' : '20mm';
    const footer=kind==='sheet'?'@bottom-right{content:counter(page) " / " counter(pages);font:9pt Arial;color:#56667a}':'';
    const pageRule = pageCSS || `@page {size:${size};margin:${margin};${footer}}`;
    const style = target.createElement('style');
    style.textContent = `
      ${pageRule}
      html,body,body #docsPanel,body #docsMain,body #docsBody{
        display:block!important;width:auto!important; min-width:0!important; max-width:none!important;
        height:auto!important;min-height:0!important;position:static!important;overflow:visible!important;
        padding:0!important; margin:0!important; border:0!important; background:white!important;
        color:#202d38!important; animation:none!important; transform:none!important;
      }
      html{print-color-adjust:exact;-webkit-print-color-adjust:exact}
      body #docsPanel #docsMain #docsBody.doc-paper .doc-editor{
        --u:1pt; width:auto!important; height:auto!important; min-height:0!important;
        max-width:none!important; margin:0!important; padding:0!important; border:none!important;
        box-shadow:none!important; background:#fff!important; zoom:1!important; color:#202d38!important
      }
      body #docsPanel #docsMain #docsBody .doc-editor.gp-paper::before,
      body #docsPanel #docsMain #docsBody .doc-editor.gp-paper::after{content:none!important}
      body #docsPanel #docsMain #docsBody .doc-editor .ProseMirror{outline:none!important;min-height:0!important}
      h1,h2,h3,h4 {break-after:avoid}
      p {orphans:2; widows:2}
      tr,figure,img,blockquote{break-inside:avoid}
      #docsPanel #docsBody .doc-editor .gd-pagebreak{display:block;break-after:page;line-height:0!important;font-size:0!important;visibility:hidden;height:0;padding:0;margin:0}
      .gd-print-toc{break-inside:avoid}
      .gd-hit,.gd-current{background:none!important;color:inherit!important}
      .gd-slide-page{width:280mm;height:157.49mm;overflow:hidden;position:relative;break-after:page;container-type:inline-size}
      body #docsPanel #docsMain #docsBody .gd-slide-page .slide{border-radius:0;box-shadow:none;width:100%;height:100%}
      .gd-slide-page:last-child{break-after:auto}
      .gd-print-bands{font-family:Arial,sans-serif}
      .gd-print-bands .gd-part+.gd-part{break-before:page}
      .gd-print-bands h2{color:#143e4c;display:flex;align-items:baseline;gap:3mm;justify-content:space-between;font:600 16pt/1.35 Arial;margin:0 0 4mm}
      .gd-print-bands h2 span,.gd-print-bands p{color:#526b77;font:400 10pt/1.4 Arial;white-space:pre-wrap;overflow-wrap:anywhere}
      .gd-print-sheet{font-size:10pt;border-collapse:collapse;table-layout:fixed;width:100%;max-width:100%;margin:0}
      .gd-print-sheet thead{display:table-header-group}
      .gd-print-sheet tbody tr:nth-child(even){background:#f4f8fa}
      .gd-print-sheet td,.gd-print-sheet th{padding:1.6mm;border:1px solid #c8d2dc;white-space:pre-wrap;overflow-wrap:anywhere}
      .gd-print-sheet th{background:#e8eef5;text-align:left}
    `;
    target.head.append(style);
    const outer=element('section'), main=element('main'), paper=element('div');
    outer.id='docsPanel'; main.id='docsMain'; paper.id='docsBody';
    if (kind==='doc') paper.className='doc-paper';
    paper.style.cssText=document.getElementById('docsBody')?.style.cssText || '';
    paper.append(source);
    main.append(paper); outer.append(main); target.body.append(outer);
    for(const n of paper.querySelectorAll('[contenteditable]'))n.removeAttribute('contenteditable');
    for(const n of paper.querySelectorAll('script,object,iframe,button,.gd-noprint'))n.remove();
    const images = [...target.images].map(img=>img.decode?.().catch(()=>{}));
    let cleaned=false;
    const cleanup=()=>{ if (!cleaned) { cleaned=true; frame.remove(); } };
    try {
      await Promise.race([Promise.all([...ready,...images]),new Promise(r=>setTimeout(r,3500))]);
      await target.fonts.ready;
      if (toPDF) return await nativePDF(target,pageRule,name,t);
      frame.contentWindow.addEventListener('afterprint',cleanup,{once:true});
      frame.contentWindow.focus();
      frame.contentWindow.print();
    } finally { if (toPDF) cleanup(); else setTimeout(cleanup,60000); }
  }
  function brief(d) {
    let count=0, lines=[];
    for (const b of d.blocks || []) {
      if (count>10000) break;
      const text=b.slide ? [b.slide.title,b.slide.subtitle,b.slide.body,...(b.slide.bullets||[]),b.slide.left,b.slide.right,b.slide.number,b.slide.caption].filter(Boolean).join('\n') :
        b.name ? [b.name,...Object.entries(b.values || b.cells || {}).slice(0,40).map(([k,v])=> k+'   '+v)].join('\n') : b.md || '';
      count+=text.length;lines.push(text);
    }
    const s=lines.join('\n\n');
    return s.slice(0,10000)+(s.length>10000?'…':'');
  }
  function mount({pane, box, doc, tx:t, edit, view, flush, getTitle, reopen, rename, saveAs}) {
    const kind = doc.kind || 'doc';
    const header = pane.querySelector('header');
    const main = pane.querySelector('#docsMain');
    const list = pane.querySelector('#docsList');
    const abort = new AbortController(), signal=abort.signal;
    let version = doc.version, saving = 'saved', online = true, aux='', lastFocus, serial=0;
    pane.dataset.kind=kind;
    const left=element('div','gd-save-group'), actions=element('div','gd-actions');
    const state=button('check',t('Desa ara','Save now'),async()=>{if(await flush())status('saved',view.version);});
    state.dataset.action='save'; state.classList.add('gd-save');
    const pencil = button('rename',t('Canvia el nom','Rename'),rename);
    left.append(pencil,state);
    header.insertBefore(left,header.querySelector('.ds-spacer'));
    const alert=element('div','gd-toast');
    alert.setAttribute('role','alert'); alert.hidden=true;
    const error = message => {
      if (signal.aborted) return;
      alert.replaceChildren(element('span','',message),button('close',t('Tanca l’avís','Close alert'),()=>{alert.hidden=true;}));
      alert.hidden=false;
    };
    pane.append(alert);
    const reviews=element('aside','gd-reviews'); reviews.hidden=true;
    main.append(reviews);
    let pending=doc.pending_suggestions||0, reloadSuggestions, suggestionTimer, reviewRequest;
    const notesButton=button('comment',t('Comentaris','Comments'),()=>{
      if(aux==='comments'||aux==='suggestions')closePanel();
      else togglePanel(pending?'suggestions':'comments');
    });
    function updateBadge(count=0) {
      if(kind!=='doc')return;
      pending=count;
      const title=t('Comentaris i propostes','Comments and suggestions');
      const detail=pending?' · '+t(`${pending} per revisar`,`${pending} pending`):'';
      notesButton.title=title+detail;
      notesButton.setAttribute('aria-label',title+detail);
      const tab=reviews.querySelector('[data-section="suggestions"]');
      for(const b of [notesButton,tab])if(b) {
        if(pending)b.dataset.pending=String(pending);
        else delete b.dataset.pending;
      }
    }
    updateBadge(pending);

    const versionsButton=button('history',t('Historial de versions','Version history'),()=>togglePanel('versions'));
    async function print(toPDF=false,area) {
      if (!await flush()) return;
      try {
        if(signal.aborted)return;
        const pages=await view.print?.(area);
        if (!pages) throw new Error(t('No hi ha contingut per imprimir.','There is no content to print.'));
        await printPages(pages,getTitle(),kind,paper?.printCSS(),toPDF===true,t);
      } catch(e) { error(e.message); }
    }
    if(kind==='sheet')view.bindPrinter?.(print);
    const printButton=button('print',t('Imprimeix o desa en PDF','Print or save as PDF'),print);
    actions.append(versionsButton,notesButton,printButton);
    header.insertBefore(actions,header.querySelector('#docsTheme'));
    list.ondblclick=rename;
    const labels={
      saving:t('Desant…','Saving…'),pending:t('Pendent de desar','Unsaved'),
      saved:t('Desat','Saved'),conflict:t('Revisa els canvis','Review changes'),
      error:t('Torna a desar','Retry save'),offline:t('Sense connexió','Offline')
    };
    function status(name, v) {
      version=Math.max(version, v || 0);
      if (name) saving=name;
      const code=online?saving:'offline';
      const text=labels[code]||labels.saved;
      if (state.dataset.status!==code) {
        state.dataset.status=code;
        state.replaceChildren(icon(({saved:'check',saving:'retry',pending:'save'})[code]||'retry'),element('span','',text));
      }
      state.title=text+' · v'+version+' · '+t('Desa ara','Save now')+' (Ctrl+S)';
      state.setAttribute('aria-label',state.title);
    }
    status('saved',doc.version);
    const paper=kind==='doc'?root.gregalPaper?.mount({pane,box,doc,api,tx:t,
      version:()=>Math.max(version,view.version||0),flush,signal,status}):null;
    async function api(path,body,method) {
      const r=await edit.api(path,method || (body?'POST':'GET'),body);
      if (r.status!==200) throw new Error(r.status===409?t('Hi ha canvis nous. Revisa el document i torna-ho a provar.','The document changed. Review it and try again.'):r.body.error||'HTTP '+r.status);
      return r.body;
    }
    function closePanel(focus=true) {
      if(aux==='suggestions'){reviewRequest?.abort();view.showSuggestion?.(null);}
      aux=''; serial++; clearTimeout(suggestionTimer); reloadSuggestions=null;
      reviews.hidden=true;reviews.replaceChildren();
      notesButton.setAttribute('aria-pressed','false');
      versionsButton.setAttribute('aria-pressed','false');
      main.classList.remove('gd-reviewing');
      if(focus) lastFocus?.focus?.();
    }
    const hideReviews=()=>{if (aux) closePanel(false);};
    pane.querySelector('#docsAIBtn').addEventListener('click',hideReviews,{capture:true,signal});
    function togglePanel(name,force=false) {
      if (aux===name&&!force) { closePanel(); return; }
      if (!aux) lastFocus=document.activeElement;
      if (aux==='suggestions'){reviewRequest?.abort();view.showSuggestion?.(null);}
      const comments=name==='comments', suggestions=name==='suggestions';
      clearTimeout(suggestionTimer);reloadSuggestions=null;
      aux=name; serial++;
      reviews.hidden=false; main.classList.add('gd-reviewing');
      const title=suggestions||comments&&kind==='doc'?t('Revisió','Review'):comments?t('Comentaris','Comments'):t('Versions','Versions');
      notesButton.setAttribute('aria-pressed',String(comments||suggestions));
      versionsButton.setAttribute('aria-pressed',String(!comments&&!suggestions));
      const heading=element('div','gd-review-head');
      heading.append(element('h2','',title),button('close',t('Tanca','Close'),()=>closePanel()));
      reviews.setAttribute('aria-label',title);
      reviews.replaceChildren(heading);
      if((suggestions||comments)&&kind==='doc') {
        const tabs=element('div','gd-review-tabs');
        for(const [section,label] of [['comments',t('Comentaris','Comments')],['suggestions',t('Propostes','Suggestions')]]) {
          const tab=button(null,label,()=>{if(section!==aux)togglePanel(section);},label);
          tab.setAttribute('aria-pressed',String(section===name));
          tab.dataset.section=section;
          tabs.append(tab);
        }
        reviews.append(tabs);
        updateBadge(pending);
      }
      if(comments) renderComments();
      else if(suggestions)renderSuggestions();
      else renderVersions();
    }
    function renderSuggestions() {
      const current=serial, active=()=>current===serial&&!signal.aborted;
      const saved=view.captureSuggestion();
      import('./docs-suggestions.js').then(module=>{
        if(!active())return;
        reviewRequest=new AbortController();
        reloadSuggestions=module.reviewChanges({saved,view,active,t,api,flush,button,element,labelDate,
          request:edit.api,signal:reviewRequest.signal,
          safe,reviews,error,closePanel,refresh:()=>togglePanel('suggestions',true)});
        reloadSuggestions();
      }).catch(e=>{if(active())error(e.message);});
    }
    function safe(fn) {
      return async e=>{
        const target=e?.currentTarget;
        if(target?.disabled) return;
        if(target) target.disabled=true;
        try { await fn(e); } catch(ex) { error(ex.message || String(ex)); }
        finally { if(target) target.disabled=false; }
      };
    }
    let reloadComments;
    function renderComments() {
      const panelID=serial;
      const saved=view.selection?.()||{};
      const quote=[...(saved.quote||'')].slice(0,480).join('');
      const form=element('div','gd-review-form');
      const field=element('textarea','gd-comment-field');
      field.rows=3;field.maxLength=2400;
      field.placeholder=t('Escriu un comentari…','Write a comment…');
      field.setAttribute('aria-label',t('Comentari nou','New comment'));
      if(quote)form.append(element('blockquote','',quote));
      const entries=element('div','gd-review-list');
      const add=button(null,t('Afegeix el comentari','Add comment'),safe(async()=>{
        if (!field.value.trim()) {field.focus();return;}
        if (!await flush() || serial!==panelID)return;
        const now=view.selection?.();
        const block=saved.block?.startsWith('new:')?now?.block:saved.block;
        const data=await api('/comments',{op:'add',quote,block: block || '',text:field.value});
        if(serial!==panelID)return;
        field.value=''; paint(data.items);
      }),t('Comenta','Comment'));
      add.classList.add('gd-primary');
      field.onkeydown=e=>{if(e.key==='Enter'&&(e.ctrlKey||e.metaKey)) {e.preventDefault();add.click();}};
      form.append(field,add);
      reviews.append(form,entries);
      const paint=items=>{
        entries.replaceChildren();
        const sorted=[...items].reverse().sort((a,b)=>Number(!!a.resolved)-Number(!!b.resolved));
        for(const it of sorted) {
          const card=element('article','gd-review-card');
          card.classList.toggle('gd-resolved',!!it.resolved);
          card.append(element('small','',labelDate(it.at,t)));
          if (it.quote) {
            const anchor=button(null,t('Ves al text','Go to text'),()=>{
              const ok=view.locate?.(it);
              if (!ok) error(t('El text original ha canviat.','The original text has changed.'));
              else if (innerWidth<780)closePanel(false);
            },it.quote);
            anchor.classList.add('gd-anchor');card.append(anchor);
          }
          card.append(element('p','',it.text));
          const change=op=>safe(async()=>{
            if(op==='delete'&&!await (globalThis.gregalConfirm||confirm)(t('Esborres aquest comentari?','Delete this comment?'), {danger:true}))return;
            const data=await api('/comments',{op,id:it.id});
            if (serial===panelID)paint(data.items);
          });
          const done=t('Resol','Resolve'),again=t('Torna a obrir','Reopen');
          const actions=element('div','gd-row');
          actions.append(button(it.resolved?'retry':'done',it.resolved?again:done,change(it.resolved?'reopen':'resolve'),it.resolved?again:done),
            button('delete',t('Esborra el comentari','Delete comment'),change('delete')));
          card.append(actions); entries.append(card);
        }
        if(!items.length)entries.append(element('p','gd-empty',t('Selecciona un fragment per comentar-lo o escriu una nota general.','Select text to comment on it, or add a general note.')));
      };
      reloadComments=safe(async()=>{const r=await api('/comments');if(serial===panelID)paint(r.items);});
      reloadComments();field.focus();
    }
    function renderVersions() {
      const panelID=serial;
      const form=element('div','gd-review-form');
      const input=element('input','gd-version-name');
      input.placeholder=t('Nom de la versió','Version name');
      input.setAttribute('aria-label',input.placeholder);
      input.maxLength=100;
      const entries=element('div','gd-review-list');
      const submit=button('save',t('Desa la versió','Save version'),safe(async()=>{
        if(!input.value.trim()){input.focus();return;}
        if(!await flush() || panelID!==serial)return;
        await api('/versions',{label:input.value,base_version:Math.max(version,view.version||0)});
        if (panelID!==serial)return;
        input.value='';load();
      }),t('Desa la versió','Save version'));
      submit.classList.add('gd-primary');
      input.onkeydown=e=>{if(e.key==='Enter'&&!e.isComposing){e.preventDefault();submit.click();}};
      form.append(input,submit);reviews.append(form,entries);
      const load=safe(async()=>{
        const {items}=await api('/versions');
        if(serial!==panelID)return;
        entries.replaceChildren();
        if (!items.length)entries.append(element('p','gd-empty',t('Gregal desa els canvis automàticament. Posa nom a una versió per poder recuperar-la.','Gregal saves changes automatically. Name a version to come back to it.')));
        for (const it of items) {
          const card=element('article','gd-review-card');
          card.append(element('small','',labelDate(it.at,t)+' · v'+it.version),element('h3','',it.label));
          const preview=element('pre','gd-preview');preview.hidden=true;
          const path='/versions?version='+encodeURIComponent(it.id);
          const row=element('div','gd-row');
          row.append(button(null,t('Previsualitza','Preview'),safe(async()=>{
            if(preview.hidden)preview.textContent=brief(await api(path));
            preview.hidden=!preview.hidden;
          }),t('Veure','View')),
          button('retry',t('Restaura la versió','Restore version'),safe(async()=>{
            if (!await flush() || panelID!==serial)return;
            const expected=Math.max(version,view.version||0);
            if(!await (globalThis.gregalConfirm||confirm)(t(`Vols restaurar «${it.label}»? El contingut actual es desa abans com una versió més de l’historial.`,`Restore “${it.label}”? The current content is saved first as one more version in the history.`)))return;
            await api('/versions',{restore:it.id,base_version:expected,label:t('Abans de restaurar','Before restoring')+' · '+new Date().toLocaleString(t('ca-ES','en-GB'),{day:'numeric',month:'short',hour:'2-digit',minute:'2-digit'})});
            if(serial===panelID)reopen();
          }),t('Restaura','Restore')),
          button('delete',t('Esborra la versió','Delete version'),safe(async()=>{
            if(!await (globalThis.gregalConfirm||confirm)(t(`Esborres la versió «${it.label}»?`,`Delete version “${it.label}”?`), {danger:true}))return;
            await api(path,null,'DELETE');load();
          })));
          const compare=button(null,t('Compara amb la versió actual','Compare with current version'),safe(async()=>{
            const adapter=await import('./docs-compare.js');
            if(signal.aborted||serial!==panelID)return;
            await adapter.compareDialog({api,revision:it,t,flush,signal,reopen});
          }),t('Compara els canvis','Compare changes'));
          compare.classList.add('gd-compare-entry');
          card.append(row,compare,preview);entries.append(card);
        }
      });
      load();input.focus();
    }
    function shortcuts(e) {
      if (signal.aborted || pane.hidden || document.querySelector('dialog[open]') || e.isComposing || e.defaultPrevented) return;
      if (!pane.classList.contains('studio') && !pane.contains(e.target)) return;
      if (e.key==='Escape' && aux) { e.preventDefault();e.stopPropagation();closePanel();return; }
      if (!e.metaKey&&!e.ctrlKey)return;
      const key=e.key.toLowerCase();
      const run=key==='j'&&e.altKey&&kind==='doc'?()=>togglePanel('suggestions',true):key==='s'?(e.shiftKey?saveAs:()=>state.click()):key==='p'?print:key==='m'&&e.altKey?()=>togglePanel('comments',true):
        ['f','h'].includes(key)&&view.find?()=>view.find(key==='h'):key==='k'&&kind==='doc'?()=>box.querySelector('[data-tool=link]')?.click():null;
      if (run) { e.stopPropagation();e.preventDefault();run(); }
    }
    window.addEventListener('keydown',shortcuts,{capture:true,signal});
    window.addEventListener('beforeunload',e=>{if(view.dirty){e.preventDefault();e.returnValue='';}},{signal});
    document.addEventListener('visibilitychange',()=>{if(document.hidden&&view.dirty)flush();},{signal});
    return {
      get version(){return version;},
      print, pdf:root.gregalDesktop?.saveDocPDF?()=>print(true):null, paper:paper?.open, status, error, network(on){online=on;status();},
      history:()=>togglePanel('versions',true),comments:()=>togglePanel('comments',true),
      suggestions:kind==='doc'?()=>togglePanel('suggestions',true):null,
      event(c){
        status(null,c.version);
        if(c.op==='comments'&&aux==='comments')reloadComments?.();
        if(c.op==='suggestions')updateBadge(c.pending_suggestions);
        if(aux==='suggestions'&&['suggestions','replace','delete','insert'].includes(c.op)){
          clearTimeout(suggestionTimer);
          suggestionTimer=setTimeout(()=>reloadSuggestions?.(),120);
        }

        if(c.op==='paper')paper?.receive(c.paper,c.version);
      },
      destroy(){
        abort.abort();closePanel(false);
        delete pane.dataset.kind;
        list.ondblclick=null;
        for(const e of [left,actions,reviews,alert])e.remove();
      },
    };
  }
  root.gregalDocWorkspace={mount,button,element,icon,editor:opts=>root.gregalTextTools?.editor(opts)};
})(window);
