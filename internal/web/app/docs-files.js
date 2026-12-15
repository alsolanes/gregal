// Local file choices for the editor and its library. No file handles or disk
// paths are kept after an import or sent from a renderer to the main process.
const plain=['txt','md','csv','tsv'];
export const importTypes='.docx,.docm,.dotx,.dotm,.pptx,.pptm,.potx,.potm,.xlsx,.xlsm,.xltx,.xltm,.odt,.ods,.odp,.txt,.csv,.tsv,.md';
const allowed=new Set(importTypes.split(',').map(ext=>ext.slice(1)));
const office={doc:'docx',sheet:'xlsx',deck:'pptx'};
const colors={doc:'blue',sheet:'green',deck:'orange'};
const extension=file=>/\.([a-z0-9]+)$/i.exec(file.name)?.[1]?.toLowerCase()||'';
const tone=ext=>/^(?:xl|ods|csv|tsv)/.test(ext)?'green':/^(?:p[pv]|pot|odp)/.test(ext)?'orange':ext==='pdf'?'red':'blue';
const size=n=> n>1048575 ? (n/1048576).toFixed(1)+' MB' : Math.max(1,Math.ceil(n/1024))+' kB';

export function importIssue(file,t){
  const ext=extension(file);
  if(!allowed.has(ext))return t('Format no admès','Unsupported file type');
  const limit=plain.includes(ext)?8:50;
  if(file.size>limit*1048576)return t(`Supera els ${limit} MB`,`Larger than ${limit} MB`);
  return '';
}

export function exportOptions(kind,t,nativePDF){
  const items={
    doc:[
      ['docx','Microsoft Word',t('Text, estils, imatges i pàgines','Text, styles, images and pages')],
      ['odt','LibreOffice Writer','OpenDocument'],
      ['md','Markdown',t('Amb marques de format','With formatting marks')],
      ['txt',t('Text pla','Plain text'),'UTF-8'],
    ],
    sheet:[
      ['xlsx','Microsoft Excel',t('Fulls, fórmules i gràfics','Sheets, formulas and charts')],
      ['ods','LibreOffice Calc',t('Fulls, fórmules i gràfics','Sheets, formulas and charts')],
      ['csv',t('Valors amb comes','Comma-separated values'),t('Totes les files del full actual','All rows in this sheet')],
      ['tsv',t('Valors amb tabuladors','Tab-separated values'),t('Totes les files del full actual','All rows in this sheet')],
    ],
    deck:[
      ['pptx','Microsoft PowerPoint',t('Diapositives i notes','Slides and notes')],
      ['odp','LibreOffice Impress',t('Textos, taules i figures','Text, tables and shapes')],
    ],
  }[kind]||[];
  if(items.length)items.push(['pdf',nativePDF?t('Desa en PDF','Save as PDF'):t('Imprimeix o desa en PDF','Print or save as PDF'),t('Mantén la composició per compartir o imprimir','Keep the layout for sharing or printing')]);
  return items;
}

export function saveError(code,ext,t){
  switch(code){
    case 'extension':return t(`Desa el fitxer amb l’extensió .${ext}.`,`Use a .${ext} extension.`);
    case 'version':return t('El document ha canviat mentre triaves on desar-lo. Revisa els canvis i torna-ho a provar.','The document changed while choosing a destination. Review the changes and try again.');
    case 'changed':return t('Algú ha modificat el fitxer de destinació. Tria un altre nom per conservar les dues còpies.','The destination file has changed. Choose a new name to keep both copies.');
    case 'large':return t('La còpia supera els 128 MB. Redueix les imatges o desa el document des del navegador.','The copy exceeds 128 MB. Reduce the image size or save in the browser.');
    case 'export':return t('No s’ha pogut convertir el document. Revisa la connexió i el format.','Conversion failed. Check your connection and file format.');
    default:return t('No s’ha pogut desar la còpia. Comprova els permisos o tria una altra carpeta.','Could not save the copy. Check permissions or choose another folder.');
  }
}

function modal(pane,t,title,ui,signal){
  const {element:el,button}=ui;
  const dialog=el('dialog','gd-files');
  dialog.setAttribute('aria-labelledby','gd-files-title');
  const head=el('div','gf-head'),heading=el('h2','',title);
  heading.id='gd-files-title';
  const close=button('close',t('Tanca','Close'),()=>dialog.close());
  head.append(heading,close);dialog.append(head);
  const remove=()=>{signal.removeEventListener('abort',destroy);dialog.remove();};
  const destroy=()=>{dialog.close();remove();};
  signal.addEventListener('abort',destroy,{once:true});
  dialog.addEventListener('close',remove,{once:true});
  pane.append(dialog);
  return {dialog,close,destroy};
}

export function chooseExport({pane,t,name,kind,ui,signal,save,pdf}){
  if(signal.aborted||document.querySelector('dialog[open]'))return;
  const {element:el,icon}=ui;
  const {dialog,destroy}=modal(pane,t,t('Desa una còpia','Save a copy'),ui,signal);
  const label=el('div','gf-subject',name);
  const choices=el('div','gf-formats');
  for(const [ext,title,detail] of exportOptions(kind,t,pdf)){
    const b=el('button','gf-card');
    b.type='button';b.dataset.format=ext;
    const mark=el('span','gf-mark',ext.toUpperCase());
    mark.dataset.tint=ext==='pdf'?'red':colors[kind];
    const desc=el('span','gf-desc');
    desc.append(el('strong','',title),el('small','',detail));
    b.append(mark,desc,icon('right'));
    b.onclick=()=>{destroy();save(ext);};
    choices.append(b);
  }
  dialog.append(label,choices,el('p','gf-note',t(
    'L’edició continua a Gregal. Els comentaris i l’historial queden aquí. En convertir el document alguns elements poden canviar.',
    'Keep editing in Gregal. Comments and version history stay here. Some elements may change during conversion.')));
  dialog.showModal();
  choices.querySelector(`[data-format="${office[kind]}"]`)?.focus();
}

// Batch import is intentionally sequential. It never submits invalid or
// unchecked files and doesn't repeat a POST on a lost response.
export function confirmImport({pane,t,files,ui,signal,scope,upload,finish}){
  if(signal.aborted||document.querySelector('dialog[open]'))return;
  const {element:el,button}=ui;
  const {dialog,close}=modal(pane,t,t('Importa fitxers','Import files'),ui,signal);
  const target=scope?t('Els meus documents','My documents'):t('Documents del projecte','Project documents');
  const lead=el('p','gf-note',t(`Es crearan còpies editables a «${target}». Es conservaran els originals.`,`Editable copies will be added to “${target}”. Original files are preserved.`));
  const list=el('div','gf-imports');
  const summary=el('span','gf-count');
  summary.setAttribute('role','status');
  const footer=el('div','gf-actions');
  const confirm=t('Importa','Import');
  const submit=button(null,confirm,start,confirm);
  submit.classList.add('gd-primary');
  let done=false,running=false,stop=false;
  const rows=files.map(file=>{
    const why=importIssue(file,t);
    const ext=extension(file);
    const status=el('small','',why||size(file.size));
    const label=el('label','gf-file');
    const check=el('input');check.type='checkbox';check.checked=!why;check.disabled=!!why;
    check.onchange=count;
    const mark=el('span','gf-mark',allowed.has(ext)?ext.toUpperCase():'—');mark.dataset.tint=tone(ext);
    const desc=el('span','gf-desc');desc.append(el('strong','',file.name),status);
    label.append(check,mark,desc);
    if(why)label.dataset.failed='true';
    list.append(label);
    return {file,status,check,label};
  });
  const saved=[];
  function count(){
    const n=rows.filter(r=>r.check.checked).length;
    summary.textContent=t(`${n} de ${files.length} seleccionats`,`${n} of ${files.length} selected`);
    submit.disabled=!n;
  }
  function stopAfter(){
    stop=true;
    summary.textContent=t('S’aturarà després del fitxer actual','Stopping after the current file');
  }
  dialog.oncancel=e=>{if(running){e.preventDefault();stopAfter();}};
  close.onclick=()=>running?stopAfter():dialog.close();
  dialog.addEventListener('close',()=>{if(!signal.aborted&&saved.length)finish(saved);},{once:true});
  async function start(){
    if(done){dialog.close();return;}
    if(running)return;
    const selected=rows.filter(r=>r.check.checked);
    if(!selected.length)return;
    running=true;submit.disabled=true;
    const stopButton=button(null,t('Atura','Stop'),stopAfter,t('Atura','Stop'));
    footer.replaceChildren(summary,stopButton);
    for(const row of rows)row.check.disabled=true;
    for(const [i,row] of selected.entries()){
      if(signal.aborted)return;
      if(stop){row.status.textContent=t('Omès','Skipped');continue;}
      summary.textContent=`${i+1} / ${selected.length}`;
      row.status.textContent=t('Important…','Importing…');
      row.label.scrollIntoView({block:'nearest'});
      try{
        saved.push(await upload(row.file));
        row.status.textContent=t('Importat','Imported');
        row.label.dataset.success='true';
      }catch(e){
        row.label.dataset.failed='true';
        row.status.textContent=String(e.message||e).slice(0,320);
      }
    }
    if(signal.aborted)return;
    running=false;done=true;
    if(saved.length===selected.length){dialog.close();return;}
    summary.textContent=t(`${saved.length} de ${selected.length} importats`,`${saved.length} of ${selected.length} imported`);
    const back=button(null,t('Fet','Done'),()=>dialog.close(),t('Fet','Done'));
    back.classList.add('gd-primary');
    footer.replaceChildren(summary,back);
    back.focus();
  }
  footer.append(summary,submit);
  count();dialog.append(lead,list,footer);dialog.showModal();
}

export function libraryDrop(pane,t,open){
  let depth=0;
  const clear=()=>{depth=0;pane.classList.remove('gf-over');};
  function active(e){
    return !pane.hidden&&pane.classList.contains('ds-at-home')&&e.dataTransfer?.types?.includes('Files');
  }
  for(const name of ['dragenter','dragover','dragleave','drop']){
    pane.addEventListener(name,e=>{
      if(!active(e)){if(depth)clear();return;}
      e.preventDefault();e.stopPropagation();
      if(name==='drop'){
        clear();
        const files=Array.from(e.dataTransfer.files||[]);
        if(files.length)open(files,true);
      }else if(name==='dragleave'){
        if(--depth<=0)clear();
      }else{
        if(name==='dragenter')depth++;
        e.dataTransfer.dropEffect='copy';
        pane.dataset.drop=t('Deixa anar els fitxers per importar-los','Drop files here to import');
        pane.classList.add('gf-over');
      }
    },{capture:true});
  }
  return clear;
}
