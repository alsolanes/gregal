const test = require('node:test');
const assert = require('node:assert/strict');
const { initials, label, face } = require('./user-avatar.js');

test('the avatar shows up to two initials of the name', () => {
  assert.equal(initials('Aleix Solanes'), 'AS');
  assert.equal(initials('anna'), 'A');
  assert.equal(initials('Tu'), 'T');
  assert.equal(initials('  maria del mar puig  '), 'MP');
  assert.equal(initials('Èlia'), 'È');
  assert.equal(initials(''), '');
});


test('the avatar button tells screen readers about a missing API key, since the dot inside it is hidden', () => {
  assert.equal(label('Anna', '', 'ca'), 'El teu perfil: Anna');
  assert.equal(label('Anna', 'No API key for zen', 'en'), 'Your profile: Anna · No API key for zen');
});

test('the avatar draws the photo when there is one, and the initials without one or when it fails to load', () => {
  assert.equal(face({ src: 'blob:x', failed: false }), 'photo');
  assert.equal(face({ src: '', failed: false }), 'initials');
  assert.equal(face({ src: null, failed: false }), 'initials');
  assert.equal(face({ src: 'blob:x', failed: true }), 'initials');
});


