// Rebuild from the lock file with npm ci --ignore-scripts && npm run build.
// No package manager, transpiler, network or CDN needed at app launch.
import {build} from 'esbuild';
import {mkdir,readFile,writeFile} from 'node:fs/promises';
import {resolve,dirname,join} from 'node:path';
import {fileURLToPath} from 'node:url';
import {createHash} from 'node:crypto';
const here=dirname(fileURLToPath(import.meta.url));
const source=resolve(here,'../../internal/web/app/vendor');
const vendor=process.argv[2]?resolve(here,process.argv[2]):source;
await mkdir(vendor,{recursive:true});
const {metafile,outputFiles}=await build({
  absWorkingDir:here,entryPoints:['entry.mjs'],bundle:true,format:'esm',target:'es2020',
  charset:'ascii',minify:true,legalComments:'inline',metafile:true,write:false,
  // Keep the literal whitespace in completion snippets escaped on disk.
  supported:{'template-literal':false},
  banner:{js:'/*! CodeMirror and dependencies, MIT. See THIRD_PARTY_NOTICES.md */'}
});
const used=new Set();
for(const name of Object.keys(metafile.inputs)){
  if(name==='entry.mjs')continue;
  const pkg=/^node_modules\/((?:@[^/]+\/)?[^/]+)\//.exec(name);
  if(!pkg||name.includes('/node_modules/'))throw Error('Check transitive dependency '+name);
  used.add(pkg[1]);
}
const byLicense=new Map();
for(const pkg of [...used].sort()){
  const dir=join(here,'node_modules',pkg);
  const {name,version,license}=JSON.parse(await readFile(join(dir,'package.json'),'utf8'));
  if(license!=='MIT'||pkg!==name)throw Error('Review '+pkg+' license before updating');
  const notice=(await readFile(join(dir,'LICENSE'),'utf8')).trim().replaceAll('\r\n','\n');
  if(!byLicense.has(notice))byLicense.set(notice,[]);
  byLicense.get(notice).push(name+'@'+version);
}
const start='<!-- BEGIN CodeMirror licenses -->',end='<!-- END CodeMirror licenses -->';
const file='THIRD_PARTY_NOTICES.md';
const catalog=(await readFile(join(source,file),'utf8')).replaceAll('\r\n','\n');
const parts=catalog.split(start);
if(parts.length!==2||catalog.split(end).length!==2||!parts[1].includes(end)){
  throw Error('Expected one CodeMirror license section in '+file);
}
let notices='## CodeMirror and Lezer (editor.min.js)\n';
for(const [notice,packages] of byLicense){
  notices+='\n'+packages.map(p=>'- `'+p+'`').join('\n')+'\n\n```text\n'+notice+'\n```\n';
}
const bytes=outputFiles[0].contents;
await writeFile(join(vendor,'editor.min.js'),bytes);
await writeFile(join(vendor,file),parts[0]+start+'\n'+notices+end+parts[1].split(end)[1]);
console.log(used.size,'packages,',bytes.length,'bytes, SHA-256',createHash('sha256').update(bytes).digest('hex').toUpperCase());
