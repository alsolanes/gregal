import { faceName } from './design-model.js';

// Fonts installed on this computer, where the browser can list them (the
// desktop app and Chromium browsers). The list stays in memory only.
let names=null;
export const canListFonts=()=>typeof globalThis.queryLocalFonts==='function';
export const installedFonts=()=>names;
export function familyNames(fonts,limit=600){
  return [...new Set(fonts.map(f=>f.family).filter(faceName))].sort((a,b)=>a.localeCompare(b)).slice(0,limit);
}
export async function loadFonts(){
  const found=familyNames(await globalThis.queryLocalFonts());
  if(!found.length)throw Error('fonts-denied');
  names=found;
  return names;
}
