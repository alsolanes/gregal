import { clamp, layer, newDesign, SHAPES } from './design-model.js';
import { seeded } from './design-prints.js';
import { directions } from './design-directions.js';
import { readable } from './design-inspiration.js';
import { blueprintLayers } from './design-layout.js';
import { listLayout } from './design-list.js';

export const randomSeed=()=>crypto.getRandomValues(new Uint32Array(1))[0];
const box=(x,y,w,h)=>({x,y,w:Math.max(1,w),h:Math.max(1,h)});
const inset=(rect,x,y=x)=>box(rect.x+x,rect.y+y,rect.w-2*x,rect.h-2*y);
const block=(rect,fill,props)=>layer('shape',{...rect,fill,...props});

// Model geometry describes simple primitives in the illustration area only.
// No arbitrary canvas commands, CSS, HTML, paths or model URLs are evaluated.
export function markLayers(marks,frame,colors){
  if(!Array.isArray(marks))return [];
  const objects=[];
  for(const entry of marks.slice(0,16)){
    if(typeof entry!=='string')continue;
    const [shape,...tokens]=entry.trim().split(/\s+/);
    if(!SHAPES.includes(shape)||tokens.length!==5||tokens.some(v=>!/^\d{1,3}(?:\.\d{1,3})?$/.test(v)))continue;
    let [x,y,w,h,i]=tokens.map(Number);
    // Some models write the end point of a rule instead of its thickness.
    if(shape==='line'&&Math.min(w,h)>5){
      if(y===h&&w>x){w-=x;h=.55;}
      else if(x===w&&h>y){h-=y;w=.55;}
      else if(w>=h)h=.55;
      else w=.55;
    }
    if(!w||!h||x+w>100||y+h>100||!Number.isInteger(i)||i>4)continue;
    const rect=box(frame.x+x*frame.w/100,frame.y+y*frame.h/100,w*frame.w/100,h*frame.h/100);
    objects.push(block(rect,colors[i],{shape}));
  }
  return objects;
}

function ornament(frame,p,r,artwork,fit){
  const marks=markLayers(p.marks,frame,p.colors);
  if(artwork){
    if(fit&&p.placement!=='cover'){
      const scale=Math.min(frame.w/artwork.w,frame.h/artwork.h);
      frame=inset(frame,(frame.w-artwork.w*scale)/2,(frame.h-artwork.h*scale)/2);
    }
    return [layer('photo',{...frame,source:artwork.source})];
  }
  if(marks.length>=3&&marks.some(m=>m.fill!==p.colors[0]&&m.w*m.h>frame.w*frame.h*.02))return marks;
  return [layer('art',{...frame,art:p.motif,seed:Math.floor(r()*4294967296),colors:p.colors.slice()})];
}

// Let a multiline heading claim more space than a short one. These are native
// editable text frames. The same font fitting code runs in preview and export.
function types(p,rect,unit,fields,rule){
  const [paper,ink,accent]=p.colors;
  const {font,align}=p;
  const serif=['serif','classic','book','slab','script'].includes(font);
  const items=fields.filter(k=>p[k]?.trim());
  if(!items.length)return [];
  const out=[],gap=Math.min(rect.h*.047,unit*.024);
  const height=rect.h-gap*(items.length-1);
  const weights={
    eyebrow:.048,title:clamp(.19+p.title.length*.003,.22,.46),
    subtitle:clamp(.062+(p.subtitle?.length||0)*.001,.07,.155),
    detail:clamp(.051+(p.detail?.length||0)*.001,.065,.2),
  };
  const total=items.reduce((sum,k)=>sum+weights[k],0);
  const content=Math.min(height,unit*total*(rect.w<.65*unit?1.9:1.55));
  let y=rect.y+(height-content)/2;
  for(const k of items){
    const h=content*weights[k]/total;
    const data={
      title:{font,italic:p.titleItalic===true,weight:serif||font==='impact'?500:font==='mono'?700:900,size:Math.min(unit*.205,h),
        tracking:font==='impact'?.006:font==='mono'?-.035:-.029,leading:1},
      eyebrow:{font:'sans',weight:700,size:unit*.029,tracking:.13,fill:readable(paper,accent)},
      subtitle:{font:serif?'serif':'sans',italic:serif,weight:serif?400:600,size:unit*.053,leading:1.09},
      detail:{font:font==='mono'?'mono':'sans',weight:500,size:unit*.035,leading:1.16},
    }[k];
    const text=k==='eyebrow'?p[k].toLocaleUpperCase():p[k];
    out.push(layer('text',{...box(rect.x,y,rect.w,h),text,align,fill:ink,...data,size:Math.max(1,data.size)}));
    if(k==='title'&&rule&&items.at(-1)!=='title'&&gap>=3){
      const w=rect.w*(align==='center'?.15:1);
      const x=rect.x+(align==='center'?(rect.w-w)/2:0);
      out.push(block(box(x,y+h+gap/2,w,unit*.002),ink,{shape:'line'}));
    }
    y+=h+gap;
  }
  return out;
}

function doubleSpread(p,page,unit,margin){
  const {w,h}=page;
  const hasFooter=p.detail||p.subtitle;
  const top=Math.max(h*.215,Math.min(unit*(p.title.length>20?.43:.34),h*.38));
  const bottom=hasFooter?Math.min(h*.255,unit*((p.detail&&p.subtitle)?.23:.15)):0;
  const frame=box(0,top,w,h-top-bottom);
  const head=types(p,inset(box(0,0,w,top),margin,margin*.64),unit,['eyebrow','title'],false);
  const foot=types(p,inset(box(0,h-bottom,w,bottom),margin,margin*.52),unit,['subtitle','detail'],false);
  return {frame,type:[...head,...foot]};
}

function layout(p,page,r,artwork,fit){
  const {w,h}=page,unit=Math.min(w,h),wide=w/h>1.3;
  const {placement,colors,density}=p;
  const margin=unit*(density==='quiet'?.078:.045+r()*.02);
  const all=['eyebrow','title','subtitle','detail'];
  if(p.items?.length)return listLayout(p,page,frame=>ornament(frame,p,r,artwork,false),types);
  if(p.visual==='type'&&!artwork){
    const text=inset(page,margin*1.6);
    return types(p,text,unit*1.4,all,false);
  }
  const side=placement==='left'||placement==='right';
  const frameRatio=clamp(.50+r()*.12+(density==='dense'?.05:0)-(p.title.length>32?.09:0),.38,.67);
  let frame,copy,type=[];
  if(placement==='center'&&!wide){
    ({frame,type}=doubleSpread(p,page,unit,margin));
  }else if(placement==='cover'){
    frame=page;
    const wPanel=wide?w*(.38+r()*.1):w-margin*2;
    const hPanel=wide?h-margin*2:h*(.32+r()*.14);
    const x=p.align==='right'?w-margin-wPanel:margin;
    const y=wide||r()>.5?margin:h-margin-hPanel;
    const panel=box(x,y,wPanel,hPanel);
    type.push(block(panel,colors[0]));
    copy=inset(panel,margin*.78);
  }else if(wide&&!side){
    const top=placement==='top';
    const sh=h*.58,y=top?sh:0;
    frame=box(0,top?0:h-sh,w,sh);
    const split=p.subtitle||p.detail?w*.6:w;
    const header=box(0,y,split,h-sh),aside=box(split,y,w-split,h-sh);
    type.push(...types(p,inset(header,margin),unit,['eyebrow','title'],false));
    if(split<w)type.push(...types(p,inset(aside,margin),unit,['subtitle','detail'],false));
  }else if(side){
    const left=placement==='left',sw=w*(wide?frameRatio:frameRatio*.82);
    frame=box(left?0:w-sw,0,sw,h);
    copy=inset(box(left?sw:0,0,w-sw,h),margin*.82,margin);
    if(h>w*1.1){
      const size=Math.min(copy.w*.28,unit*.085);
      const x=copy.x+(p.align==='left'?0:p.align==='right'?copy.w-size:(copy.w-size)/2);
      type.push(block(box(x,margin,size,size),colors[2],{shape:r()>.5?'star':'circle'}));
      copy=inset(copy,0,size*1.2);
    }
  }else{
    const top=placement==='top';
    const sh=h*frameRatio;
    frame=box(0,top?0:h-sh,w,sh);
    copy=inset(box(0,top?sh:0,w,h-sh),margin,margin*.73);
  }
  if(placement!=='cover'&&(density==='quiet'||r()<.36))frame=inset(frame,margin*.8);
  if(copy)type.push(...types(p,copy,unit,all,r()>.56));
  return [...ornament(frame,p,r,artwork,fit),...type];
}

// Each alternative is a complete family. Keep type and inks stable while
// changing the illustration and layout to suit each page of the narrative.
function following(direction,i,r,page,copy){
  const wide=page.w>page.h*1.3;
  const alternate=wide?['right','left']:['top','bottom','center'];
  const p={...direction,...copy,items:undefined,marks:undefined,placement:alternate[i%alternate.length]};
  const layers=layout(p,page,r,null,false);
  return newDesign(p.title.slice(0,100),page.w,page.h,p.colors[0],layers);
}

export function createSeries(options){
  const {width,height,seed,artwork}=options;
  const r=seeded(seed),page=box(0,0,width,height);
  return directions(options,r).map((direction,i)=>{
    // Keep one full-page illustration alongside the model's framed layouts.
    if(options.surprise&&artwork&&i===0&&!direction.items?.length){
      direction={...direction,placement:'cover',blueprint:null};
    }
    const title=direction.title.replace(/\s+/g,' ').slice(0,100);
    const recipe=blueprintLayers(direction,page,artwork,
      frame=>ornament(frame,direction,r,artwork,false),markLayers);
    const layers=recipe||layout(direction,page,r,artwork,i===0||i===2);
    const doc=newDesign(title,width,height,direction.colors[0],layers);
    const sequence=direction.following||[];
    const more=sequence.map((copy,k)=>following(direction,k+i,r,page,copy));
    return {direction,directed:!!recipe,doc,pages:[doc,...more]};
  });
}
