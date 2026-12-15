import { MAX_PAGES, asBook } from './design-pages.js';
import { LIMITS } from './design-model.js';

export function rowsFromText(model,text){
  const s=text.replace(/^\uFEFF/,'');
  const first=s.split(/[\r\n]/,1)[0].replace(/"(?:[^"]|"")*"/g,'');
  const sep=first.includes('\t')?'\t':first.includes(';')?';':',';
  return model.delimited(s,sep,true);
}

export function sheetRows(model,sheet,locale){
  const occupied=Object.keys(sheet.cells||{}).map(model.parse).filter(Boolean);
  if(!occupied.length)return [];
  const cols=[...new Set(occupied.map(p=>p.c))].sort((a,b)=>a-b);
  const rows=[...new Set(occupied.map(p=>p.r))].sort((a,b)=>a-b);
  if(cols.length*rows.length>model.LIMIT)throw Error('range');
  return rows.map(r=>cols.map(c=>model.display(sheet,model.address({r,c}),locale)));
}

export function tableOf(data){
  const [head,...rest]=data;
  if(!head?.length||head.length>100)throw Error('columns');
  const headers=head.map(s=>s.trim());
  if(headers.some(s=>!s||s.length>100||/[{}]/.test(s))||new Set(headers).size!==headers.length)throw Error('columns');
  const rows=rest.filter(row=>row.some(v=>v.trim()));
  if(!rows.length||rows.some(row=>row.length>headers.length))throw Error('rows');
  return {headers,rows};
}

// Only literal string substitution. Values that look like formulas, file
// paths or browser markup are ordinary poster text, never evaluated.
export function makeSeries(doc,table,slots,from=0,count=table.rows.length){
  if(!Number.isInteger(from)||!Number.isInteger(count)||from<0||count<1||count>MAX_PAGES||from+count>table.rows.length)throw Error('range');
  const names=new Map(table.headers.map((v,i)=>[v,i]));
  let matches=0,total=0;
  const pages=table.rows.slice(from,from+count).map(row=>{
    const layers=doc.layers.map(l=>{
      if(l.kind!=='text'||l.locked||l.hidden||!slots.has(l.id))return l;
      const pattern=slots.get(l.id);
      let length=0;
      const text=pattern.replace(/\{\{([^{}]+)\}\}/g,(token,key)=>{
        const k=key.trim();
        if(!names.has(k))throw Error('unknown');
        const value=row[names.get(k)]||'';
        matches++;length+=value.length;
        if(length>LIMITS.text)throw Error('too-long');
        return value;
      });
      total+=text.length;
      if(text.length>LIMITS.text||total>1e6)throw Error('too-long');
      return {...l,text};
    });
    return {title:doc.title,width:doc.width,height:doc.height,background:doc.background,layers};
  });
  if(!matches)throw Error('mapping');
  return asBook(pages);
}
