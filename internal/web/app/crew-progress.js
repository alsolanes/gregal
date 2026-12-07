// Progrés d'una colla que treballa: les línies de resum («Volta 2 de 6 · 5 min»,
// els últims fitxers) i el text secundari de cada membre. Pur: el navegador la té a
// window.gregalCrewProgress i els tests de Node la carreguen amb require().
(function (root, factory) {
  const api = factory();
  if (typeof module === 'object' && module.exports) module.exports = api;
  else root.gregalCrewProgress = api;
})(typeof self !== 'undefined' ? self : this, function () {
  'use strict';
  const IDLE_S = 120;
  const num = v => (typeof v === 'number' && isFinite(v) ? v : 0);

  function minutes(s) {
    if (s < 60) return '<1 min';
    return Math.floor(s / 60) + ' min';
  }

  // caption: 0–2 línies; res del que no es coneix.
  function caption(status, lang) {
    const ca = lang === 'ca', st = status || {}, out = [];
    const parts = [];
    const round = num(st.round), max = num(st.max_rounds), elapsed = st.elapsed_s;
    if (round > 0) parts.push(ca ? 'Volta ' + round + (max > 0 ? ' de ' + max : '') : 'Round ' + round + (max > 0 ? ' of ' + max : ''));
    if (typeof elapsed === 'number' && isFinite(elapsed) && elapsed >= 0) parts.push(minutes(elapsed));
    const idle = num(st.idle_s);
    if (idle >= IDLE_S) parts.push(ca ? 'sense senyal fa ' + Math.floor(idle / 60) + ' min' : 'no signal for ' + Math.floor(idle / 60) + ' min');
    if (parts.length) out.push(parts.join(' · '));
    const files = (Array.isArray(st.files) ? st.files : []).map(f => String(f || '').split(/[\\/]/).pop()).filter(Boolean);
    if (files.length) out.push(files.length + (ca ? (files.length === 1 ? ' fitxer: ' : ' fitxers: ') : (files.length === 1 ? ' file: ' : ' files: ')) + files.slice(-3).join(', '));
    return out;
  }

  // agentLine: el text secundari d'un membre (què fa ara, o la seva descripció) i els passos.
  function agentLine(agent, lang) {
    const ca = lang === 'ca', a = agent || {};
    const pick = (c, e) => String((ca ? c : e) || c || e || '').trim();
    let text = '';
    if (a.state === 'working') text = pick(a.now_ca, a.now_en);
    if (!text) text = pick(a.desc_ca, a.desc_en);
    const steps = num(a.steps);
    if (steps > 0) text = (text ? text + ' · ' : '') + steps + (ca ? ' passos' : ' steps');
    return text;
  }

  return { caption, agentLine };
});
