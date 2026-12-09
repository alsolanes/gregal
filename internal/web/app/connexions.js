// connexions: els comptes connectats de la persona (B5), a Preferències →
// Integracions. Compte, estat comprovat de debò, permisos (què pot fer
// l'eina i què hi autoritzes tu), connectar, tornar a iniciar sessió,
// desconnectar i treure. Mateixa API i mateixos textos que la pantalla de
// connexions de l'app Android (ConnexionsSheet.kt). Cap secret arriba aquí:
// només l'authRef opac.

import { idioma } from './i18n.js';

const L = (ca, en) => (idioma() === 'en' ? en : ca);
const el = (tag, cls, txt) => { const e = document.createElement(tag); if (cls) e.className = cls; if (txt != null) e.textContent = txt; return e; };
const boto = (label, fn, cls = '') => { const b = el('button', 'pf-open' + (cls ? ' ' + cls : ''), label); b.type = 'button'; b.onclick = fn; return b; };

async function api(path, body) {
  const opts = body === undefined ? {} : { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) };
  const r = await window.api(path, opts);
  const txt = await r.text();
  let j = {};
  try { j = JSON.parse(txt); } catch (_) { /* text pla */ }
  if (!r.ok) { const e = new Error(j.error || txt.trim()); e.code = j.code; e.browserPath = j.browserPath; throw e; }
  return j;
}

// Textos compartits amb Android (connexioCopy a ConnexionsSheet.kt).
export function statusText(st) {
  return ({
    available: L('Disponible', 'Available'), connecting: L('Connectant…', 'Connecting…'), connected: L('Connectat', 'Connected'),
    needs_session: L('Cal tornar a iniciar sessió', 'Sign in again'), error: L('Error', 'Error'), disconnected: L('Desconnectat', 'Disconnected'),
  })[st] || st;
}

export function serviceText(c) {
  switch (c.service) {
    case 'mcp': return L('Connector', 'Connector') + (c.provider ? ' · ' + c.provider : '');
    case 'calendar-ics': return L('Calendari (iCal)', 'Calendar (iCal)');
    case 'mail-imap': return L('Correu (IMAP)', 'Email (IMAP)');
    case 'google': return 'Google · ' + L('calendari, correu i Drive', 'calendar, email and Drive');
    case 'browser': return L("Sessió al navegador de l'ordinador", "Session on the computer's browser") + (c.provider ? ' · ' + c.provider : '');
  }
  return c.service || '';
}

// permsText: el que val de debò (capacitat ∩ autorització), en paraules.
export function permsText(c) {
  const eff = c.effective || [];
  const parts = [];
  if (eff.includes('read')) parts.push(L('pot llegir', 'can read'));
  if (eff.includes('prepare')) parts.push(L('pot preparar', 'can prepare'));
  if (eff.includes('send')) parts.push(L('pot actuar amb la teva confirmació', 'can act with your confirmation'));
  if (!parts.length) return L('en pausa: no pot fer res', 'paused: cannot do anything');
  const s = parts.join(', ');
  return s.charAt(0).toUpperCase() + s.slice(1);
}

const NEEDS_ADMIN = () => L("Només l'administrador del servidor pot afegir un servei nou. Demana-li que l'afegeixi i hi podràs connectar el teu compte.",
  'Only the server administrator can add a new service. Ask them to add it, and you will be able to connect your account.');

const CATEGORIES = ['productivity', 'design', 'dev', 'business'];

export function categoriaText(k) {
  return ({
    featured: L('Destacats', 'Featured'), productivity: L('Productivitat', 'Productivity'), design: L('Disseny i web', 'Design and web'),
    dev: L('Desenvolupament', 'Development'), business: L('Negoci i pagaments', 'Business and payments'),
  })[k] || k;
}

const pla = t => (t || '').normalize('NFD').replace(/\p{M}+/gu, '').toLowerCase();

// catalegSeccions: sense cerca, destacats i després cada categoria; amb cerca,
// una sola secció ('search') pel nom, la descripció o el domini, sense accents.
// El mateix que connexioSections a Android.
export function catalegSeccions(dir, query) {
  const q = pla(query.trim());
  if (q) return [['search', dir.filter(s => pla([s.name, s.ca, s.en, s.host].join(' ')).includes(q))]];
  const out = [];
  const fav = dir.filter(s => s.featured);
  if (fav.length) out.push(['featured', fav]);
  for (const c of CATEGORIES) {
    const l = dir.filter(s => s.category === c && !s.featured);
    if (l.length) out.push([c, l]);
  }
  return out;
}

function clar(hex) {
  const n = parseInt(hex.slice(1), 16);
  const [r, g, b] = [(n >> 16) & 255, (n >> 8) & 255, n & 255];
  return (0.299 * r + 0.587 * g + 0.114 * b) / 255 > 0.62;
}

function quan(iso) {
  if (!iso) return L('encara no comprovat', 'not checked yet');
  const d = new Date(iso);
  return L('comprovat ', 'checked ') + d.toLocaleString(idioma(), { dateStyle: 'short', timeStyle: 'short' });
}

export const connexions = {
  section() { return '<div id="prefsConnexions" class="pf-conn"></div>'; },

  async bind(root, missatge = '') {
    const box = (root && root.querySelector && root.querySelector('#prefsConnexions')) || document.getElementById('prefsConnexions');
    if (!box) return;
    let data;
    try { data = await api('/api/connexions'); } catch (_) { box.hidden = true; return; }
    if (!box.isConnected) return;
    const msg = el('p', 'pf-skills-status'); msg.setAttribute('role', 'status');
    const diu = (text, dolent) => { msg.textContent = text || ''; msg.classList.toggle('error', !!dolent); };
    const torna = text => this.bind(root, text);
    const fes = async (fn, ok) => {
      diu(L('Un moment…', 'One moment…'));
      try { const j = await fn(); await torna(j && j.note ? j.note : ok); } catch (e) { diu(e.message, true); }
    };
    box.hidden = false; box.replaceChildren();
    box.append(el('h3', 'pf-sec', L('Comptes connectats', 'Connected accounts')));
    box.append(el('p', 'pf-skills-help', L(
      "Els comptes que els teus vents poden fer servir. L'estat és el de l'última comprovació real; tenir un compte connectat no autoritza totes les accions: tu tries què hi poden fer.",
      'The accounts your winds can use. The status is the last real check; having an account connected does not authorize every action: you choose what they may do.')));

    const list = data.connexions || [];
    if (!list.length) box.append(el('p', 'pf-skills-help', L('Encara no hi ha cap compte connectat.', 'No account is connected yet.')));
    const ul = el('ul', 'pf-list');
    for (const c of list) {
      const li = el('li');
      li.dataset.id = c.id;
      const main = el('div', 'pf-list-main');
      main.append(el('b', '', c.accountLabel || c.id));
      main.append(el('small', '', serviceText(c) + ' · ' + statusText(c.status) + ' · ' + quan(c.lastCheckedAt)));
      if (c.status !== 'disconnected') main.append(el('small', '', permsText(c)));
      if (c.error) main.append(el('small', 'pf-warn', c.error));
      const acts = el('div', 'pf-btns');
      if ((c.service === 'mcp' || c.service === 'google') && (c.status === 'needs_session' || c.status === 'disconnected' || c.status === 'error')) {
        acts.append(boto(L('Torna a connectar', 'Reconnect'), () => this.connecta({ id: c.id }, diu, torna)));
      }
      if (c.status !== 'disconnected') {
        acts.append(boto(L('Comprova', 'Check'), () => fes(() => api('/api/connexions/check', { id: c.id }), L('Comprovat.', 'Checked.'))));
        if (c.service === 'google' && c.status === 'connected' && !(c.capabilities || []).includes('send')) {
          // Consentiment gradual: el compte només llegeix; actuar (crear
          // esdeveniments i esborranys) és un segon consentiment de Google.
          const abans = c.error || '';
          acts.append(boto(L('Deixa actuar', 'Allow actions'), () => this.connecta({ id: c.id, grant: 'actions' }, diu, torna,
            x => ((x.capabilities || []).includes('send') && (x.allowed || []).includes('send')) || (x.error || '') !== abans,
            x => (x.allowed || []).includes('send') ? L('Ara pot crear esdeveniments i esborranys (et demanarà permís cada vegada).', 'It can now create events and drafts (it will ask you each time).') : x.error)));
        } else if ((c.capabilities || []).includes('send')) {
          const pot = (c.allowed || []).includes('send');
          acts.append(boto(pot ? L('Només llegir', 'Read only') : L('Deixa actuar', 'Allow actions'), () => fes(() => api('/api/connexions/update', {
            id: c.id, allowed: pot ? (c.allowed || []).filter(a => a !== 'send') : [...new Set([...(c.allowed || []), 'send'])],
          }), L('Permisos desats.', 'Permissions saved.'))));
        }
        acts.append(boto(L('Desconnecta', 'Disconnect'), () => fes(() => api('/api/connexions/disconnect', { id: c.id }), L('Desconnectat.', 'Disconnected.'))));
      }
      acts.append(boto(L('Treu', 'Remove'), () => fes(() => api('/api/connexions/remove', { id: c.id }), L('Tret.', 'Removed.'))));
      li.append(main, acts);
      ul.append(li);
    }
    if (list.length) box.append(ul);

    // Connectar un compte nou: connectors del servidor (OAuth) i el camí del navegador.
    const cat = data.catalogue || [];
    const add = el('div', 'pf-btns');
    for (const k of cat.filter(k => k.service === 'mcp')) {
      add.append(boto(L('Connecta un compte de ', 'Connect an account of ') + k.provider, () => this.connecta({ service: 'mcp', provider: k.provider }, diu, torna)));
    }
    // Google: el seu propi OAuth (docs/google.md). El compte es desa al
    // servidor, no a l'app: a l'escriptori en mode «Aquest ordinador» sense
    // client de Google, no es demana configurar res aquí, sinó connectar
    // l'app al servidor (on els vents del mòbil també el veuran).
    const gg = cat.find(k => k.service === 'google');
    let ggNote = null;
    if (gg && gg.available) {
      add.append(boto(L('Connecta un compte de Google', 'Connect a Google account'), () => this.connecta({ service: 'google' }, diu, torna)));
    } else if (gg) {
      const D = window.gregalDesktop;
      if (D && D.connection && D.connection.mode === 'local' && D.openConnection) {
        ggNote = el('p', 'pf-skills-help', L("Google es connecta al teu servidor: connecta-hi l'app i el trobaràs aquí, i també al mòbil.",
          'Google connects to your server: connect the app to it and you will find it here, and on your phone too.'));
        add.append(boto(L('Connecta a un servidor', 'Connect to a server'), () => D.openConnection('server')));
      } else {
        ggNote = el('p', 'pf-skills-help', L("Per connectar Google, al servidor li falta el client de Google: google.client_id i google.client_secret al config.yaml (docs/google.md).",
          'To connect Google, the server needs a Google client: google.client_id and google.client_secret in config.yaml (docs/google.md).'));
      }
    }
    const br = cat.find(k => k.service === 'browser');
    const help = el('p', 'pf-skills-help', br && br.available
      ? L("Per a llocs sense connector: demana-ho a un vent i inicia sessió tu mateix al navegador de l'ordinador; la sessió queda aquí i la propera feina la reutilitza.",
        "For sites without a connector: ask a wind and sign in yourself on the computer's browser; the session stays here and the next task reuses it.")
      : L("Per a llocs sense connector cal un ordinador amb visor; aquest servidor encara no en té.", 'Sites without a connector need a computer with a viewer; this server has none yet.'));
    box.append(add);
    if (ggNote) box.append(ggNote);
    box.append(help, msg);
    if (data.directory && data.directory.length) box.append(this.cataleg(data.directory, diu, torna));
    if (missatge) diu(missatge);
  },

  // cataleg: serveis coneguts que es connecten d'un toc (GET /api/connexions →
  // directory), amb cercador, destacats i categories, com ConnexioCatalog a
  // Android. Sense logotips: la inicial sobre el color del servei.
  cataleg(dir, diu, torna) {
    const wrap = el('div', 'pf-cat');
    wrap.append(el('h3', 'pf-sec', L('Afegeix connexions', 'Add connections')));
    wrap.append(el('p', 'pf-skills-help', L('Serveis que els teus vents poden fer servir quan hi connectes el teu compte. Un toc: inicies sessió al servei i tornes.',
      'Services your winds can use once you connect your account. One tap: you sign in on the service and come back.')));
    const q = el('input', 'pf-cat-search');
    q.type = 'search'; q.placeholder = L('Cerca serveis', 'Search services'); q.setAttribute('aria-label', q.placeholder);
    const llista = el('div', 'pf-cat-list');
    const pinta = () => {
      llista.replaceChildren();
      const secs = catalegSeccions(dir, q.value);
      if (secs.every(([, l]) => !l.length)) llista.append(el('p', 'pf-skills-help', L('Cap servei coincideix.', 'No service matches.')));
      for (const [titol, l] of secs) {
        if (!l.length) continue;
        if (titol !== 'search') llista.append(el('h4', 'pf-cat-head', categoriaText(titol)));
        for (const svc of l) llista.append(this.servei(svc, diu, torna));
      }
    };
    q.oninput = pinta;
    wrap.append(q, llista);
    pinta();
    return wrap;
  },

  servei(svc, diu, torna) {
    const row = el('div', 'pf-cat-row');
    row.dataset.id = svc.id;
    const tile = el('span', 'pf-cat-tile', (svc.name || svc.id).charAt(0).toUpperCase());
    if (/^#[0-9a-f]{6}$/i.test(svc.color || '')) { tile.style.background = svc.color; tile.style.color = clar(svc.color) ? '#1b1b1b' : '#fff'; }
    tile.setAttribute('aria-hidden', 'true');
    const main = el('div', 'pf-list-main');
    main.append(el('b', '', svc.name), el('small', '', (idioma() === 'en' ? svc.en : svc.ca) || svc.ca || svc.en || ''));
    row.append(tile, main);
    if (svc.added) {
      row.append(el('span', 'pf-cat-added', L('Afegit', 'Added')));
    } else if (svc.canAdd) {
      const b = boto(L('Afegeix', 'Add'), () => this.connecta({ catalog: svc.id }, diu, torna), 'pf-cat-add');
      b.setAttribute('aria-label', L('Afegeix ', 'Add ') + svc.name);
      row.append(b);
    } else {
      row.append(boto(L('Demana-ho', 'Ask the admin'), () => diu(NEEDS_ADMIN(), true), 'pf-cat-ask'));
    }
    return row;
  },

  // connecta obre el consentiment en una finestra nova (oberta al clic perquè
  // el navegador no la bloquegi) i va mirant l'estat fins que acaba. fet diu
  // quan ha acabat (per defecte, quan deixa de connectar) i text què dir-ne.
  async connecta(body, diu, torna, fet, text) {
    fet = fet || (c => c.status !== 'connecting');
    const win = window.open('about:blank', 'gregal-connexio');
    diu(L('Obrint el consentiment…', 'Opening the consent page…'));
    try {
      const r = await api('/api/connexions/connect', body);
      if (win) win.location.href = r.authUrl; else window.location.href = r.authUrl;
      const id = r.connexio && r.connexio.id;
      for (let i = 0; i < 60; i++) {
        await new Promise(res => setTimeout(res, 3000));
        const d = await api('/api/connexions').catch(() => null);
        const c = d && (d.connexions || []).find(x => x.id === id);
        if (c && fet(c)) {
          await torna(text ? text(c) : c.status === 'connected' ? L('Connectat com ', 'Connected as ') + c.accountLabel + '.' : (c.error || statusText(c.status)));
          return;
        }
      }
      await torna('');
    } catch (e) {
      if (win) win.close();
      diu(e.code === 'needs_client_id'
        ? L("Aquest proveïdor necessita que l'administrador hi registri Gregal (client_id). Mentrestant, inicia sessió al navegador de l'ordinador.",
          "This provider needs the administrator to register Gregal with it (client_id). Meanwhile, sign in on the computer's browser.")
        : e.code === 'needs_admin' ? NEEDS_ADMIN() : e.message, true);
    }
  },
};
