// Controls shared by the standalone terminal and the project file viewer.
const tr = (ca,en) => document.documentElement.lang === 'ca' ? ca : en;

function button(text, label, action) {
  const b=document.createElement('button');
  b.type='button'; b.textContent=text; b.title=label;
  b.setAttribute('aria-label',label);
  b.onclick=action;
  return b;
}

export function terminalControls(term,box,input,copy) {
  const tools=document.createElement('div');
  tools.className='term-controls';
  const field=document.createElement('input');
  field.type='search'; field.placeholder=tr('Cerca al terminal','Find in terminal');
  field.setAttribute('aria-label',field.placeholder);
  const search=document.createElement('div');
  search.className='term-find'; search.hidden=true;
  const count=document.createElement('output');
  let matches=[], selected=-1;
  function clear(){
    for(const row of matches)row.classList.remove('term-found','term-current');
    matches=[];selected=-1;
  }
  function move(delta) {
    if(!matches.length){count.textContent='0';return;}
    matches[selected]?.classList.remove('term-current');
    selected=(selected+delta+matches.length)%matches.length;
    const row=matches[selected];
    row.classList.add('term-current');
    row.scrollIntoView({block:'nearest'});
    count.textContent=(selected+1)+' / '+matches.length;
  }
  function find(){
    clear();
    const q=field.value.trim().toLocaleLowerCase();
    if(!q){count.textContent='';return;}
    matches=[...box.querySelectorAll('#shellHist > div,#shellScreen > div')].filter(row=>row.textContent.toLocaleLowerCase().includes(q));
    for(const row of matches)row.classList.add('term-found');
    selected=matches.length; move(-1);
  }
  function toggle(open){
    search.hidden=!open;
    if(open){find();field.focus();field.select();}
    else{clear();term.focus();}
    term.fit();
  }
  field.oninput=find;
  search.onkeydown=e=>{
    if(e.key==='Escape'){e.preventDefault();e.stopPropagation();toggle(false);}
    if(e.key==='Enter'){e.preventDefault();findIfStale();move(e.shiftKey?-1:1);}
  };
  const findIfStale=()=>{if(matches.some(row=>!row.isConnected)||!matches.length)find();};
  search.append(field,count,button('↑',tr('Anterior','Previous'),()=>{findIfStale();move(-1);}),
    button('↓',tr('Següent','Next'),()=>{findIfStale();move(1);}),button('×',tr('Tanca','Close'),()=>toggle(false)));
  const size=button('100%',tr('Mida original','Actual size'),()=>zoom(100));
  let scale=100;
  const base=parseFloat(getComputedStyle(box).fontSize)||14;
  function zoom(n){
    scale=Math.min(180,Math.max(70,n));size.textContent=scale+'%';
    box.style.fontSize=base*scale/100+'px';box.style.lineHeight='1.45';
    term.cell=null;term.fit();term.focus();
    try{localStorage.setItem('gregal_terminal_zoom',String(scale));}catch{}
  }
  const lens=button('',field.placeholder,()=>toggle(search.hidden));
  lens.innerHTML=window.gregalIcon?.('search')||'⌕';
  tools.append(lens,button('−',tr('Redueix','Zoom out'),()=>zoom(scale-10)),size,
    button('+',tr('Amplia','Zoom in'),()=>zoom(scale+10)),button('↓',tr('Ves al final','Scroll to bottom'),()=>{box.scrollTop=box.scrollHeight;term.focus();}));
  copy.before(tools);box.before(search);
  input.addEventListener('keydown',e=>{
    if((e.ctrlKey||e.metaKey)&&e.shiftKey&&e.key.toLowerCase()==='f'){
      e.preventDefault();e.stopImmediatePropagation();toggle(true);
    }
  },true);
  try{const n=Number(localStorage.getItem('gregal_terminal_zoom'));if(n)zoom(n);}catch{}
}

export function visualControls(box,bar,d,info){
  const media=box.querySelector('.doc-image,.pptx-strip,.pdf-strip');
  if(!media)return;
  bar.replaceChildren();
  const status=document.createElement('span');
  status.className='doc-status-info';status.textContent=info;
  const tools=document.createElement('span');tools.className='doc-zoom';
  const pct=document.createElement('span');pct.className='doc-zoom-v';
  const image=media.querySelector('img');
  function zoom(v){
    d.zoom=Math.min(4,Math.max(.3,Math.round(v*10)/10));
    media.style.width=(100*d.zoom)+'%';
    pct.textContent=Math.round(100*d.zoom)+'%';
    if(image && d.kind==='image'){
      image.style.width='100%';
      image.style.maxWidth=image.naturalWidth?Math.round(image.naturalWidth*d.zoom)+'px':'100%';
      status.textContent=info+'  '+image.naturalWidth+' × '+image.naturalHeight;
    }
  }
  if(d.kind==='image' && image){
    image.ondblclick=()=>zoom(d.zoom===1?2:1);
    image.onload=()=>zoom(d.zoom||1);
    image.alt=d.name||'';
  }
  const pages=media.querySelectorAll('.pptx-slide,.pdf-page');
  if(pages.length>1){
    const select=document.createElement('select');
    select.setAttribute('aria-label',tr('Ves a la pàgina','Go to page'));
    pages.forEach((_,i)=>select.add(new Option((i+1)+' / '+pages.length,String(i))));
    select.onchange=()=>pages[Number(select.value)].scrollIntoView({block:'start'});
    tools.append(select);
  }
  tools.append(button('−',tr('Redueix','Zoom out'),()=>zoom(d.zoom-.2)),pct,
    button('+',tr('Amplia','Zoom in'),()=>zoom(d.zoom+.2)),
    button(tr('Ajusta','Fit'),tr('Ajusta a l’amplada','Fit width'),()=>{zoom(1);box.scrollLeft=0;}));
  bar.append(status,tools);zoom(d.zoom||1);
}
