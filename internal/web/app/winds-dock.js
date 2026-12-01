// La pestanya dels vents a la vora de l'escriptori (desktop/mascot-window.js,
// mode «vora» del penell flotant). Només a l'app d'escriptori: li diu quin
// vent hi va (el fixat o el de l'última conversa), amb la cara en PNG, el seu
// color i quantes novetats hi ha per llegir, i atén els seus clics: la cara
// obre el vent (o el que t'ha escrit), el «+» una conversa nova amb ell i el
// menú del clic dret en fixa un altre. Res al servidor: tot surt de
// /api/winds, /api/winds/threads i les novetats que ja mira winds.js.
(root => {
  'use strict';
  const bridge = root.gregalDesktop;
  if (!bridge || typeof bridge.mascotWind !== 'function' || typeof bridge.onDock !== 'function') return;
  // Només Gregal Vents té vents: a Gregal Codi la pestanya no hi és (el penell
  // flotant segueix sent penell).
  if (root.gregalProduct !== 'vents') { bridge.mascotWind(null); return; }
  const PIN_KEY = 'gregal_dock_wind';
  const FACE_PX = 80;
  // Al menú del clic dret, com a molt vuit: el fixat, els de les converses recents i la resta.
  const MENU_MAX = 8;
  let winds = [], recent = [], last = '', sent = '', timer = 0, faces = new Map();

  const pinned = () => { try { return root.localStorage.getItem(PIN_KEY) || ''; } catch (_) { return ''; } };
  const setPinned = id => { try { if (id) root.localStorage.setItem(PIN_KEY, id); else root.localStorage.removeItem(PIN_KEY); } catch (_) {} };
  const api = async path => { const r = await root.api(path); if (!r.ok) throw new Error(path + ': ' + r.status); return r.json(); };
  const byId = id => winds.find(w => w.id === id);
  // El vent de la pestanya: el fixat; si no, el de l'última conversa; si no, Gregal.
  const current = () => byId(pinned()) || byId(last) || byId('gregal') || winds[0] || null;

  // Una SVG pintada com a imatge no carrega res de fora: les làmines dels
  // paquets d'avatars (folk, argila…) hi van incrustades.
  async function inlineImages(svg) {
    for (const im of svg.querySelectorAll('image')) {
      const href = im.getAttribute('href') || im.getAttribute('xlink:href') || '';
      if (!href || href.startsWith('data:')) continue;
      const blob = await (await fetch(href)).blob();
      const url = await new Promise((ok, ko) => { const r = new FileReader(); r.onload = () => ok(r.result); r.onerror = ko; r.readAsDataURL(blob); });
      im.setAttribute('href', url);
    }
  }
  // La cara que la barra lateral ensenya (la d'argila de characters.js, o el
  // dibuix de winds.js als paquets que no en tenen) passada a PNG: la
  // finestreta de la vora no carrega res de la web, només una imatge.
  const sleep = ms => new Promise(r => setTimeout(r, ms));
  async function facePNG(w) {
    const key = [w.id, w.color, w.style, w.kit, w.avatar, root.gregalWinds?.avatarTheme?.()].join('|');
    if (faces.has(key)) return faces.get(key);
    let png = '';
    // L'argila canvia la cara al seu lloc quan la làmina és a punt: ha de ser a la pàgina (fora de la vista).
    const box = document.createElement('div');
    box.setAttribute('aria-hidden', 'true');
    box.style.cssText = 'position:fixed;left:-10000px;top:0;width:80px;height:80px;pointer-events:none;';
    try {
      document.body.append(box);
      const drawn = root.gregalWinds.face(w, false, 'idle', 40);
      box.append(drawn);
      const avatar = drawn.getAttribute('data-avatar');
      const clay = root.gregalCharacters && (!avatar || avatar === 'minairo' || avatar === 'pelut');
      if (clay) {
        const out = root.gregalCharacters.play(drawn, w, true);
        if (out !== drawn) box.replaceChildren(out);
        for (let i = 0; i < 40 && box.firstChild && box.firstChild.tagName !== 'CANVAS'; i++) await sleep(100);
      }
      const node = box.firstChild;
      const canvas = document.createElement('canvas');
      canvas.width = canvas.height = FACE_PX;
      const ctx = canvas.getContext('2d');
      if (node.tagName === 'CANVAS') {
        // Un fotograma perquè el llenç tingui la imatge quieta.
        await sleep(120);
        ctx.drawImage(node, 0, 0, FACE_PX, FACE_PX);
      } else {
        await inlineImages(node);
        node.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
        node.setAttribute('width', FACE_PX); node.setAttribute('height', FACE_PX);
        const img = new Image();
        await new Promise((ok, ko) => { img.onload = ok; img.onerror = ko; img.src = 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(new XMLSerializer().serializeToString(node)); });
        ctx.drawImage(img, 0, 0, FACE_PX, FACE_PX);
      }
      png = canvas.toDataURL('image/png');
    } catch (_) { png = ''; }
    box.remove();
    faces.set(key, png);
    return png;
  }

  async function send() {
    const w = current();
    if (!w) return;
    const face = await facePNG(w);
    const info = {
      id: w.id, name: w.name || w.id, color: /^#[0-9a-f]{6}$/i.test(w.color || '') ? w.color : '', face,
      news: root.gregalWinds?.newsCount?.() || 0,
      pinned: byId(pinned()) ? pinned() : '',
      choices: [pinned(), ...recent, 'gregal', ...winds.map(x => x.id)].map(byId)
        .filter((x, i, all) => x && all.indexOf(x) === i).slice(0, MENU_MAX).map(x => ({ id: x.id, name: x.name || x.id })),
    };
    const sig = JSON.stringify({ ...info, face: face.length });
    if (sig === sent) return;
    sent = sig;
    bridge.mascotWind(info);
  }
  const later = () => { clearTimeout(timer); timer = setTimeout(() => send().catch(() => {}), 150); };

  async function refresh() {
    if (typeof root.api !== 'function' || !root.gregalWinds) return;
    const [list, threads] = await Promise.allSettled([api('/api/winds'), api('/api/winds/threads')]);
    if (list.status === 'fulfilled') {
      winds = (list.value.winds || []).filter(w => w && w.id);
      // El tema d'avatars del servidor (el mateix que posa la pàgina dels vents en carregar).
      root.gregalWinds.setAvatarTheme?.(list.value.avatarTheme);
    }
    if (threads.status === 'fulfilled') {
      recent = (threads.value.threads || []).map(th => th.wind).filter(Boolean);
      last = recent[0] || last;
    }
    later();
  }

  bridge.onDock(async msg => {
    if (msg.action === 'pin') { setPinned(msg.id); later(); return; }
    const w = byId(msg.id) || current();
    if (!w) return;
    // Clic a la cara: si aquest vent no t'ha escrit però un altre sí, el que t'ha escrit.
    let id = w.id;
    const waiting = root.gregalWinds?.newsWinds?.() || [];
    if (msg.action === 'open' && !waiting.includes(id) && waiting.length) id = waiting[0];
    last = id;
    try { await root.gregalWindWorkspace?.openFromDock?.(id, msg.action === 'new'); } catch (_) {}
    refresh().catch(() => {});
  });

  function boot() {
    root.gregalWinds?.onNewsChange?.(later);
    // Mira les novetats encara que no s'obri la pàgina dels vents (winds.js no
    // repeteix la consulta si ja la fa la pàgina).
    root.gregalWinds?.watchNews?.();
    refresh().catch(() => {});
    // El vent de l'última conversa canvia en parlar-hi: es torna a mirar de tant en tant i en tornar a la finestra.
    setInterval(() => refresh().catch(() => {}), 120000);
    root.addEventListener('focus', () => refresh().catch(() => {}));
    document.addEventListener('gregal:idioma', later);
  }
  if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', boot);
  else boot();
})(window);
