// A permanent app rail, contextual conversations, and project tools beside chat.
(function(root) {
  'use strict';
  const $=id=>document.getElementById(id);
  const tools={fitxers:['fitxersPage','nav.files'],canvis:['canvisPage','nav.changes'],terminal:['terminalPage','nav.terminal'],navegador:['navegadorPage','nav.browser'],knowledge:['knowledgePage','nav.knowledge']};
  if(root.gregalProduct==='codi') tools.memoria=['memoriaPage','nav.memory'];
  const title=key=>root.gregalT?.(key)||key;
  const body=$('toolDockBody');
  let opener=null;
  for(const [id] of Object.values(tools)) if($(id)) body.append($(id));
  if(tools.memoria) {
    const tab=document.createElement('button');tab.type='button';tab.dataset.view='memoria';tab.dataset.i18n='nav.memory';tab.textContent=title('nav.memory');
    tab.onclick=()=>root.gregal.setView('memoria');
    $('toolDock').querySelector('.tool-dock-tabs').append(tab);
  }
  // Calma: una sola barra lateral. El rail (destins i «Més») hi entra sota
  // «Nova conversa», el logo fa de capçalera i les eines del peu (dreceres,
  // preferències) van al peu de la barra. Es mouen els mateixos nodes: els
  // gestors i els selectors (#navRail [data-view]) continuen funcionant.
  const side=$('side'), rail=$('navRail');
  if(side && rail) {
    const brand=side.querySelector('.brand'), quick=side.querySelector('.side-quick'), foot=side.querySelector('.side-foot');
    const logo=rail.querySelector('.rail-brand');
    if(brand && logo) {
      logo.insertAdjacentHTML('beforeend', root.gregalProduct==='vents' ? '<span>Gregal Vents</span>' : root.gregalProduct==='jocs' ? '<span>Gregal Jocs</span>' : '<span>Gregal</span>');
      brand.prepend(logo);
      const sp=document.createElement('span'); sp.className='calma-sp'; logo.after(sp);
      if($('sideCompact')) sp.after($('sideCompact'));
    }
    if(quick) quick.after(rail);
    if(foot) {
      const tools=document.createElement('div'); tools.className='calma-tools';
      for(const id of ['keysBtn','prefsBtn']) if($(id)) tools.append($(id));
      foot.append(tools);
    }
    const neta=root.gregalProduct==='codi';
    if(neta) barraNeta(side, rail, quick, foot);
    const more=$('sideMore')?.querySelector('summary');
    const label=()=>{ if(more) more.dataset.label=title(neta ? 'nav.moreTools' : 'nav.more'); };
    label(); document.addEventListener('gregal:idioma',label);
  }
  // Barra neta (Codi, 2026-12-04). A dalt, «Nova conversa» i la cerca; al
  // mig, una sola llista de converses (fixades, projectes i «Altres»); a baix,
  // «Espais», plegable, amb el que es fa servir cada dia i «Més eines» per a la
  // resta; al peu, només el perfil, amb Preferències i les dreceres al seu
  // menú. L'entrada «Xat» s'amaga (CSS): tocar una conversa o «Nova conversa»
  // ja hi porta. Són els mateixos nodes: els gestors no canvien.
  function barraNeta(side, rail, quick, foot) {
    document.body.classList.add('barra-neta');
    const search=document.querySelector('#conversationNav .conv-search');
    if(quick && search) quick.append(search);
    // Mode simple (app/mode-simple.js): el selector Codi|Vents s'amaga i Vents
    // queda com una sola entrada sota «Nova conversa» (CSS: només en simple).
    // Canviar de mode repinta el text del compositor (depèn del mode).
    document.addEventListener('gregal:mode',()=>root.gregal.refresh?.());
    if(quick && root.gregalDesktop?.edition!=='jocs') {
      const vents=document.createElement('a');
      vents.id='sideVents'; vents.className='side-vents'; vents.href='/vents/';
      vents.innerHTML=(root.gregalIcon?.('vents')||'')+'<span data-i18n="product.vents"></span>';
      vents.querySelector('span').textContent=title('product.vents');
      quick.after(vents);
    }
    const main=rail.querySelector('.rail-main'), more=$('sideMore');
    if(main && more) for(const v of ['backlog','memoria','knowledge']) {
      const b=more.querySelector('.nav-item[data-view="'+v+'"]'); if(b) main.append(b);
    }
    const spaces=document.createElement('details');
    spaces.id='sideSpaces'; spaces.className='side-spaces';
    spaces.innerHTML='<summary><span class="side-spaces-ico" aria-hidden="true"></span><span data-i18n="nav.moreTools"></span></summary>';
    spaces.querySelector('[data-i18n]').textContent=title('nav.moreTools');
    const KEY='gregal_side_spaces';
    try { spaces.open=localStorage.getItem(KEY)==='1'; } catch(e) {}
    spaces.addEventListener('toggle',()=>{ try { localStorage.setItem(KEY, spaces.open?'1':'0'); } catch(e) {} });
    spaces.append(rail);
    if(foot) foot.before(spaces); else side.append(spaces);
    // Perfil: el botó de l'avatar obre un menú (app/user-avatar.js el crida).
    const me=$('sideMe');
    if(!foot || !me) return;
    const menu=document.createElement('div');
    menu.id='sideMeMenu'; menu.className='side-me-menu'; menu.setAttribute('role','menu'); menu.hidden=true;
    const item=(btn,key)=>{
      btn.classList.remove('icon-btn'); btn.classList.add('side-me-item'); btn.setAttribute('role','menuitem');
      if(!btn.querySelector('.side-me-label')) btn.insertAdjacentHTML('beforeend','<span class="side-me-label" data-i18n="'+key+'"></span>');
      btn.querySelector('.side-me-label').textContent=title(key);
      btn.addEventListener('click',()=>close());
      menu.append(btn);
    };
    const profile=document.createElement('button');
    profile.type='button'; profile.id='sideMeProfile';
    profile.innerHTML=root.gregalIcon?.('user')||'<svg class="ui-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M12 12a4 4 0 1 0 0-8 4 4 0 0 0 0 8 M4 21a8 8 0 0 1 16 0"/></svg>';
    profile.onclick=async()=>{ const m=await import('./prefs.js'); m.prefs.obre('name'); };
    item(profile,'me.profile');
    if($('prefsBtn')) item($('prefsBtn'),'prefs.title');
    if($('keysBtn')) item($('keysBtn'),'ui.shortcuts');
    // Interruptor del mode desenvolupador (app/mode-simple.js): el mateix que
    // a Preferències. Apagat, Gregal és només una conversa.
    if(root.gregalMode) {
      const dev=document.createElement('button');
      dev.type='button'; dev.id='sideMeDev'; dev.setAttribute('role','menuitemcheckbox');
      dev.innerHTML=(root.gregalIcon?.('sliders')||'')+'<span class="side-me-label" data-i18n="mode.dev"></span><span class="side-me-check" aria-hidden="true">✓</span>';
      dev.querySelector('.side-me-label').textContent=title('mode.dev');
      const sync=()=>dev.setAttribute('aria-checked',String(root.gregalMode.isDev()));
      sync(); document.addEventListener('gregal:mode',sync);
      document.addEventListener('gregal:idioma',()=>{ dev.querySelector('.side-me-label').textContent=title('mode.dev'); });
      dev.classList.add('side-me-item','side-me-dev');
      dev.addEventListener('click',()=>{ root.gregalMode.toggle(); close(); });
      menu.append(dev);
    }
    foot.querySelector('.calma-tools')?.remove();
    foot.append(menu);
    me.setAttribute('aria-haspopup','menu'); me.setAttribute('aria-expanded','false');
    function close(){ if(menu.hidden) return; menu.hidden=true; me.setAttribute('aria-expanded','false'); }
    function open(){ menu.hidden=false; me.setAttribute('aria-expanded','true'); menu.querySelector('button')?.focus(); }
    root.gregalMeMenu={toggle(){ menu.hidden ? open() : close(); }, close};
    document.addEventListener('click',e=>{ if(!menu.hidden && !menu.contains(e.target) && !me.contains(e.target)) close(); });
    document.addEventListener('keydown',e=>{ if(e.key==='Escape' && !menu.hidden) { close(); me.focus(); } });
  }
  // Capçalera: a la vista només Canvis, Inspector i ⋯; Fitxers i Preview
  // passen al menú ⋯ amb el seu nom (els mateixos botons i gestors).
  const moreMenu=$('moreMenu');
  if(moreMenu) {
    // Gregal Docs també hi va (2026-11-30): a dalt hi havia sis icones del
    // mateix pes i cap amb nom; ara n'hi ha tres (Canvis, Terminal, panell).
    const items=[[document.querySelector('#top .top-meta [data-view="fitxers"]'),'nav.files'],[$('previewToggle'),'menu.preview'],[$('topDocsBtn'),'nav.docs']];
    for(const [b,key] of items.reverse()) if(b) {
      const icon=b.innerHTML;
      b.className='ghost calma-moved';
      b.innerHTML='<span class="calma-ico">'+icon+'</span> <span data-i18n="'+key+'">'+title(key)+'</span>';
      moreMenu.prepend(b);
    }
  }
  // Una sola barra a dalt (Codi): les pestanyes de sessió entren a la
  // capçalera, darrere del xip de la carpeta. Abans eren dues franges de 40 i
  // 48 px amb el nom del projecte repetit. És el mateix node, així que
  // panels.js hi continua pintant igual; a l'escriptori la capçalera passa a
  // fer de barra de títol (index.html) i a Vents no es toca res.
  const tabs=$('sessionTabs'), crumb=document.querySelector('#top .breadcrumb'), wrap=$('wrap');
  if(tabs && crumb && wrap && root.gregalProduct!=='vents') {
    // En pantalla estreta la capçalera ja es reparteix en graella: allà les
    // pestanyes es queden on eren, en una franja a part.
    const ancora=tabs.nextElementSibling, ample=matchMedia('(min-width:761px)');
    const colloca=()=>{
      if(ample.matches) { if(tabs.parentElement!==$('top')) crumb.after(tabs); }
      else if(tabs.parentElement!==wrap) wrap.insertBefore(tabs,ancora);
      const abans=document.body.classList.contains('tabs-inline');
      document.body.classList.toggle('tabs-inline',ample.matches);
      if(abans!==ample.matches) document.dispatchEvent(new Event('gregal:tabs-inline'));
    };
    colloca(); ample.addEventListener('change',colloca);
  }
  const windList=$('windsListCard');
  if(windList) $('windContextNav').append(windList);
  function sync(view) {
    const tool=tools[view];
    if(tool && $('toolDock').hidden) opener=document.activeElement;
    $('toolDock').hidden=!tool;
    document.body.classList.toggle('has-tool-dock',!!tool);
    document.body.classList.toggle('shell-winds',view==='vents');
    // A Vents, el menú és el dels vents també a les pàgines d'eina
    // (Comparticions, Memòria…): abans s'amagava i la barra lateral es
    // quedava amb tres entrades soltes. «shell-winds» continua lligat a la
    // vista, perquè vesteix la zona central; «winds-side», a la barra.
    const sideVents=view==='vents'||root.gregalProduct==='vents';
    document.body.classList.toggle('winds-side',sideVents);
    $('conversationNav').hidden=sideVents;
    $('windContextNav').hidden=!sideVents;
    $('toolDockTitle').textContent=tool?title(tool[1]):'';
    if(tool) rememberTool(view);
    const panel=$('inspToggle');
    if(panel && tools[lastTool()]) panel.setAttribute('aria-pressed',tool?'true':'false');
  }
  // El panell dret (Fitxers, Canvis, Terminal…) es plega i es torna a obrir
  // amb el botó ▥ de dalt a la dreta, com la barra esquerra amb el seu: abans
  // només hi havia la × i, per tornar-lo a obrir, calia saber quina icona era.
  // Torna a la pestanya on eres; si encara no n'has obert cap, ▥ fa el que
  // feia (l'inspector de la sessió).
  function lastTool() { try { return localStorage.getItem('gregal_last_tool')||''; } catch(e) { return ''; } }
  function rememberTool(view) { try { localStorage.setItem('gregal_last_tool',view); } catch(e) {} }
  const panelBtn=$('inspToggle');
  if(panelBtn) {
    const inspector=panelBtn.onclick;
    panelBtn.onclick=e=>{
      const now=root.gregal.viewActual();
      if(tools[now]) { closeTool(); panelBtn.setAttribute('aria-pressed','false'); return; }
      const last=lastTool();
      if(tools[last]) { root.gregal.setView(last); return; }
      if(inspector) inspector.call(panelBtn,e);
    };
  }
  root.gregalShell={isTool:view=>!!tools[view],sync};
  function closeTool() { root.gregal.setView('agent'); if(opener?.isConnected) opener.focus(); }
  $('toolDockClose').onclick=closeTool;
  $('shellProject').onclick=()=>$('activeWorkspace').click();
  document.addEventListener('click',event=>{
    if(root.gregal?.viewActual?.()==='vents' && event.target.closest('#ventsPage, #windContextNav')) {
      root.gregalWindClickActive=true;
      queueMicrotask(()=>{root.gregalWindClickActive=false;});
    }
  },true);
  document.querySelector('.rail-brand').onclick=e=>{e.preventDefault();root.gregal.setView('agent');};
  document.addEventListener('gregal:idioma',()=>sync(root.gregal.viewActual()));
  document.addEventListener('click',e=>{ if(!$('sideMore').contains(e.target) || e.target.closest('#sideMore button')) $('sideMore').open=false; });
  document.addEventListener('keydown',e=>{
    if(e.key==='Escape' && $('sideMore').open) { $('sideMore').open=false; $('sideMore').querySelector('summary').focus(); return; }
    if(e.key==='Escape' && !$('toolDock').hidden && !e.defaultPrevented && e.target.tagName!=='TEXTAREA' && e.target.tagName!=='INPUT') {
      closeTool();
    }
  });
  root.gregal.setView(root.gregal.viewActual());
  // La barra ja té el logo, el rail i les eines al seu lloc: es pot mostrar.
  document.documentElement.classList.add('shell-ready');
})(window);
