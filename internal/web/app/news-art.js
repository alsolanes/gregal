// Original, locally drawn section covers. No headline or network strings
// are written into the SVG. Colour and geometry use a stable numeric seed.
const inks={
  city:['#f5db9d','#173b4c','#287c83','#f5613d','#ffc55e','#f9efd6'],
  tech:['#a4d3ff','#141950','#304dda','#fd5c31','#c2fc61','#f5f3e4'],
  nature:['#c9e2d2','#093e3c','#26967a','#ff6b39','#ffbd4c','#f8f2d5'],
  world:['#b8d3e1','#162943','#236392','#e95634','#ffad47','#fff2c9'],
  sport:['#abdac8','#102d43','#198369','#eb4d2b','#ddf643','#fff6da'],
  culture:['#fcada0','#321e40','#6d429e','#ec3e32','#ffca50','#ffeece'],
};
const repeat=(n,fn)=>Array.from({length:n},(_,i)=>fn(i)).join('');
const group=(fill,content,attrs='')=>`<g fill="${fill}" ${attrs}>${content}</g>`;
const rect=(x,y,w,h,fill,attrs='')=>`<rect x="${x}" y="${y}" width="${w}" height="${h}" fill="${fill}" ${attrs}/>`;
const circle=(x,y,r,fill,attrs='')=>`<circle cx="${x}" cy="${y}" r="${r}" fill="${fill}" ${attrs}/>`;
const path=(d,fill,attrs='')=>`<path d="${d}" fill="${fill}" ${attrs}/>`;
const lines=(d,color,size=2,attrs='')=>path(d,'none',`stroke="${color}" stroke-width="${size}" ${attrs}`);
const birds=(x,y,color,n=3)=>repeat(n,i=>lines(`M${x+i*33} ${y-Math.sin(i*1.7)*16}q8-1 14 6 6-7 14-6`,color,2.4));
const burst=(x,y,r,color)=>path(`M${x} ${y-r}q0 ${r} ${r} ${r}q-${r} 0 -${r} ${r}q0 -${r} -${r} -${r}q${r} 0 ${r} -${r}`,color);
const hash=s=>[...s].reduce((h,c)=>(Math.imul(h,31)+c.codePointAt(0))>>>0,71);
let instance=0;
export function styleFor(term,style='auto'){
  if(Object.hasOwn(inks,style))return style;
  const s=term.toLowerCase().normalize('NFD').replace(/\p{M}/gu,'');
  if(/\b(ia|ai|llm|models?|deepseek|robot|opensource|open source|technology|codi|linux|nvidia|apple|tech|tecnologi\w*|intel.ligencia|artificial|internet|xips?)\b/.test(s))return 'tech';
  if(/cultur|music|festiva|cinema|literatura|poesi|\bart\b|concert|llibr|teatr|jazz/.test(s))return 'culture';
  if(/clima|natura|bosc|energ|sostenib|pirine|pluja|temps|ecologi|\bmar\b|medi ambient|climate/.test(s))return 'nature';
  if(/esport|sport|futbol|barca|girona fc|basquet|f1\b|ciclisme|tennis|moto|olimpi/.test(s))return 'sport';
  if(/girona|barcelona|ciutat|poble|town|city|emporda|catalunya|lleida|tarragona|vic\b|costa brava|valencia|illes|mallorca|paisos catalans/.test(s))return 'city';
  return 'world';
}
function city([paper,ink,water,red,sun,cream],random) {
  const block=(x,w,y,colour,shade,n)=>{
    const floors=Math.floor((305-y)/29);
    const cols=Math.floor(w/20);
    const tower=n===3||n===8;
    const roof=tower?path(`M${x+4} ${y}v-37l${w/2-4}-48 ${w/2-4} 48v37Z`,colour)+
      rect(x+w/2-1,y-95,2,22,ink)+path(`M${x+w/2-5} ${y-8}v-18a5 5 0 0 1 10 0v18Z`,ink)+rect(x,y-38,w,5,ink):
      path(`M${x-4} ${y}l9-10h${w-24}l19 10Z`,ink)+rect(x+w-16,y-18,8,15,shade);
    return rect(x,y,w,312-y,colour)+rect(x,y,10,312-y,shade,'opacity=".42"')+roof+
      repeat(floors,r=>repeat(cols,i=>{
        const bx=x+9+i*(w-8)/cols,by=y+12+r*29;
        return rect(bx,by,8,15,ink)+rect(bx+1,by,2,13,random()>.36?cream:shade)+rect(bx-2,by+16,13,2,shade);
      }))+rect(x,y+3,w,3,shade);
  };
  let s=circle(575,123,107,red);
  s+=lines('M0 104h210l26-7h130M75 85H304M498 68h256M640 86h190',cream,5);
  s+=birds(339,58,ink,4)+path('M0 177Q92 95 235 151Q397 218 550 139Q704 88 840 171V315H0Z',water);
  let x=-6;
  for(let i=0;x<840;i++){
    const width=46+Math.floor(random()*37);
    const y=i===3?108:i===8?149:Math.floor(167+random()*54);
    const col=[cream,red,sun,cream,red,sun,paper][(i+2)%7];
    s+=block(x,width,y,col,ink,i);x+=width;
  }
  s+=rect(0,304,840,128,water);
  s+=repeat(108,i=>{
    const col=[cream,sun,red,paper,ink][i%5];
    const y=315+random()*110;
    return rect(random()*839,y,random()*38+7,random()*4+1,col,`opacity="${random()*.65+.26}"`);
  });
  // The footbridge and its reflection.
  s+=path('M0 330Q415 350 840 325V338Q415 379 0 345Z',ink,'opacity=".36"')+rect(0,294,840,12,ink);
  s+=rect(0,229,840,9,red)+rect(0,242,840,4,ink)+rect(0,287,840,6,red);
  s+=repeat(12,i=>lines(`M${70*i} 232l70 58M${70*i} 290l70-58`,red,7));
  s+=repeat(3,i=>path(`M${i*318+74} 300h55l-5 40H${i*318+80}Z`,ink));
  return s+birds(704,114,ink,2);
}
function nature([paper,ink,green,red,sun,cream],random){
  let s=circle(550,142,114,sun)+birds(146,82,ink,4);
  s+=path('M0 240L175 97L245 178L374 49L509 211L601 142L649 182L747 77L840 154V431H0Z',green);
  s+=path('M374 49l-20 89-55 60 14-32-106 76 41-71Z M747 77l-15 76-88 38Z M175 97l-13 70-105 50Z',ink);
  s+=path('M374 49l82 98-71-39-21 25-7-28-31 13Z M747 77l45 48-40-18-20 24 6-34-27 19Z',cream);
  s+=path('M0 177Q139 201 235 241Q450 283 598 198Q753 142 840 183V430H0Z',ink);
  s+=path('M0 253Q285 182 460 263Q623 344 840 216V430H0Z',green);
  s+=path('M0 349Q275 318 489 253T840 190V430H0Z',sun);
  s+=repeat(19,i=>lines(`M0 ${348+i*8}Q278 ${315+i*10} 491 ${250+i*10}T840 ${190+i*9}`,red,2+i*.14));
  s+=path('M0 225Q169 261 389 374T840 305V430H0Z',ink);
  s+=repeat(23,i=>{const x=random()*213,y=247+x*.36,h=43+random()*104;return path(`M${x} ${y-h}l-${h*.16} ${h}h${h*.32}Z`,i%5?ink:green)});
  return s+birds(603,71,ink,2);
}
function tech([paper,ink,blue,red,lime,cream],random){
  let s=rect(0,0,840,430,ink);
  s+=repeat(17,i=>lines(`M0 ${20+i*25}H840`,blue,1,'opacity=".42"'));
  s+=repeat(33,i=>lines(`M${20+i*25} 0V430`,blue,1,'opacity=".42"'));
  s+=circle(424,218,191,blue)+circle(424,218,157,paper);
  s+=repeat(14,i=>{
    const side=i%2===0;
    const y=102+Math.floor(i/2)*38,base=side?0:840,factor=side?1:-1;
    const offset=Math.floor(random()*70)+89;
    const x=base+factor*offset,p=side?375:470,b=(y-218)*.55;
    const c=[lime,cream,paper][i%3];
    return lines(`M${x} ${y+b}h${factor*53}l${factor*Math.abs(b)} ${-b}H${p}`,c,3)+circle(x,y+b,7,c);
  });
  s+=rect(286,88,275,266,ink,'rx="18"')+rect(295,96,257,247,blue,'rx="13"')+rect(314,116,219,207,ink,'rx="8"');
  const colors=[lime,red,paper,cream,blue];
  for(let i=0;i<8;i++)for(let j=0;j<7;j++){
    const x=333+i*23,y=141+j*25;
    if((i+j)%3===0)s+=circle(x+9,y+8,8,colors[(i+j*3)%5]);
    else if(random()>.23)s+=rect(x,y,17,17,colors[(i+2*j)%5]);
  }
  return s+burst(212,68,31,red)+burst(660,310,30,lime)+burst(729,152,21,cream);
}
function world([paper,ink,blue,red,sun,cream],random){
  let s=rect(0,0,840,430,ink)+circle(640,114,77,red);
  s+=repeat(85,()=>circle(random()*840,random()*430,random()*1.8+.6,cream));
  s+=circle(393,250,218,blue)+circle(393,250,212,ink);
  const grid=repeat(9,i=>`<ellipse cx="393" cy="250" rx="${20+23*i}" ry="212" fill="none" stroke="${paper}" stroke-width="1.8"/>`)+
    repeat(15,i=>{const y=-194+i*27.8,half=Math.sqrt(212**2-y**2);return lines(`M${393-half} ${250+y}Q393 ${250+y*1.18} ${393+half} ${250+y}`,paper,2)});
  s+=group('none',grid,'transform="rotate(19 393 250)"');
  s+=path('M233 134l76-52 35 38-41 22 17 26-44 42-23-40Z M306 232l43 5 22 41 36 8-44 60-47 75-6-88-22-29Z M412 134l43-8 9-44 98 50 21 59-42 6-19 38-67-40 23 48-34 51-45 8-26-72 12-36 32-14-11-18Z',blue);
  s+=`<ellipse cx="408" cy="232" rx="415" ry="78" fill="none" stroke="${sun}" stroke-width="6" transform="rotate(-17 408 232)"/>`;
  return s+circle(688,86,17,cream)+burst(140,90,33,cream)+burst(708,319,41,red)+burst(648,273,20,sun);
}
function culture([paper,ink,purple,red,sun,cream]) {
  let s=repeat(18,i=>rect(46*i,0,12,430,red));
  s+=circle(688,50,207,red)+group(purple,rect(120,-55,410,590,purple),'transform="rotate(14 350 210)"');
  s+=circle(464,221,202,ink)+repeat(18,i=>circle(464,221,95+i*5.7,'none',`stroke="${purple}" stroke-width="1.9"`));
  s+=circle(464,221,78,sun)+circle(464,221,16,cream)+circle(464,221,7,ink);
  s+=group(cream,repeat(8,i=>rect(0,i*38,225,36,cream)+rect(0,i*38+32,135,13,ink)),'transform="translate(-13 200) rotate(-23)"');
  return s+lines('M725 53l-32 174-133 104',cream,10)+circle(725,54,30,ink)+burst(241,70,50,sun)+burst(182,93,26,cream);
}
function sport([paper,ink,green,red,lime,cream]){
  let s=rect(0,0,840,430,green)+repeat(10,i=>rect(i*105,0,49,430,ink,'opacity=".14"'));
  s+=circle(420,215,145,'none',`stroke="${cream}" stroke-width="4"`)+rect(418,0,4,430,cream);
  s+=circle(164,293,142,red)+circle(632,137,118,lime)+circle(459,218,158,cream);
  s+=path('M459 144l68 50-26 77h-84l-26-77ZM356 103l78-42-5 37-77 49Z M545 89l59 67-46-10-24-36ZM571 301l40-48-13 62-55 47ZM340 318l87 38 24 20-85-23Z M301 194l45 21-4 60-33-10Z',ink);
  s+=lines('M392 195l-46 20M426 96l33 48M526 194l36-54M502 272l59 55M418 267l-42 76',ink,5);
  return s+repeat(8,i=>lines(`M29 ${55+i*20}h${109+i*17}`,lime,4))+burst(719,330,43,cream)+burst(771,289,19,lime);
}
export function cover(term,style,variant=0){
  const key=styleFor(term,style);
  let seed=hash(term+'-'+variant);
  const random=()=>{seed=(Math.imul(seed,1664525)+1013904223)>>>0;return seed/4294967296};
  const paint=[...inks[key]];
  if(variant%2)[paint[3],paint[4]]=[paint[4],paint[3]];
  const id='newsDots'+(++instance);
  const art=({city,world,nature,tech,culture,sport})[key](paint,random);
  return `<svg xmlns="http://www.w3.org/2000/svg" aria-hidden="true" viewBox="0 0 840 430" preserveAspectRatio="xMidYMid slice">
    <defs><pattern id="${id}" width="4" height="4" patternUnits="userSpaceOnUse"><circle cx="2" cy="2" r=".75" fill="${paint[1]}" opacity=".32"/></pattern></defs>
    ${rect(0,0,840,430,paint[0])}${art}${rect(0,0,840,430,'url(#'+id+')')}
  </svg>`;
}
