// Encàrrecs d'un vent dins del seu xat (winds_encarrec.go, /api/winds/encarrecs):
// la feina llarga que continua sola. A dalt del fil, una franja amb els que
// treballen o esperen i els últims acabats, amb l'estat, el temps de feina,
// «Atura» i, si es van quedar a mitges, «Reprèn». Mentre n'hi ha un en marxa
// es posa al dia sola.
(function (root) {
  'use strict';
  const ca = () => document.documentElement.lang === 'ca', t = (a, b) => ca() ? a : b;
  const el = (tag, cls, text) => { const n = document.createElement(tag); if (cls) n.className = cls; if (text !== undefined) n.textContent = text; return n; };
  const RECENT_DONE = 3, RECENT_MS = 24 * 3600 * 1000;
  const states = {
    live: ['Treballant', 'Working'], running: ['Treballant en segon pla', 'Working in the background'],
    waiting: ['Espera la teva resposta', 'Waiting for you'], done: ['Fet', 'Done'], blocked: ['Et necessita', 'Needs you'],
    stopped: ['Aturat', 'Stopped'], failed: ['No ha pogut acabar', 'Could not finish'],
  };
  const reasons = { budget: ['ha arribat al límit de temps o de passos', 'reached its time or step limit'], stuck: ['s’ha encallat', 'got stuck'] };
  const active = s => s === 'live' || s === 'running' || s === 'waiting';

  // Quins es veuen: tots els que treballen o esperen, i els acabats de les
  // últimes 24 h (com a molt 3), del més nou al més vell.
  function visible(items, now) {
    const on = items.filter(i => active(i.state));
    const off = items.filter(i => !active(i.state) && now - Date.parse(i.updated || 0) < RECENT_MS).slice(0, RECENT_DONE);
    return on.concat(off);
  }

  function spent(s) {
    s = Math.max(0, Math.round(s || 0));
    if (s < 60) return t('menys d’un minut', 'under a minute');
    const h = Math.floor(s / 3600), m = Math.round((s % 3600) / 60);
    return h ? h + ' h' + (m ? ' ' + m + ' min' : '') : m + ' min';
  }

  function row(item, act) {
    const r = el('div', 'vw-encarrec is-' + item.state);
    r.dataset.id = item.id;
    const copy = el('div', 'vw-encarrec-copy');
    copy.append(el('strong', '', item.goal || t('Encàrrec', 'Task')));
    const st = states[item.state] || [item.state, item.state];
    let line = t(st[0], st[1]);
    const why = reasons[item.reason];
    if (why) line += ' · ' + t(why[0], why[1]);
    line += ' · ' + spent(item.active_s) + ' · ' + (item.steps || 0) + t(' passos', ' steps');
    copy.append(el('small', '', line));
    r.append(el('span', 'vw-encarrec-dot'), copy);
    const button = (label, action) => { const b = el('button', 'vw-encarrec-act', label); b.type = 'button'; b.onclick = () => { b.disabled = true; act(item.id, action); }; r.append(b); };
    if (active(item.state)) button(t('Atura', 'Stop'), 'stop');
    else if (item.resumable) button(t('Reprèn', 'Resume'), 'resume');
    return r;
  }

  async function list(wind) {
    const r = await root.api('/api/winds/encarrecs?wind=' + encodeURIComponent(wind));
    if (!r.ok) throw new Error(String(r.status));
    return (await r.json()).items || [];
  }

  // mount posa la franja just abans del fil (com la barra de l'equip).
  function mount(messages, wind, hooks = {}) {
    if (!messages || !wind) return null;
    const bar = el('section', 'vw-encarrecs');
    bar.setAttribute('aria-label', t('Encàrrecs', 'Tasks'));
    bar.hidden = true;
    messages.before(bar);
    let timer = 0;
    const act = async (id, action) => {
      try {
        const r = await root.api('/api/winds/encarrecs', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id, action }) });
        if (!r.ok) throw new Error(await r.text());
        if (action === 'resume') hooks.onResume?.();
      } catch (e) { hooks.onError?.(e); }
      refresh();
    };
    const refresh = async () => {
      clearTimeout(timer);
      if (!bar.isConnected) return;
      let items;
      try { items = await list(wind); } catch (_) { items = null; }
      if (!bar.isConnected) return;
      if (items) {
        const shown = visible(items, Date.now());
        bar.replaceChildren(...shown.map(i => row(i, act)));
        bar.hidden = !shown.length;
      }
      // En marxa, cada 5 s; quiet, una ullada cada minut (un encàrrec nou
      // neix d'un missatge teu, i en acabar el torn el xat ja es repinta).
      const busy = items && items.some(i => active(i.state));
      timer = setTimeout(refresh, busy ? 5000 : 60000);
    };
    refresh();
    return { refresh };
  }

  root.gregalEncarrecs = { mount, visible, spent };
})(typeof window !== 'undefined' ? window : globalThis);
