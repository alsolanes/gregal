const assert=require('node:assert/strict');
const test=require('node:test');
const {createHash}=require('node:crypto');
const qr=import('./design-qr.js');

const print=m=>createHash('sha256').update(m.map(r=>r.map(b=>b?1:0).join('')).join('\n')).digest('hex').slice(0,16);

// These four were compared module by module with an independent encoder
// (segno 1.6, error correction M, same mask) when the module was written.
test('codes match the reference encoder for one, two, four and five blocks',async()=>{
  const {qrMatrix}=await qr;
  assert.equal(print(qrMatrix('x'.repeat(14),0)),'ca4e5f8669011ed0');
  assert.equal(print(qrMatrix('y'.repeat(62),3)),'368d4df619624cae');
  assert.equal(print(qrMatrix('k'.repeat(180),7)),'8a82f5e37934f166');
  assert.equal(print(qrMatrix('m'.repeat(213),5)),'205cb051f823f280');
});

test('the size follows the length, in bytes, and long text is refused',async()=>{
  const {qrMatrix,QR_LIMIT}=await qr;
  for(const [n,side] of [[1,21],[14,21],[15,25],[26,25],[27,29],[62,33],[63,37],[122,45],[123,49],[180,53],[181,57],[213,57]]){
    assert.equal(qrMatrix('a'.repeat(n)).length,side,n+' bytes');
  }
  assert.equal(qrMatrix('ç'.repeat(7)).length,21,'seven two-byte letters are fourteen bytes');
  assert.equal(qrMatrix('ç'.repeat(8)).length,25);
  assert.throws(()=>qrMatrix('a'.repeat(QR_LIMIT+1)),/qr-long/);
  assert.throws(()=>qrMatrix(''),/qr-empty/);
});

test('every code carries the three finder patterns and the timing lines',async()=>{
  const {qrMatrix}=await qr;
  for(const text of ['https://example.org/a','x'.repeat(100),'m'.repeat(213)]){
    const m=qrMatrix(text),n=m.length;
    const finder=(x0,y0)=>{
      for(let y=0;y<7;y++)for(let x=0;x<7;x++){
        const edge=x===0||x===6||y===0||y===6,core=x>=2&&x<=4&&y>=2&&y<=4;
        assert.equal(m[y0+y][x0+x],edge||core);
      }
    };
    finder(0,0);finder(n-7,0);finder(0,n-7);
    for(let i=8;i<n-8;i++){assert.equal(m[6][i],i%2===0);assert.equal(m[i][6],i%2===0);}
    assert.equal(m[n-8][8],true,'the fixed dark module');
    assert.deepEqual(qrMatrix(text),m,'the same text always gives the same code');
  }
});
