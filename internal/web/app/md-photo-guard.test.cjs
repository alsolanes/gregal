// Fotes de la web a les respostes: una que no carrega (o que és un píxel de
// mostra) se'n va del tot, i una comparació sense cap foto no pinta capses
// grises amb la inicial. Abans quedaven capses buides a la resposta.
const test = require('node:test');
const assert = require('node:assert');
global.window = global;
require('./md.js');
const md = global.gregalMD;

const compare = (items) => md.render('```gregal-compare\n' + JSON.stringify({ title: 'Planetes', items }) + '\n```');

test('a photo in the text, a card hero and a compare photo remove themselves when they fail or are a tiny placeholder', () => {
  const htmls = [
    md.render('Mira-la:\n\n![Sagrada Família](https://upload.wikimedia.org/a/sf.jpg)'),
    md.render('```gregal-plan\n{"title":"Dissabte","image":"https://upload.wikimedia.org/a/plan.jpg","items":[{"title":"Passeig"}]}\n```'),
    compare([{ name: 'Terra', image: 'https://upload.wikimedia.org/a/earth.jpg' }, { name: 'Mart', image: 'https://upload.wikimedia.org/a/mars.jpg' }]),
  ];
  for (const h of htmls) {
    const imgs = h.match(/<img [^>]*>/g) || [];
    assert.ok(imgs.length, h);
    for (const img of imgs) {
      assert.ok(img.includes('onerror="this.remove()"'), 'removed on error, not just hidden: ' + img);
      assert.ok(/onload="if\(this\.naturalWidth&&this\.naturalWidth<40\)this\.remove\(\)"/.test(img), 'tiny placeholder removed: ' + img);
    }
  }
});

test('a compare card with no photo or logo on any item draws no media boxes and one row fewer', () => {
  const none = compare([{ name: 'Terra', facts: { Radi: '6371 km' } }, { name: 'Mart', image: 'javascript:alert(1)', facts: { Radi: '3389 km' } }]);
  assert.ok(none.includes('gregal-compare'), none);
  assert.ok(!none.includes('gx-media'), 'no empty media box: ' + none);
  assert.ok(none.includes('--gx-rows:2"'), 'name + one fact: ' + none);

  const some = compare([{ name: 'Terra', image: 'https://upload.wikimedia.org/a/earth.jpg', facts: { Radi: '6371 km' } }, { name: 'Mart', facts: { Radi: '3389 km' } }]);
  assert.strictEqual((some.match(/class="gx-media"/g) || []).length, 2, 'rows stay aligned when one item has a photo: ' + some);
  assert.ok(some.includes('--gx-rows:3"'), some);
});

test('a logo alone still counts as a picture, and keeps the plain error handler', () => {
  const h = compare([{ name: 'A', logo: 'https://a.example/icon.png' }, { name: 'B' }]);
  assert.ok(h.includes('class="gx-logo"'), h);
  const logo = h.match(/<img class="gx-logo"[^>]*>/)[0];
  assert.ok(logo.includes('onerror="this.remove()"') && !logo.includes('onload='), 'small logos are fine: ' + logo);
});
