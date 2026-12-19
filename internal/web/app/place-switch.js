// place-switch: a l'escriptori, una xapa a la capçalera de Codi i de Vents, al costat del selector,
// diu on treballes (aquest ordinador o un servidor) i, amb un clic, hi canvia. Un punt de color i el
// nom del lloc, i un menú curt quan la cliques. Al navegador no hi és: allà el lloc és l'adreça.
import { placeInfo, placeText } from './place.js';

// placeMenu: què diu la xapa i què hi ha al menú. Sense DOM, per a les proves.
export function placeMenu(info, en) {
  const L = (ca, eng) => (en ? eng : ca);
  if (info.app !== 'desktop') return null;
  const items = info.places.map(p => ({
    to: p.to,
    label: p.local ? L('Aquest ordinador', 'This computer') : p.label,
    sub: p.local ? L('Local', 'Local') : (p.user ? L('com a ', 'as ') + p.user : L('Servidor', 'Server')),
    kind: p.local ? 'local' : 'server',
    current: !!p.current,
  }));
  const txt = placeText(info, en);
  // Fixat (GREGAL_URL) o sense cap altre lloc: la xapa només diu on ets, sense menú.
  const fixed = info.locked || (items.length < 2 && !info.canAdd);
  return { chip: txt.chip, title: txt.where, kind: info.kind, items: fixed ? [] : items, add: !fixed && info.canAdd ? L('Connecta un servidor…', 'Connect a server…') : '' };
}

export const placeSwitch = {
  // chip: la xapa (sempre la mateixa, perquè Vents refà la capçalera a cada pintada), o null.
  chip() {
    if (this.el !== undefined) return this.el;
    const d = window.gregalDesktop;
    const menu = placeMenu(placeInfo(d, location), (document.documentElement.lang || '').startsWith('en'));
    this.el = null;
    if (!menu) return null;
    const wrap = document.createElement('div');
    wrap.id = 'placeSwitch';
    wrap.className = 'place-switch';
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'place-chip place-' + menu.kind;
    btn.title = menu.title;
    btn.setAttribute('aria-haspopup', 'menu');
    btn.setAttribute('aria-expanded', 'false');
    btn.innerHTML = '<span class="place-dot" aria-hidden="true"></span><span class="place-name"></span>' + (menu.items.length ? '<span class="place-caret" aria-hidden="true">▾</span>' : '');
    if (!menu.items.length) { btn.removeAttribute('aria-haspopup'); btn.removeAttribute('aria-expanded'); btn.disabled = true; }
    btn.querySelector('.place-name').textContent = menu.chip;
    const pop = document.createElement('div');
    pop.className = 'place-pop';
    pop.setAttribute('role', 'menu');
    pop.hidden = true;
    const close = () => { pop.hidden = true; btn.setAttribute('aria-expanded', 'false'); };
    for (const it of menu.items) {
      const row = document.createElement('button');
      row.type = 'button';
      row.setAttribute('role', 'menuitemradio');
      row.setAttribute('aria-checked', String(it.current));
      row.className = 'place-item place-' + it.kind + (it.current ? ' on' : '');
      row.innerHTML = '<span class="place-dot" aria-hidden="true"></span><span class="place-txt"><b></b><small></small></span>';
      row.querySelector('b').textContent = it.label;
      row.querySelector('small').textContent = it.sub;
      row.onclick = async () => {
        if (it.current) { close(); return; }
        row.disabled = true;
        row.classList.add('busy');
        let r = null;
        try { r = await d.switchConnection(it.to); } catch (e) { /* r queda null */ }
        // Si ha anat bé, la finestra ja carrega el lloc nou; si no, es queda aquí i ho diu.
        if (!r || !r.ok) {
          row.disabled = false;
          row.classList.remove('busy');
          row.querySelector('small').textContent = (document.documentElement.lang || '').startsWith('en') ? 'Not reachable now' : 'Ara no respon';
        }
      };
      pop.append(row);
    }
    if (menu.add) {
      const add = document.createElement('button');
      add.type = 'button';
      add.setAttribute('role', 'menuitem');
      add.className = 'place-add';
      add.textContent = menu.add;
      add.onclick = () => { close(); d.openConnection('server'); };
      pop.append(add);
    }
    btn.onclick = e => {
      e.stopPropagation();
      pop.hidden = !pop.hidden;
      btn.setAttribute('aria-expanded', String(!pop.hidden));
    };
    document.addEventListener('click', e => { if (!wrap.contains(e.target)) close(); });
    document.addEventListener('keydown', e => { if (e.key === 'Escape' && !pop.hidden) { e.stopPropagation(); close(); btn.focus(); } }, true);
    wrap.append(pop, btn);
    this.el = wrap;
    return wrap;
  },
  // A Codi la capçalera és fixa: la xapa va després del selector. Vents la demana en pintar la seva.
  init() {
    window.gregalPlaceChip = () => this.chip();
    // Vents pot haver pintat la seva capçalera abans que arribi aquest mòdul.
    const top = document.querySelector('#top .space-switcher') || document.querySelector('.vw-top .space-switcher');
    const el = top && this.chip();
    if (el) top.after(el);
  },
};
