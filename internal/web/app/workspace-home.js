// Shared home artwork and entry points. No extra data requests are needed:
// Code passes its status summary, Winds passes its live task and approval lists.
(() => {
  const ca=()=>document.documentElement.lang==='ca';
  const t=(a,b)=>ca()?a:b;
  const node=(name,cls,value)=>{
    const el=document.createElement(name);el.className=cls;
    if(value!=null)el.textContent=value;
    return el;
  };
  const button=(cls,action)=>{
    const el=node('button',cls);el.type='button';el.addEventListener('click',action);return el;
  };
  const glyph=(name)=>{
    const el=node('span','desk-icon');
    el.innerHTML=window.gregalIcon?.(name)||'';
    return el;
  };
  const arrow=()=>{
    const el=node('span','desk-link-arrow');
    el.innerHTML='<svg viewBox="0 0 16 16" width="16" height="16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3.5 12.5l9-9M4.5 3.5h8v8"/></svg>';
    return el;
  };

  // Editable CSS inks make the contour drawing work with every theme.
  function horizon(){
    const sky=document.querySelector('#hero .workspace-sky');
    if(!sky||sky.firstChild)return;
    const series=(n,fn)=>Array.from({length:n},(_,i)=>fn(i)).join('');
    sky.innerHTML=`<svg viewBox="0 0 430 170" fill="none" preserveAspectRatio="xMaxYMid meet">
      <defs>
        <linearGradient id="desk-sun" x1="0" x2="0" y1="0" y2="1">
          <stop stop-color="var(--desk-coral)"/><stop offset="1" stop-color="var(--desk-sand)"/>
        </linearGradient>
        <linearGradient id="desk-fade"><stop stop-color="white" stop-opacity="0"/>
          <stop offset=".23" stop-color="white"/><stop offset=".85" stop-color="white"/><stop offset="1" stop-color="white" stop-opacity="0"/>
        </linearGradient>
        <mask id="desk-mask"><rect width="430" height="170" fill="url(#desk-fade)"/></mask>
        <clipPath id="desk-disc"><circle cx="275" cy="72" r="44"/></clipPath>
      </defs>
      <g mask="url(#desk-mask)">
        <g fill="currentColor" opacity=".18">${series(7,y=>series(19,x=>`<circle cx="${44+x*20}" cy="${17+y*20}" r=".8"/>`))}</g>
        <g clip-path="url(#desk-disc)"><path fill="url(#desk-sun)" d="M225 22h100v100H225z"/>
          <g stroke="var(--bg)" opacity=".74">${series(11,i=>`<path stroke-width="${.4+i*.18}" d="M225 ${61+i*4.4}h110"/>`)}</g>
        </g>
        <path stroke="var(--desk-ochre)" stroke-opacity=".44" stroke-dasharray="3 5" d="M207 80a68 68 0 0 1 136 0"/>
        <g stroke-width="1.1" stroke="var(--desk-ochre)">${series(14,i=>`<path opacity="${.43+i*.018}" d="M-5 ${99+i*.9}Q55 ${117+i*1.1} 107 ${76+i*2.9}T204 ${58+i*4}C282 ${108+i*1.6} 310 ${98+i*3.1} 434 ${52+i*2.9}"/>`)}</g>
        <path fill="var(--bg)" d="M0 123C77 74 119 58 196 99S300 152 431 67V190H0Z"/>
        <g stroke="var(--desk-teal)" stroke-width="1.15">${series(18,i=>`<path opacity="${.86-i*.026}" d="M-2 ${122+i*.65}C77 ${73+i*3.9} 119 ${57+i*3.8} 196 ${98+i*2.55}S300 ${151-i*2.1} 435 ${66+i*3.5}"/>`)}</g>
        <path d="M60 106C129 136 183 130 255 93S358 87 416 95" stroke="var(--desk-dark)" stroke-width="1.8"/>
        <g fill="var(--bg)" stroke="var(--desk-dark)" stroke-width="2">
          <circle cx="119" cy="121" r="4.3"/><circle cx="255" cy="93" r="4.3"/><circle cx="364" cy="86" r="4.3"/>
        </g>
        <g stroke="var(--desk-dark)" stroke-width="1.2"><path d="M177 22h11m-5.5-5.5v11 M363 47h10m-5-5v10 M74 55h7m-3.5-3.5v7"/></g>
      </g></svg>`;
  }

  function breeze(){
    const wind=node('div','desk-breeze');
    wind.setAttribute('aria-hidden','true');
    const waves=Array.from({length:14},(_,i)=>`<path d="M-4 ${39+i*5}C109 ${115-i*5} 198 ${-46+i*10} 308 ${45+i*2.8}S482 ${134-i*5.2} 594 ${71-i*3.5}S722 ${51+i*3} 808 ${58+i*2}"/>`).join('');
    wind.innerHTML=`<svg viewBox="0 0 800 142" fill="none">
      <defs>
        <linearGradient id="wind-tint">
          <stop stop-color="var(--desk-teal)" stop-opacity="0"/>
          <stop offset=".18" stop-color="var(--desk-teal)" stop-opacity=".75"/>
          <stop offset=".43" stop-color="var(--desk-teal)" stop-opacity=".18"/>
          <stop offset=".57" stop-color="var(--vw-host,var(--desk-coral))" stop-opacity=".27"/>
          <stop offset=".79" stop-color="color-mix(in srgb,var(--vw-host,var(--desk-coral)) 64%,var(--desk-coral))" stop-opacity=".85"/>
          <stop offset="1" stop-color="var(--desk-coral)" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <g stroke="url(#wind-tint)" stroke-width="1.1" opacity=".76">${waves}</g>
      <g fill="var(--desk-teal)"><path d="M241 14Q242 24 252 25Q242 26 241 36Q240 26 230 25Q240 24 241 14"/><circle cx="174" cy="94" r="3.3"/></g>
      <g fill="var(--desk-coral)"><circle cx="610" cy="101" r="4.1"/><path d="M509 20Q510 28 518 29Q510 30 509 38Q508 30 500 29Q508 28 509 20"/></g>
    </svg>`;
    return wind;
  }
  function preview(container,indices){
    const stack=node('span','desk-prints');
    stack.setAttribute('aria-hidden','true');
    const canvases=indices.map(index=>{
      const c=node('canvas','desk-poster');c.width=184;c.height=230;stack.append(c);
      return {c,index};
    });
    container.append(stack);
    const paint=()=>canvases.forEach(({c,index})=>window.gregalDesignPreview?.(c,index));
    if(window.gregalDesignPreview)paint();else window.addEventListener('gregal-design-ready',paint,{once:true});
    document.fonts?.ready.then(()=>{if(container.isConnected)paint();});
  }

  function assistant({content,route,state}){
    const welcome=content.querySelector('.vw-welcome');
    if(welcome)welcome.prepend(breeze());
    const shelf=node('section','desk-shelf');
    shelf.setAttribute('aria-label',t('Eines de l’assistent','Assistant tools'));
    const design=button('desk-design',()=>window.gregalDesign?.());
    const copy=node('span','desk-copy');
    copy.append(glyph('palette'),node('strong','',t('Estudi gràfic','Design studio')),
      node('span','',t('Crea un cartell, una invitació o una imatge.','Make a poster, invitation or image.')));
    design.append(copy);preview(design,[2,3,0]);
    const places=node('div','desk-places');
    const action=(icon,title,subtitle,run)=>{
      const go=button('desk-place',run);
      const text=node('span','desk-copy');
      text.append(node('strong','',title),node('span','',subtitle));
      go.append(glyph(icon),text,arrow());places.append(go);
    };
    const pending=state.asks?.length||0;
    const live=(state.tasks||[]).filter(x=>['started','working','running'].includes(x.status)).length;
    const date=new Intl.DateTimeFormat(ca()?'ca-ES':'en-GB',{weekday:'long',day:'numeric',month:'long'}).format(new Date());
    if(pending||live){
      action('task',t('Feina dels vents','Work in progress'),pending?`${pending} ${t('per revisar','to review')}`:`${live} ${t('en marxa','running')}`,()=>route('tasks'));
    }else{
      action('calendar',t('El meu dia','My day'),date.charAt(0).toUpperCase()+date.slice(1),()=>route('today'));
    }
    action('office','Gregal Docs',t('Escriu i comparteix documents','Write and share documents'),()=>window.gregalDocs?.home());
    shelf.append(design,places);content.append(shelf);
  }
  window.gregalDesk={assistant,horizon};
})();
