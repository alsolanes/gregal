// Una foto enviada des del mòbil (![nom](gregal-image:ID)) es veu al web, baixada amb la clau
// com les dels vents. Abans en quedava només el text «!nom».
const test = require('node:test');
const assert = require('node:assert');
global.window = global;
require('./md.js');
const md = global.gregalMD;

test('a photo sent from the phone renders as an authenticated image', () => {
  const h = md.render('Mira ![foto.jpg](gregal-image:abc123_X) i digues');
  assert.match(h, /<img class="md-img gregal-img" data-gregal-img="\/api\/office\/download\?id=abc123_X" alt="foto.jpg"/);
  assert.doesNotMatch(md.render('![x](gregal-image:../../etc)'), /<img/);
});
