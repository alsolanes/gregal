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
          Object.assign(c, { ['A' + n]: r, ['B' + n]: String(plan[i]), ['C' + n]: String(real[i]), ['D' + n]: '=C' + n + '-B' + n, ['E' + n]: '=ROUND(D' + n + '/B' + n + ',4)' });
        });
        Object.assign(c, { A8: 'Total', B8: '=SUM(B2:B6)', C8: '=SUM(C2:C6)', D8: '=C8-B8', E8: '=ROUND(D8/B8,4)' });
        return c;
      },
      sheet: lang => {
        const en = lang === 'en', formats = {};
        for (const col of 'ABCDE') {
          formats[col + 1] = { bold:true, fill:'#164957', color:'#ffffff', align:col==='A'?'left':'right' };
          for (let r=2;r<=8;r++) {
            if (r===7) continue;
            const fmt = formats[col + r] = {};
            if (r%2===1) fmt.fill='#f0f7f7';
            if (col!=='A') fmt.number=col==='E'?'percent':'currency';
            if (r===8) Object.assign(fmt,{ bold:true, fill:'#d3ede6', color:'#104b42' });
          }
        }
        return { formats, name:en?'Expenses':'Despeses', frozen:true, widths:{ A:150,B:128,C:128,D:128,E:96 },
          charts:[{ title:en?'Spend by category':'Despeses per partida',type:'bar',range:'A1:C6' }] };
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
    if (tpl?.cells && d.blocks?.[0]) await send('/' + encodeURIComponent(d.blocks[0].id), 'PUT', { cells: tpl.cells(lang), ...tpl.sheet?.(lang), base_version: d.blocks[0].version || 1 });
    return d.id;
  }

  // ---------- Portada ----------
  // Les miniatures es dibuixen amb CSS (docs-studio.css): una pàgina, una
  // diapositiva o una graella, amb el títol de veritat a dins.
  // A folded paper bird and the coast. All marks are local vector paths,
  // so the library has an identity even with no network or image model.
  function libraryArt() {
    return `<svg class="gd-paper-art" viewBox="0 0 570 275" preserveAspectRatio="xMaxYMid slice" xmlns="http://www.w3.org/2000/svg" aria-hidden="true">
      <defs>
        <linearGradient id="gd-sky" x2="0.22" y2="1"><stop stop-color="#173a49"/><stop offset="1" stop-color="#218c98"/></linearGradient>
        <linearGradient id="gd-wing" x2="0.15" y2="1"><stop stop-color="#fffff8"/><stop offset="1" stop-color="#c5e1e3"/></linearGradient>
        <linearGradient id="gd-haze"><stop stop-color="#163947"/><stop offset="1" stop-color="#163947" stop-opacity="0"/></linearGradient>
        <pattern id="gd-grain" width="7" height="7" patternUnits="userSpaceOnUse"><path d="M1 1h.65M4 5h.3" stroke="#fff" opacity=".16" stroke-linecap="round"/></pattern>
      </defs>
      <rect width="570" height="275" fill="url(#gd-sky)"/>
      <circle cx="414" cy="127" r="87" fill="#E6F2FF"/>
      <circle cx="414" cy="127" r="104" fill="none" stroke="#7FB2E5" stroke-opacity=".4"/>
      <path d="M294 82h194m-258 7h112m125 23h104M94 111h92M280 40h-94m186 0h-70M478 66h97" stroke="#f4fbf6" stroke-width="1.5" opacity=".53"/>
      <path d="M94 153l93-28 48 10 92-26 46 12 33-8 20 9 54-14 40-28 16-2 37-30v196H94" fill="#549fa1"/>
      <path d="M226 172l129-38 37 15 69-21 25-2 30-22 54-18v123H152" fill="#39838a"/>
      <path d="M0 166H570V275H0" fill="#83c2bd"/>
      <path d="M232 168h227m-161 9h91m11 0h98m-188 8h123m-84 6h96m-57 7h36m-80 6h47m16 0h32m-54 9h40m-23 8h13" stroke="#f9e89e" stroke-width="2" opacity=".76"/>
      <path d="M0 174h279m-104 15h148m-262 19h202m97 7h-54m-31 16h-97m176 3h83m-29 12h72" stroke="#daf2e5" opacity=".6" stroke-width="1.6"/>
      <path d="M570 93l-44 27-15 4-12 21-45 19-17 13 74-1-18 17-11 20h88" fill="#176475"/>
      <path d="M41 275l104-93 74 1 17 10 30 1 34 31 41 12 27 38" fill="#236976"/>
      <path d="M570 126l-31 25-11 27-41 6-14 14-9 22-42 17-55 38h203" fill="#0f4455"/>
      <path d="M179 275l80-27 79-2 25 8 50 21" fill="#123d49"/>
      <path d="M570 185l-64 17-19 32-48 21-14 20h145" fill="#0d303c"/>
      <path d="M216 138q10-2 16 6 7-11 20-12M481 42l8 3 12-10M95 68l13 3 12-7" fill="none" stroke="#d6f1ef" stroke-width="1.7" stroke-linecap="round"/>
      <rect width="250" height="275" fill="url(#gd-haze)"/>
      <rect width="570" height="275" fill="url(#gd-grain)"/>
      <g fill="none" stroke="#ddeeed" stroke-linecap="round">
        <path opacity=".6" d="M38 115Q170 82 284 92M124 140q81-20 174-26m-198 50q65-7 99-6"/>
        <path opacity=".36" d="M148 154c9-30 27-44 60-47M220 125l-30 8M31 94l84-8"/>
      </g>
      <g class="gd-origami">
        <path d="M169 56l136 44 31 22-58 15z" fill="#8bbecb"/>
        <path d="M176 44l125 33 32 44-50-8z" fill="#cfe6e4"/>
        <path d="M143 118l170-10 42 17-85 10z" fill="#fffaf0"/>
        <path d="M143 118l117 36 95-29-85 10z" fill="#7eb4c3"/>
        <path d="M247 113L201 12l111 56 31 55-68 1z" fill="url(#gd-wing)"/>
        <path d="M201 12l85 83 57 28-68 1z" fill="#d5efea"/>
        <path d="M201 12l98 101-26-10z" fill="#f3fbef"/>
        <path d="M221 126l95-22 39 21-73 26z" fill="#eef7f1"/>
        <path d="M282 151l73-26-30 24-89 16z" fill="#97c2c7"/>
        <path d="M342 119l45-52 10 5-42 53-30 24z" fill="#fffdf5"/>
        <path d="M387 67l20 4 22 17-32-12z" fill="#f3f5e9"/>
        <path d="M397 72l32 16-19-4-16-5z" fill="#8cb7c0"/>
        <path d="M239 124l95-7-68 19-116 64z" fill="url(#gd-wing)"/>
        <path d="M334 117l-91 74-93 9 111-51z" fill="#fafcf4"/>
        <path d="M334 117l-73 32-111 51 84-59z" fill="#add7dc"/>
        <path d="M150 200l93-9 48-40-57 33z" fill="#d5ebea"/>
        <path d="M221 211l-39 9m18-56-26 3" stroke="#f2fdf6" stroke-width="1.1"/>
      </g>
    </svg>`;
  }

  const symbols={
    doc:'M5 3h10l4 4v14H5zM14 3v5h5M9 12h6M9 16h5',
    deck:'M2 4h20M4 4v12h16V4M8 21l4-5 4 5M8 11l3-3 3 3 2-1',
    sheet:'M3 4h18v16H3zM3 9h18M3 14h18M9 9v11M15 9v11',
    open:'M3 7V5h6l2 2h10v4M2 10h20l-3 10H5z',
  };
  function tileSymbol(kind) {
    return `<span class="gd-doc-symbol gd-${kind}"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${symbols[kind]}"/></svg></span>`;
  }
  function thumbnail(key) {
    const lines=(top,n,width=92,height=9,x=25)=>Array.from({length:n},(_,i)=>`<rect x="${x}" y="${top+i*height}" width="${i===n-1?width*.77:width}" height="3" rx="1.5" fill="currentColor" opacity=".4"/>`).join('');
    const shapes={
      report:`<rect width="172" height="110" fill="#dce8f1"/><path d="M40 11h92v112H40z" fill="#fff"/><path d="M40 11h92v7H40z" fill="#31567a"/><path d="M52 32h53M52 39h30" fill="none" stroke="#254561" stroke-width="4"/>${lines(50,5,64,7,52)}<path d="M52 110V90h17v20m5 0V97h17v13m5 0V84h17v26" fill="#69b7c5"/>`,
      proposal:`<path fill="#f2dfc5" d="M0 0h172v110H0z"/><path d="M39 10h94v100H39z" fill="#fffdf7"/><path d="M39 10h94v42H39z" fill="#c27038"/><circle cx="108" cy="28" r="12" fill="#fbe4b7"/><path d="M39 48l19-24 34 18 18-7 23 11v9H39" fill="#85442a"/><path d="M50 68h56" stroke="#53372c" stroke-width="5"/>${lines(79,5,70,7,50)}`,
      minutes:`<path fill="#d4e5e2" d="M0 0h172v110H0z"/><path fill="#fff" d="M40 10h92v104H40z"/><path d="M52 27h49m-49 8h31" stroke="#156660" stroke-width="4"/><path d="M53 48h62" stroke="#74b3a5" stroke-width="2"/>${[0,1,2].map(n=>`<circle cx="56" cy="${59+n*16}" r="4" fill="#78beb2"/>${lines(56+n*16,2,47,5,65)}`).join('')}`,
      pitch:`<path fill="#183743" d="M0 0h172v110H0z"/><circle cx="146" cy="35" r="38" fill="#e19650"/><path d="M73 109L152 0h20v110" fill="#2b787c"/><path d="M16 48h63m-63 10h39" stroke="#fff" stroke-width="5"/><path d="M16 28h17" stroke="#eca267" stroke-width="3"/><g color="#fff">${lines(72,2,46,6,16)}</g>`,
      review:`<path fill="#322841" d="M0 0h172v110H0z"/><path fill="#fc745c" d="M110 0h62v55h-62z"/><path d="M110 55a55 55 0 0 0 55 55V55" fill="#f8a669"/><path d="M110 55a55 55 0 0 1 55-55v55" fill="#e64638"/><path d="M14 43h70M14 54h48" stroke="#fbe7d1" stroke-width="6"/><path d="M14 74h18" stroke="#ff8557" stroke-width="3"/>`,
      budget:`<path fill="#cbebd8" d="M0 0h172v110H0z"/><rect x="17" y="12" width="138" height="92" fill="#fff"/><path d="M17 12h138v16H17" fill="#288060"/><path fill="none" stroke="#d7e8df" d="M17 45h138M17 63h138M17 81h138M52 28v76M86 28v76M120 28v76"/><path fill="#3ba87d" d="M33 95V68h16v27m10 0V50h16v45m10 0V59h16v36m10 0V37h16v58"/><path d="M25 20h39" stroke="#fff" stroke-width="3"/>`
    };
    return `<svg class="gd-template-art" viewBox="0 0 172 110" preserveAspectRatio="xMidYMid slice" color="#315264" aria-hidden="true">${shapes[key]||''}</svg>`;
  }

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
    box.innerHTML = '<div class="ds-home gd-library">' +
      '<section class="ds-hero">' +
        '<div class="ds-hero-copy">' +
          '<h1>Gregal <em>Docs</em></h1>' +
          '<form class="ds-ask">' +
            '<label class="ds-ask-label" for="dsPrompt">' + esc(tx('Crea amb Gregal', 'Create with Gregal')) + '</label>' +
            '<textarea id="dsPrompt" maxlength="8000" rows="2" placeholder="' + esc(tx('Descriu el document, la presentació o el full que necessites…', 'Describe the document, slides or spreadsheet you need…')) + '"></textarea>' +
            (all.length ? '<select class="ds-source" aria-label="' + esc(tx('Document de referència','Reference file')) + '"><option value="">' + esc(tx('＋ Referència','＋ Reference')) + '</option>' +
              all.map((d,i)=>'<option value="' + i + '">' + esc((d.scope ? tx('Personal','Personal') : tx('Projecte','Project')) + ' · ' + d.title) + '</option>').join('') + '</select>' : '') +
            '<div class="ds-ask-row">' +
              '<div class="ds-seg" role="radiogroup" aria-label="' + esc(tx('Tipus', 'Kind')) + '">' +
                ['doc', 'deck', 'sheet'].map((k, i) => '<button type="button" role="radio" class="ds-seg-' + k + '" data-kind="' + k + '" aria-checked="' + (i === 0) + '">' + esc(KIND[k][en ? 1 : 0]) + '</button>').join('') +
              '</div>' +
              '<button type="submit" class="ds-ask-go">' + esc(tx('Crea', 'Create')) + '</button>' +
            '</div>' +
          '</form>' +
        '</div>' +
        '<div class="gd-coast" aria-hidden="true">' + libraryArt() + '</div>' +
      '</section>' +
      '<section class="ds-section gd-starters"><div class="ds-new">' +
        ['doc', 'deck', 'sheet','open'].map(k => '<button type="button" class="ds-card ds-card-' + k + '" ' + (k === 'open' ? 'data-import' : 'data-new="' + k + '"') + '>' + tileSymbol(k) +
          '<span class="ds-card-title">' + esc({ doc: tx('Document en blanc', 'Blank document'), deck: tx('Presentació en blanc', 'Blank presentation'), sheet: tx('Full en blanc', 'Blank spreadsheet'),open:tx('Obre un fitxer','Open a file') }[k]) + '</span>' +
          '<span class="ds-card-meta">' + esc({ doc: 'DOCX · ODT · MD', deck: 'PPTX · ODP', sheet: 'XLSX · ODS · CSV',open:tx('Tria o arrossega fitxers','Choose or drop files') }[k]) + '</span></button>').join('') +
      '</div></section>' +
      '<div class="gd-split"><section class="ds-section gd-samples"><h2>' + esc(tx('Plantilles', 'Templates')) + '</h2><div class="ds-templates">' +
        TEMPLATES.map(t => '<button type="button" class="ds-card ds-card-' + t.kind + '" title="' + esc(t[en ? 'en' : 'ca'][1]) + '" data-template="' + t.key + '"><span class="ds-thumb">' + thumbnail(t.key) + '</span>' +
          '<span class="ds-card-title">' + esc(t[en ? 'en' : 'ca'][0]) + '</span></button>').join('') +
      '</div></section>' +
      '<section class="ds-section gd-previous"><div class="ds-recent-head"><h2>' + esc(tx('Recents', 'Recent')) + '</h2>' +
        '<div class="ds-filter" role="tablist">' + [['all', tx('Tots', 'All')], ['doc', tx('Documents', 'Documents')], ['deck', tx('Presentacions', 'Presentations')], ['sheet', tx('Fulls', 'Sheets')]]
          .map(([k, l], i) => '<button type="button" role="tab" data-filter="' + k + '" aria-selected="' + (i === 0) + '">' + esc(l) + '</button>').join('') + '</div>' +
        '<input class="ds-search" type="search" placeholder="' + esc(tx('Cerca…', 'Search…')) + '" aria-label="' + esc(tx('Cerca documents', 'Search documents')) + '"></div>' +
      '<div class="ds-recent"></div>' +
      (act.library ? '<button type="button" class="gl-entry">' + esc(tx('Carpetes, preferits i paperera','Folders, favorites and trash')) + ' <span aria-hidden="true">→</span></button>' : '') + '</section></div>' +
    '</div>';

    const q = s => box.querySelector(s);
    q('[data-import]').onclick = () => act.importFile?.();
    if(act.library)q('.gl-entry').onclick=()=>act.library();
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
      const unread = lists.mine === null || lists.project?.items === null ? tx('No s\'han pogut llegir els documents.', 'Your documents could not be read.') : '';
      grid.innerHTML = items.length ? (act.library&&!term?items.slice(0,8):items).map(d => '<button type="button" class="ds-card ds-doc ds-card-' + esc(d.kind || 'doc') + '" data-open="' + esc(d.id) + '" data-scope="' + esc(d.scope) + '">' +
        tileSymbol(d.kind || 'doc') + '<span class="ds-card-title">' + esc(d.title) + '</span>' +
        '<span class="ds-card-meta">' + esc([KIND[d.kind || 'doc'][en ? 1 : 0], d.scope ? tx('Personal','Personal') : (lists.project && lists.project.name)].filter(Boolean).join(' · ')) + '</span><time>' + esc(when(d.updated_at || d.updated, lang)) + '</time></button>').join('')
        : '<p class="ds-empty">' + esc(unread || (term ? tx('Cap document amb aquest nom.', 'No document with that name.') : tx('Encara no hi ha cap document. Crea\'n un a dalt, o demana-ho a Gregal.', 'No documents yet. Make one above, or ask Gregal.'))) + '</p>';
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
