const test = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const { render } = require('./md.js');

const src = fs.readFileSync(path.join(__dirname, 'webs.js'), 'utf8')
  .replace(/^import .*$/gm, '').replace(/^export /gm, '');
const { chatWebsite, chatWebsiteURL } = new Function(src + '\nreturn { chatWebsite, chatWebsiteURL };')();
const origin = 'https://gregal.test';
const ticket = '?gregal_ticket=' + 'a'.repeat(40);

test('in-chat named previews accept only the current origin and root', async () => {
  const local = '/wp/garden-2/';
  const site = chatWebsite(local, origin);
  assert.deepEqual(site, { name: 'garden-2', preview: true, path: local });
  assert.deepEqual(chatWebsite(origin + local, origin), site);
  assert.deepEqual(chatWebsite('https://GREGAL.test:443/wp/garden-2', origin), site);
  assert.match(render('[Obre](' + local + ')'), /<a href="\/wp\/garden-2\/" target="_blank"/);
  for (const bad of ['//gregal.test/wp/x', '/wp/a/../x/', '/w/x#frag', '/wp/name/?key=2',
    '/wp/-start/', '/share/' + 'a'.repeat(40) + '/', '/share/x/doc.zip', '/wp/%2Fx', '/f/secret/doc',
    'https://evil@gregal.test/wp/x/', origin + '.test/wp/x/', origin + ':81/wp/x/', 'http://gregal.test/wp/x/']) {
    assert.equal(chatWebsite(bad, origin), null, bad);
  }
  let call;
  assert.equal(await chatWebsiteURL(site, origin, async (p, b) => {
    call = { p, b };
    return { url: local + ticket };
  }), origin + local + ticket);
  assert.deepEqual(call, { p: '/api/webs/garden-2/open', b: { preview: true, chat_path: local } });
  for (const url of [local, local + ticket + '&extra=x', '/wp/other/' + ticket, '/share/garden-2/' + ticket,
    'https://example.test' + local + ticket, '//' + origin + local + ticket]) {
    assert.equal(await chatWebsiteURL(site, origin, async () => ({ url })), null);
  }
});

test('public site from another account still opens without an owner ticket', async () => {
  const failed = async () => { throw Error('404'); };
  for (const root of ['/share/x/', '/w/y/']) {
    assert.equal(await chatWebsiteURL(chatWebsite(root, origin), origin, failed), origin + root);
  }
  assert.equal(await chatWebsiteURL(chatWebsite('/wp/x/', origin), origin, failed), null);
});
