// El rastre d'un vent que treballa (winds_trace.go): el que pensa i les crides
// a eines amb els arguments i el resultat, en un bloc que s'obre. El mateix bloc
// per a dos orígens: els events `trace` d'un torn en directe
// (/api/winds/chat/stream, el raonament arriba a trossos que s'hi afegeixen) i
// els d'un encàrrec en segon pla (/api/winds/encarrecs/trace, amb `seq`: el
// raonament d'un pas és un sol event que creix i torna amb un seq nou, i
// substitueix el d'abans). Com TurnTrace.kt a l'Android.
(function (root) {
  'use strict';
  const THINK_MAX = 8192, TARGET_MAX = 120, PREVIEW = 90;
  const doc = () => root.document || (typeof document !== 'undefined' ? document : null);
  const langNow = () => doc()?.documentElement?.lang === 'ca' ? 'ca' : 'en';
  const tr = (lang, a, b) => lang === 'ca' ? a : b;

  // L'estat: els passos en ordre i l'últim seq vist (0 al flux en directe).
  const create = () => ({ items: [], seq: 0, n: 0 });
  const reset = s => { s.items = []; s.seq = 0; s.n = 0; return s; };

  // Tanca el pensament obert (una eina en marxa no: la tanca el seu resultat).
  function close(s) {
    const last = s.items[s.items.length - 1];
    if (last && last.kind === 'thinking' && last.state === 'running') last.state = 'done';
  }

  // apply posa un event al rastre. Torna true si ha canviat alguna cosa.
  function apply(s, ev) {
    if (!s || !ev || typeof ev !== 'object') return false;
    const seqd = typeof ev.seq === 'number';
    if (seqd) { if (ev.seq <= s.seq) return false; s.seq = ev.seq; }
    const step = ev.step || 0, last = s.items[s.items.length - 1];
    if (ev.kind === 'thinking') {
      const text = String(ev.text || '');
      // El mateix pas que l'últim: amb seq el text ja és sencer (substitueix); al flux, és un tros més.
      if (last && last.kind === 'thinking' && last.step === step && (seqd || last.state === 'running')) {
        const next = seqd ? text : (last.text + text);
        if (next === last.text) return seqd;
        last.text = next.slice(0, THINK_MAX); last.state = 'running'; if (ev.at) last.at = ev.at;
        return true;
      }
      if (!text.trim()) return seqd;
      close(s);
      s.items.push({ key: 'k' + (++s.n), kind: 'thinking', step, text: text.trimStart().slice(0, THINK_MAX), state: 'running', at: ev.at || '' });
      return true;
    }
    if (ev.kind === 'tool') {
      const key = ev.id || 'c' + (s.n + 1);
      if (s.items.some(x => x.key === key)) return seqd;
      close(s); s.n++;
      s.items.push({ key, kind: 'tool', step, tool: String(ev.tool || ''), args: String(ev.args || ''), result: '', state: 'running', at: ev.at || '' });
      return true;
    }
    if (ev.kind === 'tool_result') {
      let item = null;
      for (let i = s.items.length - 1; i >= 0; i--) if (s.items[i].kind === 'tool' && s.items[i].key === ev.id) { item = s.items[i]; break; }
      // El començament es pot haver perdut (només se'n guarden 800): el resultat sol també és un pas.
      if (!item) { close(s); s.n++; item = { key: ev.id || 'r' + s.n, kind: 'tool', step, tool: String(ev.tool || ''), args: '', at: ev.at || '' }; s.items.push(item); }
      item.result = String(ev.result || ''); item.state = ev.ok === false ? 'failed' : 'ok';
      return true;
    }
    return seqd;
  }

  // En acabar: res no queda «en marxa».
  function finish(s) { for (const x of s?.items || []) if (x.state === 'running') x.state = x.kind === 'tool' ? (x.tool === 'skill' ? 'failed' : 'ok') : 'done'; }
  const running = s => { const x = s?.items[s.items.length - 1]; return x && x.state === 'running' ? x : null; };
  // Un pas és una crida a una eina, com a la feina desada d'una resposta acabada
  // (fromWork): el que pensa entre crida i crida no compta, i els comptes coincideixen.
  const steps = s => (s?.items || []).filter(x => x.kind === 'tool').length;

  const oneLine = (v, max = TARGET_MAX) => { const x = String(v || '').replace(/\s+/g, ' ').trim(); return x.length > max ? x.slice(0, max - 1) + '…' : x; };
  // Sobre què treballa una crida: l'ordre, el fitxer, la cerca, l'adreça… (com encarrecNowTarget al servidor).
  function target(tool, args) {
    let a = null;
    try { a = JSON.parse(args || ''); } catch (_) { return ''; }
    if (!a || typeof a !== 'object') return '';
    if (tool === 'skill') return String(a.action || '').trim().toLowerCase() === 'search' ? '' : oneLine(a.name || a.nom);
    for (const k of ['command', 'cmd', 'path', 'file_path', 'file', 'pattern', 'query', 'q', 'url', 'name', 'action'])
      if (typeof a[k] === 'string' && a[k].trim()) return oneLine(a[k]);
    return '';
  }

  // La família d'una eina (el verb) i el verb en present o en passat.
  function family(tool) {
    const n = String(tool || '').toLowerCase();
    if (/^(bash|bash_background|bash_output|terminal|shell)$/.test(n)) return 'run';
    if (/^(edit|patch|multi_edit|office_edit|pdf_edit)$/.test(n)) return 'edit';
    if (/^(write|write_file|office_create|pdf_create)$/.test(n)) return 'write';
    if (/^(read|read_file|read_image|viewer)$/.test(n)) return 'read';
    if (/^(glob|ls|files)$/.test(n)) return 'list';
    if (/^(grep|search_files|symbols|lsp)$/.test(n)) return 'search';
    if (n === 'web_search' || n === 'web_images') return 'web';
    if (n === 'web_fetch') return 'fetch';
    if (n === 'browser') return 'browse';
    if (n === 'wind' || n === 'delegate') return 'ask';
    return 'tool';
  }
  const VERBS = {
    run: [['Executant', 'Running'], ['Ha executat', 'Ran']],
    edit: [['Editant', 'Editing'], ['Ha editat', 'Edited']],
    write: [['Escrivint', 'Writing'], ['Ha escrit', 'Wrote']],
    read: [['Llegint', 'Reading'], ['Ha llegit', 'Read']],
    list: [['Mirant', 'Looking at'], ['Ha mirat', 'Looked at']],
    search: [['Cercant', 'Searching'], ['Ha cercat', 'Searched']],
    web: [['Cercant al web', 'Searching the web'], ['Ha cercat al web', 'Searched the web']],
    fetch: [['Llegint la web', 'Reading the page'], ['Ha llegit la web', 'Read the page']],
    browse: [['Navegant', 'Browsing'], ['Ha navegat', 'Browsed']],
    ask: [['Consultant un altre vent', 'Asking another wind'], ['Ha consultat un altre vent', 'Asked another wind']],
  };
  function verb(lang, tool, now) {
    const v = VERBS[family(tool)];
    if (v) { const p = v[now ? 0 : 1]; return tr(lang, p[0], p[1]); }
    return now ? tr(lang, 'Fent servir ', 'Using ') + tool : tr(lang, 'Ha fet servir ', 'Used ') + tool;
  }
  const thinkingText = lang => tr(lang, 'Pensant…', 'Thinking…');
  // «Executant: npm test», «Editant: src/app.js», «Pensant…» sense eina.
  function nowLabel(lang, tool, what) {
    if (!tool) return thinkingText(lang);
    const w = oneLine(what);
    return verb(lang, tool, true) + (w ? ': ' + w : '');
  }
  // Quant fa que hi és: «12s», «3m 05s», «1h 02m».
  function elapsed(ms) {
    const s = Math.max(0, Math.floor((ms || 0) / 1000));
    if (s < 60) return s + 's';
    if (s < 3600) return Math.floor(s / 60) + 'm ' + String(s % 60).padStart(2, '0') + 's';
    return Math.floor(s / 3600) + 'h ' + String(Math.floor(s % 3600 / 60)).padStart(2, '0') + 'm';
  }
  // El que fa ara un encàrrec de /api/winds/encarrecs (now_tool, now, now_at): '' si no treballa.
  function taskNow(item, lang, now) {
    if (!item || (item.state !== 'running' && item.state !== 'live')) return '';
    const at = Date.parse(item.now_at || '');
    return nowLabel(lang, item.now_tool, item.now) + (isNaN(at) ? '' : ' · ' + elapsed(now - at));
  }
  const stepsLabel = (lang, n) => n === 1 ? tr(lang, '1 pas', '1 step') : n + tr(lang, ' passos', ' steps');

  // Els arguments, llegibles: «clau: valor» per línia (l'ordre sencera, no un JSON amb \n).
  function argsText(args) {
    let a;
    try { a = JSON.parse(args || ''); } catch (_) { return String(args || ''); }
    if (!a || typeof a !== 'object' || Array.isArray(a)) return JSON.stringify(a, null, 2);
    return Object.entries(a).map(([k, v]) => k + ': ' + (typeof v === 'string' ? v : JSON.stringify(v))).join('\n');
  }

  // ── El bloc ────────────────────────────────────────────────────────────
  const el = (tag, cls, text) => { const n = doc().createElement(tag); if (cls) n.className = cls; if (text !== undefined) n.textContent = text; return n; };

  // block crea el <details> buit; paint el posa al dia sense refer el que ja hi és
  // (un pas obert es queda obert, i la llista segueix el final si hi era).
  // Tres formes, com Claude o Codex: la d'un encàrrec («Mostra què fa · N passos»),
  // la del torn en directe (opts.live: la línia que diu què fa ara, que brilla, i
  // en clicar-la s'obren els passos) i la d'una resposta acabada (opts.worked:
  // «Ha treballat 12s · 6 passos», plegada).
  function block(opts = {}) {
    const box = el('details', 'vw-trace');
    const sum = el('summary', 'vw-trace-head');
    if (opts.live) { box.className += ' vw-trace-live'; sum.append(el('span', 'vw-trace-now')); }
    else sum.append(el('span', 'vw-trace-label'));
    sum.append(el('span', 'vw-trace-count'));
    if (opts.worked !== undefined) { box.className += ' vw-trace-done'; box._worked = opts.worked; box._total = opts.total; }
    box.append(sum, el('ol', 'vw-trace-list'));
    box._nodes = new Map();
    box.addEventListener?.('toggle', () => paintHead(box));
    return box;
  }
  const workedLabel = (lang, ms) => (ms || 0) < 1000 ? tr(lang, 'Ha treballat', 'Worked') : tr(lang, 'Ha treballat ', 'Worked for ') + elapsed(ms);
  // Failed reads, searches, attached files and saves are not evidence that
  // a procedure was consulted. Work summaries never include its contents.
  function openedSkills(work) {
    const names = new Set();
    for (const step of work?.steps || []) {
      if (step.tool !== 'skill' || step.failed) continue;
      try {
        const a = JSON.parse(step.args), name = a.name || a.nom;
        if (typeof name === 'string' && name.trim() && !a.file && !['search','save'].includes(String(a.action || '').trim().toLowerCase()))
          names.add(oneLine(name, 44));
      } catch { /* Older clients may have truncated the preview. */ }
    }
    return [...names];
  }
  function paintHead(box) {
    const lang = langNow(), sum = box.firstChild, n = box._steps || 0;
    if (sum.firstChild.className === 'vw-trace-label')
      sum.firstChild.textContent = box._worked !== undefined ? (box._procedures || workedLabel(lang, box._worked))
        : box.open ? tr(lang, 'Amaga què fa', 'Hide what it’s doing') : tr(lang, 'Mostra què fa', 'Show what it’s doing');
    // Si n'hi havia més dels que es desen, el compte diu el total.
    sum.lastChild.textContent = stepsLabel(lang, Math.max(n, box._total || 0));
  }
  // La feina desada amb una resposta (llm.MessageWork) com a rastre acabat.
  function fromWork(work) {
    const s = create();
    for (const [i, x] of (work?.steps || []).entries())
      s.items.push({ key: 'w' + i, kind: 'tool', tool: String(x.tool || ''), args: String(x.args || ''), result: String(x.result || ''), state: x.failed ? 'failed' : 'ok' });
    s.n = s.items.length;
    return s;
  }
  // El bloc plegat d'una resposta: els passos es pinten només quan s'obre.
  function workBlock(work) {
    const box = block({ worked: work?.ms || 0, total: work?.total || 0 });
    const names = openedSkills(work);
    if (names.length) {
      box._procedures = tr(langNow(), 'Ha consultat ', 'Read ') + names[0] + (names.length>1 ? ' +'+(names.length-1) : '');
      box.className += ' vw-has-procedure';
    }
    box._steps = (work?.steps || []).length;
    paintHead(box);
    box.addEventListener?.('toggle', () => { if (box.open && !box._painted) { box._painted = true; paint(box, fromWork(work)); } });
    return box;
  }
  function itemNode() {
    const li = el('li', 'vw-trace-item'), d = el('details'), s = el('summary', 'vw-trace-sum');
    s.append(el('span', 'vw-trace-icon'), el('span', 'vw-trace-what'), el('code', 'vw-trace-target'), el('span', 'vw-trace-state'));
    d.append(s, el('div', 'vw-trace-body'));
    li.append(d);
    return li;
  }
  function section(body, title, text) {
    const sec = el('div', 'vw-trace-sec');
    sec.append(el('small', '', title), el('pre', 'vw-trace-pre', text));
    body.append(sec);
  }
  function fillItem(li, x, lang) {
    const sig = x.state + '|' + x.text?.length + '|' + x.result?.length + '|' + lang;
    if (li._sig === sig) return;
    li._sig = sig;
    li.className = 'vw-trace-item is-' + x.kind + ' is-' + x.state;
    const d = li.firstChild, s = d.firstChild, [icon, what, code, st] = s.children, body = d.lastChild;
    icon.textContent = '';
    icon.dataset.family = x.kind === 'thinking' ? 'think' : family(x.tool);
    if (x.kind === 'thinking') {
      what.textContent = x.state === 'running' ? thinkingText(lang) : tr(lang, 'Ha pensat', 'Thought');
      code.textContent = oneLine(x.text, PREVIEW);
      st.textContent = '';
      if (!body.firstChild) body.append(el('div', 'vw-trace-text'));
      body.firstChild.textContent = x.text;
      return;
    }
    what.textContent = verb(lang, x.tool, x.state === 'running');
    code.textContent = target(x.tool, x.args);
    st.textContent = x.state === 'failed' ? tr(lang, 'ha fallat', 'failed') : '';
    body.replaceChildren();
    if (x.tool === 'skill') {
      let fields;
      try { fields = JSON.parse(x.args); } catch { fields = null; }
      const action = String(fields?.action || '').trim().toLowerCase(), running = x.state === 'running';
      const labels = action === 'save' ? ['Desant la skill','Saving skill','Ha desat la skill','Saved skill']
        : action === 'search' ? ['Cercant skills','Searching skills','Ha cercat skills','Searched skills']
        : fields?.file ? ['Llegint un adjunt','Reading an attachment','Ha llegit un adjunt','Read an attachment']
        : ['Consultant instruccions','Reading instructions','Ha consultat','Read'];
      what.textContent = x.state === 'failed' ? 'Skill'
        : running ? tr(lang, labels[0], labels[1]) : tr(lang, labels[2], labels[3]);
      // Older servers could include the whole body in arguments or results.
      body.append(el('small', '', tr(lang, 'El contingut de la skill és privat.', 'Skill contents are private.')));
      return;
    }
    if (x.args) section(body, tr(lang, 'Arguments', 'Arguments'), argsText(x.args));
    if (x.state !== 'running') section(body, tr(lang, 'Resultat', 'Result'), x.result || tr(lang, 'Sense sortida', 'No output'));
    else body.append(el('small', 'vw-trace-wait', tr(lang, 'En marxa…', 'Running…')));
  }
  function paint(box, s) {
    if (!box || !s) return;
    const lang = langNow(), list = box.lastChild, nodes = box._nodes || (box._nodes = new Map());
    const follow = !list.scrollHeight || list.scrollHeight - list.clientHeight - list.scrollTop < 24;
    const keys = new Set(s.items.map(x => x.key));
    for (const [k, n] of nodes) if (!keys.has(k)) { n.remove?.(); nodes.delete(k); }
    let prev = null;
    for (const x of s.items) {
      let li = nodes.get(x.key);
      if (!li) { li = itemNode(); nodes.set(x.key, li); if (prev && prev.nextSibling) list.insertBefore(li, prev.nextSibling); else list.append(li); }
      fillItem(li, x, lang);
      prev = li;
    }
    box._steps = steps(s);
    paintHead(box);
    if (follow && list.scrollHeight) list.scrollTop = list.scrollHeight;
  }

  root.gregalWindTrace = { create, reset, apply, finish, running, steps, target, family, verb, nowLabel, elapsed, taskNow, stepsLabel, argsText, block, paint, fromWork, workBlock, workedLabel, openedSkills };
})(typeof window !== 'undefined' ? window : globalThis);
