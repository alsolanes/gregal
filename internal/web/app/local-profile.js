// Public, keyless connection handoff between computers. Import is a draft,
// never a connection. The server independently checks the URL and catalogue.
const format='gregal-local-v1';
const keys=['format','service','url','model','image_model'];
const services=['halogen','ollama','llamacpp','lmstudio','local'];
const size=s=>new TextEncoder().encode(s).length;
const safeID=s=>typeof s==='string'&&s.trim()===s&&size(s)<=256&&!/[\u0000-\u001f\u007f-\u009f\u202a-\u202e\u2066-\u2069\ufffd\ud800-\udfff]/u.test(s);

export function profileAddress(raw){
  if(typeof raw!=='string'||raw.length>300||!/^https?:\/\/[\w.:\[\]-]+(?:\/v1)?\/?$/i.test(raw))return '';
  try{
    const u=new URL(raw);
    const h=u.hostname.toLowerCase();
    const host=raw.split('/')[2].toLowerCase();
    if(u.port==='0'||host.endsWith(':')||(!host.startsWith('[')&&host.split(':')[0]!==h))return '';
    const known=h==='localhost'||h==='[::1]'||/^\[f[cd][0-9a-f]{2}:/.test(h)||
      /^(?:127\.\d+|10\.\d+|172\.(?:1[6-9]|2\d|3[01])|192\.168)\.\d+\.\d+$/.test(h);
    return known?u.origin+'/v1':'';
  }catch{return '';}
}

export function readLocalProfile(raw){
  if(typeof raw!=='string'||raw.length>4096||size(raw)>4096)throw Error('profile');
  const obj=JSON.parse(raw);
  if(!obj||obj.format!==format||Object.keys(obj).some(k=>!keys.includes(k)))throw Error('profile');
  // This format is a flat object of strings. JSON.parse drops repeated
  // members, so check the number of quoted strings before accepting it.
  if((raw.match(/"(?:\\.|[^"\\])*"/g)||[]).length!==2*Object.keys(obj).length)throw Error('profile');
  const {service,model,image_model=''}=obj;
  const url=profileAddress(obj.url);
  if(!url||!services.includes(service)||!model||!safeID(model)||!safeID(image_model))throw Error('profile');
  return {format,service,url,model,image_model};
}

export function exportLocalProfile({service,url,model,image_model}){
  // Never serialize the provider object, credential indicators, agent options,
  // user identity, directory names, chat history or unselected models.
  const data=readLocalProfile(JSON.stringify({format,service,url,model,image_model}));
  const raw=JSON.stringify(data,null,2)+'\n';
  if(size(raw)>4096)throw Error('profile');
  return new Blob([raw],{type:'application/json'});
}
