// Selector compartit de la capçalera. Cada vista pot reconstruir el seu botó.
(function () {
  'use strict';
  if (window.gregalDesktop && window.gregalDesktop.edition === 'jocs') return;

  const PRODUCT_ACTUAL = document.documentElement.classList.contains('general-web') ? 'general' : (document.documentElement.dataset.product
    || (typeof PRODUCT !== 'undefined' ? PRODUCT : 'codi'));

  const T = (key, alt) => {
    try {
      const v = typeof window.gregalT === 'function' ? window.gregalT(key) : '';
      if (v && v !== key) return v;
    } catch (e) { /* sense i18n encara: text per defecte */ }
    return alt;
  };

  const ICONES = {
    general: 'M12 2c1 6 4 9 10 10-6 1-9 4-10 10-1-6-4-9-10-10 6-1 9-4 10-10Z',
    codi: 'M4 5h16v14H4z M8 9l3 3-3 3 M13 15h3',
    vents: 'M3 8h10a3 3 0 1 0-3-3 M3 12h15a3 3 0 1 1-3 3 M3 16h7',
    design: 'M12 3l9 5-9 5-9-5z M3 12l9 5 9-5 M3 16l9 5 9-5',
    docs: 'M5 3h9l5 5v13H5Z M14 3v6h5 M9 13h6 M9 17h4',
    persistent: 'M12 12c-2.8-3.8-4.1-5.3-6.1-5.3a5.3 5.3 0 0 0 0 10.6c2 0 3.3-1.5 6.1-5.3s4.1-5.3 6.1-5.3a5.3 5.3 0 0 1 0 10.6c-2 0-3.3-1.5-6.1-5.3Z',
    news: 'M5 5h16v13a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V9h2 M5 5v13c0 1.5-.6 2-1 2 M9 9h4v4H9Z M16 9h2 M16 12h2 M9 16h9',
    notes: 'M5 4h14v10l-6 6H5z M13 20v-6h6',
    navegador: 'M3 12h18 M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18 M12 3c5 5 5 13 0 18-5-5-5-13 0-18',
  };

  // Gregal Docs a pantalla completa (docs-panel.js, mode studio) és un espai
  // més: mentre hi és, és el botó actiu, i Codi o Vents el tanquen.
  const docsOn = () => document.body.classList.contains('docs-studio-on');
  const tancaDocs = () => { if (docsOn() && window.gregalDocs && window.gregalDocs.close) { window.gregalDocs.close(); return true; } return false; };

  // Cada element: id, clau i18n + text per defecte, acció i (opcional) estat actiu.
  function elements() {
    const llista = [
      { id: 'vents', key: 'product.vents', alt: 'Vents', actiu: () => PRODUCT_ACTUAL === 'vents' && !docsOn(),
        clic: () => { if (PRODUCT_ACTUAL !== 'vents') location.href = '/vents/'; else tancaDocs(); } },
      { id: 'codi', key: 'product.codi', alt: 'Codi', actiu: () => PRODUCT_ACTUAL === 'codi' && !docsOn(),
        clic: () => { if (PRODUCT_ACTUAL !== 'codi') location.href = window.gregalDesktop ? '/' : '/codi/'; else tancaDocs(); } },
      { id: 'docs', key: 'nav.docs', alt: 'Docs', actiu: docsOn,
        clic: () => window.gregalDocs && window.gregalDocs.home && window.gregalDocs.home() },
      { id: 'design', key: 'attach.design', alt: 'Estudi gràfic', clic: () => window.gregalDesign?.() },
      { id: 'news', key: 'home.news', alt: 'Notícies', clic: () => window.gregalNews?.open() },
      { id: 'persistent', key: 'home.persistent', alt: 'Persistent', clic: () => window.gregalPersistent?.() },
      { id: 'notes', key: 'notes.title', alt: 'Notes', premut: () => document.body.classList.contains('qn-on'),
        clic: () => window.gregalQuickNotes && window.gregalQuickNotes.toggle() },
    ];
    if (!window.gregalDesktop) llista.unshift({ id:'general', key:'product.general', alt:'General', actiu:()=>PRODUCT_ACTUAL==='general'&&!docsOn(), clic:()=>{if (PRODUCT_ACTUAL === 'general') tancaDocs(); else location.href='/';} });
    llista.push({ id: 'navegador', key: 'nav.browser', alt: 'Navegador',
      clic: () => {
        tancaDocs();
        if (window.gregalAgentBrowser) {
          if (!window.gregalAgentBrowser.shown()) window.gregalAgentBrowser.toggle();
          document.getElementById('agentBrowserUrl')?.focus();
        } else if (PRODUCT_ACTUAL === 'codi') window.gregal?.setView('navegador');
        else {
          try { sessionStorage.setItem('gregal_obre_vista','navegador'); } catch {}
          location.href = window.gregalDesktop ? '/' : '/codi/';
        }
      } });
    return llista;
  }

  function boto(el, b = document.createElement('button')) {
    b.type = 'button';
    b.className = 'rail-btn';
    b.dataset.rail = el.id;
    b.innerHTML = '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" '
      + 'stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'
      + '<path d="' + ICONES[el.id] + '"/></svg>';
    b.onclick = () => {
      // Un canvi d'espai pot descarregar la pàgina. Espera el desament de l'editor.
      if (docsOn() && el.id !== 'docs' && window.gregalDocs?.afterSave)
        return window.gregalDocs.afterSave(el.clic);
      return el.clic();
    };
    return b;
  }

  const nav = document.createElement('nav');
  nav.id = 'spaceMenu';
  nav.setAttribute('popover','auto');
  const info = {
    general:['#008e86','Pregunta i explora','Ask and explore'],
    vents:['#4674de','Delega tasques','Delegate tasks'],
    codi:['#8861db','Programa i prova','Build and test'],
    docs:['#287cc8','Text, fulls i diapositives','Text, sheets and slides'],
    design:['#d44e91','Cartells i imatges','Posters and images'],
    news:['#cf691d','Segueix temes','Follow topics'],
    persistent:['#168756','Treballa per rondes','Work in rounds'],
    notes:['#bd8011','Apunta idees','Capture ideas'],
    navegador:['#61789d','Explora el web','Browse the web']
  };
  const heading=document.createElement('strong');
  nav.append(heading);
  const botons = elements().map(el => {
    const b = boto(el);
    const label = document.createElement('span');
    b.style.setProperty('--space',info[el.id][0]);
    b.append(label,document.createElement('small'));
    b.addEventListener('click', () => nav.hidePopover(), true);
    nav.append(b);
    return {el,b,label};
  });
  document.body.append(nav);
  // Keep the main workspaces discoverable without opening the overflow
  // menu. Both sets use the same routes, including the native desktop URL.
  const shortcuts = [];
  if (PRODUCT_ACTUAL === 'codi' || PRODUCT_ACTUAL === 'vents') {
    const side = document.getElementById('side');
    const strip = document.createElement('nav');
    strip.id = 'studioSpaces';
    for (const id of ['codi', 'vents', 'design', 'docs', 'news', 'persistent']) {
      const {el} = botons.find(item => item.el.id === id);
      const b = boto(el);
      const label = document.createElement('span');
      b.append(label);
      strip.append(b);
      shortcuts.push({el,b,label});
    }
    const brand = side?.querySelector('.brand');
    if (brand) {
      brand.after(strip);
      document.body.classList.add('studio-spaces');
    }
  }
  let anchor;
  function pinta() {
    const en=document.documentElement.lang==='en';
    heading.textContent=en?'Gregal spaces':'Espais de Gregal';
    for(const {b,el} of botons)b.lastElementChild.textContent=info[el.id][en?2:1];
    document.getElementById('studioSpaces')?.setAttribute('aria-label', T('product.switch','Espais'));
    nav.setAttribute('aria-label', T('rail.label','Espais de Gregal'));
    for (const {el,b,label} of [...botons, ...shortcuts]) {
      const full = el.id === 'docs' ? 'Gregal Docs' : el.id==='design' ? (en?'Design studio':'Estudi de disseny') : T(el.key,el.alt);
      label.textContent = b.closest('#studioSpaces') && el.id === 'docs' ? 'Docs' :
        el.id === 'design' && b.closest('#studioSpaces') ? T('home.studio','Estudi') : full;
      b.title = full;
      if (el.actiu) b.setAttribute('aria-current', el.actiu() ? 'page' : 'false');
      if (el.premut) b.setAttribute('aria-pressed',String(el.premut()));
    }
  }
  pinta();
  nav.addEventListener('beforetoggle', e => anchor?.setAttribute('aria-expanded',String(e.newState === 'open')));
  nav.addEventListener('keydown', e => {
    const i = botons.findIndex(({b}) => b === document.activeElement);
    const n = botons.length;
    const cols=getComputedStyle(nav).gridTemplateColumns.split(' ').length;
    const dest = {ArrowDown:i+cols<n?i+cols:i%cols, ArrowUp:i>=cols?i-cols:i+Math.floor((n-1-i)/cols)*cols, ArrowRight:(i+1)%n, ArrowLeft:(i+n-1)%n, Home:0, End:n-1}[e.key];
    if (typeof dest === 'number') { e.preventDefault(); botons[dest].b.focus(); }
    if (e.key === 'Escape') { e.preventDefault(); nav.hidePopover(); anchor?.focus(); }
  });
  nav.addEventListener('focusout', e => {
    if (e.relatedTarget && !nav.contains(e.relatedTarget)) nav.hidePopover();
  });
  window.addEventListener('resize', () => { if(nav.matches(':popover-open')) nav.hidePopover(); });
  function trigger() {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'space-trigger';
    b.setAttribute('aria-controls',nav.id);
    b.setAttribute('aria-expanded','false');
    b.title = T('rail.label','Espais de Gregal');
    b.setAttribute('aria-label',b.title);
    b.innerHTML = '<svg width="20" height="20" viewBox="0 0 20 20" fill="none" stroke="currentColor" stroke-width="1.5" aria-hidden="true"><rect x="2" y="2" width="6" height="6" rx="1.6"/><rect x="2" y="12" width="6" height="6" rx="1.6"/><rect x="12" y="12" width="6" height="6" rx="1.6"/><path fill="var(--accent)" stroke="none" d="M15 0 Q16 4 20 5 Q16 6 15 10 Q14 6 10 5 Q14 4 15 0"/></svg>';
    b.addEventListener('click', () => {
      anchor = b;
      pinta();
      const r = b.getBoundingClientRect();
      nav.style.left = Math.max(8,Math.min(innerWidth-584,r.left))+'px';
      nav.style.top = r.bottom+6+'px';
      nav.style.maxHeight = Math.max(80,innerHeight-r.bottom-16)+'px';
      nav.showPopover();
      (nav.querySelector('[aria-current="page"]') || botons[0].b).focus();
    });
    return b;
  }
  function switcher(docsHome) {
    const group = document.createElement('nav');
    group.className = 'space-switcher';
    group.setAttribute('aria-label', T('product.switch','Espais'));
    if (docsHome) group.classList.add('ds-spaces');
    for (const id of (docsHome ? ['codi','vents','docs'] : ['vents','codi'])) {
      const {el} = botons.find(item => item.el.id === id);
      const button = boto(el, id === 'docs' ? docsHome : undefined);
      const label = id === 'docs' ? 'Docs' : T(el.key,el.alt);
      button.append(Object.assign(document.createElement('span'), {textContent:label}));
      button.setAttribute('aria-label',label);
      button.title = label;
      if (docsHome ? id === 'docs' : el.actiu()) button.setAttribute('aria-current','page');
      group.append(button);
    }
    return group;
  }
  window.gregalSpaces = {trigger,switcher};
  const main=trigger();
  if(PRODUCT_ACTUAL==='general')main.append('General ⌄');
  document.querySelector('#top #menu')?.after(main);
  document.addEventListener('gregal:idioma', () => {
    document.querySelectorAll('.space-trigger').forEach(b => {
      b.title = T('rail.label','Espais de Gregal');
      b.setAttribute('aria-label',b.title);
    });
    pinta();
  });
})();
