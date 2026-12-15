'use strict';
const fs = require('node:fs/promises');
const path = require('node:path');
const {randomUUID} = require('node:crypto');

const office='application/vnd.openxmlformats-officedocument.';
const open='application/vnd.oasis.opendocument.';
const types=new Map([
    ['docx',office+'wordprocessingml.document'],['xlsx',office+'spreadsheetml.sheet'],['pptx',office+'presentationml.presentation'],
    ['odt',open+'text'],['ods',open+'spreadsheet'],['odp',open+'presentation'],
    ['txt','text/plain'],['md','text/markdown'],['csv','text/csv'],['tsv','text/tab-separated-values'],
]);
const maxBytes=128*1024*1024;
const busy=new WeakSet();

// Only the OS chooser can supply a path. Derive a single, short, unambiguous
// base name from untrusted document metadata (including Office filenames).
function suggestName(value,ext) {
    const safe=String(value||'').normalize('NFC').replace(/[<>:"/\\|?*\x00-\x1f\x7f\u202a-\u202e\u2066-\u2069]/g,' ')
        .replace(/\s+/g,' ').trim().replace(/^\.+|[. ]+$/g,'');
    const base=safe.toLowerCase().endsWith('.'+ext)?safe.slice(0,-ext.length-1):safe;
    let name='',size=0;
    for(const c of Array.from(base).slice(0,100)){
        if((size+=Buffer.byteLength(c))>210)break;
        name+=c;
    }
    name=name.replace(/[. ]+$/g,'');
    if(!name||/^(con|prn|aux|nul|com[\d¹²³]|lpt[\d¹²³])\s*(\.|$)/i.test(name))name='Gregal';
    return name+'.'+ext;
}
async function inspect(file) {
    try {
        const s=await fs.lstat(file,{bigint:true});
        if(!s.isFile())throw Error('invalid destination');
        return [s.dev,s.ino,s.ctimeNs,s.mtimeNs,s.size].join('/');
    }catch(e){if(e.code!=='ENOENT')throw e;return '';}
}

// A delayed conversion, server disconnect or cancelled save must never
// truncate the chosen destination. Refuse concurrent changes and symlinks.
async function saveCopy({event,trusted,BrowserWindow,dialog,title,name,ext,produce}) {
    if(!trusted(event)||typeof name!=='string'||name.length>4096)return null;
    const {sender}=event;
    const win=BrowserWindow.fromWebContents(sender);
    if(!win||win.isDestroyed()||busy.has(sender))return null;
    const current=()=>!win.isDestroyed()&&!sender.isDestroyed()&&trusted(event);
    busy.add(sender);
    try {
        const choice=await dialog.showSaveDialog(win,{
            title,defaultPath:suggestName(name,ext),
            filters:[{name:ext.toUpperCase(),extensions:[ext]}],
            properties:['showOverwriteConfirmation','createDirectory'],
        });
        if(choice.canceled||!choice.filePath||!current())return {canceled:true};
        const file=choice.filePath;
        if(!path.isAbsolute(file)||path.basename(file).includes(':')||path.extname(file).toLowerCase()!=='.'+ext)return {error:'extension'};
        const before=await inspect(file);
        if(!current())return {canceled:true};
        const temp=path.join(path.dirname(file),'.gregal-'+randomUUID()+'.tmp');
        const f=await fs.open(temp,'wx',0o600);
        let installed=false;
        try {
            try {
                const error=await produce(f,current);
                if(error)return {error};
                await f.sync();
            }finally{await f.close();}
            if(await inspect(file)!==before)return {error:'changed'};
            if(!current())return {canceled:true};
            await fs.rename(temp,file);
            installed=true;
            return {ok:true};
        } finally {
            if(!installed)await fs.unlink(temp).catch(()=>{});
        }
    } catch {return {error:'failed'};}
    finally {busy.delete(sender);}
}

function exportQuery(q){
    if(!q||!types.has(q.format)||typeof q.id!=='string'||!/^[a-z0-9]{1,64}$/.test(q.id)||
        typeof q.session!=='string'||!/^[a-zA-Z0-9_-]{1,64}$/.test(q.session)||
        !['','mine'].includes(q.scope)||!Number.isSafeInteger(q.version)||q.version<1)return '';
    const params=new URLSearchParams({format:q.format,version:q.version});
    if(q.scope)params.set('scope',q.scope);
    if(q.sheet!==undefined){
        if(!['csv','tsv'].includes(q.format)||typeof q.sheet!=='string'||!/^[a-z0-9]{1,64}$/.test(q.sheet))return '';
        params.set('sheet',q.sheet);
    }
    return '/api/docs/'+q.id+'/export?'+params;
}

// The renderer never supplies output bytes, credentials, an arbitrary URL or
// a path. Fetch just the approved export from the same signed-in backend.
// Stream to the temporary file, with a second limit for chunked responses.
function createExportHandler({trusted,BrowserWindow,dialog,language,connection,fetchImpl=fetch}){
    return async (event,query)=>{
        if(!trusted(event))return null;
        const endpoint=exportQuery(query);
        if(!endpoint)return null;
        const {base,token}=connection(),{format:ext,name,session}=query;
        const stillTrusted=e=>{
            const next=connection();
            return next.base===base&&next.token===token&&trusted(e);
        };
        return saveCopy({
            event,trusted:stillTrusted,BrowserWindow,dialog,name,ext,
            title:(language()==='en'?'Save a copy':'Desa una còpia')+' · '+ext.toUpperCase(),
            produce:async(f,current)=>{
                const headers={'X-Gregal-Session':session};
                if(token)headers.Authorization='Bearer '+token;
                const r=await fetchImpl(base+endpoint,{headers,method:'GET',redirect:'error',signal:AbortSignal.timeout(90000)});
                const mime=r.headers.get('content-type')?.split(';')[0].trim().toLowerCase();
                if(r.status!==200||!r.body||mime!==types.get(ext)||Number(r.headers.get('content-length'))>maxBytes){
                    await r.body?.cancel();
                    return r.status===409?'version':'export';
                }
                let total=0;
                const zip=!mime.startsWith('text/');
                for await(const chunk of r.body){
                    if(!current())return 'failed';
                    if(total+chunk.byteLength>maxBytes)return 'large';
                    if(zip)for(let i=0;i<chunk.byteLength&&total+i<4;i++){
                        if(chunk[i]!==[80,75,3,4][total+i])return 'export';
                    }
                    total+=chunk.byteLength;
                    await f.writeFile(chunk);
                }
                if(zip&&total<22)return 'export';
            }
        });
    };
}

module.exports={saveCopy,suggestName,createExportHandler};
