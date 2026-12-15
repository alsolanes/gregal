import { LIMITS } from './design-model.js';

export const hex = channels => '#'+channels.map(n=>Math.round(n).toString(16).padStart(2,'0')).join('');
const rgb = ink => [1,3,5].map(i=>parseInt(ink.slice(i,i+2),16));
export function mix(a,b,f){
  const to=rgb(b);
  return hex(rgb(a).map((v,i)=>v+(to[i]-v)*f));
}
const luminance = ink => rgb(ink).reduce((sum,v,i)=>{
  const n=v/255;
  return sum+[.2126,.7152,.0722][i]*(n<=.04045?n/12.92:((n+.055)/1.055)**2.4);
},.05);
export function contrast(a,b){
  const d=luminance(a)/luminance(b);
  return Math.max(d,1/d);
}
export function readable(paper,ink){
  if(contrast(paper,ink)>=4.5)return ink;
  const target=luminance(paper)>.229?'#000000':'#ffffff';
  for(let i=1;i<=10;i++){
    const adjusted=mix(ink,target,i/10);
    if(contrast(paper,adjusted)>=4.5)return adjusted;
  }
  return target;
}

// Sample visual properties only. A reference never becomes a project layer
// or a model input. Edge colors generally describe the page better than the
// most common interior color (often a large patch of the illustration).
const distance = (a,b) => Math.hypot(a[0]-b[0],a[1]-b[1],a[2]-b[2]);
function groupsOf(pixels){
  const bins=new Map();
  for(const p of pixels){
    const [r,g,b]=p.color,key=(r>>4)*256+(g>>4)*16+(b>>4);
    if(!bins.has(key))bins.set(key,{color:[0,0,0],count:0,edge:0});
    const group=bins.get(key);
    group.count++;
    if(p.edge)group.edge++;
    group.color=group.color.map((v,i)=>v+(p.color[i]-v)/group.count);
  }
  const groups=[];
  for(const bin of [...bins.values()].sort((a,b)=>b.count-a.count)){
    const near=groups.find(g=>distance(bin.color,g.color)<47);
    if(!near){groups.push(bin);continue;}
    near.count+=bin.count;near.edge+=bin.edge;
    near.color=near.color.map((v,i)=>v+(bin.color[i]-v)*bin.count/near.count);
  }
  return groups;
}

function palette(groups){
  const [base,...other]=groups.sort((a,b)=>b.edge*4+b.count-a.edge*4-a.count);
  const bg=hex(base.color),paperInk=readable(bg,bg);
  const weight = g => distance(g.color,base.color)*Math.pow(g.count,.19);
  other.sort((a,b)=>weight(b)-weight(a));
  const inks=other.map(g=>hex(g.color));
  const ink=inks.find(c=>contrast(bg,c)>=4.5)||paperInk;
  const accents=inks.filter(c=>c!==ink);
  const a=accents[0]||mix(bg,ink,.68);
  return [bg,ink,a,accents[1]||mix(a,ink,.5),accents[2]||mix(a,bg,.55)];
}

export function sampleReference(data,width,height){
  const pixels=[];
  for(let y=0;y<height;y++)for(let x=0;x<width;x++){
    const i=4*(y*width+x),alpha=data[i+3]/255;
    const color=[0,1,2].map(j=>Math.round(255+(data[i+j]-255)*alpha));
    const u=(x+.5)/width,v=(y+.5)/height;
    pixels.push({u,v,color,edge:Math.min(u,v,1-u,1-v)<.06});
  }
  const colors=palette(groupsOf(pixels)),base=rgb(colors[0]);
  let dx=0,dy=0,mass=0,texture=0;
  for(const [i,p] of pixels.entries()){
    const across=i%width?distance(p.color,pixels[i-1].color):0;
    const down=i>=width?distance(p.color,pixels[i-width].color):0;
    const grain=(across+down)/2;
    const weight=Math.max(0,distance(p.color,base)-25)+grain;
    mass+=weight;dx+=(p.u-.5)*weight;dy+=(p.v-.5)*weight;
    texture+=grain;
  }
  dx/=mass||1;dy/=mass||1;texture/=pixels.length;
  const offset=Math.max(Math.abs(dx),Math.abs(dy));
  let placement=mass/pixels.length>140?'cover':'center';
  if(offset>.074)placement=Math.abs(dx)>Math.abs(dy)?(dx<0?'left':'right'):(dy<0?'top':'bottom');
  const density=texture>45?'dense':texture<13?'quiet':'balanced';
  return {colors,placement,density};
}

export async function inspectReference(blob){
  if(!['image/jpeg','image/webp','image/png','image/gif'].includes(blob.type)||blob.size>LIMITS.file)throw Error('photo-size');
  const bitmap=await createImageBitmap(blob);
  try{
    if(!bitmap.width||!bitmap.height||bitmap.width*bitmap.height>LIMITS.pixels)throw Error('photo-size');
    const canvas=document.createElement('canvas');
    const scale=Math.min(1,60/Math.max(bitmap.width,bitmap.height));
    const w=canvas.width=Math.max(8,Math.round(bitmap.width*scale));
    const h=canvas.height=Math.max(8,Math.round(bitmap.height*scale));
    const c=canvas.getContext('2d',{willReadFrequently:true});
    c.imageSmoothingQuality='high';
    c.drawImage(bitmap,0,0,w,h);
    return sampleReference(c.getImageData(0,0,w,h).data,w,h);
  }finally{bitmap.close();}
}
