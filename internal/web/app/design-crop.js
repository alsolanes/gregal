import { clamp, PHOTO_DEFAULTS } from './design-model.js';
import { masks, symbols } from './design-symbols.js';
import { drawPicture, fitFrame, panImage, zoomImage } from './design-photo.js';

const paths={
  turn:'M4 10V4m0 0h6M4 4l4 4a8 8 0 1 1-3 8',
  flipX:'M12 3v18 M3 17h5V7z M21 17h-5V7z',
  flipY:'M3 12h18 M7 3v5h10z M7 21v-5h10z',
  rect:'M3 4h18v16H3z',oval:'M12 3a9 9 0 1 1-.01 0z',arch:'M4 21V10a8 8 0 1 1 16 0v11z',
  before:'M12 2v20 M4 5h16v14H4z M4 11l4-4 M4 17l7-7 M8 19l3-3'
};
const symbol=k=>`<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[k]}"/></svg>`;
const actions=(id,label,show=false)=>`<button type="button" aria-label="${label}" title="${label}" data-photo="${id}">${symbol(id)}${show?label:''}</button>`;
const range=(key,title,start,end)=>`<label class="dpc-range"><span>${title}</span><input data-adjust="${key}" type="range" min="${start}" max="${end}"><output></output></label>`;
const frames=[['base',0],['1:1',1],['4:5',.8],['16:9',16/9],['9:16',9/16]];
function layout(t){
  return `<header><h2>${t('Retall i color','Crop and color')}</h2>
      ${actions('before',t('Abans','Before'),true)}
    </header>
    <div class="dpc-stage">
      <div class="dpc-canvas" tabindex="0" role="group" aria-label="${t('Enquadra la imatge amb les fletxes. Amplia amb + i redueix amb −.','Frame the image with the arrow keys. Zoom using + or −.')}">
        <canvas></canvas><i></i>
      </div>
    </div>
    <div class="dpc-sidebar">
      <section>
        <h3>${t('Enquadrament','Framing')}</h3>
        <div class="dpc-shapes">
          ${actions('rect',t('Rectangle','Rectangle'))}
          ${actions('oval',t('Oval','Oval'))}
          ${actions('arch',t('Arc','Arch'))}<i></i>
          ${actions('turn',t('Gira 90°','Rotate 90°'))}
          ${actions('flipX',t('Mirall horitzontal','Flip horizontally'))}
          ${actions('flipY',t('Mirall vertical','Flip vertically'))}
        </div>
        <label class="dpc-mask">${t('Màscara','Mask')}
          <select data-mask>
            <option value="rect">${t('Rectangle','Rectangle')}</option>
            <option value="oval">${t('Oval','Oval')}</option>
            <option value="arch">${t('Arc','Arch')}</option>
            ${masks.map(k=>`<option value="${k}">${t(symbols[k][0],symbols[k][1])}</option>`).join('')}
          </select>
        </label>
        <div class="dpc-ratios">${frames.map(([label],i)=>`<button data-photo="ratio-${i}">${i?label:t('Actual','Current')}</button>`).join('')}</div>
        ${range('zoom',t('Escala','Zoom'),100,500)}
        <p>${t('Arrossega la foto per enquadrar-la. Gira la roda per apropar-la.','Drag to frame the photo. Use the wheel to zoom.')}</p>
      </section>
      <section class="dpc-color">
        <h3>${t('Llum i color','Light and color')}</h3>
        ${range('light',t('Llum','Brightness'),35,165)}
        ${range('contrast',t('Contrast','Contrast'),35,165)}
        ${range('saturation',t('Saturació','Saturation'),0,200)}
        ${range('blur',t('Desenfocament','Blur'),0,60)}
        <div class="dpc-presets">${[t('Natural','Natural'),t('Viu','Vivid'),t('Suau','Soft'),t('Negre','Noir')].map((word,i)=>`<button data-photo="tint-${i}"><canvas aria-hidden="true"></canvas>${word}</button>`).join('')}</div>
      </section>
    </div>
    <footer><button data-photo="reset">${t('Restableix','Reset')}</button><i></i>
      <button data-photo="cancel">${t('Cancel·la','Cancel')}</button><button data-photo="apply">${t('Aplica','Apply')}</button>
    </footer>`;
}
const tints=[[100,100,100],[104,114,142],[109,87,83],[102,121,0]];
function draw(canvas,img,l,width,height){
  // Always rasterize from the original asset, independent of preview size.
  const scale=Math.min(2,1800/Math.max(1,width,height),window.devicePixelRatio||1);
  const w=Math.max(1,Math.round(width*scale)),h=Math.max(1,Math.round(height*scale));
  if(canvas.width!==w)canvas.width=w;
  if(canvas.height!==h)canvas.height=h;
  const g=canvas.getContext('2d');
  g.clearRect(0,0,w,h);
  g.save();
  g.scale(w/l.w,h/l.h);
  g.imageSmoothingQuality='high';
  drawPicture(g,l,img);
  g.restore();
}

// One draft and one commit for any number of steps. Closing, cancelling and
// comparing have no effect on the page or its undo history.
export function editPhoto(base,img,t,apply){
  if(!img||base.locked||document.querySelector('.ds-crop'))return;
  const dialog=document.createElement('dialog');
  dialog.className='ds-crop';
  dialog.innerHTML=layout(t);
  dialog.setAttribute('aria-label',t('Retall i color','Crop and color'));
  const $=s=>dialog.querySelector(s),field=key=>$(`[data-adjust=${key}]`);
  const stage=$('.dpc-stage'),frame=$('.dpc-canvas'),canvas=frame.querySelector('canvas');
  let draft={...base},ratio=0,compare=false,tick=0;
  const tint=(l,id)=>{
    const [light,contrast,saturation]=tints[id];
    return {...l,light,contrast,saturation};
  };
  const supported='filter' in canvas.getContext('2d');
  if(!supported)$('.dpc-color').hidden=true;
  const press=(key,active)=>$(`[data-photo="${key}"]`).setAttribute('aria-pressed',String(active));
  const paint=()=>{
    tick=0;
    const l=compare?base:draft;
    const fit=Math.min((stage.clientWidth-34)/l.w,(stage.clientHeight-34)/l.h);
    const w=Math.max(2,l.w*fit),h=Math.max(2,l.h*fit);
    frame.style.width=w+'px';frame.style.height=h+'px';
    draw(canvas,img,l,w,h);
  };
  const queue=()=>{if(!tick)tick=requestAnimationFrame(paint)};
  function sync(){
    press('before',compare);
    frame.classList.toggle('dpc-old',compare);
    for(const k of ['rect','oval','arch'])press(k,k===draft.mask);
    $('[data-mask]').value=draft.mask;
    for(const k of ['flipX','flipY'])press(k,draft[k]);
    frames.forEach((v,i)=>press('ratio-'+i,i===ratio));
    tints.forEach(([a,b,c],i)=>press('tint-'+i,draft.light===a&&draft.contrast===b&&draft.saturation===c));
    for(const key of ['zoom','light','contrast','saturation','blur']){
      const el=field(key);el.value=Math.round(draft[key]*(key==='zoom'?100:1));
      el.nextElementSibling.textContent=el.value+(key==='blur'?' px':'%');
    }
    queue();
  }
  function change(l){
    compare=false;draft=l;sync();
  }
  $('[data-mask]').onchange=e=>change({...draft,mask:e.target.value});
  dialog.addEventListener('click',e=>{
    const button=e.target.closest('button[data-photo]');
    if(!button)return;
    const [key,id]=button.dataset.photo.split('-');
    switch(key){
      case 'before':compare=!compare;sync();return;
      case 'reset':ratio=0;change({...base,...PHOTO_DEFAULTS});return;
      case 'cancel':dialog.close();return;
      case 'apply':
        dialog.close();
        if(Object.keys(draft).some(k=>draft[k]!==base[k]))apply(draft);
        return;
      case 'ratio':ratio=Number(id);change(fitFrame(base,draft,frames[ratio][1]));return;
      case 'tint':change(tint(draft,id));return;
      case 'turn':
        change({...draft,turns:(draft.turns+1)%4,panX:1-draft.panY,panY:draft.panX,flipX:draft.flipY,flipY:draft.flipX});
        return;
      case 'flipX':change({...draft,flipX:!draft.flipX,panX:1-draft.panX});return;
      case 'flipY':change({...draft,flipY:!draft.flipY,panY:1-draft.panY});return;
      case 'rect':case 'oval':case 'arch':change({...draft,mask:key});return;
    }
  });
  dialog.addEventListener('input',e=>{
    const {valueAsNumber:n,dataset:{adjust:key}}=e.target;
    if(!key||!Number.isFinite(n))return;
    change(key==='zoom'?zoomImage(draft,img,n/100):{...draft,[key]:n});
  });
  dialog.addEventListener('keydown',e=>{
    e.stopPropagation();
    if(e.target!==frame)return;
    const d={ArrowLeft:[-1,0],ArrowRight:[1,0],ArrowUp:[0,-1],ArrowDown:[0,1]}[e.key];
    if(d){
      e.preventDefault();
      const f=(e.shiftKey?10:1)*draft.w/Math.max(1,frame.clientWidth);
      change(panImage(draft,img,d[0]*f,d[1]*f));
    }else if(['+','=','-'].includes(e.key)){
      e.preventDefault();
      change(zoomImage(draft,img,draft.zoom*(e.key==='-' ? .9 : 1/.9)));
    }
  });
  const point=e=>{
    const r=frame.getBoundingClientRect();
    return {x:(e.clientX-r.left)/r.width,y:(e.clientY-r.top)/r.height};
  };
  frame.addEventListener('wheel',e=>{
    e.preventDefault();
    const p=point(e);
    const step=clamp(-e.deltaY*(e.deltaMode ? .04 : .0018),-.42,.42);
    change(zoomImage(draft,img,draft.zoom*Math.exp(step),p.x,p.y));
  },{passive:false});
  const pointers=new Map();
  let start;
  const center=()=>{
    const [a,b]=pointers.values();
    return !b?a:{x:(a.x+b.x)/2,y:(a.y+b.y)/2,
      span:Math.max(1,Math.hypot((a.x-b.x)*frame.clientWidth,(a.y-b.y)*frame.clientHeight))};
  };
  const begin=()=>{
    start=pointers.size?{...center(),layer:draft}:null;
    frame.classList.toggle('dpc-drag',!!start);
  };
  frame.addEventListener('pointerdown',e=>{
    if(e.button!==0||pointers.size>=2)return;
    frame.focus({preventScroll:true});frame.setPointerCapture(e.pointerId);
    pointers.set(e.pointerId,point(e));begin();
  });
  frame.addEventListener('pointermove',e=>{
    if(!pointers.has(e.pointerId))return;
    pointers.set(e.pointerId,point(e));
    const at=center();
    let l=start.layer;
    if(start.span)l=zoomImage(l,img,l.zoom*at.span/start.span,start.x,start.y);
    change(panImage(l,img,(at.x-start.x)*l.w,(at.y-start.y)*l.h));
  });
  for(const name of ['pointerup','pointercancel','lostpointercapture'])frame.addEventListener(name,e=>{
    if(pointers.delete(e.pointerId))begin();
  });
  const observer=new ResizeObserver(queue);
  dialog.addEventListener('close',()=>{observer.disconnect();cancelAnimationFrame(tick);dialog.remove()},{once:true});
  document.body.append(dialog);dialog.showModal();
  sync();observer.observe(stage);frame.focus({preventScroll:true});
  if(supported)dialog.querySelectorAll('.dpc-presets canvas').forEach((el,i)=>{
    const l={...base,...PHOTO_DEFAULTS,w:80,h:62};
    draw(el,img,tint(l,i),80,62);
  });
}
