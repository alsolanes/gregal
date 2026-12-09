// Barra d'icones de l'esquerra (#appRail): canvia de destí com la barra
// d'activitat d'un IDE. Vents (la portada), Codi (l'espai de programar, amb
// canvis, fitxers, terminal i GitHub), Docs, Notes i Navegador a dalt; la
// configuració a baix. Des dels Vents també es pot programar en un xat amb un
// vent (code-in-vents.js), però Codi té les eines. Script clàssic, sense dependències.
(function () {
  'use strict';
  if (window.gregalDesktop && window.gregalDesktop.edition === 'jocs') return;

  const PRODUCT_ACTUAL = (document.documentElement.dataset.product
    || (typeof PRODUCT !== 'undefined' ? PRODUCT : 'codi'));

  const T = (key, alt) => {
    try {
      const v = typeof window.gregalT === 'function' ? window.gregalT(key) : '';
      if (v && v !== key) return v;
    } catch (e) { /* sense i18n encara: text per defecte */ }
    return alt;
  };

  const ICONES = {
    codi: 'M4 5h16v14H4z M8 9l3 3-3 3 M13 15h3',
    vents: 'M3 8h10a3 3 0 1 0-3-3 M3 12h15a3 3 0 1 1-3 3 M3 16h7',
    docs: 'M13 4v16 M17 4v16 M19 4h-9.5a4.5 4.5 0 0 0 0 9H13',
    notes: 'M5 4h14v10l-6 6H5z M13 20v-6h6',
    navegador: 'M3 12h18 M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18 M12 3c5 5 5 13 0 18-5-5-5-13 0-18',
    config: 'M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6 M12 2v3 M12 19v3 M4.2 4.2l2.1 2.1 M17.7 17.7l2.1 2.1 M2 12h3 M19 12h3 M4.2 19.8l2.1-2.1 M17.7 6.3l2.1-2.1',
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
        clic: () => { if (PRODUCT_ACTUAL !== 'codi') location.href = '/'; else tancaDocs(); } },
      { id: 'docs', key: 'nav.docs', alt: 'Docs', actiu: docsOn,
        clic: () => window.gregalDocs && window.gregalDocs.home && window.gregalDocs.home() },
      { id: 'notes', key: 'notes.title', alt: 'Notes', premut: () => document.body.classList.contains('qn-on'),
        clic: () => window.gregalQuickNotes && window.gregalQuickNotes.toggle() },
    ];
    if (PRODUCT_ACTUAL === 'codi') {
      llista.push({ id: 'navegador', key: 'nav.browser', alt: 'Navegador',
        clic: () => { if (typeof setView === 'function') setView('navegador'); } });
    }
    return llista;
  }

  const CONFIG = { id: 'config', key: 'nav.settings', alt: 'Configuració',
    clic: () => { const b = document.getElementById('prefsBtn'); if (b) b.click(); } };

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

  function construir() {
    if (document.getElementById('appRail')) return;
    const nav = document.createElement('nav');
    nav.id = 'appRail';
    nav.setAttribute('aria-label', T('rail.label', 'Espais de Gregal'));

    const marca = document.createElement('img');
    marca.className = 'rail-brand';
    marca.src = '/app/icon.png';
    marca.alt = '';
    marca.width = 24;
    marca.height = 24;
    marca.draggable = false;
    nav.appendChild(marca);

    const tots = elements().concat([CONFIG]);
    const botons = tots.map(el => ({ el, b: boto(el) }));
    botons.forEach(({ el, b }) => {
      if (el.id === 'config') b.classList.add('rail-bottom');
      nav.appendChild(b);
    });

    function pinta() {
      botons.forEach(({ el, b }) => {
        const text = T(el.key, el.alt);
        b.setAttribute('aria-label', text);
        b.title = text;
        const actiu = el.actiu ? el.actiu() : false;
        b.classList.toggle('active', actiu);
        if (el.actiu) b.setAttribute('aria-current', actiu ? 'page' : 'false');
        if (el.premut) {
          const p = el.premut();
          b.setAttribute('aria-pressed', p ? 'true' : 'false');
          b.classList.toggle('active', p);
        }
      });
    }
    pinta();

    new MutationObserver(pinta).observe(document.body, { attributes: true, attributeFilter: ['class'] });
    document.addEventListener('gregal:idioma', () => {
      nav.setAttribute('aria-label', T('rail.label', 'Espais de Gregal'));
      pinta();
    });

    document.body.insertBefore(nav, document.body.firstChild);
  }

  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', construir);
  else construir();
})();
