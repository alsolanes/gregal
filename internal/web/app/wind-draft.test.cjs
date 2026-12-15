const assert=require('node:assert/strict');
const test=require('node:test');
const copy=import('./wind-draft.js');
const posters=import('./draft-poster.js');
const message='CURS DE DIBUIX\nDissabte 23\nCan Font\nPreu: 19 €\nNo cal experiència.';

test('show additions, keep draft source separate from memory and other tasks',async()=>{
  const {extraDetails,draftSource}=await copy;
  const previous=[
    {from:'user',text:'other thread'},
    {from:'pet',text:'never send'},
    {from:'user',text:'/redacta Convida a Can Font. Dissabte 23. Preu de 19 €.'},
    {from:'pet',kind:'draft',text:'Versió 1'},
    {from:'user',text:'Més breu.'},
    {from:'pet',kind:'draft',text:message},
  ];
  const source=draftSource(previous,5);
  assert.equal(source,'Convida a Can Font. Dissabte 23. Preu de 19 €.\nMés breu.');
  assert.deepEqual(extraDetails(source,message),[]);
  assert.deepEqual(extraDetails(source,message+'\nDiumenge 24 de gener de 2027, info@exemple.cat. Places limitades.'),['Diumenge','24','gener','2027','info@exemple.cat','Places limitades']);
  assert.deepEqual(extraDetails('Friday at 9.00 or 11:15. 23 €','Friday at 09:00 or 11.15 for 23.00 €'),[]);
});

test('all five poster editions contain only the supplied text and remain editable on import',async()=>{
  const {draftParts,posterDraft}=await posters;
  const {templates}=await import('./design-templates.js');
  const {readDesign,projectFile}=await import('./design-model.js');
  const parts=draftParts(message);
  for(const ca of [false,true]){
    const all=templates(ca).filter(d=>d.layers.some(l=>l.kind==='art'));
    assert.equal(all.length,5);
    for(const t of all){
      const initial=JSON.stringify(t);
      const d=posterDraft(t,parts);
      assert.equal(d.title,'CURS DE DIBUIX');
      const text=d.layers.filter(l=>l.kind==='text');
      assert.equal(text.map(l=>l.text).join('\n'),message);
      assert.ok(text.every(l=>!l.hidden&&!l.locked&&l.y>=0&&l.y+l.h<=d.height));
      assert.deepEqual(readDesign(await projectFile(d).text()),d);
      assert.equal(JSON.stringify(t),initial);
    }
  }
});

test('draft splits keep paragraphs, punctuation and Unicode words',async()=>{
  const {draftParts}=await posters;
  const prose='**Vespre de dansa**\n\nVine dissabte a la plaça!';
  assert.deepEqual(draftParts(prose),{heading:'Vespre de dansa',details:'Vine dissabte a la plaça!'});
  const longer='Us esperem diumenge al teatre. L’obertura de portes està prevista a les 11 h.';
  const {heading,details}=draftParts(longer);
  assert.equal(heading+' '+details,longer);
  assert.equal(heading,'Us esperem diumenge al teatre.');
});
