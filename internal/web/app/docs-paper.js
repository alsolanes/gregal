(function(root,factory){
  const api=factory();
  if (typeof module==='object' && module.exports) module.exports=api;
  else root.gregalPaper=api;
})(typeof self!=='undefined'?self:this,function(){
  'use strict';
  const sizes={A3:[297,420],A4:[210,297],A5:[148,210],Letter:[215.9,279.4],Legal:[215.9,355.6]};
  const initial=Object.freeze({size:'A4',landscape:false,top:20,right:20,bottom:20,left:20,spacing:115,header:'',footer:'',numbered:false});
  const sides=['top','right','bottom','left'];
  const dimensions=p=>p.landscape?sizes[p.size].slice().reverse():sizes[p.size];
  const points=mm=>+(mm*72/25.4).toFixed(3);
  function errorOf(p,t=(a,b)=>b) {
    if(!p||!Object.hasOwn(sizes,p.size))return t('Tria la mida del paper.','Choose a paper size.');
    if(sides.some(k=>!Number.isInteger(p[k])||p[k]<5||p[k]>70))
      return t('Fes servir marges de 5 a 70 mm.','Choose margins of 5 to 70 mm.');
    const [w,h]=dimensions(p);
    if(w-p.left-p.right<50||h-p.top-p.bottom<50)
      return t('Deixa almenys 50 mm per al text en cada direcció.','Leave at least 50 mm for text in each direction.');
    if(!Number.isInteger(p.spacing)||p.spacing<90||p.spacing>300)
      return t('Tria un interlineat del 90 al 300 %.','Choose line spacing between 90 and 300%.');
    if([p.header,p.footer].some(s=>typeof s!=='string'||/[\x00-\x1f\x7f-\x9f\ufffe\uffff]/.test(s)||[...s].length>160))
      return t('Fes servir una sola línia de fins a 160 caràcters.','Use a single line of up to 160 characters.');
    if(p.header&&p.top<12||((p.footer||p.numbered)&&p.bottom<12))
      return t('Reserva un marge de 12 mm per a la capçalera o el peu.','Keep at least 12 mm of margin for the header or footer.');
    return '';
  }
  // The sheet is inserted with textContent. User strings only appear inside
  // quoted CSS values. An invalid layout may never inject a page rule.
  function printCSS(p){
    if(errorOf(p))return '';
    const [w,h]=dimensions(p);
    const quote=s=>'"'+s.replace(/["\\<>]/g,c=>'\\'+c.codePointAt(0).toString(16)+' ')+'"';
    const run=(pos,text)=>`@${pos}-center {content:${text};color:#546477;font:9pt/1.1 Arial,sans-serif;overflow:hidden;white-space:nowrap;${pos==='top'?'text-align:right;width:100%':''}}`;
    const header=p.header?run('top',quote(p.header)):'';
    const numbers=p.numbered?' counter(page) " / " counter(pages)':'';
    const footer=(p.footer||numbers)?run('bottom',quote(p.footer+(p.footer&&numbers?'\u2003':''))+numbers):'';
    return `@page {size:${w}mm ${h}mm;margin:${sides.map(k=>p[k]+'mm').join(' ')};${header}${footer}}`;
  }
  function apply(page,p,t=(a,b)=>b){
    if(!page)return;
    for(const name of ['--doc-page-w','--gp-h','--gp-spacing',...sides.map(s=>'--gp-'+s)])page.style.removeProperty(name);
    delete page.dataset.gpHeader;
    delete page.dataset.gpFooter;
    page.classList.remove('gp-paper');
    if(errorOf(p))return;
    const [w,h]=dimensions(p);
    page.classList.add('gp-paper');
    page.style.setProperty('--doc-page-w',points(w));
    page.style.setProperty('--gp-h',points(h));
    page.style.setProperty('--gp-spacing',p.spacing/100);
    for(const k of sides)page.style.setProperty('--gp-'+k,points(p[k]));
    if(p.header)page.dataset.gpHeader=p.header;
    if(p.footer||p.numbered)page.dataset.gpFooter=[p.footer,p.numbered?t('Numeració automàtica','Automatic page numbers'):''].filter(Boolean).join('\u2003');
  }
  function mount({pane,box,doc,api,tx:t,version,flush,signal,status}){
    const {button,element}=window.gregalDocWorkspace;
    const page=box.querySelector('.doc-editor'),foot=pane.querySelector('.gd-foot');
    const label=t('Configuració de pàgina','Page setup');
    const entry=button('paper',label,open);
    entry.classList.add('gp-entry');
    foot?.querySelector('.gd-zoom')?.before(entry);
    let current,applied=0,dialog,opening=false;
    function receive(p,v){
      if(v<applied||signal.aborted)return;
      current=p||null;
      applied=v;
      apply(page,current,t);
      const text=(current||initial).size;
      entry.querySelector('span')?.remove();
      entry.append(element('span','',text));
      entry.title=label+' · '+text;
      entry.setAttribute('aria-label',entry.title);
    }
    receive(doc.paper,doc.version);
    signal.addEventListener('abort',()=>{dialog?.close();dialog?.remove();entry.remove();},{once:true});

    async function open(){
      if(opening||dialog||signal.aborted)return;
      opening=true;
      try{if(!await flush()||signal.aborted)return;}finally{opening=false;}
      const base=version();
      const dlg=element('dialog','gp-dialog');
      dialog=dlg;
      dlg.setAttribute('aria-label',label);
      const form=element('form','gp-form');
      const head=element('div','gp-head');
      const dismiss=button('close',t('Tanca','Close'),()=>dlg.close());
      head.append(element('h2','',label),dismiss);
      const body=element('div','gp-content'), fields=element('div','gp-fields');
      const sample=element('div','gp-sample'), sizeHint=element('div','gp-size-hint');
      const preview=element('div','gp-preview');
      preview.setAttribute('aria-hidden','true');
      const top=element('div','gp-running gp-top');
      const end=element('div','gp-running gp-bottom');
      const content=element('div','gp-content-box');
      const title=page?.querySelector('.ProseMirror h1,.ProseMirror h2')?.textContent?.trim()||doc.title;
      content.append(element('strong','',title.slice(0,100)));
      const lines=[95,85,91,62,0,96,98,78,83,47,0,94,83,89,67,0,92,98,74,96,81,62,0,95,85,91];
      for(const pct of lines){
        const line=element('div','gp-sample-line');
        line.style.width=pct+'%';
        content.append(line);
      }
      preview.append(content,top,end);
      sample.append(preview,sizeHint);
      const controls={};
      const field=(root,key,name,el)=>{
        const wrap=element('label','gp-field');
        el.name=key;
        controls[key]=el;
        wrap.append(element('span','',name),el);root.append(wrap);
        return el;
      };
      const choose=(key,name,options)=>{
        const sel=field(fields,key,name,element('select'));
        for(const [key,text] of options)sel.append(new Option(text,key));
        return sel;
      };
      choose('size',t('Paper','Paper'),Object.keys(sizes).map(name=>[name,name]));
      choose('direction',t('Orientació','Orientation'),[['portrait',t('Vertical','Portrait')],['landscape',t('Horitzontal','Landscape')]]);
      const margins=element('fieldset','gp-margins');
      margins.append(element('legend','',t('Marges en mm','Margins in mm')));
      const names=[t('Superior','Top'),t('Dret','Right'),t('Inferior','Bottom'),t('Esquerre','Left')];
      const row=element('div','gp-margin-inputs');
      sides.forEach((side,i)=>Object.assign(field(row,side,names[i],element('input')),{type:'number',min:5,max:70,required:true}));
      margins.append(row);
      fields.append(margins);
      const opts=[90,100,115,125,132,150,175,200,250,300];
      if(current&&!opts.includes(current.spacing))opts.push(current.spacing);
      choose('spacing',t('Interlineat','Line spacing'),opts.sort((a,b)=>a-b).map(n=>[n,n+' %']));
      const check=element('label','gp-numbered');
      const numbered=controls.numbered=element('input');
      numbered.type='checkbox';numbered.name='numbered';
      check.append(numbered,element('span','',t('Numera les pàgines','Page numbers')));fields.append(check);
      for(const k of ['header','footer']){
        const name=k==='header'?t('Capçalera','Header'):t('Peu de pàgina','Footer');
        const input=field(fields,k,name,element('input'));
        input.maxLength=160;input.placeholder=t('Opcional','Optional');input.autocomplete='off';
        input.parentElement.classList.add('gp-wide');
      }
      const warning=element('div','gp-warning');
      warning.setAttribute('role','alert');
      const actions=element('div','gp-actions');
      const cancel=button(null,t('Cancel·la','Cancel'),()=>dlg.close(),t('Cancel·la','Cancel'));
      const reset=button(null,t('Valors del tema','Theme defaults'),()=>save(null),t('Valors del tema','Theme defaults'));
      reset.hidden=!current;
      const submit=element('button','gp-apply',t('Aplica','Apply'));
      submit.type='submit';actions.append(reset,cancel,submit);
      body.append(fields,sample);form.append(head,body,warning,actions);
      dlg.append(form);
      const model=()=>{
        const x={};
        for(const k of [...sides,'spacing'])x[k]=Number(controls[k].value);
        return {...x,size:controls.size.value,landscape:controls.direction.value==='landscape',
          header:controls.header.value.trim(),footer:controls.footer.value.trim(),numbered:numbered.checked};
      };
      function render(){
        const p=model(),[w,h]=dimensions(p);
        warning.textContent=errorOf(p,t);
        submit.disabled=!!warning.textContent;
        const maxW=sample.clientWidth-34,maxH=sample.clientHeight-74;
        const scale=Math.min(maxW/w,maxH/h);
        preview.style.width=Math.max(0,w*scale)+'px';
        preview.style.height=Math.max(0,h*scale)+'px';
        preview.style.setProperty('--gp-scale',Math.max(0,scale)+'px');
        preview.style.setProperty('--gp-leading',p.spacing/100);
        for(const k of sides)content.style[k]=Math.max(0,scale*p[k])+'px';
        top.textContent=p.header;end.textContent=[p.footer,p.numbered?'1 / 2':''].filter(Boolean).join('\u2003');
        top.style.top=scale*p.top/2+'px';end.style.bottom=scale*p.bottom/2+'px';
        for(const el of [top,end]){el.style.left=scale*p.left+'px';el.style.right=scale*p.right+'px';}
        sizeHint.textContent=p.size+'  ·  '+w+' × '+h+' mm';
      }
      let pending=false;
      async function save(p){
        if(pending||signal.aborted||p&&errorOf(p,t))return;
        pending=true;
        form.inert=true;
        try{
          const reply=await api('/paper',{base_version:base,...(p?{paper:p}:{reset:true})});
          if(!signal.aborted){receive(reply.paper,reply.version);status('saved',reply.version);dlg.close();}
        }catch(e){warning.textContent=e.message;}
        finally{pending=false;form.inert=false;}
      }
      const p=current||initial;
      for(const k of [...sides,'spacing','size','header','footer'])controls[k].value=p[k];
      controls.direction.value=p.landscape?'landscape':'portrait';
      numbered.checked=p.numbered;
      form.oninput=render;form.onsubmit=e=>{e.preventDefault();save(model());};
      const observer=new ResizeObserver(render);
      dlg.oncancel=e=>{if(pending)e.preventDefault();};
      dlg.onclose=()=>{observer.disconnect();dlg.remove();if(dialog===dlg)dialog=null;};
      pane.append(dlg);dlg.showModal();observer.observe(sample);render();
      controls.size.focus();
    }
    return {open,receive,printCSS:()=>printCSS(current)};
  }
  return {mount,initial,dimensions,points,printCSS,errorOf};
});
