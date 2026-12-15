import { FONTS, clamp, layer } from './design-model.js';
import { mix, readable } from './design-inspiration.js';

// Menus and line-ups keep the editable label and price/time in separate
// columns. Long lines use the same fitting algorithm as the rest of the page.
export function listLayers(p,rect,unit,slot={},paper=p.colors[0]){
  const ink=readable(paper,p.colors[slot.color]||p.colors[1]);
  const accent=readable(paper,p.colors[2]);
  const divider=mix(paper,ink,.28);
  const items=p.items.slice(0,12).map(row=>{
    const bar=row.indexOf('|');
    return bar<0?[row.trim(),'']:[row.slice(0,bar).trim(),row.slice(bar+1).trim()];
  });
  const col=Math.max(...items.map(([,v])=>v.length));
  const split=col?clamp(.17+col*.009,.22,.46):0;
  const h=rect.h/items.length,unitSize=unit*clamp(slot.size||4.4,2.8,6)/100;
  const size=Math.max(1,Math.min(h*.60,unitSize));
  const font=Object.hasOwn(FONTS,slot.font)&&slot.font!=='script'?slot.font:'sans';
  const lines=[];
  items.forEach(([label,value],i)=>{
    const y=rect.y+h*i;
    const frame={x:rect.x,y:y+h*.06,w:rect.w,h:Math.max(1,h*.88),size,leading:1.04,font,weight:600};
    if(value&&label)frame.w=Math.max(1,rect.w*(1-split-.035));
    lines.push(layer('text',{...frame,text:label||value,fill:ink}));
    if(value&&label){
      lines.push(layer('text',{...frame,x:rect.x+rect.w*(1-split),w:Math.max(1,rect.w*split),
        text:value,align:'right',fill:accent,weight:700}));
    }
    if(i<items.length-1)lines.push(layer('shape',{shape:'line',x:rect.x,y:y+h,w:rect.w,h:Math.max(1,unit*.0013),fill:divider}));
  });
  return lines;
}

// A readable fallback for missing or overlapping table frames. In landscape
// the illustration can sit beside the data. In portrait it gets a short band.
export function listLayout(p,page,picture,types){
  const {w,h}=page,unit=Math.min(w,h),m=unit*.06;
  const wide=w/h>1.3,art=p.visual!=='type';
  const cols=wide&&art?w*.33:0;
  const width=w-2*m-cols;
  const header=(p.eyebrow?.trim()||p.subtitle?.trim()) ? .26 : .2;
  const head=h*header,foot=p.detail?h*.088:0;
  const height=art&&!wide?h*(p.items.length>6?.17:.25):0;
  const layers=[];
  if(art)layers.push(...picture(wide?{x:w-cols,y:0,w:cols,h}:{x:m,y:head,w:width,h:height}));
  layers.push(...types(p,{x:m,y:m*.6,w:width,h:head-m},unit,['eyebrow','title','subtitle'],false));
  const top=head+height+m*.4;
  const rect={x:m,y:top,w:width,h:h-top-m-foot};
  layers.push(...listLayers(p,rect,unit));
  if(foot)layers.push(...types(p,{x:m,y:h-m-foot,w:width,h:foot},unit,['detail'],false));
  return layers;
}
