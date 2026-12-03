// Text en directe sense batzacades. El model envia els tokens a tandes; si es
// pinten tal com arriben, la resposta avança a salts. gregalReveal(st, text)
// torna el tros que toca mostrar ara: avança cada pas a un ritme que s'adapta
// al que queda (una tanda gran l'atrapa en menys d'un segon) i mai va per davant del que ha
// arribat. st és l'estat de la bombolla ({} per començar); st.more diu si cal
// tornar a pintar. Amb «reduir el moviment», tot de cop.
(function () {
  'use strict';
  const reduce = () => !!(typeof matchMedia === 'function' && matchMedia('(prefers-reduced-motion: reduce)').matches);
  function gregalReveal(st, full, now) {
    full = String(full || '');
    now = now == null ? Date.now() : now;
    if (!(st.shown <= full.length)) st.shown = 0; // text nou o més curt: comença de nou
    if (reduce()) { st.shown = full.length; st.more = false; st.at = 0; return full; }
    const dt = st.at ? Math.min(100, Math.max(0, now - st.at)) : 33;
    st.at = now;
    const behind = full.length - st.shown;
    const rate = Math.max(240, behind / 0.2); // caràcters per segon
    st.shown = Math.min(full.length, st.shown + Math.max(2, rate * dt / 1000));
    let n = Math.floor(st.shown);
    if (n > 0 && n < full.length && /[\uD800-\uDBFF]/.test(full[n - 1])) n++; // no partir un emoji
    st.more = n < full.length;
    if (!st.more) st.at = 0;
    return full.slice(0, n);
  }
  if (typeof window !== 'undefined') window.gregalReveal = gregalReveal;
  if (typeof module !== 'undefined') module.exports = gregalReveal;
})();
