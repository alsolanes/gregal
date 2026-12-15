import { layer, newDesign } from './design-model.js';

const inks={
  coast:['#103444','#086f7b','#7fbdb6','#e64b30','#fff5dc'],
  record:['#c93b21','#151e33','#fa5a30','#fff8e9','#ffcf4b'],
  citrus:['#124d3b','#f4521e','#ffad22','#fff6db','#539a46'],
  garden:['#28235e','#ffb332','#f5597b','#418171','#fff5eb'],
  ribbon:['#f7f5eb','#6be5fd','#f3ff54','#ff907c','#1d33d7'],
};
export const PALETTES=[
  ['#fff1d2',...inks.coast],
  ['#ecdff5','#281551','#6547c2','#c9a8ff','#ec659b','#fff7fa'],
  ['#ffe3bd','#461c32','#a73f34','#e88b4c','#ef5353','#fff1d2'],
  ['#13213c','#071326','#1d4789','#2da5cd','#ffb856','#daf6ff'],
  ['#f5f4ed','#181917','#3f4140','#8c8f89','#686965','#ffffff'],
];
function art(name) {
  return layer('art',{art:name,w:1080,h:1350,colors:inks[name],locked:true});
}
function label(text,y,h,size,fill,props={}){
  return layer('text',{text,x:56,y,w:968,h,size,fill,font:'mono',weight:500,tracking:.065,align:'center',...props});
}
const rule=(x,y,w,h,fill)=>layer('shape',{x,y,w,h,shape:'line',fill});
export function templates(ca=true) {
  const t=(a,b)=>ca?a:b;
  const [ink,,,,paper]=inks.coast;
  const [blue,,pink]=inks.garden;
  const [leaf]=inks.citrus;
  const [white,,lime]=inks.ribbon;
  const [,vinyl,,cream,yellow]=inks.record;
  const corner=(txt,x,y,color,align='left')=>label(txt,y,56,28,color,{x,w:465,align});
  return [
    newDesign('Cap de Creus',1080,1350,'#fff1d2',[
      art('coast'),
      corner(t('CAMINS DE RONDA','COASTAL TRAILS'),58,41,ink),
      corner('42°19′ N   3°19′ E',557,41,ink,'right'),
      rule(58,113,964,3,ink),
      label('Cap de Creus',126,206,163,ink,{font:'classic',weight:400,tracking:-.045}),
      label(t('Del far a Cadaqués','From the cape to Cadaqués'),1113,105,73,paper,{font:'serif',italic:true,weight:400,tracking:-.025}),
      rule(58,1234,964,3,paper),
      corner(t('DISSABTE  14 JUNY','SATURDAY  JUNE 14'),58,1254,paper),
      corner('09.00 H   /   8 KM',557,1254,paper,'right'),
    ]),
    newDesign(t('Nit de jazz','Jazz night'),1080,1350,'#ffecce',[
      art('record'),corner('B A R C E L O N A',55,31,vinyl),corner('VOL.  07',560,31,vinyl,'right'),
      label(t('Nit de jazz','Jazz night'),96,259,220,vinyl,{font:'classic',weight:700,italic:true,tracking:-.055}),
      rule(58,372,964,4,vinyl),corner(t('DIVENDRES  /  22 H','FRIDAY  /  10 PM'),55,393,vinyl),
      corner(t('SALA CENTRAL','CENTRAL HALL'),560,393,vinyl,'right'),
      label('Blue Quartet',1063,165,110,cream,{align:'left',font:'sans',weight:600,tracking:-.046}),
      corner(t('ENTRADA LLIURE','FREE ENTRY'),55,1228,yellow),
    ]),
    newDesign(t('Taller obert','Open studio'),1080,1350,inks.ribbon[4],[
      art('ribbon'),corner(t('DISSENY  +  CULTURA','DESIGN  +  CULTURE'),58,32,white),
      corner('12.10  —  15.10',557,32,lime,'right'),
      label(t('TALLER\nOBERT','OPEN\nSTUDIO'),97,390,193,white,{font:'display',align:'left',weight:900,leading:.88,tracking:-.055}),
      rule(58,1195,964,4,white),corner(t('ESPAI  03','SPACE  03'),58,1227,white),
      corner(t('RESERVA PLAÇA  ↗','BOOK A SEAT  ↗'),557,1227,lime,'right'),
    ]),
    newDesign(t('A taula','At the table'),1080,1350,'#ffebc1',[
      art('citrus'),label(t('MERCAT DE PROXIMITAT','FARMERS MARKET'),26,60,30,leaf,{tracking:.16}),
      label(t('A taula!','At the table'),76,236,206,leaf,{font:'serif',weight:700,italic:true,tracking:-.045}),
      corner(t('PLAÇA MAJOR','MAIN SQUARE'),52,1231,leaf),corner(t('DIUMENGE   10–14 H','SUNDAY   10–14 H'),565,1231,leaf,'right'),
    ]),
    newDesign(t('Per molts anys','Happy birthday'),1080,1350,'#ffdee4',[
      art('garden'),
      label(t('Per molts\nanys!','Happy\nbirthday!'),342,433,192,blue,{font:'serif',italic:true,tracking:-.047,leading:.94,weight:700}),
      label(t('FEM UNA FESTA','LET’S CELEBRATE'),776,88,36,pink,{tracking:.115,weight:700}),
      label(t('21 de maig  ·  17 h','May 21  ·  5 pm'),913,82,43,blue,{x:305,w:490,font:'sans',tracking:-.01}),
    ]),
    newDesign(t('En blanc','Blank'),1080,1350,'#ffffff'),
  ];
}
