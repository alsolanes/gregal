import { clamp, FONTS, LIMITS } from './design-model.js';
import { symbols, symbolPath } from './design-symbols.js';
import { drawPicture, framePath } from './design-photo.js';
import { illustration } from './design-art.js';

function setType(c,l,size){
  c.font=`${l.italic?'italic ':''}${l.weight} ${size}px ${l.face?`"${l.face}", `:''}${FONTS[l.font]}`;
  if('letterSpacing' in c)c.letterSpacing=(size*l.tracking)+'px';
}

// Preserve explicit line breaks. Short headlines fit on one line. Longer
// paragraphs wrap before reducing the type size to fit the frame.
export function textLayout(c,l){
  const paragraphs=(l.caps?l.text.toUpperCase():l.text).split('\n').map(p=>l.bullets&&p.trim()?'• '+p:p);
  const factor=l.leading;
  function fit(size){
    setType(c,l,size);
    const lines=[];
    let widest=1;
    const push=(line,w)=>{lines.push(line);widest=Math.max(widest,w);};
    for(const text of paragraphs){
      const width=c.measureText(text).width;
      if(width<l.w*1.25 || l.h<size*factor*1.65){push(text,width);continue;}
      let line='',total=0;
      const space=c.measureText(' ').width;
      for(const token of text.split(' ')){
        const part=c.measureText(token).width;
        if(line && total+space+part>l.w){push(line,total);line='';total=0;}
        if(line){line+=' ';total+=space;}
        line+=token;total+=part;
      }
      push(line,total);
    }
    const ratio=Math.min(1,l.w/widest,l.h/((Math.max(1,lines.length)-1)*factor*size+size));
    return {lines,ratio};
  }
  let size=l.size,result=fit(size);
  for(let i=0;i<4 && result.ratio<.999;i++){
    size=Math.max(.25,size*result.ratio);
    result=fit(size);
  }
  return {lines:result.lines,size,factor};
}

function layerInk(c,l){
  if(!l.gradient)return l.fill;
  const radians=(l.direction??30)*Math.PI/180;
  const x=Math.cos(radians),y=Math.sin(radians);
  const reach=(Math.abs(x)*l.w+Math.abs(y)*l.h)*.5;
  const result=c.createLinearGradient(l.w/2-x*reach,l.h/2-y*reach,l.w/2+x*reach,l.h/2+y*reach);
  result.addColorStop(0,l.fill);result.addColorStop(1,l.gradient);
  return result;
}

// Text on an arc: one line, each letter turned to follow the circle. A
// positive curve arches upwards. The size shrinks until the arc fits the frame.
const arcWords=l=>(l.caps?l.text.toUpperCase():l.text).replace(/\s+/g,' ').trim();
function arcMeasure(c,l,size){
  const turn=Math.abs(l.curve)*Math.PI*1.7;
  setType(c,l,size);
  const widths=[...arcWords(l)].map(ch=>c.measureText(ch).width);
  const total=Math.max(1,widths.reduce((a,b)=>a+b,0)),radius=total/turn;
  const sag=radius*(1-Math.cos(Math.min(turn,2*Math.PI)/2));
  return {widths,total,radius,sag,wide:(turn<Math.PI?2*radius*Math.sin(turn/2):2*radius)+size,tall:sag+size*1.25};
}
// The frame the arc needs at the layer's own type size, so bending a line
// can widen its box instead of shrinking the letters.
export function arcFrame(c,l){
  const {wide,tall}=arcMeasure(c,l,l.size);
  return {w:wide,h:tall};
}
function arcText(c,l){
  const text=arcWords(l),up=l.curve>0;
  let size=l.size,widths,total,radius,sag;
  for(let i=0;i<4;i++){
    let wide,tall;
    ({widths,total,radius,sag,wide,tall}=arcMeasure(c,l,size));
    const ratio=Math.min(1,l.w/wide,l.h/tall);
    if(ratio>.999)break;
    size=Math.max(.25,size*ratio);
  }
  ({widths,total,radius,sag}=arcMeasure(c,l,size));
  const cy=up?l.h/2+radius-sag/2:l.h/2-radius+sag/2;
  const ink=layerInk(c,l),offset=size*(l.shadow||0);
  c.textAlign='center';c.textBaseline='middle';c.lineJoin='round';
  c.lineWidth=Math.max(.01,2*size*(l.outline||0));c.strokeStyle=l.accent||'#16344f';
  let at=-total/2;
  for(const [i,ch] of [...text].entries()){
    const a=(at+widths[i]/2)/radius;at+=widths[i];
    c.save();
    c.translate(l.w/2+radius*Math.sin(a),up?cy-radius*Math.cos(a):cy+radius*Math.cos(a));
    c.rotate(up?a:-a);
    if(offset){c.fillStyle=c.strokeStyle;c.fillText(ch,offset,offset);}
    if(l.outline)c.strokeText(ch,0,0);
    c.fillStyle=ink;c.fillText(ch,0,0);
    c.restore();
  }
  return size;
}

function typeset(c,l){
  if(l.curve&&l.text.trim())return arcText(c,l);
  const {lines,size,factor}=textLayout(c,l);
  const ink=layerInk(c,l);c.textAlign=l.align;c.textBaseline='middle';
  const x=l.align==='center'?l.w/2:l.align==='right'?l.w:0;
  const block=(lines.length-1)*size*factor;
  let y=l.valign==='top'?size/2:l.valign==='bottom'?l.h-size/2-block:(l.h-block)/2;
  const offset=size*(l.shadow||0);
  c.lineJoin='round';c.lineWidth=Math.max(.01,2*size*(l.outline||0));
  c.strokeStyle=l.accent||'#16344f';
  const decorated=l.highlight||l.underline;
  for(const line of lines){
    if(decorated){
      const w=Math.min(l.w,c.measureText(line).width),from=l.align==='center'?(l.w-w)/2:l.align==='right'?l.w-w:0;
      if(l.highlight&&line.trim()){
        const pad=size*.16;
        c.fillStyle=l.highlight;c.beginPath();
        c.roundRect(from-pad,y-size*.62,w+2*pad,size*1.24,size*.1);c.fill();
      }
      if(l.underline){c.fillStyle=ink;c.fillRect(from,y+size*.4,w,Math.max(1,size*.06));}
    }
    if(offset){
      c.fillStyle=c.strokeStyle;
      c.fillText(line,x+offset,y+offset,l.w);
    }
    if(l.outline)c.strokeText(line,x,y,l.w);
    c.fillStyle=ink;c.fillText(line,x,y,l.w);
    y+=factor*size;
  }
  return size;
}

// Canvas shadows ignore the current transform, so k carries the output scale.
function castShadow(c,l,k){
  if(!l.shade)return;
  c.shadowColor='rgba(8,14,24,.38)';c.shadowBlur=l.shade*k;c.shadowOffsetY=l.shade*.45*k;
}
function inked(c,l,k,path){
  c.fillStyle=layerInk(c,l);
  if(!l.hollow){
    c.save();castShadow(c,l,k);
    if(path)c.fill(path,'evenodd');else c.fill();
    c.restore();
  }
  if(l.stroke){
    c.save();if(l.hollow)castShadow(c,l,k);
    c.lineJoin='round';c.lineWidth=l.stroke;c.strokeStyle=l.strokeColor||'#16344f';
    if(l.dash)c.setLineDash([l.stroke*2.4,l.stroke*1.6]);
    if(path)c.stroke(path);else c.stroke();
    c.restore();
  }
}
function shape(c,l,k){
  const {w,h}=l;
  if(Object.hasOwn(symbols,l.shape)){
    inked(c,l,k,symbolPath(l.shape,w,h));
    return;
  }
  c.beginPath();
  switch(l.shape){
    case 'circle':c.ellipse(w/2,h/2,w/2,h/2,0,0,Math.PI*2);break;
    case 'triangle':c.moveTo(w/2,0);c.lineTo(w,h);c.lineTo(0,h);break;
    case 'cross':c.rect(0,h*.36,w,h*.28);c.rect(w*.36,0,w*.28,h);break;
    case 'arch':
      c.ellipse(w/2,h/2,w/2,h/2,0,Math.PI,2*Math.PI);
      c.lineTo(w,h);c.lineTo(0,h);break;
    case 'petals':
      for(let i=0;i<10;i++){
        const a=i*Math.PI/5, x=w*(.5+.32*Math.cos(a)),y=h*(.5+.32*Math.sin(a));
        c.moveTo(x+w*.18,y);c.ellipse(x,y,w*.18,h*.18,0,0,Math.PI*2);
      }
      c.moveTo(w*.8,h*.5);c.ellipse(w*.5,h*.5,w*.3,h*.3,0,0,Math.PI*2);break;
    case 'star':
      for(let i=0;i<24;i++){
        const a=i*Math.PI/12,r=i%2?.28:.5;
        c.lineTo(w*(.5+r*Math.cos(a)),h*(.5+r*Math.sin(a)));
      }
      break;
    default:c.roundRect(0,0,w,h,Math.min(l.radius,w/2,h/2));
  }
  c.closePath();
  inked(c,l,k);
}

// A photo with a shadow is drawn apart first: the frame clips whatever is
// painted inside it, and the shadow has to fall outside.
function framed(c,l,img,k){
  if(l.shade){
    const most=Math.sqrt(LIMITS.pixels/(l.w*l.h)),s=Math.min(k,most);
    const sheet=document.createElement('canvas');
    sheet.width=Math.max(1,Math.round(l.w*s));sheet.height=Math.max(1,Math.round(l.h*s));
    const p=sheet.getContext('2d');
    p.scale(sheet.width/l.w,sheet.height/l.h);p.imageSmoothingQuality='high';
    drawPicture(p,l,img);
    c.save();castShadow(c,l,k);c.drawImage(sheet,0,0,l.w,l.h);c.restore();
    sheet.width=sheet.height=1;
  }else{c.save();drawPicture(c,l,img);c.restore();}
  if(l.stroke){
    c.lineJoin='round';c.lineWidth=l.stroke;c.strokeStyle=l.strokeColor||'#16344f';
    if(l.dash)c.setLineDash([l.stroke*2.4,l.stroke*1.6]);
    c.stroke(framePath(l));c.setLineDash([]);
  }
}

// A single pipeline for thumbnails, interactive preview and actual downloads.
// Handles, guides and selection UI are DOM overlays, never part of the bitmap.
export function paint(canvas,doc,assets,width=doc.width,transparent=false) {
  const height=Math.round(doc.height*width/doc.width);
  if(canvas.width!==width)canvas.width=width;
  if(canvas.height!==height)canvas.height=height;
  const c=canvas.getContext('2d');
  c.clearRect(0,0,width,height);
  return paintRegion(c,doc,assets,width,height,transparent);
}

export function paintRegion(c,doc,assets,width,height,transparent=false) {
  if(!transparent){c.fillStyle=doc.background;c.fillRect(0,0,width,height);}
  c.save();
  c.scale(width/doc.width,height/doc.height);
  c.imageSmoothingQuality='high';
  const sizes=new Map(),k=width/doc.width;
  for(const l of doc.layers){
    if(l.hidden||!l.opacity)continue;
    c.save();
    c.globalAlpha=l.opacity;
    c.translate(l.x+l.w/2,l.y+l.h/2);
    c.rotate(l.angle*Math.PI/180);
    if(l.kind!=='photo'&&(l.flipX||l.flipY))c.scale(l.flipX?-1:1,l.flipY?-1:1);
    c.translate(-l.w/2,-l.h/2);
    switch(l.kind){
      case 'shape':shape(c,l,k);break;
      case 'art':illustration(c,l);break;
      case 'text':sizes.set(l.id,typeset(c,l));break;
      case 'photo':{
        const img=assets?.get(l.source);
        if(img&&(l.shade||l.stroke))framed(c,l,img,k);
        else if(img)drawPicture(c,l,img);
        break;
      }
    }
    c.restore();
  }
  c.restore();
  return sizes;
}

export function canvasFile(canvas,type='image/png'){
  return new Promise((resolve,reject)=>canvas.toBlob(file=>file?resolve(file):reject(Error('export')),type,.94));
}

export function decodeAsset(source){
  const img=new Image();
  img.src=source;
  return img.decode().then(()=>{
    const pixels=img.naturalWidth*img.naturalHeight;
    if(!pixels||pixels>LIMITS.pixels)throw Error('photo-size');
    return img;
  });
}

// Keep only decoded photos used on the current page. Undo/redo rehydrates
// them from the document. No file name, path or EXIF metadata is retained.
export async function preparePhotos(doc,previous=new Map()){
  const prepared=new Map();
  let total=0;
  for(const l of doc.layers)if(l.kind==='photo'&&!prepared.has(l.source)){
    const img=previous.get(l.source)||await decodeAsset(l.source);
    total+=img.naturalWidth*img.naturalHeight;
    if(total>LIMITS.pixels*2)throw Error('photo-size');
    prepared.set(l.source,img);
  }
  return prepared;
}

export async function embedImage(input){
  if(input instanceof Blob && (input.size>LIMITS.file||!['image/png','image/jpeg','image/webp'].includes(input.type)))throw Error('photo-size');
  const bitmap=await createImageBitmap(input);
  try{
    if(!bitmap.width||!bitmap.height||bitmap.width*bitmap.height>LIMITS.pixels)throw Error('photo-size');
    const scale=clamp(3072/Math.max(bitmap.width,bitmap.height),.01,1);
    const canvas=document.createElement('canvas');
    canvas.width=Math.max(1,Math.round(bitmap.width*scale));
    canvas.height=Math.max(1,Math.round(bitmap.height*scale));
    canvas.getContext('2d').drawImage(bitmap,0,0,canvas.width,canvas.height);
    return {source:canvas.toDataURL('image/webp',.94),w:canvas.width,h:canvas.height};
  }finally{bitmap.close();}
}
