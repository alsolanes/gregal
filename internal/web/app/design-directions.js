import { colorCode, FONTS } from './design-model.js';
import { hex, contrast, readable, mix } from './design-inspiration.js';
import { PRINTS } from './design-prints.js';
import { respectBrief } from './design-text.js';
import { headlineStyle, typeRequest, visualMode } from './design-layout.js';

const subjects=[
  ['Sal de mar','Sea salt','Paisatges sonors','Soundscapes','Un viatge per la costa','A journey along the coast','landscape'],
  ['Flors de nit','Night bloom','Jardí obert','Open garden','Botànica a la llum de la lluna','Botany by moonlight','petals'],
  ['Òrbita','Orbit','Música electrònica','Electronic music','Noves freqüències','New frequencies','orbit'],
  ['Ritme lliure','Free rhythms','Cicle de jazz','Jazz sessions','Piano, baix i percussió','Piano, bass and drums','collage'],
  ['Plec a plec','Paper folds','Taller obert','Open workshop','Del paper a l’escultura','From paper to sculpture','folds'],
  ['Forma i llum','Shape and light','Arquitectura','Architecture','Una mirada al Mediterrani','A Mediterranean perspective','arches'],
  ['Espectre','Spectrum','Art digital','Digital art','Instal·lacions en moviment','Installations in motion','signal'],
  ['Solstici','Solstice','Cinema a la fresca','Outdoor cinema','Històries d’estiu','Summer stories','rays'],
];
const choose=(items,r)=>items[Math.floor(r()*items.length)];
const plain=s=>s.normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
const cues=[
  ['landscape',/landscape|waves?|paisat|muntany|mountain|river|onades|costa|sea\b|mar\b|riu\b|water/],
  ['petals',/flor|botanic|natura|garden|petal|flower|jardi/],
  ['orbit',/orbit|cercle|planet|circle|cosmi|lluna|space|moon/],
  ['arches',/arch|arcs?|deco|edifici|arquitect/],
  ['folds',/plec|fold|paper|origami/],
  ['rays',/raig|ray|sun|sol\b|retro/],
  ['collage',/collage|jazz|cut.?out|retall/],
  ['signal',/signal|ona\b|tecn|electr|neon|digital|cyber/],
];

function sample(language,r){
  const [ca,en,category,kind,tag,sub,motif]=choose(subjects,r);
  return language==='ca'?{title:ca,eyebrow:category,subtitle:tag,motif}:{title:en,eyebrow:kind,subtitle:sub,motif};
}

export function posterCopy({brief='',language,plan},r){
  if(plan?.title){
    const slots=['heading','detail','subtitle','detail'].map(kind=>({kind}));
    const [title,eyebrow,subtitle,detail]=respectBrief(brief,slots,[plan.title,plan.eyebrow,plan.subtitle,plan.detail]);
    const limit=brief.match(/(?:^|[\n.;!?])\s*(?:nom[eé]s|tan sols|solo|s[oó]lo|only)\s+(?:(?:el|the)\s+)?(?:t[ií]tol|title|t[ií]tulo)(?:\s+(?:i|y|and)\s+[«“"]([^»”"\n]{1,140})[»”"])?\s*[.!]?\s*$/iu);
    if(limit&&title&&!plan.following?.length)return {...plan,title,eyebrow:'',subtitle:'',detail:limit[1]||''};
    return {...plan,title,eyebrow,subtitle,detail};
  }
  if(!brief.trim())return sample(language,r);
  const [first,second,...rest]=brief.trim().split(/\n+/).map(s=>s.trim());
  const quoted=first.match(/[«“"]([^»”"]{1,160})[»”"]/u);
  return {title:quoted?.[1]||first,subtitle:second,detail:rest.join('\n')};
}

function hue(h,s,l){
  return hex([0,8,4].map(n=>{
    const k=(n+(h+720)/30)%12;
    return 255*(l-s*Math.min(l,1-l)*Math.max(-1,Math.min(k-3,9-k,1)));
  }));
}

function inks(r,style){
  const h=r()*360;
  const dark=/fosc|night|noir|dark|neon|nit\b/.test(style)||(!/pastel|clar|light/.test(style)&&r()<.32);
  const soft=/pastel|suau|watercol|aquarel/.test(style);
  const paper=hue(h+160,.42,.9+r()*.08),black=hue(h+175,.4,.092+r()*.09);
  const a=hue(h,.68+r()*.27,soft?.74:.53);
  const b=hue(h+choose([45,130,165,220,272],r),.64,soft?.65:.41);
  const d=hue(h+335,.79,dark?.66:.78);
  const set=[dark?black:paper,dark?paper:black,a,b,d];
  return /monocrom|monochrome|black and white|blanc i negre/.test(style)?set.map(c=>{const n=parseInt(c.slice(1,3),16);return hex([n,n,n]);}):set;
}

function palette(r,style,base,index){
  const set=inks(r,style);
  const typed=[...new Set(style.match(/#[a-f0-9]{6}\b/g)||[])].slice(0,5);
  (base||[]).slice(0,5).forEach((v,i)=>{if(colorCode(v))set[i]=v;});
  // A single brand color is the accent. With two or more keep every supplied
  // color available, even if a different ink is needed for readable type.
  typed.forEach((v,i)=>{set[typed.length===1?2:i]=v;});
  let [paper,ink,a,b,d]=set;
  if(index===1)[a,b,d]=[b,d,a];
  if(index===2)[paper,ink]=[ink,paper];
  if(index===3){
    [paper,a]=[a,paper];
    ink=[ink,a,d,b].sort((x,y)=>contrast(paper,y)-contrast(paper,x))[0];
    if(ink===a)a=set[1];
  }
  return [paper,readable(paper,ink),a,b,d];
}

function placements(aspect,preferred,r){
  const choices=aspect>1.3?['right','left','cover','top','bottom']:aspect<.74?['top','center','bottom','cover']:['center','bottom','top','cover','left','right'];
  const first=['left','right','center','top','bottom','cover'].includes(preferred)?preferred:choose(choices,r);
  const out=[first];
  const pool=choices.filter(v=>v!==first);
  while(out.length<4){
    const next=choose(pool.length?pool:['top','bottom'],r);
    out.push(next);pool.splice(pool.indexOf(next),1);
  }
  return out;
}

export function directions(options,r){
  const {reference,plan,style='',width,height}=options;
  const copy=posterCopy(options,r);
  if(options.copy)Object.assign(copy,options.copy[0],{following:options.copy.slice(1)});
  if(copy.items?.length)copy.items=copy.items.map((value,i)=>copy['item'+i]??value);
  const hint=plain(style+' '+(plan?.motif||'')+' '+(options.brief||''));
  const subject=cues.find(([,test])=>test.test(hint))?.[0];
  const primary=PRINTS.includes(plan?.motif)?plan.motif:subject||(PRINTS.includes(copy.motif)?copy.motif:choose(PRINTS,r));
  const alternatives=PRINTS.filter(v=>v!==primary);
  const fonts=Object.keys(FONTS).filter(f=>!['script','slab','round','impact'].includes(f)||plan?.font===f);
  const preferred=fonts.includes(plan?.font)?plan.font:/editorial|vintage|classic|romantic/.test(hint)?'serif':choose(fonts,r);
  const align=['center','left','right'].includes(plan?.align)?plan.align:choose(['left','center','left'],r);
  const base=reference?.colors||plan?.colors;
  const visual=options.artwork?'image':visualMode(plan,options.art);
  const typography=options.typeRequest??typeRequest(options);
  const positions=placements(width/height,reference?.placement||plan?.placement,r);
  return positions.map((placement,i)=>{
    const alt=choose(alternatives,r);
    alternatives.splice(alternatives.indexOf(alt),1);
    const motif=i===0||i===2?primary:alt;
    const candidate=i===0||i===3?preferred:choose(fonts.filter(f=>f!==preferred),r);
    const title=headlineStyle({title:{font:candidate}},typography).title;
    const blueprint=options.blueprints?.[i];
    const colors=palette(r,plain(options.refine||style+' '+(options.brief||'')),blueprint?.colors||base,blueprint?0:i);
    return {...copy,visual,blueprint,motif,font:title.font,titleItalic:title.italic,colors,placement,density:reference?.density||plan?.density,
      align:i===0?align:i===1?'center':i===2?'left':choose(['right','left'],r),
      marks:i===0||i===3?plan?.marks:undefined};
  });
}
