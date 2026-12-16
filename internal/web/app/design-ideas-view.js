import { FORMATS } from './design-model.js';

export function ideasView(t){
  const icon=id=>window.gregalIcon?.(id)||'';
  const dice=`<svg viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
    <g transform="rotate(-12 12 12)"><rect x="3" y="3" width="18" height="18" rx="4" fill="none" stroke="currentColor" stroke-width="1.7"/>
    <circle cx="8" cy="8" r="1.5"/><circle cx="16" cy="16" r="1.5"/><circle cx="12" cy="12" r="1.5"/>
    <circle cx="16" cy="8" r="1.5"/><circle cx="8" cy="16" r="1.5"/></g></svg>`;
  const surprise=t('Sorprèn-me','Surprise me');
  const more=t('Més com aquest','More like this');
  const modal=document.createElement('dialog');
  modal.className='design-ideas di-lab';
  const name=t('Estudi d’idees','Design ideas');
  modal.setAttribute('aria-label',name);
  modal.innerHTML=`
    <header class="di-head">
      <strong>${icon('sparkles')}${name}</strong>
      <div class="di-tabs">
        <button data-tab="brief">${t('Idea','Brief')}</button>
        <button data-tab="results">${t('Propostes','Designs')}</button>
      </div>
      <button data-close aria-label="${t('Tanca','Close')}">×</button>
    </header>
    <div class="di-body">
      <section class="di-controls">
        <fieldset>
          <div class="di-label"><label for="di-brief">${t('Què vols crear?','What are you making?')}</label>
          <button data-existing>${t('Text del llenç','Use canvas text')}</button></div>
          <textarea id="di-brief" rows="4" maxlength="1600" placeholder="${t('Un cartell per a «Lletres al riu», fira de llibres a Girona. 18 de maig a les 11 h. Entrada lliure.','Poster for “Books on the River”, a book fair in Girona. May 18, 11 am. Free entry.')}"></textarea>
          <label for="di-style">${t('Estil visual','Visual style')}</label>
          <input id="di-style" maxlength="360" placeholder="${t('Gravat japonès, blau nit i coral…','Woodblock print, midnight blue and coral…')}">
          <div class="di-tags"><button data-next-tags aria-label="${t('Més estils','More styles')}">↻</button></div>
          <div class="di-format"><label for="di-format">${t('Format','Size')}</label>
            <select id="di-format"><option value="current"></option>
            ${FORMATS.map(([k,w,h,ca,en])=>`<option value="${k}">${t(ca,en)} · ${w} × ${h}</option>`).join('')}</select>
          </div>
          <div class="di-format"><label for="di-pages">${t('Pàgines amb IA','AI pages')}</label>
            <select id="di-pages">
              <option value="1">${t('Una pàgina','Single page')}</option>
              ${[2,3,4,5,6,7,8].map(n=>`<option value="${n}">${t('Carrusel','Carousel')} · ${n}</option>`).join('')}
            </select>
          </div>
          <div class="di-drop">
            <label>${t('Imatge de referència','Reference image')}</label>
            <input data-di-file hidden type="file" accept="image/png,image/webp,image/jpeg,image/gif">
            <div class="di-source" hidden>
              <img alt=""><div><div class="di-inks"></div><small></small><a hidden></a></div>
              <button data-remove aria-label="${t('Treu la referència','Remove reference')}">×</button>
            </div>
            <div class="di-pair">
              <button data-reference>${icon('image')}${t('Tria imatge','Choose image')}</button>
              <button data-find>${icon('search')}${t('Cerca cartells','Find posters')}</button>
            </div>
            <label data-use-photo hidden><input type="checkbox">${t('Inclou la meva foto al disseny','Use my photo in the design')}</label>
            <p>${t('També pots enganxar o arrossegar una imatge. La IA només en rep la paleta i la composició.','You can also paste or drop an image. AI only receives the palette and composition.')}</p>
          </div>
          <details class="di-art">
            <summary>${icon('image')}${t('Crea una il·lustració amb IA','Generate an illustration')}</summary>
            <textarea maxlength="1400" rows="4" aria-label="${t('Descripció de la imatge','Image description')}" placeholder="${t('Descriu la imatge o genera primer el disseny per obtenir una descripció.','Describe your image, or generate a design first to suggest a description.')}"></textarea>
            <p data-artist></p>
            <button data-draw disabled>${icon('sparkles')}${t('Il·lustra la proposta','Illustrate this design')}</button>
          </details>
        </fieldset>
        <div class="di-actions">
          <label data-with hidden><span>${t('Imatge amb IA','AI image')}</span>
            <select id="di-art-mode">
              <option value="auto">${t('Si cal · ho tria la IA','If needed · AI decides')}</option>
              <option value="always">${t('Sempre','Always')}</option>
              <option value="never">${t('Sense generar imatges','No image generation')}</option>
            </select>
          </label>
          <div class="di-pair">
            <button data-random>${dice}${surprise}</button>
            <button class="di-primary" data-generate disabled>${icon('sparkles')}${t('Crea amb IA','Create with AI')}</button>
          </div>
          <button data-surprise-ai disabled>${dice}${t('Sorprèn-me amb IA','Surprise me with AI')}</button>
          <p data-model></p>
        </div>
      </section>
      <section class="di-results-pane">
        <div class="di-tools">
          <button data-back aria-label="${t('Tanda anterior','Previous set')}">←</button>
          <button data-forward aria-label="${t('Tanda següent','Next set')}">→</button>
          <span data-origin></span>
          <button data-repeat title="${surprise}" aria-label="${surprise}">${dice}</button>
          <button data-more>${more}</button>
          <button data-pin title="${t('Desa la plantilla','Save as template')}" aria-label="${t('Desa la plantilla','Save as template')}">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linejoin="round" aria-hidden="true"><path d="M5 4Q5 3 6 3H18Q19 3 19 4V21L12 16L5 21Z"/></svg>
            <span>${t('Desa plantilla','Save template')}</span>
          </button>
          <div class="di-progress" hidden>
            ${[t('Text i paleta','Copy & palette'),t('Maqueta','Layout'),t('Imatge','Image'),t('Revisió','Review')].map((s,i)=>`<span><b>${i+1}</b>${s}</span>`).join('')}
          </div>
        </div>
        <div class="di-displays">
          <div class="di-hero"><canvas></canvas></div>
          <div class="di-rail">
            ${[1,2,3,4].map(i=>`<button data-index="${i-1}" aria-label="${t('Proposta ','Design ')+i}"><canvas></canvas></button>`).join('')}
          </div>
        </div>
        <div class="di-caption">
          <span data-title></span>
          <div class="di-paging" hidden>
            <button data-prev-page aria-label="${t('Pàgina anterior','Previous page')}">←</button>
            <span aria-live="polite"></span>
            <button data-next-page aria-label="${t('Pàgina següent','Next page')}">→</button>
          </div>
          <span data-meta></span>
          <button data-tune hidden>${icon('sparkles')}${t('Afina','Refine')}</button>
          <button data-proof>${t('Revisa el text','Review copy')}</button>
        </div>
      </section>
    </div>
    <footer class="di-foot">
      <span role="status" aria-live="polite"></span>
      <button data-stop hidden>${t('Atura','Stop')}</button>
      <button data-append>+ ${t('Afegeix com a pàgina','Add as page')}</button>
      <button class="di-primary" data-apply>${t('Edita el disseny','Edit design')} →</button>
    </footer>`;
  return modal;
}

export function styleHints(group,input,t){
  const choices=[
    ['Risografia','Risograph'],['Art déco','Art deco'],['Editorial','Editorial'],
    ['Minimalista','Minimal'],['Retrofuturista','Retrofuturist'],['Neó','Neon'],
    ['Bauhaus','Bauhaus'],['Collage','Collage'],['Aquarel·la','Watercolor'],
    ['Gravat','Woodcut'],['Brutalista','Brutalist'],['Pastel','Pastel'],
  ];
  const rotate=group.querySelector('[data-next-tags]');
  let k=0;
  function show(){
    const items=choices.slice(k,k+3).map(pair=>{
      const btn=document.createElement('button');
      btn.textContent=t(...pair);
      btn.onclick=()=>{
        const tags=input.value.split(',').map(s=>s.trim()).filter(Boolean);
        if(!tags.includes(btn.textContent))tags.push(btn.textContent);
        input.value=tags.join(', ').slice(0,input.maxLength);
        input.dispatchEvent(new Event('input',{bubbles:true}));input.focus();
      };
      return btn;
    });
    group.replaceChildren(...items,rotate);k=(k+3)%choices.length;
  }
  rotate.onclick=show;show();
}
