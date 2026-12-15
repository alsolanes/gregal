// The original stays in the browser. Only the working square is sent to Flux.
(() => {
  function surface(w,h) {
    const c=document.createElement('canvas');
    c.width=w;c.height=h;
    return c;
  }
  const blob=c=>new Promise((resolve,reject)=>c.toBlob(file=>file?resolve(file):reject(Error('PNG'))));
  const clamp=x=>Math.max(0,Math.min(x,1));
  window.gregalStudio=async function(source,onUse) {
    const ca=document.documentElement.lang==='ca', t=(a,b)=>ca?a:b;
    const modal=document.createElement('dialog');
    modal.className='image-studio';
    modal.setAttribute('aria-label',t('Estudi d’imatge','Image studio'));
    modal.innerHTML=`
      <header><strong>${t('Estudi d’imatge','Image studio')}</strong>
        <button data-close aria-label="${t('Tanca','Close')}">×</button></header>
      <div class="is-model">
        <span role="status" data-info></span>
        <select hidden data-provider aria-label="${t('Proveïdor de Flux','Flux provider')}"></select>
        <button hidden data-activate>${t('Desa com a model d’imatges','Save as image model')}</button>
        <button hidden data-connect>${t('Models i connexions','Models and connections')}</button>
        <button hidden data-refresh>${t('Torna-ho a comprovar','Check again')}</button>
      </div>
      <div class="is-stage">
        <button data-open>＋ ${t('Obre una foto','Open a photo')}</button>
        <canvas hidden></canvas>
      </div>
      <div class="is-actions">
        <input hidden type="file" accept="image/png,image/webp,image/jpeg">
        <button data-file>${t('Obre','Open')}</button>
        <button data-new>${t('Nova','New')}</button>
        <button data-undo>${t('Desfés','Undo')}</button>
        <button data-reset>${t('Tota la imatge','Whole image')}</button>
        <button data-use hidden>${onUse?t('Aplica al disseny','Apply to design'):t('Estudi gràfic','Design studio')}</button>
        <button data-save>${t('Descarrega','Download')} PNG</button>
      </div>
      <footer>
        <textarea maxlength="1500" rows="2"></textarea>
        <div><select aria-label="${t('Format','Format')}">
          <option value="draft">${t('Esborrany','Draft')} · 256</option>
          <option value="square">${t('Quadrat','Square')} · 1024</option>
          <option value="landscape">16 ∶ 9</option><option value="portrait">9 ∶ 16</option>
        </select>
        <button data-run></button></div>
      </footer>
      <output role="status"></output>`;
    document.body.append(modal);
    const $=sel=>modal.querySelector(sel);
    const button=name=>$('[data-'+name+']');
    const view=$('canvas'),prompt=$('textarea'), file=$('input'),status=$('output');
    const stack=[];
    let current=null,rect=null,origin=null,busy=false;
    const abort=new AbortController();
    const flux='flux2-klein-4b', info=button('info'), providers=button('provider');
    let ready=false, configuring=false;
    async function request(url,options={}){
      const response=await window.gregal.api(url,{...options,signal:abort.signal});
      if(!response.ok)throw Error((await response.text()).slice(0,180)||String(response.status));
      return response;
    }
    async function configure(save=false){
      if(configuring||busy)return;
      configuring=true;ready=false;
      providers.hidden=button('activate').hidden=button('refresh').hidden=button('connect').hidden=true;
      info.textContent=t('Comprovant el model…','Checking model…');
      sync();
      try{
        if(save&&providers.value){
          await request('/api/providers',{method:'POST',headers:{'Content-Type':'application/json'},
            body:JSON.stringify({action:'rol',role:'image',provider:providers.value,model:flux})});
        }
        const {images}=await (await request('/api/providers')).json();
        ready=images?.mode==='model'&&images.model?.trim().toLowerCase()===flux;
        if(ready){
          info.textContent=t('Model actiu','Active model')+' · '+images.provider+' / '+flux;
          return;
        }
        const currentModel=images?.mode==='model'?images.model:images?.mode==='off'?t('Desactivat','Off'):t('Automàtic','Automatic');
        info.textContent=t('Model actual','Current model')+' · '+currentModel+'. ';
        const {models}=await (await request('/api/models')).json();
        const choices=Object.entries(models||{}).filter(([,ids])=>ids.some(id=>id.trim().toLowerCase()===flux));
        providers.replaceChildren(...choices.map(([id])=>new Option(id+' / '+flux,id)));
        if(choices.length){
          providers.hidden=button('activate').hidden=false;
          info.textContent+=t('L’estudi necessita Flux. La tria també afecta les altres imatges del servidor.',
            'Studio requires Flux. This also changes image generation on this server.');
        }else{
          button('connect').hidden=!window.toggleProv||!document.getElementById('prov');
          info.textContent+=t('A Configuració → Models, afegeix un proveïdor que ofereixi ',
            'In Settings → Models, add a provider offering ')+flux+'.';
        }
      }catch(e){info.textContent=e.message}
      finally{configuring=false;button('refresh').hidden=ready;sync()}
    }
    button('refresh').onclick=()=>configure();
    button('activate').onclick=()=>configure(true);
    function draw() {
      if(!current)return;
      const ctx=view.getContext('2d');
      ctx.clearRect(0,0,view.width,view.height);
      ctx.drawImage(current,0,0);
      if(!rect)return;
      const {x,y,w,h}=rect;
      ctx.fillStyle='rgba(8,15,20,.50)';
      ctx.beginPath();ctx.rect(0,0,view.width,view.height);ctx.rect(x,y,w,h);ctx.fill('evenodd');
      ctx.strokeStyle='#ffcb73';ctx.lineWidth=2*view.width/Math.max(1,view.clientWidth);
      ctx.strokeRect(x,y,w,h);
    }
    function sync(msg) {
      view.hidden=!current;
      button('open').hidden=!!current;
      $('footer select').hidden=!!current;
      prompt.placeholder=current?t('Descriu el canvi que vols fer…','Describe your change…'):t('Descriu la imatge que vols crear…','Describe the image to create…');
      button('run').textContent=busy?t('Treballant…','Working…'):current?(rect?t('Retoca la zona','Edit selection'):t('Aplica el canvi','Apply edit')):t('Crea','Create');
      for(const b of modal.querySelectorAll('button:not([data-close]),select,textarea')) b.disabled=busy;
      button('run').disabled=busy||!ready;
      button('undo').disabled=busy||!stack.length;
      button('reset').disabled=busy||!rect;
      button('new').disabled=button('save').disabled=busy||!current;
      button('use').hidden=!current||(!onUse&&!window.gregalDesign);
      status.textContent=msg||(current?current.width+' × '+current.height+' · '+(rect?t('Només canviarà la zona marcada.','Only the selection will change.'):t('Arrossega per marcar una zona.','Drag to select a region.')):t('Crea amb text o tria una foto per editar-la.','Start with a prompt or edit a photo.'));
      draw();
    }
    function show(c,save=true){
      if(save&&current)stack.push(current);
      while(stack.length>4 || stack.reduce((n,a)=>n+a.width*a.height,0)>24000000)stack.shift();
      current=c;rect=origin=null;
      view.width=c?.width||1;view.height=c?.height||1;
      sync();
    }
    async function open(image){
      busy=true;sync();
      try{
        const img=image instanceof Blob?await createImageBitmap(image):image;
        if(!img.width||!img.height||(img.naturalWidth||img.width)*(img.naturalHeight||img.height)>16000000)throw Error(t('Tria una foto de fins a 16 Mpx.','Choose a photo up to 16 MP.'));
        const c=surface(img.naturalWidth||img.width,img.naturalHeight||img.height);
        c.getContext('2d').drawImage(img,0,0);
        img.close?.();show(c);
      }catch(e){status.textContent=e.message;return;}
      finally{busy=false;sync(status.textContent)}
    }
    const point=e=>{
      const b=view.getBoundingClientRect();
      return [Math.round(clamp((e.clientX-b.left)/b.width)*view.width),Math.round(clamp((e.clientY-b.top)/b.height)*view.height)];
    };
    view.onpointerdown=e=>{
      if(busy||!current||!e.isPrimary)return;
      view.setPointerCapture(e.pointerId);origin=point(e);
    };
    view.onpointermove=e=>{
      if(!origin||!e.isPrimary)return;
      const [x,y]=point(e),[a,b]=origin;
      rect={x:Math.min(a,x),y:Math.min(b,y),w:Math.abs(x-a),h:Math.abs(y-b)};draw();
    };
    view.onpointerup=view.onpointercancel=e=>{
      if(!origin)return;
      view.onpointermove(e);origin=null;
      if(!rect||rect.w<4||rect.h<4)rect=null;
      sync();
    };
    button('open').onclick=button('file').onclick=()=>file.click();
    file.onchange=()=>{if(file.files[0])open(file.files[0]);file.value=''};
    button('close').onclick=()=>modal.close();
    const parent=onUse&&document.querySelector('.design-studio[open]');
    let openingProviders=false;
    button('use').onclick=async()=>{
      if(!current||busy)return;
      if(onUse){
        busy=true;sync();
        try{
          if(!(await onUse(current))){sync(t('Comprova la mida de la imatge o el nombre de capes.','Check image size or number of layers.'));return;}
        }finally{busy=false;sync(status.textContent);}
      }else window.gregalDesign(current);
      modal.close();
    };
    button('connect').onclick=()=>{
      openingProviders=true;
      if(parent)parent.dispatchEvent(new Event('gregal-studio-suspend'));
      modal.close();
    };
    modal.onclose=async()=>{
      if(!openingProviders){abort.abort();modal.remove();return}
      // Preserve the canvas, selection, prompt and undo stack across the provider panel.
      openingProviders=false;
      const panel=document.getElementById('prov');
      try{
        await window.toggleProv(true);
        if(panel.style.display==='block')await new Promise(resolve=>{
          const observer=new MutationObserver(()=>{
            if(panel.style.display==='block')return;
            observer.disconnect();resolve();
          });
          observer.observe(panel,{attributes:true,attributeFilter:['style']});
        });
        if(parent)parent.dispatchEvent(new Event('gregal-studio-resume'));
        modal.showModal();configure();
      }catch(e){
        if(parent&&!parent.open)parent.dispatchEvent(new Event('gregal-studio-resume'));
        if(!modal.open)modal.showModal();
        info.textContent=e.message;
      }
    };
    button('undo').onclick=()=>show(stack.pop(),false);
    button('reset').onclick=()=>{rect=null;sync()};
    button('new').onclick=()=>{show(null);prompt.focus()};
    button('save').onclick=async()=>{
      const a=document.createElement('a');a.href=URL.createObjectURL(await blob(current));a.download='Gregal.png';a.click();
      setTimeout(()=>URL.revokeObjectURL(a.href),30000);
    };
    button('run').onclick=async()=>{
      if(!ready||busy||!prompt.value.trim()){prompt.focus();return}
      busy=true;sync(t('Processant amb Flux…','Processing with Flux…'));
      let error='';
      try{
        const form=new FormData();
        form.set('prompt',prompt.value.trim());form.set('shape',$('footer select').value);form.set('action',current?'edit':'create');
        let region,side,left,top;
        if(current){
          region=rect||{x:0,y:0,w:current.width,h:current.height};
          side=Math.max(region.w,region.h)*(rect?1.32:1);
          const center=(start,length,max)=>side>=max?(max-side)/2:Math.min(max-side,Math.max(0,start+(length-side)/2));
          left=center(region.x,region.w,current.width);top=center(region.y,region.h,current.height);
          const tile=surface(512,512),ctx=tile.getContext('2d');
          ctx.fillStyle='#fff';ctx.fillRect(0,0,512,512);
          ctx.drawImage(current,left,top,side,side,0,0,512,512);
          form.set('source',await blob(tile),'source.png');
        }
        const res=await window.gregal.api('/api/image/studio',{method:'POST',body:form,signal:abort.signal});
        if(res.status===409)ready=false;
        if(!res.ok)throw Error((await res.text()).slice(0,240));
        const img=await createImageBitmap(await res.blob());
        const next=surface(current?.width||img.width,current?.height||img.height);
        const ctx=next.getContext('2d');
        if(current){
          ctx.drawImage(current,0,0);
          if(!rect)ctx.drawImage(img,left,top,side,side);
          else {
            // Feather inward only. Draw the patch in its own clipped canvas.
            const {x,y,w,h}=region,patch=surface(w,h),p=patch.getContext('2d');
            p.drawImage(img,left-x,top-y,side,side);
            p.globalCompositeOperation='destination-in';
            const fade=Math.min(48,Math.min(w,h)*.12);
            for(const [a,b] of [[w,0],[0,h]]){
              const g=p.createLinearGradient(0,0,a,b),f=fade/(a+b);
              g.addColorStop(0,'transparent');g.addColorStop(f,'black');
              g.addColorStop(1-f,'black');g.addColorStop(1,'transparent');
              p.fillStyle=g;p.fillRect(0,0,w,h);
            }
            ctx.drawImage(patch,x,y);
          }
        }else ctx.drawImage(img,0,0);
        img.close();show(next);prompt.value='';
      }catch(e){error=e.message}
      finally{busy=false;sync(error);if(!ready)configure()}
    };
    modal.showModal();sync();
    if(source)await open(source);
    configure();
    prompt.focus();
  };
})();
