// Gregal Vents: el que els vents faran sols (/api/winds/automations) i el que
// han fet per a tu (/api/winds/saved). Una sola peça per a la pàgina
// d'Automatitzacions, la vista «Desat» de l'espai dels vents i les pestanyes
// del perfil de cada vent (mateixa API que l'app d'Android).

import { idioma } from './i18n.js';

const tx = (ca, en) => (idioma() === 'en' ? en : ca);
const api = (p, o) => (window.gregal?.api ? window.gregal.api(p, o) : window.api ? window.api(p, o) : fetch(p, o));
const getJSON = async path => { const r = await api(path); if (!r.ok) throw new Error((await r.text()).trim() || r.status); return r.json(); };
const post = async (path, body) => {
  const r = await api(path, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  if (!r.ok) throw new Error((await r.text()).trim() || r.status);
  return r.json().catch(() => ({}));
};
const el = (tag, cls, text) => { const e = document.createElement(tag); if (cls) e.className = cls; if (text != null) e.textContent = text; return e; };
const btn = (label, fn, cls = 'auto-btn') => { const b = el('button', cls, label); b.type = 'button'; b.onclick = fn; return b; };

/** Una llista que no s'ha pogut llegir: què passa i un botó per tornar-hi. */
export function loadError(e, retry) {
  const box = el('div', 'load-error'); box.setAttribute('role', 'alert');
  box.append(el('p', '', e.message || String(e)), btn(tx('Torna-ho a provar', 'Try again'), retry));
  return box;
}

/** «avui 18:00», «demà 09:00», «dj. 21/11 09:00». */
export function whenText(iso, now = new Date()) {
  if (!iso) return '';
  const d = new Date(iso);
  if (isNaN(d)) return '';
  const hm = d.toLocaleTimeString(idioma() === 'en' ? 'en-GB' : 'ca-ES', { hour: '2-digit', minute: '2-digit' });
  const day = x => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((day(d) - day(now)) / 86400000);
  if (diff === 0) return tx('avui ', 'today ') + hm;
  if (diff === 1) return tx('demà ', 'tomorrow ') + hm;
  return d.toLocaleDateString(idioma() === 'en' ? 'en-GB' : 'ca-ES', { weekday: 'short', day: '2-digit', month: '2-digit' }) + ' ' + hm;
}

/** «d'aquí a 25 min», «d'aquí a 3 h», «fa 5 min»; buit si és lluny (B8, com a Android). */
export function relativeText(iso, now = new Date()) {
  if (!iso) return '';
  const d = new Date(iso);
  if (isNaN(d)) return '';
  const min = Math.floor((d.getTime() - now.getTime()) / 60000);
  if (min >= 0 && min < 60) return tx('d’aquí a ', 'in ') + Math.max(min, 1) + ' min';
  if (min >= 60 && min <= 720) return tx('d’aquí a ', 'in ') + Math.round(min / 60) + ' h';
  if (min < 0 && min > -60) return tx('fa ', '') + -min + tx(' min', ' min ago');
  return '';
}

const tzName = () => { try { return Intl.DateTimeFormat().resolvedOptions().timeZone || ''; } catch (_) { return ''; } };

/** «Demà» a la mateixa hora (o les 09:00), amb el desplaçament local, RFC3339. */
export function tomorrowIso(nextAt, now = new Date()) {
  const base = nextAt ? new Date(nextAt) : null;
  const ok = base && !isNaN(base);
  const d = new Date(now.getTime()); d.setDate(d.getDate() + 1);
  d.setHours(ok ? base.getHours() : 9, ok ? base.getMinutes() : 0, 0, 0);
  const off = -d.getTimezoneOffset(), sign = off >= 0 ? '+' : '-', p = n => String(Math.abs(n)).padStart(2, '0');
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())}T${p(d.getHours())}:${p(d.getMinutes())}:00${sign}${p(Math.trunc(off / 60))}:${p(off % 60)}`;
}

const KIND = {
  reminder: ['Recordatori', 'Reminder'], task: ['Encàrrec', 'Errand'], followup: ['Seguiment', 'Follow-up'],
  watch: ['Vigila', 'Watch'], routine: ['Rutina', 'Routine'],
};
const kindLabel = k => tx(...(KIND[k] || [k, k]));

function repeatText(a) {
  if (a.repeat === 'daily') return tx('cada dia ', 'daily ') + (a.time || '');
  if (a.repeat === 'interval') return tx('cada ', 'every ') + a.interval_h + ' h';
  if (a.repeat === 'watch') return tx('quan hi hagi novetats', "when there's news");
  return '';
}

/** Filtres de la llista: el mateix tall que a Android. */
export function filterItems(items, filter, now = new Date()) {
  const endOfDay = new Date(now.getFullYear(), now.getMonth(), now.getDate(), 23, 59, 59).getTime();
  switch (filter) {
    case 'today': return items.filter(a => a.enabled && a.next_at && new Date(a.next_at).getTime() <= endOfDay);
    case 'followup': return items.filter(a => a.kind === 'followup');
    case 'reminder': return items.filter(a => a.kind === 'reminder' || a.kind === 'task');
    case 'watch': return items.filter(a => a.kind === 'watch');
    case 'routine': return items.filter(a => a.kind === 'routine');
    case 'paused': return items.filter(a => !a.enabled);
    default: return items;
  }
}

function chips(options, selected, onPick) {
  const row = el('div', 'act-chips');
  for (const [key, label] of options) {
    const c = btn(label, () => onPick(key), 'act-chip' + (key === selected ? ' on' : ''));
    c.setAttribute('aria-pressed', String(key === selected));
    row.append(c);
  }
  return row;
}

/** Llista d'automatitzacions amb accions. opts.wind = només d'un vent. */
export async function renderAutomations(box, opts = {}) {
  const wind = opts.wind || '';
  box.replaceChildren(el('p', 'auto-help', tx('Carregant…', 'Loading…')));
  let data;
  try { data = await getJSON('/api/winds/automations' + (wind ? '?wind=' + encodeURIComponent(wind) : '')); }
  catch (e) { box.replaceChildren(loadError(e, () => renderAutomations(box, opts))); return; }
  const items = data.items || [], counts = data.counts || {};
  const status = el('p', 'auto-status'); status.setAttribute('role', 'status');
  let filter = box.dataset.filter || 'all';
  const act = async (a, action, okMsg) => {
    status.textContent = tx('Un moment…', 'One moment…');
    try {
      const path = { run: '/api/winds/rutines/run', pause: '/api/winds/rutines/toggle', resume: '/api/winds/rutines/toggle', delete: '/api/winds/rutines/delete' }[action];
      const body = action === 'pause' ? { id: a.id, enabled: false } : action === 'resume' ? { id: a.id, enabled: true } : { id: a.id };
      await post(path, body);
      await renderAutomations(box, opts);
      const s = box.querySelector('.auto-status'); if (s) s.textContent = okMsg;
    } catch (e) { status.textContent = '⚠ ' + (e.message || e); }
  };
  const draw = () => {
    box.dataset.filter = filter;
    box.replaceChildren(status);
    if (typeof opts.onCount === 'function') opts.onCount(items.length);
    if (!items.length) {
      box.append(el('p', 'auto-empty', wind
        ? tx('Aquest vent encara no té res programat. Demana-li un recordatori o una rutina al xat.', 'This wind has nothing scheduled yet. Ask it for a reminder or a routine in the chat.')
        : tx('Encara no hi ha res programat. Demana-ho parlant: «avisa’m demà a les 9», «cada matí mira si hi ha concerts», o encén la vigilància d’un vent.',
          'Nothing scheduled yet. Just ask: “remind me tomorrow at 9”, “every morning check for concerts”, or turn on a wind’s watch.')));
      return;
    }
    // compact: dins de Feina, només les files (sense resum ni filtres).
    if (!wind && !opts.compact) {
      const sum = el('div', 'act-summary');
      for (const [n, a, b] of [[counts.today, 'avui', 'today'], [counts.week, 'aquesta setmana', 'this week'], [counts.paused, 'en pausa', 'paused']]) {
        const c = el('div', 'act-count'); c.append(el('strong', '', String(n || 0)), el('span', '', tx(a, b))); sum.append(c);
      }
      box.append(sum);
    }
    const kinds = new Set(items.map(a => a.kind));
    const options = [['all', tx('Tot', 'All')]];
    if (counts.today) options.push(['today', tx('Avui', 'Today')]);
    if (kinds.has('followup')) options.push(['followup', tx('Seguiments', 'Follow-ups')]);
    if (kinds.has('reminder') || kinds.has('task')) options.push(['reminder', tx('Recordatoris', 'Reminders')]);
    if (kinds.has('watch')) options.push(['watch', tx('Vigilàncies', 'Watches')]);
    if (kinds.has('routine')) options.push(['routine', tx('Rutines', 'Routines')]);
    if (counts.paused) options.push(['paused', tx('En pausa', 'Paused')]);
    if (options.length > 2 && !opts.compact) box.append(chips(options, filter, k => { filter = k; draw(); }));
    const shown = filterItems(items, filter);
    if (!shown.length) box.append(el('p', 'auto-empty', tx('Res en aquest filtre.', 'Nothing in this filter.')));
    for (const a of shown) box.append(row(a));
  };
  const row = a => {
    const r = el('div', 'auto-row act-row' + (a.enabled ? '' : ' off'));
    if (!wind && window.gregalWinds?.face) {
      const f = el('span', 'act-face'); try { f.append(window.gregalWinds.face({ name: a.wind_name, color: a.wind_color || '#FF9F00', style: a.wind_style || 'pso' }, false)); } catch (_) { /* sense cara */ }
      r.append(f);
    }
    const main = el('div', 'auto-main');
    const meta = [kindLabel(a.kind), wind ? '' : a.wind_name, a.enabled ? whenText(a.next_at) : tx('en pausa', 'paused'), a.enabled ? relativeText(a.next_at) : '', repeatText(a)].filter(Boolean).join(' · ');
    main.append(el('strong', '', a.title), el('span', 'auto-sub', meta + (a.last_status === 'error' ? tx(' · ⚠ va fallar', ' · ⚠ failed') : '')));
    if (a.detail && a.detail !== a.title) { const d = el('details', 'act-detail'); d.append(el('summary', '', tx('Què farà', 'What it will do')), el('p', '', a.detail)); main.append(d); }
    if (a.kind === 'routine' && a.howto) main.append(el('p', 'auto-sub', tx('Com ho vols: ', 'How you want it: ') + a.howto.split('\n').map(l => l.replace(/^\s*-\s*/, '').trim()).filter(Boolean).join(' · ')));
    if (a.kind === 'routine' && a.refs) main.append(el('span', 'auto-sub', a.refs + tx(' exemples desats', ' saved examples')));
    const actions = el('div', 'auto-actions');
    if (a.enabled) actions.append(btn(tx('Fes-ho ara', 'Run now'), () => act(a, 'run', tx('En marxa: el resultat sortirà al xat del vent.', 'Running: the result will show up in the wind’s chat.'))));
    if (a.can_pause) actions.append(btn(a.enabled ? tx('Pausa', 'Pause') : tx('Reprèn', 'Resume'), () => act(a, a.enabled ? 'pause' : 'resume', a.enabled ? tx('En pausa.', 'Paused.') : tx('Represa.', 'Resumed.')), 'auto-btn subtle'));
    const hist = el('div', 'auto-history'); hist.hidden = true;
    const form = el('div', 'auto-history'); form.hidden = true;
    // B8: editar, ajornar i ensenyar, sempre sobre el mateix id.
    const b8 = async (path, body, okMsg) => {
      status.textContent = tx('Un moment…', 'One moment…');
      try {
        await post(path, body);
        await renderAutomations(box, opts);
        const s = box.querySelector('.auto-status'); if (s) s.textContent = okMsg; // el missatge del servidor és per al model (en català)
      } catch (e) { status.textContent = '⚠ ' + (e.message || e); }
    };
    const field = (label, value, multi) => {
      const l = el('label', 'act-field'), i = el(multi ? 'textarea' : 'input');
      i.value = value || ''; if (multi) i.rows = 3;
      l.append(el('span', '', label), i); form.append(l); return i;
    };
    const check = (label, on) => { const l = el('label', 'vw-check'), c = el('input'); c.type = 'checkbox'; c.checked = on; l.append(c, el('span', '', label)); form.append(l); return c; };
    const openForm = build => { form.hidden = !form.hidden; if (!form.hidden) { form.replaceChildren(); build(); } };
    const isReminder = a.kind === 'reminder' || a.kind === 'task' || a.kind === 'followup';
    const snooze = (label, body) => actions.append(btn(label, () => b8('/api/winds/remind/edit', { id: a.id, tz: tzName(), ...body }, tx('Ajornat.', 'Snoozed.')), 'auto-btn subtle'));
    if (isReminder) {
      actions.append(btn(tx('Edita', 'Edit'), () => openForm(() => {
        const text = field(tx('Què t’ha de dir', 'What it should tell you'), a.text || a.title, true);
        const at = field(tx('Quan (09:00, 21/11 18:30, +2h…; buit = igual)', 'When (09:00, 21/11 18:30, +2h…; empty = same)'), '');
        form.append(el('p', 'auto-help', tx('Hora d’aquest ordinador: ', 'This computer’s time: ') + tzName()));
        form.append(btn(tx('Desa', 'Save'), () => b8('/api/winds/remind/edit', { id: a.id, op: 'edit', text: text.value.trim(), at: at.value.trim(), tz: tzName() }, tx('Desat.', 'Saved.'))));
      }), 'auto-btn subtle'));
      snooze(tx('Ajorna 10 min', 'Snooze 10 min'), { op: 'snooze', minutes: 10 });
      snooze('1 h', { op: 'snooze', minutes: 60 });
      snooze(tx('Demà', 'Tomorrow'), { op: 'reschedule', at: tomorrowIso(a.next_at) });
    }
    if (a.kind === 'routine') {
      actions.append(btn(tx('Edita', 'Edit'), () => openForm(() => {
        const prompt = field(tx('Què ha de fer', 'What it should do'), a.text || a.detail, true);
        const when = a.repeat === 'daily' ? field(tx('Cada dia a (HH:MM)', 'Every day at (HH:MM)'), a.time) : field(tx('Cada (hores)', 'Every (hours)'), String(a.interval_h || ''));
        const howto = field(tx('Com ho vols (una indicació per línia)', 'How you want it (one instruction per line)'), a.howto, true);
        const clear = a.refs ? check(tx('Treu els exemples desats', 'Remove saved examples') + ' (' + a.refs + ')', false) : null;
        form.append(btn(tx('Desa', 'Save'), () => {
          const body = { id: a.id, prompt: prompt.value.trim(), howto: howto.value.trim() };
          if (a.repeat === 'daily') body.time = when.value.trim(); else body.interval_h = parseFloat(when.value.replace(',', '.'));
          if (clear?.checked) body.keep_refs = [];
          b8('/api/winds/rutines/edit', body, tx('Desat.', 'Saved.'));
        }));
      }), 'auto-btn subtle'));
      actions.append(btn(tx('Ensenya-li', 'Teach it'), () => openForm(() => {
        form.append(el('p', 'auto-help', tx('Fes-ho així la propera vegada: desa una indicació a aquesta rutina. La pots revisar i editar; només és text, no aprèn de vídeos ni demostracions.',
          'Do it like this next time: saves an instruction to this routine. You can review and edit it; it’s only text, it doesn’t learn from videos or demonstrations.')));
        const ins = field(tx('Indicació (p. ex. «només els tres més barats, en una taula»)', 'Instruction (e.g. “only the three cheapest, in a table”)'), '', true);
        const last = a.last_status === 'ok' ? check(tx('Guarda l’últim resultat com a exemple', 'Keep the last result as an example'), true) : null;
        form.append(btn(tx('Desa', 'Save'), () => b8('/api/winds/rutines/teach', { id: a.id, instruction: ins.value.trim(), ref_last: !!last?.checked }, tx('Desat a la rutina.', 'Saved to the routine.'))));
      }), 'auto-btn subtle'));
    }
    if (a.kind === 'routine' || a.kind === 'watch') actions.append(btn(tx('Historial', 'History'), async () => {
      hist.hidden = !hist.hidden;
      if (hist.hidden || hist.dataset.loaded) return;
      hist.replaceChildren(el('p', 'auto-help', tx('Carregant…', 'Loading…')));
      try {
        const runs = (await getJSON('/api/winds/rutines/runs?id=' + encodeURIComponent(a.id))).runs || [];
        hist.replaceChildren();
        if (!runs.length) hist.append(el('p', 'auto-empty', tx('Encara no ha corregut mai.', 'It has not run yet.')));
        for (const run of runs) {
          const item = el('details', 'auto-run');
          item.append(el('summary', '', whenText(run.started_at) + ' · ' + (run.status === 'ok' ? (run.output ? '✓' : tx('✓ en silenci', '✓ quiet')) : '⚠ ' + (run.error || run.status))),
            el('pre', '', (run.output || run.error || '').slice(0, 4000)));
          hist.append(item);
        }
        hist.dataset.loaded = '1';
      } catch (e) { hist.replaceChildren(el('p', 'auto-help', '⚠ ' + e.message)); }
    }, 'auto-btn subtle'));
    actions.append(btn(a.kind === 'followup' ? tx('Desfés', 'Undo') : tx('Treu', 'Remove'), async () => {
      if (await (globalThis.gregalConfirm||confirm)(tx('Treure aquesta automatització?', 'Remove this automation?') + '\n\n' + a.title, { danger: true, ok: tx('Treu', 'Remove') })) act(a, 'delete', tx('Fet, l’he tret.', 'Done, removed.'));
    }, 'auto-btn subtle'));
    r.append(main, actions, form, hist);
    return r;
  };
  draw();
}

const SAVED = {
  received: ['mail', 'Rebut', 'Received'], doc: ['office', 'Documents', 'Documents'], web: ['navegador', 'Webs', 'Websites'], chart: ['chart', 'Gràfics', 'Charts'],
  image: ['image', 'Imatges', 'Images'], card: ['knowledge', 'Fitxes', 'Cards'], link: ['publicacions', 'Fonts', 'Sources'],
};

/** La icona de la shell davant d'una peça desada. */
export function kindIcon(name) {
  const s = el('span', 'saved-icon'); s.setAttribute('aria-hidden', 'true');
  s.innerHTML = window.gregalIcon?.(name || 'office') || '';
  return s;
}

function dayText(ts) {
  if (!ts) return '';
  const d = new Date(ts * 1000), now = new Date();
  const day = x => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((day(now) - day(d)) / 86400000);
  if (diff === 0) return tx('avui', 'today');
  if (diff === 1) return tx('ahir', 'yesterday');
  return d.toLocaleDateString(idioma() === 'en' ? 'en-GB' : 'ca-ES');
}

/** Galeria del que han fet els vents. opts.wind = només d'un vent; opts.onCard(item) obre una fitxa. */
export async function renderSaved(box, opts = {}) {
  const wind = opts.wind || '';
  box.replaceChildren(el('p', 'auto-help', tx('Carregant…', 'Loading…')));
  let items;
  try { items = (await getJSON('/api/winds/saved' + (wind ? '?wind=' + encodeURIComponent(wind) : ''))).items || []; }
  catch (e) { box.replaceChildren(loadError(e, () => renderSaved(box, opts))); return; }
  // Si encara no han fet res però han citat fonts, s'obre per les fonts: millor que una llista buida.
  let kind = items.some(i => i.kind !== 'link') ? '' : 'link', who = '';
  const draw = () => {
    box.replaceChildren();
    if (!items.length) {
      box.append(el('p', 'auto-empty', wind ? tx('Aquest vent encara no t’ha fet cap document, web ni gràfic.', "This wind hasn't made you any document, website or chart yet.")
        : tx('Quan un vent et faci un document, una web o un gràfic, també sortirà aquí.', 'When a wind makes you a document, a website or a chart, it shows up here too.')));
      return;
    }
    const kinds = new Set(items.map(i => i.kind));
    const options = [['', tx('Feina feta', 'Made')], ...Object.keys(SAVED).filter(k => kinds.has(k)).map(k => [k, tx(SAVED[k][1], SAVED[k][2])])];
    box.append(chips(options, kind, k => { kind = k; draw(); }));
    if (!wind) {
      const winds = [...new Map(items.map(i => [i.wind, i.wind_name])).entries()];
      if (winds.length > 1) box.append(chips([['', tx('Tots', 'All')], ...winds], who, k => { who = k; draw(); }));
    }
    const shown = items.filter(i => (kind ? i.kind === kind : i.kind !== 'link') && (!who || i.wind === who)).slice(0, 150);
    if (!shown.length) box.append(el('p', 'auto-empty', tx('Res en aquest filtre.', 'Nothing in this filter.')));
    const grid = el('div', 'saved-grid');
    for (const it of shown) grid.append(card(it));
    box.append(grid);
  };
  const card = it => {
    const c = el('article', 'saved-card saved-' + it.kind);
    const head = el('div', 'saved-head');
    head.append(kindIcon((SAVED[it.kind] || [])[0]));
    const title = it.url && it.kind !== 'image' && it.kind !== 'chart' ? el('a', 'saved-title', it.title || it.url) : el('strong', 'saved-title', it.title || tx(...(SAVED[it.kind] || ['', '']).slice(1)));
    if (title.tagName === 'A') {
      title.href = it.url; title.target = '_blank'; title.rel = 'noopener';
      if (it.kind === 'doc') title.dataset.gregalDoc = '1';
    }
    head.append(title);
    c.append(head);
    if (it.kind === 'chart') {
      // plots.js converteix sol qualsevol bloc gregal-plot del document en gràfic.
      const pre = el('pre', 'codeblock lang-gregal-plot'); pre.append(el('code', '', it.spec)); c.append(pre);
    } else if (it.kind === 'image') {
      const img = el('img', 'saved-img'); img.src = it.url; img.alt = it.title || ''; img.loading = 'lazy'; img.referrerPolicy = 'no-referrer';
      const a = el('a'); a.href = it.url; a.target = '_blank'; a.rel = 'noopener'; a.append(img); c.append(a);
    } else if (it.kind === 'received') {
      // Algú de l'app t'ho ha enviat (winds_share.go): el missatge sencer, com al xat.
      if (it.unread) c.classList.add('unread');
      const md = el('div', 'saved-md vw-message-text md');
      if (window.gregalMD) md.innerHTML = window.gregalMD.render(it.text || ''); else md.textContent = it.text || '';
      c.append(md);
      const row = el('div', 'saved-actions');
      if (window.gregalShare) row.append(window.gregalShare.button(() => it.text || '', { from: it.wind_name || '' }));
      row.append(btn(tx('Treu-ho', 'Remove'), async () => {
        try { await api('/api/winds/inbox', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id: it.id, action: 'forget' }) }); items = items.filter(x => x !== it); draw(); } catch (_) {}
      }, 'auto-btn subtle'));
      c.append(row);
    } else if (it.kind === 'card' && opts.onCard) {
      c.append(btn(tx('Obre la fitxa', 'Open card'), () => opts.onCard(it), 'auto-btn subtle'));
    }
    c.append(el('p', 'saved-meta', [it.kind === 'received' ? tx('De ', 'From ') + it.from + (it.wind_name ? ' · ' + it.wind_name : '') : wind ? '' : it.wind_name, it.where, dayText(it.ts)].filter(Boolean).join(' · ')));
    return c;
  };
  draw();
  // Vist: el que t'han enviat deixa de ser nou.
  if (items.some(i => i.unread)) api('/api/winds/inbox', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ id: '*', action: 'read' }) }).catch(() => {});
}

// ---- Activitat: el que els vents han fet pel seu compte (/api/winds/activity) ----

const ACT_PAGE = 50;
const ACT_KIND = { task: ['Encàrrec', 'Errand'], news: ['Novetat', 'News'], routine: ['Rutina', 'Routine'], heartbeat: ['Vigila', 'Watch'], reminder: ['Recordatori', 'Reminder'] };
const ACT_STATUS = {
  done: ['done', 'Fet', 'Done'], ok: ['done', 'Fet', 'Done'], read: ['done', 'Llegit', 'Read'],
  failed: ['failed', 'Ha fallat', 'Failed'], error: ['failed', 'Ha fallat', 'Failed'],
  cancelled: ['failed', 'Cancel·lat', 'Cancelled'], interrupted: ['failed', 'Interromput', 'Interrupted'],
  running: ['waiting', 'En marxa', 'Running'], unread: ['waiting', 'Per llegir', 'Unread'],
};

/** L'estat com a xip: fet, ha fallat o espera (en marxa, per llegir). */
export function statusChip(it) {
  const s = ACT_STATUS[it.status];
  return s ? { key: s[0], label: tx(s[1], s[2]) } : null;
}

/** Què obre l'enllaç: la feina, el xat del vent (on parlen la novetat, el cor i el recordatori) o el run de la rutina. */
export function activityLink(it) {
  return { task: 'task', news: 'chat', heartbeat: 'chat', reminder: 'chat', routine: 'run' }[it.kind] || '';
}

/** Els elements per dia local, en l'ordre que arriben (de més nou a més vell). */
export function groupByDay(items, now = new Date()) {
  const day = x => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const groups = [];
  for (const it of items) {
    const d = new Date(it.at), key = day(d);
    let g = groups[groups.length - 1];
    if (!g || g.key !== key) {
      const diff = Math.round((day(now) - key) / 86400000);
      const label = diff === 0 ? tx('Avui', 'Today') : diff === 1 ? tx('Ahir', 'Yesterday')
        : d.toLocaleDateString(idioma() === 'en' ? 'en-GB' : 'ca-ES', { weekday: 'long', day: 'numeric', month: 'long' });
      g = { key, label, items: [] };
      groups.push(g);
    }
    g.items.push(it);
  }
  return groups;
}

/** Línia de temps de l'activitat. opts.wind = només d'un vent; opts.winds = els vents (cara i nom); opts.onOpen(item, 'task'|'chat') obre la feina o el xat. */
export async function renderActivity(box, opts = {}) {
  const wind = opts.wind || '';
  const url = before => '/api/winds/activity?' + new URLSearchParams({ ...(wind ? { wind } : {}), ...(before ? { before } : {}), limit: ACT_PAGE });
  box.replaceChildren(el('p', 'auto-help', tx('Carregant…', 'Loading…')));
  let items;
  try { items = (await getJSON(url())).items || []; }
  catch (e) { box.replaceChildren(loadError(e, () => renderActivity(box, opts))); return; }
  if (!items.length) {
    box.replaceChildren(el('p', 'auto-empty', wind
      ? tx('Aquest vent encara no ha fet res pel seu compte. Quan acabi una feina, et porti una novetat o corri una rutina, sortirà aquí.', "This wind hasn't done anything on its own yet. When it finishes a job, brings you news or runs a routine, it shows up here.")
      : tx('Encara no hi ha activitat. Quan un vent acabi una feina, et porti una novetat o corri una rutina, sortirà aquí.', 'Nothing yet. When a wind finishes a job, brings you news or runs a routine, it shows up here.')));
    return;
  }
  const row = it => {
    const w = (opts.winds || []).find(x => x.id === it.wind) || { id: it.wind, name: it.wind, color: '#BFC7DF', style: 'psn' };
    const r = el('div', 'auto-row act-row act-item');
    if (window.gregalWinds?.face) { const f = el('span', 'act-face'); f.append(window.gregalWinds.face(w, false)); r.append(f); }
    const main = el('div', 'auto-main'), head = el('div', 'act-head');
    head.append(el('strong', '', it.title || tx(...(ACT_KIND[it.kind] || [it.kind, it.kind]))));
    const chip = statusChip(it);
    if (chip) head.append(el('span', 'act-state is-' + chip.key, chip.label));
    const hm = new Date(it.at).toLocaleTimeString(idioma() === 'en' ? 'en-GB' : 'ca-ES', { hour: '2-digit', minute: '2-digit' });
    main.append(head, el('span', 'auto-sub', [hm, wind ? '' : w.name, tx(...(ACT_KIND[it.kind] || [it.kind, it.kind]))].filter(Boolean).join(' · ')));
    r.append(main);
    const link = activityLink(it), actions = el('div', 'auto-actions');
    if (link === 'run') {
      const hist = el('div', 'auto-history auto-run'); hist.hidden = true;
      actions.append(btn(tx('Mostra el resultat', 'Show the result'), async () => {
        hist.hidden = !hist.hidden;
        if (hist.hidden || hist.dataset.loaded) return;
        hist.replaceChildren(el('p', 'auto-help', tx('Carregant…', 'Loading…')));
        try {
          const runs = (await getJSON('/api/winds/rutines/runs?id=' + encodeURIComponent(it.ref))).runs || [];
          const at = new Date(it.at).getTime();
          const run = runs.find(x => [x.finished_at, x.started_at].some(v => new Date(v).getTime() === at));
          hist.replaceChildren(run ? el('pre', '', (run.output || run.error || tx('En silenci: no hi havia res a dir.', 'Quiet: nothing to report.')).slice(0, 4000))
            : el('p', 'auto-empty', tx('Aquest resultat ja no es guarda.', 'This result is no longer kept.')));
          hist.dataset.loaded = '1';
        } catch (e) { hist.replaceChildren(el('p', 'auto-help', '⚠ ' + (e.message || e))); }
      }, 'auto-btn subtle'));
      r.append(actions, hist);
    } else if (link && opts.onOpen) {
      actions.append(btn(link === 'task' ? tx('Obre la feina', 'Open the work') : tx('Obre el xat', 'Open the chat'), () => opts.onOpen(it, link), 'auto-btn subtle'));
      r.append(actions);
    }
    return r;
  };
  const list = el('div', 'act-timeline'), foot = el('div', 'act-more');
  const draw = () => list.replaceChildren(...groupByDay(items).map(g => { const s = el('section', 'act-day'); s.append(el('h3', '', g.label), ...g.items.map(row)); return s; }));
  let more = items.length === ACT_PAGE, loading = false, observer = null;
  const olderBtn = () => btn(tx('Més antigues', 'Older'), older, 'auto-btn subtle');
  // En arribar al final (o amb el botó, per a qui no fa servir la roda), les més velles.
  async function older() {
    if (loading || !more) return;
    loading = true;
    foot.replaceChildren(el('p', 'auto-help', tx('Carregant…', 'Loading…')));
    try {
      const page = (await getJSON(url(items[items.length - 1].at))).items || [];
      items = items.concat(page);
      more = page.length === ACT_PAGE;
      draw();
      foot.replaceChildren(...(more ? [olderBtn()] : []));
      if (!more) observer.disconnect();
    } catch (e) { foot.replaceChildren(loadError(e, older)); }
    loading = false;
  }
  draw();
  box.replaceChildren(list, foot);
  if (more) {
    foot.append(olderBtn());
    observer = new IntersectionObserver(entries => { if (entries.some(e => e.isIntersecting)) older(); });
    observer.observe(foot);
  }
}

window.gregalLoadError = loadError;
window.gregalVentsActivity = { renderAutomations, renderSaved, renderActivity, whenText, filterItems };
