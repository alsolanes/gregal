// Editable native charts and tables. Pasting never interprets formulas.
(function(root,factory){
  const api=factory(root.gregalSheetModel||require('./sheet-model.js'));
  if(typeof module==='object'&&module.exports)module.exports=api;
  else root.gregalSlideData=api;
})(typeof self!=='undefined'?self:this,function(M){
  'use strict';
  function rowsOf(s,t){
    const c=s.chart;
    if(c){
      return [['',...c.series.map(row=>row.name||'')],...c.categories.map((cat,i)=>[cat,...c.series.map(row=>String(row.values[i]))])];
    }
    if(s.table?.length)return s.table.map(row=>[...row]);
    return [[t('Trimestre','Quarter'),t('Previst','Planned'),t('Real','Actual')],['T1','60','75'],['T2','78','68'],['T3','85','98']];
  }
  function toSlide(s,rows,kind,title,t){
    const next={...s};
    delete next.chart;delete next.table;
    if(kind==='remove')return next;
    const cols=Math.max(0,...rows.map(row=>row.length));
    if(rows.length<2||cols<2||cols>9||rows.length>121)throw Error(t('Cal una capçalera i d’1 a 120 files de 2 a 9 columnes.','Use a header and 1–120 rows of 2–9 columns.'));
    const grid=rows.map(row=>Array.from({length:cols},(_,i)=>String(row[i]??'')));
    if(kind==='table'){
      if(grid.length>16)throw Error(t('Una taula de diapositiva admet fins a 16 files.','A slide table fits up to 16 rows.'));
      next.table=grid;
    }else{
      const data=grid.slice(1);
      const chart={type:kind,title,categories:data.map(row=>row[0]),series:[]};
      for(let j=1;j<cols;j++){
        const values=data.map((row,i)=>{
          const n=M.number(row[j]);
          if(n===null)throw Error(t('Escriu un nombre a ','Enter a number in ')+M.column(j)+(i+2)+'.');
          return n;
        });
        chart.series.push({name:grid[0][j]||M.column(j),values});
        if(kind==='pie'||kind==='doughnut')break;
      }
      if(s.chart?.num_format)chart.num_format=s.chart.num_format;
      next.chart=chart;
    }
    return next;
  }
  function open({box,edit,t,ctl,slides,paint,onclose}){
    const {button,element:el}=window.gregalDocWorkspace;
    const id=ctl.current,source=slides.get(id),slide=source.slide;
    let rows=rowsOf(slide,t);
    const dlg=el('dialog','dx-form-dialog dx-data-dialog');
    const heading=t('Taules i gràfics','Tables and charts');
    dlg.setAttribute('aria-label',heading);
    const head=el('header','dx-pop-head'),form=el('form','dx-data-form');
    const aside=el('aside','dx-form-preview'),preview=el('div','dx-proof');
    const table=el('div','dx-chart-grid'),kind=el('select'),title=el('input');
    const fresh=el('input'),note=el('p','dx-chart-tip'),err=el('p','dx-chart-error');
    const editExisting=!!(slide.chart||slide.table?.length);
    const useExisting=editExisting||(['blank','content','title_only'].includes(slide.layout)&&!slide.image&&!slide.bullets?.length&&!slide.body);
    const setLabel=(name,element)=>{
      const label=el('label','dx-chart-field');
      label.append(el('span','',name),element);form.append(label);
      return label;
    };
    head.append(el('h2','',heading),button('close',t('Tanca','Close'),()=>dlg.close()));
    aside.append(preview);dlg.append(head,aside,form);box.append(dlg);
    for(const [key,name] of [
      ['table',t('Taula','Table')],['column',t('Columnes','Columns')],['bar',t('Barres','Bars')],['line',t('Línies','Lines')],
      ['pie',t('Sectors','Pie')],['doughnut',t('Anell','Doughnut')]
    ])kind.append(new Option(name,key));
    if(editExisting)kind.append(new Option(t('Treu la taula o gràfic','Remove table or chart'),'remove'));
    kind.value=slide.chart?.type||(slide.table?.length?'table':'column');
    title.maxLength=160;title.value=slide.chart?.title||'';
    fresh.type='checkbox';fresh.checked=!useExisting;fresh.disabled=!useExisting;
    fresh.title=!useExisting?t('Es conservarà la diapositiva original.','The original slide will be kept.'):'';
    setLabel(t('Element','Item'),kind);
    const titleLabel=setLabel(t('Títol del gràfic','Chart title'),title);
    const freshLabel=setLabel(t('En una diapositiva nova','On a new slide'),fresh);
    const controls=el('div','dx-chart-tools');
    const plus=(name,run)=>button('insert',name,()=>{run();draw();},name);
    const minus=(name,run)=>button('delete',name,()=>{run();draw();});
    controls.append(
      plus(t('Fila','Row'),()=>{if(rows.length<121)rows.push(Array(rows[0].length).fill(''));}),
      minus(t('Treu la darrera fila','Remove last row'),()=>{if(rows.length>2)rows.pop();}),
      plus(t('Columna','Column'),()=>{if(rows[0].length<9)for(const row of rows)row.push('');}),
      minus(t('Treu la darrera columna','Remove last column'),()=>{if(rows[0].length>2)for(const row of rows)row.pop();})
    );
    const saveText=t('Aplica','Apply');
    const save=button('done',saveText,null,saveText);
    save.classList.add('gd-primary');save.type='submit';
    const footer=el('footer','dx-chart-tools');
    footer.append(button(null,t('Cancel·la','Cancel'),()=>dlg.close(),t('Cancel·la','Cancel')),save);
    err.setAttribute('role','alert');
    form.append(note,table,controls,err,footer);
    const get=()=>toSlide(fresh.checked?{layout:'content'}:slide,rows,kind.value,title.value.trim(),t);
    function refresh(){
      const remove=kind.value==='remove';
      if(remove)fresh.checked=false;
      titleLabel.hidden=kind.value==='table'||remove;
      table.hidden=controls.hidden=freshLabel.hidden=note.hidden=remove;
      note.textContent=['pie','doughnut'].includes(kind.value)?t('S’utilitza la primera sèrie.','Uses the first series.'):t('Pots enganxar un rang des d’un full de càlcul.','Paste a range from a spreadsheet.');
      try{paint(preview,get());save.disabled=false;err.textContent='';}
      catch(e){err.textContent=e.message;save.disabled=true;}
    }
    function draw(){
      if(rows.length>121||rows.some(r=>r.length>9)){
        err.textContent=t('El contingut és massa gran per a aquest editor.','This data exceeds the editor size limit.');
        save.disabled=true;return;
      }
      const cols=Math.max(...rows.map(r=>r.length));
      table.replaceChildren();table.style.setProperty('--dx-cols',cols);
      rows.forEach((row,i)=>{
        while(row.length<cols)row.push('');
        row.forEach((v,j)=>{
          const input=el('input',i===0?'dx-column-name':'');
          input.value=v;input.autocomplete='off';input.maxLength=500;input.setAttribute('aria-label',M.column(j)+(i+1));
          input.oninput=()=>{row[j]=input.value;refresh();};
          input.onpaste=e=>{
            const text=e.clipboardData?.getData('text/plain')||'';
            if(!/[\t\n\r]/.test(text))return;
            e.preventDefault();
            let pasted;
            try{pasted=M.delimited(text);}catch{pasted=[];}
            if(!pasted.length||pasted.length+i>121||pasted.some(r=>r.length+j>9)){
              err.textContent=t('Enganxa fins a 121 files i 9 columnes.','Paste up to 121 rows and 9 columns.');return;
            }
            if(i===0&&j===0)rows=pasted;
            else pasted.forEach((r,y)=>r.forEach((cell,x)=>{(rows[i+y]??=[])[j+x]=cell;}));
            draw();
          };
          table.append(input);
        });
      });
      refresh();
    }
    kind.onchange=title.oninput=fresh.onchange=refresh;
    form.onsubmit=async e=>{
      e.preventDefault();
      if(save.disabled)return;
      save.disabled=true;
      try{
        const next=get();
        if(!fresh.checked&&slides.get(id)?.version!==source.version)throw Error(t('La diapositiva ha canviat. Torna a obrir les dades.','Slide changed. Reopen this data.'));
        const ok=fresh.checked?await ctl.insert('content',next):await ctl.update(id,()=>next);
        if(ok)dlg.close();
        else err.textContent=t('No s’han desat els canvis.','Changes could not be saved.');
      }catch(e){err.textContent=e.message||String(e);}
      finally{save.disabled=false;}
    };
    dlg.onclose=()=>{onclose();dlg.remove();};
    draw();dlg.showModal();kind.focus();
    return dlg;
  }
  return {open,rowsOf,toSlide};
});
