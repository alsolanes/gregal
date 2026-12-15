// Amplada de la barra lateral a mida: un tirador a la vora dreta de #side que
// s'arrossega (o es mou amb les fletxes) i es recorda a localStorage. Doble clic
// torna a l'amplada del tema. Només a l'escriptori: en pantalla estreta la barra
// és un calaix superposat i té la seva amplada (side-resize.css).
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else { root.gregalSideResize = api; if (root.document) api.mount(root); }
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';
  const MIN = 200, MAX = 520, KEY = 'gregal_side_w', STEP = 16;

  // clamp deixa l'amplada entre MIN i MAX, i mai més de mitja finestra: la
  // conversa ha de continuar cabent al costat.
  function clamp(w, viewport) {
    const top = viewport > 0 ? Math.max(MIN, Math.min(MAX, Math.floor(viewport / 2))) : MAX;
    if (typeof w !== 'number' || !isFinite(w)) return 0;
    return Math.round(Math.max(MIN, Math.min(top, w)));
  }

  // parse llegeix el valor desat; 0 = l'amplada del tema.
  function parse(raw, viewport) {
    const n = parseInt(raw, 10);
    return n > 0 ? clamp(n, viewport) : 0;
  }

  function mount(win) {
    const doc = win.document;
    const start = () => {
      const side = doc.getElementById('side');
      if (!side || side.querySelector('.side-resizer')) return;
      const grip = doc.createElement('div');
      grip.className = 'side-resizer';
      grip.setAttribute('role', 'separator');
      grip.setAttribute('aria-orientation', 'vertical');
      grip.tabIndex = 0;
      const ca = (doc.documentElement.lang || 'ca').startsWith('ca');
      grip.title = ca ? 'Arrossega per canviar l’amplada · doble clic per restablir-la' : 'Drag to resize · double-click to reset';
      grip.setAttribute('aria-label', ca ? 'Amplada de la barra lateral' : 'Sidebar width');
      side.appendChild(grip);

      const announce = w => {
        grip.setAttribute('aria-valuemin', String(MIN));
        grip.setAttribute('aria-valuemax', String(clamp(MAX,win.innerWidth)));
        const current=clamp(w||side.getBoundingClientRect().width,win.innerWidth);
        grip.setAttribute('aria-valuenow', String(current));
        grip.setAttribute('aria-valuetext', current+' px');
      };
      const apply = w => {
        if (w > 0) { doc.documentElement.style.setProperty('--side-w', w + 'px'); doc.body.classList.add('side-sized'); }
        else { doc.documentElement.style.removeProperty('--side-w'); doc.body.classList.remove('side-sized'); }
        announce(w);
      };
      const save = w => { try { if (w > 0) win.localStorage.setItem(KEY, String(w)); else win.localStorage.removeItem(KEY); } catch (e) {} };
      let stored = '';
      try { stored = win.localStorage.getItem(KEY) || ''; } catch (e) {}
      apply(parse(stored, win.innerWidth));
      grip.setAttribute('aria-controls', 'side');

      let drag = null;
      grip.addEventListener('pointerdown', e => {
        if (e.button !== 0) return;
        drag = { x: e.clientX, w: side.getBoundingClientRect().width, now: 0 };
        grip.setPointerCapture(e.pointerId);
        doc.body.classList.add('side-dragging');
        e.preventDefault();
      });
      grip.addEventListener('pointermove', e => {
        if (!drag) return;
        drag.now = clamp(drag.w + e.clientX - drag.x, win.innerWidth);
        apply(drag.now);
      });
      const end = () => {
        if (!drag) return;
        if (drag.now) save(drag.now);
        drag = null;
        doc.body.classList.remove('side-dragging');
      };
      grip.addEventListener('pointerup', end);
      grip.addEventListener('pointercancel', end);
      grip.addEventListener('dblclick', () => { apply(0); save(0); });
      grip.addEventListener('keydown', e => {
        if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight' && e.key !== 'Home') return;
        e.preventDefault();
        if (e.key === 'Home') { apply(0); save(0); return; }
        const w = clamp(side.getBoundingClientRect().width + (e.key === 'ArrowRight' ? STEP : -STEP), win.innerWidth);
        apply(w); save(w);
      });
      // Una finestra que s'encongeix no pot deixar la barra més ampla que mitja pantalla.
      win.addEventListener('resize', () => {
        if (!doc.body.classList.contains('side-sized')) {announce(0);return;}
        let raw = '';
        try { raw = win.localStorage.getItem(KEY) || ''; } catch (e) {}
        apply(parse(raw, win.innerWidth));
      });
    };
    if (doc.readyState === 'loading') doc.addEventListener('DOMContentLoaded', start); else start();
  }

  return { clamp, parse, mount, MIN, MAX };
});
