const assert = require('node:assert/strict');
const test = require('node:test');
const fs = require('node:fs/promises');
const os = require('node:os');
const path = require('node:path');
const { pdfName, createPDFHandler } = require('./doc-pdf');

test('PDF suggestions are simple names', () => {
    assert.equal(pdfName('  Reunió d’equip.PDF '), 'Reunió d’equip.pdf');
    assert.equal(pdfName('NUL'), 'Gregal.pdf');
    assert.equal(pdfName(' ..  '), 'Gregal.pdf');
    assert.doesNotMatch(pdfName('../folder/emails\\many?.exe'), /[?<>/\\]/);
    assert.ok(pdfName('a'.repeat(1000)).length <= 104);
});

test('export requires a native choice and a current sender, and never saves the wrong type', async t => {
    const dir=await fs.mkdtemp(path.join(os.tmpdir(),'gregal-pdf-'));
    const output=path.join(dir, 'test.pdf');
    t.after(async()=>{ await fs.rm(dir,{recursive:true,force:true}); });
    let count=0, permitted=true, renders=0;
    let choice={canceled:true};
    const sender={isDestroyed:()=>false,printToPDF:async options=>{
        assert.ok(options.printBackground && options.preferCSSPageSize);
        renders++;
        return Buffer.from('%PDF-1.6\n%%EOF');
    }};
    const current={sender}, win={isDestroyed:()=>false};
    const handler=createPDFHandler({
        BrowserWindow:{fromWebContents:s=>s===sender?win:null}, language:()=> 'ca',
        trusted:e=>permitted&&e===current, dialog:{showSaveDialog:async(w,o)=>{
            assert.equal(w,win); assert.equal(o.defaultPath,'Test.pdf');count++;
            return choice;
        }},
    });
    assert.equal(await handler({}, 'Test'),null);
    assert.equal(count,0);
    assert.deepEqual(await handler(current,'Test'),{canceled:true});
    choice={filePath:output+'.exe'};
    assert.deepEqual(await handler(current,'Test'),{error:'extension'});
    assert.equal(renders,0);
    choice={filePath:output};
    const pending=handler(current,'Test');
    permitted=false;
    assert.deepEqual(await pending,{canceled:true});
    assert.equal(renders,0);
    permitted=true;
    const run=handler(current,'Test');
    assert.equal(await handler(current,'Test'),null);
    assert.deepEqual(await run,{ok:true});
    assert.equal(renders,1);
    assert.deepEqual(await fs.readdir(dir),['test.pdf']);
    const before=await fs.readFile(output);
    sender.printToPDF=async()=>Buffer.from('not a PDF file');
    assert.deepEqual(await handler(current,'Test'),{error:'render'});
    assert.deepEqual(await fs.readFile(output),before);
});
