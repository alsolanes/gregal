// La portada de Gregal Docs a pantalla completa (el mode «studio» de
// docs-panel.js): crear amb IA, en blanc o des d'una plantilla, i els
// documents recents. Script clàssic (UMD): window.gregalDocStudio al
// navegador, require() als tests de Node.
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.gregalDocStudio = api;
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';

  const esc = s => String(s ?? '').replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' })[c]);
  const withScope = (url, scope) => (scope ? url + (url.includes('?') ? '&' : '?') + 'scope=' + scope : url);

  // Una pista mentre s'escriu. El selector manual sempre té prioritat.
  function suggestedKind(text) {
    const hint = text.normalize('NFD').replace(/[\u0300-\u036f]/g, '').toLowerCase()
      .match(/\b(presentacio(?:n|ns)?|presentations?|diapositiv[ae]s?|slides?|powerpoint|pptx?|excel|xlsx?|fulls? de calcul|hoja de calcul|spreadsheets?|word|documents?|docx|informes?|reports?)\b/);
    if (!hint) return 'doc';
    if (/^(present|diapo|slide|power|ppt)/.test(hint[0])) return 'deck';
    return /^(excel|xls|full|hoja|spread)/.test(hint[0]) ? 'sheet' : 'doc';
  }

  // titleFrom fa un títol curt a partir del que la persona demana a la IA:
  // la primera frase, sense «fes-me un…», fins a 60 caràcters.
  function titleFrom(prompt, fallback) {
    let t = String(prompt || '').trim().split(/[\n.!?]/)[0].trim();
    t = t.replace(/^(fes(-me)?|crea(-me)?|escriu(-me)?|prepara(-me)?|redacta(-me)?|make( me)?|create|write|draft|prepare)\s+(?:(?:una|unes|uns|un|el|la|an|a|the|me)\s+)?/i, '');
    if (t.length > 60) t = t.slice(0, 60).replace(/\s+\S*$/, '') + '…';
    return t ? t.charAt(0).toUpperCase() + t.slice(1) : fallback;
  }

  // ---------- Plantilles ----------
  const today = lang => new Date().toLocaleDateString(lang === 'en' ? 'en-GB' : 'ca-ES', { day: 'numeric', month: 'long', year: 'numeric' });

  const TEMPLATES = [
    { key: 'report', kind: 'doc', ca: ['Informe', 'Resum executiu, resultats i recomanacions'], en: ['Report', 'Executive summary, results and recommendations'],
      md: lang => lang === 'en'
        ? '# Report\n\n*' + today(lang) + '*\n\n## Executive summary\n\nThe main conclusion in three sentences, and what you need from the reader.\n\n## Context\n\nWhy this report exists and what question it answers.\n\n## Results\n\n| Indicator | Value | Trend |\n|---|---|---|\n| Revenue | 120 k€ | ↑ 12 % |\n| Customers | 340 | ↑ 8 % |\n| Churn | 3,1 % | ↓ 0,4 pt |\n\n## Recommendations\n\n1. The most important action first.\n2. A second, smaller one.\n\n## Next steps\n\n- Owner, task and date.'
        : '# Informe\n\n*' + today(lang) + '*\n\n## Resum executiu\n\nLa conclusió principal en tres frases, i què necessites del lector.\n\n## Context\n\nPer què existeix aquest informe i a quina pregunta respon.\n\n## Resultats\n\n| Indicador | Valor | Tendència |\n|---|---|---|\n| Ingressos | 120 k€ | ↑ 12 % |\n| Clients | 340 | ↑ 8 % |\n| Baixes | 3,1 % | ↓ 0,4 pt |\n\n## Recomanacions\n\n1. L\'acció més important, primer.\n2. Una segona, més petita.\n\n## Propers passos\n\n- Responsable, tasca i data.' },
    { key: 'proposal', kind: 'doc', ca: ['Proposta', 'Problema, solució, calendari i pressupost'], en: ['Proposal', 'Problem, solution, timeline and budget'],
      md: lang => lang === 'en'
        ? '# Proposal\n\n*Prepared on ' + today(lang) + '*\n\n## The problem\n\nWhat hurts today, in the client\'s words.\n\n## Our solution\n\nWhat we will do and why it works.\n\n## Timeline\n\n| Phase | What | When |\n|---|---|---|\n| 1 | Discovery | Weeks 1–2 |\n| 2 | Build | Weeks 3–6 |\n| 3 | Launch | Week 7 |\n\n## Budget\n\n**Total: 18.000 €**, in three payments tied to the phases.\n\n> We only succeed if you do.'
        : '# Proposta\n\n*Preparada el ' + today(lang) + '*\n\n## El problema\n\nQuè fa mal avui, amb les paraules del client.\n\n## La nostra solució\n\nQuè farem i per què funciona.\n\n## Calendari\n\n| Fase | Què | Quan |\n|---|---|---|\n| 1 | Descoberta | Setmanes 1–2 |\n| 2 | Construcció | Setmanes 3–6 |\n| 3 | Llançament | Setmana 7 |\n\n## Pressupost\n\n**Total: 18.000 €**, en tres pagaments lligats a les fases.\n\n> Només ens en sortim si tu te\'n surts.' },
    { key: 'minutes', kind: 'doc', ca: ['Acta de reunió', 'Assistents, acords i tasques'], en: ['Meeting notes', 'Attendees, decisions and actions'],
      md: lang => lang === 'en'
        ? '# Meeting notes\n\n**Date:** ' + today(lang) + '  \n**Attendees:** \n\n## Agenda\n\n1. \n\n## Decisions\n\n- \n\n## Actions\n\n| Who | What | By |\n|---|---|---|\n|  |  |  |'
        : '# Acta de reunió\n\n**Data:** ' + today(lang) + '  \n**Assistents:** \n\n## Ordre del dia\n\n1. \n\n## Acords\n\n- \n\n## Tasques\n\n| Qui | Què | Quan |\n|---|---|---|\n|  |  |  |' },
    { key: 'pitch', kind: 'deck', ca: ['Presentació de projecte', 'Problema, oportunitat, pla i tancament'], en: ['Project pitch', 'Problem, opportunity, plan and close'],
      slides: lang => lang === 'en' ? [
        { layout: 'title', title: 'Project name', subtitle: 'One line that makes people lean in' },
        { layout: 'content', title: 'The problem', bullets: ['Who suffers it', 'How often', 'What it costs them'] },
        { layout: 'big_number', title: 'The opportunity', number: '3×', caption: 'faster than the way it is done today' },
        { layout: 'two_columns', title: 'Before and after', left_title: 'Today', left: 'Manual, slow, error-prone', right_title: 'With us', right: 'Automatic, instant, reliable' },
        { layout: 'content', title: 'The plan', bullets: ['Q1 · Pilot with 3 clients', 'Q2 · Launch', 'Q3 · Scale'] },
        { layout: 'closing', title: 'Thank you', subtitle: 'Questions?' },
      ] : [
        { layout: 'title', title: 'Nom del projecte', subtitle: 'Una línia que faci que la gent s\'hi apropi' },
        { layout: 'content', title: 'El problema', bullets: ['Qui el pateix', 'Cada quan', 'Què li costa'] },
        { layout: 'big_number', title: 'L\'oportunitat', number: '3×', caption: 'més ràpid que com es fa avui' },
        { layout: 'two_columns', title: 'Abans i després', left_title: 'Avui', left: 'Manual, lent, amb errors', right_title: 'Amb nosaltres', right: 'Automàtic, a l\'instant, fiable' },
        { layout: 'content', title: 'El pla', bullets: ['T1 · Pilot amb 3 clients', 'T2 · Llançament', 'T3 · Créixer'] },
        { layout: 'closing', title: 'Gràcies', subtitle: 'Preguntes?' },
      ] },
    { key: 'review', kind: 'deck', ca: ['Revisió trimestral', 'Xifres, fites i prioritats'], en: ['Quarterly review', 'Numbers, milestones and priorities'],
      slides: lang => lang === 'en' ? [
        { layout: 'title', title: 'Quarterly review', subtitle: today(lang) },
        { layout: 'big_number', title: 'Revenue', number: '+18 %', caption: 'quarter on quarter' },
        { layout: 'comparison', title: 'What went well, what did not', left_title: 'Well', left: 'Launch on time\nTwo new clients', right_title: 'To improve', right: 'Support response time' },
        { layout: 'content', title: 'Priorities for next quarter', bullets: ['One', 'Two', 'Three'] },
        { layout: 'closing', title: 'Thank you' },
      ] : [
        { layout: 'title', title: 'Revisió trimestral', subtitle: today(lang) },
        { layout: 'big_number', title: 'Ingressos', number: '+18 %', caption: 'respecte al trimestre anterior' },
        { layout: 'comparison', title: 'Què ha anat bé i què no', left_title: 'Bé', left: 'Llançament a temps\nDos clients nous', right_title: 'A millorar', right: 'Temps de resposta del suport' },
        { layout: 'content', title: 'Prioritats del proper trimestre', bullets: ['U', 'Dos', 'Tres'] },
        { layout: 'closing', title: 'Gràcies' },
      ] },
    { key: 'budget', kind: 'sheet', ca: ['Pressupost', 'Previst, real i diferència amb totals'], en: ['Budget', 'Planned, actual and difference with totals'],
      cells: lang => {
        const en = lang === 'en';
        const rows = en ? ['Staff', 'Software', 'Marketing', 'Travel', 'Other'] : ['Personal', 'Programari', 'Màrqueting', 'Viatges', 'Altres'];
        const plan = [24000, 3600, 6000, 2400, 1200], real = [23500, 4100, 5200, 2650, 900];
        const c = { A1: en ? 'Item' : 'Concepte', B1: en ? 'Planned' : 'Previst', C1: en ? 'Actual' : 'Real', D1: en ? 'Difference' : 'Diferència', E1: '%' };
        rows.forEach((r, i) => {
          const n = i + 2;
          Object.assign(c, { ['A' + n]: r, ['B' + n]: String(plan[i]), ['C' + n]: String(real[i]), ['D' + n]: '=C' + n + '-B' + n, ['E' + n]: '=ROUND(D' + n + '/B' + n + '*100,1)' });
        });
        Object.assign(c, { A8: 'Total', B8: '=SUM(B2:B6)', C8: '=SUM(C2:C6)', D8: '=C8-B8', E8: '=ROUND(D8/B8*100,1)' });
        return c;
      } },
  ];

  // create fa el document (a «Els meus documents») i hi posa el contingut de
  // la plantilla. Torna l'id; el que no es pugui escriure es diu amb error().
  async function create(api, { kind, title, template, lang }) {
    const r = await api(withScope('/api/docs', 'mine'), { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ title, kind }) });
    const d = await r.json().catch(() => ({}));
    if (!r.ok) throw new Error(d.error || r.statusText);
    const tpl = TEMPLATES.find(t => t.key === template);
    const send = (path, method, body) => api(withScope('/api/docs/' + encodeURIComponent(d.id) + '/blocks' + path, 'mine'),
      { method, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) }).then(async x => {
      const j = await x.json().catch(() => ({}));
      if (!x.ok) throw new Error(j.error || x.statusText);
      return j;
    });
    if (tpl?.md) await send('', 'POST', { after: '', md: tpl.md(lang) });
    if (tpl?.slides) {
      let after = '';
      for (const original of tpl.slides(lang)) {
        const slide = globalThis.gregalDeckView?.designSlide?.(original, template==='review' ? 'press' : 'orbit') || original;
        const j = await send('', 'POST', { after, slide });
        after = j.blocks?.at(-1)?.id || after;
      }
    }
    if (tpl?.cells && d.blocks?.[0]) await send('/' + encodeURIComponent(d.blocks[0].id), 'PUT', { cells: tpl.cells(lang), base_version: d.blocks[0].version || 1 });
    return d.id;
  }

  // ---------- Portada ----------
  // Les miniatures es dibuixen amb CSS (docs-studio.css): una pàgina, una
  // diapositiva o una graella, amb el títol de veritat a dins.
  const art = (kind, title) => kind === 'deck'
    ? '<span class="ds-art ds-art-deck" aria-hidden="true"><b>' + esc(title) + '</b><i></i></span>'
    : kind === 'sheet'
      ? '<span class="ds-art ds-art-sheet" aria-hidden="true"><b>' + esc(title) + '</b><i></i></span>'
      : '<span class="ds-art ds-art-doc" aria-hidden="true"><b>' + esc(title) + '</b><i></i></span>';

  const KIND = {
    doc: ['Document', 'Document'], deck: ['Presentació', 'Presentation'], sheet: ['Full de càlcul', 'Spreadsheet'],
  };

  function when(at, lang) {
    const t = Date.parse(at || '');
    if (!t) return '';
    const days = Math.floor((Date.now() - t) / 864e5);
    if (days < 1) return new Date(t).toLocaleTimeString(lang === 'en' ? 'en-GB' : 'ca-ES', { hour: '2-digit', minute: '2-digit' });
    if (days < 7) return new Date(t).toLocaleDateString(lang === 'en' ? 'en-GB' : 'ca-ES', { weekday: 'long' });
    return new Date(t).toLocaleDateString(lang === 'en' ? 'en-GB' : 'ca-ES', { day: 'numeric', month: 'short' });
  }

  // home pinta la portada a box. lists: {mine, project:{name, items}|null};
  // act: {tx, lang, api, open(id, scope, write, opts), error}.
  function home(box, lists, act) {
    const { tx, lang } = act;
    const en = lang === 'en';
    const all = [...(lists.mine || []).map(d => ({ ...d, scope: 'mine' })), ...((lists.project && lists.project.items) || []).map(d => ({ ...d, scope: '' }))]
      .sort((a, b) => String(b.updated_at || b.updated || '').localeCompare(String(a.updated_at || a.updated || '')));
    box.classList.toggle('doc-paper', false);
    box.innerHTML = '<div class="ds-home">' +
      '<section class="ds-hero">' +
        '<div class="ds-hero-copy">' +
          '<p class="ds-eyebrow">Gregal Docs</p>' +
          '<h1>' + (en ? 'What shall we <em>create?</em>' : 'Què vols <em>crear?</em>') + '</h1>' +
          '<p class="ds-lede">' + esc(tx('Descriu el resultat o transforma un fitxer de Gregal Docs. Podràs editar-lo al xat i exportar-lo a Office.', 'Describe the result or build on a Gregal Docs file. Edit it in chat and export to Office.')) + '</p>' +
          '<form class="ds-ask">' +
            '<label class="ds-ask-label" for="dsPrompt">' + esc(tx('Escriu a Gregal', 'Ask Gregal')) + '</label>' +
            '<textarea id="dsPrompt" maxlength="8000" rows="2" placeholder="' + esc(tx('Una proposta per renovar la web d\'una botiga de bicicletes, amb calendari i pressupost…', 'A proposal to redesign a bike shop\'s website, with timeline and budget…')) + '"></textarea>' +
            (all.length ? '<select class="ds-source" aria-label="' + esc(tx('Document de referència','Reference file')) + '"><option value="">' + esc(tx('＋ Afegeix un fitxer de referència','＋ Add a reference file')) + '</option>' +
              all.map((d,i)=>'<option value="' + i + '">' + esc((d.scope ? tx('Personal','Personal') : tx('Projecte','Project')) + ' · ' + d.title) + '</option>').join('') + '</select>' : '') +
            '<div class="ds-ask-row">' +
              '<div class="ds-seg" role="radiogroup" aria-label="' + esc(tx('Tipus', 'Kind')) + '">' +
                ['doc', 'deck', 'sheet'].map((k, i) => '<button type="button" role="radio" class="ds-seg-' + k + '" data-kind="' + k + '" aria-checked="' + (i === 0) + '">' + esc(KIND[k][en ? 1 : 0]) + '</button>').join('') +
              '</div>' +
              '<button type="submit" class="ds-ask-go">' + esc(tx('Crea', 'Create')) + '</button>' +
            '</div>' +
          '</form>' +
        '</div>' +
        '<div class="ds-hero-art" aria-hidden="true">' + art('sheet', tx('Pressupost', 'Budget')) + art('deck', tx('Revisió trimestral', 'Quarterly review')) + art('doc', tx('Proposta', 'Proposal')) + '</div>' +
      '</section>' +
      '<section class="ds-section"><h2>' + esc(tx('Comença en blanc', 'Start blank')) + '</h2><div class="ds-new">' +
        ['doc', 'deck', 'sheet'].map(k => '<button type="button" class="ds-card ds-card-' + k + '" data-new="' + k + '"><span class="ds-thumb">' + art(k, '') + '</span>' +
          '<span class="ds-card-title">' + esc({ doc: tx('Document en blanc', 'Blank document'), deck: tx('Presentació en blanc', 'Blank presentation'), sheet: tx('Full en blanc', 'Blank spreadsheet') }[k]) + '</span>' +
          '<span class="ds-card-meta">' + esc({ doc: 'Word · .docx', deck: 'PowerPoint · .pptx', sheet: 'Excel · .xlsx' }[k]) + '</span></button>').join('') +
      '</div></section>' +
      '<section class="ds-section"><h2>' + esc(tx('Plantilles', 'Templates')) + '</h2><div class="ds-templates">' +
        TEMPLATES.map(t => '<button type="button" class="ds-card ds-card-' + t.kind + '" data-template="' + t.key + '"><span class="ds-thumb">' + art(t.kind, t[en ? 'en' : 'ca'][0]) + '</span>' +
          '<span class="ds-card-title">' + esc(t[en ? 'en' : 'ca'][0]) + '</span><span class="ds-card-meta">' + esc(t[en ? 'en' : 'ca'][1]) + '</span></button>').join('') +
      '</div></section>' +
      '<section class="ds-section"><div class="ds-recent-head"><h2>' + esc(tx('Recents', 'Recent')) + '</h2>' +
        '<div class="ds-filter" role="tablist">' + [['all', tx('Tots', 'All')], ['doc', tx('Documents', 'Documents')], ['deck', tx('Presentacions', 'Presentations')], ['sheet', tx('Fulls', 'Sheets')]]
          .map(([k, l], i) => '<button type="button" role="tab" data-filter="' + k + '" aria-selected="' + (i === 0) + '">' + esc(l) + '</button>').join('') + '</div>' +
        '<input class="ds-search" type="search" placeholder="' + esc(tx('Cerca…', 'Search…')) + '" aria-label="' + esc(tx('Cerca documents', 'Search documents')) + '"></div>' +
      '<div class="ds-recent"></div></section>' +
    '</div>';

    const q = s => box.querySelector(s);
    const busy = on => box.querySelector('.ds-home').classList.toggle('ds-busy', on);
    const run = async (fn) => {
      busy(true);
      try { await fn(); } catch (e) { act.error(String(e.message || e)); } finally { busy(false); }
    };

    // Llista de recents, amb filtre i cerca.
    let filter = 'all';
    const paintRecent = () => {
      const term = q('.ds-search').value.trim().toLowerCase();
      const items = all.filter(d => (filter === 'all' || (d.kind || 'doc') === filter) && (!term || String(d.title).toLowerCase().includes(term)));
      const grid = q('.ds-recent');
      if (lists.mine === null) act.error(tx('No s\'han pogut llegir els teus documents.', 'Your documents could not be read.'));
      grid.innerHTML = items.length ? items.map(d => '<button type="button" class="ds-card ds-doc ds-card-' + esc(d.kind || 'doc') + '" data-open="' + esc(d.id) + '" data-scope="' + esc(d.scope) + '">' +
        '<span class="ds-thumb">' + art(d.kind || 'doc', d.title) + '</span><span class="ds-card-title">' + esc(d.title) + '</span>' +
        '<span class="ds-card-meta">' + esc([KIND[d.kind || 'doc'][en ? 1 : 0], d.scope ? '' : (lists.project && lists.project.name), when(d.updated_at || d.updated, lang)].filter(Boolean).join(' · ')) + '</span></button>').join('')
        : '<p class="ds-empty">' + esc(term ? tx('Cap document amb aquest nom.', 'No document with that name.') : tx('Encara no hi ha cap document. Crea\'n un a dalt, o demana-ho a Gregal.', 'No documents yet. Make one above, or ask Gregal.')) + '</p>';
    };
    paintRecent();
    q('.ds-search').addEventListener('input', paintRecent);
    box.querySelectorAll('[data-filter]').forEach(b => b.addEventListener('click', () => {
      filter = b.dataset.filter;
      box.querySelectorAll('[data-filter]').forEach(x => x.setAttribute('aria-selected', String(x === b)));
      paintRecent();
    }));

    const prompt = q('#dsPrompt');
    let kind = 'doc', manual = false;
    function selectKind(next) {
      kind = next;
      q('.ds-hero').dataset.kind = kind;
      box.querySelectorAll('.ds-seg button').forEach(x => x.setAttribute('aria-checked', String(x.dataset.kind === kind)));
      const title = titleFrom(prompt.value, KIND[kind][en ? 1 : 0]);
      q('.ds-hero-art .ds-art-' + kind + ' b').textContent = title;
    }
    box.querySelectorAll('.ds-seg button').forEach(b => b.addEventListener('click', () => {
      manual = true;
      selectKind(b.dataset.kind);
      prompt.focus();
    }));
    prompt.addEventListener('input', () => {
      if (!prompt.value.trim()) manual = false;
      selectKind(manual ? kind : suggestedKind(prompt.value));
    });
    selectKind(kind);
    prompt.addEventListener('keydown', e => { if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) { e.preventDefault(); q('.ds-ask').requestSubmit(); } });
    q('.ds-ask').addEventListener('submit', e => {
      e.preventDefault();
      const text = prompt.value.trim();
      if (!text) { prompt.focus(); return; }
      const source = all[q('.ds-source')?.value];
      run(async () => {
        const id = await create(act.api, { kind, title: titleFrom(text, tx('Sense títol', 'Untitled')), lang });
        act.open(id, 'mine', false, { ask: { text, source: source && { id: source.id, scope: source.scope, title: source.title } } });
      });
    });
    box.querySelectorAll('[data-new]').forEach(b => b.addEventListener('click', () => run(async () => {
      const k = b.dataset.new;
      const id = await create(act.api, { kind: k, title: { doc: tx('Document sense títol', 'Untitled document'), deck: tx('Presentació sense títol', 'Untitled presentation'), sheet: tx('Full sense títol', 'Untitled spreadsheet') }[k], lang });
      act.open(id, 'mine', true);
    })));
    box.querySelectorAll('[data-template]').forEach(b => b.addEventListener('click', () => run(async () => {
      const t = TEMPLATES.find(x => x.key === b.dataset.template);
      const id = await create(act.api, { kind: t.kind, title: t[en ? 'en' : 'ca'][0], template: t.key, lang });
      act.open(id, 'mine', false);
    })));
    q('.ds-recent').addEventListener('click', e => {
      const b = e.target.closest('[data-open]');
      if (b) act.open(b.dataset.open, b.dataset.scope, false);
    });
  }

  return { home, create, titleFrom, suggestedKind, TEMPLATES };
});
