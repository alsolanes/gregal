// Encàrrecs d'un vent dins del seu xat (winds_encarrec.go, /api/winds/encarrecs):
// la feina llarga que continua sola. A «Més opcions / Encàrrecs», els que
// treballen o esperen i els últims acabats, amb l'estat, el temps de feina,
// «Atura» i, si es van quedar a mitges, «Reprèn». Mentre n'hi ha un en marxa
// es posa al dia sola i diu què fa ara («Executant: npm test · 1m 05s»), i a
// sota hi ha el bloc que s'obre amb el que pensa i les crides a eines
// (winds-trace.js, el mateix d'un torn en directe), que llegeix de
// /api/winds/encarrecs/trace a trossos (after = l'últim seq vist).
(function (root) {
  'use strict';
  const ca = () => document.documentElement.lang === 'ca', t = (a, b) => ca() ? a : b;
  const el = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text !== undefined) n.textContent = text; return n; };
  const W = () => root.gregalWindTrace;
  const RECENT_DONE = 3, RECENT_MS = 24 * 3600 * 1000, BUSY_MS = 3000, IDLE_MS = 60000;
  const states = {
    live: ['Treballant', 'Working'], running: ['Treballant en segon pla', 'Working in the background'],
    waiting: ['Espera la teva resposta', 'Waiting for you'], done: ['Fet', 'Done'], blocked: ['Et necessita', 'Needs you'],
    stopped: ['Aturat', 'Stopped'], failed: ['No ha pogut acabar', 'Could not finish'],
  };
  const reasons = { budget: ['ha arribat al límit de temps o de passos', 'reached its time or step limit'], stuck: ['passos repetits', 'repeated steps'],
    test_pending: ['pendent del resultat d’una prova', 'waiting for a test result'],
    tests: ['prova pendent de superar', 'test still failing'], unverified: ['pendent de comprovar', 'pending verification'] };
  const active = s => s === 'live' || s === 'running' || s === 'waiting';
  const working = s => s === 'live' || s === 'running';

  // Tots els que treballen, esperen o estan bloquejats amb opció de reprendre, i els acabats de les
  // últimes 24 h (com a molt 3), del més nou al més vell.
  function visible(items, now) {
    const paused = i => i.state === 'blocked' && i.resumable;
    const on = items.filter(i => active(i.state));
    const off = items.filter(i => !active(i.state) && !paused(i) && now - Date.parse(i.updated || 0) < RECENT_MS).slice(0, RECENT_DONE);
    return on.concat(items.filter(paused), off);
  }

  function spent(s) {
    s = Math.max(0, Math.round(s || 0));
    if (s < 60) return t('menys d’un minut', 'under a minute');
    const h = Math.floor(s / 3600), m = Math.round((s % 3600) / 60);
    return h ? h + ' h' + (m ? ' ' + m + ' min' : '') : m + ' min';
  }

  function summary(item) {
    const st = states[item.state] || [item.state, item.state];
    const paused = item.state === 'blocked' && ['stuck', 'tests', 'test_pending', 'unverified'].includes(item.reason);
    let line = paused ? t('En pausa', 'Paused') : t(st[0], st[1]);
    const why = reasons[item.reason];
    if (why) line += ' · ' + t(why[0], why[1]);
    line += ' · ' + spent(item.active_s);
    // Els passos són les crides a eines i els compta el rastre («Mostra què fa · N passos»), com a la
    // resposta acabada. item.steps són els passos del model, un altre número: no es mostra.
    return line;
  }

  // Què fa ara: l'eina i sobre què, o «Pensant…», i des de quan (es repinta cada segon).
  function paintNow(r) {
    const text = W() ? W().taskNow(r._item, ca() ? 'ca' : 'en', Date.now()) : '';
    r._now.textContent = text;
    r._now.hidden = !text;
  }

  // Una fila per encàrrec, que es reaprofita: el bloc obert, el focus a «Atura» i
  // el desplaçament no es perden a cada repàs.
  function makeRow(id, act) {
    const r = el('div', 'vw-encarrec');
    r.dataset.id = id;
    r._dot = el('span', 'vw-encarrec-dot');
    r._copy = el('div', 'vw-encarrec-copy');
    r._goal = el('strong', '');
    r._line = el('small', '');
    r._now = el('small', 'vw-encarrec-now');
    r._now.setAttribute('aria-live', 'polite');
    r._copy.append(r._goal, r._line, r._now);
    r._act = act;
    r.append(r._dot, r._copy);
    return r;
  }
  function fillRow(r, item, box) {
    r._item = item;
    r.className = 'vw-encarrec is-' + item.state;
    r._goal.textContent = item.goal || t('Encàrrec', 'Task');
    r._line.textContent = summary(item);
    paintNow(r);
    if (box && box.parentNode !== r._copy) r._copy.append(box);
    const action = active(item.state) ? 'stop' : item.resumable ? 'resume' : '';
    // Un encàrrec que ja no treballa (acabat, encallat, fallat, aturat) es pot treure.
    const removable = !active(item.state);
    const key = action + (removable ? '+remove' : '');
    if (r._action === key) return;
    r._action = key;
    const kids = [r._dot, r._copy];
    if (action) {
      const b = el('button', 'vw-encarrec-act', action === 'stop' ? t('Atura', 'Stop') : t('Reprèn', 'Resume'));
      b.type = 'button';
      // Si falla, el botó torna a funcionar: abans es quedava gris fins que l'encàrrec canviava d'estat.
      b.onclick = async () => { b.disabled = true; if (!(await r._act(item.id, action))) b.disabled = false; };
      kids.push(b);
    }
    if (removable) {
      const x = el('button', 'vw-encarrec-x', '×');
      x.type = 'button';
      x.title = t('Treu aquest encàrrec', 'Remove this task');
      x.setAttribute('aria-label', x.title + ': ' + (item.goal || ''));
      x.onclick = async () => {
        if (!await (globalThis.gregalConfirm||confirm)(t('Treure «', 'Remove “') + (item.goal || '') + t('»? Ja no es podrà reprendre. La conversa i els fitxers es queden on són.', '”? It can no longer be resumed. The conversation and its files stay where they are.'), { danger: true, ok: t('Treu', 'Remove') })) return;
        x.disabled = true; if (!(await r._act(item.id, 'remove'))) x.disabled = false;
      };
      kids.push(x);
    }
    r.replaceChildren(...kids);
  }
  // Compat: una fila sola, nova (la feien servir els que pintaven la franja a mà).
  function row(item, act) { const r = makeRow(item.id, act); fillRow(r, item); return r; }

  async function list(wind) {
    const r = await root.api('/api/winds/encarrecs?wind=' + encodeURIComponent(wind));
    if (!r.ok) throw new Error(String(r.status));
    return (await r.json()).items || [];
  }

  // pull porta el que hi ha de nou al rastre d'un encàrrec (after = l'últim seq).
  // Si el servidor n'ha perdut un tros (truncated) o ha tornat a començar (un
  // reinici: seq més petit), es torna a llegir des de zero.
  async function pull(id, f, again = true) {
    let r;
    try { r = await root.api('/api/winds/encarrecs/trace?id=' + encodeURIComponent(id) + '&after=' + f.s.seq); } catch (_) { return; }
    if (r.status === 404) { f.on = false; f.gone = true; return; }
    if (!r.ok) return;
    let d;
    try { d = await r.json(); } catch (_) { return; }
    if ((d.truncated || (typeof d.seq === 'number' && d.seq < f.s.seq)) && again) { W().reset(f.s); return pull(id, f, false); }
    for (const e of d.events || []) W().apply(f.s, e);
  }

  // El diàleg viu al mateix arbre que el fil i es desmunta quan en sortim.
  // hooks.live(): aquesta pàgina ja segueix el torn en directe (el rastre ja
  // surt sota el missatge que s'escriu); el bloc de la franja és per al de fons.
  // hooks.here(): el fil obert. L'encàrrec que hi treballa (en directe o en segon
  // pla) no és una targeta: és el «treballant» del fil, on sortirà la resposta, i
  // hooks.onHere(item, rastre, atura) li passa el temps, els passos i «Atura»
  // (hooks.traced(): el torn en directe ja porta rastre propi).
  function mount(messages, wind, hooks = {}) {
    if (!messages || !wind) return null;
    const bar = el('section', 'vw-encarrecs');
    bar.setAttribute('aria-label', t('Encàrrecs', 'Tasks'));
    bar.hidden = true;
    const panel = el('dialog', 'vw-dialog vw-task-dialog');
    const title = t('Encàrrecs', 'Tasks');
    panel.setAttribute('aria-label', title);
    const head = el('header', '');
    const close = el('button', 'vw-close', '×');
    close.type = 'button';
    close.setAttribute('aria-label', t('Tanca', 'Close'));
    close.onclick = () => panel.close();
    head.append(el('h2', '', title), close);
    const hint = el('p', 'vw-task-empty', t('Carregant…', 'Loading…'));
    panel.append(head, hint, bar);
    messages.before(panel);
    let timer = 0, ticker = 0;
    const rows = new Map(), follow = new Map();
    // Els acabats, plegats en una sola línia que s'obre: tres targetes altes
    // a sobre del fil li menjaven mitja pantalla i tallaven el que llegies.
    const done = el('details', 'vw-encarrecs-done');
    const doneSum = el('summary', '');
    done.append(doneSum);
    const act = async (id, action) => {
      try {
        const r = action === 'remove'
          ? await root.api('/api/winds/tasks?id=' + encodeURIComponent(id), { method: 'DELETE' })
          : await root.api('/api/winds/encarrecs', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id, action }) });
        if (!r.ok) throw new Error(await r.text());
        if (action === 'resume') hooks.onResume?.();
        refresh();
        return true;
      } catch (e) { hooks.onError?.(e); }
      refresh();
      return false;
    };
    const tick = () => {
      clearTimeout(ticker);
      if (!bar.isConnected) return;
      let any = false;
      for (const r of rows.values()) { paintNow(r); any = any || working(r._item?.state); }
      if (any) ticker = setTimeout(tick, 1000);
    };
    // Quins rastres se segueixen: el que treballa en segon pla (o en directe en
    // una altra pàgina). Quan acaba, una última lectura i prou.
    const track = items => {
      if (!W()) return [];
      const seen = new Set();
      for (const i of items) {
        seen.add(i.id);
        const want = i.state === 'running' || (i.state === 'live' && !(isHere(i) ? hooks.traced?.() : hooks.live?.()));
        let f = follow.get(i.id);
        if (want && !f) follow.set(i.id, f = { s: W().create(), box: null, on: true });
        else if (want && f && !f.gone) f.on = true;
        else if (f && f.on && !working(i.state)) { f.on = false; f.last = true; }
      }
      for (const id of [...follow.keys()]) if (!seen.has(id)) follow.delete(id);
      return [...follow].filter(([, f]) => f.on || f.last);
    };
    const isHere = i => working(i.state) && !!i.thread && hooks.here?.() === i.thread;
    const refresh = async () => {
      clearTimeout(timer);
      if (!bar.isConnected) return;
      let items;
      try { items = await list(wind); } catch (_) { items = null; }
      if (!bar.isConnected) return;
      if (items) {
        const pulls = track(items);
        await Promise.all(pulls.map(([id, f]) => pull(id, f)));
        if (!bar.isConnected) return;
        for (const [, f] of pulls) {
          if (f.last) { f.last = false; W().finish(f.s); }
          if (!f.box && f.s.items.length) f.box = W().block();
          if (f.box) { W().paint(f.box, f.s); f.box.hidden = !f.s.items.length; }
        }
        const here = items.find(isHere) || null;
        hooks.onHere?.(here, here && follow.get(here.id)?.s || null, here ? () => act(here.id, 'stop') : null);
        const shown = visible(items, Date.now()).filter(i => i !== here);
        const rowOf = i => {
          let r = rows.get(i.id);
          if (!r) rows.set(i.id, r = makeRow(i.id, act));
          fillRow(r, i, follow.get(i.id)?.box);
          return r;
        };
        // A la vista, el que treballa o et necessita; la resta, dins de «N acabats».
        const open = i => active(i.state) || i.state === 'blocked';
        const want = shown.filter(open).map(rowOf);
        const finished = shown.filter(i => !open(i)).map(rowOf);
        for (const id of [...rows.keys()]) if (!shown.some(i => i.id === id)) rows.delete(id);
        if (finished.length) {
          doneSum.textContent = finished.length === 1 ? t('1 encàrrec acabat', '1 finished task') : finished.length + t(' encàrrecs acabats', ' finished tasks');
          const inside = Array.from(done.children).slice(1);
          if (inside.length !== finished.length || finished.some((r, k) => inside[k] !== r)) done.replaceChildren(doneSum, ...finished);
          want.push(done);
        }
        const now = Array.from(bar.children);
        if (now.length !== want.length || want.some((r, k) => now[k] !== r)) bar.replaceChildren(...want);
        bar.hidden = !shown.length;
        hint.hidden = !bar.hidden;
        hint.textContent = t('Cap encàrrec recent.', 'No recent tasks.');
        tick();
      }
      if (!items && bar.hidden) hint.textContent = t('No s’han pogut carregar els encàrrecs.', 'Could not load tasks.');
      // En marxa, cada 3 s; quiet, una ullada cada minut (un encàrrec nou
      // neix d'un missatge teu, i en acabar el torn el xat ja es repinta).
      const busy = items && items.some(i => active(i.state));
      // Qui pinta la capçalera ho ha de saber: treballa en segon pla, no ha acabat.
      if (items && hooks.onActive) hooks.onActive(wind, !!busy);
      timer = setTimeout(refresh, busy ? BUSY_MS : IDLE_MS);
    };
    refresh();
    return { refresh, open() {
      if (panel.isConnected && !panel.open) panel.showModal();
    } };
  }

  root.gregalEncarrecs = { mount, visible, spent, row };
})(typeof window !== 'undefined' ? window : globalThis);
