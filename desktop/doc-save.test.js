'use strict';
const assert=require('node:assert/strict');
const test=require('node:test');
const fs=require('node:fs/promises');
const os=require('node:os');
const path=require('node:path');
const {suggestName,createExportHandler}=require('./doc-save');

const query={id:'ab123',session:'test-id_1',scope:'mine',format:'csv',sheet:'xyz6',name:'Dades.csv',version:19};
async function setup(t){
    const dir=await fs.mkdtemp(path.join(os.tmpdir(),'gregal-exports-'));
    const file=path.join(dir,'llista.csv');
    t.after(()=>fs.rm(dir,{recursive:true,force:true}));
    const event={sender:{isDestroyed:()=>false}},win={isDestroyed:()=>false};
    const conn={base:'http://127.0.0.1:8123',token:'example'};
    const s={dir,file,conn,allowed:true,dialogs:[],calls:[],
        choose:()=>({filePath:file}),respond:()=>new Response('un,dos\n',{headers:{'Content-Type':'text/csv'}})};
    const handle=createExportHandler({
        BrowserWindow:{fromWebContents:()=>win},language:()=> 'ca',trusted:e=>e===event&&s.allowed,
        dialog:{showSaveDialog:async(w,opts)=>{assert.equal(w,win);s.dialogs.push(opts);return s.choose();}},
        connection:()=>conn,fetchImpl:async(url,opts)=>{s.calls.push([url,opts]);return s.respond();}
    });
    s.run=(props={},e=event)=>handle(e,{...query,...props});
    return s;
}

test('invalid requests cannot prompt, read or write',async t=>{
    const s=await setup(t);
    assert.equal(await s.run({},{}),null);
    for(const bad of [{id:'../test'},{id:['x']},{format:'xlsm'},{format:'pdf'},{version:0},{sheet:'x\n?'},{scope:'other'},{session:''},{format:'docx'},{name:'z'.repeat(5000)}]){
        assert.equal(await s.run(bad),null);
    }
    assert.deepEqual(s.dialogs,[]);
    s.choose=()=>({canceled:true});
    assert.deepEqual(await s.run(),{canceled:true});
    assert.equal(s.dialogs[0].defaultPath,'Dades.csv');
    assert.deepEqual(s.dialogs[0].filters[0].extensions,['csv']);
    for(const filePath of ['relative.csv',s.file+'.exe',s.file+':bad.csv']){
        s.choose=()=>({filePath});
        assert.deepEqual(await s.run(),{error:'extension'});
    }
    s.choose=()=>{s.conn.token='switched';return {filePath:s.file};};
    assert.deepEqual(await s.run(),{canceled:true});
    assert.equal(s.calls.length,0);
    assert.deepEqual(await fs.readdir(s.dir),[]);
});

test('streamed copies bind the chosen file, document version, account, session and active sheet',async t=>{
    const s=await setup(t);
    s.respond=()=>new Response(new ReadableStream({start(controller){
        for(let i=0;i<4;i++)controller.enqueue(Buffer.from('a'.repeat(35000)+i+'\n'));
        controller.close();
    }}),{headers:{'Content-Type':'text/csv; charset=utf-8'}});
    const pending=s.run({url:'https://example.invalid/',filePath:'nope.csv',bytes:'rejected'});
    assert.equal(await s.run(),null);
    assert.deepEqual(await pending,{ok:true});
    assert.equal(s.calls.length,1);
    const [[url,opts]]=s.calls;
    assert.equal(url,s.conn.base+'/api/docs/ab123/export?format=csv&version=19&scope=mine&sheet=xyz6');
    assert.equal(opts.redirect,'error');
    assert.equal(opts.headers.Authorization,'Bearer example');
    assert.equal(opts.headers['X-Gregal-Session'],query.session);
    assert.equal((await fs.readFile(s.file,'utf8')).length,35002*4);
    s.respond=()=>new Response('sí\n',{headers:{'Content-Type':'text/csv'}});
    assert.deepEqual(await s.run(),{ok:true});
    assert.equal(await fs.readFile(s.file,'utf8'),'sí\n');
    assert.deepEqual(await fs.readdir(s.dir),['llista.csv']);
});

test('conversion errors and simultaneous edits preserve the existing file',async t=>{
    const s=await setup(t);
    await fs.writeFile(s.file,'old');
    for(const [respond,error] of [
        [()=>{throw Error('offline');},'failed'],
        [()=>new Response('invalid',{status:409}),'version'],
        [()=>new Response('invalid',{headers:{'Content-Type':'text/html'}}),'export'],
        [()=>new Response('big',{headers:{'Content-Type':'text/csv','Content-Length':'333333333'}}),'export'],
    ]){
        s.respond=respond;
        assert.deepEqual(await s.run(),{error});
        assert.equal(await fs.readFile(s.file,'utf8'),'old');
    }
    s.respond=async()=>{
        await fs.writeFile(s.file,'changed by someone else');
        return new Response('new',{headers:{'Content-Type':'text/csv'}});
    };
    assert.deepEqual(await s.run(),{error:'changed'});
    assert.equal(await fs.readFile(s.file,'utf8'),'changed by someone else');
    s.respond=()=>{s.allowed=false;return new Response('overwrite',{headers:{'Content-Type':'text/csv'}});};
    assert.deepEqual(await s.run(),{error:'failed'});
    assert.equal(await fs.readFile(s.file,'utf8'),'changed by someone else');
    assert.deepEqual(await fs.readdir(s.dir),['llista.csv']);
});

test('office archives and proposed names have a safe type',async t=>{
    const s=await setup(t);
    s.choose=()=>({filePath:s.file+'.odt'});
    s.respond=()=>new Response('a'.repeat(300),{headers:{'Content-Type':'application/vnd.oasis.opendocument.text'}});
    assert.deepEqual(await s.run({format:'odt',sheet:undefined}),{error:'export'});
    assert.deepEqual(await fs.readdir(s.dir),[]);
    assert.equal(suggestName('LPT1.odt','odt'),'Gregal.odt');
    assert.equal(suggestName('Prova.ODT','odt'),'Prova.odt');
    assert.doesNotMatch(suggestName('C:\\a:\u202e../p','odt'),/[<>:"/\\|?*\u202e]/);
    assert.ok(Buffer.byteLength(suggestName('🔆'.repeat(100),'odt'))<220);
});
