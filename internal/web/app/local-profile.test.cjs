const assert=require('node:assert/strict');
const test=require('node:test');
const profile=import('./local-profile.js');
const valid={format:'gregal-local-v1',service:'halogen',url:'http://192.168.10.2:8731/v1',model:'local/halogen-v1',image_model:'flux2-klein-4b'};

test('connection file contains only the endpoint, protocol and selected models',async()=>{
  const {exportLocalProfile,readLocalProfile}=await profile;
  const raw=await exportLocalProfile({...valid,api_key:'secret',token:'secret',history:'secret',key:'secret'}).text();
  assert.ok(!raw.includes('secret'));
  assert.deepEqual(readLocalProfile(raw),valid);
  for(const item of [{url:'http://public.example'},{url:'http://127.0.0.1:8080/v1?key=x'},
    {url:'https://localhost@evil.example/v1'},{url:'http://10.2.3.4.example.org:8811/v1'},
    {url:'http://localhost:9000/private'},{url:'http://[::]/v1'},{url:'http://169.254.169.254/v1'},
    {model:'\n'},{service:'deepseek'},{key:'new'},{format:'v2'},{model:'x'.repeat(257)}]){
    assert.throws(()=>readLocalProfile(JSON.stringify({...valid,...item})));
  }
});

test('connection file normalizes ordinary LAN endpoints',async()=>{
  const {profileAddress}=await profile;
  for(const u of ['http://127.0.0.1:8731','https://[::1]','http://[fd01::13]:1234','http://localhost:8080','http://10.1.1.14','http://172.26.9.4:7009']){
    assert.equal(profileAddress(u),u+'/v1');
    assert.equal(profileAddress(u+'/v1/'),u+'/v1');
  }
});
test('desktop and CLI both reject ambiguous JSON, non-canonical IPv4 addresses and oversized IDs',async()=>{
  const {readLocalProfile}=await profile;
  const raw=JSON.stringify(valid);
  for(const payload of ['{"model":"other",'+raw.slice(1),raw.replace('192.168.10.2','127.1'),raw.replace(':8731',':0'),raw.replace(valid.model,'è'.repeat(129)),raw.replace(valid.model,'\\uD800')]){
    assert.throws(()=>readLocalProfile(payload));
  }
  assert.equal(readLocalProfile(JSON.stringify({...valid,model:'n"m'})).model,'n"m');
});
