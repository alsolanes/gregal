// Editor de fulls en viu. El servidor calcula els valors i protegeix
// cada escriptura amb la versió del full. Només muntem el rectangle visible.
(function(root,factory){
  const api=factory(root.gregalSheetModel || require('./sheet-model.js'));
  if(typeof module==='object'&&module.exports)module.exports=api;
  else root.gregalSheetView=api;
})(typeof self!=='undefined'?self:this,function(M){
  'use strict';
  let sheetSequence=0;
  function view(box,doc,render,edit) {
    const D=box.ownerDocument,tx=edit.tx;
    const rich=!!D.defaultView?.gregalSheetTools;
    const ROW_H=rich?29:24,COL_W=rich?118:72;
    const el=(tag,cls,text)=>{
      const e=D.createElement(tag);if(cls)e.className=cls;if(text!==undefined)e.textContent=text;return e;
    };
    const sheets=new Map(doc.blocks.map(b=>[b.id,b])), initial=doc.version;
    const kept=(box.dataset.sheet||'').split(' ');
    let order=doc.blocks.map(b=>b.id), version=initial;
    let current=kept[0]===doc.id&&sheets.has(kept[1])?kept[1]:order[0]||'';
    const tabs=el('div','sheet-tabs'),ref=el('span','sheet-ref'),bar=el('input','sheet-formula');
    bar.setAttribute('aria-label',tx('Contingut de la cel·la','Cell content'));
    const head=el('div','sheet-bar'),notice=el('div','doc-conflict'),wrap=el('div','sheet-grid');
    head.append(ref,bar);
    notice.hidden=true;wrap.tabIndex=0;
    const prefix='gs-'+(++sheetSequence)+'-';
    if(rich){
      wrap.setAttribute('role','grid');
      wrap.setAttribute('aria-multiselectable','true');
    }
    box.replaceChildren(tabs,head,notice,wrap);
    const sheet=()=>sheets.get(current)||{name:'',version:0};
    const locale=tx('ca-ES','en-GB');
    let sel={c:0,r:1},tail=sel,base=0,typed=false,saving=false,disposed=false,ext,frame=0,flight=null;
    let selTd,dimensions,visible=[],painted='',lastSheet,scope={},dragging=null;
    const filters=new Map();
    const filtered=()=>measure().filter;
    const raw=()=>sheet().cells?.[M.address(sel)]||'';
    const range=()=>M.rect(sel,tail);
    const status=code=>edit.status?.(code,version);
    const history=new Map();
    const timeline=id=>{
      if(!history.has(id))history.set(id,{undo:[],redo:[],baseline:sheets.get(id)?.version});
      return history.get(id);
    };
    const canUndo=(key='undo')=>{
      const t=timeline(current);
      return t.baseline===sheet().version&&!!t[key].length;
    };

    function paintTabs() {
      const bs=order.map(id=>{
        const b=el('button','sheet-tab'+(id===current?' on':''),sheets.get(id).name);
        b.type='button';
        b.onclick=()=>leave(()=>show(id));
        if(rich){
          b.dataset.id=id;b.setAttribute('aria-pressed',String(id===current));
          b.ondblclick=()=>ext?.rename();
        }
        return b;
      });
      const add=el('button','sheet-add',tx('Full nou','New sheet'));
      add.type='button';add.onclick=addSheet;
      const position=tabs.scrollLeft;
      tabs.replaceChildren(...bs,add);
      if(rich)tabs.scrollLeft=position;
    }

    function measure() {
      const b=sheet();
      if(lastSheet===b&&dimensions)return dimensions;
      const used=M.extent(b);
      const widths=Object.entries(b.widths||{}).map(([k,v])=>({pos:M.parse(k+'1')?.c,extra:v-COL_W})).filter(x=>x.pos!==undefined).sort((a,b)=>a.pos-b.pos);
      let extra=0;
      for(const row of widths){extra+=row.extra;row.sum=extra;}
      const offset=c=>{
        if(!widths.length)return c*COL_W;
        let lo=0,hi=widths.length;
        while(lo<hi){const mid=(lo+hi)>>1;if(widths[mid].pos<c)lo=mid+1;else hi=mid;}
        return c*COL_W+(lo?widths[lo-1].sum:0);
      };
      const at=x=>{
        let lo=0,hi=M.LAST_COL;
        while(lo<hi){const mid=Math.ceil((lo+hi)/2);if(offset(mid)>x)hi=mid-1;else lo=mid;}
        return lo;
      };
      const width=c=>b.widths?.[M.column(c)]||COL_W;
      lastSheet=b;
      return dimensions={used,offset,at,width,filter:M.filterRows(b,filters.get(current),locale)};
    }
    function setFilter(options){
      if(typed||saving||disposed)return false;
      if(options)filters.set(current,options);
      else filters.delete(current);
      dimensions=null;painted='';
      const p=options?{c:options.rules[0].col,r:options.area.top}:sel;
      select(p);
      wrap.focus();
      return true;
    }
    function visiblePoint(p,dir=1){
      const f=filtered();
      return !f||f.has(p.r)?p:{...p,r:f.snap(p.r,dir)};
    }
    function highlight(){
      const a=range();
      selTd=null;
      for(const {td,r,c,num} of visible){
        const chosen=r===sel.r&&c===sel.c;
        const inside=c>=a.left&&c<=a.right&&r>=a.top&&r<=a.bottom;
        if(chosen)selTd=td;
        td.className=(chosen?'sel':inside?'sx-chosen':'')+(num?' num':'');
        if(rich)td.setAttribute('aria-selected',String(inside));
      }
      if(rich){
        if(selTd)wrap.setAttribute('aria-activedescendant',selTd.id);
        else wrap.removeAttribute('aria-activedescendant');
      }
      if(rich)for(const th of wrap.querySelectorAll('th[data-col]')){
        const c=M.parse(th.dataset.col+'1').c;
        th.classList.toggle('sx-head',c>=a.left&&c<=a.right);
      }
      ref.textContent=M.label(a);
      ext?.refresh();
    }
    function paint(force=true){
      if(disposed)return;
      const b=sheet(),{used,offset,width,at,filter}=measure();
      if(filter&&!typed&&!filter.has(sel.r)){
        sel=visiblePoint(sel);tail=sel;
        bar.value=raw();base=b.version;
      }
      const cols=Math.min(M.LAST_COL+1,Math.max(rich?100:6,used.c+2,tail.c+1,sel.c+1));
      const extent=Math.min(M.LAST_ROW,Math.max(rich?1000:20,used.r+5,sel.r,tail.r,filter?.area.bottom||0));
      const rows=filter?filter.slot(extent+1)-1:extent;
      const y=wrap.scrollTop||0,x=wrap.scrollLeft||0;
      const first=rows>300?Math.min(rows,Math.max(1,Math.floor(y/ROW_H)-5)):1;
      const last=rows>300?Math.min(rows,first+Math.ceil((wrap.clientHeight||600)/ROW_H)+12):rows;
      const left=cols>50?Math.max(0,at(x)-3):0;
      const right=cols>50?Math.min(cols-1,at(x+(wrap.clientWidth||900))+4):cols-1;
      const windowKey=[first,last,left,right,cols,rows].join(':');
      if(!force&&painted===windowKey)return;
      painted=windowKey;
      scope={first,last,left,right,cols,rows};
      const tr=cells=>{const r=el('tr');if(rich)r.setAttribute('role','row');r.append(...cells);return r;};
      const gap=(tag,pixels)=>{
        const n=el(tag,'sx-gap');if(rich)n.setAttribute('aria-hidden','true');n.style.minWidth=pixels+'px';n.style.width=pixels+'px';
        return n;
      };
      const sides=(tag,cells)=>[
        ...(left>0?[gap(tag,offset(left))]:[]),...cells,...(right<cols-1?[gap(tag,offset(cols)-offset(right+1))]:[])
      ];
      const letters=[];
      for(let c=left;c<=right;c++){
        const th=el('th','',M.column(c));
        th.dataset.col=M.column(c);
        if(filter?.options.rules.some(x=>x.col===c))th.classList.add('sx-filtered');
        if(rich){
          th.style.width=th.style.minWidth=width(c)+'px';th.scope='col';
          th.setAttribute('role','columnheader');th.setAttribute('aria-colindex',c+2);
          th.onclick=e=>{if(e.target===th)leave(()=>select({c,r:1},{c,r:used.r}));};
          ext?.resizeGrip(th,c,width(c));
        }
        letters.push(th);
      }
      const corner=el('th');
      if(rich)corner.setAttribute('role','columnheader');
      const top=[corner,...sides('th',letters)];
      const body=[];
      visible=[];
      const row=r=>{
        const cells=[];
        for(let c=left;c<=right;c++){
          const k=M.column(c)+r,v=M.value(b,k);
          const td=el('td','',rich?M.display(b,k,locale):v);
          td.dataset.cell=k;
          visible.push({td,c,r,num:M.number(v)!==null&&!b.cells?.[k]?.startsWith("'")});
          if(rich) {
            const style=b.formats?.[k];
            if(style){
              if(style.bold)td.style.fontWeight='700';
              if(style.italic)td.style.fontStyle='italic';
              if(style.underline)td.style.textDecoration='underline';
              if(style.color)td.style.color=style.color;
              if(style.fill)td.style.backgroundColor=style.fill;
              if(style.align)td.style.textAlign=style.align;
              if(style.border)td.style.border='1px solid var(--gd-secondary)';
            }
            if(v)td.title=String(v);
            td.id=prefix+k;
            td.setAttribute('role','gridcell');
            td.setAttribute('aria-colindex',c+2);
            td.setAttribute('aria-label',k+' '+td.textContent);
          }
          td.onclick=e=>{
            if(dragging?.moved){dragging=null;return;}
            return leave(()=>select(e?.shiftKey?sel:{c,r},{c,r}));
          };
          td.ondblclick=()=>{bar.focus();bar.select?.();};
          cells.push(td);
        }
        const title=el('th','',String(r));
        if(rich){title.setAttribute('role','rowheader');title.scope='row';title.onclick=()=>leave(()=>select({c:0,r},{c:used.c,r}));}
        const line=tr([title,...sides('td',cells)]);
        if(rich)line.setAttribute('aria-rowindex',r+1);
        if(b.frozen&&r===1)line.className='sx-frozen';
        body.push(line);
      };
      const spacer=n=>{
        if(n<=0)return;
        const line=el('tr','sheet-spacer');if(rich)line.setAttribute('aria-hidden','true');line.style.height=n*ROW_H+'px';body.push(line);
      };
      if(first>1&&b.frozen)row(1);
      spacer(first-1-(b.frozen&&first>1?1:0));
      for(let i=first;i<=last;i++)row(filter?filter.at(i):i);
      spacer(rows-last);
      const thead=el('thead'),tbody=el('tbody'),table=el('table');
      thead.append(tr(top));tbody.append(...body);table.append(thead,tbody);
      if(rich){
        // Focus belongs to the scrolling element, which survives virtual
        // repaints. Indices keep the true sheet addresses across filters.
        wrap.setAttribute('aria-label',b.name||tx('Full de càlcul','Spreadsheet'));
        wrap.setAttribute('aria-colcount',cols+1);
        wrap.setAttribute('aria-rowcount',extent+1);
        table.style.width=(offset(cols)+48)+'px';
        table.setAttribute('role','presentation');
        thead.setAttribute('role','rowgroup');tbody.setAttribute('role','rowgroup');
        thead.firstChild.setAttribute('aria-rowindex','1');
      }
      wrap.replaceChildren(table);
      wrap.dataset.rows=first+'-'+last;
      highlight();
    }
    function select(p,end=p,options={}) {
      const start=M.clamp(p),finish=M.clamp(end);
      const up=finish.r<start.r||(finish.r===start.r&&start.r<sel.r);
      sel=visiblePoint(start,options.stopAtEnd||up?-1:1);
      tail=end===p?sel:visiblePoint(finish,finish.r<tail.r||options.stopAtEnd?-1:1);
      bar.value=raw();base=sheet().version;typed=false;notice.hidden=true;
      const {offset,width}=measure();
      const x=offset(tail.c),w=(wrap.clientWidth||800)-48,at=wrap.scrollLeft||0;
      const position=filtered()?.slot(tail.r)??tail.r;
      const top=(position-1)*ROW_H,h=(wrap.clientHeight||600)-ROW_H;
      // Grow virtual scroll space before jumping outside the current grid.
      if(rich&&painted&&(position>scope.rows||tail.c>=scope.cols))paint();
      if(!options.still){
        const pinned=sheet().frozen&&tail.r>1?ROW_H:0;
        if(top<(wrap.scrollTop||0)+pinned)wrap.scrollTop=Math.max(0,top-pinned);
        else if(top+ROW_H>(wrap.scrollTop||0)+h)wrap.scrollTop=top+ROW_H-h;
        if(x<at)wrap.scrollLeft=x;
        else if(x+width(tail.c)>at+w)wrap.scrollLeft=x+width(tail.c)-w;
      }
      if(!rich||!painted||position<scope.first||position>scope.last||tail.c<scope.left||tail.c>scope.right)paint();
      else highlight();
      if(!rich)selTd?.scrollIntoView({block:'nearest',inline:'nearest'});
      status(saving?'saving':'saved');
    }
    function show(id){
      if(id&&!sheets.has(id))return;
      current=id;box.dataset.sheet=doc.id+' '+id;
      painted='';wrap.scrollTop=0;wrap.scrollLeft=0;
      paintTabs();select({c:0,r:1});ext?.show();
      if(rich)tabs.querySelector('.on')?.scrollIntoView({block:'nearest',inline:'nearest'});
    }
    function store(id,b){
      const old=sheets.get(id);
      if(!old||b.version>=old.version)sheets.set(id,b);
      if(id===current)painted='';
    }
    function remember(timeline,step,key='undo'){
      const stack=timeline[key];
      const other=key==='undo'?'redo':'undo';
      step.bytes=JSON.stringify(step).length;
      stack.push(step);
      let bytes=0;
      for(let i=stack.length-1;i>=0;i--){
        bytes+=stack[i].bytes;
        if(i!==stack.length-1&&(bytes>8*1024*1024||stack.length-i>60)){stack.splice(0,i+1);break;}
      }
      if(!step.travel)timeline[other]=[];
    }
    function gridStamp(patches,skip,blocks){
      // Inverse patches only touch direct references in other sheets. Check
      // their current inputs again before undo so another editor's work wins.
      const refs={};
      for(const [id,p] of Object.entries(patches)){
        if(id===skip)continue;
        const b=blocks.get(id);if(!b)return null;
        refs[id]=M.inverse(b,p);
      }
      return JSON.stringify(refs);
    }
    async function performGrid(id,operation,travel){
      const timelineForSheet=timeline(id),previous=sheet().version,baseline=version;
      if(travel){
        const prev=timelineForSheet[travel].at(-1);
        if(!prev?.grid||prev.stamp!==gridStamp(operation.patches,id,sheets)){
          edit.error(tx('Han canviat les fórmules d’un altre full. Revisa-les abans de continuar.','Formulas changed in another sheet. Review them before continuing.'));
          return false;
        }
      }
      saving=true;status('saving');ext?.refresh();
      try{
        const result=await edit.api('/grid','POST',{...operation,base_version:baseline});
        if(disposed)return false;
        if(result.status!==200)throw Error(result.status===409?tx('El llibre ha canviat. Revisa els fulls i torna-ho a provar.','The workbook changed. Review the sheets and try again.'):result.body.error||String(result.status));
        const {doc:book,inverse}=result.body;
        const blocks=new Map(book.blocks.map(b=>[b.id,b]));
        for(const [key,b] of blocks)if(sheets.has(key))store(key,b);
        version=Math.max(version,book.version);
        const t=timelineForSheet;
        if(previous!==t.baseline){t.undo=[];t.redo=[];}
        if(travel)t[travel].pop();
        if(Object.keys(inverse).length){
          const step={grid:{patches:inverse},stamp:gridStamp(inverse,id,blocks),travel};
          remember(t,step,travel==='undo'?'redo':'undo');
        }
        t.baseline=blocks.get(id).version;
        if(t.baseline===sheets.get(id)?.version)history.set(id,t);
        else history.delete(id);
        if(!typed)select(sel,tail,{still:true});
        paint();status(typed?'pending':'saved');
        return true;
      }catch(e){status('error');edit.error(e.message||String(e));return false;}
      finally{saving=false;ext?.refresh();}
    }
    function commitGrid(operation,key){
      if(disposed||saving||typed||!notice.hidden)return Promise.resolve(false);
      flight=performGrid(current,operation,key);
      return flight;
    }
    function shift(axis,index,count){
      return commitGrid({shift:{axis,index,count,block:current}});
    }
    async function perform(id,payload,expected,movement) {
      const before=sheets.get(id),entry=timeline(id);
      if(!before||disposed)return false;
      saving=true;status('saving');ext?.refresh();
      try{
        const r=await edit.put(id,payload,expected);
        if(disposed)return false;
        if(r.status===409){
          const latest=r.body.block;
          if(latest)store(id,latest);
          history.delete(id);
          if(id===current){
            base=sheet().version;
            if(typed){
              notice.hidden=false;
              notice.textContent=tx("L'agent ha canviat aquest full",'The agent changed this sheet')+' · '+M.address(sel)+': '+(raw()||'—');
              status('conflict');
            }else{
              edit.error(tx('El full ha canviat. Revisa les dades i torna-ho a provar.','The sheet changed. Review the data and try again.'));
              status('error');
            }
            paint();
          }
          return false;
        }
        if(r.status!==200)throw Error(r.body.error||String(r.status));
        version=Math.max(version,r.body.version||0);
        const block=r.body.block;
        store(id,block);
        if(entry.baseline!==before.version){entry.undo=[];entry.redo=[];}
        if(!movement){
          remember(entry,{before:M.inverse(before,payload),after:payload});
        }else{
          const step=entry[movement].pop();
          if(step)entry[movement==='undo'?'redo':'undo'].push(step);
        }
        entry.baseline=block.version;
        if(sheets.get(id)?.version===block.version)history.set(id,entry);
        else history.delete(id);
        if(id===current){
          base=sheet().version;
          if(payload.name)paintTabs();
          if(!typed)bar.value=raw();
          paint();
        }
        status('saved');
        return true;
      }catch(e){status('error');edit.error(e.message||String(e));return false;}
      finally{saving=false;ext?.refresh();}
    }
    function write(payload,expected=sheet().version,movement){
      if(saving||disposed)return Promise.resolve(false);
      flight=perform(current,payload,expected,movement);
      return flight;
    }
    async function commit(dc=0,dr=0,go=()=>select({c:sel.c+dc,r:sel.r+dr})) {
      const p=sel,id=current,input=bar.value;
      if(typed&&(input!==raw()||!notice.hidden)){
        if(saving)return false;
        const ok=await write({cells:{[M.address(p)]:input}},base);
        if(!ok)return false;
        if(current!==id||sel!==p)return true;
        if(bar.value!==input){typed=true;status('pending');return false;}
      }
      typed=false;notice.hidden=true;
      go();wrap.focus();return true;
    }
    async function flush() {
      if(saving&&!await flight)return false;
      if(!notice.hidden)return false;
      if(typed&&!await commit(0,0,()=>{}))return false;
      return !saving&&!typed;
    }
    const leave=go=>saving?go():commit(0,0,go);
    function cancel(){select(sel);wrap.focus();}
    async function patch(payload,expect,move) {
      const id=current;
      if(saving||!notice.hidden)return false;
      if(typed&&!await flush())return false;
      if(current!==id)return false;
      return write(payload,expect,move);
    }
    async function undo(key='undo'){
      if(!canUndo(key)||typed||saving)return false;
      const log=timeline(current),step=log[key].at(-1);
      if(step.grid){
        if(filtered())return edit.error(tx('Treu els filtres per canviar files i columnes.','Clear filters to change rows and columns.'));
        return commitGrid(step.grid,key);
      }
      return patch(key==='undo'?step.before:step.after,log.baseline,key);
    }
    const moves={ArrowUp:[0,-1],ArrowDown:[0,1],ArrowLeft:[-1,0],ArrowRight:[1,0]};
    const clear=()=>{
      try{ return patch({cells:Object.fromEntries(M.keys(range(),filtered()).map(k=>[k,'']))}); }
      catch(e){ edit.error(tx('Selecciona com a màxim 50.000 cel·les.','Select at most 50,000 cells.')); }
    };
    wrap.onkeydown=e=>{
      if(e.isComposing)return;
      const mod=e.ctrlKey||e.metaKey,k=e.key;
      if(ext?.key(e))return;
      if(moves[k]){
        e.preventDefault();
        const [dc,dr]=moves[k],used=measure().used;
        const end=mod?{c:dc>0?used.c:dc<0?0:tail.c,r:dr>0?used.r:dr<0?1:tail.r}:{c:tail.c+dc,r:tail.r+dr};
        select(e.shiftKey?sel:end,end,{stopAtEnd:!!(mod&&dr>0)});
      }else if(k==='Home'||k==='End'){
        e.preventDefault();
        const used=measure().used;
        const p=k==='End'?{c:used.c,r:mod?used.r:tail.r}:{c:0,r:mod?1:tail.r};
        select(e.shiftKey?sel:p,p,{stopAtEnd:!!(mod&&k==='End')});
      }else if(k==='Tab'){
        e.preventDefault();select({c:tail.c+(e.shiftKey?-1:1),r:tail.r});
      }else if(k==='Enter'||k==='F2'){
        e.preventDefault();bar.focus();bar.setSelectionRange?.(bar.value.length,bar.value.length);
      }else if(k==='Delete'||k==='Backspace'){
        e.preventDefault();return clear();
      }else if(k==='Escape'){
        cancel();
      }else if(k.length===1&&!mod&&!e.altKey){
        e.preventDefault();bar.value=k;bar.oninput();bar.focus();
      }
    };
    const scroll=()=>{
      if(!rich){paint(false);return;}
      if(!frame)frame=requestAnimationFrame(()=>{frame=0;paint(false);});
    };
    wrap.onscroll=scroll;
    bar.oninput=()=>{typed=true;status('pending');};
    bar.onkeydown=e=>{
      if(e.isComposing)return;
      if(e.key==='Enter'||e.key==='Tab'){
        e.preventDefault();
        const d=e.shiftKey?-1:1;
        return commit(e.key==='Tab'?d:0,e.key==='Enter'?d:0);
      }
      if(e.key==='Escape'){e.preventDefault();cancel();}
    };
    async function addSheet() {
      if((typed||saving)&&!await flush())return;
      const used=new Set([...sheets.values()].map(b=>b.name.toLowerCase()));
      let n=order.length+1;
      while(used.has('sheet'+n))n++;
      try{
        const after=order.at(-1)||'';
        const r=await edit.post(after,{name:'Sheet'+n});
        if(r.status!==200){edit.error(r.body.error||String(r.status));return;}
        for(const b of r.body.blocks)ctl.apply({op:'insert',block:b,after,version:r.body.version});
        show(r.body.blocks.at(-1).id);
      }catch(e){edit.error(e.message||String(e));}
    }
    async function move(direction){
      if(!await flush())return;
      const i=order.indexOf(current),dest=i+direction;
      if(i<0||dest<0||dest>=order.length)return;
      const after=direction<0?order[i-2]||'':order[i+1];
      const result=await edit.move(current,after,version);
      if(result.status!==200){edit.error(result.body.error);return;}
      if(result.body.version<version)return;
      order=result.body.blocks.map(b=>b.id);
      for(const b of result.body.blocks)store(b.id,b);
      version=result.body.version;paintTabs();select(sel,tail,{still:true});
    }
    async function drop(){
      if(order.length<2||!await flush())return;
      const b=sheet();
      const result=await edit.del(current,b.version);
      if(result.status!==200){edit.error(result.body.error);return;}
      ctl.apply({op:'delete',block:{id:b.id},version:result.body.version});
    }

    const ctl={
      get version(){return version;},get selected(){return M.address(sel);},
      get sheet(){return current;},get sheetID(){return current;},
      get dirty(){return typed||saving;},
      get filter(){return filtered();},setFilter,
      get active(){return sheet();},get order(){return order;},
      get area(){return range();},get sel(){return sel;},get busy(){return saving;},
      bar,wrap,show,commit,cancel,flush,patch,select,undo,canUndo,shift,move,drop,clear,leave,
      find:rich?()=>ext.find():undefined,
      selection:()=>({block:current,quote:M.label(range())+' · '+sheet().name}),
      locate({block,quote}){
        const a=M.rangeOf(quote.split(' · ')[0]);if(!a||!sheets.has(block))return false;
        leave(()=>{show(block);select({c:a.left,r:a.top},{c:a.right,r:a.bottom});});
        return true;
      },
      bindPrinter(fn){ctl.printArea=fn;},print:area=>ext?.print(area),
      apply(c){
        if(c.version<=initial||disposed)return false;
        if(c.op==='order'){
          if(c.version>=version&&c.order?.length===sheets.size&&c.order.every(id=>sheets.has(id)))order=[...c.order];
          version=Math.max(version,c.version);paintTabs();ext?.refresh();return true;
        }
        if(!c.block)return false;
        version=Math.max(version,c.version);
        const id=c.block.id;
        if(c.op==='insert'&&!sheets.has(id)){
          order.splice(c.after?order.indexOf(c.after)+1:0,0,id);store(id,c.block);
          if(!current){show(id);return true;}
        }else if(c.op==='replace'&&sheets.has(id)){
          const old=sheets.get(id);
          if(c.block.version<old.version)return false;
          store(id,c.block);
          if(id===current&&!typed){bar.value=raw();base=c.block.version;}
        }else if(c.op==='delete'&&sheets.has(id)){
          sheets.delete(id);history.delete(id);filters.delete(id);order=order.filter(k=>k!==id);
          if(id===current){show(order[0]||'');return true;}
        }
        paintTabs();if(id===current)paint();return true;
      },
      destroy(){disposed=true;if(frame)cancelAnimationFrame(frame);ext?.destroy();}
    };
    if(rich){
      ext=D.defaultView.gregalSheetTools.start({M,box,head,ref,tabs,notice,ctl,tx,edit,scroll});
      wrap.onpointerdown=e=>{
        dragging=null;
        if(e.button!==0||typed||saving||e.pointerType==='touch')return;
        const p=M.parse(e.target.dataset.cell);
        if(!p)return;
        dragging={from:e.shiftKey?sel:p,id:e.pointerId};
      };
      wrap.onpointerover=e=>{
        const to=M.parse(e.target.dataset.cell);
        if(!dragging||e.pointerId!==dragging.id||e.buttons!==1||!to)return;
        dragging.moved=true;
        select(dragging.from,to,{still:true});
        wrap.focus({preventScroll:true});
      };
    }
    paintTabs();select(sel);ext?.show();
    return ctl;
  }
  return {view,column:M.column};
});
