import { FORMATS, SHAPES, LIMITS } from './design-model.js';
import { symbols } from './design-symbols.js';
import { PALETTES } from './design-templates.js';
import { installedFonts, canListFonts } from './design-fonts.js';
import { savedColors } from './design-colors.js';

const paths={
  sheet:'M5 3h10l4 4v14H5z M14 3v6h5 M9 13h6 M9 17h4',
  crop:'M6 3v15h15 M3 6h15v15 M14 10a2 2 0 1 1-4 0 2 2 0 1 1 4 0',
  multi:'M3 9V4h5 M3 15v5h5 M15 4h6v5 M21 15v5h-6 M8 12l3 3 6-7',
  alignleft:'M4 3v18 M8 6h13v4H8z M8 14h9v4H8z',
  alignright:'M20 3v18 M3 6h13v4H3z M7 14h9v4H7z',
  aligntop:'M3 4h18 M6 8h4v13H6z M14 8h4v9h-4z',
  alignbottom:'M3 20h18 M6 3h4v13H6z M14 7h4v9h-4z',
  alignspaceX:'M3 4v16 M21 4v16 M10 7h4v10h-4z M6 12h1 M17 12h1',
  alignspaceY:'M4 3h16 M4 21h16 M7 10h10v4H7z M12 6v1 M12 17v1',
  apply:'M4 13l5 5L20 6',
  dice:'M3 6l14-3 4 15-15 3z M9 10h.2 M12 12h.2 M15 14h.2 M14 9h.2 M10 15h.2',
  pages:'M3 5h13v16H3z M7 2h13v15',
  table:'M3 4h18v16H3z M3 9h18 M3 14h18 M10 9v11 M16 9v11',
  previous:'M15 5l-7 7 7 7',next:'M9 5l7 7-7 7',
  present:'M6 4l13 8-13 8z',
  studio:'M4 4h16v16H4z M4 17l6-6 4 4 3-3 3 3 M16 8a1 1 0 1 0 0 .1',
  text:'M4 8V5h16v3 M12 5v14 M9 19h6', shape:'M4 5h10v10H4z M13 10a5.5 5.5 0 1 1-3 5',
  undo:'M9 5L4 10l5 5 M4 10h10a6 6 0 0 1 6 6v2',
  redo:'M15 5l5 5-5 5 M20 10H10a6 6 0 0 0-6 6v2',
  save:'M4 4h12l4 4v12H4z M8 4v6h7V4 M8 20v-6h8v6',
  layers:'M3 8l9-5 9 5-9 5z M3 12l9 5 9-5 M3 16l9 5 9-5',
  visible:'M2 12Q12 -3 22 12Q12 27 2 12 M9 12a3 3 0 1 0 6 0 3 3 0 1 0-6 0',
  hidden:'M3 3l18 18 M2 12Q4 8 7 7 M10 5Q17 4 22 12l-3 4 M3 13q4 6 11 5',
  locked:'M6 10h12v10H6z M8 10V7a4 4 0 0 1 8 0v3 M12 14v2',
  unlocked:'M6 10h12v10H6z M8 10V7a4 4 0 0 1 8 0 M12 14v2',
  duplicate:'M9 9h11v11H9z M5 15H4V4h11v1',
  up:'M6 11l6-6 6 6 M12 5v14',down:'M6 13l6 6 6-6 M12 19V5',
  front:'M5 4h14 M6 13l6-6 6 6 M12 7v13',back:'M5 20h14 M6 11l6 6 6-6 M12 17V4',
  left:'M4 5h16 M4 10h11 M4 15h15 M4 20h8',center:'M4 5h16 M7 10h10 M4 15h16 M8 20h8',
  right:'M4 5h16 M9 10h11 M5 15h15 M12 20h8',
  italic:'M10 5h9 M5 19h9 M14 5l-4 14',underline:'M7 4v7a5 5 0 0 0 10 0V4 M5 20h14',keys:'M3 7h18v10H3z M7 10.5h.01 M11 10.5h.01 M15 10.5h.01 M8 14h8',vtop:'M4 4h16 M12 20V9 M8 13l4-4 4 4',vmiddle:'M4 12h16 M9 5l3 3 3-3 M9 19l3-3 3 3',vbottom:'M4 20h16 M12 4v11 M8 11l4 4 4-4',bullets:'M9 6h11 M9 12h11 M9 18h11 M4.5 6h.01 M4.5 12h.01 M4.5 18h.01',dropper:'M4 20l1-4 9-9 3 3-9 9z M13 6l2-2a2.1 2.1 0 0 1 3 3l-2 2',mirrorX:'M12 3v18 M3 17h5V7z M21 17h-5V7z',mirrorY:'M3 12h18 M7 3v5h10z M7 21v-5h10z',thirds:'M4 4h16v16H4z M9.3 4v16 M14.7 4v16 M4 9.3h16 M4 14.7h16',qr:'M4 4h6v6H4z M14 4h6v6h-6z M4 14h6v6H4z M14 14h2v2h-2z M18 14h2v2h-2z M14 18h2v2h-2z M18 18h2v2h-2z',caps:'M3 19l5-13 5 13 M5 14h6 M16 19v-9 M13 10h6',bold:'M6 5h7a3.5 3.5 0 0 1 0 7H6z M6 12h8a3.5 3.5 0 0 1 0 7H6z',
  ax:'M12 2v20 M4 6h16v4H4z M7 14h10v4H7z',ay:'M2 12h20 M6 4v16h4V4z M14 7v10h4V7z',
  minus:'M5 12h14',fit:'M4 9V4h5 M15 4h5v5 M4 15v5h5 M15 20h5v-5',
  flip:'M3 5h13l-3-3 M21 19H8l3 3 M5 10v4h14v-4z',
  templates:'M4 4h6v7H4z M14 4h6v4h-6z M4 15h6v5H4z M14 12h6v8h-6z',
};
const esc=s=>String(s).replace(/[&<>"']/g,v=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[v]));
const icon=id=>paths[id]?`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="${id==='bold'?2.8:1.75}" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="${paths[id]}"/></svg>`:window.gregalIcon?.(id)||'';
function tool(id,name,label,show=false,extra=''){
  return `<button type="button" data-do="${id}" title="${esc(label)}" aria-label="${esc(label)}" ${extra}>${icon(name)}${show?`<span>${esc(label)}</span>`:''}</button>`;
}
const hideIf=v=>v?'disabled':'';
const pressed=v=>`aria-pressed="${v}"`;
const section=(label,body)=>`<section class="ds-section"><h3>${label}</h3>${body}</section>`;
const option=(id,title,selected)=>`<option value="${id}"${id===selected?' selected':''}>${esc(title)}</option>`;
const group=(...values)=>`<div class="ds-row">${values.join('')}</div>`;
const well=(key,label,value)=>`<label class="ds-well" title="${label}"><input type="color" data-field="${key}" aria-label="${label}" value="${value}"></label>`;
const field=(key,label,value,min,max,step=1)=>`<label class="ds-number">${label}<input type="number" aria-label="${label}" data-field="${key}" value="${+value.toFixed(2)}" min="${min}" max="${max}" step="${step}"></label>`;
const slide=(key,label,value,min,max,step=1,unit='')=>`<label class="ds-slide"><span>${label}</span><input aria-label="${label}" data-field="${key}" type="range" min="${min}" max="${max}" step="${step}" value="${value}"><output>${Math.round(value)}${unit}</output></label>`;

export function controls(t,items,insert=false){
  const kinds={art:t('Il·lustració','Illustration'),shape:t('Forma','Shape'),text:t('Text','Text'),photo:t('Imatge','Image')};
  const names=[t('Rectangle','Rectangle'),t('Cercle','Circle'),t('Línia','Line'),t('Estrella','Star'),t('Flor','Flower'),t('Arc','Arch'),t('Triangle','Triangle'),t('Creu','Cross')];
  names.push(...Object.values(symbols).map(([ca,en])=>t(ca,en)));
  const shapeName=l=>names[SHAPES.indexOf(l.shape)];
  const page=t('Pàgina','Page'),props=t('Propietats','Properties'),layers=t('Capes','Layers');
  const label=t('Estudi gràfic','Design studio'),designs=t('Plantilles','Templates');
  const color=t('Color','Color'),palette=t('Paleta','Palette');
  const frame=`
    <div class="ds-top">
      <strong>${icon('layers')}<span>${label}</span></strong>
      <input data-title maxlength="100" aria-label="${t('Nom del disseny','Design name')}" placeholder="${t('Sense títol','Untitled')}">
      ${tool('undo','undo',t('Desfés','Undo')+' (Ctrl+Z)')}
      ${tool('redo','redo',t('Refés','Redo')+' (Ctrl+Y)')}
      <i></i>
      <input hidden data-load type="file" accept=".json,application/json">
      ${tool('projects','templates',t('Projectes','Projects'),true)}
      ${tool('open','files',t('Obre fitxer','Open file'),true)}
      ${tool('save','save',t('Descarrega disseny','Download design'),true)}
      <div class="ds-menu">
        ${tool('export','download',t('Exporta','Export'),true,'aria-expanded="false"')}
        <div class="ds-export" hidden>
          <strong data-dim></strong>
          <label><input type="checkbox" data-transparent>${t('Fons transparent en PNG','Transparent PNG background')}</label>
          ${tool('png','download',t('Descarrega PNG','Download PNG'),true)}
          ${tool('jpeg','download',t('Descarrega JPEG','Download JPEG'),true)}
          ${tool('pdf','sheet',t('PDF per imprimir…','Print PDF…'),true)}
          ${tool('pptx','present',t('PowerPoint editable','Editable PowerPoint'),true)}
          ${tool('pptxFlat','image',t('PowerPoint · pàgines com a imatge','PowerPoint · image slides'),true)}
          ${tool('zip','pages',t('Totes les pàgines · PNG ZIP','All pages · PNG ZIP'),true)}
          ${tool('copy','duplicate',t('Copia la imatge','Copy image'),true)}
        </div>
      </div>
      ${insert?tool('insert','apply',t('Insereix a Docs','Insert in Docs'),true):''}
      ${tool('close','close',t('Tanca l’estudi','Close studio'))}
    </div>
    <div class="ds-body">
      <div class="ds-left">
        <div class="ds-inspire">
          ${tool('ideas','sparkles',t('Crea amb IA','Create with AI'),true)}
          ${tool('surprise','dice',t('Sorprèn-me','Surprise me'),true)}
          ${tool('myTemplates','templates',t('Les meves plantilles','My templates'),true)}
        </div>
        <section class="ds-section ds-add">
          <div class="ds-browse"><h3>${t('Afegeix','Add')}</h3>${tool('elements','shape',t('Elements','Elements'),true)}</div>
          <input hidden data-file type="file" accept="image/png,image/webp,image/jpeg">
          ${group(tool('text','text',kinds.text,true),tool('photo','image',t('Foto','Photo'),true),tool('flux','sparkles','Flux',true))}
          <div class="ds-shapes">${SHAPES.slice(0,8).map((shape,i)=>`<button data-do="shape-${shape}" title="${names[i]}" aria-label="${names[i]}"><canvas width="48" height="48"></canvas></button>`).join('')}${tool('moreElements','plus',t('Tots els elements','All elements'))}</div>
          ${group(tool('qr','qr',t('Codi QR','QR code'),true),tool('data','table',t('Taula o gràfic','Table or chart'),true))}
          ${tool('rewrite','sparkles',t('Adapta els textos','Adapt the text'),true)}
          ${tool('series','table',t('Crea en sèrie','Bulk create'),true)}
          ${tool('pasteLayers','duplicate',t('Enganxa la selecció','Paste selection'),true,'hidden')}
        </section>
        <section class="ds-section ds-discover">
          <div class="ds-browse">
            <h3>${t('Inspiració','Discover')}</h3>
            ${tool('earlierIdeas','undo',t('Idees anteriors','Previous ideas'))}
            ${tool('laterIdeas','dice',t('Més idees','More ideas'),true)}
          </div>
          <div role="status" class="ds-announcement"></div>
          <div class="ds-gallery"></div>
        </section>
        ${section(t('Clàssics','Classics'),`<div class="ds-gallery ds-classics">${items.map((d,i)=>`<button data-do="design-${i}" aria-label="${esc(d.title)}"><div><canvas></canvas>${i===items.length-1?icon('plus'):''}</div><span>${esc(d.title)}</span></button>`).join('')}</div>`)}
      </div>
      <div class="ds-center">
        <div class="ds-strip">
          <select data-format aria-label="${t('Format de pàgina','Page format')}">${FORMATS.map(([id,w,h,ca,en])=>option(id,`${t(ca,en)} · ${w} × ${h}`)).join('')}<option value="custom">${t('A mida','Custom')}</option></select>
          ${tool('flip','flip',t('Intercanvia les dimensions','Swap dimensions'))}
          ${tool('page','sliders',page)}
          ${tool('pages','pages',t('Pàgines','Pages'),true,'aria-expanded="false"')}
          ${tool('present','present',t('Presenta','Present'))}
          ${tool('thirds','thirds',t('Guies de composició: terços i marges','Composition guides: thirds and margins'),false,'aria-pressed="false"')}
          ${tool('shortcuts','keys',t('Dreceres de teclat (?)','Keyboard shortcuts (?)'))}
          <i></i>
          ${tool('out','minus',t('Allunya','Zoom out'))}
          <button data-do="fit" title="${t('Ajusta a la finestra','Fit window')}" aria-label="${t('Ajusta a la finestra','Fit window')}"></button>
          ${tool('in','plus',t('Apropa','Zoom in'))}
        </div>
        <div class="ds-viewport">
          <div class="ds-mat">
            <div class="ds-paper" tabindex="0" role="group" aria-label="${t('Àrea de disseny','Design canvas')}">
              <canvas></canvas>
              <div class="ds-members" aria-hidden="true"></div>
              <div class="ds-marquee" aria-hidden="true" hidden></div>
              <div class="ds-outline" hidden>${['nw','ne','se','sw','rot'].map(dir=>`<i data-handle="${dir}"></i>`).join('')}</div>
              <i class="ds-guide-x" hidden></i><i class="ds-guide-y" hidden></i>
            </div>
          </div>
        </div>
        <div class="ds-pages" hidden>
          <div class="ds-film"></div>
          <div class="ds-page-actions">
            ${tool('pages-new','plus',t('Afegeix pàgina','Add page'))}
            ${tool('pages-duplicate','duplicate',t('Duplica la pàgina','Duplicate page'))}
            ${tool('pages-earlier','previous',t('Mou la pàgina enrere','Move page earlier'))}
            ${tool('pages-later','next',t('Mou la pàgina endavant','Move page later'))}
            ${tool('pages-delete','trash',t('Esborra la pàgina','Delete page'))}
          </div>
        </div>
        <div class="ds-status" role="status" aria-live="polite"></div>
      </div>
      <div class="ds-right">
        <div class="ds-properties"></div>
        <div class="ds-layers"></div>
      </div>
    </div>
    <div class="ds-mobile">
      ${tool('ideasMobile','sparkles',t('Idees','Ideas'),true)}
      ${tool('library','templates',designs,true)}
      ${tool('canvas','studio',t('Disseny','Canvas'),true)}
      ${tool('edit','sliders',props,true)}
      ${tool('layers','layers',layers,true)}
    </div>`;
  const colors=(colors,key)=>group(...colors.map((v,i)=>well(`${key}-${i}`,`${color} ${i+1}`,v)));
  const swatches=values=>`<div class="ds-swatches">${values.map(v=>`<button data-do="swatch-${v}" style="background-color:${v}" aria-label="${color} ${v}" title="${v}"></button>`).join('')}</div>`;
  // The person's saved colours, with a button to keep or forget the current one.
  // Families from this computer appear once the person asks for them; the
  // browser asks for permission the first time.
  function localFonts(l){
    const names=installedFonts();
    if(!l.face&&!names&&!canListFonts())return '';
    const list=[...new Set([...(l.face?[l.face]:[]),...(names||[])])];
    return `<optgroup label="${t('Del teu ordinador','From your computer')}">${list.map(n=>option('face:'+n,n,'face:'+(l.face||''))).join('')}
      ${names||!canListFonts()?'':option('local:load',t('Mostra les tipografies instal·lades…','Show installed fonts…'),'')}</optgroup>`;
  }
  function mine(current){
    const saved=savedColors(),kept=saved.includes(current.toLowerCase());
    return `<div class="ds-mine"><span>${t('Els meus colors','My colours')}</span>${swatches(saved)}
      ${tool(kept?'dropColor':'keepColor',kept?'minus':'apply',kept?t('Treu aquest color dels meus','Remove this colour from mine'):t('Desa aquest color','Save this colour'))}
      ${'EyeDropper' in globalThis?tool('pickColor','dropper',t('Agafa un color de la pantalla','Pick a colour from the screen')):''}</div>`;
  }
  function pageSettings(d){
    const art=d.layers.find(l=>l.kind==='art');
    return section(page,`
      <form class="ds-dimensions">${group(field('width',t('Amplada','Width'),d.width,128,LIMITS.side),field('height',t('Alçada','Height'),d.height,128,LIMITS.side),`<button type="submit" title="${t('Aplica les mides','Apply size')}" aria-label="${t('Aplica les mides','Apply size')}">${icon('check')}</button>`)}</form>
      <div class="ds-tint">${well('background',t('Fons','Background'),d.background)}<span>${t('Fons del paper','Paper color')}</span><code data-hex>${d.background.toUpperCase()}</code></div>
      ${swatches(art?[...new Set(['#ffffff',...art.colors,'#151921'])]:PALETTES[0])}
      ${mine(d.background)}
    `)+(art?section(palette,`
      <div class="ds-themes">${PALETTES.map((values,i)=>`<button data-do="palette-${i}" aria-label="${palette} ${i+1}">${values.map(v=>`<span style="background:${v}"></span>`).join('')}</button>`).join('')}</div>
      <p>${t('Aplica els colors a la il·lustració, al paper i als textos.','Recolor the illustration, paper and text together.')}</p>
    `):'');
  }
  function textTools(l){
    return `<textarea maxlength="${LIMITS.text}" data-field="text" aria-label="${t('Contingut','Content')}" rows="2">${esc(l.text)}</textarea>
      ${group(`<select data-field="font" aria-label="${t('Tipografia','Font')}">${Object.entries({sans:'IBM Plex Sans',classic:'Times',serif:'Georgia',mono:'IBM Plex Mono',display:'Arial Black',impact:'Impact',humanist:'Trebuchet',slab:'Rockwell',book:'Palatino',script:'Segoe Script',round:'Arial Rounded'}).map(([id,font])=>option(id,font,l.face?'':l.font)).join('')}${localFonts(l)}</select>`,
        field('size','px',l.size,1,4096))}
      ${group(tool('bold','bold',t('Negreta','Bold'),false,pressed(l.weight>=700)),tool('italic','italic',t('Cursiva','Italic'),false,pressed(l.italic)),tool('underline','underline',t('Subratllat','Underline'),false,pressed(!!l.underline)),tool('caps','caps',t('Majúscules','Uppercase'),false,pressed(!!l.caps)))}
      ${group(
        ...['left','center','right'].map((side,i)=>tool('textalign-'+side,side,[t('Esquerra','Left'),t('Centre','Center'),t('Dreta','Right')][i],false,pressed(l.align===side))))}
      ${group(
        ...['top','middle','bottom'].map((side,i)=>tool('textv-'+side,'v'+side,[t('A dalt del marc','Top of the frame'),t('Al mig del marc','Middle of the frame'),t('A baix del marc','Bottom of the frame')][i],false,pressed((l.valign||'middle')===side))),
        tool('bullets','bullets',t('Llista amb punts','Bulleted list'),false,pressed(!!l.bullets)))}
      <small data-fit hidden></small>
      <details><summary>${t('Espaiat','Spacing')}</summary>
        ${slide('tracking',t('Lletres','Tracking'),l.tracking*100,-10,50,1,'%')}
        ${slide('leading',t('Línies','Leading'),l.leading*100,65,240,1,'%')}
      </details>`;
  }
  function effects(l){
    const type=l.kind==='text',on=!!l.gradient;
    const fx=type?t('Efectes','Effects'):t('Degradat','Gradient');
    const accent=l.accent||(l.fill==='#ffffff'?'#153b59':'#ffffff');
    return `<details data-effects><summary>${fx}</summary>
      <div class="ds-effects">
        <div class="ds-row">
          ${tool('toggleGradient','palette',t('Degradat','Gradient'),true,pressed(on))}
          ${on?well('gradient',t('Segon color','Second color'),l.gradient):''}
        </div>
        ${on?field('direction',t('Direcció °','Direction °'),l.direction??30,-360,360):''}
        ${type?`<div class="ds-tint">${well('accent',t('Color dels efectes','Effect colour'),accent)}<span>${t('Contorn i ombra','Outline and shadow')}</span></div>
          <div class="ds-row ds-looks" role="group" aria-label="${t('Estils ràpids','Quick styles')}">
            ${[['plain',t('Net','Plain')],['lift',t('Ombra','Shadow')],['edge',t('Contorn','Outline')],['pop',t('Relleu','Pop')]].map(([id,name])=>`<button type="button" data-do="textfx-${id}">${name}</button>`).join('')}
          </div>
          ${slide('outline',t('Contorn','Outline'),(l.outline||0)*100,0,20,1,'%')}
          ${slide('shadow',t('Ombra','Shadow'),(l.shadow||0)*100,0,25,1,'%')}
          ${slide('curve',t('Corba','Curve'),(l.curve||0)*100,-100,100,1,'%')}
          <div class="ds-row">
            ${tool('toggleHighlight','text',t('Fons del text','Text background'),true,pressed(!!l.highlight))}
            ${l.highlight?well('highlight',t('Color del fons','Background colour'),l.highlight):''}
          </div>`:''}
      </div>
    </details>`;
  }
  // Border and drop shadow, shared by shapes and photos.
  function frameTools(l){
    const most=Math.max(8,Math.ceil(Math.min(l.w,l.h)/4));
    return `<details data-frame${l.stroke||l.shade||l.hollow?' open':''}><summary>${t('Contorn i ombra','Border and shadow')}</summary>
      <div class="ds-effects">
        <div class="ds-tint">${well('strokeColor',t('Color del contorn','Border colour'),l.strokeColor||'#16344f')}<span>${t('Contorn','Border')}</span>
          ${l.kind==='shape'?tool('hollow','shape',t('Només el contorn','Border only'),true,pressed(!!l.hollow)):''}</div>
        ${slide('stroke',t('Gruix','Width'),Math.min(l.stroke||0,most),0,most,1,' px')}
        ${tool('dash','minus',t('Línia discontínua','Dashed line'),true,pressed(!!l.dash))}
        ${slide('shade',t('Ombra','Shadow'),l.shade||0,0,120,1,' px')}
      </div>
    </details>`;
  }
  function reuse(d){
    return `<div class="ds-reuse">${tool('copyStyle','palette',t('Copia l’estil','Copy style'),true)}
      ${tool('pasteStyle','apply',t('Enganxa l’estil','Paste style'),true)}
      ${tool('copyLayers','duplicate',t('Copia la selecció','Copy selection'),true)}
      ${d.otherPages?tool('repeatLayers','pages',t('Aplica a totes les pàgines','Apply to all pages'),true):''}</div>`;
  }
  function many(count,d,ids){
    const picked=d.layers.filter(l=>ids.has(l.id)),together=picked.length>1&&!!picked[0].group&&picked.every(l=>l.group===picked[0].group);
    const labels={
      left:t('Alinea a l’esquerra','Align left'),center:t('Alinea al centre','Align centers'),right:t('Alinea a la dreta','Align right'),
      top:t('Alinea a dalt','Align top'),middle:t('Alinea al mig','Align middle'),bottom:t('Alinea a baix','Align bottom'),
      spaceX:t('Espai horitzontal','Even horizontal gaps'),spaceY:t('Espai vertical','Even vertical gaps'),
      pageX:t('Centra a la pàgina horitzontalment','Center on page horizontally'),pageY:t('Centra a la pàgina verticalment','Center on page vertically')
    };
    const tools=(...keys)=>`<div class="ds-arrange">${keys.map(key=>tool('arrange-'+key,({center:'ax',middle:'ay',pageX:'ax',pageY:'ay'})[key]||('align'+key),labels[key],
      key.startsWith('space'),hideIf(key.startsWith('space')&&count<3))).join('')}</div>`;
    return section(`${count} ${t('capes seleccionades','layers selected')}`,`
      <div class="ds-align-box">
        <b>${t('Alinea la selecció','Align selection')}</b>
        ${tools('left','center','right','top','middle','bottom')}
        <b>${t('Iguala els espais','Distribute evenly')}</b>
        ${tools('spaceX','spaceY')}
        <div class="ds-center-set"><b>${t('Centra a la pàgina','Center on page')}</b>${tools('pageX','pageY')}</div>
      </div>
      <p>${t('Arrossega les cantonades per canviar la mida del conjunt.','Drag a corner to resize the entire selection.')}</p>
      ${together?tool('ungroup','multi',t('Desagrupa (Ctrl+Maj+G)','Ungroup (Ctrl+Shift+G)'),true):tool('group','multi',t('Agrupa (Ctrl+G)','Group (Ctrl+G)'),true)}
      ${reuse(d)}${tool('clearset','minus',t('Desselecciona','Deselect all'),true)}`);
  }
  function properties(d,l,ids){
    if(ids?.size>1)return many(ids.size,d,ids);
    if(!l)return pageSettings(d);
    const art=d.layers.find(i=>i.kind==='art');
    const ink=[...new Set([d.background,...(art?.colors||PALETTES[0]),'#ffffff','#11161e'])];
    let html='';
    if(!l.locked){
      if(l.kind==='text')html+=textTools(l);
      if(l.kind==='text'||l.kind==='shape'){
        html+=`<div class="ds-tint">${well('fill',color,l.fill)}<code data-hex>${l.fill.toUpperCase()}</code>${swatches(ink.slice(0,6))}</div>${mine(l.fill)}`;
        html+=effects(l);
      }
      if(l.kind==='art'){
        html+=colors(l.colors,'ink');
        if(l.seed!==undefined)html+=tool('remix','dice',t('Nova variant','New variation'),true);
      }
      if(l.kind==='photo'){
        html+=tool('crop','crop',t('Retall i color','Crop and color'),true);
        html+=group(tool('replace','image',t('Substitueix','Replace'),true),tool('retouch','sparkles','Flux',true));
        html+=tool('cutout','image',t('Treu el fons','Remove background'),true);
        html+=tool('background','studio',t('Fes servir de fons','Use as background'),true);
        html+=slide('zoom',t('Escala','Scale'),l.zoom*100,100,500,1,'%');
        html+=slide('panX',t('Retall X','Crop X'),l.panX*100,0,100,1,'%');
        html+=slide('panY',t('Retall Y','Crop Y'),l.panY*100,0,100,1,'%');
      }
      if(l.kind==='shape'||l.kind==='photo')html+=frameTools(l);
      if((l.kind==='photo'&&l.mask==='rect')||l.shape==='rect')html+=slide('radius',t('Cantonades','Corners'),l.radius,0,Math.ceil(Math.min(l.w,l.h)/2));
      html+=slide('opacity',t('Opacitat','Opacity'),l.opacity*100,0,100,1,'%');
      html+=`<details data-position><summary>${t('Posició i mida','Position and size')}</summary>
        ${group(field('x','X',l.x,-32768,32768),field('y','Y',l.y,-32768,32768))}
        ${group(field('w',t('Amplada','Width'),l.w,1,32768),field('h',t('Alçada','Height'),l.h,1,32768))}
        ${group(field('angle',t('Gir °','Angle °'),l.angle,-360,360),tool('ax','ax',t('Centra horitzontalment','Center horizontally')),tool('ay','ay',t('Centra verticalment','Center vertically')))}
        ${l.kind==='text'?'':group(tool('mirrorX','mirrorX',t('Mirall horitzontal','Flip horizontally'),true,pressed(!!l.flipX)),tool('mirrorY','mirrorY',t('Mirall vertical','Flip vertically'),true,pressed(!!l.flipY)))}
        </details>${l.hidden?'':reuse(d)}`;
    }else html+=tool('lock-'+l.id,'unlocked',t('Desbloca per editar','Unlock to edit'),true);
    return section(`<button data-do="page">${page}</button> <span> / </span> ${l.kind==='shape'?shapeName(l):kinds[l.kind]}`,html);
  }
  function stack(d,current,ids,multi){
    const selected=l=>ids?.size>1?ids.has(l.id):l===current;
    const canMove=dir=>d.layers.some((l,i)=>selected(l)&&!l.locked&&d.layers[i+dir]&&!selected(d.layers[i+dir]));
    const row=l=>{
      const name=(l.kind==='text'?l.text.trim():l.kind==='shape'?shapeName(l):kinds[l.kind])||kinds[l.kind];
      return `<div class="ds-layer" data-active="${selected(l)}" data-hidden="${l.hidden}">
        ${tool('select-'+l.id,({photo:'image',art:'palette',text:'text',shape:'shape'})[l.kind],name,true,pressed(selected(l)))}
        ${tool('lock-'+l.id,l.locked?'locked':'unlocked',l.locked?t('Desbloca','Unlock'):t('Bloca','Lock'))}
        ${tool('hide-'+l.id,l.hidden?'hidden':'visible',l.hidden?t('Mostra','Show'):t('Amaga','Hide'))}
      </div>`;
    };
    return `<div class="ds-row ds-stack"><h3>${layers}</h3><i></i>
      ${tool('multi','multi',t('Selecció múltiple','Multi-select'),false,pressed(multi))}
      ${tool('up','up',t('Puja la capa','Move up'),false,hideIf(!canMove(1)))}
      ${tool('down','down',t('Baixa la capa','Move down'),false,hideIf(!canMove(-1)))}
      ${tool('front','front',t('Al davant de tot (Ctrl+Maj+])','Bring to front (Ctrl+Shift+])'),false,hideIf(!canMove(1)))}
      ${tool('back','back',t('Al fons de tot (Ctrl+Maj+[)','Send to back (Ctrl+Shift+[)'),false,hideIf(!canMove(-1)))}
      ${tool('duplicate','duplicate',t('Duplica','Duplicate'),false,hideIf(!current))}
      ${tool('delete','trash',t('Elimina','Delete'),false,hideIf(!current||current.locked))}
    </div>${multi?`<div class="ds-multi-bar"><span>${ids?.size||(current?1:0)} ${t('en selecció','selected')}</span>${tool('finishset','check',t('Edita','Edit'),true,hideIf(!current))}</div>`:''}<div class="ds-stack-list">${d.layers.slice().reverse().map(row).join('')||`<p>${t('Afegeix text, una foto o una forma.','Add text, a photo or a shape.')}</p>`}</div>`;
  }
  return {frame,properties,stack,label,names};
}
