// Targetes riques del xat: recepta, pla, opcions amb foto, galeria i
// checklists. Tot surt escapat; les fotes només http(s) o imatges dels vents.
const test = require('node:test');
const assert = require('node:assert');
global.window = global;
require('./md.js');
const md = global.gregalMD;
const block = (lang, o) => '```' + lang + '\n' + JSON.stringify(o) + '\n```';

test('la recepta té racions, ingredients per marcar, passos amb temps i consell', () => {
  const h = md.render('Un plat ràpid.\n\n' + block('gregal-recipe', {
    title: 'Cigrons amb espinacs', time: '20 min', level: 'Fàcil', servings: 2,
    ingredients: [{ name: 'Cigrons cuits', qty: '400 g' }, { name: 'All i oli', qty: 'Al gust' }],
    steps: [{ text: 'Daura l\'all.' }, { text: 'Afegeix el tomàquet.', minutes: 8 }],
    tip: 'Un toc de pebre vermell.',
  }));
  assert.ok(h.includes('class="gregal-card gregal-recipe" data-serves="2"'), h);
  assert.strictEqual((h.match(/class="gc-check"/g) || []).length, 2);
  assert.ok(h.includes('data-qty="400 g"'));
  assert.ok(h.includes('<em class="gc-timer">8 min</em>'));
  assert.ok(h.includes('class="gc-tip"'));
  assert.ok(h.includes('gc-more'), 'the servings stepper');
});

test('les quantitats s\'escalen amb les racions i el que no té número no canvia', () => {
  assert.strictEqual(md.scaleQty('400 g', 2, 3), '600 g');
  assert.strictEqual(md.scaleQty('1,5 l', 2, 4), '3 l');
  assert.strictEqual(md.scaleQty('1,5 l', 2, 3), '2,25 l');
  assert.strictEqual(md.scaleQty('½ ceba', 2, 4), '1 ceba');
  assert.strictEqual(md.scaleQty('Al gust', 2, 6), 'Al gust');
  assert.strictEqual(md.scaleQty('aprox. 400 g', 2, 1), 'aprox. 200 g');
  assert.strictEqual(md.scaleQty('2 cullerades', 2, 1), '1 cullerades');
  assert.strictEqual(md.scaleQty('1/2 c. cafè', 2, 4), '1 c. cafè');
});



test('una foto de targeta mai és javascript: ni HTML; la d\'un vent es baixa amb la clau', () => {
  const bad = md.render(block('gregal-plan', { title: 'X<b>', image: 'javascript:alert(1)', items: [{ title: '<img src=x onerror=1>' }] }));
  assert.ok(!bad.includes('javascript:') && !bad.includes('<img src=x') && !bad.includes('X<b>'), bad);
  const wind = md.render(block('gregal-result', { title: 'Tria', image: '/api/winds/image?id=0123456789abcdef01234567.png', numbered: true, rows: [{ lead: 'Model A', value: '699 €', pick: true }] }));
  assert.ok(wind.includes('data-gregal-img="/api/winds/image?id=0123456789abcdef01234567.png"'), wind);
  assert.ok(wind.includes('<span class="gr-rank">01</span>'));
});

test('una targeta sense el mínim no surt mai com a JSON: un avís net', () => {
  for (const h of [md.render(block('gregal-recipe', { title: 'Res' })), md.render('```gregal-plan\nno és json\n```')]) {
    assert.ok(h.includes('gc-fallback') && !h.includes('codeblock') && !h.includes('{'), h);
  }
});

// La captura: la comparació d'auriculars tallada a mig JSON. El bloc es tancava
// a «una» i la resta sortia com a text. Ara el que hi ha es repara; si no
// arriba al mínim, un avís, mai JSON cru.
test('una comparació tallada es repara o surt un avís, mai JSON cru', () => {
  const tallada = '```gregal-compare\n{"title":"Auriculars","items":[{"name":"A","facts":{"Pes":"250 g"}},{"name":"B","facts":{"Categoria":"Tancats","Pes":"Una';
  const viva = md.render(tallada);
  assert.ok(viva.includes('gregal-compare') && viva.includes('Auriculars') && viva.includes('Una'), viva);
  const tancada = md.render(tallada + '\n```');
  assert.ok(tancada.includes('class="gregal-card gregal-compare'), tancada);
  // Ordenades pel servidor (sense títol al davant) i tallades a la primera cosa.
  const una = '```gregal-compare\n{"items":[{"facts":{"Categoria":"Tancats","Pes":"Una\n```';
  const h = md.render(una);
  assert.ok(h.includes('gc-fallback') && !h.includes('codeblock') && !h.includes('Categoria'), h);
  // Mentre encara arriba: «preparant», no el JSON a mitges.
  const p = md.render('```gregal-compare\n{"items":[{"fa');
  assert.ok(p.includes('gc-pending') && !p.includes('{'), p);
  // Sense títol però amb dues coses: es pinta.
  assert.ok(md.render(block('gregal-compare', { items: [{ name: 'A' }, { name: 'B' }] })).includes('gregal-compare'));
});


test('el JSON a la mateixa línia de l\'obertura també és una targeta', () => {
  const h = md.render('```gregal-recipe {"title":"Cigrons","ingredients":[{"name":"Cigrons","qty":"400 g"}]}\n```');
  assert.ok(h.includes('gregal-recipe'), h);
  const one = md.render('Mira:\n```gregal-plan {"title":"Girona","items":[{"time":"08:05","title":"Tren"}]}```\nFi.');
  assert.ok(one.includes('gregal-plan') && one.includes('Fi.'), one);
  assert.ok(md.render('```js title\nconst a = 1\n```').includes('const'), 'a normal code block keeps its body');
});






test('la proposta de desar és un xip sota la resposta amb el títol i el tipus', () => {
  const h = md.render('La recepta.\n\n```gregal-keep {"title":"Llenties <b>guisades</b>","kind":"recipe"}```');
  assert.ok(h.includes('class="gc-keep"') && h.includes('data-keep-kind="recipe"') && h.includes('data-keep-title="Llenties &lt;b&gt;guisades&lt;/b&gt;"'), h);
  assert.ok(h.includes('Save «Llenties &lt;b&gt;guisades&lt;/b&gt;»?'), h);
  assert.ok(!h.includes('gregal-keep') && !h.includes('<b>guisades'), h);
  assert.ok(h.indexOf('gc-keep') > h.indexOf('La recepta.'), 'under the reply');
  // També amb el JSON en una línia pròpia.
  assert.ok(md.render('Té.\n```gregal-keep\n{"title":"Pla","kind":"plan"}\n```').includes('data-keep-kind="plan"'));
});

test('una proposta de desar trencada no ensenya res', () => {
  for (const bad of ['```gregal-keep {trencat```', '```gregal-keep {"kind":"recipe"}```']) {
    const h = md.render('Hola.\n\n' + bad);
    assert.ok(!h.includes('gc-keep') && !h.includes('gregal-keep') && !h.includes('codeblock'), h);
    assert.ok(h.includes('Hola.'), h);
  }
  // Un tipus desconegut el tria el servidor (auto).
  assert.ok(md.render('```gregal-keep {"title":"X","kind":"poema"}```').includes('data-keep-kind="auto"'));
});

test('un títol amb $& surt tal qual al xip de desar', () => {
  assert.ok(md.render('```gregal-keep {"title":"Preu $& més","kind":"tip"}```').includes('Save «Preu $&amp; més»?'));
});

test('el paginador de les comparacions aguanta una fila sense fletxes (el resum d\'Avui)', () => {
  const on = {};
  const ctx = { document: { addEventListener: (k, f) => { on[k] = f; } } };
  require('node:vm').runInNewContext(require('node:fs').readFileSync(require('node:path').join(__dirname, 'md.js'), 'utf8'), ctx);
  const dot = { setAttribute(k, v) { this[k] = v; }, removeAttribute() {} };
  const kid = { getBoundingClientRect: () => ({ left: 0 }) };
  const car = { dataset: {}, querySelectorAll: () => [dot] };
  const track = { parentNode: car, children: [kid], classList: { contains: c => c === 'gx-track' }, getBoundingClientRect: () => ({ left: 0 }), scrollLeft: 0, scrollWidth: 300, clientWidth: 300 };
  car.querySelector = s => (s === '.gx-track' ? track : null);
  assert.doesNotThrow(() => on.scroll({ target: track }));
  assert.strictEqual(dot['aria-current'], 'true', 'the dot still follows the scroll');
  assert.doesNotThrow(() => on.pointerover({ target: { closest: () => car } }));
});

test('la targeta de web accepta /p/, una app (/apps/<id>/) i una web amb nom (/w/<nom>/), i res de fora', () => {
  const app = '/apps/' + 'ab'.repeat(20) + '/';
  for (const url of ['/p/0123456789abcdef/projectes/joc/index.html', app, '/w/aliments/']) {
    const h = md.render(block('gregal-web', { title: 'Joc', path: url, url }));
    assert.ok(h.includes('class="gregal-card gregal-web" data-src="' + url + '"'), h);
    assert.ok(h.includes('class="gw-full"'), 'full screen button');
  }
  for (const url of ['https://dolent.cat/x', '/apps/curt/', '/w/Mal_Nom/', '/api/winds/doc?name=a']) {
    assert.ok(!md.render(block('gregal-web', { title: 'x', url })).includes('gregal-web" data-src'), url);
  }
});
