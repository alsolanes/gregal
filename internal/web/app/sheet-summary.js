// Produce an ordinary, editable summary range. The dimensions are literal
// labels. Only our own validated addresses can become part of a formula.
(function(root,factory){
  const api=factory(root.gregalSheetModel || require('./sheet-model.js'));
  if(typeof module==='object'&&module.exports)module.exports=api;
  else root.gregalSheetSummary=api;
})(typeof globalThis==='undefined'?this:globalThis,function(M){
  'use strict';
  const fail=reason=>{throw Error(reason);};
  const inside=(a,c)=>Number.isInteger(c)&&c>=a.left&&c<=a.right;
  function columns(b,a,locale){
    if(!a||M.size(a)>M.LIMIT||a.right-a.left>=100||a.top===a.bottom)fail('range');
    const result=[];
    for(let i=a.left;i<=a.right;i++){
      const label=M.column(i),key=label+a.top;
      const name=String(M.display(b,key,locale)).trim().slice(0,100)||label;
      const numeric=Array.from({length:Math.min(16,a.bottom-a.top)},(_,k)=>label+(a.top+1+k))
        .some(k=>M.number(M.value(b,k))!==null&&!b.cells?.[k]?.startsWith("'"));
      result.push({i,label,name,numeric});
    }
    return result;
  }

  function formula(a,cfg,x,y){
    const range=c=>`$${M.column(c)}$${a.top+1}:$${M.column(c)}$${a.bottom}`;
    const {row,col,metric,fn}=cfg;
    const criteria=`${range(row)},$${M.column(x.left)}${y}`;
    let call;
    if(col===null){
      call=`${fn}IF(${criteria}${fn==='COUNT'?'':','+range(metric)})`;
    }else{
      const data=fn==='COUNT'?'':range(metric)+',';
      call=`${fn}IFS(${data}${criteria},${range(col)},${M.column(x.c)}$${x.top})`;
    }
    return '='+ (fn==='AVERAGE'?`IFERROR(${call},"")`:call);
  }

  function build(b,a,cfg,locale='ca-ES',filter=null){
    const fields=columns(b,a,locale);
    const {row,col,metric,fn}=cfg;
    const count=fn==='COUNT';
    if(!['SUM','AVERAGE','COUNT'].includes(fn)||!inside(a,row)
      ||(col!==null&&(!inside(a,col)||col===row))||(!count&&!inside(a,metric)))fail('fields');
    const labels=new Map(),bands=new Map(),entries=new Map();
    const text=c=>fields[c-a.left].name;
    const action={SUM:'Suma',COUNT:'Recompte',AVERAGE:'Mitjana'};
    const label=locale.startsWith('ca')?action[fn]:fn[0]+fn.slice(1).toLowerCase();
    const title=label+(count?'':' · '+text(metric));
    const key=(c,r)=>M.column(c)+r;
    let skipped=0,used=0,fmt='',reason=filter?'filter':'';
    const dimension=(c,r,map)=>{
      const address=key(c,r);
      const raw=String(M.value(b,address));
      const shown=String(M.display(b,address,locale)).trim();
      if(!shown)return null;
      // Wildcards and inequalities are criteria operators in Office. Results
      // based on formatted dates, literal codes or filters must stay exact.
      if(shown!==raw||/^[=<>#']|[?*~]|^0\d/i.test(raw)||raw.length>200||
        /^(true|false|cert|fals)$/i.test(raw)||/[\r\n]/.test(raw)||
        (M.number(raw)!==null&&String(M.number(raw))!==raw))reason||='criteria';
      const id=shown.normalize('NFC').toLocaleLowerCase(locale);
      if(!map.has(id))map.set(id,shown);
      if(map.get(id)!==shown)reason||='criteria';
      return id;
    };
    for(const r of M.rowsOf({...a,top:a.top+1},filter)){
      const address=count?'':key(metric,r);
      const value=count?1:b.cells?.[address]?.startsWith("'")?null:M.number(M.value(b,address));
      if(value===null){reason||='values';skipped++;continue;}
      const group=dimension(row,r,labels);
      if(group===null){skipped++;reason||='values';continue;}
      const band=col===null?null:dimension(col,r,bands);
      if(col!==null&&band===null){
        if(!entries.has(group))labels.delete(group);
        skipped++;reason||='values';continue;
      }
      if(col===null)bands.set(null,title);
      if(labels.size>1000||bands.size>100||labels.size*bands.size>5000)fail('large');
      if(!entries.has(group))entries.set(group,new Map());
      const line=entries.get(group),entry=line.get(band)||{sum:0,n:0};
      entry.sum+=value;entry.n++;
      if(!Number.isFinite(entry.sum))fail('number');
      line.set(band,entry);used++;
      if(!count&&!fmt)fmt=b.formats?.[address]?.number||'';
    }
    if(!used)fail('empty');
    const top=Math.max(M.extent(b).r,a.bottom)+2,left=a.left;
    const area={left,top,right:left+bands.size,bottom:top+labels.size};
    if(area.right>M.LAST_COL||area.bottom>M.LAST_ROW||M.size(area)+Object.keys(b.cells||{}).length>M.LIMIT)fail('capacity');
    const slots=bands.size*labels.size;
    if(slots>400||slots*(a.bottom-a.top)>95000)reason||='cost';
    const live=!!cfg.live&&!reason;
    const patch={cells:{},formats:{},widths:{}};
    const matrix=[[text(row),...bands.values()]];
    const header={bold:true,color:'#FFFFFF',fill:'#155F6A'};
    const format=count?'integer':fmt==='currency'||fmt==='percent'?fmt:fn==='AVERAGE'||fmt==='decimal'?'decimal':'';
    function put(i,j,v,style){
      const k=key(left+j,area.top+i);
      patch.cells[k]=v;
      if(style)patch.formats[k]=style;
    }
    matrix[0].forEach((value,i)=>put(0,i,M.literal(value),header));
    for(const [id,name] of labels){
      const i=matrix.length,line=[name],r=area.top+i;
      put(i,0,M.literal(name),{bold:true,fill:'#E3F1EE',color:'#184846'});
      for(const token of bands.keys()){
        const e=entries.get(id).get(token);
        const v=fn==='AVERAGE'?(e?e.sum/e.n:''):(e?.sum??0);
        const address={left,top:area.top,c:left+line.length};
        const raw=live?formula(a,cfg,address,r):String(v);
        put(i,line.length,raw,format?{number:format}:null);
        line.push(v);
      }
      matrix.push(line);
    }
    for(let i=0;i<matrix[0].length;i++){
      const k=M.column(area.left+i);
      if(b.widths?.[k])continue;
      const chars=Math.max(...matrix.map(row=>String(row[i]).length));
      patch.widths[k]=Math.min(240,Math.max(118,chars*8+23));
    }
    return {title,area,patch,matrix,reason,live,used,skipped};
  }
  function open({sheet,source,filter,locale,element,t,pop,choice,selectRange}){
    const range=element('input');range.value=M.label(source);range.maxLength=23;
    const row=choice(t('Files','Rows'),[]),col=choice(t('Columnes','Columns'),[]);
    const metric=choice(t('Valors','Values'),[]);
    const fn=choice(t('Operació','Operation'),[
      ['SUM',t('Suma','Sum')],['AVERAGE',t('Mitjana','Average')],['COUNT',t('Recompte de files','Row count')]
    ]);
    const live=element('input');live.type='checkbox';live.checked=!filter;
    const visual=element('input');visual.type='checkbox';
    let keep=live.checked;
    const preview=element('div','sx-summary-grid');
    const info=element('div','sx-summary-info');info.setAttribute('role','status');
    const p=pop(t('Taula resum','Summary table'),t('Insereix','Insert'),async save=>{
      const result=draw();
      if(!result)return false;
      const {area,patch,title}=result;
      if(visual.checked&&!visual.disabled)patch.charts=[...(sheet.charts||[]),{title:title.slice(0,160),type:'column',range:M.label(area)}];
      const ok=await save(patch);
      if(ok)selectRange(area);
      return ok;
    });
    const panel=p.body.closest('dialog');
    panel.classList.add('sx-summary');
    p.field(t('Rang amb títols','Header range'),range);
    p.field(t('Files','Rows'),row);
    p.field(t('Columnes','Columns'),col);
    p.field(t('Operació','Operation'),fn);
    p.field(t('Valors','Values'),metric);
    p.field(t('Mantén les fórmules','Keep formulas'),live);
    p.field(t('Afegeix un gràfic','Add chart'),visual);
    p.body.append(preview,info);
    const errors={
      range:t('Tria un rang amb capçaleres i dades de fins a 100 columnes i 50.000 cel·les.','Select headers and data up to 100 columns and 50,000 cells.'),
      fields:t('Tria camps diferents per a files i columnes.','Choose different row and column fields.'),
      large:t('Hi ha massa categories. Redueix el rang o filtra les dades.','Too many categories. Narrow the range or filter the data.'),
      empty:t('No hi ha dades per a aquesta operació. Prova el recompte o canvia els camps.','No data for this operation. Try a row count or change the fields.'),
      capacity:t('No hi ha prou espai lliure al final del full.','Not enough room at the end of the sheet.'),
    };
    function warn(e){
      p.hint.textContent=errors[e.message]||t('Revisa els valors del rang.','Check the range values.');
      p.submit.disabled=true;
      info.textContent='';preview.replaceChildren();
    }
    function draw(){
      const cfg={row:+row.value,col:col.value===''?null:+col.value,metric:+metric.value,fn:fn.value,live:keep};
      metric.disabled=fn.value==='COUNT';
      let result;
      try{result=build(sheet,M.rangeOf(range.value),cfg,locale,filter);}
      catch(e){warn(e);return null;}
      const {matrix,area,used,skipped,reason}=result;
      p.hint.textContent='';p.submit.disabled=false;
      visual.disabled=matrix.length>501||matrix[0].length>9||(sheet.charts?.length||0)>=12;
      if(visual.disabled)visual.checked=false;
      live.disabled=!!reason;live.checked=result.live;
      const table=element('table');
      const number=new Intl.NumberFormat(locale,{maximumFractionDigits:4});
      for(const [i,values] of matrix.entries()){
        const tr=element('tr');
        for(const [j,v] of values.entries()){
          const cell=element(!i||!j?'th':'td','',typeof v==='number'?number.format(v):v);
          if(!i||!j)cell.scope=i?'row':'col';
          tr.append(cell);
        }
        table.append(tr);
      }
      preview.replaceChildren(table);
      const note=reason==='filter'?t('Valors fixos de les files visibles.','Fixed values from visible rows.'):
        reason==='cost'?t('Resum gran. S’inseriran valors fixos.','Large summary. Values will be fixed.'):
        reason?t('Valors fixos per respectar el format i els buits de les dades.','Fixed values preserve data formatting and blanks.'):
        result.live?t('Les fórmules recalculen les categories que veus.','Formulas recalculate the displayed categories.'):t('Valors fixos.','Fixed values.');
      info.textContent=M.label(area)+' · '+used+t(' files',' rows')+(skipped?' · '+skipped+t(' omeses',' skipped'):'')+' · '+note;
      return result;
    }
    function populate(){
      let fields;
      try{fields=columns(sheet,M.rangeOf(range.value),locale);}
      catch(e){warn(e);return;}
      for(const select of [row,col,metric]){
        select.replaceChildren();
        if(select===col)select.add(new Option(t('Sense creuar','No split'),''));
        for(const f of fields)select.add(new Option(f.label+' · '+f.name,String(f.i)));
      }
      row.value=String((fields.find(f=>!f.numeric)||fields[0]).i);
      const amount=fields.find(f=>f.numeric&&String(f.i)!==row.value)||fields.find(f=>f.numeric);
      if(amount)metric.value=String(amount.i);
      fn.value=amount?'SUM':'COUNT';
      draw();
    }
    range.oninput=populate;
    for(const input of [row,col,metric,fn])input.onchange=draw;
    live.onchange=()=>{keep=live.checked;draw();};
    populate();p.open(row);
  }
  return {columns,build,open};
});
