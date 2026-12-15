const glyphs={
  new:'M6 3h8l5 5v13H6z M14 3v6h5 M9 14h7 M12.5 10.5v7',
  folder:'M3 19V5h6l2 3h10v11Z M3 10h18', file:'M6 3h8l5 5v13H6z M14 3v6h5 M9 13h7M9 17h4',
  find:'M17 10a7 7 0 1 1-14 0 7 7 0 0 1 14 0 M15 15l6 6',
  code:'M7 6l-5 6 5 6M17 6l5 6-5 6M14 4l-4 16', down:'M6 9l6 6 6-6',right:'M9 6l6 6-6 6',
  check:'M4 13l5 5L20 6', close:'M6 6l12 12M6 18 18 6',
  open:'M13 3h8v8M21 3l-9 9M9 5H4v15h15v-5',
  save:'M5 3h11l5 5v12H4V3z M9 3v6h7V3M8 20v-6h9v6',
  reload:'M20 6v6h-6 M20 12a8 8 0 1 0-2 5',
  wrap:'M3 6h18M3 12h14a3 3 0 0 1 0 6h-6m3-3-3 3 3 3M3 18h3',
  send:'M4 4h16a1 1 0 0 1 1 1v11H10l-6 4V4Z M8 10h9 M13 7l4 3-4 3',
  download:'M4 15v5h16v-5M12 3v12M7 10l5 5 5-5',
  undo:'M9 5L3 11l6 6M3 11h10a7 7 0 0 1 7 7',
  redo:'M15 5l6 6-6 6M21 11H11a7 7 0 0 0-7 7',
  expand:'M9 4H4v5M15 4h5v5M20 15v5h-5M4 15v5h5',
  smaller:'M4 9h5V4M15 4v5h5M20 15h-5v5M4 15h5v5'
};
export const $=id=>document.getElementById(id);
export const G=()=>window.gregal;
export const t=(ca,en)=>document.documentElement.lang==='ca'?ca:en;
export function el(name,cls,text){
  const n=document.createElement(name);
  if(cls)n.className=cls;
  if(text!=null)n.textContent=text;
  return n;
}
export function icon(name){
  const n=el('span','cp-icon');
  n.setAttribute('aria-hidden','true');
  n.innerHTML=`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round"><path d="${glyphs[name]||glyphs.file}"/></svg>`;
  return n;
}
export function button(name,title,run,text){
  const n=el('button','cp-button');n.type='button';
  n.title=title;n.setAttribute('aria-label',title);
  if(name)n.append(icon(name));
  if(text)n.append(el('span','',text));
  if(run)n.onclick=run;
  return n;
}
export function say(node,message,bad=false){
  node.hidden=!message;
  node.textContent=message;
  node.classList.toggle('cp-warning',bad);
}
