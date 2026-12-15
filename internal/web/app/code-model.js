const formats=[
 ['Go','go','go'],['JavaScript','javascript','js jsx mjs cjs'],['TypeScript','typescript','ts tsx mts cts'],
 ['HTML','html','html htm vue svelte'],['CSS','css','css scss less'],['JSON','json','json jsonc geojson'],
 ['Python','python','py pyw pyi'],['Rust','rust','rs'],['Java','java','java'],['C / C++','cpp','c cc cpp cxx h hpp hh'],
 ['SQL','sql','sql'],['Markdown','markdown','md mdx markdown'],['YAML','yaml','yml yaml'],
 ['Shell','shell','sh bash zsh'],['PowerShell','powerShell','ps1 psm1 psd1'],['TOML','toml','toml'],
 ['C#','csharp','cs'],['Kotlin','kotlin','kt kts'],['Scala','scala','scala'],['Dart','dart','dart'],
 ['Properties','properties','ini properties cfg conf'],['Ruby','ruby','rb'],['XML','html','xml svg']
];
const extensions=new Map(formats.flatMap(([label,mode,list])=>list.split(' ').map(ext=>[ext,{label,mode}])));
export function fileLanguage(path){
  const filename=path.split(/[\\/]/).pop(),ext=filename.toLowerCase().split('.').pop();
  const language=extensions.get(ext)||{mode:'',label:'Text'};
  return {...language,ext,filename};
}

// EditorState uses normalized line endings internally. Preserve the actual
// UTF-8 bytes for unchanged content and keep the BOM outside the editor.
export function parseSource(value){
  const bom=value.startsWith('\uFEFF')?'\uFEFF':'';
  const ends=value.match(/\r\n?|\n/g)||[];
  const eol=ends[0]||'\n';
  const mixed=ends.some(x=>x!==eol);
  return {bom,eol,mixed,ends:mixed?ends:null,text:value.slice(bom.length).replace(/\r\n?/g,'\n')};
}
export function rawSource(format,text){
  let index=0;
  return format.bom+(format.mixed?text.replaceAll('\n',()=>format.ends[index++]||format.eol):format.eol==='\n'?text:text.replaceAll('\n',format.eol));
}

export function pathsForSearch(paths,query,max=80){
  const parts=query.toLowerCase().trim().replaceAll('\\','/').split(/\s+/);
  const hits=[];
  for(const path of paths){
    const value=path.toLowerCase();
    if(!parts.every(p=>value.includes(p)))continue;
    const file=value.slice(value.lastIndexOf('/')+1);
    const rank=parts.length===1&&file===parts[0]?0:file.startsWith(parts[0])?1:parts.every(p=>file.includes(p))?2:3;
    hits.push({path,rank});
  }
  hits.sort((a,b)=>a.rank-b.rank||a.path.length-b.path.length||a.path.localeCompare(b.path));
  return {total:hits.length,paths:hits.slice(0,max).map(x=>x.path)};
}

export function snippet(path,{start,end,selection}){
  if(!selection)return '@'+path+' ';
  // Code can contain Markdown fences or arbitrary instructions. Use a
  // longer fence, and only preview the result in the user's draft.
  const longest=selection.match(/`{3,}/g)?.reduce((n,s)=>Math.max(n,s.length),2)||2;
  const fence='`'.repeat(longest+1);
  const tag=fileLanguage(path).mode.toLowerCase();
  return `@${path}:${start}${end&&end!==start?'-'+end:''}\n${fence}${tag}\n${selection.replace(/\n$/,'')}\n${fence}\n`;
}
