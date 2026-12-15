import { rowsFromText, sheetRows, tableOf, makeSeries } from './design-series.js';
import { pagesOf, MAX_PAGES } from './design-pages.js';
import { paint } from './design-render.js';
import { assetBudget, LIMITS } from './design-model.js';

export function seriesDialog(doc,assets,t,apply){
  const dlg=document.createElement('dialog');
  dlg.className='design-copy design-series';
  const name=t('Crea en sèrie','Bulk create');
  dlg.setAttribute('aria-label',name);
  dlg.innerHTML=`<div class="dc-top"><strong>${name}</strong><button data-close aria-label="${t('Tanca','Close')}">×</button></div>
    <div class="dc-grid">
      <div class="dc-preview">
        <canvas></canvas>
        <div class="se-nav" hidden><button data-prev aria-label="${t('Anterior','Previous')}">←</button><span></span><button data-next aria-label="${t('Següent','Next')}">→</button></div>
      </div>
      <div class="dc-fields">
        <strong>${t('Una pàgina per cada fila','One page per row')}</strong>
        <p>${t('Fes servir la pàgina actual com a plantilla. El resultat serà un projecte nou amb les capes editables.','Use this page as a template. The result will be a new editable project.')}</p>
        <div class="se-pair"><button data-upload>${t('Obre CSV o TSV','Open CSV or TSV')}</button>
          <button data-docs>Gregal Docs</button></div>
        <input hidden data-file type="file" accept=".csv,.tsv,text/plain">
        <select hidden data-workbook aria-label="${t('Llibre de càlcul','Workbook')}"></select>
        <select hidden data-sheet aria-label="${t('Full','Sheet')}"></select>
        <div class="se-paste">
          <label>${t('O enganxa una taula amb capçaleres','Or paste a table with headers')}
            <textarea data-data rows="3" maxlength="400000" placeholder="${t('Nom,Data,Lloc','Name,Date,Place')}"></textarea>
          </label>
          <div class="se-pair"><button data-example>${t('Exemple','Example')}</button>
            <button data-read>${t('Llegeix la taula','Read table')}</button></div>
        </div>
        <div class="se-map" hidden>
          <div class="se-range">
            <label>${t('Primera fila de dades','First data row')}<input data-start min="1" type="number"></label>
            <label>${t('Última','Last')}<input data-end min="1" type="number"></label>
          </div>
          <p>${t('Tria una columna per substituir un text. Pots combinar camps amb {{Nom}} i afegir-hi text fix.','Choose a column to replace text. Combine fields using {{Name}} and add fixed text.')}</p>
          <div class="dc-inputs"></div>
        </div>
      </div>
    </div>
    <div class="dc-foot"><span role="status"></span><button data-apply disabled>${t('Crea la sèrie','Create series')}</button></div>`;
  document.body.append(dlg);
  const $=sel=>dlg.querySelector(sel);
  const canvas=$('canvas'),status=$('[role=status]'),save=$('[data-apply]');
  const source=$('[data-data]'),first=$('[data-start]'),last=$('[data-end]'),nav=$('.se-nav');
  const books=$('[data-workbook]'),sheets=$('[data-sheet]'),model=window.gregalSheetModel;
  let table,prepared,index=0,controller,sheetList=[];
  const controls=new Map(),layers=doc.layers.filter(l=>l.kind==='text'&&!l.hidden&&!l.locked).sort((a,b)=>a.y-b.y);
  const render=page=>paint(canvas,page,assets,Math.max(1,Math.round(Math.min(800,1040*doc.width/doc.height))));
  function warn(key){
    const messages={
      mapping:t('Assigna una columna a una capa de text.','Assign a column to a text layer.'),
      columns:t('Revisa els noms de les columnes. Calen capçaleres úniques i sense buits.','Check column names. Use unique, non-empty headers.'),
      rows:t('Comprova el nombre de columnes i afegeix almenys una fila.','Check the column count and add at least one row.'),
      range:t('Tria entre 1 i 64 files vàlides.','Select between 1 and 64 valid rows.'),
      'too-long':t('Un text no cap a la capa. Escurça les dades.','Text is too long. Shorten the data.'),
      unknown:t('Un dels camps entre claus no correspon a cap columna.','One placeholder does not match any column.'),
      'file-limit':t('La sèrie és massa gran. Redueix les imatges.','Series too large. Reduce the image size.'),
      empty:t('No hi ha fulls als teus documents de Gregal.','No spreadsheets in your Gregal documents.'),
      size:t('Tria una taula de fins a 4 MB i 50.000 cel·les.','Use up to 4 MB and 50,000 cells.'),
    };
    status.textContent=messages[key]||t('No s’ha pogut llegir la taula.','Could not read the table.');
    save.disabled=true;nav.hidden=true;prepared=null;render(doc);
  }
  function show(){
    const pages=pagesOf(prepared);
    index=Math.max(0,Math.min(index,pages.length-1));
    render(pages[index]);
    nav.hidden=false;
    $('.se-nav span').textContent=`${index+1} / ${pages.length}`;
    $('[data-prev]').disabled=index===0;$('[data-next]').disabled=index===pages.length-1;
    save.disabled=false;
    status.textContent=`${pages.length} ${pages.length===1?t('pàgina','page'):t('pàgines','pages')} · ${t('Revisa els textos abans de crear.','Review the text before creating.')}`;
  }
  function preview(){
    try{
      const slots=new Map([...controls].map(([id,input])=>[id,input.value]));
      const start=first.valueAsNumber-1,count=last.valueAsNumber-start;
      prepared=makeSeries(doc,table,slots,start,count);
      assetBudget(prepared);show();
    }catch(e){warn(e.message);}
  }
  function reset(){
    controller?.abort();controller=null;
    table=prepared=null;controls.clear();save.disabled=true;
    index=0;$('.se-map').hidden=nav.hidden=true;
    status.textContent='';render(doc);
  }
  function setup(data){
    reset();
    table=tableOf(data);
    first.value=1;last.value=Math.min(table.rows.length,MAX_PAGES);
    first.max=last.max=table.rows.length;
    $('.se-map').hidden=false;
    const inputs=$('.dc-inputs');inputs.replaceChildren();
    for(const l of layers){
      const label=document.createElement('label');
      label.textContent=l.text.trim().slice(0,75)||t('Capa de text','Text layer');
      const select=document.createElement('select'),input=document.createElement('textarea');
      select.setAttribute('aria-label',label.textContent);
      select.add(new Option(t('Conserva el text','Keep text'),''));
      table.headers.forEach(h=>select.add(new Option(h,h)));
      input.rows=2;input.value=l.text;input.maxLength=LIMITS.text;
      input.setAttribute('aria-label',t('Patró per a ','Pattern for ')+label.textContent);
      select.onchange=()=>{input.value=select.value?`{{${select.value}}}`:l.text;preview();};
      input.oninput=()=>{
        select.value=table.headers.find(h=>input.value===`{{${h}}}`)||'';
        preview();
      };
      controls.set(l.id,input);
      const group=document.createElement('div');group.append(label,select,input);inputs.append(group);
    }
    preview();$('.se-map').scrollIntoView({block:'nearest'});
  }
  function paste(){
    reset();books.hidden=sheets.hidden=true;
    try{setup(rowsFromText(model,source.value));}catch(e){warn(e instanceof RangeError?'size':e.message);}
  }
  async function get(path){
    reset();controller=new AbortController();
    const {signal}=controller;
    status.textContent=t('Llegint els teus fulls…','Reading your spreadsheets…');
    const r=await window.gregal.api('/api/docs'+path+'?scope=mine',{signal});
    if(!r.ok)throw Error('documents');
    const result=await r.json();signal.throwIfAborted();return result;
  }
  $('[data-docs]').onclick=async()=>{
    books.hidden=sheets.hidden=true;
    try{
      const items=(await get('')).items.filter(d=>d.kind==='sheet');
      if(!items.length)throw Error('empty');
      status.textContent='';books.hidden=false;books.replaceChildren(new Option(t('Tria un llibre','Choose workbook'),''));
      for(const d of items)books.add(new Option(d.title,d.id));
      books.focus();
    }catch(e){if(e.name!=='AbortError')warn(e.message);}
  };
  books.onchange=async()=>{
    reset();sheets.hidden=true;
    if(!books.value)return;
    try{
      sheetList=(await get('/'+encodeURIComponent(books.value))).blocks;
      sheets.replaceChildren(...sheetList.map((s,i)=>new Option(s.name,String(i))));
      sheets.hidden=false;sheets.onchange();
    }catch(e){if(e.name!=='AbortError')warn(e.message);}
  };
  sheets.onchange=()=>{
    try{setup(sheetRows(model,sheetList[Number(sheets.value)],t('ca-ES','en-GB')));}
    catch(e){warn(e.message);}
  };
  $('[data-read]').onclick=paste;
  source.oninput=()=>{reset();books.hidden=sheets.hidden=true;};
  $('[data-example]').onclick=()=>{
    source.value=t('Nom,Data,Lloc\nNit de jazz,12 de juny,Girona\nSons del port,16 de juny,Palamós\nVeus a la plaça,21 de juny,Figueres',
      'Name,Date,Place\nJazz night,12 June,Girona\nHarbor sounds,16 June,Palamós\nOpen air choir,21 June,Figueres');
    paste();
    const sorted=[...layers].sort((a,b)=>b.size-a.size);
    const extras=[t('MÚSICA A LA FRESCA','OPEN-AIR MUSIC'),t('ENTRADA LLIURE','FREE ENTRY'),'21.30 H'];
    for(const [i,l] of sorted.entries()){
      const input=controls.get(l.id);
      if(!input)continue;
      input.previousSibling.value=table.headers[i]||'';
      input.value=i<3?`{{${table.headers[i]}}}`:(extras[i-3]||'');
    }
    preview();
  };
  $('[data-upload]').onclick=()=>$('[data-file]').click();
  $('[data-file]').onchange=async e=>{
    const f=e.target.files[0];e.target.value='';if(!f)return;
    reset();books.hidden=sheets.hidden=true;
    if(f.size>4*1024*1024){warn('size');return;}
    controller=new AbortController();
    const {signal}=controller;
    try{
      const text=await f.text();
      if(signal.aborted)return;
      source.value=text;paste();
    }catch{if(!signal.aborted)warn('rows');}
  };
  first.oninput=last.oninput=preview;
  $('[data-prev]').onclick=()=>{index--;show();};
  $('[data-next]').onclick=()=>{index++;show();};
  save.onclick=()=>{if(prepared){apply(prepared);dlg.close();}};
  $('[data-close]').onclick=()=>dlg.close();
  dlg.onclose=()=>{controller?.abort();dlg.remove();};
  dlg.onkeydown=e=>e.stopPropagation();
  dlg.showModal();render(doc);
}
