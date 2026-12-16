// Use a fixed reference colour so a gradient cannot creep into the subject.
// Only pixels connected to the border or a user-selected pocket are removed.
export function eraseBackground(data,w,h,tolerance,seeds=[]){
  const queue=new Uint32Array(w*h),seen=new Uint8Array(w*h);
  const result=new Uint8ClampedArray(data);
  const corners=[0,w-1,w*(h-1),w*h-1].map(i=>4*i);
  const distance=(a,b)=>Math.max(Math.abs(data[a]-data[b]),Math.abs(data[a+1]-data[b+1]),Math.abs(data[a+2]-data[b+2]));
  const score=a=>corners.reduce((sum,b)=>sum+distance(a,b),0);
  const ref=seeds.length?seeds[0]*4:corners.sort((a,b)=>score(a)-score(b))[0];
  let head=0,tail=0,removed=0,remaining=0;
  function visit(i){
    if(seen[i])return;
    seen[i]=1;
    const p=i*4,d=distance(p,ref);
    if(data[p+3]&&d>=tolerance)return;
    queue[tail++]=i;
    if(!data[p+3])return;
    removed++;
    // Unmix the matte on anti-aliased edges to prevent a white fringe.
    const alpha=Math.max(0,(d-tolerance*.5)/Math.max(1,tolerance*.5));
    result[p+3]=data[p+3]*alpha;
    if(alpha>0&&alpha<1)for(let k=0;k<3;k++)result[p+k]=data[ref+k]+(data[p+k]-data[ref+k])/alpha;
  }
  if(seeds.length){
    for(const i of seeds)visit(i);
  }else if(corners.every(p=>data[p+3]>0)){
    for(let x=0;x<w;x++){visit(x);visit(w*(h-1)+x);}
    for(let y=0;y<h;y++){visit(y*w);visit(y*w+w-1);}
  }
  while(head<tail){
    const i=queue[head++];
    if(i%w)visit(i-1);
    if(i%w<w-1)visit(i+1);
    if(i>=w)visit(i-w);
    if(i+w<w*h)visit(i+w);
  }
  for(let p=3;p<result.length;p+=4)if(result[p])remaining++;
  return {result,removed,remaining};
}

export function cutout(img,t,download){
  const dialog=document.createElement('dialog');
  dialog.className='design-copy ds-cutout';
  const title=t('Treu el fons','Remove background');
  dialog.setAttribute('aria-label',title);
  dialog.innerHTML=`<div class="dc-top"><strong>${title}</strong><button data-close aria-label="${t('Tanca','Close')}">×</button></div>
    <div class="dc-preview"><canvas></canvas></div>
    <div class="dc-foot"><div><label>${t('Tolerància','Tolerance')} <output></output>
    <input type="range" min="1" max="200" value="48"></label>
    <p role="status"></p></div><button data-reset>${t('Automàtic','Auto')}</button>
    <button data-png>${t('Descarrega PNG','Download PNG')}</button>
    <button data-apply>${t('Aplica','Apply')}</button></div>`;
  const png=dialog.querySelector('[data-png]');
  const $=s=>dialog.querySelector(s),canvas=$('canvas'),range=$('input'),apply=$('[data-apply]');
  const w=canvas.width=img.naturalWidth,h=canvas.height=img.naturalHeight;
  const ctx=canvas.getContext('2d',{willReadFrequently:true});
  ctx.drawImage(img,0,0);
  const original=ctx.getImageData(0,0,w,h),seeds=[];
  let frame=0,source=null;
  function render(){
    const {result,removed,remaining}=eraseBackground(original.data,w,h,+range.value,seeds);
    ctx.putImageData(new ImageData(result,w,h),0,0);
    $('output').textContent=range.value;
    png.disabled=apply.disabled=!removed||!remaining;
    $('p').textContent=!remaining?t('Redueix la tolerància.','Reduce tolerance.'):
      t('Toca el fons per triar-ne el color. Toca altres zones del mateix color per afegir-les.','Tap the background to pick its color. Tap other areas of that color to include them.');
  }
  range.oninput=()=>{cancelAnimationFrame(frame);png.disabled=apply.disabled=true;frame=requestAnimationFrame(render);};
  png.onclick=()=>canvas.toBlob(blob=>{
    if(blob)download(blob,'gregal-cutout.png');
    else $('p').textContent=t('No s’ha pogut crear el PNG.','Could not create PNG.');
  },'image/png');
  canvas.onclick=e=>{
    const box=canvas.getBoundingClientRect(),scale=Math.min(box.width/w,box.height/h);
    const x=Math.floor((e.clientX-box.left-box.width/2)/scale+w/2);
    const y=Math.floor((e.clientY-box.top-box.height/2)/scale+h/2);
    if(x>=0&&y>=0&&x<w&&y<h){seeds.push(y*w+x);render();}
  };
  $('[data-reset]').onclick=()=>{seeds.length=0;range.value='48';render();};
  $('[data-close]').onclick=()=>dialog.close();
  apply.onclick=()=>{source=canvas.toDataURL('image/webp',.98);dialog.close();};
  render();document.body.append(dialog);dialog.showModal();
  return new Promise(resolve=>{dialog.onclose=()=>{cancelAnimationFrame(frame);dialog.remove();resolve(source);};});
}
