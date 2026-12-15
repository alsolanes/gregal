// A snapshot exposes the active page directly to the single-canvas renderer.
// Other pages are immutable surfaces with shared dimensions. Changing the page
// in view has no effect on a project's content identity, undo stack or autosave.
export const MAX_PAGES=64;
export const MAX_IMAGES=128;
export const pageCount=d=>1+(d.otherPages?.length||0);
export const pageIndex=d=>d.pageIndex||0;
const surface=d=>({background:d.background,layers:d.layers});
const identity=new WeakMap();
const content=d=>identity.get(d)||d;
export const sameDesign=(a,b)=>content(a)===content(b);

export function pagesOf(d){
  const pages=d.otherPages?.slice()||[];
  pages.splice(pageIndex(d),0,surface(d));
  return pages.map(p=>({version:1,title:d.title,width:d.width,height:d.height,...p}));
}

export function asBook(pages,index=0,title=pages[0]?.title){
  if(!pages.length||pages.length>MAX_PAGES)throw Error('page-limit');
  if(!Number.isInteger(index)||!pages[index])throw Error('design-format');
  const {width,height}=pages[index];
  if(pages.some(p=>p.width!==width||p.height!==height))throw Error('dimensions');
  const otherPages=pages.map(surface);
  const [active]=otherPages.splice(index,1);
  const d={version:1,title,width,height,...active};
  return otherPages.length?{...d,pageIndex:index,otherPages}:d;
}

export function viewPage(d,index){
  if(index===pageIndex(d))return d;
  const next=asBook(pagesOf(d),index);
  identity.set(next,content(d));
  return next;
}

export function insertPages(d,additions){
  const index=pageIndex(d)+1,pages=pagesOf(d);
  pages.splice(index,0,...additions);
  return asBook(pages,index,d.title);
}

export function changePage(d,op){
  const i=pageIndex(d),pages=pagesOf(d);
  if(op==='duplicate')return insertPages(d,[pages[i]]);
  if(op==='new')return insertPages(d,[{...pages[i],layers:[]}]);
  if(op==='delete'&&pages.length>1){
    pages.splice(i,1);
    return asBook(pages,Math.min(i,pages.length-1));
  }
  const to=op==='earlier'?i-1:op==='later'?i+1:i;
  if(!pages[to]||to===i)return d;
  [pages[i],pages[to]]=[pages[to],pages[i]];
  return asBook(pages,to);
}

// Version 1 remains the wire format of a single page. Version 2 stores each
// embedded photo exactly once even when reused on an entire carousel.
export function portableDesign(d){
  if(!d.otherPages)return d;
  const ids=new Map();
  const pages=pagesOf(d).map(({background,layers})=>({
    background,layers:layers.map(l=>{
      if(l.kind!=='photo')return l;
      if(!ids.has(l.source))ids.set(l.source,ids.size);
      return {...l,source:'@'+ids.get(l.source)};
    }),
  }));
  if(ids.size>MAX_IMAGES)throw Error('file-limit');
  return {version:2,title:d.title,width:d.width,height:d.height,pageIndex:pageIndex(d),pages,images:[...ids.keys()]};
}

// Validate each image once. A large shared image may have thousands of
// references, so validating the entire base64 payload per layer is excessive.
export function readBook(d,readPage,validImage){
  const {width,height,title,pages,pageIndex,images}=d;
  if(!Array.isArray(pages)||pages.length<2||pages.length>MAX_PAGES||!Number.isInteger(pageIndex)||
     !pages[pageIndex]||!Array.isArray(images)||images.length>MAX_IMAGES||!images.every(validImage))throw Error('design-format');
  const sources=new Map(images.map((s,i)=>['@'+i,s]));
  const sheets=pages.map(p=>readPage({version:1,width,height,title,background:p.background,layers:p.layers},sources));
  return asBook(sheets,pageIndex,title);
}
