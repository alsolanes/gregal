const { test } = require('node:test');
const assert = require('node:assert/strict');

test('old preference links resolve to the new pages and select their parent', async () => {
  const { resolvePrefsPage, prefsNavPage } = await import('./prefs-navigation.js');
  for (const [old, page] of Object.entries({ agent:'models', integrations:'connections', extras:'appearance', advanced:'general', voice:'plugins', brands:'identity', calendar:'calendar', accounts:'accounts', powers:'powers' })) {
    assert.equal(resolvePrefsPage(old), page);
  }
  assert.equal(prefsNavPage('calendar'), 'connections');
  assert.equal(prefsNavPage('accounts'), 'server');
  assert.equal(resolvePrefsPage('missing'), 'account');
});

test('server pages require admin rights and unavailable endpoints stay hidden', async () => {
  const { prefsPageAvailable } = await import('./prefs-navigation.js');
  assert.equal(prefsPageAvailable('identity', {admin:false}), false);
  assert.equal(prefsPageAvailable('accounts', {admin:true, accounts:false}), false);
  assert.equal(prefsPageAvailable('accounts', {admin:true, accounts:true}), true);
  assert.equal(prefsPageAvailable('powers', {admin:true, powers:true}), true);
  assert.equal(prefsPageAvailable('permissions', {admin:false}), true);
  assert.equal(prefsPageAvailable('connected', {connected:false}), false);
  assert.equal(prefsPageAvailable('calendar', {calendar:true}), true);
});

test('global search finds page content, accents and former section names', async () => {
  const { searchPrefsPages } = await import('./prefs-navigation.js');
  const pages = [
    {id:'permissions', title:'Permisos', text:'Aprovació de les accions'},
    {id:'identity', title:'Identitat del servidor'},
    {id:'calendar', title:'Calendari i correu', text:'Google Calendar i Gmail'},
    {id:'plugins', title:'Funcions opcionals'},
  ];
  assert.deepEqual(searchPrefsPages('permís', pages).map(p => p.id), ['permissions']);
  assert.deepEqual(searchPrefsPages('brandings', pages).map(p => p.id), ['identity']);
  assert.deepEqual(searchPrefsPages('GMAIL', pages).map(p => p.id), ['calendar']);
  assert.deepEqual(searchPrefsPages('kanban', pages).map(p => p.id), ['plugins']);
  assert.deepEqual(searchPrefsPages('Models i agent', pages).map(p => p.id), ['permissions']);
  assert.deepEqual(searchPrefsPages('missing', pages), []);
});

test('account and connection is the first page and the old ways in land on it', async () => {
  const { PREFS_PAGES, resolvePrefsPage, prefsNavPage, prefsPageAvailable, searchPrefsPages } = await import('./prefs-navigation.js');
  assert.equal(PREFS_PAGES[0].id, 'account');
  for (const old of ['name', 'profile', 'connection', 'places', 'account']) assert.equal(resolvePrefsPage(old), 'account');
  assert.equal(prefsNavPage('account'), 'account');
  assert.equal(prefsPageAvailable('account', {}), true);
  assert.deepEqual(searchPrefsPages('servidor', [{ id: 'account', title: 'Compte i connexió' }]).map(p => p.id), ['account']);
});

test('wind controls share settings navigation and are searchable only when available', async () => {
  const {resolvePrefsPage, prefsPageAvailable, searchPrefsPages} = await import('./prefs-navigation.js');
  const pages = ['windRules','windMemory','windTools'].map(id=>({id}));
  for (const {id} of pages) {
    assert.equal(resolvePrefsPage(id),id);
    assert.equal(prefsPageAvailable(id,{}),false);
    assert.equal(prefsPageAvailable(id,{winds:true}),true);
  }
  assert.equal(searchPrefsPages('biblioteca',pages)[0].id,'windTools');
  assert.equal(searchPrefsPages('regles',pages)[0].id,'windRules');
});
