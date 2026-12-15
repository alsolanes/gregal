// Spreadsheet controls. Only trusted, same-view clipboard tokens can bring
// formulas across cells. Plain text from other applications stays literal.
(function(root) {
  'use strict';
  function start({M,box,head,ref,tabs,notice,ctl,tx:t,edit,scroll}) {
    const {button,element}=root.gregalDocWorkspace;
    const {wrap,bar}=ctl, locale=t('ca-ES','en-GB');
    const abort=new AbortController(), {signal}=abort;
    const number=new Intl.NumberFormat(locale,{maximumFractionDigits:4});
    const rangeError=()=>edit.error(t('Selecciona com a màxim 50.000 cel·les.','Select at most 50,000 cells.'));
    let copied,previous,previousFilter,statsKey='',controls=[],dialog;
    box.classList.add('sx-sheet');
    const tools=element('div','sx-tools');
    tools.setAttribute('role','toolbar');tools.setAttribute('aria-label',t('Eines de càlcul','Spreadsheet tools'));
    const address=element('input','sx-address');
    address.spellcheck=false;address.autocomplete='off';address.maxLength=23;
    address.title=t('Ves a una cel·la o un rang (A1:B5)','Go to a cell or range (A1:B5)');
    address.setAttribute('aria-label',address.title);
    ref.replaceWith(address);
    head.insertBefore(element('span','sx-fx','fx'),bar);
    const ok=button('done',t('Desa la cel·la','Save cell'),()=>ctl.commit());
    const cancel=button('close',t('Cancel·la l’edició','Cancel edit'),ctl.cancel);
    head.append(cancel,ok);
    wrap.setAttribute('aria-label',t('Graella de dades','Data grid'));
    const chartPane=element('aside','sx-charts'),frame=element('div','sx-body');
    const foot=element('div','sx-foot'),caption=element('output','sx-stats');
    foot.append(tabs,caption);frame.append(wrap,chartPane);
    box.replaceChildren(tools,head,notice,frame,foot);

    const fmt=()=>ctl.active.formats?.[ctl.selected]||{};
    const safe=fn=>async(...args)=>{
      try{return await fn(...args);}
      catch(e){if(e instanceof RangeError)return rangeError();edit.error(String(e.message||e));}
    };
    const act=(run,focus=true)=>safe(async()=>{
      if(!await ctl.flush())return;
      if(await run()!==false&&focus&&!dialog)wrap.focus();
    });
    function group(...nodes){
      const g=element('div','sx-group');g.append(...nodes);tools.append(g);
    }
    function glyph(code,path,label,run,check,available) {
      const b=button(null,label,act(run));b.dataset.sx=code;
      if(path.startsWith('M')){
        const svg=document.createElementNS('http://www.w3.org/2000/svg','svg');
        svg.setAttribute('viewBox','0 0 24 24');svg.setAttribute('class','gd-icon');svg.setAttribute('aria-hidden','true');
        const p=document.createElementNS(svg.namespaceURI,'path');p.setAttribute('d',path);svg.append(p);b.append(svg);
      }else b.textContent=path;
      controls.push(()=>{
        if(check)b.setAttribute('aria-pressed',String(!!check()));
        b.disabled=ctl.busy||!!(available&&!available());
      });
      return b;
    }
    function choice(title,values,action) {
      const sel=element('select','sx-select');
      sel.setAttribute('aria-label',title);sel.title=title;
      for(const [key,text] of values)sel.append(new Option(text,key));
      if(action)sel.onchange=()=>{const v=sel.value;action(v);};
      return sel;
    }
    function menu(title,choices,fn){
      const sel=choice(title,[['',title],...choices],v=>{sel.value='';if(v)act(()=>fn(v))();});
      return sel;
    }
    const format=field=>{
      const formats={};
      for(const key of M.keys(ctl.area,ctl.filter)){
        const value={...(ctl.active.formats?.[key]||{}),...field};
        for(const [k,v] of Object.entries(value))if(!v)delete value[k];
        formats[key]=field?value:{};
      }
      return ctl.patch({formats});
    };
    const flip=key=>format({[key]:!fmt()[key]});
    const opt=(key,symbol,title)=>glyph(key,symbol,title,()=>flip(key),()=>fmt()[key]);
    const align=(value,icon,label)=>glyph(value,icon,label,()=>format({align:fmt().align===value?'':value}),()=>fmt().align===value);
    const color=(key,label)=>{
      const pick=element('label','sx-color sx-'+key);
      pick.append(element('span','',key==='color'?'A':'▰'));
      const input=element('input');
      input.type='color';input.value=key==='color'?'#164855':'#c3efe5';
      input.title=label;input.setAttribute('aria-label',label);
      const sync=()=>pick.style.setProperty('--swatch',input.value);
      sync();
      input.onchange=()=>{sync();act(()=>format({[key]:input.value}))();};
      controls.push(()=>{if(fmt()[key])input.value=fmt()[key];sync();});
      pick.append(input);return pick;
    };
    const num=choice(t('Format numèric','Number format'),[
      ['',t('Automàtic','Automatic')],['integer',t('Enter','Integer')],['decimal',t('Decimal','Decimal')],
      ['currency',t('Euros (€)','Euro (€)')],['percent',t('Percentatge','Percent')],['date',t('Data','Date')]
    ],v=>act(()=>format({number:v}))());
    num.dataset.sx='number';
    controls.push(()=>{num.value=fmt().number||'';});
    group(
      glyph('undo','M9 5l-6 6 6 6M4 11h10a6 6 0 0 1 6 6v2',t('Desfés','Undo')+' (Ctrl+Z)',()=>ctl.undo(),null,()=>ctl.canUndo()),
      glyph('redo','M15 5l6 6-6 6M20 11H10a6 6 0 0 0-6 6v2',t('Refés','Redo')+' (Ctrl+Y)',()=>ctl.undo('redo'),null,()=>ctl.canUndo('redo'))
    );
    group(num,opt('bold','B',t('Negreta','Bold')),opt('italic','I',t('Cursiva','Italic')),opt('underline','U',t('Subratllat','Underline')),
      color('color',t('Color del text','Text colour')),color('fill',t('Color de fons','Fill colour')),
      opt('border','M3 3h18v18H3zM3 12h18M12 3v18',t('Vores','Borders')));
    group(align('left','M4 5h16M4 10h10M4 15h16M4 20h12',t('Alinea a l’esquerra','Align left')),
      align('center','M4 5h16M7 10h10M4 15h16M6 20h12',t('Centra','Center')),
      align('right','M4 5h16M10 10h10M4 15h16M8 20h12',t('Alinea a la dreta','Align right')));
    group(
      menu(t('∑ Funció','∑ Function'),[['SUM',t('Suma','Sum')],['AVERAGE',t('Mitjana','Average')],['MIN',t('Mínim','Minimum')],['MAX',t('Màxim','Maximum')],['COUNT',t('Compta','Count')]],formula),
      glyph('fillDown','M4 4h16v6H4zM12 12v9m-4-4 4 4 4-4',t('Emplena cap avall','Fill down')+' (Ctrl+D)',fill,null,()=>ctl.area.bottom>ctl.area.top),
      glyph('filter','M3 4h18l-7 8v6l-4 2v-8z',t('Filtra les files','Filter rows')+' (Ctrl+Shift+L)',filter,()=>ctl.filter),
      glyph('sort','M6 4v16m-3-3 3 3 3-3M12 6h9M12 11h7M12 16h4',t('Ordena el rang','Sort range'),sort),
      glyph('summary','M3 4h18v16H3zM3 9h18M9 9v11M3 14h6m4-1h5l-3 2 3 2h-5',t('Taula resum','Summary table'),summary),
      glyph('chart','M4 20V4m0 16h17M9 16v-6m5 6V5m5 11v-4',t('Insereix un gràfic','Insert chart'),()=>chart(-1)),
      glyph('search','M17 10a7 7 0 1 1-14 0 7 7 0 1 1 14 0M15 15l6 6',t('Cerca al full','Find in sheet'),find)
    );
    const noFilter=()=>edit.error(t('Treu els filtres per fer aquesta operació a totes les files.','Clear filters to perform this operation on all rows.'));
    const structural=menu(t('Cel·les','Cells'),[
      ['above',t('Insereix files a sobre','Insert rows above')],['below',t('Insereix files a sota','Insert rows below')],
      ['left',t('Insereix columnes a l’esquerra','Insert columns left')],['right',t('Insereix columnes a la dreta','Insert columns right')],
      ['rows',t('Suprimeix files…','Delete rows…')],['cols',t('Suprimeix columnes…','Delete columns…')]
    ],where=>{
      if(ctl.filter)return noFilter();
      const a=ctl.area,cols=['left','right','cols'].includes(where);
      const n=cols?a.right-a.left+1:a.bottom-a.top+1;
      const start=cols?a.left+1:a.top;
      const after=['right','below'].includes(where);
      const remove=['cols','rows'].includes(where);
      const span=cols?M.column(a.left)+(n>1?'–'+M.column(a.right):''):a.top+(n>1?'–'+a.bottom:'');
      if(remove&&!confirm(cols?t('Vols suprimir les columnes '+span+' i totes les seves dades?','Delete columns '+span+' and all their data?'):t('Vols suprimir les files '+span+' i totes les seves dades?','Delete rows '+span+' and all their data?')))return false;
      return ctl.shift(cols?'column':'row',start+(after?n:0),remove?-n:n);
    });
    structural.dataset.sx='structure';
    group(structural,menu(t('Full','Sheet'),[
      ['print',t('Imprimeix la selecció…','Print selection…')],
      ...(root.gregalDesktop?.saveDocPDF?[['pdf',t('Desa la selecció en PDF…','Save selection as PDF…')]]:[]),
      ['name',t('Canvia el nom…','Rename…')],['freeze',t('Fixa o allibera la primera fila','Toggle frozen header')],
      ['fit',t('Ajusta l’amplada de les columnes','Fit column widths')],['clear',t('Esborra el format','Clear formatting')],
      ['prev',t('Mou a l’esquerra','Move left')],['next',t('Mou a la dreta','Move right')],
      ['remove',t('Esborra el full…','Delete sheet…')]
    ],v=>({
      print:()=>ctl.printArea(false,ctl.area),pdf:()=>ctl.printArea(true,ctl.area),
      name:rename,freeze:()=>ctl.patch({frozen:!ctl.active.frozen}),fit:()=>autoFit(ctl.area),clear:()=>format(null),
      prev:()=>ctl.move(-1),next:()=>ctl.move(1),
      remove:()=>{
        if(ctl.order.length<2)return edit.error(t('El llibre necessita un full.','Keep at least one sheet.'));
        if(confirm(t('Esborres «'+ctl.active.name+'» i les seves dades?','Delete “'+ctl.active.name+'” and its data?')))return ctl.drop();
      }
    })[v]()));

    function autoFit(area){
      const widths={};
      for(let c=area.left;c<=area.right;c++)widths[M.column(c)]=65;
      const canvas=document.createElement('canvas'),ctx=canvas.getContext('2d');
      ctx.font='500 14px "Segoe UI",sans-serif';
      for(const k of Object.keys(ctl.active.cells||{})){
        const p=M.parse(k);if(!p||p.c<area.left||p.c>area.right)continue;
        const col=M.column(p.c);
        widths[col]=Math.min(480,Math.max(widths[col],Math.ceil(ctx.measureText(M.display(ctl.active,k,locale)).width)+28));
      }
      return ctl.patch({widths});
    }
    function resizeGrip(th,c,width){
      const grip=element('span','sx-grip');
      grip.title=t('Arrossega per canviar l’amplada. Doble clic per ajustar-la.','Drag to resize. Double-click to fit.');
      grip.ondblclick=e=>{e.preventDefault();act(()=>autoFit({left:c,right:c}))();};
      grip.onpointerdown=e=>{
        if(e.button!==0)return;
        e.preventDefault();e.stopPropagation();
        const from=e.clientX;
        const col=M.column(c);
        grip.setPointerCapture(e.pointerId);
        let chosen=width;
        grip.onpointermove=ev=>{
          chosen=Math.max(52,Math.min(480,Math.round(width+ev.clientX-from)));
          grip.style.transform='translateX('+(chosen-width)+'px)';
        };
        grip.onpointerup=ev=>{
          grip.releasePointerCapture(ev.pointerId);
          grip.style.transform='';
          grip.onpointermove=null;
          if(chosen!==width)act(()=>ctl.patch({widths:{[col]:chosen}}))();
        };
        grip.onpointercancel=()=>{grip.style.transform='';grip.onpointermove=null;};
      };
      th.append(grip);
    }
    function selectRange(a){
      ctl.select({c:a.left,r:a.top},{c:a.right,r:a.bottom});
      wrap.focus();
    }
    address.onfocus=()=>address.select();
    address.onblur=()=>{address.value=M.label(ctl.area);};
    address.onkeydown=e=>{
      if(e.key==='Escape'){address.value=M.label(ctl.area);wrap.focus();return;}
      if(e.key!=='Enter')return;
      const range=M.rangeOf(address.value);
      if(!range)return edit.error(t('Escriu una cel·la o un rang, com B2 o A1:C10.','Enter a cell or range such as B2 or A1:C10.'));
      act(()=>selectRange(range))();
    };
    function fill(){
      if(ctl.area.top===ctl.area.bottom)return;
      return ctl.patch(M.fillDown(ctl.active,ctl.area,ctl.filter));
    }
    function formula(fn){
      const a=ctl.area;
      if(M.size(a)===1){
        bar.value='='+fn+'()';
        bar.oninput();bar.focus();bar.setSelectionRange(bar.value.length-1,bar.value.length-1);
        return false;
      }
      if(ctl.filter)return noFilter();
      if(M.size(a)>100000||a.bottom===M.LAST_ROW)throw new RangeError();
      const p={c:a.left,r:a.bottom+1};
      const dest=M.address(p);
      if(ctl.active.cells?.[dest]&&!confirm(t('Substitueixes el contingut de '+dest+'?','Replace the contents of '+dest+'?')))return;
      return ctl.patch({cells:{[dest]:'='+fn+'('+M.label(a)+')'}}).then(ok=>{if(ok)ctl.select(p);});
    }
    function pop(title,action,run){
      dialog?.close();
      const dlg=element('dialog','sx-popup');
      const form=element('form'),header=element('header');
      const close=()=>{dlg.close();if(!signal.aborted)wrap.focus();};
      header.append(element('h2','',title),button('close',t('Tanca','Close'),close));
      const body=element('section'),footer=element('footer');
      const submit=button(null,action,null,action);
      submit.classList.add('gd-primary');submit.type='submit';
      footer.append(button(null,t('Cancel·la','Cancel'),close,t('Cancel·la','Cancel')),submit);
      const hint=element('div','sx-hint');hint.setAttribute('role','alert');
      const target=ctl.active;
      const save=patch=>{
        if(target.id!==ctl.sheetID||target.version!==ctl.active.version){
          hint.textContent=t('El full ha canviat. Torna a obrir aquesta eina per veure les dades noves.','The sheet changed. Reopen this tool for the latest data.');
          return false;
        }
        return ctl.patch(patch,target.version);
      };
      form.onsubmit=async e=>{
        e.preventDefault();
        if(submit.disabled)return;
        submit.disabled=true;
        try{
          if(await run(save)!==false)close();
          else if(!hint.textContent)hint.textContent=t('No s’ha desat. Revisa les dades i torna-ho a provar.','Could not save. Check the data and try again.');
        }catch(e){hint.textContent=String(e.message||e);}
        finally{submit.disabled=false;}
      };
      const field=(label,node)=>{
        const line=element('label','sx-label');
        line.append(element('span','',label),node);body.append(line);
      };
      dlg.onclose=()=>{dlg.remove();if(dialog===dlg)dialog=null;};
      dlg.setAttribute('aria-label',title);
      form.append(header,body,hint,footer);dlg.append(form);box.append(dlg);dialog=dlg;
      return {field,body,close,footer,hint,submit,open:focus=>{dlg.showModal();focus?.focus();focus?.select?.();}};
    }
    function rename(){
      const name=element('input');name.required=true;name.maxLength=31;name.value=ctl.active.name;
      const p=pop(t('Canvia el nom del full','Rename sheet'),t('Canvia el nom','Rename'),save=>{
        if(!name.value.trim())throw new Error(t('Cal un nom.','Enter a name.'));
        return name.value.trim()===ctl.active.name||save({name:name.value.trim()});
      });
      p.field(t('Nom del full','Sheet name'),name);p.open(name);
    }
    const selectedData=()=>M.size(ctl.area)>1?ctl.area:M.rect({r:1,c:0},M.extent(ctl.active));
    const filterLine=element('div','sx-filter-line');
    filterLine.hidden=true;
    const filterCount=element('strong');
    filterCount.setAttribute('role','status');
    const editFilter=button(null,t('Modifica els filtres','Edit filters'),act(filter),t('Modifica','Edit'));
    const csv=button(null,t('Descarrega el rang visible en CSV','Download visible range as CSV'),act(()=>{
      const view=ctl.filter;
      if(!view)return;
      const data=M.visibleCSV(ctl.active,view);
      const url=URL.createObjectURL(new Blob(['\uFEFF',data],{type:'text/csv;charset=utf-8'}));
      const link=element('a');
      link.href=url;link.download='Gregal-'+M.label(view.area).replace(':','-')+'.csv';
      link.click();setTimeout(()=>URL.revokeObjectURL(url),2000);
    }),'↓ CSV');
    const unfilter=button('close',t('Treu tots els filtres','Clear all filters'),act(()=>ctl.setFilter(null)));
    filterLine.append(filterCount,editFilter,csv,unfilter);
    head.after(filterLine);
    const ops=[
      ['contains',t('Conté','Contains')],['excludes',t('No conté','Does not contain')],['starts',t('Comença per','Starts with')],
      ['eq',t('És igual a','Equals')],['ne',t('És diferent de','Does not equal')],
      ['gt','>'],['ge','≥'],['lt','<'],['le','≤'],
      ['empty',t('És buida','Is empty')],['filled',t('Té valor','Has a value')]
    ];
    const filterLabel=v=>number.format(v.matches)+t(' de ',' of ')+number.format(v.total)+t(' files',' rows');
    function showFilter(v){
      filterLine.hidden=!v;
      if(!v)return;
      const detail=M.label(v.area)+' · '+v.options.rules.map(q=>
        M.column(q.col)+' '+ops.find(([op])=>op===q.op)?.[1]+' '+q.input).join(' · ');
      filterCount.textContent=filterLabel(v)+'   ·   '+detail;
      filterCount.title=filterCount.textContent;
      csv.disabled=M.visibleSize(v.area,v)>M.LIMIT;
    }
    function filter(){
      const old=ctl.filter?.options;
      const area=old?.area||selectedData();
      if(area.top===area.bottom)return edit.error(t('Selecciona la capçalera i alguna fila amb dades.','Select the header and at least one data row.'));
      if(area.bottom-area.top>M.LIMIT||area.right-area.left>=512)
        return edit.error(t('Selecciona un rang de fins a 50.000 files i 512 columnes.','Select up to 50,000 rows and 512 columns.'));
      const cols=[];
      for(let c=area.left;c<=area.right;c++){
        const key=M.column(c),value=M.display(ctl.active,key+area.top,locale);
        cols.push([String(c),key+(value?' · '+String(value).slice(0,60):'')]);
      }
      const conditions=[],source=ctl.active;
      const dialogTitle=t('Filtra les files','Filter rows');
      const info=element('p','sx-filter-info',M.label(area)+' · '+t(
        'La primera fila és la capçalera. Les files han de complir totes les condicions.',
        'The first row contains headers. Rows must meet all the conditions.'));
      const preview=element('output','sx-filter-result');
      preview.setAttribute('aria-live','polite');
      const add=button(null,t('Afegeix una condició','Add a condition'),()=>make(),t('＋ Condició','＋ Condition'));
      const build=()=>({area,rules:conditions.map(({col,op,input})=>({
        col:Number(col.value),op:op.value,input:input.hidden?'':input.value.trim()
      }))});
      const p=pop(dialogTitle,t('Filtra','Apply'),()=>{
        if(ctl.active!==source)throw Error(t('El full ha canviat. Torna a obrir els filtres.','The sheet changed. Reopen filters.'));
        const options=build();
        M.filterRows(source,options,locale);
        return ctl.setFilter(options);
      });
      const lines=element('div','sx-conditions'),bottom=element('div','sx-filter-info');
      bottom.append(add,preview);
      dialog.classList.add('sx-filter-dialog');
      p.body.append(info,lines,bottom,element('p','sx-filter-note',t(
        'La vista només canvia aquí. Les fórmules i els fitxers d’Excel o Calc mantenen totes les files. Pots descarregar les visibles en CSV.',
        'This view is private. Formulas and Excel or Calc downloads keep all rows. You can save the visible rows as CSV.')));
      let timer;
      function update(){
        clearTimeout(timer);
        if(!lines.isConnected)return;
        try{
          const view=M.filterRows(source,build(),locale);
          preview.textContent=filterLabel(view);
          p.submit.disabled=false;
        }catch(e){
          p.submit.disabled=true;
          preview.textContent=e.message==='number'?t('Escriu un nombre','Enter a number'):t('Cal un valor','Enter a value');
        }
      }
      function make(rule={}){
        const line=element('div','sx-rule');
        const col=choice(t('Columna','Column'),cols),op=choice(t('Condició','Condition'),ops);
        col.value=String(rule.col??Math.max(area.left,Math.min(area.right,ctl.sel.c)));
        op.value=rule.op||'contains';
        const input=element('input');
        input.maxLength=160;
        input.value=rule.input||'';
        input.placeholder=t('Valor','Value');input.setAttribute('aria-label',input.placeholder);
        const change=()=>{
          input.hidden=op.value==='empty'||op.value==='filled';
          update();
        };
        op.onchange=col.onchange=change;
        input.oninput=()=>{
          clearTimeout(timer);
          timer=setTimeout(update,95);
        };
        const item={col,op,input},remove=button('close',t('Treu la condició','Remove condition'),()=>{
          conditions.splice(conditions.indexOf(item),1);line.remove();
          add.disabled=false;
          lines.firstElementChild.querySelector('button').disabled=conditions.length===1;
          update();
        });
        conditions.push(item);
        line.append(col,op,input,remove);lines.append(line);
        add.disabled=conditions.length===5;
        lines.firstElementChild.querySelector('button').disabled=conditions.length===1;
        change();
        if(dialog.open)input.focus();
      }
      for(const rule of old?.rules||[{}])make(rule);
      const first=conditions[0];
      p.open(first.input.hidden?first.col:first.input);
    }
    function sort(){
      if(ctl.filter)return noFilter();
      const a=selectedData();
      if(M.size(a)>M.LIMIT)return rangeError();
      if(a.bottom===a.top)return edit.error(t('Selecciona almenys dues files.','Select at least two rows.'));
      const list=[];
      for(let c=a.left;c<=a.right;c++){
        const key=M.column(c),val=M.display(ctl.active,key+a.top,locale);
        list.push([String(c),key+(val?' · '+String(val).slice(0,40):'')]);
      }
      const col=choice(t('Columna','Column'),list);
      col.value=String(ctl.sel.c>=a.left&&ctl.sel.c<=a.right?ctl.sel.c:a.left);
      const dir=choice(t('Ordre','Order'),[['1',t('Ascendent','Ascending')],['-1',t('Descendent','Descending')]]);
      const first=element('input');first.type='checkbox';first.checked=a.top===1&&a.bottom>2;
      const p=pop(t('Ordena el rang','Sort range')+' · '+M.label(a),t('Ordena','Sort'),async save=>{
        const ok=await save(M.sortRows(ctl.active,a,Number(col.value),Number(dir.value),first.checked,locale));
        if(ok)selectRange(a);
        return ok;
      });
      p.field(t('Ordena per','Sort by'),col);p.field(t('Ordre','Order'),dir);
      p.field(t('La primera fila és una capçalera','First row contains headers'),first);
      p.open(col);
    }
    const needs=t('Selecciona les dades incloent-hi capçaleres i una primera columna amb les etiquetes. Pots triar d’1 a 8 sèries i fins a 500 files.','Include a header and labels in the first column. Choose 1–8 data series and up to 500 rows.');
    function draw(host,config){
      const data=M.series(ctl.active,config,ctl.filter);
      if(!data){host.textContent=ctl.filter?t('Cap dada numèrica visible al rang.','No visible numbers in the range.'):needs;return false;}
      // Use the presentation renderer, which escapes every label and title.
      // Keep screen labels legible without changing the saved data range.
      const clip=(s,n)=>s.length>n?s.slice(0,n-1)+'…':s;
      data.title=clip(data.title,48);
      for(const row of data.series)row.name=clip(row.name,16);
      if(data.type==='pie'&&data.categories.length>16){
        host.textContent=t('Fes servir un màxim de 16 porcions o tria un altre tipus de gràfic.','Use up to 16 slices or choose a different chart type.');
        return false;
      }
      const step=Math.ceil(data.categories.length/(data.type==='pie'?16:6));
      data.categories=data.categories.map((s,i)=>i%step?'':clip(s,data.categories.length<=4||data.type==='bar'?12:8));
      host.innerHTML=root.gregalDeckView.chartSVG(data,430,data.type==='pie'?355:300,true);
      return true;
    }
    function summary(){
      root.gregalSheetSummary.open({sheet:ctl.active,source:selectedData(),filter:ctl.filter,locale,
        element,t,pop,choice,selectRange});
    }
    function chart(index){
      const all=[...(ctl.active.charts||[])],old=all[index];
      if(!old&&all.length>=12)return edit.error(t('Ja hi ha 12 gràfics al full.','This sheet already has 12 charts.'));
      const title=element('input');title.maxLength=160;
      title.value=old?.title||'';
      const range=element('input');range.maxLength=23;
      range.value=old?.range||M.label(selectedData());
      const type=choice(t('Tipus','Type'),[['column',t('Columnes','Columns')],['line',t('Línies','Lines')],['bar',t('Barres','Bars')],['pie',t('Sectors','Pie')]]);
      type.value=old?.type||'column';
      const get=()=>({title:title.value.trim(),type:type.value,range:M.rangeOf(range.value)?M.label(M.rangeOf(range.value)):''});
      let remove=false;
      const p=pop(old?t('Edita el gràfic','Edit chart'):t('Insereix un gràfic','Insert chart'),old?t('Desa','Save'):t('Insereix','Insert'),save=>{
        const next=[...all];
        if(remove)next.splice(index,1);
        else next[old?index:next.length]=get();
        remove=false;
        return save({charts:next});
      });
      const preview=element('div','sx-plot');
      const update=()=>{p.submit.disabled=!draw(preview,get());};
      for(const el of [title,type,range])el.oninput=update;
      p.field(t('Títol','Title'),title);p.field(t('Rang','Range'),range);p.field(t('Tipus','Type'),type);
      if(old)p.footer.prepend(button('delete',t('Esborra el gràfic','Remove chart'),()=>{
        remove=true;p.submit.disabled=false;p.submit.form.requestSubmit();
      }));
      p.body.append(preview);update();p.open(title);
    }
    function bigChart(config) {
      const area=element('div','sx-plot');
      const p=pop(config.title||config.range,t('Descarrega en PNG','Download PNG'),async()=>{
        const svg=area.querySelector('svg');
        const src=svg.cloneNode(true);
        src.setAttribute('width',svg.viewBox.baseVal.width);
        src.setAttribute('height',svg.viewBox.baseVal.height);
        src.setAttribute('font-family','Arial, sans-serif');
        const url=URL.createObjectURL(new Blob([new XMLSerializer().serializeToString(src)],{type:'image/svg+xml'}));
        try{
          const source=new Image();source.src=url;await source.decode();
          const canvas=element('canvas');canvas.width=source.naturalWidth*4;canvas.height=source.naturalHeight*4;
          const g=canvas.getContext('2d');g.fillStyle='white';g.fillRect(0,0,canvas.width,canvas.height);
          g.drawImage(source,0,0,canvas.width,canvas.height);
          const link=element('a');link.download='Gregal-'+config.range.replace(':','-')+'.png';
          link.href=canvas.toDataURL();link.click();
        }finally{URL.revokeObjectURL(url);}
      });
      p.submit.disabled=!draw(area,config);
      p.body.append(area);
      dialog.classList.add('sx-enlarged');
      p.open();
    }
    function find(){
      if(dialog)return;
      const q=element('input'),hits=element('div','sx-found');
      q.type='search';q.maxLength=200;
      let first;
      const p=pop(t('Cerca al full','Find in sheet'),t('Ves-hi','Go to'),()=>{
        if(!first)return false;
        ctl.select(M.parse(first));
      });
      p.field(t('Valor o fórmula','Value or formula'),q);p.body.append(hits);
      const search=()=>{
        const s=q.value.trim().toLocaleLowerCase(locale);
        first=null;hits.replaceChildren();
        if(s){
          for(const [k,v] of Object.entries(ctl.active.cells||{})){
            if(ctl.filter&&!ctl.filter.has(M.parse(k).r))continue;
            const label=M.display(ctl.active,k,locale);
            if(![v,label].some(text=>String(text).toLocaleLowerCase(locale).includes(s)))continue;
            first??=k;
            const name=k+' · '+String(label).slice(0,120);
            hits.append(button(null,name,()=>{p.close();ctl.select(M.parse(k));},name));
            if(hits.children.length===100)break;
          }
          if(!first)hits.textContent=t('Cap coincidència.','No matches.');
        }
        p.submit.disabled=!first;
      };
      q.oninput=search;search();p.open(q);
    }
    function refresh(){
      if(signal.aborted)return;
      const data=ctl.active,a=ctl.area,label=M.label(a),view=ctl.filter,updated=previous!==data||previousFilter!==view;
      if(document.activeElement!==address)address.value=label;
      if(updated||statsKey!==label){
        const summary=M.size(a)>1?M.stats(data,a,view):null;
        const parts=[];
        if(summary&&!summary.limited){
          parts.push(t('Valors','Values')+' '+number.format(summary.used));
          if(summary.count)parts.push(t('Mitjana','Mean')+' '+number.format(summary.average),t('Suma','Sum')+' '+number.format(summary.sum));
        }else if(!summary&&data.frozen)parts.push(t('Primera fila fixada','Header frozen'));
        caption.textContent=parts.join('   ·   ');
        statsKey=label;
      }
      if(updated){
        previousFilter=view;
        showFilter(view);
        chartPane.replaceChildren();
        const charts=data.charts||[];
        chartPane.hidden=charts.length===0;
        charts.forEach((v,i)=>{
          const card=element('article','sx-card'),plot=element('div','sx-plot');
          draw(plot,v);
          const change=button('rename',t('Edita el gràfic','Edit chart'),act(()=>chart(i)),v.range);
          const line=element('div','sx-actions');
          const expand=button(null,t('Mostra el gràfic gran','Expand chart'),()=>bigChart(v),'↗');
          line.append(change,expand);card.append(plot,line);chartPane.append(card);
        });
        previous=data;
      }
      for(const check of controls)check();
      for(const item of tools.querySelectorAll('select,input'))item.disabled=ctl.busy;
    }
    function key(e){
      if(!(e.ctrlKey||e.metaKey)||e.altKey)return false;
      const action={
        l:e.shiftKey?(ctl.filter?()=>ctl.setFilter(null):filter):null,
        a:()=>selectRange(M.rect({r:1,c:0},M.extent(ctl.active))),
        b:()=>flip('bold'),u:()=>flip('underline'),i:()=>flip('italic'),d:fill,
        z:()=>ctl.undo(e.shiftKey?'redo':'undo'),y:()=>ctl.undo('redo')
      }[e.key.toLowerCase()];
      if(!action)return false;
      e.preventDefault();e.stopPropagation();
      if(!ctl.busy)act(action)();
      return true;
    }
    const tokenType='application/x-gregal-cells';
    for(const mode of ['copy','cut'])wrap.addEventListener(mode,safe(e=>{
      if(!e.clipboardData||ctl.dirty)return;
      e.preventDefault();
      const cut=mode==='cut',token=Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-');
      const data=M.clipboard(ctl.active,ctl.area,ctl.filter);
      e.clipboardData.setData('text/plain',data.text);
      e.clipboardData.setData(tokenType,token);
      copied={...data,token,cut};
      if(cut)return ctl.clear();
    }),{signal});
    wrap.addEventListener('paste',safe(async e=>{
      if(!e.clipboardData||ctl.dirty||!e.clipboardData.types.includes('text/plain'))return;
      e.preventDefault();
      const raw=e.clipboardData.getData('text/plain'),token=e.clipboardData.getData(tokenType);
      const at=ctl.sel,id=ctl.sheetID;
      const {patch,end}=M.paste(at,raw,token&&token===copied?.token?copied:null,ctl.filter);
      if(await ctl.patch(patch)&&ctl.sheetID===id&&ctl.sel===at)ctl.select(at,end);
    }),{signal});
    function print(area){
      const sheet=ctl.active,used=M.extent(sheet),range=area||M.rect({r:1,c:0},used);
      if(M.visibleSize(range,ctl.filter)>M.LIMIT)throw Error(t(
        'L’àrea té més de 50.000 cel·les. Selecciona un rang més petit i tria «Full › Imprimeix la selecció».',
        'The print area exceeds 50,000 cells. Select a smaller range and choose “Sheet › Print selection”.'));
      const page=element('div','gd-print-bands');
      const bands=M.printBands(sheet,range);
      for(const band of bands){
        const part=element('div','gd-part'),heading=element('h2','',sheet.name);
        const first=band[0].c,last=band.at(-1).c;
        const label=bands.length===1?M.label(range):
          (band[1]?.c>first+1?M.column(first)+' · '+M.column(band[1].c):M.column(first))+' – '+M.column(last);
        heading.append(element('span','',label));
        part.append(heading);
        if(ctl.filter)part.append(element('p','',area?t('Files visibles','Visible rows'):filterCount.textContent));
        const table=element('table','gd-print-sheet'),cols=element('colgroup');
        const header=element('thead'),body=element('tbody');
        const width=band.reduce((n,k)=>n+k.width,0);
        table.style.width=Math.min(100,Math.max(27,width/10))+'%';
        for(const col of band){
          const track=element('col');
          track.style.width=100*col.width/width+'%';
          cols.append(track);
        }
        for(const r of M.rowsOf(range,ctl.filter)){
          const row=element('tr'),top=r===1&&sheet.frozen;
          for(const {c} of band){
            const k=M.column(c)+r,format=sheet.formats?.[k]||{};
            const td=element(top?'th':'td','',M.display(sheet,k,locale));
            const s=td.style;
            if(format.bold)s.fontWeight='700';
            if(format.italic)s.fontStyle='italic';
            if(format.underline)s.textDecoration='underline';
            if(format.color)s.color=format.color;
            if(format.fill)s.backgroundColor=format.fill;
            if(format.border)s.border='1px solid #54616d';
            s.textAlign=format.align||(M.number(M.value(sheet,k))!==null?'right':'left');
            row.append(td);
          }
          (top?header:body).append(row);
        }
        table.append(cols,header,body);part.append(table);page.append(part);
      }
      if(!area)for(const plot of chartPane.querySelectorAll('.sx-plot svg.slide-chart-svg')){
        const pic=plot.cloneNode(true);
        pic.style.cssText='max-width:100%;width:149mm;display:block;margin:5mm auto 0;break-inside:avoid';
        page.append(pic);
      }
      return page;
    }
    const observer=new ResizeObserver(scroll);observer.observe(wrap);
    return {
      show:refresh,key,print,rename:act(rename),resizeGrip,find:act(find),refresh,
      destroy(){
        abort.abort();dialog?.close();observer.disconnect();
        box.classList.remove('sx-sheet');
      }
    };
  }
  root.gregalSheetTools={start};
})(window);
