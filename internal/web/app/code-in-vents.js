// Codi ja no és un producte a part (com a Android, GregalViewModel.codeInVents):
// programar és parlar amb un vent a la carpeta triada. Aquí hi ha el que és
// pur: quines converses velles de Codi surten a la llista dels Vents i on
// s'obren. winds-workspace.js en pinta les files i el botó.
(function (root) {
  'use strict';
  // Les converses dels vents («Company — Garbí») i les rotllanes ja surten a
  // la llista per elles mateixes; les subsessions van sota la mare i les de
  // carpetes esborrades no es poden reprendre.
  const windTitle = /^(Company|Rotllana)\b/;
  const windName = /^(company|rotllana)-/;
  function codeChats(sessions, max) {
    const rows = (Array.isArray(sessions) ? sessions : []).filter(s => s && s.name && !s.missing && !s.parent
      && (s.msgs || 0) > 0 && !windTitle.test(String(s.title || '').trim()) && !windName.test(s.name));
    return max ? rows.slice(0, max) : rows;
  }
  // L'últim tros de la carpeta del projecte («/home/a/gregal/» → «gregal»).
  function folderName(path) {
    return String(path || '').replace(/[\\/]+$/, '').split(/[\\/]/).pop() || '';
  }
  // La conversa s'obre a la pàgina de sempre (convs.js la reprèn amb ?conv=).
  const openURL = name => '/?conv=' + encodeURIComponent(name);
  // El vent que programa: Gregal si hi és; si no, el primer.
  const coder = winds => (winds || []).find(w => w.id === 'gregal') || (winds || [])[0] || null;
  root.gregalCodeInVents = { codeChats, folderName, openURL, coder };
})(typeof window !== 'undefined' ? window : globalThis);
