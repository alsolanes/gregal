// El logo és sempre el Ventet blau de la marca (ventet.svg): el mateix a la web, a
// l'escriptori i a Android. Abans un filtre el girava segons l'accent i el
// tema (rosa amb «mar», blau a l'arrencada, mar a Android).
const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');

const root = path.join(__dirname, '..', '..', '..');
const read = rel => fs.readFileSync(path.join(root, rel), 'utf8');
const BLAU = ['#B8D8F7', '#7FB2E5', '#4A7FC0'];

test('cap regla CSS no acoloreix el logo', () => {
  const dir = path.join(root, 'internal/web/app');
  const css = fs.readdirSync(dir).filter(f => f.endsWith('.css')).map(f => [f, fs.readFileSync(path.join(dir, f), 'utf8')]);
  css.push(['index.html', read('internal/web/index.html')]);
  for (const [name, text] of css) {
    assert.doesNotMatch(text, /--logo-filter/, name);
    for (const m of text.matchAll(/([^{}]*)\{([^{}]*)\}/g)) {
      const [, sel, body] = m;
      if (/rail-brand|brand-mark|#hero h1::before|wg-logo|ex-logo/.test(sel)) assert.doesNotMatch(body, /filter\s*:/, `${name}: ${sel.trim()}`);
    }
  }
});

test("l'arrencada de l'escriptori pinta el Ventet de la marca", () => {
  const html = read('desktop/loading.html');
  for (const c of BLAU) assert.ok(html.includes(c), c);
  assert.match(html, /\.mark \.gust \{ fill:url\(#ventet\)/);
  assert.doesNotMatch(html, /\.mark \.gust \{ fill:var\(--accent\)/);
});

test('Android: la marca i les dues icones fan servir el mateix blau', () => {
  const brand = read('android/app/src/main/java/xyz/solanes/gregal/Brand.kt');
  for (const c of ['0xFFB8D8F7', '0xFF7FB2E5', '0xFF4A7FC0', '0xFF0D1417']) assert.ok(brand.includes(c), c);
  for (const f of ['ic_gregal_foreground.xml', 'ic_gregal_vents_foreground.xml']) {
    const xml = read('android/app/src/main/res/drawable/' + f);
    for (const c of BLAU) assert.ok(xml.includes('#FF' + c.slice(1)), `${f} ${c}`);
  }
});
