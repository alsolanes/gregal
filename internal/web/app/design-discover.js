import { createSeries, randomSeed } from './design-compose.js';
import { paint } from './design-render.js';

// A new local set costs no provider call. Keep previous sets so an idea is
// recoverable after shuffling, even when it was never opened in the editor.
export function discover(dlg,t,first){
  const root=dlg.querySelector('.ds-discover');
  const area=root.querySelector('.ds-gallery');
  const prev=root.querySelector('[data-do=earlierIdeas]');
  const forward=root.querySelector('[data-do=laterIdeas]');
  const history=[];
  let at=-1;
  const active=()=>history[at];
  const cards=Array.from({length:4},(_,i)=>{
    const button=document.createElement('button');
    button.type='button';button.dataset.do='design-'+(first+i);
    const frame=document.createElement('div'),image=document.createElement('canvas'),title=document.createElement('span');
    frame.append(image);button.append(frame,title);area.append(button);
    return {image,title,button};
  });
  function render(){
    const designs=active();
    for(const [i,{image,title,button}] of cards.entries()){
      const d=designs[i];
      title.textContent=d.title;button.setAttribute('aria-label',d.title);
      paint(image,d,null,256);
    }
    prev.disabled=!at;
    const label=at===history.length-1?t('Més idees','More ideas'):t('Següent','Next');
    forward.querySelector('span').textContent=label;
    forward.setAttribute('aria-label',label);
    forward.title=label;
    root.querySelector('[role=status]').textContent=designs.map(d=>d.title).join(', ');
  }
  function next(){
    if(at+1===history.length){
      const picks=[],seen=new Set();
      for(let i=0;picks.length<cards.length;i++){
        const series=createSeries({language:t('ca','en'),seed:randomSeed(),width:1080,height:1350});
        const card=series[picks.length===0?0:picks.length===1?2:randomSeed()%4];
        if(i<14&&seen.has(card.doc.title))continue;
        picks.push(card.doc);seen.add(card.doc.title);
      }
      history.push(picks);
      if(history.length>18){history.shift();at--;}
    }
    at++;render();
  }
  function previous(){if(at>0){at--;render();}}
  next();
  return {next,previous,render,get:index=>active()[index-first]};
}
