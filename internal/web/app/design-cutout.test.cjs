const test=require('node:test');
const assert=require('node:assert/strict');
test('cutout keeps enclosed white and supports precise selections',async()=>{
  const {eraseBackground}=await import('./design-cutout.js');
  const pixels=new Uint8ClampedArray(100).fill(255);
  for(const i of [6,7,8,11,13,16,17,18])pixels.fill(0,i*4,i*4+3);
  const {result,removed}=eraseBackground(pixels,5,5,48);
  assert.equal(removed,16);
  assert.equal(result[3],0);
  assert.equal(result[51],255);
  assert.equal(result[27],255);
  assert.equal(pixels[3],255);
  assert.equal(eraseBackground(pixels,5,5,48,[0,12]).remaining,8);
  assert.equal(eraseBackground(pixels,5,5,48,[6]).remaining,17);
});
