// Compare immutable server snapshots by durable block identifiers. Never use
// a screen position, a computed cell value or an excerpt as a write target.
const same=(a,b)=>a===b||JSON.stringify(a)===JSON.stringify(b);
const short=(s,max=3900)=>{
  s=String(s??'');
  return s.length<=max?s:s.slice(0,Math.floor(max*.58))+'\n[…]\n'+s.slice(-Math.floor(max*.42));
};
const pick=(a,b)=>a??b??'';
const formula=v=>typeof v==='string'&&v.trimStart().startsWith('=');
function page(p,t){
  if(!p)return t('Per defecte','Default');
  return [p.size,p.landscape?t('Horitzontal','Landscape'):t('Vertical','Portrait'),
    `${p.top} / ${p.right} / ${p.bottom} / ${p.left} mm`,`${p.spacing}%`,
    p.header,p.footer,p.numbered?t('Pàgines numerades','Page numbers'):''].filter(Boolean).join(' · ');
}
function slide(s,t){
  if(!s)return '';
  const aux=['boxes','shapes','table','chart','background'].filter(k=>s[k]).map(k=>{
    const key={boxes:t('Text','Text'),shapes:t('Formes','Shapes'),table:t('Taula','Table'),chart:t('Gràfic','Chart'),background:t('Fons','Background')}[k];
    return key+' · '+JSON.stringify(s[k]);
  });
  return [s.layout,s.title,s.subtitle,s.body,...(s.bullets||[]),s.left_title,s.left,s.right_title,s.right,
    s.number,s.caption,s.image,...aux,s.notes&&t('Notes','Notes')+' · '+s.notes].filter(Boolean).join('\n');
}
function sheet(b,t){
  if(!b)return '';
  return [b.name,b.frozen?t('Primera fila i columna fixades','Frozen first row and column'):'',
    ...(b.charts||[]).map(c=>[c.title,c.type,c.range].filter(Boolean).join(' · ')),
    b.widths&&Object.entries(b.widths).map(([k,v])=>k+' '+v+'px').join(' · ')].filter(Boolean).join('\n');
}
function cell(b,key,t){
  const f=b.formats?.[key],input=pick(b.cells?.[key],''),result=b.values?.[key]??'';
  const lines=[input||''];
  if(formula(input)&&result!=='')lines.push('= '+result);
  if(f){
    const labels={bold:t('Negreta','Bold'),italic:t('Cursiva','Italic'),underline:t('Subratllat','Underline'),
      border:t('Contorn','Border'),fill:t('Fons','Fill'),color:t('Color','Color'),align:t('Alineació','Alignment'),number:t('Nombre','Number')};
    const style=Object.entries(f).filter(([,v])=>v).map(([k,v])=>(labels[k]||k)+(v===true?'':' '+v)).join(' · ');
    if(style)lines.push(style);
  }
  return lines.filter(Boolean).join('\n');
}
const index=blocks=>new Map((blocks||[]).map((b,i)=>[b.id,{b,i}]));
const showChange=(a,b)=>!a?'added':!b?'removed':'edited';
function collectCells(a,b,sameNames,t,emit){
  const keys=new Set([...Object.keys(a.cells||{}),...Object.keys(a.formats||{}),...Object.keys(b.cells||{}),...Object.keys(b.formats||{})]);
  for(const key of keys){
    const before=a.cells?.[key],now=b.cells?.[key];
    const changed=before!==now||!same(a.formats?.[key],b.formats?.[key]);
    if(!changed&&a.values?.[key]===b.values?.[key])continue;
    const mayRecover=changed&&(sameNames||!formula(before)||!before.includes('!'));
    const from=cell(a,key,t),to=cell(b,key,t);
    emit({
      label:b.name+' · '+key,from,to,kind:changed?showChange(from,to):'calculated',
      part:mayRecover?{block:b.id,cell:key}:null,
      reason:changed&&!mayRecover?t('Han canviat els noms dels fulls.','Worksheet names have changed.'):''
    });
  }
}
function summary(b,kind,t){
  if(!b)return '';
  if(kind==='deck')return slide(b.slide,t);
  if(kind==='sheet')return `${sheet(b,t)}\n${Object.keys(b.cells||{}).length} ${t('cel·les','cells')}`;
  return b.md||'';
}
function clippedPair(a,b){
  if(a.length<=4000&&b.length<=4000)return [a,b,false];
  // Long paragraphs can differ only in the middle. Show that location
  // instead of truncating both previews to two identical opening lines.
  let start=0;
  while(start<a.length&&start<b.length&&a[start]===b[start])start++;
  const at=Math.max(0,start-440);
  const clip=s=>(at?'[…] ':'')+short(s.slice(at),3800);
  return [clip(a),clip(b),true];
}
export function compareVersions(from,to,t=(a,b)=>b,cap=6000){
  if(from.id!==to.id||from.kind!==to.kind||!from.id)throw Error(t('Són fitxers diferents.','These are different files.'));
  const left=index(from.blocks),right=index(to.blocks),kind=from.kind;
  let total=0;
  const items=[],counts={added:0,edited:0,removed:0,calculated:0};
  const emit=entry=>{
    total++;counts[entry.kind]++;
    if(items.length>=cap)return;
    const [a,b,clipped]=clippedPair(entry.from,entry.to);
    items.push({...entry,from:a,to:b,clipped});
  };
  const meta=(label,a,b)=>{if(a!==b)emit({kind:'edited',label,from:a,to:b})};
  meta(t('Nom del fitxer','File name'),from.title||'',to.title||'');
  meta(t('Tema','Theme'),from.theme||'',to.theme||'');
  if(!same(from.paper,to.paper))meta(t('Pàgina','Page'),page(from.paper,t),page(to.paper,t));
  const unit=kind==='deck'?t('Diapositiva','Slide'):kind==='sheet'?t('Full','Sheet'):t('Bloc','Block');
  const sameNames=kind!=='sheet'||(left.size===right.size&&[...left].every(([id,{b}])=>b.name===right.get(id)?.b.name));
  const leftOrder=[...left.keys()].filter(k=>right.has(k));
  const rightOrder=[...right.keys()].filter(k=>left.has(k));
  const changedOrder=new Set(leftOrder.filter((id,i)=>rightOrder[i]!==id));
  for(const [id,{b,i}] of right){
    const was=left.get(id),a=was?.b;
    const label=unit+' '+(i+1);
    if(!a){emit({label,kind:'added',from:'',to:summary(b,kind,t)});continue;}
    if(changedOrder.has(id)){
      const name=b.name||b.slide?.title||short(b.md,45)||label;
      const pos=t('Posició','Position');
      meta(name,`${pos} ${was.i+1}`,`${pos} ${i+1}`);
    }
    if(kind==='sheet'){
      meta(label,sheet(a,t),sheet(b,t));
      collectCells(a,b,sameNames,t,emit);
      continue;
    }
    if(kind==='deck'?same(a.slide,b.slide):a.md===b.md)continue;
    emit({label,kind:'edited',from:summary(a,kind,t),to:summary(b,kind,t),part:{block:id}});
  }
  for(const [id,{b,i}] of left){
    if(!right.has(id))emit({label:unit+' '+(i+1),kind:'removed',from:summary(b,kind,t),to:'',
      part:kind==='sheet'?null:{block:id,reinsert:true}});
  }
  return {items,total,counts,truncated:items.length<total};
}

// Shared prefix and suffix are linear. Allocate a small LCS table only for
// the visible, changed middle of an individual row. Large rewrites get a
// single replacement span instead of quadratic diffing.
const words=s=>s.match(/[\p{L}\p{M}\p{N}]+|\s+|[^\s]/gu)||[];
export function spans(from,to){
  if(from===to)return [{op:'same',text:from}];
  const a=words(from),b=words(to),out=[];
  const put=(op,text)=>{
    if(!text)return;
    const prev=out.at(-1);
    if(prev?.op===op)prev.text+=text;else out.push({op,text});
  };
  let begin=0,end=a.length,last=b.length;
  while(begin<end&&begin<last&&a[begin]===b[begin])begin++;
  while(begin<end&&begin<last&&a[end-1]===b[last-1]){end--;last--}
  put('same',a.slice(0,begin).join(''));
  const nx=end-begin,ny=last-begin;
  if(!nx||!ny||nx*ny>64000){
    put('old',a.slice(begin,end).join(''));put('new',b.slice(begin,last).join(''));
  }else{
    const stride=ny+1,score=new Uint16Array((nx+1)*stride);
    for(let i=nx-1;i>=0;i--)for(let j=ny-1;j>=0;j--){
      const k=i*stride+j;
      score[k]=a[begin+i]===b[begin+j]?1+score[k+stride+1]:Math.max(score[k+stride],score[k+1]);
    }
    let i=0,j=0;
    while(i<nx||j<ny){
      const k=i*stride+j;
      if(i<nx&&j<ny&&a[begin+i]===b[begin+j]){
        put('same',a[begin+i]);i++;j++;
      }else if(j===ny||i<nx&&score[k+stride]>=score[k+1])put('old',a[begin+i++]);
      else put('new',b[begin+j++]);
    }
  }
  put('same',a.slice(end).join(''));
  return out;
}
