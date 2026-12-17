// docs/identitat.md és la font de veritat de la paleta i el :root
// d'index.html n'és un derivat. Aquest test és el que impedeix que la web
// torni a anar pel seu compte: fins a la 1.1.1 duia un blau genèric que no
// era de cap lloc, i ningú se n'havia adonat perquè res ho comprovava.
//
// S'executa amb `node --test internal/web/identitat.test.js` (sense npm ni
// dependències) i la CI el crida al costat dels tests de Go.
const test = require("node:test");
const assert = require("node:assert/strict");
const fs = require("node:fs");
const path = require("node:path");

const doc = fs.readFileSync(path.join(__dirname, "..", "..", "docs", "identitat.md"), "utf8");
const html = (fs.readFileSync(path.join(__dirname, "index.html"), "utf8") + '\n' + fs.readFileSync(path.join(__dirname, "app/main.js"), "utf8"));

// paleta: nom → hex, de la taula "## Paleta".
function paleta() {
  const out = {};
  let dins = false;
  for (const l of doc.split("\n")) {
    if (l.startsWith("## ")) { dins = l.startsWith("## Paleta"); continue; }
    if (!dins) continue;
    const m = /^\| `([A-Za-z]+)` \| `(#[0-9A-Fa-f]{6})` \|/.exec(l);
    if (m) out[m[1]] = m[2].toUpperCase();
  }
  assert.ok(Object.keys(out).length >= 10, "la taula de la paleta ha canviat de format");
  return out;
}

// root: token CSS → valor, del bloc :root d'index.html.
function root() {
  const m = /:root\s*\{([^}]*)\}/.exec(html);
  assert.ok(m, "index.html sense :root");
  const out = {};
  for (const [, k, v] of m[1].matchAll(/(--[a-z-]+)\s*:\s*([^;]+);/g)) out[k] = v.trim();
  return out;
}










// Una traducció a mitges no fa cap error: només et surt mitja pantalla en
// l'idioma que no toca. Els dos diccionaris han de tenir les mateixes claus.
test("els diccionaris d'idioma tenen exactament les mateixes claus", async () => {
  const { CLAUS } = await import("./app/i18n.js");
  const ca = Object.keys(CLAUS.ca).sort();
  const en = Object.keys(CLAUS.en).sort();
  assert.deepEqual(en.filter((k) => !CLAUS.ca[k]), [], "claus que només són a l'anglès");
  assert.deepEqual(ca.filter((k) => !CLAUS.en[k]), [], "claus que només són al català");
  // I cap valor buit: una clau amb "" es veu com un forat a la pantalla.
  for (const l of ["ca", "en"]) {
    for (const [k, v] of Object.entries(CLAUS[l])) {
      assert.ok(String(v).trim() !== "", `${l}: ${k} és buida`);
    }
  }
});

// Cada data-i18n de la pàgina ha d'existir al diccionari: si no, a l'hora
// de traduir el text es queda com estava i sembla que funcioni en català.
test("cada data-i18n de la pàgina té traducció", async () => {
  const { CLAUS } = await import("./app/i18n.js");
  const claus = [...html.matchAll(/data-i18n(?:-title|-ph|-aria|-html)?="([^"]+)"/g)]
    .map((m) => m[1])
    // Algunes targetes es munten des de JS i el data-i18n hi surt com a
    // tros de plantilla ("' + s.clau + '.t"). Una clau de debò no porta
    // espais ni cometes: comprovar la plantilla seria comprovar el no-res.
    .filter((k) => /^[a-z0-9.]+$/i.test(k));
  assert.ok(claus.length > 10, `n'hi hauria d'haver unes quantes, n'he trobat ${claus.length}`);
  const orfes = [...new Set(claus)].filter((k) => !(k in CLAUS.ca));
  assert.deepEqual(orfes, [], "claus a l'HTML que no són al diccionari");
});

// Els data-i18n de l'HTML ja es comprovaven, però els missatges que
// l'app diu mentre treballa —la cua, el torn aturat, els passos esgotats—
// es demanen amb gregalT('clau') des del codi, i això no ho mirava ningú.
// Traduir-los va deixar catorze claus escrites a l'HTML i mai desades al
// diccionari: gregalT retornava el nom de la clau i a la pantalla sortia
// "ui.passos". Els dos diccionaris hi eren igual de buits, així que la
// prova de paritat passava tan tranquil·la.
test("cada gregalT('clau') del codi té traducció", async () => {
  const { CLAUS } = await import("./app/i18n.js");
  const claus = [...new Set([...html.matchAll(/gregalT\('([^']+)'\)/g)].map((m) => m[1]))];
  assert.ok(claus.length > 20, `n'hi hauria d'haver moltes, n'he trobat ${claus.length}`);
  const orfes = claus.filter((k) => !(k in CLAUS.ca));
  assert.deepEqual(orfes, [], "claus demanades des del codi que no són al diccionari");
});




