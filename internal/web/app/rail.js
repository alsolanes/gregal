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
    docs: 'M13 4v16 M17 4v16 M19 4h-9.5a4.5 4.5 0 0 0 0 9H13',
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
      { id: 'notes', key: 'notes.title', alt: 'Notes', premut: () => document.body.classList.contains('qn-on'),
        clic: () => window.gregalQuickNotes && window.gregalQuickNotes.toggle() },
    ];
    if (!window.gregalDesktop) llista.unshift({ id:'general', key:'product.general', alt:'General', clic:()=>{if (PRODUCT_ACTUAL === 'general') tancaDocs(); else location.href='/';} });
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

  function boto(el) {
    const b = document.createElement('button');
    b.type = 'button';
    b.className = 'rail-btn';
    b.dataset.rail = el.id;
    b.innerHTML = '<svg viewBox="0 0 24 24" width="18" height="18" fill="none" stroke="currentColor" '
      + 'stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">'
      + '<path d="' + ICONES[el.id] + '"/></svg>';
    b.addEventListener('click', el.clic);
    return b;
  }

  const nav = document.createElement('nav');
  nav.id = 'spaceMenu';
  nav.setAttribute('popover','auto');
  const botons = elements().map(el => {
    const b = boto(el);
    const label = document.createElement('span');
    b.append(label);
    b.addEventListener('click', () => nav.hidePopover(), true);
    nav.append(b);
    return {el,b,label};
  });
  document.body.append(nav);
  let anchor;
  function pinta() {
    nav.setAttribute('aria-label', T('rail.label','Espais de Gregal'));
    for (const {el,b,label} of botons) {
      label.textContent = el.id === 'docs' ? 'Gregal Docs' : T(el.key,el.alt);
      if (el.actiu) b.setAttribute('aria-current', el.actiu() ? 'page' : 'false');
      if (el.premut) b.setAttribute('aria-pressed',String(el.premut()));
    }
  }
  nav.addEventListener('beforetoggle', e => anchor?.setAttribute('aria-expanded',String(e.newState === 'open')));
  nav.addEventListener('keydown', e => {
    const i = botons.findIndex(({b}) => b === document.activeElement);
    const n = botons.length;
    const dest = {ArrowDown:(i+1)%n, ArrowUp:(i+n-1)%n, Home:0, End:n-1}[e.key];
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
      nav.style.left = Math.max(8,Math.min(innerWidth-248,r.left))+'px';
      nav.style.top = r.bottom+6+'px';
      nav.style.maxHeight = Math.max(80,innerHeight-r.bottom-16)+'px';
      nav.showPopover();
      (nav.querySelector('[aria-current="page"]') || nav.firstChild).focus({preventScroll:true});
    });
    return b;
  }
  window.gregalSpaces = {trigger};
  if (!document.documentElement.classList.contains('general-web')) document.querySelector('#top #menu')?.after(trigger());
  document.addEventListener('gregal:idioma', () => {
    document.querySelectorAll('.space-trigger').forEach(b => {
      b.title = T('rail.label','Espais de Gregal');
      b.setAttribute('aria-label',b.title);
    });
    pinta();
  });
})();
