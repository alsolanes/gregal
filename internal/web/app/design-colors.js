// The person's own colours, kept on this device and offered beside every
// colour choice. Only six-digit colour codes are stored or read back.
const KEY='gregal.design.colors',MOST=14;
const code=v=>typeof v==='string'&&/^#[\da-f]{6}$/i.test(v);

export function savedColors(store=globalThis.localStorage){
  try{
    const list=JSON.parse(store?.getItem(KEY)||'[]');
    return Array.isArray(list)?[...new Set(list.filter(code).map(v=>v.toLowerCase()))].slice(0,MOST):[];
  }catch{return [];}
}
function write(list,store){
  try{store?.setItem(KEY,JSON.stringify(list));}catch{/* private mode or a full store: the colours last for this visit */}
  return list;
}
// The newest colour goes first; the oldest drops off the end.
export function keepColor(color,store=globalThis.localStorage){
  if(!code(color))return savedColors(store);
  const c=color.toLowerCase();
  return write([c,...savedColors(store).filter(v=>v!==c)].slice(0,MOST),store);
}
export function dropColor(color,store=globalThis.localStorage){
  const c=String(color).toLowerCase();
  return write(savedColors(store).filter(v=>v!==c),store);
}
