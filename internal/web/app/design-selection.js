  import { LIMITS, assetBudget, clamp, nextId, regrouped, resizeLayer } from './design-model.js';

  // Alignment is visual. A rotated rectangular frame no longer has the same
  // left edge, height or width as its unrotated inspector coordinates.
  export function bounds(l){
    if(!l.angle)return {x:l.x,y:l.y,w:l.w,h:l.h};
    const a=l.angle*Math.PI/180,c=Math.abs(Math.cos(a)),s=Math.abs(Math.sin(a));
    const w=l.w*c+l.h*s,h=l.w*s+l.h*c;
    return {x:l.x+(l.w-w)/2,y:l.y+(l.h-h)/2,w,h};
  }
  // Where the other visible elements start, centre and end on one axis.
  export function marks(doc,moving,horizontal){
    const out=new Set();
    for(const l of doc.layers){
      if(l.hidden||moving.has(l.id))continue;
      const b=bounds(l),from=horizontal?b.x:b.y,size=horizontal?b.w:b.h;
      // An element that covers the whole paper would only repeat the page's own guides.
      if(size>=(horizontal?doc.width:doc.height))continue;
      out.add(from).add(from+size/2).add(from+size);
    }
    return [...out];
  }
  export function boxOf(layers){
    let x=Infinity,y=Infinity,x2=-Infinity,y2=-Infinity;
    for(const l of layers){
      const b=bounds(l);
      x=Math.min(x,b.x);y=Math.min(y,b.y);x2=Math.max(x2,b.x+b.w);y2=Math.max(y2,b.y+b.h);
    }
    return layers.length?{x,y,w:x2-x,h:y2-y,angle:0}:null;
  }
  export function inMarquee(doc,from,to){
    const x=Math.min(from.x,to.x),y=Math.min(from.y,to.y),right=Math.max(from.x,to.x),bottom=Math.max(from.y,to.y);
    return doc.layers.filter(l=>{
      if(l.hidden||l.locked)return false;
      const b=bounds(l);
      return b.x>=x&&b.y>=y&&b.x+b.w<=right&&b.y+b.h<=bottom;
    }).map(l=>l.id);
  }
  export function pickedLayers(doc,ids){
    return doc.layers.filter(l=>ids.has(l.id)&&!l.locked&&!l.hidden);
  }
  function transform(doc,changes){
    return changes.size?{...doc,layers:doc.layers.map(l=>changes.get(l.id)||l)}:doc;
  }
  const position=(l,x,y)=>({...l,x:clamp(x,-32768,32768),y:clamp(y,-32768,32768)});
  export function translate(doc,ids,dx,dy){
    const items=pickedLayers(doc,ids),patch=new Map();
    // Bound the translation once. Clipping each member independently would
    // flatten the internal spacing at the document's coordinate limits.
    for(const l of items){
      dx=clamp(dx,-32768-l.x,32768-l.x);
      dy=clamp(dy,-32768-l.y,32768-l.y);
    }
    if(!dx&&!dy)return doc;
    for(const l of items)patch.set(l.id,position(l,l.x+dx,l.y+dy));
    return transform(doc,patch);
  }
  export function scaleSelection(doc,ids,dx,dy,hx,hy){
    const items=pickedLayers(doc,ids),box=boxOf(items);
    if(!box)return doc;
    const corner=resizeLayer(box,dx,dy,hx,hy,true);
    const x=box.x+(hx<0?box.w:0),y=box.y+(hy<0?box.h:0);
    let factor=corner.w/box.w;
    for(const l of items){
      factor=clamp(factor,1/Math.min(l.w,l.h),32768/Math.max(l.w,l.h));
      if(l.kind==='text')factor=clamp(factor,1/l.size,4096/l.size);
      for(const [start,anchor] of [[l.x,x],[l.y,y]]){
        const delta=start-anchor;
        if(!delta)continue;
        const lo=(-32768-anchor)/delta,hi=(32768-anchor)/delta;
        factor=clamp(factor,Math.min(lo,hi),Math.max(lo,hi));
      }
    }
    if(Math.abs(factor-1)<1e-10)return doc;
    const patch=new Map();
    for(const l of items){
      const item=position(l,x+(l.x-x)*factor,y+(l.y-y)*factor);
      item.w=clamp(l.w*factor,1,32768);
      item.h=clamp(l.h*factor,1,32768);
      if(l.kind==='text')item.size=clamp(l.size*factor,1,4096);
      if(l.radius)item.radius=clamp(l.radius*factor,0,32768);
      patch.set(l.id,item);
    }
    return transform(doc,patch);
  }
  export function arrange(doc,ids,key){
    const items=pickedLayers(doc,ids),box=boxOf(items);
    if(!box||items.length<2)return doc;
    if(key==='pageX')return translate(doc,ids,(doc.width-box.w)/2-box.x,0);
    if(key==='pageY')return translate(doc,ids,0,(doc.height-box.h)/2-box.y);
    const patch=new Map();
    if(key==='spaceX'||key==='spaceY'){
      if(items.length<3)return doc;
      const horiz=key==='spaceX',start=horiz?'x':'y',size=horiz?'w':'h';
      const order=items.map(l=>({l,b:bounds(l)})).sort((a,b)=>a.b[start]-b.b[start]);
      const gap=(box[size]-order.reduce((n,{b})=>n+b[size],0))/(order.length-1);
      let at=box[start];
      for(const {l,b} of order){
        const delta=at-b[start];
        if(Math.abs(delta)>1e-8)patch.set(l.id,position(l,l.x+(horiz?delta:0),l.y+(horiz?0:delta)));
        at+=b[size]+gap;
      }
    }else{
      const info={left:['x','w',0],center:['x','w',.5],right:['x','w',1],top:['y','h',0],middle:['y','h',.5],bottom:['y','h',1]}[key];
      if(!Array.isArray(info))return doc;
      const [axis,size,fraction]=info;
      for(const l of items){
        const b=bounds(l),delta=box[axis]-b[axis]+(box[size]-b[size])*fraction;
        if(Math.abs(delta)>1e-8)patch.set(l.id,position(l,l.x+(axis==='x'?delta:0),l.y+(axis==='y'?delta:0)));
      }
    }
    return transform(doc,patch);
  }
  // Copies that sit exactly on their originals, for dragging a copy away.
  export function cloneInPlace(doc,items){
    if(items.length+doc.layers.length>LIMITS.layers)throw Error('layer-limit');
    let id=nextId(doc);
    const copies=regrouped(doc,items.map(l=>({...l,id:id++})));
    const next={...doc,layers:doc.layers.concat(copies)};
    assetBudget(next);
    return {doc:next,copies};
  }
  export function stackChange(doc,ids,key){
    const items=pickedLayers(doc,ids);
    if(!items.length)return {doc,ids};
    const chosen=new Set(items.map(l=>l.id));
    if(key==='delete')return {doc:{...doc,layers:doc.layers.filter(l=>!chosen.has(l.id))},ids:new Set()};
    if(key==='duplicate'){
      if(items.length+doc.layers.length>LIMITS.layers)throw Error('layer-limit');
      let id=nextId(doc);
      const box=boxOf(items);
      const dx=box.x+26+box.w>doc.width&&box.x>=26?-26:26;
      const dy=box.y+26+box.h>doc.height&&box.y>=26?-26:26;
      const copies=regrouped(doc,items.map(l=>({...position(l,l.x+dx,l.y+dy),id:id++})));
      const next={...doc,layers:doc.layers.concat(copies)};
      assetBudget(next);
      return {doc:next,ids:new Set(copies.map(l=>l.id))};
    }
    if(key!=='up'&&key!=='down')return {doc,ids};
    const layers=doc.layers.slice(),step=key==='up'?1:-1;
    let changed=false;
    for(let i=step===1?layers.length-2:1;i>=0&&i<layers.length;i-=step){
      if(!chosen.has(layers[i].id)||chosen.has(layers[i+step].id))continue;
      [layers[i],layers[i+step]]=[layers[i+step],layers[i]];
      changed=true;
    }
    return {doc:changed?{...doc,layers}:doc,ids};
  }
