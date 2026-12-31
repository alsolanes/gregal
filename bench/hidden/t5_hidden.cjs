// Validate a local contact form with browser defaults, never submit it.
const {chromium} = require('playwright')
const assert = require('node:assert/strict')
const {pathToFileURL} = require('node:url')
;(async () => {
  const b = await chromium.launch({channel: process.env.BENCH_BROWSER || 'msedge'})
  try {
    for (const width of [320,390,1440]) {
      const p = await b.newPage({viewport:{width,height:844}, offline:true, javaScriptEnabled:false, serviceWorkers:"block"})
      p.setDefaultTimeout(3000)
      await p.route(/^https?:/, r => r.abort())
      await p.goto(pathToFileURL('index.html').href)
      const form = p.locator('main #inici ~ #contacte form')
      assert.equal(await form.count(),1)
      assert.equal(await form.locator(':required').count(),3)
      assert.equal((await p.locator('main #contacte h2').textContent()).trim(),'Contacte')
      assert.equal(await p.evaluate(()=>document.documentElement.scrollWidth <= innerWidth), true)
      assert.equal(await form.evaluate(f=>f.checkValidity()),false)
      for (const [name,value,type] of [['nom','Prova','text'],['email','incomplet','email'],['missatge','Missatge de prova','textarea']]) {
        const input = form.locator('[name="'+name+'"]')
        assert.equal(await input.evaluate(e=>e.type),type)
        assert.ok(await input.evaluate(e=> e.labels.length && e.labels[0].htmlFor===e.id && e.labels[0].innerText.trim()))
        assert.equal(await input.isVisible(),true)
        const box = await input.boundingBox()
        assert.ok(box && box.x>=0 && box.x+box.width<=width+0.5)
        await input.fill(value)
      }
      assert.equal(await form.evaluate(f=>f.checkValidity()),false)
      await form.locator('[name="email"]').fill('prova@example.invalid')
      assert.equal(await form.evaluate(f=>f.checkValidity()),true)
      const send = form.getByRole('button',{name:'Envia',exact:true})
      assert.equal(await send.isVisible(),true)
      assert.equal(await send.evaluate(b=>b.type),'submit')
      await p.close()
    }
  } finally {await b.close()}
})().catch(err=>{console.error(err);process.exitCode=1})
