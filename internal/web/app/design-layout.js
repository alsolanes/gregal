import { layer, clamp, FONTS } from './design-model.js';
import { masks } from './design-symbols.js';
import { listLayers } from './design-list.js';
import { readable } from './design-inspiration.js';

// Everything below is in percentages until the final conversion to project
// pixels. Geometry supplied by a model is a proposal, never a drawing command.
const fields=['eyebrow','title','subtitle','detail'];
const aligns=['left','center','right'];
const keyFont=(key,fallback)=>Object.hasOwn(FONTS,key)?key:fallback;
const asNumber=(v,fallback)=>Number.isFinite(v)?v:fallback;

function box(v,edge){
  if(!Array.isArray(v)||v.length!==4||!v.every(Number.isFinite))return null;
  let [x,y,w,h]=v;
  if(w<=0||h<=0||x>=100||y>=100||x+w<=0||y+h<=0)return null;
  w=clamp(w,edge?12:5,100-2*edge);
  h=clamp(h,edge?3:5,100-2*edge);
  return {x:clamp(x,edge,100-w-edge),y:clamp(y,edge,100-h-edge),w,h};
}

const pixels=(b,page)=>({
  x:b.x*page.w/100,y:b.y*page.h/100,
  w:Math.max(1,b.w*page.w/100),h:Math.max(1,b.h*page.h/100),
});

function intersects(a,b,epsilon=0){
  return Math.min(a.x+a.w,b.x+b.w)-Math.max(a.x,b.x)>epsilon&&
    Math.min(a.y+a.h,b.y+b.h)-Math.max(a.y,b.y)>epsilon;
}

// For tight or slightly overlapping boxes, inset their closest edges.
// This preserves the reading order. Never squeeze a paragraph into a sliver.
function separate(a,b){
  if(!intersects(a,b,-.55))return true;
  const cut=(axis,span)=>{
    const [one,two]=a[axis]<b[axis]?[a,b]:[b,a];
    const end=one[axis]+one[span];
    const overlap=end-two[axis]+.6;
    if(overlap>Math.min(one[span],two[span])*.5)return false;
    one[span]-=overlap/2;
    two[axis]+=overlap/2;
    two[span]-=overlap/2;
    return true;
  };
  return cut('y','h')||cut('x','w');
}

function templateText(k,slot,p,rect,unit,paper){
  const title=k==='title',tag=k==='eyebrow';
  const fallback=title?p.font:'sans';
  const font=keyFont(slot.font,fallback);
  const comfortable=(title||font!=='script')?font:'sans';
  const weight=font==='impact'?500:clamp(Math.round((asNumber(slot.weight,0)||(title?800:tag?700:500))/100)*100,400,900);
  const [lo,hi]=title?[7,42]:tag?[2.3,6]:k==='subtitle'?[3.4,10]:[2.6,7];
  const size=clamp(asNumber(slot.size,0)||(title?15:tag?3:4),lo,hi)*unit/100;
  const color=p.colors[slot.color]||p.colors[1];
  return layer('text',{...rect,text:p[k],font:comfortable,weight,
    italic:slot.italic===true,align:aligns.includes(slot.align)?slot.align:p.align,
    size:clamp(size,1,4096),leading:title?1.01:1.13,fill:readable(paper,color),
    tracking:clamp(asNumber(slot.tracking,0)*.01,font==='impact'?.006:-.035,.2)});
}

// An accent may be used as a background panel if it covers the entire text
// frame. Discard partial intersections that put a stroke across the text.
function behind(mark,rect){
  return mark.shape==='rect'&&mark.x<=rect.x&&mark.y<=rect.y&&
    mark.x+mark.w>=rect.x+rect.w&&mark.y+mark.h>=rect.y+rect.h;
}

export function blueprintLayers(p,page,artwork,ornament,marks){
  const b=p.blueprint;
  if(!b)return null;
  const rects=[];
  const image=p.visual!=='type'||artwork?box(b.picture,0):null;
  if(!image&&(p.visual!=='type'||artwork))return null;
  if(image)rects.push(image);
  const slots=[];
  if(p.items?.length){
    const rect=box(b.list?.box,3);
    if(!rect||rect.h<3*p.items.length||rect.w<35||rects.some(a=>!separate(a,rect)))return null;
    rects.push(rect);
    slots.push({key:'list',slot:b.list,rect});
  }
  for(const key of fields){
    if(!p[key]?.trim())continue;
    const slot=b[key],rect=box(slot?.box,3);
    if(!rect||rects.some(a=>!separate(a,rect)))return null;
    rects.push(rect);
    slots.push({key,slot,rect});
  }
  if(!slots.length)return null;
  for(const item of slots){
    item.rect=pixels(item.rect,page);
    const {w,h}=item.rect;
    const length=item.key==='list'?p.items.join('').length:p[item.key].length;
    const minimum=Math.min(page.w,page.h)*(item.key==='title'? .043:.017);
    if(h<minimum*.78||w*h<length*.28*minimum**2)return null;
  }
  const decor=marks(b.decor,page,p.colors).filter(mark=>slots.every(({rect})=>
    !intersects(mark,rect,.01)||behind(mark,rect)));
  const layers=decor.slice();
  if(image){
    const pic=ornament(pixels(image,page));
    const mask=b.mask==='circle'?'oval':b.mask;
    if(pic[0]?.kind==='photo'&&['oval','arch',...masks].includes(mask))pic[0].mask=mask;
    layers.push(...pic);
  }
  for(const {key,slot,rect} of slots){
    const paper=decor.findLast(m=>behind(m,rect))?.fill||p.colors[0];
    if(key==='list')layers.push(...listLayers(p,rect,Math.min(page.w,page.h),slot,paper));
    else layers.push(templateText(key,slot,p,rect,Math.min(page.w,page.h),paper));
  }
  return layers;
}

// A revised template can keep any combination of the selected type, colors,
// and positioning. Content and the bitmap are kept separately in all cases.
export function preserveLayout(current,next,keep){
  if(!current)return next;
  const b={...next};
  if(keep.colors)b.colors=current.colors;
  if(keep.position){
    b.picture=current.picture;b.mask=current.mask;b.decor=current.decor;
  }
  for(const key of [...fields,'list']){
    const old=current[key],fresh=next[key];
    if(!old?.box?.length)continue;
    const slot={...(keep.font?old:fresh||old)};
    slot.box=(keep.position?old.box:fresh?.box)||old.box;
    slot.color=keep.colors?old.color:fresh?.color??old.color;
    b[key]=slot;
  }
  return b;
}

// Make an explicit single title treatment win over the model's favorite
// fallback. Leave mixed title/body instructions to the art director.
export function typeRequest({style='',brief=''}){
  if(style.trim())return style;
  const text=brief.replace(/[«“"][^»”"\n]*[»”"]/gu,'');
  return /\b(?:lletra|tipograf\p{L}*|font|typeface|letra|headline|titular)\b/iu.test(text)?text:'';
}

export function headlineStyle(blueprint,request){
  if(!blueprint?.title||!request)return blueprint;
  const text=request.toLowerCase().replace(/(?:sans[- ]|(?:sense|sin|without) )serif[ae]?s?\b|(?:de )?(?:pal sec|palo seco)\b|sense remats?\b/gu,'sans');
  const families=[
    ['sans',/\bsans\b/],['serif',/\b(?:serif[ae]?s?|amb remats?)\b/],['mono',/\bmono(?:spaced?)?\b/],
    ['impact',/\bimpact\b/],['classic',/\btimes new roman\b/],
  ].filter(([,test])=>test.test(text));
  const title={...blueprint.title};
  if(families.length===1)title.font=families[0][0];
  if(/\b(?:cursiva|italics?)\b/.test(text))title.italic=!/\b(?:sense|no|without) (?:cursiva|italics?)\b/.test(text);
  return {...blueprint,title};
}

export function visualMode(plan,mode){
  if(mode==='always')return 'image';
  if(plan?.visual==='type')return 'type';
  if(mode!=='never'&&plan?.visual==='image')return 'image';
  return 'graphic';
}

export function layoutInput(options,direction,refine=''){
  const {width,height,language,brief,style,seed,reference}=options;
  const {font,align,placement,colors,visual}=direction;
  const copy=Object.fromEntries(fields.map(k=>[k,direction[k]||'']));
  const args={width,height,language,brief,style,reference,variation:seed,font,align,placement,colors,visual,copy};
  if(direction.items?.length)args.items=direction.items;
  if(refine){
    args.refine=refine;
    if(direction.blueprint)args.current=direction.blueprint;
  }
  return args;
}
