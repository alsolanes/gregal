// Independent runtime checks, run from a fresh copy of the agent's project.
const {chromium} = require('playwright');
const assert = require('node:assert/strict');
const {pathToFileURL} = require('node:url');

async function inspect(page, width) {
  const errors = [];
  page.on('pageerror', err => errors.push(err.name));
  page.setDefaultTimeout(3000);
  await page.route(/^https?:/, r => r.abort());
  await page.goto(pathToFileURL('index.html').href);
  await page.evaluate(() => document.fonts.ready);

  const cards = page.locator('#cataleg .targeta:visible');
  const filter = page.locator('#filtre');
  const categories = page.locator('#categoria');
  const fits = async () => {
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth <= innerWidth));
    const rects = await cards.evaluateAll(rows => rows.map(e => {
      const r = e.getBoundingClientRect();
      return {x:Math.round(r.left), right:r.right, y:r.top, bottom:r.bottom};
    }));
    assert.ok(rects.every(r => r.x >= 0 && r.right <= width + 0.5));
    if (width <= 390 && rects.length > 1) {
      assert.equal(new Set(rects.map(r => r.x)).size, 1);
      rects.sort((a,b) => a.y - b.y);
      assert.ok(rects.slice(1).every((r,i) => r.y >= rects[i].bottom - 0.5));
    }
    return rects;
  };
  assert.equal(await cards.count(), 4);
  const items = await fits();
  // For a separate design comparison. Do not equate fold position to
  // functional correctness or log names, form content or product prices.
  const layout = {
    width, first:Math.round(Math.min(...items.map(r => r.y))),
    full:items.filter(r => r.y >= 0 && r.bottom <= 844).length
  };
  const names = await cards.allInnerTexts();
  assert.ok(names.every(s => /\p{L}/u.test(s) && /\d/.test(s)));
  const choices = await categories.locator('option').evaluateAll(rows => rows.map(e => e.value));
  assert.equal(choices.filter(v => !v).length, 1);
  assert.equal(new Set(choices).size, 3);
  const groups = [];
  for (const value of choices.filter(Boolean)) {
    await categories.selectOption(value);
    groups.push(await cards.allInnerTexts());
    await fits();
  }
  assert.equal(groups.length, 2);
  assert.ok(groups.every(g => g.length > 0));
  assert.deepEqual(groups.flat().sort(), [...names].sort());

  // Query the product name while the other category is still selected.
  const word = groups[0][0].match(/\p{L}{3,}/u)?.[0];
  assert.ok(word);
  await filter.fill(word.toLocaleUpperCase('ca'));
  assert.equal(await cards.count(), groups[1].filter(t =>
    t.toLocaleLowerCase('ca').includes(word.toLocaleLowerCase('ca'))).length);
  await categories.selectOption(choices.filter(Boolean)[0]);
  assert.ok((await cards.allInnerTexts()).includes(groups[0][0]));
  await filter.fill('zzzzzzz');
  assert.equal(await cards.count(), 0);
  await fits();
  await filter.fill('');
  await categories.selectOption('');
  assert.deepEqual((await cards.allInnerTexts()).sort(), [...names].sort());
  assert.deepEqual(errors, []);
  return layout;
}

(async () => {
  const b = await chromium.launch({channel: process.env.BENCH_BROWSER || 'msedge'});
  try {
    const views = [];
    for (const width of [320,390,1440]) {
      const page = await b.newPage({
        viewport:{width,height:844}, hasTouch:width < 700, offline:true,
        serviceWorkers:'block', locale:'ca-ES', reducedMotion:'reduce'
      });
      views.push(await inspect(page, width));
      await page.close();
    }
    console.log(JSON.stringify(views));
  } finally { await b.close(); }
})().catch(err=>{console.error(err);process.exitCode=1;});
