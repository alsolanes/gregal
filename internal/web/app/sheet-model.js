// Coordinate and clipboard operations shared by keyboard, mouse and charts.
(function(root,factory){
  const api=factory();
  if (typeof module==='object'&&module.exports) module.exports=api;
  else root.gregalSheetModel=api;
})(typeof self!=='undefined'?self:this,function(){
  'use strict';
  const LAST_COL=16383, LAST_ROW=1048576, LIMIT=50000;
  const column=i=>(i>=26?column(Math.floor(i/26)-1):'')+String.fromCharCode(65+(i%26));
  const address=p=>column(p.c)+p.r;
  const parse=ref=>{
    const m=/^\$?([A-Z]{1,3})\$?(\d{1,7})$/i.exec(String(ref).trim());
    if(!m)return null;
    let c=0;
    for(const ch of m[1].toUpperCase())c=c*26+ch.charCodeAt(0)-64;
    const r=Number(m[2]);
    return r<1||r>LAST_ROW||c>LAST_COL+1?null:{c:c-1,r};
  };
  const clamp=p=>({c:Math.max(0,Math.min(LAST_COL,p.c)),r:Math.max(1,Math.min(LAST_ROW,p.r))});
  const rect=(a,b=a)=>({left:Math.min(a.c,b.c),right:Math.max(a.c,b.c),top:Math.min(a.r,b.r),bottom:Math.max(a.r,b.r)});
  const size=range=>(range.bottom-range.top+1)*(range.right-range.left+1);
  function rangeOf(ref){
    const parts=String(ref).trim().split(':');
    if(parts.length>2)return null;
    const a=parse(parts[0]),b=parse(parts.at(-1));
    return a&&b?rect(a,b):null;
  }
  function label(range){
    const first=column(range.left)+range.top, last=column(range.right)+range.bottom;
    return first===last?first:first+':'+last;
  }
  // Filters are local views. Real addresses, formulas and the shared sheet
  // never move. Outside the filtered range map directly, without allocating
  // a table as tall as the whole spreadsheet.
  function filterRows(b,options,locale='ca-ES'){
    if(!options)return null;
    const {area,rules}=options;
    const start=area.top+1, end=area.bottom, total=end-start+1;
    if(total<1||total>LIMIT||!rules?.length||rules.length>5)throw new RangeError('filter');
    const compile=({col,op,input})=>{
      if(!Number.isInteger(col)||col<area.left||col>area.right)throw new RangeError('column');
      const prefix=column(col),norm=v=>String(v??'').trim().normalize('NFC').toLocaleLowerCase(locale);
      const q=norm(input),n=number(q);
      if(!['empty','filled'].includes(op)&&!q)throw new TypeError('value');
      const compare={gt:x=>x>n,ge:x=>x>=n,lt:x=>x<n,le:x=>x<=n}[op];
      if(compare&&n===null)throw new TypeError('number');
      return r=>{
        const k=prefix+r,raw=value(b,k);
        if(op==='empty')return !String(raw).trim();
        if(op==='filled')return !!String(raw).trim();
        const numeric=n===null||b.cells?.[k]?.startsWith("'")?null:number(raw);
        if(compare)return numeric!==null&&compare(numeric);
        const shown=norm(display(b,k,locale));
        if(op==='contains')return shown.includes(q);
        if(op==='excludes')return !shown.includes(q);
        if(op==='starts')return shown.startsWith(q);
        const equal=shown===q||n!==null&&n===numeric;
        if(op==='eq')return equal;
        if(op==='ne')return !equal;
        throw new TypeError('op');
      };
    };
    const matches=rules.map(compile),included=[],slots=new Uint32Array(total);
    for(let r=start;r<=end;r++){
      slots[r-start]=start+included.length;
      if(matches.every(ok=>ok(r)))included.push(r);
    }
    const hidden=total-included.length;
    const at=i=>i<start?i:i>=start+included.length?i+hidden:included[i-start];
    // Map a hidden record to the insertion point of the next visible row.
    const slot=r=>r<start?r:r>end?r-hidden:slots[r-start];
    const has=r=>at(slot(r))===r;
    const snap=(r,d=1)=>{
      if(has(r))return r;
      const i=slot(r),after=at(i);
      return d<0||after>LAST_ROW?at(i-1):after;
    };
    return {options,area,total,hidden,matches:included.length,at,slot,snap,has};
  }
  function* rowsOf(range,filter){
    if(!filter){
      for(let r=range.top;r<=range.bottom;r++)yield r;
    }else{
      for(let i=filter.slot(range.top);filter.at(i)<=range.bottom;i++)yield filter.at(i);
    }
  }
  function visibleSize(range,filter){
    return filter?(range.right-range.left+1)*(filter.slot(range.bottom+1)-filter.slot(range.top)):size(range);
  }
  function keys(range,filter){
    if(visibleSize(range,filter)>LIMIT)throw new RangeError('range');
    const result=[];
    for(const r of rowsOf(range,filter))for(let c=range.left;c<=range.right;c++)result.push(column(c)+r);
    return result;
  }
  function extent(b) {
    let c=0,r=1;
    for(const source of [b.cells,b.formats])for(const key of Object.keys(source||{})){
      const p=parse(key);
      if(p){c=Math.max(c,p.c);r=Math.max(r,p.r);}
    }
    return {c,r};
  }
  function number(s){
    const raw=String(s??'').trim();
    if(!raw||raw.startsWith("'"))return null;
    let v=raw.endsWith('%')?raw.slice(0,-1).trim():raw;
    if(v.includes(','))v=v.replace(/\./g,'').replace(',','.');
    if(!/^[+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?$/.test(v))return null;
    const n=Number(v);
    return Number.isFinite(n)?(raw.endsWith('%')?n/100:n):null;
  }
  function value(b,key){return b.values?.[key]??b.cells?.[key]??'';}
  function stats(b,range,filter){
    let sum=0,count=0,used=0;
    if(visibleSize(range,filter)>LIMIT)return {limited:true};
    for(const key of keys(range,filter)){
      const v=value(b,key);
      if(v!=='')used++;
      const n=number(v);
      if(n!==null&&!b.cells?.[key]?.startsWith("'")){sum+=n;count++;}
    }
    return {used,sum,count,average:count?sum/count:0};
  }
  const formatters=new Map();
  function display(b,k,locale) {
    const raw=value(b,k),fmt=b.formats?.[k]?.number;
    if(!fmt||b.cells?.[k]?.startsWith("'"))return raw;
    const n=number(raw);
    if(n===null)return raw;
    if(fmt==='date') {
      if(n<1||n>=2958466)return raw;
      const d=new Date(Date.UTC(1899,11,n<61?31:30)+Math.round(n*86400000));
      return d.toLocaleDateString(locale,{timeZone:'UTC'});
    }
    const key=locale+':'+fmt;
    if(!formatters.has(key)){
      const opts=fmt==='integer'?{maximumFractionDigits:0}:{minimumFractionDigits:2,maximumFractionDigits:2};
      if(fmt==='currency')Object.assign(opts,{style:'currency',currency:'EUR'});
      if(fmt==='percent')opts.style='percent';
      formatters.set(key,new Intl.NumberFormat(locale,opts));
    }
    return formatters.get(key).format(n);
  }

  // Shift only relative coordinates. Preserve quoted strings, worksheet
  // names and functions such as LOG10, and keep absolute row/column locks.
  const formulaParts=/"(?:[^"]|"")*"|'(?:[^']|'')+'|(?<![\p{L}\d_.$])(\$?)([A-Za-z]{1,3})(\$?)(\d{1,7})(?![\p{L}\d_.!(])/gu;
  function shift(expr,dc,dr) {
    if(!expr?.trim().startsWith('='))return expr||'';
    return expr.replace(formulaParts,(all,fixedC,col,fixedR,row)=>{
      if(!col)return all;
      const p=parse(col+row);
      if(!p)return all;
      if(!fixedC)p.c+=dc;
      if(!fixedR)p.r+=dr;
      if(p.c<0||p.r<1||p.c>LAST_COL||p.r>LAST_ROW)return '#REF!';
      return fixedC+column(p.c)+fixedR+p.r;
    });
  }
  function delimited(s,delimiter='\t',strict=false){
    if(s.length>4*1024*1024)throw new RangeError('range');
    const rows=[[]];
    let v='',quoted=false,fields=0;
    const push=()=>{
      if(++fields>LIMIT)throw new RangeError('range');
      rows.at(-1).push(v);
      v='';
    };
    for(let i=0;i<s.length;i++){
      const ch=s[i];
      if(quoted){
        if(ch==='"'&&s[i+1]==='"'){v+='"';i++;}
        else if(ch==='"')quoted=false;
        else v+=ch;
      }else if(ch==='"'&&!v)quoted=true;
      else if(ch===delimiter)push();
      else if(ch==='\r'||ch==='\n'){
        push();
        if(ch==='\r'&&s[i+1]==='\n')i++;
        if(i+1===s.length)return rows;
        rows.push([]);
      }else v+=ch;
    }
    if(quoted&&strict)throw new RangeError('columns');
    push();
    return rows;
  }
  function literal(v){
    return /^\s*(?:=|'|0\d|\d{16,}$)/.test(v)?"'"+v:v;
  }
  function clipboard(b,range,filter){
    if(visibleSize(range,filter)>LIMIT)throw new RangeError('range');
    const rows=[],grid=[],original=[];
    for(const r of rowsOf(range,filter)){
      original.push(r);
      const row=[],data=[];
      for(let c=range.left;c<=range.right;c++){
        const key=column(c)+r;
        let v=String(value(b,key));
        if(/^\s*[=+\-@]/.test(v)&&number(v)===null)v="'"+v;
        row.push(/[\r\n"\t]/.test(v)?'"'+v.replace(/"/g,'""')+'"':v);
        data.push([b.cells?.[key]||'',b.formats?.[key]||{}]);
      }
      rows.push(row.join('\t'));
      grid.push(data);
    }
    return {text:rows.join('\n'),range,grid,original};
  }
  function visibleCSV(b,filter){
    const range=filter.area;
    if(visibleSize(range,filter)>LIMIT)throw new RangeError('range');
    const lines=[];
    for(const r of rowsOf(range,filter)){
      const row=[];
      for(let c=range.left;c<=range.right;c++){
        const key=column(c)+r;
        let v=String(value(b,key));
        if(/^\s*[=+\-@]/.test(v)&&number(v)===null)v="'"+v;
        row.push(/[",\n\r]/.test(v)?'"'+v.replace(/"/g,'""')+'"':v);
      }
      lines.push(row.join(','));
    }
    return lines.join('\r\n')+'\r\n';
  }
  function paste(at,text,rich,filter) {
    const grid=rich?rich.grid:delimited(text);
    const cells={},formats={};
    const width=Math.max(...grid.map(row=>row.length));
    if(!grid.length)throw new RangeError('range');
    const rowAt=i=>filter?filter.at(filter.slot(at.r)+i):at.r+i;
    const end={r:rowAt(grid.length-1),c:at.c+width-1};
    if(end.r>LAST_ROW||end.c>LAST_COL||width*grid.length>LIMIT)throw new RangeError('range');
    grid.forEach((row,i)=>row.forEach((v,j)=>{
      const key=column(at.c+j)+rowAt(i);
      if(rich){
        cells[key]=rich.cut?v[0]:shift(v[0],at.c-rich.range.left,rowAt(i)-(rich.original?.[i]??rich.range.top+i));
        formats[key]=v[1];
      }else cells[key]=literal(v);
    }));
    return {patch:rich?{cells,formats}:{cells},end};
  }
  function fillDown(b,range,filter) {
    if(visibleSize(range,filter)>LIMIT)throw new RangeError('range');
    const cells={},formats={};
    for(let c=range.left;c<=range.right;c++){
      const col=column(c),key=col+range.top;
      for(const r of rowsOf({...range,top:range.top+1},filter)){
        cells[col+r]=shift(b.cells?.[key],0,r-range.top);
        formats[col+r]=b.formats?.[key]||{};
      }
    }
    return {cells,formats};
  }
  function sortRows(b,range,by,dir=1,header=false,lang='ca') {
    if(size(range)>LIMIT)throw new RangeError('range');
    const sortColumn=column(by);
    const start=range.top+(header?1:0);
    const rows=Array.from({length:Math.max(0,range.bottom-start+1)},(_,i)=>start+i);
    const cmp=new Intl.Collator(lang,{numeric:true,sensitivity:'base'});
    rows.sort((a,c)=>{
      const x=value(b,sortColumn+a),y=value(b,sortColumn+c);
      if(x===''||y==='')return (x==='')-(y==='');
      const n=number(x),m=number(y);
      return dir*(n!==null&&m!==null?n-m:cmp.compare(x,y));
    });
    const cells={},formats={};
    rows.forEach((r,i)=>{
      for(let c=range.left;c<=range.right;c++){
        const key=column(c)+r, target=column(c)+(start+i);
        cells[target]=shift(b.cells?.[key],0,start+i-r);
        formats[target]=b.formats?.[key]||{};
      }
    });
    return {cells,formats};
  }
  function inverse(b,patch){
    const revert={};
    for(const [field,empty] of [['cells',''],['formats',{}],['widths',0]])if(patch[field]){
      revert[field]=Object.fromEntries(Object.keys(patch[field]).map(k=>[k,b[field]?.[k]??empty]));
    }
    if(patch.charts)revert.charts=b.charts||[];
    if(patch.name)revert.name=b.name;
    if('frozen'in patch)revert.frozen=!!b.frozen;
    return revert;
  }
  // Split wide landscape A4 sheets into readable bands. The leftmost
  // column repeats as context, preserving chosen relative widths.
  function printBands(b,range){
    const part=c=>({c,width:Math.max(82,Math.min(290,b.widths?.[column(c)]||118))});
    const result=[];
    const first=part(range.left);
    let list=[first],width=first.width;
    for(let c=range.left+1;c<=range.right;c++){
      const col=part(c);
      if(list.length>1&&(width+col.width>1300||list.length>=12)){
        result.push(list);
        list=[first];
        width=first.width;
      }
      width+=col.width;list.push(col);
    }
    result.push(list);
    return result;
  }
  function series(b,config,filter){
    const a=rangeOf(config.range);
    if(!a||a.right-a.left<1||a.bottom-a.top<1||a.right-a.left>8||a.bottom-a.top>500)return null;
    const out={type:config.type,title:config.title||'',categories:[],series:[]};
    const rows=[...rowsOf({...a,top:a.top+1},filter)];
    for(const r of rows)out.categories.push(String(value(b,column(a.left)+r)));
    let nums=0;
    for(let c=a.left+1;c<=a.right;c++){
      const key=column(c),v=[];
      for(const r of rows){
        const n=number(value(b,key+r));
        if(n!==null)nums++;
        v.push(n??0);
      }
      out.series.push({name:value(b,key+a.top)||key,values:v});
      if(config.type==='pie')break;
    }
    return nums?out:null;
  }
  return {LAST_COL,LAST_ROW,LIMIT,column,address,parse,clamp,rect,size,rangeOf,label,keys,extent,number,value,stats,display,
    shift,delimited,literal,clipboard,paste,fillDown,sortRows,inverse,series,filterRows,rowsOf,visibleSize,visibleCSV,printBands};
});
