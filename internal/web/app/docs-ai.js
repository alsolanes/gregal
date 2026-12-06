// L'assistent de Gregal Docs: el xat del costat del document obert, que el
// canvia amb POST /api/docs/{id}/ask (docs_ask.go) mentre el veus a la
// pàgina. Script clàssic (UMD): window.gregalDocAI al navegador, require()
// als tests de Node.
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.gregalDocAI = api;
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';

  const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
  const withScope = (url, scope) => (scope ? url + (url.includes('?') ? '&' : '?') + 'scope=' + scope : url);

  // parseSSE treu els events complets de buf: torna [events, la resta].
  function parseSSE(buf) {
    const out = [];
    let at;
    while ((at = buf.indexOf('\n\n')) >= 0) {
      const frame = buf.slice(0, at);
      buf = buf.slice(at + 2);
      let name = 'message', data = '';
      for (const line of frame.split('\n')) {
        if (line.startsWith('event:')) name = line.slice(6).trim();
        else if (line.startsWith('data:')) data += (data ? '\n' : '') + line.slice(5).replace(/^ /, '');
      }
      try { out.push({ name, data: data ? JSON.parse(data) : {} }); } catch (e) { out.push({ name, data: { raw: data } }); }
    }
    return [out, buf];
  }

  const SUGGEST = {
    doc: [['Millora la redacció', 'Polish the writing'], ['Afegeix un resum executiu al principi', 'Add an executive summary at the top'],
      ['Escurça\'l a la meitat', 'Cut it in half'], ['Tradueix-lo a l\'anglès', 'Translate it into Catalan'], ['Afegeix una taula amb les xifres clau', 'Add a table with the key figures']],
    deck: [['Fes els títols més potents', 'Make the titles punchier'], ['Afegeix una diapositiva de conclusions', 'Add a conclusions slide'],
      ['Converteix-la en 5 diapositives', 'Tighten it to 5 slides'], ['Afegeix una xifra destacada', 'Add a big-number slide']],
    sheet: [['Afegeix una fila de totals', 'Add a totals row'], ['Calcula la mitjana de cada columna', 'Average each column'],
      ['Afegeix una columna de percentatge', 'Add a percentage column']],
  };
  const threads = new Map(); // scope:id → [{role, text, changed}]

  // ai munta l'assistent a box per al document ctx {id, scope, kind, title}.
  // act: {api, tx, lang, selection() → text seleccionat al document}.
  // Torna {send(text), focus()}.
  function ai(box, ctx, act) {
    const { tx, lang } = act;
    const en = lang === 'en';
    const key = ctx.scope + ':' + ctx.id;
    const thread = threads.get(key) || [];
    threads.set(key, thread);
    let ctrl = null, picked = '';
    box.innerHTML = '<div class="dai-head"><span class="dai-mark" aria-hidden="true"></span><div class="dai-name"><strong>Gregal</strong><small>' +
      esc(tx('Edita aquest document amb tu', 'Edits this document with you')) + '</small></div>' +
      '<button type="button" class="dai-icon dai-new" title="' + esc(tx('Conversa nova', 'New conversation')) + '" aria-label="' + esc(tx('Conversa nova', 'New conversation')) + '"></button></div>' +
      '<div class="dai-log" role="log" aria-live="polite"></div>' +
      '<form class="dai-form"><div class="dai-sel" hidden><span></span><button type="button" aria-label="' + esc(tx('Treu la selecció', 'Drop the selection')) + '">×</button></div>' +
      '<textarea rows="1" placeholder="' + esc(tx('Demana un canvi o pregunta…', 'Ask for a change or a question…')) + '" aria-label="' + esc(tx('Missatge per a Gregal', 'Message to Gregal')) + '"></textarea>' +
      '<div class="dai-row"><span class="dai-hint">' + esc(tx('Veu els canvis a la pàgina mentre els fa', 'You see the changes on the page as it makes them')) + '</span>' +
      '<button type="submit" class="dai-send" aria-label="' + esc(tx('Envia', 'Send')) + '"></button></div></form>';
    const log = box.querySelector('.dai-log'), input = box.querySelector('textarea'), form = box.querySelector('.dai-form');
    const sel = box.querySelector('.dai-sel'), sendBtn = box.querySelector('.dai-send');
    const md = typeof self !== 'undefined' ? self.gregalMD : null;
    const render = t => (md ? md.render(t) : esc(t).replace(/\n/g, '<br>'));

    function paint() {
      if (!thread.length) {
        log.innerHTML = '<div class="dai-empty"><p>' + esc(tx('Demana-li el que faries amb un bon editor al costat: reescriure, resumir, traduir, donar format o afegir-hi seccions, diapositives o fórmules.',
          'Ask what you would ask a good editor sitting next to you: rewrite, summarise, translate, format, or add sections, slides or formulas.')) + '</p>' +
          '<div class="dai-chips">' + (SUGGEST[ctx.kind] || SUGGEST.doc).map(s => '<button type="button">' + esc(s[en ? 1 : 0]) + '</button>').join('') + '</div></div>';
        log.querySelectorAll('.dai-chips button').forEach(b => b.addEventListener('click', () => send(b.textContent)));
        return;
      }
      log.innerHTML = thread.map(m => m.role === 'user'
        ? '<div class="dai-msg dai-user">' + (m.selection ? '<span class="dai-quote">«' + esc(m.selection.slice(0, 140)) + (m.selection.length > 140 ? '…' : '') + '»</span>' : '') + esc(m.text) + '</div>'
        : '<div class="dai-msg dai-bot' + (m.error ? ' dai-error' : '') + '">' +
          (m.changed ? '<span class="dai-edits">' + esc(m.changed === 1 ? tx('1 canvi al document', '1 change to the document') : tx(m.changed + ' canvis al document', m.changed + ' changes to the document')) + '</span>' : '') +
          (m.text ? '<div class="dai-text">' + render(m.text) + '</div>' : (m.busy ? '<span class="dai-dots" aria-label="' + esc(tx('Escrivint', 'Writing')) + '"><i></i><i></i><i></i></span>' : '')) + '</div>').join('');
      log.scrollTop = log.scrollHeight;
    }

    function setBusy(on) {
      box.classList.toggle('dai-busy', on);
      sendBtn.setAttribute('aria-label', on ? tx('Atura', 'Stop') : tx('Envia', 'Send'));
    }

    async function send(text) {
      text = String(text || '').trim();
      if (!text || ctrl) return;
      const selection = picked;
      picked = ''; sel.hidden = true;
      const history = thread.filter(m => !m.error && m.text).slice(-12).map(m => ({ role: m.role, text: m.text }));
      thread.push({ role: 'user', text, selection });
      const bot = { role: 'assistant', text: '', changed: 0, busy: true };
      thread.push(bot);
      paint();
      setBusy(true);
      const my = ctrl = new AbortController();
      try {
        const r = await act.api(withScope('/api/docs/' + encodeURIComponent(ctx.id) + '/ask', ctx.scope), {
          method: 'POST', headers: { 'Content-Type': 'application/json' }, signal: my.signal,
          body: JSON.stringify({ message: text, history, selection }),
        });
        if (!r.ok) {
          const j = await r.json().catch(() => ({}));
          throw new Error(j.error || r.statusText);
        }
        const rd = r.body.getReader(), dec = new TextDecoder();
        let buf = '', streamed = '';
        for (;;) {
          const x = await rd.read();
          if (x.done) break;
          let evs;
          [evs, buf] = parseSSE(buf + dec.decode(x.value, { stream: true }));
          for (const ev of evs) {
            if (ev.name === 'token') { streamed += ev.data.token || ''; bot.text = streamed; }
            else if (ev.name === 'tool') { if (ev.data.ok && ev.data.action !== 'read') bot.changed++; streamed = ''; bot.text = ''; }
            else if (ev.name === 'done') { bot.text = ev.data.text || streamed || (bot.changed ? tx('Fet.', 'Done.') : ''); }
            else if (ev.name === 'error') throw new Error(ev.data.error || 'error');
          }
          paint();
        }
      } catch (e) {
        if (my.signal.aborted) bot.text = bot.text || tx('Aturat.', 'Stopped.');
        else { bot.error = true; bot.text = tx('No ho he pogut fer: ', 'I could not do it: ') + (e.message || e); }
      } finally {
        bot.busy = false;
        if (ctrl === my) ctrl = null;
        setBusy(false);
        paint();
      }
    }

    form.addEventListener('submit', e => {
      e.preventDefault();
      if (ctrl) { ctrl.abort(); return; }
      const t = input.value;
      input.value = '';
      input.style.height = '';
      send(t);
    });
    input.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); form.requestSubmit(); } });
    input.addEventListener('input', () => { input.style.height = ''; input.style.height = Math.min(input.scrollHeight, 180) + 'px'; });
    // El que tinguis seleccionat a la pàgina en entrar al camp: «sobre la selecció».
    input.addEventListener('focus', () => {
      const s = (act.selection && act.selection()) || '';
      if (s) { picked = s; sel.querySelector('span').textContent = tx('Sobre: «', 'About: «') + s.slice(0, 80) + (s.length > 80 ? '…' : '') + '»'; sel.hidden = false; }
    });
    sel.querySelector('button').addEventListener('click', () => { picked = ''; sel.hidden = true; input.focus(); });
    box.querySelector('.dai-new').addEventListener('click', () => { if (ctrl) ctrl.abort(); thread.length = 0; paint(); input.focus(); });
    paint();
    return { send, focus: () => input.focus() };
  }

  return { ai, parseSSE };
});
