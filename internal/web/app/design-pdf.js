// Measurements are millimetres. Keep the finished page, print bleed and
// physical sheet distinct, including in the PDF page boundary dictionaries.
export const PAPER={A5:[148,210],A4:[210,297],A3:[297,420],Letter:[215.9,279.4],'10×15':[100,150],'30×40':[300,400]};
export function printPlan(doc,{paper='A4',orientation='auto',fit='contain',margin=0,dpi=300,marks=false}={}) {
  if(!Object.hasOwn(PAPER,paper)||![150,300].includes(dpi)||![0,5,10,15].includes(margin)||
    !['auto','portrait','landscape'].includes(orientation)||!['contain','cover'].includes(fit)||
    !Number.isInteger(doc.width)||!Number.isInteger(doc.height)||doc.width<1||doc.height<1)throw Error('dimensions');
  const landscape=orientation==='landscape'||(orientation==='auto'&&doc.width>doc.height);
  const [w,h]=PAPER[paper],width=landscape?h:w,height=landscape?w:h;
  const full=fit==='cover',bleed=full&&marks?3:0,border=bleed?8:0;
  if(bleed)margin=0;
  const imageWidth=width+2*bleed,imageHeight=height+2*bleed;
  const scale=(full?Math.max:Math.min)((imageWidth-2*margin)/doc.width,(imageHeight-2*margin)/doc.height);
  const artWidth=doc.width*scale,artHeight=doc.height*scale;
  const x=(imageWidth-artWidth)/2,y=(imageHeight-artHeight)/2;
  const pixels=n=>Math.round(n*dpi/25.4);
  return {width,height,dpi,scale,margin,x,y,artWidth,artHeight,
    imageWidth,imageHeight,pixelWidth:pixels(imageWidth),pixelHeight:pixels(imageHeight),
    bleed,border,mediaWidth:width+2*border,mediaHeight:height+2*border,
    clipped:Math.min(x-bleed,y-bleed)<-.3};
}

export function cropMarks(p) {
  const marks=[];
  if(p.bleed)for(const x of [p.border,p.border+p.width])for(const y of [p.border,p.border+p.height]){
    const dx=x===p.border?-1:1,dy=y===p.border?-1:1;
    marks.push([x+dx*3.6,y,x+dx*7.3,y],[x,y+dy*3.6,x,y+dy*7.3]);
  }
  return marks;
}

const pt=n=>String(Math.round(n*72/25.4*10000)/10000);
const box=(x,y,w,h)=>'['+[x,y,x+w,y+h].map(pt).join(' ')+']';
// One flattened lossless RGB page. PDF operators, resource names and header
// are constants or numbers. The only binary input is a zlib-compressed raster.
// Count bytes, not JS string positions, when recording the document offsets.
export function pagePDF(plan,rgb) {
  const {border,bleed,mediaWidth,mediaHeight,width,height,imageWidth,imageHeight,pixelWidth,pixelHeight}=plan;
  const inset=border-bleed;
  const marks=cropMarks(plan).map(([x,y,a,b])=>`${pt(x)} ${pt(y)} m ${pt(a)} ${pt(b)} l S\n`).join('');
  const draw=`q ${pt(imageWidth)} 0 0 ${pt(imageHeight)} ${pt(inset)} ${pt(inset)} cm /Poster Do Q\n`+
    (marks?`0 G 0.28 w\n${marks}`:'');
  const parts=[],offsets=[],encoder=new TextEncoder();
  let length=0;
  function put(chunk){
    const data=typeof chunk==='string'?encoder.encode(chunk):chunk;
    parts.push(data);
    length+=data.length;
  }
  function obj(body,data) {
    offsets.push(length);
    put(`${offsets.length} 0 obj\n<< ${body}`);
    if(data){
      put(` /Length ${data.length} >>\nstream\n`);
      put(data);
      put('\nendstream');
    }else put(' >>');
    put('\nendobj\n');
  }
  put('%PDF-1.4\n%');
  put(Uint8Array.of(230,227,207,211,10));
  obj('/Type /Catalog /Pages 2 0 R');
  const pages=Array.isArray(rgb)?rgb:[rgb];
  const refs=pages.map((_,i)=>(i*3+3)+' 0 R').join(' ');
  obj(`/Type /Pages /Kids [${refs}] /Count ${pages.length}`);
  for(const [i,image] of pages.entries()){
    const n=i*3+3;
    obj(`/Type /Page /Parent 2 0 R /MediaBox ${box(0,0,mediaWidth,mediaHeight)} `+
      `/TrimBox ${box(border,border,width,height)} /BleedBox ${box(inset,inset,imageWidth,imageHeight)} `+
      `/Resources << /XObject << /Poster ${n+2} 0 R >> >> /Contents ${n+1} 0 R`);
    obj('',encoder.encode(draw));
    obj(`/Type /XObject /Subtype /Image /Width ${pixelWidth} /Height ${pixelHeight} `+
      '/ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode',image);
  }
  const xref=length,count=offsets.length+1;
  put(`xref\n0 ${count}\n0000000000 65535 f \n`);
  for(const n of offsets)put(`${String(n).padStart(10,'0')} 00000 n \n`);
  put(`trailer\n<< /Size ${count} /Root 1 0 R >>\nstartxref\n${xref}\n%%EOF\n`);
  return new Blob(parts,{type:'application/pdf'});
}

// Bounded strips avoid a second full-page image buffer for a 300 ppi A3.
export async function deflateCanvas(canvas,signal,onProgress) {
  const {width,height}=canvas;
  if(width<1||height<1||width*height>19e6)throw Error('dimensions');
  const ctx=canvas.getContext('2d');
  let row=0;
  const source=new ReadableStream({
    pull(controller){
      signal.throwIfAborted();
      const n=Math.min(height-row,96);
      const rgba=ctx.getImageData(0,row,width,n).data;
      const bytes=new Uint8Array(3*n*width);
      for(let i=0,k=0;i<rgba.length;i+=4){
        bytes[k++]=rgba[i];bytes[k++]=rgba[i+1];bytes[k++]=rgba[i+2];
      }
      controller.enqueue(bytes);
      row+=n;
      onProgress?.(row/height);
      if(row===height)controller.close();
    }
  });
  const result=await new Response(source.pipeThrough(new CompressionStream('deflate'),{signal})).arrayBuffer();
  signal.throwIfAborted();
  return new Uint8Array(result);
}
