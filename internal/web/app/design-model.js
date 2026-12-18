import { PRINTS } from './design-prints.js';
import { masks, symbols } from './design-symbols.js';
import { asBook, pagesOf, portableDesign, readBook, sameDesign, MAX_IMAGES } from './design-pages.js';
// Documents use output pixels. CSS scale and selection are UI state only.
// The file format has no HTML, executable commands, paths or remote resources.
export const FORMATS = [
  ['poster',1080,1350,'Cartell','Poster'],
  ['square',1080,1080,'Quadrat','Square'],
  ['story',1080,1920,'Història','Story'],
  ['wide',1920,1080,'Horitzontal','Landscape'],
  ['print',2480,3508,'A4 vertical','A4 portrait'],
  ['a5',1748,2480,'A5 vertical','A5 portrait'],
  ['thumb',1280,720,'Miniatura de vídeo','Video thumbnail'],
  ['banner',1200,628,'Imatge d’enllaç','Link preview'],
  ['header',1500,500,'Capçalera','Header'],
  ['card',1050,600,'Targeta de visita','Business card'],
];
export const FONTS = {
  sans: '"IBM Plex Sans", system-ui, sans-serif',
  serif: 'Georgia, "Times New Roman", serif',
  mono: '"IBM Plex Mono", Consolas, monospace',
  display: '"Arial Black", Arial, sans-serif',
  classic: '"Times New Roman", Georgia, serif',
  impact: 'Impact, "Arial Narrow", sans-serif',
  humanist: '"Trebuchet MS", Verdana, sans-serif',
  slab: 'Rockwell, "Bookman Old Style", Georgia, serif',
  book: '"Palatino Linotype", Palatino, Georgia, serif',
  script: '"Segoe Script", "Brush Script MT", cursive',
  round: '"Arial Rounded MT Bold", "Trebuchet MS", sans-serif',
};
export const SHAPES = ['rect','circle','line','star','petals','arch','triangle','cross',...Object.keys(symbols)];
export const PHOTO_DEFAULTS = { zoom:1,panX:.5,panY:.5,radius:0,turns:0,flipX:false,flipY:false,mask:'rect',light:100,contrast:100,saturation:100,blur:0 };
export const ART = ['coast','record','citrus','garden','ribbon',...PRINTS];
export const LIMITS = { layers:80, text:2400, side:4096, file:24*1024*1024, photos:12, pixels:16e6, stroke:400, shade:200, blur:60 };
export const clamp = (n,low,high) => Math.min(high,Math.max(low,n));
export const colorCode = s => typeof s === 'string' && /^#[\da-f]{6}$/i.test(s);
const validString = (v,limit) => typeof v==='string' && v.length<=limit;
const valid = b => {if (!b) throw Error('design-format');};
const between = (v,lo,hi) => Number.isFinite(v) && v>=lo && v<=hi;
const bool = v => v===true || v===false;

export function layer(kind, values={}) {
  const base = {id:1,kind,x:0,y:0,w:300,h:180,angle:0,opacity:1,hidden:false,locked:false,fill:'#143853'};
  const settings = {
    text:{text:'',font:'sans',weight:600,italic:false,align:'left',size:80,leading:1.12,tracking:0},
    shape:{shape:'rect',radius:0},
    photo:{source:'',...PHOTO_DEFAULTS},
    art:{art:'coast',colors:[]},
  };
  return {...base,...settings[kind],...values};
}

export function newDesign(title,width=1080,height=1350,background='#fff8e6',layers=[]) {
  return {version:1,title,width,height,background,layers:layers.map((l,i)=>({...l,id:i+1}))};
}

export function readDesign(raw) {
  valid(validString(raw,LIMITS.file));
  const d=JSON.parse(raw);
  return d?.version===2?readBook(d,readPage,validImage):readPage(d);
}

const validImage=source=>validString(source,LIMITS.file)&&/^data:image\/(png|jpeg|webp);base64,[a-z0-9+/]+={0,2}$/i.test(source);
function readPage(d,sources) {
  valid(d && d.version===1 && validString(d.title,100) && colorCode(d.background));
  valid([d.width,d.height].every(n=>Number.isInteger(n) && between(n,128,LIMITS.side)) && d.width*d.height<=LIMITS.pixels);
  valid(Array.isArray(d.layers) && d.layers.length<=LIMITS.layers);
  const pictures=new Set();
  const layers=d.layers.map(v=>{
    valid(v && ['text','shape','photo','art'].includes(v.kind));
    valid([v.x,v.y].every(n=>between(n,-32768,32768))&&[v.w,v.h].every(n=>between(n,1,32768)));
    valid(between(v.angle,-360,360)&&between(v.opacity,0,1)&&bool(v.hidden)&&bool(v.locked)&&colorCode(v.fill));
    const item=layer(v.kind);
    if(v.group!==undefined){valid(Number.isInteger(v.group)&&between(v.group,1,1e6));item.group=v.group;}
    // Copy known properties only, including after a file from another device.
    for(const k of Object.keys(item)) if (Object.hasOwn(v,k)) item[k]=v[k];
    if(item.kind==='shape') valid(SHAPES.includes(item.shape));
    if(item.kind==='shape'||item.kind==='text'){
      if(v.gradient!==undefined){
        valid(v.gradient===''||colorCode(v.gradient));
        item.gradient=v.gradient;
      }
      if(v.direction!==undefined){
        valid(between(v.direction,-360,360));
        item.direction=v.direction;
      }
    }
    if(item.kind==='text'){
      for(const field of ['outline','shadow']){
        if(v[field]===undefined)continue;
        valid(between(v[field],0,.25));item[field]=v[field];
      }
      if(v.accent!==undefined){valid(colorCode(v.accent));item.accent=v.accent;}
      // A family installed on the author's computer. Where it is missing,
      // the text falls back to the built-in font kept beside it.
      if(v.face!==undefined){valid(v.face===''||faceName(v.face));item.face=v.face;}
      if(v.valign!==undefined){valid(['top','middle','bottom'].includes(v.valign));item.valign=v.valign;}
      for(const field of ['underline','caps','bullets']){
        if(v[field]===undefined)continue;
        valid(bool(v[field]));item[field]=v[field];
      }
      if(v.highlight!==undefined){valid(v.highlight===''||colorCode(v.highlight));item.highlight=v.highlight;}
      if(v.curve!==undefined){valid(between(v.curve,-1,1));item.curve=v.curve;}
    }
    if(item.kind==='shape'||item.kind==='photo'){
      valid(between(item.radius,0,32768));
      // Outline and drop shadow are optional: older files have neither.
      for(const [field,most] of [['stroke',LIMITS.stroke],['shade',LIMITS.shade]]){
        if(v[field]===undefined)continue;
        valid(between(v[field],0,most));item[field]=v[field];
      }
      if(v.strokeColor!==undefined){valid(colorCode(v.strokeColor));item.strokeColor=v.strokeColor;}
      if(v.dash!==undefined){valid(bool(v.dash));item.dash=v.dash;}
    }
    if(item.kind==='shape'&&v.hollow!==undefined){valid(bool(v.hollow));item.hollow=v.hollow;}
    if(item.kind==='shape'||item.kind==='art'){
      // Photos carry their own mirror flags among the crop settings.
      for(const field of ['flipX','flipY']){
        if(v[field]===undefined)continue;
        valid(bool(v[field]));item[field]=v[field];
      }
    }
    if(item.kind==='text'){
      valid(validString(item.text,LIMITS.text)&&typeof item.font==='string'&&Object.hasOwn(FONTS,item.font));
      valid([400,500,600,700,800,900].includes(item.weight)&&bool(item.italic)&&['left','center','right'].includes(item.align));
      valid(between(item.size,1,4096)&&between(item.leading,.65,2.4)&&between(item.tracking,-.1,.5));
    }
    if(item.kind==='art'){
      valid(ART.includes(item.art)&&Array.isArray(item.colors)&&item.colors.length===5&&item.colors.every(colorCode));
      if(PRINTS.includes(item.art)){
        valid(Number.isInteger(v.seed)&&between(v.seed,0,4294967295));
        item.seed=v.seed;
      }
    }
    if(item.kind==='photo'){
      valid(['rect','oval','arch',...masks].includes(item.mask)&&[0,1,2,3].includes(item.turns)&&bool(item.flipX)&&bool(item.flipY));
      valid(between(item.light,35,165)&&between(item.contrast,35,165)&&between(item.saturation,0,200)&&between(item.blur,0,LIMITS.blur));
      valid(between(item.zoom,1,5)&&between(item.panX,0,1)&&between(item.panY,0,1));
      if(sources){
        valid(sources.has(item.source));
        item.source=sources.get(item.source);
      }else valid(validImage(item.source));
      pictures.add(item.source);
      valid(pictures.size<=LIMITS.photos);
    }
    return item;
  });
  return newDesign(d.title,d.width,d.height,d.background,layers);
}

// Immutable snapshots share embedded image strings. Bound retained images
// across undo entries too, so replacing large photos always releases memory.
export function historyOf(doc) {
  let present=doc, group=null;
  const past=[],future=[];
  function trim(){
    const assets=new Set();
    let size=0;
    for(let i=past.length;i>=0;i--){
      const state=i===past.length?present:past[i];
      for(const page of [state,...(state.otherPages||[])]){
        for(const l of page.layers) if(l.kind==='photo'&&!assets.has(l.source)){
          size+=l.source.length;assets.add(l.source);
        }
      }
      if(size>LIMITS.file*2 || past.length-i>60) {past.splice(0,i+1);break;}
    }
  }
  return {
    get current(){return present;},
    get canUndo(){return past.length>0;},
    get canRedo(){return future.length>0;},
    peek(action){return (action==='undo'?past:future).at(-1);},
    end(){group=null;},
    view(next){
      if(!sameDesign(present,next))throw Error('design-format');
      present=next;group=null;
    },
    commit(next,gesture=null){
      if(next===present)return;
      if(gesture===null || group!==gesture)past.push(present);
      present=next;group=gesture;future.length=0;trim();
    },
    undo(){group=null;if(past.length){future.push(present);present=past.pop();}return present;},
    redo(){group=null;if(future.length){past.push(present);present=future.pop();}return present;},
  };
}

export const nextId = d => Math.max(0,...d.layers.map(l=>l.id))+1;
export function patchLayer(d,id,patch) {
  return {...d,layers:d.layers.map(l=>l.id===id?layoutLimits({...l,...patch}):l)};
}

export function changeFormat(doc,width,height) {
  if(doc.width===width && doc.height===height)return doc;
  if(doc.otherPages)return asBook(pagesOf(doc).map(p=>changeFormat(p,width,height)),doc.pageIndex);
  const sx=width/doc.width, sy=height/doc.height;
  // Scale relative to the same design grid in both directions. Repeatedly
  // switching between story, wide, square and poster must not shrink type.
  const scale=Math.min(width/1080,height/1350)/Math.min(doc.width/1080,doc.height/1350);
  const layers=doc.layers.map(l=>{
    // Full-bleed illustration and photo frames always cover the new paper.
    // Keep circles circular and type proportionate. Reflow boxes relative to
    // the same margins, including objects intentionally outside the page.
    const stretch=l.kind==='art'||l.kind==='photo'||(l.kind==='shape'&&['rect','line'].includes(l.shape));
    const w=clamp(l.w*(stretch||l.kind==='text'?sx:scale),1,32768);
    const h=clamp(l.h*(stretch?sy:scale),1,32768);
    const x=(l.x+l.w/2)*sx-w/2,y=(l.y+l.h/2)*sy-h/2;
    const updated={...l,x:clamp(x,-32768,32768),y:clamp(y,-32768,32768),w,h};
    if(l.kind==='text') updated.size=clamp(l.size*scale,1,4096);
    if(l.radius)updated.radius=clamp(l.radius*scale,0,32768);
    return updated;
  });
  return {...doc,width,height,layers};
}

export function localPoint(p,l) {
  const r=-l.angle*Math.PI/180,dx=p.x-l.x-l.w/2,dy=p.y-l.y-l.h/2;
  return {x:dx*Math.cos(r)-dy*Math.sin(r)+l.w/2, y:dx*Math.sin(r)+dy*Math.cos(r)+l.h/2};
}

// The angle that points the top of the layer at p. Near a quarter turn it
// settles there; with step (Shift) it moves in 15° increments.
export function angleTo(l,p,step=false) {
  let a=Math.round(Math.atan2(p.x-l.x-l.w/2,-(p.y-l.y-l.h/2))*180/Math.PI);
  if(step)a=Math.round(a/15)*15;
  else{const q=Math.round(a/90)*90;if(Math.abs(a-q)<=3)a=q;}
  return a===-180?180:a||0;
}

// The look of a layer without its content, place or size: what "copy style"
// carries from one element to another.
const LOOK={
  all:['fill','opacity'],
  ink:['gradient','direction'],
  frame:['stroke','strokeColor','dash','shade','radius'],
  text:['font','weight','italic','align','size','leading','tracking','outline','shadow','accent','underline','caps','highlight','curve','valign','bullets','face'],
};
const lookFields=kind=>[...LOOK.all,...(kind==='text'||kind==='shape'?LOOK.ink:[]),
  ...(kind==='shape'||kind==='photo'?LOOK.frame:[]),...(kind==='shape'?['hollow']:[]),...(kind==='text'?LOOK.text:[])];
export function styleOf(l) {
  const look={kind:l.kind};
  for(const k of lookFields(l.kind))if(l[k]!==undefined)look[k]=l[k];
  return look;
}
// Only what the target can show: a text style gives a shape its colour and
// gradient, never a font. Photos and illustrations keep their own colours.
export function withStyle(l,look) {
  const mine=new Set(lookFields(l.kind)),theirs=lookFields(look.kind),next={...l};
  for(const k of theirs){
    if(!mine.has(k)||(k==='fill'&&(l.kind==='photo'||l.kind==='art')))continue;
    if(look[k]===undefined)delete next[k];else next[k]=look[k];
  }
  return next;
}

// Groups: layers that share a number are selected and moved together.
export const groupOf=(doc,l)=>l?.group?doc.layers.filter(i=>i.group===l.group):[];
const nextGroup=doc=>1+Math.max(0,...doc.layers.map(l=>l.group||0));
export function grouped(doc,ids) {
  const group=nextGroup(doc);
  return {...doc,layers:doc.layers.map(l=>ids.has(l.id)?{...l,group}:l)};
}
export function ungrouped(doc,ids) {
  const groups=new Set(doc.layers.filter(l=>ids.has(l.id)&&l.group).map(l=>l.group));
  return {...doc,layers:doc.layers.map(l=>{
    if(!groups.has(l.group))return l;
    const {group,...rest}=l;return rest;
  })};
}
// Copies keep their grouping among themselves without joining the originals.
export function regrouped(doc,copies) {
  let group=nextGroup(doc);
  const fresh=new Map();
  return copies.map(l=>{
    if(!l.group)return l;
    if(!fresh.has(l.group))fresh.set(l.group,group++);
    return {...l,group:fresh.get(l.group)};
  });
}

export function hitLayer(doc,p) {
  for(let i=doc.layers.length-1;i>=0;i--){
    const l=doc.layers[i];
    if(l.hidden||l.locked)continue;
    const {x,y}=localPoint(p,l);
    if(x<0||x>l.w||y<0||y>l.h)continue;
    if(l.shape==='circle'&&((x/l.w-.5)**2+(y/l.h-.5)**2)>.25)continue;
    return l;
  }
  return null;
}

// Preserve the opposite corner when resizing a rotated object.
export function resizeLayer(l,dx,dy,hx,hy,proportional) {
  const a=l.angle*Math.PI/180,c=Math.cos(a),s=Math.sin(a);
  let w=clamp(l.w+hx*(dx*c+dy*s),6,32768);
  let h=clamp(l.h+hy*(dy*c-dx*s),6,32768);
  if(proportional && Math.max(l.w,l.h)/Math.min(l.w,l.h)<32768/6){
    const ratio=clamp(Math.max(w/l.w,h/l.h),6/Math.min(l.w,l.h),32768/Math.max(l.w,l.h));
    w=l.w*ratio;h=l.h*ratio;
  }
  const u=hx*(w-l.w)/2,v=hy*(h-l.h)/2;
  const patch={w,h,x:l.x+(l.w-w)/2+u*c-v*s,y:l.y+(l.h-h)/2+u*s+v*c};
  if(l.kind==='text'&&proportional)patch.size=clamp(l.size*w/l.w,1,4096);
  return patch;
}

// The page centre and edges win. After them, the nearest edge or centre of
// another element (marks) that lines up with this one's edge or centre.
export function snapped(value,size,page,tolerance,marks=[]) {
  for(const [at,guide] of [[(page-size)/2,page/2],[0,0],[page-size,page]]) {
    if(Math.abs(value-at)<=tolerance)return [at,guide];
  }
  let best=null,gap=tolerance;
  for(const mark of marks)for(const part of [0,size/2,size]){
    const d=Math.abs(value+part-mark);
    if(d<=gap&&(best===null||d<gap)){gap=d;best=[mark-part,mark];}
  }
  if(best)return best;
  return [clamp(value,Math.min(16,size)-size,page-Math.min(16,size)),null];
}

export function recolor(doc,palette) {
  const art=doc.layers.find(l=>l.kind==='art');
  if(!art)return doc;
  const [background,...colors]=palette;
  const replacements=new Map([doc.background,...art.colors].map((v,i)=>[v,palette[i]]));
  return {...doc,background,layers:doc.layers.map(l=>{
    if(l===art)return {...l,colors};
    if(l.locked||!replacements.has(l.fill))return l;
    return {...l,fill:replacements.get(l.fill)};
  })};
}

// Pure transforms must always leave a project that can be read back.
function layoutLimits(l) {
  return {...l,x:clamp(l.x,-32768,32768),y:clamp(l.y,-32768,32768),
    w:clamp(l.w,1,32768),h:clamp(l.h,1,32768)};
}
export function addLayer(doc,item) {
  if(doc.layers.length>=LIMITS.layers)throw Error('layer-limit');
  return {...doc,layers:[...doc.layers,layoutLimits({...item,id:nextId(doc)})]};
}
export function moveInStack(doc,id,dir){
  const layers=doc.layers.slice(),i=layers.findIndex(l=>l.id===id);
  if(i<0||layers[i].locked||!layers[i+dir])return doc;
  [layers[i],layers[i+dir]]=[layers[i+dir],layers[i]];
  return {...doc,layers};
}
// Al davant de tot o al fons de tot, d'un sol gest.
export function moveToEdge(doc,id,front){
  const i=doc.layers.findIndex(l=>l.id===id);
  if(i<0||doc.layers[i].locked||i===(front?doc.layers.length-1:0))return doc;
  const rest=doc.layers.filter((_,k)=>k!==i);
  return {...doc,layers:front?[...rest,doc.layers[i]]:[doc.layers[i],...rest]};
}
// Put a photo over the template illustration, under editable text and shapes.
// Keep the original art in the stack so the change is reversible at any time.
export function backgroundPhoto(doc,id){
  const photo=doc.layers.find(l=>l.id===id&&l.kind==='photo'&&!l.locked);
  if(!photo)return doc;
  const layers=doc.layers.filter(l=>l!==photo);
  let index=0;
  while(index<layers.length&&layers[index].kind==='art')index++;
  layers.splice(index,0,{...photo,x:0,y:0,w:doc.width,h:doc.height,angle:0,radius:0,mask:'rect',hidden:false});
  return {...doc,layers};
}

export function projectFile(doc){
  const content=JSON.stringify(portableDesign(doc));
  if(content.length>LIMITS.file)throw Error('file-limit');
  const data=new Blob([content],{type:'application/json'});
  if(data.size>LIMITS.file)throw Error('file-limit');
  return data;
}
export function assetBudget(doc) {
  if(doc.otherPages){
    const all=new Set();
    let size=0;
    for(const page of pagesOf(doc)){
      const images=new Set(page.layers.filter(l=>l.kind==='photo').map(l=>l.source));
      if(images.size>LIMITS.photos)throw Error('file-limit');
      for(const src of images)if(!all.has(src)){all.add(src);size+=src.length;}
    }
    if(all.size>MAX_IMAGES||size>LIMITS.file-1536*1024)throw Error('file-limit');
    return;
  }
  const pictures=new Set();
  let total=0;
  for(const l of doc.layers){
    if(l.kind==='photo'){pictures.add(l.source);total+=l.source.length;}
  }
  // Reserve room for all text and metadata; even duplicate sources are
  // serialized separately by version 1 of the editable file.
  if(pictures.size>LIMITS.photos||total>LIMITS.file-1536*1024)throw Error('file-limit');
}

export const faceName=name=>typeof name==='string'&&/^[\p{L}\p{N}][\p{L}\p{N} ._-]{0,63}$/u.test(name);
