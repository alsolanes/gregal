// Resolution-independent artwork for the studio. A project stores five inks,
// a motif and a seed, so the preview, undo, print and reopened file agree.
export function seeded(seed){
  let x=seed>>>0;
  return ()=>{
    x=(x+0x6d2b79f5)>>>0;
    let n=Math.imul(x^x>>>15,x|1);
    n^=n+Math.imul(n^n>>>7,n|61);
    return ((n^n>>>14)>>>0)/4294967296;
  };
}

const turn=Math.PI*2;
function drawing(c){
  function rect(x,y,w,h,ink){c.fillStyle=ink;c.fillRect(x,y,w,h);}
  function dot(x,y,r,ink,ry=r,a=0){
    c.fillStyle=ink;c.beginPath();c.ellipse(x,y,r,ry,a,0,turn);c.fill();
  }
  function line(ink,width,points,close=false){
    c.beginPath();c.moveTo(...points[0]);for(const p of points.slice(1))c.lineTo(...p);
    if(close){c.closePath();c.fillStyle=ink;c.fill();}
    else{c.strokeStyle=ink;c.lineWidth=width;c.stroke();}
  }
  function paper(x,y,w,h,ink,rng){
    const points=[];
    for(const dir of [1,-1])for(let i=0;i<42;i++){
      points.push([x+w*(dir>0?i:41-i)/41,y+(dir>0?0:h)+(rng()-.5)*8]);
    }
    line(ink,0,points,true);
  }
  return {rect,dot,line,paper};
}

function landscape({c,w,u,r,colors:[bg,ink,sun,sea,pale],rect,dot,line}){
  const horizon=555+r()*135,x=w*(.28+r()*.44),rad=u*(.14+r()*.125);
  rect(0,0,w,1000,pale);
  dot(x,horizon-rad*1.35,rad,sun);
  for(let i=0;i<15;i++){
    const dx=r()*w,dy=r()*horizon*.7;
    rect(dx,dy,20+r()*u*.27,1+r()*3,bg);
  }
  const slope=r()>.5?1:-1;
  for(let j=0;j<4;j++){
    const phase=r()*turn,k=(1.6+r()*3)*Math.PI;
    const points=[[0,horizon]];
    for(let i=0;i<=100;i++){
      const t=i/100,f=Math.sin(phase+t*k)*35+Math.sin(phase+t*33)*7+(r()-.5)*5;
      const base=horizon-234+76*j+slope*(t-.5)*165;
      points.push([w*t,Math.min(horizon,base+f)]);
    }
    points.push([w,horizon]);line([bg,sea,pale,ink][j],0,points,true);
  }
  rect(0,horizon,w,1000-horizon,sea);
  for(let i=0;i<180;i++){
    const z=r(),dx=(r()-.5)*(rad*.65+z*rad*2);
    rect(x+dx,horizon+z*(1000-horizon),u*(.011+r()*.07),.5+z*3,i%4?bg:sun);
  }
  const sail=w*(x/w>.5?.24:.74),base=horizon+(1000-horizon)*.44;
  const h=u*(.13+r()*.07);
  line(ink,0,[[sail-.5*h,base],[sail+.54*h,base],[sail+.31*h,base+.12*h],[sail-.33*h,base+.12*h]],true);
  line(bg,0,[[sail,base-h],[sail,base-.04*h],[sail-.38*h,base-.04*h]],true);
  line(sun,0,[[sail+.04*h,base-.71*h],[sail+.04*h,base-.04*h],[sail+.41*h,base-.04*h]],true);
  for(let i=0;i<3;i++){
    const a=w*(x/w>.5?.2:.8)+(r()-.5)*u*.27,b=115+r()*140,s=u*(.015+.025*r());
    c.beginPath();c.moveTo(a-s,b);c.quadraticCurveTo(a-s*.3,b-s*.06,a,b+s*.4);
    c.quadraticCurveTo(a+s*.3,b+s*.025,a+s,b-s*.25);c.strokeStyle=ink;c.lineWidth=Math.max(2,s*.085);c.stroke();
  }
}

function orbit({c,w,u,r,colors:[bg,ink,a,b,d],rect,dot}){
  rect(0,0,w,1000,ink);
  const x=w*(.34+.32*r()),y=380+240*r(),angle=(r()-.5)*2.1;
  const grad=c.createLinearGradient(x-u*.39,y-u*.24,x+u*.36,y+u*.24);
  grad.addColorStop(0,d);grad.addColorStop(.57,a);grad.addColorStop(1,b);
  dot(x,y,u*.36,grad);
  const n=6+Math.floor(r()*14);
  for(let i=1;i<=n;i++){
    c.strokeStyle=i===n?bg:d;c.lineWidth=i===n?3:1.55;c.beginPath();
    c.ellipse(x,y,u*(.35+.46*i/n),u*(.073+.165*i/n),angle,0,turn);c.stroke();
  }
  for(let i=0;i<184;i++){
    const px=w*r(),py=1000*r();
    if(Math.hypot(px-x,py-y)>.4*u)dot(px,py,.55+r()**4*3.1,bg);
  }
  const phase=r()*turn;
  dot(x+u*.51*Math.cos(phase),y+u*.45*Math.sin(phase),u*.052,a);
}

function petals({c,w,u,r,colors:[bg,ink,a,b,d],rect,dot}){
  rect(0,0,w,1000,r()>.5?d:ink);
  const length=4+Math.floor(1.7*w/u);
  for(let j=0;j<length;j++){
    const x=(j+r())*w/length,y=(j%2?480:170)+280*r(),radius=(.12+.14*r())*u;
    const curve=(r()-.5)*u*.45;
    c.lineWidth=u*.012;c.strokeStyle=bg;c.beginPath();c.moveTo(x,y);c.quadraticCurveTo(x+curve,y+u*.36,x-curve*.3,1060);c.stroke();
    dot(x+curve*.36+u*.055,y+u*.28,u*.115,b,u*.036,-.74);
    dot(x+curve*.35-u*.06,y+u*.43,u*.10,bg,u*.043,.55);
    const k=6+Math.floor(r()*9),fill=[a,bg,b][j%3];
    for(let i=0;i<k;i++){
      const t=turn*i/k+.4;
      dot(x+Math.cos(t)*radius*.57,y+Math.sin(t)*radius*.57,radius*(.42+.2*r()),fill,radius*(.14+.09*r()),t);
    }
    dot(x,y,.27*radius,j%2?a:ink);
    for(let i=0;i<19;i++){const t=i*2.4;dot(x+Math.cos(t)*Math.sqrt(i)*radius*.046,y+Math.sin(t)*Math.sqrt(i)*radius*.046,radius*.019,j%2?ink:d);}
  }
}

function folds({c,w,r,colors:[bg,ink,a,b,d],rect}){
  rect(0,0,w,1000,ink);
  const steps=48+Math.floor(r()*57),phase=r()*turn,offset=w*(.25+.4*r());
  const gradient=c.createLinearGradient(0,0,w,870);
  [a,bg,d,b,a].forEach((col,i)=>gradient.addColorStop(i/4,col));
  for(let j=0;j<steps;j++){
    const t=j/steps,q=Math.sin(t*5+phase)*250;
    c.beginPath();c.moveTo(-50,65+t*840);
    c.bezierCurveTo(offset,-490+t*1130+q,w-offset,1570-700*t+q,w+50,90+790*t);
    c.strokeStyle=gradient;c.lineWidth=1.5+4*Math.sin(Math.PI*t);c.stroke();
  }
}

function arches({c,w,u,r,colors:[bg,ink,a,b,d],rect,dot,line}){
  rect(0,0,w,1000,d);
  dot(w*(.3+r()*.4),230,u*.134,a);
  const n=2+Math.floor(w/u*2);
  for(let j=0;j<n;j++){
    const width=w/n,x=j*width,y=245+260*r();
    rect(x,y,width+2,1000-y,j%2?a:bg);
    const span=width*(.19+.16*r()),cx=x+width*.5,cy=y+span+u*.07;
    dot(cx,cy,span,ink);rect(cx-span,cy,span*2,1000-cy,ink);
    c.beginPath();c.arc(cx,cy,span*.72,Math.PI,turn);c.fillStyle=b;c.fill();
    rect(cx-span*.72,cy,span*1.44,1000-cy,b);
  }
  const sx=r()>.5;
  if(sx){c.translate(w,0);c.scale(-1,1);}
  for(let j=0;j<10;j++){
    const x=w*(.046*j),y=942-j*47;
    rect(x,y,w-x,60,ink);rect(x,y,w-x,10,d);
  }
  line(a,0,[[w*.7,1000],[w,460],[w,1000]],true);
}

function signal({c,w,u,r,colors,rect,dot,line}){
  const n=3+Math.floor(r()*4),cols=Math.ceil(w/u*n),rows=Math.ceil(1000/u*n);
  const size=Math.max(w/cols,1000/rows);
  for(let j=0;j<rows;j++)for(let i=0;i<cols;i++){
    c.save();c.translate((i+.5)*size,(j+.5)*size);c.rotate(Math.floor(r()*4)*turn/4);
    c.translate(-size/2,-size/2);c.beginPath();c.rect(-1,-1,size+2,size+2);c.clip();
    const k=Math.floor(r()*colors.length),first=colors[k],second=colors[(k+1+Math.floor(r()*4))%5];
    rect(-1,-1,size+2,size+2,first);
    switch(Math.floor(r()*5)){
      case 0:dot(size/2,size/2,size*.46,second);break;
      case 1:line(second,0,[[0,0],[size,0],[0,size]],true);break;
      case 2:for(let m=0;m<8;m++)rect(0,size*m/8,size,size/16,second);break;
      default:for(let m=0;m<5;m++)dot(0,size,size*(1-m/5),m%2?first:second);
    }
    c.restore();
  }
}

function collage({c,w,u,r,colors:[bg,ink,a,b,d],rect,dot,paper}){
  rect(0,0,w,1000,bg);dot(w*.52,512,u*.465,a);
  for(let i=0;i<9;i++){
    const x=w*(.18+r()*.65),y=160+r()*710;
    c.save();c.translate(x,y);c.rotate((r()-.5)*2.6);
    const col=[d,b,ink,bg,a][i%5];
    if(i%3===0)dot(0,0,u*.28,col,u*.124);
    else paper(-u*.26,-u*.07,u*(.39+r()*.4),u*(.08+r()*.21),col,r);
    c.restore();
  }
  for(let i=0;i<13;i++)for(let j=0;j<14;j++)dot(w*.05+i*.02*u,690+j*.02*u,1+i*.36,ink);
}

function rays({c,w,u,r,colors:[bg,ink,a,b,d],rect,dot,line}){
  rect(0,0,w,1000,a);
  const x=w*(.25+r()*.5),y=300+r()*490,k=12+Math.floor(r()*24),phase=r()*turn;
  const pt=t=>[x+Math.cos(t)*2600,y+Math.sin(t)*2600];
  for(let j=0;j<k;j++){
    const t=j*turn/k+phase;
    line(j%4?bg:d,0,[[x,y],pt(t),pt(t+turn/(2*k))],true);
  }
  dot(x,y,u*.282,ink);
  for(let i=0;i<14;i++){
    c.beginPath();c.arc(x,y,u*(.109+i*.011),phase+i*.121,phase+4.4+i*.121);
    c.strokeStyle=i%3?b:d;c.lineWidth=4;c.stroke();
  }
  dot(x,y,u*.093,d);
}

const painters={landscape,orbit,petals,folds,arches,signal,collage,rays};
export const PRINTS=Object.keys(painters);
export function drawPrint(c,l){
  // The format supports narrow banners too. Bound the virtual sheet and
  // repeat count independently of its output size.
  const w=Math.min(2400,Math.max(430,1000*l.w/l.h));
  c.save();c.scale(l.w/w,l.h/1000);c.beginPath();c.rect(0,0,w,1000);c.clip();
  const r=seeded(l.seed);
  painters[l.art]({c,w,u:Math.min(w,1000),r,colors:l.colors,...drawing(c)});
  c.restore();
}
