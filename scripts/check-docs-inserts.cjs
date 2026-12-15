const assert=require('node:assert/strict');
require('./docs-check.cjs')(async({p,loc,paper,press,api,status,viewport,overflow,clean,file})=>{
  const d=await api('/api/docs?scope=mine','POST',{title:'Fira',kind:'doc',md:'# Fira del llibre\n\nPrograma del dia'});
  const id=d.id;clean.push(id);
  const get=()=>api(`/api/docs/${id}?scope=mine`);
  await p.evaluate(id=>window.gregalDocs.open(id,'mine',true,{studio:true}),id);
  await paper.locator('h1').waitFor();
  await paper.locator('p').first().click();await press('Home');await press('Shift+End');
  await press('Control+k');
  const dialog=loc('.gi-dialog');
  assert.equal(await dialog.locator('[name=label]').inputValue(),'Programa del dia');
  await dialog.locator('[name=href]').fill('unsupported:news');
  await press('Enter');
  await dialog.locator('.gp-warning:not(:empty)').waitFor();
  await dialog.locator('[name=href]').fill('exemple.cat/programa');
  await press('Enter');await paper.locator('a').waitFor();
  assert.equal(await paper.locator('a').getAttribute('href'),'https://exemple.cat/programa');
  await paper.locator('a').dblclick();
  assert.equal(await dialog.locator('[name=href]').inputValue(),'https://exemple.cat/programa');
  await dialog.locator('[name=label]').fill('Programa');await dialog.locator('.gp-apply').click();
  assert.equal(await paper.locator('a').innerText(),'Programa');
  await press('Control+s');await status();
  await paper.locator('a').dblclick();
  await dialog.getByRole('button',{name:'Treu l’enllaç',exact:true}).click();
  await paper.locator('a').waitFor({state:'detached'});
  await paper.locator('p').last().click();await press('End');
  await loc('[data-insert=table]').click();
  const grid=dialog.locator('.gi-grid');
  await grid.locator('button').nth(19).hover(); // 3 × 2
  assert.equal(await grid.locator('.gi-fill').count(),6);
  await grid.locator('button').nth(19).click();
  await paper.locator('table').waitFor();
  await p.keyboard.insertText('Tema');await press('Tab');await p.keyboard.insertText('Data');
  await press('Control+s');await status();
  assert.equal(await paper.locator('table td').count(),6);
  assert.match((await get()).blocks.at(-1).md,/Tema\s*\|\s*Data/);
  await loc('[data-insert=image]').click();
  await p.locator('.ds-photos .ds-design').click();
  const studio=p.locator('.design-studio');
  await studio.locator('[data-do=design-0]').click();
  for(const w of [1200,900,740,520,390,320]){
    await viewport(w);
    const top=studio.locator('.ds-top');
    assert.ok(await top.evaluate(n=>n.scrollWidth<=n.clientWidth+1),`header width ${w}`);
  }
  await viewport(1440);
  await studio.locator('[data-do=insert]').click();
  const img=paper.locator('img[src]');
  await p.waitForFunction(()=>document.querySelector('.ProseMirror img[src]')?.naturalWidth>0);
  await press('Control+s');await status();
  await img.dblclick();
  await dialog.locator('[name=alt]').fill('Far de Cap de Creus');
  await dialog.locator('[name=width]').fill('55');
  await dialog.locator('[data-align=right]').click();
  await dialog.locator('.gp-apply').click();
  await press('Control+s');await status();
  const rows=(await get()).blocks;
  assert.match(rows.at(-1).md,/!\[Far de Cap de Creus\]\(images\/\w+\.png "width=55%"\)\n\{align=right\}/);
  assert.equal(await img.evaluate(n=>n.style.width),'55%');
  for(const ext of ['docx','odt']){
    const b=await file(ext);
    assert.ok(b.length>10000);
    await loc('#docsImportFile').setInputFiles({name:'Fira.'+ext,mimeType:'application/octet-stream',buffer:b});
    await p.waitForFunction(()=>document.querySelector('.ProseMirror img[alt="Far de Cap de Creus"]')?.naturalWidth>0);
    await p.waitForFunction(id=>!document.querySelector('#docsDownload').href.includes(id),clean.at(-1));
    clean.push(new URL(await loc('#docsDownload').getAttribute('href'),'http://localhost').pathname.split('/')[3]);
    assert.equal(await img.evaluate(n=>n.style.width),'55%');
    await overflow();
  }
},'link validation, table grid, Design studio to Docs, image properties and DOCX/ODT import')
  .catch(e=>{console.error(e);process.exitCode=1;});
