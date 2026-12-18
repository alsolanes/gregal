import { layer } from './design-model.js';
import { mix, readable } from './design-inspiration.js';

// Tables and charts are built from ordinary text and shape layers, so every
// cell, bar and label stays editable and exports like the rest of the page.
export const DATA_LIMITS={rows:10,cols:5,cell:60};

// One row per line. Cells split on tabs (a paste from a spreadsheet), or
// else on semicolons, or else on commas.
export function parseRows(text){
  const lines=String(text).split(/\r?\n/).map(s=>s.trim()).filter(Boolean).slice(0,DATA_LIMITS.rows);
  const mark=lines.some(l=>l.includes('\t'))?'\t':lines.some(l=>l.includes(';'))?';':',';
  return lines.map(l=>l.split(mark).slice(0,DATA_LIMITS.cols).map(c=>c.trim().slice(0,DATA_LIMITS.cell)));
}
// "1.234,5", "1,234.5", "12 %" and "€ 40" all read as numbers.
export function number(cell){
  let s=String(cell).replace(/[^\d.,-]/g,'');
  const comma=s.lastIndexOf(','),dot=s.lastIndexOf('.');
  // Dots that only ever sit before three digits are thousands: 1.200, 12.500.000.
  if(/^-?\d{1,3}(\.\d{3})+$/.test(s))s=s.replace(/\./g,'');
  else if(comma>dot)s=s.replace(/\./g,'').replace(',','.');
  else s=s.replace(/,/g,'');
  const n=Number.parseFloat(s);
  return Number.isFinite(n)?n:null;
}
// Label and value pairs: the first cell that is not a number names the row.
export function series(rows){
  const out=[];
  for(const row of rows){
    const at=row.findIndex(c=>number(c)!==null&&/\d/.test(c));
    if(at<0)continue;
    const label=row.filter((_,i)=>i!==at).find(c=>c)||'';
    out.push({label,value:number(row[at]),text:row[at]});
  }
  return out;
}

export function tableLayers(rows,rect,paper,ink){
  const cols=Math.max(1,...rows.map(r=>r.length)),h=rect.h/rows.length,w=rect.w/cols;
  const text=readable(paper,ink),rule=mix(paper,text,.26),size=Math.max(1,Math.min(h*.46,w*.16));
  const out=[];
  rows.forEach((row,i)=>{
    row.forEach((cell,j)=>{
      if(!cell)return;
      out.push(layer('text',{text:cell,x:rect.x+w*j+w*.04,y:rect.y+h*i+h*.12,w:w*.92,h:h*.76,size,leading:1.05,
        weight:i===0?800:500,align:j&&number(cell)!==null?'right':'left',fill:text}));
    });
    if(i<rows.length-1)out.push(layer('shape',{shape:'line',x:rect.x,y:rect.y+h*(i+1),w:rect.w,h:Math.max(1,h*(i===0?.045:.02)),fill:i===0?text:rule}));
  });
  return out;
}

export function barLayers(items,rect,paper,colors){
  const top=Math.max(...items.map(i=>i.value),0),floor=Math.min(...items.map(i=>i.value),0),span=top-floor||1;
  const slot=rect.w/items.length,bar=slot*.62,label=rect.h*.13,area=rect.h-2*label;
  const zero=rect.y+label+area*(top/span),text=readable(paper,colors[0]),size=Math.max(1,Math.min(label*.62,slot*.2));
  const out=[];
  items.forEach((item,i)=>{
    const x=rect.x+slot*i+(slot-bar)/2,tall=Math.max(1,area*Math.abs(item.value)/span),up=item.value>=0;
    out.push(layer('shape',{shape:'rect',x,y:up?zero-tall:zero,w:bar,h:tall,radius:Math.min(bar*.12,tall/2),fill:colors[i%colors.length]}));
    out.push(layer('text',{text:item.text,x:x-slot*.15,y:up?zero-tall-label:zero+tall,w:bar+slot*.3,h:label,size,weight:700,align:'center',fill:text}));
    if(item.label)out.push(layer('text',{text:item.label,x:rect.x+slot*i+slot*.04,y:up?zero:zero-label,w:slot*.92,h:label,size:size*.86,weight:500,align:'center',fill:text}));
  });
  return out;
}

// The slices are one picture; the legend beside it is editable text.
export function pieSlices(items){
  const parts=items.filter(i=>i.value>0),total=parts.reduce((a,i)=>a+i.value,0);
  let from=-Math.PI/2;
  return parts.map(item=>{
    const turn=2*Math.PI*item.value/total,slice={...item,from,to:from+turn,share:item.value/total};
    from+=turn;
    return slice;
  });
}
export function piePicture(slices,colors,side=1024){
  const canvas=document.createElement('canvas');
  canvas.width=canvas.height=side;
  const c=canvas.getContext('2d'),r=side/2;
  slices.forEach((s,i)=>{
    c.beginPath();c.moveTo(r,r);c.arc(r,r,r-2,s.from,s.to);c.closePath();
    c.fillStyle=colors[i%colors.length];c.fill();
  });
  // A hole turns the pie into a ring, which reads better beside a legend.
  c.globalCompositeOperation='destination-out';
  c.beginPath();c.arc(r,r,r*.52,0,2*Math.PI);c.fill();
  const source=canvas.toDataURL('image/png');
  canvas.width=canvas.height=1;
  return source;
}
export function pieLayers(slices,source,rect,paper,colors){
  const side=Math.min(rect.h,rect.w*.48),row=Math.min(side/Math.max(4,slices.length),rect.h*.16);
  const text=readable(paper,colors[0]),x=rect.x+side+rect.w*.06,y=rect.y+(rect.h-row*slices.length)/2;
  const out=[layer('photo',{source,x:rect.x,y:rect.y+(rect.h-side)/2,w:side,h:side})];
  slices.forEach((s,i)=>{
    out.push(layer('shape',{shape:'rect',x,y:y+row*i+row*.22,w:row*.56,h:row*.56,radius:row*.12,fill:colors[i%colors.length]}));
    const share=Math.round(s.share*100)+' %';
    out.push(layer('text',{text:s.label?`${s.label} · ${share}`:share,x:x+row*.8,y:y+row*i+row*.08,w:Math.max(1,rect.x+rect.w-x-row*.8),h:row*.84,
      size:row*.44,weight:600,align:'left',fill:text}));
  });
  return out;
}
