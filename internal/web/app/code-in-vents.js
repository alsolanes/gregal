// Programar en una carpeta des dels Vents: es parla amb el vent que hi treballa.
// Les converses de Codi viuen a Codi, ordenades per projecte.
(function (root) {
  'use strict';
  // El vent que programa: Gregal si hi és; si no, el primer.
  const coder = winds => (winds || []).find(w => w.id === 'gregal') || (winds || [])[0] || null;
  root.gregalCodeInVents = { coder };
})(typeof window !== 'undefined' ? window : globalThis);
