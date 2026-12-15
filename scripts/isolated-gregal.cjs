// Shared browser-test fixture. Start the actual binary, make the configuration
// through the public CLI and keep all files and network traffic on loopback.
'use strict';
const fs=require('node:fs');
const http=require('node:http');
const os=require('node:os');
const path=require('node:path');
const cp=require('node:child_process');
const {once}=require('node:events');
const {promisify}=require('node:util');
const {setTimeout:delay}=require('node:timers/promises');
const host='127.0.0.1';

async function waitFor(test,why,ms=12000){
  const cutoff=Date.now()+ms;
  while(Date.now()<cutoff){
    if(await test())return;
    await delay(50);
  }
  throw Error('Timed out waiting for '+why);
}

async function startGregal(executable,{chat,models=['local-default','local-writer','local-review'],language='ca',setup=true,contextWindow=32768,init}={}){
  if(!executable)throw Error('Pass the path to a built Gregal backend.');
  const binary=fs.realpathSync(executable);
  const base=fs.realpathSync(os.tmpdir());
  const home=fs.mkdtempSync(path.join(base,'gregal-fixture-'));
  const config=path.join(home,'local.yaml');
  const cwd=path.join(home,'Tramuntana');
  const env={...process.env};
  for(const key of Object.keys(env))if(/API_KEY$|_TOKEN$|^GREGAL_|^GIT_|_PROXY$/i.test(key))delete env[key];
  Object.assign(env,{HOME:home,USERPROFILE:home,XDG_CONFIG_HOME:path.join(home,'.config'),APPDATA:path.join(home,'Roaming'),LOCALAPPDATA:path.join(home,'Local'),GREGAL_DATA_DIR:path.join(home,'data')});
  const options={env,cwd,windowsHide:true};
  const calls=[],faults=[];
  const local=http.createServer(async(req,res)=>{
    const send=(status,body)=>{if(!res.destroyed)res.writeHead(status,{'Content-Type':'application/json'}).end(JSON.stringify(body))};
    try{
      if(req.headers.authorization||req.headers['x-api-key'])throw Error('Unexpected credentials');
      if(req.method==='GET'&&req.url==='/v1/models')return send(200,{data:[...models.map(id=>({id,type:'chat',context_length:contextWindow})),{id:'flux2-klein-4b',type:'image'}]});
      if(req.method!=='POST'||req.url!=='/v1/chat/completions'||!chat)throw Error('Unexpected '+req.method+' '+req.url);
      const parts=[];
      for await(const part of req)parts.push(part);
      const request=JSON.parse(Buffer.concat(parts));
      calls.push(request);
      const reply=await chat(request,calls,res);
      if(!reply)return;
      const message={role:'assistant',...(typeof reply==='string'?{content:reply}:reply)};
      send(200,{choices:[{index:0,message,finish_reason:message.tool_calls?'tool_calls':'stop'}],usage:{prompt_tokens:120,completion_tokens:32,total_tokens:152}});
    }catch(e){faults.push(e);send(400,{error:{message:String(e)}})}
  });
  let child,out='',origin='';
  const stop=async()=>{
    if(!child)return;
    const c=child;
    if(c.exitCode===null&&c.signalCode===null){
      const ended=once(c,'exit');
      c.stdin.end();
      const timer=setTimeout(()=>c.kill(),5000);
      try{await ended}finally{clearTimeout(timer)}
    }
    child=null;
  };
  const dispose=async()=>{
    await stop();
    local.closeAllConnections();
    local.close();
    if(path.dirname(home)!==base||!path.basename(home).startsWith('gregal-fixture-'))throw Error('Bad profile path');
    fs.rmSync(home,{recursive:true,force:true,maxRetries:5,retryDelay:120});
  };
  const start=async()=>{
    if(child)throw Error('Server still active');
    const socket=require('node:net').createServer().listen(0,host);
    await once(socket,'listening');
    const port=socket.address().port;
    socket.close();
    await once(socket,'close');
    origin=`http://${host}:${port}`;
    child=cp.spawn(binary,['--config',config,'--serve','--lifeline','--port',String(port)],options);
    child.on('error',e=>faults.push(e));
    const log=c=>{out=(out+c).slice(-2000)};
    child.stdout.on('data',log);child.stderr.on('data',log);
    await waitFor(async()=>{
      if(child.exitCode!==null||faults.length)throw faults[0]||Error(out);
      try{return (await fetch(origin+'/codi/',{signal:AbortSignal.timeout(900)})).ok}catch{return false}
    },'the test server');
  };
  try{
    fs.mkdirSync(cwd);
    local.listen(0,host);
    await once(local,'listening');
    const url=`http://${host}:${local.address().port}/v1`;
    const cli=(...args)=>promisify(cp.execFile)(binary,[...args,'--config',config],options);
    if(init)await init({home,cwd,config,cli,options,url});
    if(setup)await cli('config','local','--url',url,'--lang',language,'--model',models[0]);
    await start();
    return {get origin(){return origin},home,cwd,config,env,calls,faults,stop,start,dispose,url,cli};
  }catch(e){await dispose();throw e}
}
module.exports={startGregal,waitFor};
