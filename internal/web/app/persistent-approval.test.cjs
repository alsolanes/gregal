const assert=require('node:assert/strict');
const test=require('node:test');
const moduleReady=import('./persistent-approval.js');
test('each mutation explains its exact operation or shows the complete raw request',async()=>{
  const {approvalOutline}=await moduleReady;
  const parse=(tool,data)=>approvalOutline(tool,JSON.stringify({path:'quotes.go',...data}));
  const block={old_string:'sum = sum + 1;',new_string:'sum++;'};
  assert.equal(parse('edit',block).action,'edit');
  assert.equal(parse('edit',{...block,replace_all:true}).action,'all');
  assert.equal(parse('write',{content:''}).action,'write');
  assert.equal(parse('write',{content:'ok',append:true}).action,'append');
  assert.equal(parse('write',{content:'ok',append:'no'}),null);
  assert.equal(parse('edit',{...block,hidden:'other'}),null);
  assert.deepEqual(parse('patch',{edits:[{old:'old',new:'new'},{after_line:2,new:'added'}]}).blocks,[{old:'old',body:'new'},{after:2,body:'added'}]);
  assert.equal(parse('patch',{edits:[{old:'old',new:'new',after_line:1}]}),null);
  assert.equal(approvalOutline('bash','{"command":"go test ./...","timeout":50}').timeout,50);
  assert.equal(approvalOutline('bash','{"command":"go test ./...","unknown":true}'),null);
  assert.equal(approvalOutline('edit','{'),null);
});
test('direction overrides and embedded controls stay visible in the displayed command',async()=>{
  const {showApproval}=await moduleReady;
  const tag=(name,cls,value)=>({name,cls,value,children:[],append(...items){this.children.push(...items)}});
  const host=tag('div');
  showApproval(host,'bash',JSON.stringify({command:'go test \u202e./...\u0000'}),ca=>ca,tag);
  const preview=JSON.stringify(host);
  assert.ok(preview.includes('u202e')&&preview.includes('u0000')&&!preview.includes('\u202e'));
});
