// Present an immutable snapshot. Live edits arriving during a talk only
// affect the editor, never the projected order or the slide on screen.
(function(root) {
  'use strict';
  function play({box,items,at=0,paint,t,done}){
    if(!items.length)return;
    const {element:el,button,icon}=root.gregalDocWorkspace;
    const abort=new AbortController(),{signal}=abort;
    const dlg=el('dialog','dx-player');
    dlg.setAttribute('aria-label',t('Presentació','Slideshow'));
    const stage=el('div','dx-stage'),paper=el('div','dx-screen');
    const info=el('aside','dx-speaker'),next=el('div','dx-next'),notes=el('p','dx-script');
    const controls=el('div','dx-playbar'),count=el('output','dx-counter');
    const clock=el('time','dx-clock','00:00'),pointer=el('div','dx-pointer');
    let index=at,time=0,start=performance.now(),paused=false,hide=0,entered=false,closed=false;
    const tool=(name,title,run)=>{
      const b=button(name,title,run);b.dataset.play=name;
      controls.append(b);return b;
    };
    const flag=(b,on)=>b.setAttribute('aria-pressed',String(!!on));
    const showTools=()=>{
      dlg.classList.remove('dx-quiet');
      clearTimeout(hide);
      hide=setTimeout(()=>{
        if(!controls.matches(':hover')&&!controls.matches(':focus-within'))dlg.classList.add('dx-quiet');
      },2400);
    };
    function tick(){
      const seconds=Math.floor((time+(paused?0:performance.now()-start))/1000);
      clock.textContent=String(Math.floor(seconds/60)).padStart(2,'0')+':'+String(seconds%60).padStart(2,'0');
    }
    function pause(){
      if(paused)start=performance.now();else time+=performance.now()-start;
      paused=!paused;
      timer.replaceChildren(icon(paused?'resume':'pause'));
      const label=paused?t('Continua el cronòmetre','Resume timer'):t('Posa el cronòmetre en pausa','Pause timer');
      timer.title=label;timer.setAttribute('aria-label',label);
      tick();
    }
    function refresh(){
      const slide=items[index];
      count.textContent=(index+1)+' / '+items.length;
      count.setAttribute('aria-label',t('Diapositiva ','Slide ')+count.textContent);
      paint(paper,slide.slide);
      paper.setAttribute('aria-label',slide.slide.title||count.getAttribute('aria-label'));
      paper.classList.remove('dx-enter');
      paper.getBoundingClientRect();paper.classList.add('dx-enter');
      prev.disabled=index<1;forward.disabled=index===items.length-1;
      if(!info.hidden){
        if(!forward.disabled)paint(next,items[index+1].slide);
        else next.textContent=t('Final de la presentació','End of presentation');
        notes.textContent=slide.slide.notes||t('No hi ha notes.','No speaker notes.');
        notes.scrollTop=0;
      }
    }
    function go(to){
      if(to<0||to>=items.length||to===index)return;
      if(dlg.classList.contains('dx-black'))blackout();
      index=to;refresh();showTools();
    }
    function blackout(){flag(blank,dlg.classList.toggle('dx-black'));}
    function laser(){
      pointer.hidden=!pointer.hidden;
      flag(beam,!pointer.hidden);
      stage.classList.toggle('dx-aim',!pointer.hidden);
    }
    function speaker(){
      info.hidden=!info.hidden;
      flag(presenter,!info.hidden);
      refresh();
    }
    async function full(){
      try{
        if(document.fullscreenElement){
          if(entered)await document.exitFullscreen();
        }else if(document.fullscreenEnabled){
          await document.documentElement.requestFullscreen();
          entered=true;
          if(closed&&document.fullscreenElement)await document.exitFullscreen();
        }
      }catch{fullscreen.hidden=true;}
    }
    function close(){
      if(closed)return;
      closed=true;clearTimeout(hide);clearInterval(interval);abort.abort();
      dlg.close();dlg.remove();
      if(entered&&document.fullscreenElement)document.exitFullscreen().catch(()=>{});
      done(items[index].id);
    }
    const prev=tool('left',t('Anterior','Previous')+' (←)',()=>go(index-1));
    count.setAttribute('aria-live','polite');controls.append(count);
    const forward=tool('right',t('Següent','Next')+' (→)',()=>go(index+1));
    const presenter=tool('notes',t('Mostra les notes en aquesta pantalla','Show notes on this screen')+' (N)',speaker);
    const beam=tool('laser',t('Punter','Laser pointer')+' (L)',laser);
    const blank=tool('blank',t('Pantalla negra','Black screen')+' (B)',blackout);
    const fullscreen=tool('fullscreen',t('Pantalla completa','Full screen')+' (F)',full);
    tool('close',t('Acaba la presentació','End slideshow')+' (Esc)',close);
    fullscreen.hidden=!document.fullscreenEnabled||!!document.fullscreenElement;
    for(const b of [presenter,beam,blank])flag(b,false);
    const row=el('div','dx-time');
    const timer=button('pause',t('Posa el cronòmetre en pausa','Pause timer'),pause);
    const restart=button('retry',t('Reinicia el cronòmetre','Reset timer'),()=>{time=0;start=performance.now();tick();});
    row.append(clock,timer,restart);
    info.append(row,el('h3','',t('A continuació','Up next')),next,el('h3','',t('Notes del presentador','Speaker notes')),notes);
    info.hidden=pointer.hidden=true;
    const interval=setInterval(tick,500);
    stage.append(paper,pointer);dlg.append(stage,info,controls);box.append(dlg);
    dlg.oncancel=e=>{e.preventDefault();close();};
    dlg.onkeydown=e=>{
      if(e.altKey||e.ctrlKey||e.metaKey||e.isComposing)return;
      const key=e.key.toLowerCase();
      if((key===' '||key==='enter')&&e.target.matches('button:focus-visible'))return;
      const action={
        arrowleft:()=>go(index-1),arrowup:()=>go(index-1),pageup:()=>go(index-1),backspace:()=>go(index-1),
        arrowright:()=>go(index+1),arrowdown:()=>go(index+1),pagedown:()=>go(index+1),
        ' ':()=>go(index+1),enter:()=>go(index+1),
        home:()=>go(0),end:()=>go(items.length-1),escape:close,
        f:full,b:blackout,'.':blackout,l:laser,n:speaker,t:pause
      }[key];
      if(!action)return;
      e.preventDefault();e.stopPropagation();action();
    };
    let x,y;
    stage.onpointerdown=e=>{x=e.clientX;y=e.clientY;};
    stage.onpointerup=e=>{
      if(e.button!==0||e.target.closest('a')||x===undefined)return;
      const dx=e.clientX-x,dy=e.clientY-y;x=undefined;
      if(Math.abs(dx)>50)go(index+(dx<0?1:-1));
      else if(Math.abs(dy)<8&&Math.abs(dx)<8&&pointer.hidden)go(index+(e.clientX<stage.clientWidth*.19?-1:1));
    };
    dlg.onpointermove=e=>{
      if(!pointer.hidden){
        const b=stage.getBoundingClientRect();
        pointer.style.transform=`translate(${e.clientX-b.left-6}px,${e.clientY-b.top-6}px)`;
      }
      showTools();
    };
    controls.addEventListener('pointerup',()=>{stage.focus({preventScroll:true});showTools();},{signal});
    dlg.addEventListener('focusin',showTools,{signal});
    document.addEventListener('fullscreenchange',()=>flag(fullscreen,document.fullscreenElement),{signal});
    stage.tabIndex=-1;
    dlg.showModal();stage.focus();refresh();showTools();
    return {close};
  }
  root.gregalDeckPlayer={play};
})(window);
