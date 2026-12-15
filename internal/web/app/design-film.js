import { pagesOf, pageIndex, MAX_PAGES } from './design-pages.js';
import { paint, preparePhotos } from './design-render.js';

export function filmstrip(dlg,t,doc,assets){
  const $=sel=>dlg.querySelector(sel);
  const control=id=>$(`[data-do="${id}"]`);
  const strip=$('.ds-pages'),rail=$('.ds-film'),button=control('pages');
  const label=t('Pàgines','Pages');
  const previews=new WeakMap();
  let selected,revision=0,count=1,scheduled=0;
  // Only decode photos for the current page and visible thumbnails. Never
  // retain a whole album's worth of full-size decoded bitmaps for navigation.
  async function fill(){
    scheduled=0;
    if(strip.hidden||!dlg.open)return;
    const generation=++revision,pages=pagesOf(doc());
    const left=rail.scrollLeft,right=left+rail.clientWidth;
    for(const [i,b] of [...rail.children].entries()){
      if(b.offsetLeft+b.offsetWidth<left-100||b.offsetLeft>right+100)continue;
      const page=pages[i],target=b.querySelector('canvas');
      const key=[page.width,page.height,page.background].join('/');
      let preview=previews.get(page.layers);
      if(!preview||preview.key!==key){
        const canvas=document.createElement('canvas');
        const width=Math.max(1,Math.floor(Math.min(210,page.width*150/page.height)));
        try{
          const sources=await preparePhotos(page,assets());
          if(generation!==revision||!dlg.open)return;
          paint(canvas,page,sources,width);
          preview={key,canvas};previews.set(page.layers,preview);
        }catch{continue;}
      }
      const {canvas}=preview;
      target.width=canvas.width;target.height=canvas.height;
      target.getContext('2d').drawImage(canvas,0,0);
    }
  }
  function schedule(){
    if(strip.hidden||scheduled)return;
    scheduled=requestAnimationFrame(fill);
  }
  function update(toggle=false){
    const d=doc(),i=pageIndex(d),pages=pagesOf(d);
    const switched=selected!==i||count!==pages.length;
    if(toggle)strip.hidden=!strip.hidden;
    else if(count!==pages.length&&pages.length>1)strip.hidden=false;
    selected=i;count=pages.length;
    button.setAttribute('aria-expanded',String(!strip.hidden));
    button.dataset.count=count;
    button.querySelector('span').textContent=count>1?`${i+1} / ${count}`:label;
    button.setAttribute('aria-label',`${label} · ${i+1} / ${count}`);
    if(strip.hidden)return;
    while(rail.children.length>count)rail.lastChild.remove();
    pages.forEach((page,n)=>{
      let b=rail.children[n];
      if(!b){
        b=document.createElement('button');b.dataset.do='goto-'+n;
        b.innerHTML=`<canvas></canvas><span>${n+1}</span>`;
        rail.append(b);
      }
      b.setAttribute('aria-pressed',String(n===i));
      b.setAttribute('aria-label',t('Pàgina ','Page ')+(n+1));
    });
    control('pages-earlier').disabled=i===0;
    control('pages-later').disabled=i===count-1;
    control('pages-delete').disabled=count<2;
    control('pages-new').disabled=control('pages-duplicate').disabled=count>=MAX_PAGES;
    if(switched||toggle)rail.children[i].scrollIntoView({block:'nearest',inline:'nearest'});
    schedule();
  }
  const observer=new ResizeObserver(schedule);
  observer.observe(rail);rail.addEventListener('scroll',schedule);
  return {update,schedule,dispose(){observer.disconnect();cancelAnimationFrame(scheduled);revision++;}};
}

export function presentPages(d,assets,t){
  const dlg=document.createElement('dialog');
  dlg.className='ds-present';
  dlg.setAttribute('aria-label',d.title||t('Presentació','Presentation'));
  dlg.innerHTML=`<canvas></canvas><nav>
    <button data-prev aria-label="${t('Anterior','Previous')}">←</button>
    <span role="status"></span>
    <button data-next aria-label="${t('Següent','Next')}">→</button>
    <button data-full>${t('Pantalla completa','Full screen')}</button>
    <button data-stop>${t('Surt','Exit')}</button>
  </nav>`;
  const $=sel=>dlg.querySelector(sel);
  document.body.append(dlg);dlg.showModal();
  const pages=pagesOf(d);
  let index=pageIndex(d),revision=0;
  async function move(i){
    if(!pages[i])return;
    const page=pages[i],current=++revision;
    index=i;
    $('[data-prev]').disabled=i===0;
    $('[data-next]').disabled=i===pages.length-1;
    const state=$('[role=status]');
    state.textContent=`${i+1} / ${pages.length}`;
    try{
      const pics=await preparePhotos(page,assets);
      if(current!==revision||!dlg.open)return;
      const width=Math.max(1,Math.round(Math.min(2560,2560*d.width/d.height)));
      paint($('canvas'),page,pics,width);
    }catch{if(current===revision)state.textContent=t('No s’ha pogut obrir aquesta pàgina.','Could not display this page.');}
  }
  $('[data-prev]').onclick=()=>move(index-1);
  $('[data-next]').onclick=$('canvas').onclick=()=>move(index+1);
  const full=$('[data-full]');
  full.hidden=!document.fullscreenEnabled;
  full.onclick=async()=>{
    try{
      if(document.fullscreenElement)await document.exitFullscreen();
      else await document.documentElement.requestFullscreen();
    }catch{full.hidden=true;}
  };
  const labels=()=>{full.textContent=document.fullscreenElement?t('Finestra','Window'):t('Pantalla completa','Full screen');};
  const wasFull=!!document.fullscreenElement;
  document.addEventListener('fullscreenchange',labels);labels();
  $('[data-stop]').onclick=()=>dlg.close();
  dlg.onclose=()=>{
    document.removeEventListener('fullscreenchange',labels);
    if(!wasFull&&document.fullscreenElement)document.exitFullscreen().catch(()=>{});
    dlg.remove();
  };
  dlg.onkeydown=e=>{
    e.stopPropagation();
    if(e.key==='ArrowRight'||e.key==='PageDown')move(index+1);
    else if(e.key==='ArrowLeft'||e.key==='PageUp')move(index-1);
    else if(e.key==='Home')move(0);
    else if(e.key==='End')move(pages.length-1);
    else return;
    e.preventDefault();
  };
  move(index);
}
