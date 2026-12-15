import { pagesOf } from './design-pages.js';
import { paint, canvasFile, preparePhotos } from './design-render.js';
import { presentationWriter } from './design-presentation.js';

// Only include visible artwork in downloads. Keep browser memory bounded by
// rendering pages sequentially, with one shared pool of current-page bitmaps.
export async function exportPackage(source,assets,t,kind,transparent){
  const dlg=document.createElement('dialog');
  const pages=pagesOf(source),slides=kind==='pptx'||kind==='pptxFlat';
  dlg.className='design-copy design-package';
  const name=slides?'PowerPoint':'PNG · ZIP';
  dlg.setAttribute('aria-label',name);
  dlg.innerHTML=`<strong>${name}</strong><progress max="1" value="0"></progress>
    <div class="dc-foot"><span role="status"></span><button>${t('Atura','Cancel')}</button></div>`;
  document.body.append(dlg);dlg.showModal();
  const cancel=new AbortController(),{signal}=cancel;
  const status=dlg.querySelector('[role=status]'),progress=dlg.querySelector('progress');
  const canvas=document.createElement('canvas');
  const stop=()=>{cancel.abort();dlg.close();};
  dlg.querySelector('button').onclick=stop;
  dlg.oncancel=stop;
  try{
    status.textContent=t('Preparant la descàrrega…','Preparing download…');
    if(!window.JSZip)await import('./vendor/jszip.min.js');
    const zip=new window.JSZip();
    const slide=slides?await presentationWriter(zip,source,pages.length,signal,kind==='pptxFlat'):null;
    let size=0;
    for(const [i,page] of pages.entries()){
      signal.throwIfAborted();
      status.textContent=t('Pàgina ','Page ')+(i+1)+' / '+pages.length;
      const pictures=await preparePhotos(page,assets);
      signal.throwIfAborted();
      if(slide)await slide(page,i,pictures);
      else{
        paint(canvas,page,pictures,page.width,transparent);
        const file=await canvasFile(canvas);
        size+=file.size;
        if(size>192*1024*1024)throw Error('file-limit');
        zip.file(String(i+1).padStart(2,'0')+'.png',file);
      }
      progress.value=.85*(i+1)/pages.length;
    }
    signal.throwIfAborted();
    status.textContent=t('Empaquetant…','Packaging…');
    const mimeType=slides?'application/vnd.openxmlformats-officedocument.presentationml.presentation':'application/zip';
    const result=await zip.generateAsync({type:'blob',mimeType,compression:'STORE'},m=>{progress.value=.85+.0015*m.percent;});
    return signal.aborted?null:result;
  }catch(e){
    if(signal.aborted)return null;
    throw Error(e.message==='file-limit'?'file-limit':'export');
  }finally{canvas.width=canvas.height=1;dlg.close();dlg.remove();}
}
