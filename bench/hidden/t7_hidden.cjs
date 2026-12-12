// Independent runtime checks, run from a fresh copy of the agent's project.
const {chromium} = require('playwright');
const assert = require('node:assert/strict');
const {pathToFileURL} = require('node:url');
(async () => {
  const b = await chromium.launch({channel: process.env.BENCH_BROWSER || 'msedge'});
  try {
    const p = await b.newPage({viewport:{width:390,height:844}});
    p.setDefaultTimeout(3000);
    await p.route(/^https?:/, r => r.abort());
    await p.goto(pathToFileURL('index.html').href);
    const cards = p.locator('#cataleg .targeta:visible');
    assert.equal(await cards.count(), 4);
    assert.ok(await p.evaluate(()=>document.documentElement.scrollWidth <= innerWidth));
    assert.equal(new Set(await cards.evaluateAll(rows=>rows.map(r=>Math.round(r.getBoundingClientRect().left)))).size,1);
    const names = await cards.allInnerTexts();
    const categories = p.locator('#categoria');
    const groups = [];
    for (let index = 1; index <= 2; index++) {
      await categories.selectOption({index});
      groups.push(await cards.allInnerTexts());
    }
    assert.ok(groups.every(g=>g.length>0));
    assert.deepEqual(groups.flat().sort(),names.sort());
    const word = groups[0][0].match(/\p{L}{3,}/u)[0];
    await p.fill('#filtre',word.toUpperCase());
    assert.equal(await cards.count(),groups[1].filter(t=>t.toLowerCase().includes(word.toLowerCase())).length);
    await categories.selectOption({index:1});
    assert.ok((await cards.allInnerTexts()).includes(groups[0][0]));
    await p.fill('#filtre','zzzzzzz');
    assert.equal(await cards.count(),0);
  } finally { await b.close(); }
})().catch(err=>{console.error(err);process.exitCode=1;});
