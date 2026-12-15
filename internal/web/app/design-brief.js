import { LIMITS } from './design-model.js';

// Match an explicit page specification outside names and URLs. Keep the
// original brief for the model. Only the fact checker needs the stripped copy.
const paper={A4:[2480,3508],A5:[1748,2480],A6:[1240,1748]};
const sizeCue=/(?:^|\s)(?:format|formato|mida|mides|dimensions?|dimensiones|size|cartell|cartel|pòster|poster|flyer|targeta|tarjeta|card|paper|banner|pancarta|fullet|folleto|lona|disseny|diseño|design|impressió|print)(?:\s+(?:en|a|de|in|of))?\s*[:=]?\s*$/iu;
const specifications=/[«“"][^»”"\n]*[»”"]|https?:\/\/\S+|\b(A[456])\b(?:[ \t]+(horitzontal|horizontal|apaisado|landscape|vertical|portrait))?|\b(\d{1,5}(?:[.,]\d{1,2})?)\s*[x×]\s*(\d{1,5}(?:[.,]\d{1,2})?)(?:\s*(px|mm|cm))?\b/giu;
export function briefFormat(brief){
  const sizes=new Map();
  const check=brief.replace(specifications,(text,page,orientation,w,h,unit,offset)=>{
    if(!page&&!w)return text;
    const prefix=brief.slice(0,offset);
    if(/(?:^|\s)(?:no|evita|sense|avoid|not|except|sin)\s+[^,.!?\n]{0,40}$/iu.test(prefix))return text;
    const alternative=sizes.size&&/(?:\b(?:o|i|y|or|and)|\/)\s*$/iu.test(prefix);
    if(prefix.trim()&&!alternative&&!sizeCue.test(prefix)&&unit?.toLowerCase()!=='px')return text;
    let size;
    if(page){
      size=paper[page.toUpperCase()];
      if(/^(?:horitzontal|horizontal|apaisado|landscape)$/iu.test(orientation))size=[size[1],size[0]];
    }else{
      const scale={mm:300/25.4,cm:300/2.54}[unit?.toLowerCase()]||1;
      size=[w,h].map(n=>Math.round(Number(n.replace(',','.'))*scale));
    }
    if(size.some(n=>n<128||n>LIMITS.side)||size[0]*size[1]>LIMITS.pixels)return text;
    sizes.set(size.join('x'),size);
    return ' ';
  });
  return {check,size:sizes.size===1?[...sizes.values()][0]:null};
}

// Only bring back information the author supplied. Run once before asking
// for a layout. Subsequent text edits (including deleting a place) take priority.
const normalize=s=>s.normalize('NFC').replace(/[’‘]/g,"'").replace(/\s+/gu,' ').trim().toLowerCase();
const limited=/\b(?:no|només|sols|solo|sólo|only|evita|avoid|exclou|exclude|except|excepte|omet|omite|omit|llevat|without|sin lugar|sense lloc|cap altre|ningún otro)\b/iu;
const city=String.raw`(?:[LlDd]['’])?\p{Lu}[\p{L}’'·-]*(?:[ \t]+(?:(?:de|del|dels|i la|la|les|el|els|al|da|di|van|of)[ \t]+)?(?:[LlDd]['’])?\p{Lu}[\p{L}’'·-]*){0,4}`;
const beforeDate=new RegExp(String.raw`(?:^|[\n.!?;·]\s*|\s(?:a|en|in|at)\s+)(${city})\s*[,·]\s*(?:el |on )?(?:0?[1-9]|[12]\d|3[01])(?=\s+(?:de\s+|d['’])\p{L}|[-./]\d{1,2}\b)`,'gu');
const beforeTitle=new RegExp(String.raw`(?:^|\s)(?:a|en|at|in)\s+(${city})\s*[,;]\s*(?:t[ií]tol|título|title)\b`,'gu');
const labelled=/(?:^|[\n.!?;·,])\s*(?:lloc|ubicació|espai|lugar|ubicación|venue|location)\s*[:=]\s*([^,.;!?\n]{1,78})(?=[,.;!?\n]|$)/giu;

export function briefPlace(brief){
  if(!brief||limited.test(brief))return '';
  brief=brief.normalize('NFC').replace(/[«“"][^»”"\n]*[»”"]/gu,'…');
  const names=new Map();
  for(const re of [labelled,beforeDate,beforeTitle]){
    for(const match of brief.matchAll(re)){
      const place=match[1].trim();
      if(/(?:\bper|\bpara)\s*$/iu.test(brief.slice(0,match.index)))continue;
      if(!place||place.length>78||/^(?:dia|data|date|fecha|quan|when|dilluns|dimarts|dimecres|dijous|divendres|dissabte|diumenge|monday|tuesday|wednesday|thursday|friday|saturday|sunday|lunes|martes|miércoles|jueves|viernes|sábado|domingo)$/iu.test(place))continue;
      names.set(normalize(place),place);
    }
  }
  return names.size===1?[...names.values()][0]:'';
}
export function keepPlace(plan,brief){
  if(plan.following?.length||plan.items?.length)return plan;
  const place=briefPlace(brief);
  if(!place)return plan;
  const printed=[plan.title,plan.eyebrow,plan.subtitle,plan.detail].map(x=>normalize(x||''));
  if(printed.some(s=>s.includes(normalize(place))))return plan;
  const detail=[place,plan.detail].filter(Boolean).join(' · ');
  return detail.length<=140?{...plan,detail}:plan;
}
