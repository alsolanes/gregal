// QR codes drawn locally: byte mode, error correction M, versions 1 to 10
// (up to 213 bytes, enough for a link, a Wi-Fi line or a short note). Nothing
// is sent anywhere to make one.
const TOTAL=[0,26,44,70,100,134,172,196,242,292,346];
const EC=[0,10,16,26,18,24,16,18,22,22,26];
const BLOCKS=[0,1,1,1,2,2,4,4,4,5,5];
const ALIGN=[[],[],[6,18],[6,22],[6,26],[6,30],[6,34],[6,22,38],[6,24,42],[6,26,46],[6,28,50]];
export const QR_LIMIT=213;

const dataLength=v=>TOTAL[v]-EC[v]*BLOCKS[v];
const capacity=v=>dataLength(v)-(v<10?2:3);

function times(x,y){
  let z=0;
  for(let i=7;i>=0;i--){
    z=(z<<1)^((z>>>7)*0x11d);
    z^=((y>>>i)&1)*x;
  }
  return z;
}
function divisor(degree){
  const out=new Array(degree).fill(0);
  out[degree-1]=1;
  let root=1;
  for(let i=0;i<degree;i++){
    for(let j=0;j<degree;j++){
      out[j]=times(out[j],root);
      if(j+1<degree)out[j]^=out[j+1];
    }
    root=times(root,2);
  }
  return out;
}
function remainder(data,div){
  const out=div.map(()=>0);
  for(const b of data){
    const factor=b^out.shift();
    out.push(0);
    div.forEach((c,i)=>{out[i]^=times(c,factor);});
  }
  return out;
}

function codewords(bytes,v){
  const bits=[];
  const put=(value,count)=>{for(let i=count-1;i>=0;i--)bits.push((value>>>i)&1);};
  put(4,4);put(bytes.length,v<10?8:16);
  for(const b of bytes)put(b,8);
  const room=dataLength(v)*8;
  put(0,Math.min(4,room-bits.length));
  put(0,(8-bits.length%8)%8);
  for(let pad=0xec;bits.length<room;pad^=0xec^0x11)put(pad,8);
  const data=[];
  for(let i=0;i<bits.length;i+=8)data.push(bits.slice(i,i+8).reduce((a,b)=>a<<1|b,0));
  // Split into blocks, the shorter ones first, each with its own correction.
  const n=BLOCKS[v],short=Math.floor(TOTAL[v]/n)-EC[v],longFrom=n-TOTAL[v]%n,div=divisor(EC[v]);
  const blocks=[];
  for(let i=0,at=0;i<n;i++){
    const part=data.slice(at,at+short+(i<longFrom?0:1));
    at+=part.length;
    blocks.push([part,remainder(part,div)]);
  }
  const out=[];
  for(let i=0;i<=short;i++)for(const [part] of blocks)if(i<part.length)out.push(part[i]);
  for(let i=0;i<EC[v];i++)for(const [,ec] of blocks)out.push(ec[i]);
  return out;
}

const MASKS=[
  (x,y)=>(x+y)%2===0,(x,y)=>y%2===0,(x)=>x%3===0,(x,y)=>(x+y)%3===0,
  (x,y)=>(Math.floor(x/3)+Math.floor(y/2))%2===0,(x,y)=>x*y%2+x*y%3===0,
  (x,y)=>(x*y%2+x*y%3)%2===0,(x,y)=>((x+y)%2+x*y%3)%2===0,
];

function penalty(m,size){
  let score=0,dark=0;
  const line=get=>{
    for(let i=0;i<size;i++){
      let run=1;
      for(let j=1;j<size;j++){
        if(get(i,j)===get(i,j-1)){run++;if(run===5)score+=3;else if(run>5)score++;}else run=1;
      }
      for(let j=0;j+10<size;j++){
        const seq=[];for(let k=0;k<11;k++)seq.push(get(i,j+k)?1:0);
        const s=seq.join('');
        if(s==='10111010000'||s==='00001011101')score+=40;
      }
    }
  };
  line((y,x)=>m[y][x]);line((x,y)=>m[y][x]);
  for(let y=0;y<size;y++)for(let x=0;x<size;x++){
    if(m[y][x])dark++;
    if(x+1<size&&y+1<size&&m[y][x]===m[y][x+1]&&m[y][x]===m[y+1][x]&&m[y][x]===m[y+1][x+1])score+=3;
  }
  return score+Math.floor(Math.abs(dark*20-size*size*10)/(size*size))*10;
}

// Rows of booleans, true for a dark module. mask forces one of the eight
// patterns (for tests); otherwise the most readable one is chosen.
export function qrMatrix(text,mask=-1){
  const bytes=[...new TextEncoder().encode(text)];
  if(!bytes.length)throw Error('qr-empty');
  if(bytes.length>QR_LIMIT)throw Error('qr-long');
  let v=1;
  while(capacity(v)<bytes.length)v++;
  const size=17+4*v;
  const m=Array.from({length:size},()=>new Array(size).fill(false));
  const fixed=Array.from({length:size},()=>new Array(size).fill(false));
  const set=(x,y,dark)=>{m[y][x]=!!dark;fixed[y][x]=true;};
  for(let i=0;i<size;i++){set(6,i,i%2===0);set(i,6,i%2===0);}
  for(const [cx,cy] of [[3,3],[size-4,3],[3,size-4]]){
    for(let dy=-4;dy<=4;dy++)for(let dx=-4;dx<=4;dx++){
      const x=cx+dx,y=cy+dy,d=Math.max(Math.abs(dx),Math.abs(dy));
      if(x>=0&&x<size&&y>=0&&y<size)set(x,y,d!==2&&d!==4);
    }
  }
  const at=ALIGN[v],last=at.length-1;
  at.forEach((cx,i)=>at.forEach((cy,j)=>{
    if((i===0&&j===0)||(i===0&&j===last)||(i===last&&j===0))return;
    for(let dy=-2;dy<=2;dy++)for(let dx=-2;dx<=2;dx++)set(cx+dx,cy+dy,Math.max(Math.abs(dx),Math.abs(dy))!==1);
  }));
  const format=k=>{
    let rem=k;
    for(let i=0;i<10;i++)rem=(rem<<1)^((rem>>>9)*0x537);
    const bits=(k<<10|rem)^0x5412,bit=i=>(bits>>>i)&1;
    for(let i=0;i<=5;i++)set(8,i,bit(i));
    set(8,7,bit(6));set(8,8,bit(7));set(7,8,bit(8));
    for(let i=9;i<15;i++)set(14-i,8,bit(i));
    for(let i=0;i<8;i++)set(size-1-i,8,bit(i));
    for(let i=8;i<15;i++)set(8,size-15+i,bit(i));
    set(8,size-8,true);
  };
  format(0);
  if(v>=7){
    let rem=v;
    for(let i=0;i<12;i++)rem=(rem<<1)^((rem>>>11)*0x1f25);
    const bits=v<<12|rem;
    for(let i=0;i<18;i++){
      const a=size-11+i%3,b=Math.floor(i/3),dark=(bits>>>i)&1;
      set(a,b,dark);set(b,a,dark);
    }
  }
  const data=codewords(bytes,v);
  let i=0;
  for(let right=size-1;right>=1;right-=2){
    if(right===6)right=5;
    for(let vert=0;vert<size;vert++)for(let j=0;j<2;j++){
      const x=right-j,up=((right+1)&2)===0,y=up?size-1-vert:vert;
      if(!fixed[y][x]&&i<data.length*8){m[y][x]=((data[i>>>3]>>>(7-(i&7)))&1)===1;i++;}
    }
  }
  const flip=k=>{for(let y=0;y<size;y++)for(let x=0;x<size;x++)if(!fixed[y][x]&&MASKS[k](x,y))m[y][x]=!m[y][x];};
  let best=mask;
  if(best<0){
    let least=Infinity;
    for(let k=0;k<8;k++){
      flip(k);format(k);
      const score=penalty(m,size);
      if(score<least){least=score;best=k;}
      flip(k);
    }
  }
  flip(best);format(best);
  return m;
}

// A sharp PNG with the quiet margin a scanner needs. The background stays
// white: a code on a tinted or transparent ground often fails to scan.
export function qrPicture(text,ink='#111111',side=1024){
  const m=qrMatrix(text),n=m.length+8,unit=Math.max(1,Math.floor(side/n));
  const canvas=document.createElement('canvas');
  canvas.width=canvas.height=unit*n;
  const c=canvas.getContext('2d');
  c.fillStyle='#ffffff';c.fillRect(0,0,canvas.width,canvas.height);
  c.fillStyle=ink;
  m.forEach((row,y)=>row.forEach((dark,x)=>{if(dark)c.fillRect((x+4)*unit,(y+4)*unit,unit,unit);}));
  const source=canvas.toDataURL('image/png');
  canvas.width=canvas.height=1;
  return {source,w:unit*n,h:unit*n};
}
