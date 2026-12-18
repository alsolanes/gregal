  import { clamp } from './design-model.js';
  import { masks, symbolPath } from './design-symbols.js';

  // Pan values refer to the displayed, rotated image. Recompute the crop in
  // source pixels so the export always samples the original photograph once.
  export function coverage(layer,img){
    const origW=img.naturalWidth||img.width,origH=img.naturalHeight||img.height;
    const swapped=layer.turns%2===1;
    const width=swapped?origH:origW,height=swapped?origW:origH;
    const scale=Math.max(layer.w/width,layer.h/height)*layer.zoom;
    return {width,height,origW,origH,swapped,scale,extraX:Math.max(0,width*scale-layer.w),extraY:Math.max(0,height*scale-layer.h)};
  }
  export function sampleRect(l,img){
    const {origW,origH,swapped,scale,extraX,extraY}=coverage(l,img);
    const w=Math.min(origW,(swapped?l.h:l.w)/scale);
    const h=Math.min(origH,(swapped?l.w:l.h)/scale);
    const u=(l.panX-.5)*extraX/scale*(l.flipX?-1:1),v=(l.panY-.5)*extraY/scale*(l.flipY?-1:1);
    const [dx,dy]=[[u,v],[v,-u],[-u,-v],[-v,u]][l.turns];
    return {x:clamp((origW-w)/2+dx,0,origW-w),y:clamp((origH-h)/2+dy,0,origH-h),w,h,swapped};
  }
  const normalized=(offset,slack)=>slack<=.00001?.5:clamp(offset/slack,0,1);
  export function panImage(l,img,dx,dy){
    const {extraX,extraY}=coverage(l,img);
    return {...l,panX:normalized(extraX*l.panX-dx,extraX),panY:normalized(extraY*l.panY-dy,extraY)};
  }
  export function zoomImage(l,img,zoom,anchorX=.5,anchorY=.5){
    zoom=clamp(zoom,1,5);
    const factor=zoom/l.zoom;
    const {extraX,extraY}=coverage(l,img);
    const x=(extraX*l.panX)*factor+anchorX*l.w*(factor-1);
    const y=(extraY*l.panY)*factor+anchorY*l.h*(factor-1);
    return {...l,zoom,panX:normalized(x,(extraX+l.w)*factor-l.w),panY:normalized(y,(extraY+l.h)*factor-l.h)};
  }
  export function fitFrame(base,l,ratio){
    const w=ratio?Math.max(1,Math.min(base.w,base.h*ratio)):base.w;
    const h=ratio?Math.max(1,Math.min(base.h,base.w/ratio)):base.h;
    return {...l,x:clamp(base.x+(base.w-w)/2,-32768,32768),y:clamp(base.y+(base.h-h)/2,-32768,32768),w,h};
  }
  export function hasPhotoAdjustments(l){
    return l.light!==100||l.contrast!==100||l.saturation!==100||!!l.blur;
  }
  // The outline of the photo's frame, for a border drawn on top of it.
  export function framePath(l){
    if(masks.includes(l.mask))return symbolPath(l.mask,l.w,l.h);
    const p=new Path2D();
    if(l.mask==='oval')p.ellipse(l.w/2,l.h/2,l.w/2,l.h/2,0,0,2*Math.PI);
    else if(l.mask==='arch'){
      const y=Math.min(l.w/2,l.h);
      p.moveTo(0,l.h);p.lineTo(0,y);
      p.ellipse(l.w/2,y,l.w/2,y,0,Math.PI,2*Math.PI);
      p.lineTo(l.w,l.h);p.closePath();
    }else p.roundRect(0,0,l.w,l.h,Math.min(l.radius,l.w/2,l.h/2));
    return p;
  }
  export function drawPicture(c,l,img){
    const sample=sampleRect(l,img);
    const w=sample.swapped?l.h:l.w,h=sample.swapped?l.w:l.h;
    c.beginPath();
    if(l.mask==='oval'){
      c.ellipse(l.w/2,l.h/2,l.w/2,l.h/2,0,0,2*Math.PI);
    }else if(l.mask==='arch'){
      const y=Math.min(l.w/2,l.h);
      c.moveTo(0,l.h);
      c.lineTo(0,y);
      c.ellipse(l.w/2,y,l.w/2,y,0,Math.PI,2*Math.PI);
      c.lineTo(l.w,l.h);c.closePath();
    }else c.roundRect(0,0,l.w,l.h,Math.min(l.radius,l.w/2,l.h/2));
    if(masks.includes(l.mask))c.clip(symbolPath(l.mask,l.w,l.h));
    else c.clip();
    if(hasPhotoAdjustments(l)){
      // A canvas filter works in output pixels, whatever the current scale.
      const m=l.blur&&c.getTransform?c.getTransform():null,k=m?Math.hypot(m.a,m.b):1;
      c.filter=`brightness(${l.light}%) contrast(${l.contrast}%) saturate(${l.saturation}%)`+(l.blur?` blur(${+(l.blur*k).toFixed(2)}px)`:'');
    }
    c.translate(l.w/2,l.h/2);
    c.scale(l.flipX?-1:1,l.flipY?-1:1);
    c.rotate(l.turns*Math.PI/2);
    c.drawImage(img,sample.x,sample.y,sample.w,sample.h,-w/2,-h/2,w,h);
  }
