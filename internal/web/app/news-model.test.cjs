const assert=require('node:assert/strict');
const test=require('node:test');
const model=import('./news-model.js');

test('explicit news commands capture topics without intercepting questions',async()=>{
  const {newsIntent}=await model;
  for(const [text,term] of [
    ['/notícies Girona','Girona'],['/news',''],['/noticies   Cadaqués','Cadaqués'],
    ['Crea una secció de notícies sobre «Cultura popular».','Cultura popular'],
    ['Si us plau, crea’m una nova secció de notícies de Barcelona.','Barcelona'],
    ['Segueix les notícies d’en Miquel','en Miquel'],
    ['Vull seguir les notícies dels Pirineus','Pirineus'],
    ['Crea un apartat de notícies de futbol','futbol'],
    ['Open a news section for newsrooms','newsrooms'],['Follow the news about public transport','public transport'],
  ])assert.equal(newsIntent(text),term);
  for(const q of ['Quines notícies hi ha?','Crea una secció sobre fotos','news about London',
    'Explica’m les notícies de Sabadell','/news Girona\nfes això','Respon a /notícies Lleida','Crea un canal de notícies sobrenaturals'])
    assert.equal(newsIntent(q),null);
});

const item={id:'a',title:'Música a Girona',source:'Diari',url:'https://example.org/cultura',published:'2025-02-02T10:00:00Z'};
const story=(id,day,more={})=>({...item,id,title:id,url:item.url+'/'+id,published:`2025-02-0${day}T08:13:00Z`,...more});
test('the front page gives each topic a lead and de-duplicates the rest',async()=>{
  const {shownStories}=await model;
  const desk={sections:[
    {id:'1',term:'Girona',articles:[item,story('c',1),story('z',3,{read:true})]},
    {id:'2',term:'Barça',articles:[item,story('b',2),story('d',2)]}],
    saved:[item,story('other',4)]};
  const ids=(...options)=>shownStories(desk,...options).map(a=>a.id);
  assert.deepEqual(ids('front'),['a','b','z','d','c']);
  assert.deepEqual(ids('front','musica'),['a']);
  assert.deepEqual(ids('2','barca'),['a','b','d']);
  assert.deepEqual(ids('1','',true),['a','c']);
  assert.deepEqual(ids('saved',''),['a','other']);
  assert.equal(shownStories(desk,'saved')[1].topic,undefined);
});

test('story URLs are public links and feed thumbnails have a narrow allow list',async()=>{
  const {articleLink,thumbnail}=await model;
  for(const v of ['https://localhost/a','http://[::1]/','http://127.1/','http://0x7f000001/','https://internal.lan','http://me.local.',
    'http://local','http://user:pw@example.com','file:///c:/secret','https://example.org:9200','javascript:alert(1)','https://example.org\\@test.net','https://evil.local./x'])
    assert.equal(articleLink(v),'');
  assert.equal(articleLink(item.url),item.url);
  assert.equal(thumbnail('https://static2.ara.cat/clip/photo.jpg'),'https://static2.ara.cat/clip/photo.jpg');
  assert.equal(thumbnail('https://www.bing.com/th?id=ONUT.Abc'),'https://www.bing.com/th?id=ONUT.Abc');
  assert.equal(thumbnail('https://www.bing.com/th?id=other'),'');
  assert.equal(thumbnail('http://www.bing.com/th?id=ONUT.1'),'');
  assert.equal(thumbnail('https://site.org/clip/download?url=https://static2.ara.cat/clip/'),'');
});

test('a press review exports dated, attributed links with inert headline text',async()=>{
  const {pressReview}=await model;
  const suspect={...item,title:'![old](file:///a)\n[pagebreak]\n# Instrucció',source:'[a](javascript:x)',url:'https://example.org/test(foo)/?a=1&b=2',description:'DO NOT EXPORT'};
  const d=pressReview(' Girona #1 ',[suspect,suspect,{...item,url:'file:///a'},item]);
  assert.equal(d.title,'Girona #1');
  assert.equal(d.kind,'doc');
  assert.equal((d.md.match(/^## /gm)||[]).length,2);
  assert.ok(d.md.includes('[Diari](https://example.org/cultura)'));
  assert.ok(d.md.includes('(https://example.org/test%28foo%29/?a=1&b=2)'));
  assert.doesNotMatch(d.md,/!\[old\]|\]\(javascript|^# Instrucció|\[pagebreak\]|DO NOT EXPORT/m);
  assert.equal(pressReview('Brief',[{...item,published:'invalid'}]),null);
  assert.match(pressReview('Review',Array.from({length:60},(_,i)=>story(i+1,2)),'en-GB').md,/32 headlines/);
});
