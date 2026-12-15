(function(root,factory){
  if(typeof module==='object'&&module.exports)module.exports=factory(require('./doc-view.js'));
  else root.gregalDocInserts=factory(root.gregalDocView);
})(typeof self!=='undefined'?self:this,function(view){
  'use strict';
  function linkTarget(state){
    const type=state.schema.marks.link;
    const {from,to,$from,$to,empty}=state.selection;
    if(!$from.sameParent($to)||!$from.parent.inlineContent||!$from.parent.type.allowsMarkType(type))return null;
    const spans=[];
    $from.parent.forEach((node,off)=>{
      const mark=type.isInSet(node.marks),start=$from.start()+off;
      if(!mark)return;
      const prev=spans.at(-1);
      if(prev&&prev.to===start&&mark.eq(prev.mark))prev.to+=node.nodeSize;
      else spans.push({from:start,to:start+node.nodeSize,mark});
    });
    const run=spans.find(s=>from>=s.from&&to<=s.to&&(from<s.to||!empty))||spans.find(s=>empty&&from===s.to);
    const a=run&&empty?run.from:from;
    const b=run&&empty?run.to:to;
    return {from:a,to:b,label:state.doc.textBetween(a,b,' '),href:run?.mark.attrs.href||''};
  }
  function changeLink(state,target,href,label) {
    const {from,to}=target,tr=state.tr,type=state.schema.marks.link;
    if(!href)return tr.removeMark(from,to,type);
    const url=view.safeLink(href,true);
    if(!url)return null;
    const text=label.trim()||url;
    const mark=type.create({href:url});
    if(!target.label||text!==target.label){
      const inherited=state.doc.resolve(from).marks();
      return tr.replaceWith(from,to,state.schema.text(text,mark.addToSet(inherited)));
    }
    return tr.removeMark(from,to,type).addMark(from,to,mark);
  }
  function changeImage(state,pos,alt,percent,align){
    const n=state.doc.nodeAt(pos);
    if(n?.type.name!=='image')return null;
    const tr=state.tr.setNodeMarkup(pos,undefined,{...n.attrs,alt,
      title:percent>0?'width='+Math.min(100,Math.max(10,Math.round(percent)))+'%':null});
    const p=state.doc.resolve(pos);
    if(p.parent.childCount===1&&p.parent.type.name==='paragraph'){
      tr.setNodeAttribute(p.before(),'align',align||null);
    }
    return tr;
  }

  function mount({pane,page,tools,tableButton,pm,ed,pv,edit,signal}){
    const {element,button}=window.gregalDocWorkspace;
    const t=edit.tx;
    let active;
    const field=(parent,key,label,value,type='text')=>{
      const wrap=element('label','gp-field');
      const el=element('input');
      el.name=key;el.type=type;el.value=value;el.autocomplete='off';
      wrap.append(element('span','',label),el);
      parent.append(wrap);
      return el;
    };
    signal.addEventListener('abort',()=>{active?.close();active?.remove();},{once:true});
    function show(title,submit,make) {
      if(active||signal.aborted)return;
      const dlg=active=element('dialog','gp-dialog gi-dialog');
      dlg.setAttribute('aria-label',title);
      const form=element('form','gp-form');
      const head=element('div','gp-head'),body=element('div','gi-content');
      const foot=element('div','gp-actions');
      const action=element('button','gp-apply',submit);
      action.type='submit';
      const cancel=button(null,t('Cancel·la','Cancel'),()=>dlg.close(),t('Cancel·la','Cancel'));
      const warning=element('div','gp-warning');warning.setAttribute('role','alert');
      const original=ed.state.doc;
      const submitChange=run=>{
        if(ed.state.doc!==original){
          dlg.close();
          edit.error(t('Ha canviat el text. Torna a seleccionar el fragment.','The document changed. Select the text again.'));
          return;
        }
        run();dlg.close();
      };
      head.append(element('h2','',title),button('close',t('Tanca','Close'),()=>dlg.close()));
      foot.append(cancel,action);
      form.append(head,body,warning,foot);
      dlg.append(form);
      const fields=make({body,action,warning,foot,submitChange});
      if(!fields){active=null;return;}
      form.onsubmit=e=>{e.preventDefault();fields.accept();};
      dlg.onclose=()=>{
        dlg.remove();if(active===dlg)active=null;
        if(!signal.aborted)pv.focus();
      };
      pane.append(dlg);dlg.showModal();
      fields.focus?.focus();fields.focus?.select?.();
    }
    function link(){
      const target=linkTarget(ed.state);
      if(!target){edit.error(t('Selecciona el text d’un sol paràgraf.','Select text within a single paragraph.'));return;}
      const title=target.href?t('Edita l’enllaç','Edit link'):t('Insereix un enllaç','Insert link');
      show(title,target.href?t('Aplica','Apply'):t('Insereix','Insert'),({body,warning,foot,submitChange})=>{
        const text=field(body,'label',t('Text visible','Display text'),target.label);
        const url=field(body,'href',t('Adreça de l’enllaç','Link address'),target.href);
        url.placeholder='https://';url.inputMode='url';
        text.placeholder=t('L’adreça mateixa','Same as address');
        if(target.href){
          const remove=t('Treu l’enllaç','Remove link');
          foot.prepend(button(null,remove,()=>submitChange(()=>ed.dispatch(changeLink(ed.state,target,'',''))),remove));
        }
        return {focus:url,accept(){
          const v=view.safeLink(url.value,true);
          if(!v){warning.textContent=t('Escriu una adreça web o electrònica vàlida.','Enter a valid website or email address.');url.focus();return;}
          submitChange(()=>ed.dispatch(changeLink(ed.state,target,v,text.value)));
        }};
      });
    }
    function insertTable(){
      show(t('Insereix una taula','Insert a table'),t('Insereix','Insert'),({body,submitChange})=>{
        const grid=element('div','gi-grid');
        const size=element('div','gi-size');
        const row=element('div','gi-row');
        const rows=field(row,'rows',t('Files','Rows'),'3','number');
        const cols=field(row,'cols',t('Columnes','Columns'),'3','number');
        Object.assign(rows,{min:1,max:50,required:true});
        Object.assign(cols,{min:1,max:20,required:true});
        body.append(grid,size,row);
        function highlight(r,c){
          size.textContent=`${r} × ${c}`;
          for(const [i,n] of [...grid.children].entries())n.classList.toggle('gi-fill',Math.floor(i/9)<r&&i%9<c);
        }
        const add=(r,c)=>submitChange(()=>ed.run(view.table(r,c)));
        for(let r=1;r<=6;r++){
          for(let c=1;c<=9;c++){
            const item=element('button');
            item.type='button';item.setAttribute('aria-label',`${r} × ${c}`);
            item.ariaHidden='true';item.tabIndex=-1;
            item.onpointerenter=()=>highlight(r,c);
            item.onclick=()=>add(r,c);
            grid.append(item);
          }
        }
        grid.onpointerleave=rows.oninput=cols.oninput=()=>highlight(+rows.value,+cols.value);
        highlight(3,3);
        return {focus:rows,accept:()=>add(+rows.value,+cols.value)};
      });
    }
    const picture=t('Ajusta la imatge','Edit image');
    function image(pos,src){
      const node=ed.state.doc.nodeAt(pos);
      if(node?.type.name!=='image')return;
      show(picture,t('Aplica','Apply'),({body,submitChange})=>{
        if(src?.startsWith('blob:')){
          const area=element('div','gi-preview'),img=element('img');img.alt='';img.src=src;area.append(img);body.append(area);
        }
        const alt=field(body,'alt',t('Descripció de la imatge','Image description'),node.attrs.alt||'');
        alt.maxLength=500;
        const row=element('div','gi-row gi-width');
        const width=view.imageSize(node.attrs.title);
        const range=field(row,'width',t('Amplada','Width'),String(width||100),'range');
        Object.assign(range,{min:10,max:100,step:1,value:width||100});
        const label=element('output');
        const natural=t('Original','Original');
        const reset=button(null,natural,()=>{percent=0;range.value=100;render();},natural);
        row.append(label,reset);body.append(row);
        const parent=ed.state.doc.resolve(pos).parent;
        let percent=width, align=parent.attrs.align||'';
        const justify=element('div','gi-align');
        function render(){
          label.textContent=percent?percent+'%':t('Auto','Auto');
          const img=body.querySelector('img');
          if(img){img.style.width=percent?percent+'%':'auto';img.parentElement.style.justifyContent=align==='right'?'end':align==='center'?'center':'start';}
          for(const b of justify.children)b.setAttribute('aria-pressed',String((align||'left')===b.dataset.align));
        }
        range.oninput=()=>{percent=+range.value;render();};
        if(parent.childCount===1&&parent.type.name==='paragraph'){
          for(const [v,s] of [['left',t('Esquerra','Left')],['center',t('Centre','Center')],['right',t('Dreta','Right')]]){
            const b=button(null,s,()=>{align=v;render();},s);
            b.dataset.align=v;justify.append(b);
          }
          body.append(justify);
        }
        render();
        return {focus:alt,accept:()=>submitChange(()=>ed.dispatch(changeImage(ed.state,pos,alt.value,percent,align)))};
      });
    }
    function imageAt(target){
      const pos=pv.posAtDOM(target,0);
      if(pos>=0)image(pos,target.src);
    }
    page.addEventListener('dblclick',e=>{
      const node=e.target.closest('img,a');
      if(!node||!page.contains(node))return;
      e.preventDefault();
      if(node.tagName==='IMG')imageAt(node);
      else{
        const p=pv.posAtDOM(node,0);
        if(p>=0){
          ed.dispatch(ed.state.tr.setSelection(pm.TextSelection.create(ed.state.doc,p)));
          link();
        }
      }
    },{signal});
    page.addEventListener('keydown',e=>{
      const sel=ed.state.selection;
      if(e.key==='Enter'&&e.altKey&&sel.node?.type.name==='image'){
        e.preventDefault();e.stopPropagation();image(sel.from,pv.nodeDOM(sel.from)?.src);
      }
    },{signal,capture:true});
    tools.link.onclick=link;
    tableButton.onclick=insertTable;
    return {
      editImage(){
        const sel=ed.state.selection;
        if(sel.node?.type.name==='image')image(sel.from,pv.nodeDOM(sel.from)?.src);
        else edit.error(t('Selecciona una imatge del document.','Select an image in the document.'));
      }
    };
  }
  return {mount,linkTarget,changeLink,changeImage};
});
