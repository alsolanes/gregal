// Cap de gabinet (winds_gabinet*.go): parles amb Gregal, que reparteix la
// feina entre treballadors per rol. Aquí: el botó «Amb equip» del quadre
// d'escriure (i la tria automàtica per als encàrrecs grans), la barra de
// l'equip a dalt del fil (cara, ofici i estat de cadascú; tocar-ne un hi
// escriu @nom), el resultat de cada treballador plegat al fil, i posar o
// treure el cap de qualsevol fil amb els teus vents.
(function (root) {
  'use strict';
  const ca = () => document.documentElement.lang === 'ca', t = (a, b) => ca() ? a : b;
  const el = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text !== undefined) n.textContent = text; return n; };
  async function call(url, method = 'GET', body) {
    const r = await root.api(url, { method, ...(body === undefined ? {} : { headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }) });
    if (!r.ok) { const e = new Error(await r.text()); e.status = r.status; throw e; }
    return r.json();
  }
  const roster = new Map(); // id del fil → {workers, run}
  const running = run => run === 'planning' || run === 'working' || run === 'merging';
  const states = { idle: ['en repòs', 'idle'], waiting: ['espera', 'waiting'], working: ['treballant', 'working'], done: ['fet', 'done'], failed: ['no ha pogut', 'failed'] };
  const runs = { planning: ['Repartint la feina…', 'Splitting up the work…'], working: ['L’equip hi treballa…', 'The team is on it…'], merging: ['Ajuntant-ho…', 'Putting it together…'], waiting: ['Espera la teva resposta', 'Waiting for your answer'], done: ['Fet', 'Done'], failed: ['No s’ha pogut acabar', 'Could not finish'], cancelled: ['Aturat', 'Stopped'], interrupted: ['Es va aturar: el servidor es va reiniciar', 'Stopped: the server restarted'] };
  const faceOf = w => root.gregalWinds.face({ id: w.id, name: w.name, color: w.color, style: w.style, specialty: w.kit });
  const short = m => String(m || '').split('/').pop();

  // Pla amb el bo, feina amb els ràpids (/api/winds/gabinet/models): el model
  // del cap, que reparteix i ajunta, i el dels treballadors, que fan cada
  // part sense raonament ocult. Es llegeix un cop; el desplegable és el mateix
  // node entre repintats, perquè no es tanqui mentre tries.
  async function loadModels(refresh = false) {
    const [c, l] = await Promise.all([call('/api/winds/gabinet/models'), call(refresh ? '/api/models?refresh=1' : '/api/models')]);
    return { chosen: c.models || {}, all: root.gregalModelFilters.chatRefs(l) };
  }
  const SLOTS = [
    ['chief', ['Pla i revisió', 'Plan and review'], ['Gregal reparteix la feina i ajunta el resultat. Hi va bé el model més fort.', 'Gregal splits the work and merges the result. Your strongest model fits here.']],
    ['worker', ['Feina', 'Work'], ['Cada treballador fa la seva part, sense raonament ocult i amb més espai per escriure. Hi va bé un model ràpid.', 'Each worker does its part, without hidden reasoning and with more room to write. A fast model fits here.']],
  ];
  function modelsBox({ chosen, all }) {
    const d = el('details', 'vw-gabinet-models'), sum = el('summary');
    const auto = () => t('automàtic', 'automatic');
    const paint = () => {
      sum.replaceChildren(el('span', 'vw-gabinet-models-k', t('Pla', 'Plan')), el('b', '', short(chosen.chief) || auto()), el('span', 'vw-gabinet-models-k', t('Feina', 'Work')), el('b', '', short(chosen.worker) || auto()));
      sum.title = t('Tria el model del cap i el dels treballadors', 'Choose the chief’s model and the workers’ model');
    };
    const body = el('div', 'vw-gabinet-models-body'), status = el('p', 'vw-gabinet-models-status');
    status.setAttribute('role', 'status');
    for (const [slot, name, help] of SLOTS) {
      const lab = el('label', 'vw-gabinet-models-row'), sel = el('select');
      const opt = (v, txt) => { const o = el('option', '', txt); o.value = v; sel.append(o); };
      opt('', t('Automàtic (el dels vents)', 'Automatic (the winds’ model)'));
      if (chosen[slot] && !all.includes(chosen[slot])) {
        opt(chosen[slot], chosen[slot] + t(' · fora del catàleg', ' · not listed'));
        sel.children[sel.children.length - 1].disabled = true;
      }
      for (const m of all) opt(m, m);
      sel.value = chosen[slot] || '';
      sel.onchange = async () => {
        sel.disabled = true;
        status.textContent = t('Desant…', 'Saving…');
        try {
          const updated = (await call('/api/winds/gabinet/models', 'POST', { slot, model: sel.value })).models || {};
          chosen[slot] = updated[slot] || '';
          sel.value = chosen[slot];
          status.textContent = t('Desat: es fa servir a la propera feina.', 'Saved: used from the next task.');
          paint();
        } catch (err) {
          sel.value = chosen[slot] || '';
          status.textContent = t('No s’ha pogut desar: ', 'Could not save: ') + String(err.message || err).trim();
        } finally { sel.disabled = false; }
      };
      lab.append(el('b', '', t(name[0], name[1])), el('small', '', t(help[0], help[1])), sel);
      body.append(lab);
    }
    body.append(status);
    d.append(sum, body);
    paint();
    return d;
  }

  // Encàrrecs grans (una llista de tres coses o més, o un text llarg) van a
  // l'equip encara que no s'hagi triat «Amb equip».
  function big(text) {
    const words = String(text).trim().split(/\s+/).length;
    const items = String(text).split('\n').filter(l => /^\s*([-*•]|\d+[.)])\s+\S/.test(l)).length;
    return (items >= 3 && words >= 20) || words >= 120;
  }
  const wants = (text, recipient) => recipient === 'gabinet' || (recipient === 'auto' && big(text));

  // Crea el fil buit; el missatge hi va pel camí normal (en directe).
  async function create(text, workspace) {
    const out = await call('/api/winds/gabinet', 'POST', { name: String(text).slice(0, 75), workspace: workspace || '' });
    roster.set(out.rotllana.id, out.gabinet);
    return out.rotllana;
  }

  function toggle(state) {
    if (state.view !== 'home') return null;
    const b = el('button', 'vw-gabinet-toggle');
    b.type = 'button';
    const paint = () => { const on = state.recipient === 'gabinet'; b.classList.toggle('on', on); b.setAttribute('aria-pressed', String(on)); };
    b.append(el('span', 'vw-gabinet-dots'), el('span', '', t('Amb equip', 'With a team')));
    b.title = t('Gregal reparteix la feina entre treballadors per rol (recerca, redacció, desenvolupament…) i te la torna feta', 'Gregal splits the work between role workers (research, writing, development…) and brings it back done');
    b.onclick = () => { state.recipient = state.recipient === 'gabinet' ? 'auto' : 'gabinet'; paint(); };
    paint();
    return b;
  }

  function chip(w, input) {
    const c = el('button', 'vw-gabinet-chip is-' + (w.state || 'idle') + (w.asks ? ' is-asks' : ''));
    c.type = 'button';
    c.style.setProperty('--vw-wind', w.color || '');
    const copy = el('span', 'vw-gabinet-copy');
    copy.append(el('strong', '', w.name), el('small', '', w.role));
    if (w.model) copy.append(el('small', 'vw-gabinet-model', short(w.model)));
    const st = states[w.state] || states.idle;
    // Espera un sí de la persona: el torn està aturat fins que contesti al xat del vent.
    const live = el('span', 'vw-gabinet-state', w.asks ? t('espera el teu permís', 'needs your OK')
      : w.state === 'working' && w.step ? w.step.replace(/_/g, ' ') : t(st[0], st[1]));
    if (w.asks) copy.append(el('small', 'vw-gabinet-asks', w.asks_in ? t('Respon al xat de ', 'Answer in the chat with ') + w.asks_in : w.asks));
    c.append(faceOf(w), copy, live);
    c.setAttribute('aria-label', w.name + ', ' + w.role + (w.model ? ', ' + short(w.model) : '') + ', ' + live.textContent);
    c.title = (w.asks ? t('Demana: ', 'Asks for: ') + w.asks + '\n' : '') + (w.task ? w.task + '\n' : '') + (w.note ? w.note + '\n' : '') + t('Toca per parlar-hi: @', 'Tap to talk to them: @') + w.name;
    c.onclick = () => { const i = input(); if (!i) return; i.value = '@' + w.name + ' ' + i.value.replace(/^@\S+\s*/, ''); i.dispatchEvent(new Event('input')); i.focus(); };
    return c;
  }

  function paintBar(bar, g, input, leave, title, models) {
    bar.replaceChildren();
    const head = el('div', 'vw-gabinet-head');
    const r = runs[g.run] || ['', ''];
    head.append(el('strong', '', title || t('El teu equip', 'Your team')), el('span', 'vw-gabinet-run' + (running(g.run) ? ' is-live' : ''), g.run === 'idle' ? '' : t(r[0], r[1])));
    if (models) head.append(models);
    if (leave && !running(g.run)) {
      const off = el('button', 'vw-gabinet-leave', t('Treu el cap', 'Remove the chief'));
      off.type = 'button';
      off.title = t('El fil torna a ser una conversa amb els teus vents; el que s’hi ha fet s’hi queda.', 'The thread goes back to a chat with your winds; what was done stays in it.');
      off.onclick = () => { off.disabled = true; leave().catch(() => { off.disabled = false; }); };
      head.append(off);
    }
    bar.append(head);
    const row = el('div', 'vw-gabinet-row');
    for (const w of g.workers || []) row.append(chip(w, input));
    if (!(g.workers || []).length) row.append(el('p', 'vw-muted', t('Explica què necessites: Gregal decidirà quins rols calen.', 'Say what you need: Gregal will decide which roles it takes.')));
    bar.append(row);
  }

  // Un fil sense cap: un botó discret per posar-n'hi. Els vents del fil s'hi
  // queden i el cap els pot fer treballar.
  function offer(messages, chat, hooks) {
    const bar = el('section', 'vw-gabinet vw-gabinet-off'), b = el('button', 'vw-gabinet-toggle');
    b.type = 'button';
    b.append(el('span', 'vw-gabinet-dots'), el('span', '', t('Afegeix el cap de gabinet', 'Add the chief of staff')));
    b.title = t('Gregal reparteix la feina d’aquest fil entre treballadors per rol i te la torna feta', 'Gregal splits this thread’s work between role workers and brings it back done');
    b.onclick = async () => {
      b.disabled = true;
      try { const out = await call('/api/winds/gabinet', 'POST', { rotllana: chat.id, chief: true }); Object.assign(chat, out.rotllana); bar.remove(); await mount(messages, chat, hooks); } catch (_) { b.disabled = false; }
    };
    bar.append(b);
    messages.before(bar);
  }

  // mount: la barra de l'equip a dalt del fil, si és un fil del cap (si no,
  // el botó per posar-n'hi). Mentre treballa sense flux obert (has tornat al
  // fil), es posa al dia sola.
  async function mount(messages, chat, hooks) {
    if (!chat || chat.legacyWind) return;
    let data;
    try { data = await call('/api/winds/gabinet?rotllana=' + encodeURIComponent(chat.id)); } catch (e) {
      if (e.status === 404 && Array.isArray(chat.members) && messages.isConnected) offer(messages, chat, hooks);
      return;
    }
    if (!messages.isConnected || !data?.gabinet) return;
    const bar = el('section', 'vw-gabinet');
    bar.setAttribute('aria-label', t('Equip del cap de gabinet', 'Chief of staff team'));
    const atEnd = () => messages.scrollHeight - messages.clientHeight - messages.scrollTop < 64;
    let end = atEnd(); // només el primer cop: després mana on l'hagis deixat
    messages.before(bar);
    let seen = -1; // el primer cop es repinta: els resultats ja surten amb la cara i l'ofici
    for (const k of rows.keys()) if (k.startsWith(chat.id + '|')) rows.delete(k);
    const leave = async () => { await call('/api/winds/gabinet', 'POST', { rotllana: chat.id, chief: false }); roster.delete(chat.id); bar.remove(); offer(messages, chat, hooks); };
    let models = null;
    const refreshModels = async (refresh = false) => {
      try {
        const settings = await loadModels(refresh);
        if (!bar.isConnected) return;
        models = modelsBox(settings);
      } catch (err) {
        if (!bar.isConnected || err.status === 404) return;
        const retry = el('button', 'vw-gabinet-leave', t('Reintenta carregar els models', 'Retry loading models'));
        retry.type = 'button';
        retry.onclick = () => { retry.disabled = true; refreshModels(true); };
        models = retry;
      }
      paintBar(bar, data.gabinet, hooks.input, leave, undefined, models);
    };
    refreshModels();
    const tick = async () => {
      if (!bar.isConnected) return;
      roster.set(chat.id, data.gabinet);
      const follow = end || atEnd();
      end = false;
      paintBar(bar, data.gabinet, hooks.input, leave, undefined, models);
      // També mentre el flux és obert: cada resultat apareix plegat tan bon punt arriba.
      if ((data.history || []).length !== seen) { seen = data.history.length; hooks.onHistory(data.history); }
      if (follow) messages.scrollTop = messages.scrollHeight; // la barra o un resultat nou no et treuen del final
      wait(500);
    };
    // Mentre envies o l'equip treballa, cada segon i mig; quiet, només una
    // ullada cada 15 s (un missatge al mateix fil no torna a pintar la barra).
    let last = Date.now();
    const wait = ms => setTimeout(() => {
      if (!bar.isConnected) return;
      const live = running(data.gabinet.run) || data.busy || hooks.busy();
      if (Date.now() - last >= (live ? 1500 : 15000)) again(); else wait(500);
    }, ms);
    const again = async () => {
      last = Date.now();
      try { const next = await call('/api/winds/gabinet?rotllana=' + encodeURIComponent(chat.id)); if(next?.gabinet)data=next; } catch (_) { /* es torna a provar */ }
      tick();
    };
    tick();
  }

  // workerRow: el resultat d'un treballador, plegat amb la primera línia a la
  // vista. El mateix node entre repintats: no es tanca mentre el llegeixes.
  const rows = new Map();
  function workerRow(item, threadID) {
    const key = threadID + '|' + (item.id || item.ts + item.speaker_id);
    if (rows.has(key)) return rows.get(key);
    const w = (roster.get(threadID)?.workers || []).find(x => x.id === item.speaker_id) || { id: item.speaker_id, name: item.speaker_name || '' };
    const text = String(item.text || '').replace(new RegExp('^' + (w.name || '').replace(/[.*+?^${}()|[\]\\]/g, '\\$&') + ':\\s*'), '');
    const d = el('details', 'vw-gabinet-result');
    d.style.setProperty('--vw-wind', w.color || '');
    const sum = el('summary');
    const first = text.split('\n').find(l => l.trim()) || '';
    sum.append(faceOf(w), el('strong', '', w.name), el('small', '', w.role || ''), el('span', 'vw-gabinet-gist', first.replace(/[#*_`>]/g, '').trim().slice(0, 140)));
    const body = el('div', 'vw-message-text');
    if (root.gregalMD) body.innerHTML = root.gregalMD.render(text); else body.textContent = text;
    d.append(sum, body);
    rows.set(key, d);
    return d;
  }

  // bar: la barra de l'equip en un fil que no és una rotllana (un xat
  // compartit, winds-shared.js), que en porta l'estat ell mateix. leave, si
  // qui mira pot treure el cap.
  function bar(node, threadID, g, input, leave, title) { roster.set(threadID, g); paintBar(node, g, input, leave, title); }

  const has = id => roster.has(id);
  root.gregalGabinet = { big, wants, create, toggle, mount, workerRow, has, bar };
})(window);
