import { clamp } from './design-model.js';
import { paint, canvasFile, textLayout } from './design-render.js';

const drawing='http://schemas.openxmlformats.org/drawingml/2006/main';
const presentation='http://schemas.openxmlformats.org/presentationml/2006/main';
const relations='http://schemas.openxmlformats.org/officeDocument/2006/relationships';
const declaration='<?xml version="1.0" encoding="UTF-8" standalone="yes"?>';
const xml=text=>text.replace(/[\x00-\x08\x0b\x0c\x0e-\x1f\ufffe\uffff]/g,'').replaceAll('&','&amp;').replaceAll('<','&lt;').replaceAll('>','&gt;');
const noLine='<a:ln><a:noFill/></a:ln>';
const presets={rect:'rect',circle:'ellipse',line:'rect',triangle:'triangle',cross:'plus',star:'star12',heart:'heart',diamond:'diamond',arrow:'rightArrow',chevron:'chevron',hexagon:'hexagon',bolt:'lightningBolt',ring:'donut',moon:'moon'};
const fonts={classic:'Times New Roman',display:'Arial Black',mono:'Consolas',serif:'Georgia',sans:'Arial',book:'Palatino Linotype',script:'Segoe Script',humanist:'Trebuchet MS',impact:'Impact',slab:'Rockwell',round:'Arial Rounded MT Bold'};

function fill(color,opacity){
  return `<a:solidFill><a:srgbClr val="${color.slice(1).toUpperCase()}"><a:alpha val="${Math.round(opacity*100000)}"/></a:srgbClr></a:solidFill>`;
}
function layerFill(l){
  if(!l.gradient)return fill(l.fill,l.opacity);
  const angle=Math.round((((l.direction??30)+360)%360)*60000);
  const stop=(color,at)=>`<a:gs pos="${at}"><a:srgbClr val="${color.slice(1).toUpperCase()}"><a:alpha val="${Math.round(l.opacity*100000)}"/></a:srgbClr></a:gs>`;
  return `<a:gradFill rotWithShape="1"><a:gsLst>${stop(l.fill,0)}${stop(l.gradient,100000)}</a:gsLst><a:lin ang="${angle}" scaled="0"/></a:gradFill>`;
}
function transform(l,scale){
  const n=v=>Math.round(v*scale);
  const mirror=l.kind==='shape'?(l.flipX?' flipH="1"':'')+(l.flipY?' flipV="1"':''):'';
  return `<a:xfrm rot="${Math.round(l.angle*60000)}"${mirror}><a:off x="${n(l.x)}" y="${n(l.y)}"/><a:ext cx="${n(l.w)}" cy="${n(l.h)}"/></a:xfrm>`;
}
const shade=(l,scale)=>l.shade?`<a:effectLst><a:outerShdw blurRad="${Math.round(l.shade*scale)}" dist="${Math.round(l.shade*.45*scale)}" dir="5400000" rotWithShape="0"><a:srgbClr val="080E18"><a:alpha val="${Math.round(l.opacity*38000)}"/></a:srgbClr></a:outerShdw></a:effectLst>`:'';
function shapeXML(l,id,scale,preset,body=''){
  const background=body||l.hollow?'<a:noFill/>':layerFill(l);
  const noLine=!body&&l.stroke?`<a:ln w="${Math.min(20116800,Math.round(l.stroke*scale))}">${fill(l.strokeColor||'#16344f',l.opacity)}${l.dash?'<a:prstDash val="dash"/>':''}<a:round/></a:ln>`+shade(l,scale):'<a:ln><a:noFill/></a:ln>'+(body?'':shade(l,scale));
  const name=body?'Text':'Shape';
  const geometry=`<a:prstGeom prst="${preset}"><a:avLst/></a:prstGeom>`;
  return `<p:sp><p:nvSpPr><p:cNvPr id="${id}" name="${name} ${id}"/><p:cNvSpPr${body?' txBox="1"':''}/><p:nvPr/></p:nvSpPr>
    <p:spPr>${transform(l,scale)}${geometry}${background}${noLine}</p:spPr>${body}</p:sp>`;
}

function textXML(ctx,l,id,scale){
  const {size,lines}=textLayout(ctx,l);
  const pt=clamp(Math.round(size*scale/127),100,400000);
  const align=({left:'l',center:'ctr',right:'r'})[l.align];
  const typeface=l.face||fonts[l.font]||fonts.sans;
  const accent=l.accent||'#16344f';
  const outline=l.outline?`<a:ln w="${Math.min(20116800,Math.round(l.outline*size*scale))}">${fill(accent,l.opacity)}<a:round/></a:ln>`:'';
  const shadow=l.shadow?`<a:effectLst><a:outerShdw dist="${Math.round(l.shadow*size*scale*Math.SQRT2)}" dir="2700000" rotWithShape="1"><a:srgbClr val="${accent.slice(1).toUpperCase()}"><a:alpha val="${Math.round(l.opacity*100000)}"/></a:srgbClr></a:outerShdw></a:effectLst>`:'';
  const mark=l.highlight?`<a:highlight><a:srgbClr val="${l.highlight.slice(1).toUpperCase()}"/></a:highlight>`:'';
  const props=`<a:rPr sz="${pt}" i="${l.italic?1:0}" b="${l.weight>=600?1:0}"${l.underline?' u="sng"':''} spc="${clamp(Math.round(pt*l.tracking),-4000,4000)}">`+
    outline+layerFill(l)+shadow+mark+`<a:latin typeface="${typeface}"/></a:rPr>`;
  const spaces=`<a:lnSpc><a:spcPts val="${Math.round(pt*l.leading)}"/></a:lnSpc>`+
    '<a:spcBef><a:spcPts val="0"/></a:spcBef><a:spcAft><a:spcPts val="0"/></a:spcAft>';
  const content=lines.map(line=>`<a:p><a:pPr algn="${align}" marL="0" indent="0">${spaces}<a:buNone/></a:pPr><a:r>${props}<a:t>${xml(line)}</a:t></a:r></a:p>`).join('');
  return shapeXML(l,id,scale,'rect',`<p:txBody><a:bodyPr anchor="${({top:'t',bottom:'b'})[l.valign]||'ctr'}" lIns="0" rIns="0" tIns="0" bIns="0" wrap="none"><a:noAutofit/></a:bodyPr><a:lstStyle/>`+content+'</p:txBody>');
}

// Room around a rendered layer for what it paints outside its frame.
const margin=l=>Math.ceil((l.stroke||0)/2+(l.shade||0)*1.5);
function photoXML(l,id,scale){
  const m=l.kind==='page'?0:margin(l);
  // The picture already holds the layer as drawn, mirror included.
  l={...l,kind:'photo',x:l.x-m,y:l.y-m,w:l.w+2*m,h:l.h+2*m};
  return `<p:pic><p:nvPicPr><p:cNvPr id="${id}" name="Image ${id}"/><p:cNvPicPr/><p:nvPr/></p:nvPicPr>
    <p:blipFill><a:blip r:embed="art${id}"/><a:stretch><a:fillRect/></a:stretch></p:blipFill>
    <p:spPr>${transform(l,scale)}<a:prstGeom prst="rect"><a:avLst/></a:prstGeom>${noLine}</p:spPr></p:pic>`;
}

async function renderAsset(l,assets,page){
  const canvas=document.createElement('canvas');
  try{
    if(l.kind==='page'){
      paint(canvas,page,assets,page.width);
      return await canvasFile(canvas);
    }
    const m=margin(l),w=l.w+2*m,h=l.h+2*m;
    const width=Math.max(1,Math.round(Math.min(w,3072,w*3072/h)));
    const copy={...l,x:m,y:m,angle:0};
    paint(canvas,{width:w,height:h,layers:[copy]},assets,width,true);
    return await canvasFile(canvas);
  }finally{canvas.width=canvas.height=1;}
}

const slideRoot=declaration+`<p:sld xmlns:a="${drawing}" xmlns:r="${relations}" xmlns:p="${presentation}" showMasterSp="0"><p:cSld>`;
const tree='<p:spTree><p:nvGrpSpPr><p:cNvPr id="1" name=""/><p:cNvGrpSpPr/><p:nvPr/></p:nvGrpSpPr>'+
  '<p:grpSpPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="0" cy="0"/><a:chOff x="0" y="0"/><a:chExt cx="0" cy="0"/></a:xfrm></p:grpSpPr>';
const end='</p:spTree></p:cSld><p:clrMapOvr><a:masterClrMapping/></p:clrMapOvr></p:sld>';

// Populate Gregal's blank Office package locally. Drawings and photos stay
// independently movable. PowerPoint owns native text boxes and basic shapes.
export async function presentationWriter(zip,source,count,signal,flatten=false){
  const response=await window.gregal.api('/api/design/slides?pages='+count,{signal});
  if(!response.ok)throw Error('export');
  await zip.loadAsync(await response.arrayBuffer());
  const {width,height}=source;
  const scale=Math.max(12192000/Math.max(width,height),914400/Math.min(width,height));
  const size=`<p:sldSz cx="${Math.round(width*scale)}" cy="${Math.round(height*scale)}"/>`;
  const content='[Content_Types].xml',ppt='ppt/presentation.xml';
  const before=await zip.file(ppt).async('string');
  if(!/<p:sldSz\b[^>]+\/>/.test(before))throw Error('export');
  zip.file(ppt,before.replace(/<p:sldSz\b[^>]+\/>/,size));
  const types=await zip.file(content).async('string');
  if(!/Extension="png"/i.test(types))zip.file(content,types.replace('</Types>','<Default Extension="png" ContentType="image/png"/></Types>'));
  const ctx=document.createElement('canvas').getContext('2d');
  const media=new Map();
  let total=0;
  return async(page,i,assets)=>{
    const relPath=`ppt/slides/_rels/slide${i+1}.xml.rels`;
    const rels=await zip.file(relPath).async('string');
    let body='',links='';
    const layers=flatten?[{kind:'page',x:0,y:0,w:width,h:height,angle:0,opacity:1}]:page.layers;
    for(const [j,l] of layers.entries()){
      signal.throwIfAborted();
      if(l.hidden||!l.opacity)continue;
      const id=j+2;
      if(l.kind==='text'&&!l.curve)body+=textXML(ctx,l,id,scale);
      else if(l.kind==='shape'&&presets[l.shape]){
        body+=shapeXML(l,id,scale,l.radius&&l.shape==='rect'?'roundRect':presets[l.shape]);
      }else{
        if(!media.has(l)){
          const data=await renderAsset(l,assets,page);
          total+=data.size;
          if(total>192*1024*1024)throw Error('file-limit');
          const file='drawing'+(media.size+1)+'.png';
          zip.file('ppt/media/'+file,data);media.set(l,file);
        }
        links+=`<Relationship Id="art${id}" Type="${relations}/image" Target="../media/${media.get(l)}"/>`;
        body+=photoXML(l,id,scale);
      }
    }
    const bg='<p:bg><p:bgPr>'+fill(page.background,1)+'<a:effectLst/></p:bgPr></p:bg>';
    zip.file(`ppt/slides/slide${i+1}.xml`,slideRoot+bg+tree+body+end);
    zip.file(relPath,rels.replace('</Relationships>',links+'</Relationships>'));
  };
}
