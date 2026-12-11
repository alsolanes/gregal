'use strict';
const test = require('node:test');
const assert = require('node:assert');
const { isStaleAsset, watch } = require('./stale-assets');

test('only a 404 of a web file of the connected server counts', () => {
    const base = 'https://gregal.example.org';
    assert.equal(isStaleAsset(base + '/app/i18n-boot.js?fgv=1', 404, base), true);
    assert.equal(isStaleAsset(base + '/app/i18n-boot.js', 200, base), false);
    assert.equal(isStaleAsset(base + '/api/health', 404, base), false);
    assert.equal(isStaleAsset('https://other.example.org/app/x.js', 404, base), false);
    assert.equal(isStaleAsset('not a url', 404, base), false);
});

test('it clears the cache and reloads once per launch', async () => {
    let listener, cleared = 0, reloads = 0;
    const win = {
        isDestroyed: () => false,
        webContents: {
            reloadIgnoringCache: () => { reloads++; },
            session: {
                clearCache: async () => { cleared++; },
                webRequest: { onCompleted: (_filter, fn) => { listener = fn; } },
            },
        },
    };
    watch(win, () => 'http://127.0.0.1:8097');
    listener({ url: 'http://127.0.0.1:8097/app/a.js', statusCode: 404 });
    listener({ url: 'http://127.0.0.1:8097/app/b.js', statusCode: 404 });
    await new Promise((r) => setImmediate(r));
    assert.equal(cleared, 1);
    assert.equal(reloads, 1);
});
