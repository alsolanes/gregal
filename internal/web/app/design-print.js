import { printPlan, cropMarks, PAPER, pagePDF, deflateCanvas } from './design-pdf.js';
import { paintRegion, preparePhotos } from './design-render.js';
import { pagesOf, pageIndex } from './design-pages.js';
import { coverage } from './design-photo.js';
import { changeFormat } from './design-model.js';
import { bounds } from './design-selection.js';

// A poster and the physical paper often have different aspect ratios.
// Reflow a copy at a fixed density independent of the selected print quality.
export function arrangePage(source,options) {
  const reflow=options.fit==='adapt';
  const geometry={...options,fit:reflow?'cover':options.fit};
  const base=printPlan(source,geometry);
  const doc=reflow?changeFormat(source,Math.round((base.imageWidth-2*base.margin)*8),
    Math.round((base.imageHeight-2*base.margin)*8)):source;
  const plan=reflow?printPlan(doc,{...geometry,orientation:base.width>base.height?'landscape':'portrait'}):base;
  const atRisk=doc.layers.filter(l=>{
    if(l.kind!=='text'||l.hidden||!l.text.trim()||!l.opacity)return false;
    const b=bounds(l);
    const left=plan.x-plan.bleed+b.x*plan.scale,top=plan.y-plan.bleed+b.y*plan.scale;
    const right=plan.width-left-b.w*plan.scale,bottom=plan.height-top-b.h*plan.scale;
    return Math.min(left,right,top,bottom)<Math.max(plan.margin,3)-.01;
  }).length;
  return {doc,plan,atRisk};
}

function draw(canvas,doc,assets,plan,preview) {
  const {mediaWidth,mediaHeight,imageWidth,imageHeight,border,bleed,x,y,artWidth,artHeight,margin}=plan;
  const w=preview?mediaWidth:imageWidth,h=preview?mediaHeight:imageHeight;
  const ratio=1240/Math.max(w,h);
  canvas.width=preview?Math.round(w*ratio):plan.pixelWidth;
  canvas.height=preview?Math.round(h*ratio):plan.pixelHeight;
  const c=canvas.getContext('2d',{alpha:false,willReadFrequently:!preview});
  c.save();
  c.scale(canvas.width/w,canvas.height/h);
  c.fillStyle='#ffffff';
  c.fillRect(0,0,w,h);
  c.save();
  if(preview)c.translate(border-bleed,border-bleed);
  c.beginPath();
  c.rect(margin,margin,imageWidth-2*margin,imageHeight-2*margin);
  c.clip();
  c.translate(x,y);
  c.beginPath();c.rect(0,0,artWidth,artHeight);c.clip();
  paintRegion(c,doc,assets,artWidth,artHeight);
  c.restore();
  if(preview&&bleed){
    c.strokeStyle='#15171a';
    c.lineWidth=.25;
    c.beginPath();
    for(const [x,y,a,b] of cropMarks(plan)){c.moveTo(x,y);c.lineTo(a,b);}
    c.stroke();
    c.setLineDash([1.5,1.5]);
    c.strokeStyle='#13151b99';
    c.strokeRect(border,border,plan.width,plan.height);
    c.lineDashOffset=1.5;
    c.strokeStyle='#ffffffbb';
    c.strokeRect(border,border,plan.width,plan.height);
  }
  c.restore();
}

function controls(t,count,current) {
  const options=entries=>entries.map(([key,text])=>`<option value="${key}">${text}</option>`).join('');
  const choice=(name,label,entries)=>`<label class="dd-choice">${label}<select name="${name}">${options(entries)}</select></label>`;
  return `<header><h2 id="ds-print-title">${t('PDF per imprimir','Print PDF')}</h2><small>PDF · RGB</small></header>
    <div class="dpc-stage"><canvas aria-label="${t('Vista prèvia del cartell','Poster preview')}"></canvas></div>
    <form class="dpc-sidebar">
      <section>
        ${count>1?choice('range',t('Pàgines','Pages'),[['all',t('Totes','All')+' ('+count+')'],['current',t('Actual','Current')+' ('+current+')']]):''}
        ${choice('paper',t('Paper','Paper'),Object.keys(PAPER).map(k=>[k,k.includes('×')?k+' cm':k]))}
        ${choice('orientation',t('Orientació','Orientation'),[['auto',t('Automàtica','Automatic')],['portrait',t('Vertical','Portrait')],['landscape',t('Horitzontal','Landscape')]])}
        ${choice('fit',t('Encaix','Layout'),[['contain',t('Mostra-ho tot','Fit entire design')],['adapt',t('Adapta les capes','Reflow layers')],['cover',t('Omple i retalla','Fill and crop')]])}
        ${choice('margin',t('Marge blanc','White margin'),[0,5,10,15].map(n=>[n,n+' mm']))}
        <label class="dd-bleed"><input type="checkbox" name="marks">${t('Sagnat de 3 mm i marques de tall','3 mm bleed and crop marks')}</label>
        <p data-hint></p>
      </section>
      <section>
        ${choice('dpi',t('Resolució','Resolution'),[[300,'300 ppi'],[150,'150 ppi']])}
        <h3 data-size></h3>
        <p data-pixels></p>
        <p data-quality></p>
        <p data-warning role="status"></p>
        <p data-help>${t('El PDF conté una imatge plana. Conserva el disseny per editar les capes.','The PDF contains a flat image. Keep the design to edit its layers.')}</p>
      </section>
    </form>
    <footer><button type="button" data-pdf="close">${t('Cancel·la','Cancel')}</button>
      <progress hidden max="1" aria-label="${t('Preparant el PDF','Preparing PDF')}"></progress>
      <button type="button" data-pdf="save">${t('Descarrega PDF','Download PDF')}</button></footer>`;
}

export function printDialog(source,assets,t) {
  const dlg=document.createElement('dialog');
  dlg.className='ds-crop ds-print';
  dlg.setAttribute('aria-labelledby','ds-print-title');
  const pages=pagesOf(source),index=pageIndex(source);
  dlg.innerHTML=controls(t,pages.length,index+1);
  const el=s=>dlg.querySelector(s);
  const canvas=el('canvas'),form=el('form'),fields=form.elements;
  const save=el('[data-pdf=save]'),progress=el('progress');
  const stop=new AbortController();
  const {signal}=stop;
  const pending=new Promise(resolve=>{
    dlg.onclose=()=>{stop.abort();dlg.remove();resolve(null);};
    el('[data-pdf=close]').onclick=()=>dlg.close();
    save.onclick=async()=>{
      if(save.disabled)return;
      save.disabled=true;
      for(const field of fields)field.disabled=true;
      progress.value=0;progress.hidden=false;
      const full=document.createElement('canvas');
      try{
        await document.fonts.ready;
        signal.throwIfAborted();
        const selected=fields.range?.value==='all'?pagesOf(doc):[doc];
        const rgb=[];
        let bytes=0;
        for(const [i,page] of selected.entries()){
          signal.throwIfAborted();
          const pictures=await preparePhotos(page,assets);
          signal.throwIfAborted();
          draw(full,page,pictures,plan,false);
          const compressed=await deflateCanvas(full,signal,fraction=>{progress.value=(i+fraction)/selected.length;});
          bytes+=compressed.length;
          if(bytes>192*1024*1024)throw Error('file-limit');
          rgb.push(compressed);
        }
        if(!signal.aborted&&dlg.open){
          resolve(pagePDF(plan,rgb));
          dlg.close();
        }
      }catch{
        if(!signal.aborted){
          for(const field of fields)field.disabled=false;
          save.disabled=false;
          progress.hidden=true;
          update();
          el('[data-warning]').textContent=t('No s’ha pogut crear el PDF. Prova amb 150 ppi.','Could not create the PDF. Try 150 ppi.');
        }
      }finally{full.width=full.height=1;}
    };
  });
  let plan,doc,atRisk;
  // Make crop and bleed explicit. Turning on bleed switches to full bleed,
  // while selecting a nonzero margin switches it back off.
  function update(){
    const options={paper:fields.paper.value,orientation:fields.orientation.value,
      margin:Number(fields.margin.value),fit:fields.fit.value,dpi:Number(fields.dpi.value),marks:fields.marks.checked};
    ({plan,doc,atRisk}=arrangePage(source,options));
    if(fields.range?.value==='all'&&!atRisk)atRisk=pages.some(p=>arrangePage(p,options).atRisk);
    el('[data-size]').textContent=`${plan.width} × ${plan.height} mm`;
    el('[data-pixels]').textContent=`${plan.pixelWidth} × ${plan.pixelHeight} px · ${plan.dpi} ppi`;
    el('[data-hint]').textContent=plan.bleed?
      t(`Tall per la línia discontínua. Paper total de ${plan.mediaWidth} × ${plan.mediaHeight} mm.`,
        `Trim along the dashed line. Total paper size ${plan.mediaWidth} × ${plan.mediaHeight} mm.`):
      t('El sagnat omple el paper i deixa espai per al tall.','Bleed fills the page and adds room for trimming.');
    el('[data-warning]').textContent=atRisk?
      t('Hi ha text a prop del tall o fora del paper. Revisa la vista prèvia.','Text is near the trim line or outside the page. Check the preview.'):
      fields.fit.value==='cover'&&plan.clipped?t('Es retallen les vores. Comprova els textos a la vista prèvia.','Edges will be trimmed. Check text in the preview.'):
      fields.fit.value==='adapt'?t('Les capes s’han ajustat al paper. L’original es conserva.','Layers fit the paper. The original is unchanged.'):'';
    const photos=doc.layers.filter(l=>l.kind==='photo'&&!l.hidden&&l.opacity>0&&assets.has(l.source));
    const lowest=Math.floor(Math.min(...photos.map(l=>25.4/(plan.scale*coverage(l,assets.get(l.source)).scale))));
    el('[data-quality]').textContent=lowest<150?
      t(`Una foto té ${lowest} ppi. Pot quedar poc nítida.`,`A photo has ${lowest} ppi and may appear soft.`):'';
    draw(canvas,doc,assets,plan,true);
  }
  fields.paper.value='A4';
  form.onchange=e=>{
    if(e.target===fields.marks&&fields.marks.checked){
      if(fields.fit.value==='contain')fields.fit.value='adapt';
      fields.margin.value='0';
    }
    if(fields.fit.value==='contain'||Number(fields.margin.value))fields.marks.checked=false;
    update();
  };
  form.onsubmit=e=>e.preventDefault();
  dlg.addEventListener('keydown',e=>{
    e.stopPropagation();
    if((e.ctrlKey||e.metaKey)&&e.key.toLowerCase()==='p')e.preventDefault();
  });
  document.body.append(dlg);
  try{update();dlg.showModal();fields.paper.focus();}
  catch(e){dlg.remove();throw e;}
  return pending;
}
