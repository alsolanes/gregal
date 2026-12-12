// Mode simple (per defecte) i mode desenvolupador de la web de Gregal Codi.
//
// El mode simple és una conversa neta: una barra amb les converses, un
// compositor mínim i res més a la vista. El mode desenvolupador és la UI de
// sempre (projectes, Espais, Canvis, Terminal, plan first, permisos, raonament,
// backlog…). L'interruptor viu a Preferències i al menú del perfil, es desa a
// localStorage (gregal_dev_mode, que l'escriptori també recorda entre
// servidors) i aquest script l'aplica abans del primer pintat com a classe
// de <html>: html.mode-simple (app/mode-simple.css).
//
// Migració: qui ja feia servir la UI (hi ha alguna clau gregal_* que no sigui
// d'accés ni d'idioma) arrenca en mode desenvolupador i no perd res; una
// instal·lació nova arrenca en mode simple. La decisió es fa un sol cop i es
// desa. Gregal Vents i Gregal Jocs no hi entren: ja tenen la seva pròpia UI.
(function (root) {
  'use strict';
  const KEY = 'gregal_dev_mode';
  // Claus que no diuen res de com s'ha fet servir la UI: l'accés (token,
  // sessió, servidor), l'idioma triat a la pantalla de connexió i el mateix
  // interruptor.
  const SENSE_RASTRE = /(^|_)(token|auth|session|conn|connexio|server|servidor|idioma|dev_mode)(_|$)/;

  const teRastre = claus => (claus || []).some(k => /^gregal/.test(k) && !SENSE_RASTRE.test(k));

  // Pura: què toca ser, i si cal desar-ho. Un valor desat sempre mana.
  function decideix(desat, claus) {
    if (desat === '1') return { dev: true, desa: false };
    if (desat === '0') return { dev: false, desa: false };
    return { dev: teRastre(claus), desa: true };
  }

  const doc = root.document;
  const arrel = doc && doc.documentElement;
  const producte = arrel && arrel.dataset ? arrel.dataset.product : '';
  // Només Codi té mode simple.
  const aplica = !producte || producte === 'codi';

  let dev = true;
  const desa = (typeof root.gregalDesktop === 'object' && root.gregalDesktop && root.gregalDesktop.preferences) || {};
  const llegeix = k => { let v = null; try { v = root.localStorage.getItem(k); } catch (e) {} return v != null ? v : (typeof desa[k] === 'string' ? desa[k] : null); };
  const claus = () => {
    const out = new Set(Object.keys(desa));
    try { for (let i = 0; i < root.localStorage.length; i++) out.add(root.localStorage.key(i)); } catch (e) {}
    return [...out];
  };
  const escriu = v => { try { root.localStorage.setItem(KEY, v ? '1' : '0'); } catch (e) {} };

  function pinta() {
    if (!arrel) return;
    arrel.classList.toggle('mode-simple', aplica && !dev);
    arrel.classList.toggle('mode-dev', aplica && dev);
  }

  // General ja té la seva portada. Entrar a Codi ofereix les eines del
  // projecte des del primer ús, respectant una tria simple desada.
  const decisio = decideix(llegeix(KEY), claus());
  if (decisio.desa && (root.gregalDesktop || root.location?.pathname === '/codi/' || root.location?.pathname === '/codi')) decisio.dev = true;
  dev = arrel?.classList.contains('general-web') ? false : decisio.dev;
  if (aplica && decisio.desa && !arrel?.classList.contains('general-web')) escriu(dev);
  pinta();

  root.gregalMode = {
    KEY,
    applies: aplica,
    decideix,
    teRastre,
    isDev: () => !aplica || dev,
    isSimple: () => aplica && !dev,
    set(v) {
      v = !!v;
      if (v === dev) return;
      dev = v;
      escriu(dev);
      pinta();
      if (doc && typeof root.CustomEvent === 'function') doc.dispatchEvent(new root.CustomEvent('gregal:mode', { detail: { dev } }));
    },
    toggle() { this.set(!dev); },
  };
})(typeof window !== 'undefined' ? window : globalThis);
