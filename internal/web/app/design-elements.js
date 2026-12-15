import { SHAPES, layer, newDesign } from './design-model.js';
import { paint } from './design-render.js';
import { PRINTS } from './design-prints.js';
import { randomSeed } from './design-compose.js';
import { contrast } from './design-inspiration.js';

const palettes=[
  ['#fff0ce','#113859','#f25140','#197a87','#e9b64e'],
  ['#20143b','#fff1d2','#ff7a50','#6a69e8','#e7ea46'],
  ['#fef4ef','#431737','#ee5249','#98294f','#f0997c'],
  ['#012d35','#faf3da','#a7d452','#68bda4','#ff934c'],
  ['#f6ead1','#191721','#0049c6','#f3ac1e','#ed532d'],
  ['#212d4a','#f6e5cb','#f68d44','#bd5468','#a6c3db'],
];
const topics={
  landscape:['Paisatge','Landscape'],orbit:['Òrbites','Orbits'],petals:['Botànica','Botanical'],
  folds:['Plecs','Folds'],arches:['Arquitectura','Architecture'],signal:['Freqüències','Waves'],
  collage:['Retalls','Collage'],rays:['Raigs','Rays'],
};
const styles=[
  ['classic','Clàssic','Classic',{weight:400,tracking:-.05}],
  ['impact','Impacte','Impact',{weight:900,tracking:-.01}],
  ['script','A mà','Handwritten',{weight:500}],
  ['serif','Revista','Magazine',{italic:true,weight:400,tracking:-.035}],
  ['display','Ombra','Shadow',{shadow:.075,weight:900,tracking:-.03}],
  ['display','Contorn','Outline',{outline:.055,weight:800}],
  ['sans','Degradat','Gradient',{weight:700,tracking:-.02}],
  ['mono','Codi','Code',{weight:500,tracking:.065}],
  ['round','Rodó','Round',{weight:700}],
  ['book','Llibre','Book',{weight:500}],
  ['slab','Bloc','Slab',{weight:900}],
  ['humanist','Obert','Open',{weight:700}],
];

function inventory(t,names,bg){
  const out=[];
  const base=randomSeed()%palettes.length;
  const colors=i=>palettes[(i+base)%palettes.length];
  const ink=i=>[colors(i)[2],colors(i)[3],colors(i)[1],colors(i)[0]].find(c=>contrast(bg,c)>3)||'#173967';
  for(const [i,art] of PRINTS.entries()){
    const [ca,en]=topics[art];
    const l=layer('art',{art,seed:randomSeed(),colors:colors(i).slice()});
    out.push({name:t(ca,en),group:'art',l,paper:l.colors[0]});
  }
  for(const [i,shape] of SHAPES.entries()){
    const fill=ink(i),l=layer('shape',{shape,fill});
    out.push({name:names[i],group:'shape',l,paper:contrast(fill,'#fffafa')>2?'#fffafa':'#141c33'});
  }
  for(const [i,[font,ca,en,settings]] of styles.entries()){
    const fill=ink(i),text=t(ca,en),paper=contrast(fill,'#fffaef')>3?'#fffaef':'#132440';
    const l=layer('text',{font,text,fill,align:'center',...settings});
    if(l.shadow)l.accent=colors(i)[2];
    if(l.outline){l.accent=fill;l.fill=paper;}
    if(i===6)l.gradient=colors(i+1)[2];
    out.push({name:text,group:'text',l,paper});
  }
  return out;
}

export function elements(t,names,insert,d){
  const dialog=document.createElement('dialog');
  dialog.className='design-ideas de-elements';
  const label=t('Elements','Elements');
  const groups={all:t('Tot','All'),shape:t('Formes','Shapes'),art:t('Il·lustracions','Illustrations'),text:t('Tipografia','Typography')};
  dialog.setAttribute('aria-label',label);
  dialog.innerHTML=`<header class="di-head"><strong>${label}</strong>
    <button data-close aria-label="${t('Tanca','Close')}">×</button></header>
    <section class="de-menu">
      <input type="search" aria-label="${t('Cerca elements','Find elements')}" placeholder="${t('Cerca formes, estils de text o il·lustracions…','Find shapes, text styles or illustrations…')}">
      <div class="de-groups">
        ${Object.entries(groups).map(([k,v])=>`<button data-kind="${k}">${v}</button>`).join('')}
        <button data-reload>↻ ${t('Més variants','More variations')}</button>
      </div>
    </section>
    <div class="de-scroll"><div class="de-list"></div></div>
    <footer class="di-foot"><span role="status"></span></footer>`;
  document.body.append(dialog);
  const $=sel=>dialog.querySelector(sel);
  const list=$('.de-list'),query=$('input');
  let kind='all',items=inventory(t,names,d.background);
  function add(item){
    const {l}=item,unit=Math.min(d.width,d.height);
    const w=l.kind==='text'?d.width*.76:l.kind==='art'?unit*.72:unit*.32;
    const h=l.kind==='text'?unit*.19:l.shape==='line'?unit*.01:w;
    const next={...l,x:(d.width-w)/2,y:(d.height-h)/2,w,h};
    if(l.kind==='text')next.size=unit*.124;
    insert(next);dialog.close();
  }
  function card(item){
    const {l,paper,group,name}=item;
    const b=document.createElement('button'),c=document.createElement('canvas'),s=document.createElement('span');
    b.type='button';b.dataset.item=l.shape||l.art||l.font;b.dataset.group=group;
    b.setAttribute('aria-label',name);b.title=name;
    const text=group==='text',pad=group==='art'?0:text?14:38;
    const h=text?145:240;
    const part={...l,w:240-pad*2,h:h-pad*2,x:pad,y:pad};
    if(text)part.size=49;
    if(l.shape==='line'){part.h=9;part.y=h/2-4.5;}
    paint(c,newDesign('',240,h,paper,[part]),null,246);
    s.textContent=name;b.append(c,s);
    b.onclick=()=>add(item);
    return b;
  }
  function show(){
    for(const b of dialog.querySelectorAll('[data-kind]'))b.setAttribute('aria-pressed',String(kind===b.dataset.kind));
    const normalize=s=>s.toLowerCase().normalize('NFD').replace(/\p{M}/gu,'');
    const words=normalize(query.value).trim().split(/\s+/);
    const filtered=items.filter(({name,group,l})=>(kind==='all'||group===kind)&&words.every(v=>
      normalize([name,groups[group],l.shape,l.art,l.font].join(' ')).includes(v)));
    list.replaceChildren(...filtered.map(card));
    $('.de-scroll').scrollTop=0;
    $('[role=status]').textContent=filtered.length?filtered.length+t(' elements · Tria’n un i podràs canviar-ne el color, la mida i la posició.',' elements · Pick one to change its colour, size and position.'):
      t('No hi ha coincidències. Prova un altre nom o categoria.','No matches. Try another name or category.');
  }
  query.oninput=show;
  for(const b of dialog.querySelectorAll('[data-kind]'))b.onclick=()=>{kind=b.dataset.kind;show();};
  $('[data-reload]').onclick=()=>{items=inventory(t,names,d.background);show();};
  $('[data-close]').onclick=()=>dialog.close();
  dialog.onkeydown=e=>e.stopPropagation();
  dialog.onclose=()=>dialog.remove();
  dialog.showModal();show();
  if(!matchMedia('(pointer:coarse)').matches)query.focus();
}
