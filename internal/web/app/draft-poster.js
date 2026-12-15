  import { layer, newDesign, clamp } from './design-model.js';
  import { templates } from './design-templates.js';
  import { paint } from './design-render.js';

  // Artwork is borrowed from the local template. Every sample caption is
  // replaced rather than mixing an example date or venue into the new design.
  const editions={
    coast: {base:'#103444',ink:'#fff5dc',highlight:'#ff805b',align:'center',font:'classic',weight:400},
    record:{base:'#151e33',ink:'#fff8e9',highlight:'#ffcf4b',align:'left',font:'serif',weight:700,italic:true},
    ribbon:{base:'#1d33d7',ink:'#f7f5eb',highlight:'#f3ff54',align:'left',font:'display',weight:900},
    citrus:{base:'#124d3b',ink:'#ffebc1',highlight:'#ffad22',align:'center',font:'serif',weight:700,italic:true},
    garden:{base:'#28235e',ink:'#fff5eb',highlight:'#ffb332',align:'center',font:'serif',weight:700},
  };
  const clean=s=>s.trim().replace(/^#{1,6}\s+/,'').replace(/(?:\*\*|__)(.+?)(?:\*\*|__)/g,'$1').trim();
  export function draftParts(source){
    const lines=source.split(/\r?\n/u).map(clean).filter(Boolean);
    let heading=lines.shift()||'';
    if(heading.length>56){
      const cut=heading.slice(0,55).match(/^.{5,}?[.!?…](?=\s|$)/u)?.[0].length||heading.slice(0,45).lastIndexOf(' ');
      if(cut>0){
        lines.unshift(heading.slice(cut).trim());
        heading=heading.slice(0,cut).trim();
      }
    }
    return {heading,details:lines.join('\n')};
  }

  export function posterDraft(template,{heading,details}){
    const artwork=template.layers.find(l=>l.kind==='art');
    if(!artwork||!(artwork.art in editions))throw Error('template');
    const {base,ink,highlight,align,font,weight,italic=false}=editions[artwork.art];
    const isGarden=artwork.art==='garden',isBlue=artwork.art==='ribbon';
    const layers=[{...artwork,colors:[...artwork.colors]}];
    const line=(y,fill)=>layer('shape',{shape:'line',x:60,y,h:4,w:960,fill});
    const rows=details.split(/\r?\n/u).map(s=>s.trim()).filter(Boolean);
    const characters=rows.join(' ').length;
    const footer=rows.length?clamp(Math.round(180+characters*1.6+rows.length*24),255,610):0;
    const titleInk=isBlue?ink:base;
    const top=isGarden?335:35;
    const height=isGarden?Math.min(390,1350-top-footer-16):isBlue?390:265;
    if(!isGarden)layers.push(line(42,titleInk));
    layers.push(layer('text',{
      text:heading.trim(),x:56,w:968,y:top+(isGarden?0:20),h:height-16,
      align,font,weight,italic,size:isBlue?183:160,tracking:isBlue?-.055:-.04,leading:1,fill:titleInk,
    }));
    if(rows.length){
      const y=1350-footer;
      layers.push(layer('shape',{x:0,y,w:1080,h:footer,shape:'rect',fill:base}));
      layers.push(line(y+32,highlight));
      const slots=rows.length>6?[...rows.slice(0,5),rows.slice(5).join('\n')]:rows;
      const weights=slots.map((text,i)=>Math.ceil(text.length/45)*(i===0?1.38:1));
      const total=weights.reduce((a,b)=>a+b,0);
      let start=y+52;
      slots.forEach((text,i)=>{
        const h=(footer-90)*weights[i]/total;
        layers.push(layer('text',{
          x:60,w:960,y:start,h,text,fill:i===0?highlight:ink,align,font:i?'sans':'mono',
          weight:i?500:600,size:i?48:61,tracking:i?0:.008,leading:1.16,
        }));
        start+=h;
      });
    }
    return newDesign(heading.trim().replace(/\s+/gu,' ').slice(0,98),1080,1350,template.background,layers);
  }

  export function choosePoster(source,t) {
    if(document.querySelector('.dp-chooser,.design-studio'))return;
    const dialog=document.createElement('dialog');
    dialog.className='dp-chooser';
    const title=t('Fes-ne un cartell','Make a poster');
    dialog.setAttribute('aria-label',title);
    dialog.innerHTML=`<div class="dp-bar"><h2>${title}</h2><button class="dp-close" aria-label="${t('Tanca','Close')}">×</button></div>
      <div class="dp-body">
        <div class="dp-preview"><canvas></canvas></div>
        <div class="dp-edit">
          <div class="dp-samples" role="group" aria-label="${t('Estil','Style')}"></div>
          <label>${t('Titular','Headline')}<textarea class="dp-title" maxlength="160" rows="2"></textarea></label>
          <label>${t('Detalls','Details')}<textarea class="dp-details" maxlength="720" rows="5"></textarea></label>
          <span class="dp-count" role="status"></span>
          <p>${t('El text i la il·lustració quedaran en capes editables. El disseny anterior es pot recuperar amb Desfés.','The text and artwork will be editable layers. Undo brings back your previous design.')}</p>
          <button class="dp-apply">${t('Obre a l’Estudi','Open in Studio')} ${window.gregalIcon?.('arrow-right')||'↗'}</button>
        </div>
      </div>`;
    const $=s=>dialog.querySelector(s);
    const items=templates(document.documentElement.lang==='ca').filter(d=>d.layers.some(l=>l.kind==='art'));
    const controls=$('.dp-samples'), heading=$('.dp-title'),details=$('.dp-details'),apply=$('.dp-apply');
    const parts=draftParts(source);
    heading.value=parts.heading;
    details.value=parts.details;
    let selected=0,frame=0;
    const make=i=>posterDraft(items[i],{heading:heading.value,details:details.value});
    const update=()=>{
      frame=0;
      const over=heading.value.length>heading.maxLength||details.value.length>details.maxLength;
      $('.dp-count').textContent=over?t('Escurça el text per fer-lo llegible. Màxim de 160 caràcters al titular i 720 als detalls.','Shorten the text to keep it legible. Up to 160 characters for the headline and 720 for details.'):'';
      apply.disabled=over||!heading.value.trim();
      for(const [i,b] of [...controls.children].entries()){
        b.setAttribute('aria-pressed',String(selected===i));
        const doc=make(i);
        paint(b.firstChild,doc,null,150);
        if(i===selected)paint($('.dp-preview canvas'),doc,null,820);
      }
    };
    items.forEach((d,i)=>{
      const b=document.createElement('button');b.type='button';
      b.append(document.createElement('canvas'));
      b.title=d.title;b.setAttribute('aria-label',d.title);
      b.onclick=()=>{selected=i;update()};
      controls.append(b);
    });
    const refresh=()=>{if(!frame)frame=requestAnimationFrame(update)};
    heading.oninput=details.oninput=refresh;
    $('.dp-close').onclick=()=>dialog.close();
    apply.onclick=()=>{
      update();if(apply.disabled)return;
      const design=make(selected);
      dialog.close();window.gregalDesign(undefined,undefined,undefined,design);
    };
    dialog.onclose=()=>{cancelAnimationFrame(frame);dialog.remove()};
    document.body.append(dialog);dialog.showModal();update();
    document.fonts?.ready.then(()=>{if(dialog.open)refresh()});
  }
