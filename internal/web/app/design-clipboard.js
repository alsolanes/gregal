import { LIMITS, changeFormat, assetBudget, projectFile, addLayer, regrouped } from './design-model.js';
import { pagesOf, asBook, pageIndex } from './design-pages.js';
import { preparePhotos } from './design-render.js';
import { pickedLayers } from './design-selection.js';

export function collection(d,ids){
  const layers=pickedLayers(d,ids);
  if(!layers.length)return null;
  return {version:1,width:d.width,height:d.height,title:'',background:d.background,layers};
}

export function pasteCollection(d,clip){
  if(clip.layers.length+d.layers.length>LIMITS.layers)throw Error('layer-limit');
  const resized=changeFormat(clip,d.width,d.height);
  const items=resized.layers;
  const duplicate=items.every(item=>d.layers.includes(item));
  const dx=duplicate?(items.some(item=>item.x+item.w+24>d.width)?-24:24):0;
  const dy=duplicate?(items.some(item=>item.y+item.h+24>d.height)?-24:24):0;
  let next=d;
  const ids=new Set();
  const fresh=regrouped(d,items);
  for(const [i,item] of items.entries()){
    // Offset only a duplicate that is still in place. Copying from another
    // slide, and cutting an item, should preserve the original coordinates.
    const x=item.x+dx,y=item.y+dy;
    next=addLayer(next,{...fresh[i],x,y});
    ids.add(next.layers.at(-1).id);
  }
  assetBudget(next);
  return {next,ids};
}

export function repeatCollection(d,clip){
  const pages=pagesOf(d),index=pageIndex(d);
  const identical=(a,b)=>a===b||Object.keys(a).every(k=>k==='id'||a[k]===b[k]||
    (k==='colors'&&Array.isArray(b.colors)&&a.colors.every((v,i)=>v===b.colors[i])));
  const copies=pages.map((page,i)=>{
    if(i===index)return page;
    const layers=clip.layers.filter(l=>!page.layers.some(other=>identical(l,other)));
    if(!layers.length)return page;
    return pasteCollection(page,{...clip,layers}).next;
  });
  const result=asBook(copies,index,d.title);
  assetBudget(result);
  projectFile(result);
  return result;
}

// Never deserialize layer JSON supplied by a clipboard. Only a token minted
// by this editor session can resolve the native layers kept in memory.
export function layerClipboard(dlg,t,api){
  const mime='application/x-gregal-selection';
  const pasteButton=dlg.querySelector('[data-do=pasteLayers]');
  const ignore=e=>api.blocked()||e.target.matches('input,textarea,select,[contenteditable=true]');
  let clip,token;
  function copy(e){
    if(e&&ignore(e))return;
    const selected=collection(api.doc(),api.ids());
    if(!selected)return;
    const id=Array.from(crypto.getRandomValues(new Uint32Array(4))).join('-');
    if(e){
      if(!e.clipboardData)return;
      const text=selected.layers.map(l=>l.text).filter(Boolean).join('\n');
      e.clipboardData.setData(mime,id);
      e.clipboardData.setData('text/plain',text||t('Capes de Gregal','Gregal layers'));
      e.stopPropagation();e.preventDefault();
    }
    clip=selected;token=id;
    pasteButton.hidden=false;
    const cut=e?.type==='cut';
    if(cut)api.remove();
    api.notice(cut?t('Selecció retallada.','Selection cut.'):t('Selecció copiada. Pots enganxar-la en una altra pàgina.','Selection copied. Paste on another page.'));
  }
  function paste(){
    if(!clip||api.blocked())return;
    api.run(async()=>{
      const {next,ids}=pasteCollection(api.doc(),clip);
      const assets=await preparePhotos(next,api.assets());
      if(dlg.open)api.apply(next,ids,assets);
    });
  }
  function repeat(){
    const d=api.doc(),ids=api.ids(),selected=collection(d,ids);
    if(!selected||!d.otherPages)return;
    api.run(async()=>{
      const result=repeatCollection(d,selected);
      if(selected.layers.some(l=>l.kind==='photo')){
        for(const page of pagesOf(result)){
          if(!dlg.open)return;
          await preparePhotos(page,api.assets());
        }
      }
      if(!dlg.open)return;
      api.apply(result,ids,api.assets());
      api.notice(t('Selecció aplicada a totes les pàgines.','Selection applied to every page.'));
    });
  }
  dlg.addEventListener('copy',copy);
  dlg.addEventListener('cut',copy);
  dlg.addEventListener('paste',e=>{
    e.stopPropagation();
    if(ignore(e)||!e.clipboardData)return;
    if(clip&&e.clipboardData.getData(mime)===token){
      e.preventDefault();paste();return;
    }
    const input=e.clipboardData.files?.[0];
    if(input){e.preventDefault();api.receive(input);return;}
    const plain=e.clipboardData.getData('text/plain');
    if(!plain.trim())return;
    e.preventDefault();
    if(plain.length>LIMITS.text){
      api.notice(t('Enganxa fins a 2.400 caràcters per capa.','Paste up to 2,400 characters per layer.'),true);return;
    }
    api.run(()=>api.text(plain));
  });
  return {copy,paste,repeat};
}
