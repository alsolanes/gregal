// Parse explicit commands only. An ordinary question about current affairs
// should still go to the assistant. Creating a subscription is a separate
// action that the person confirms after seeing the sources and interval.
export function newsIntent(text){
  text=String(text||'').trim();
  if(!text||text.length>210||/[\r\n]/.test(text))return null;
  let m=text.match(/^\/(?:not[ií]cies|news)(?:\s+(.+))?$/iu);
  if(m)return m[1]?.trim()||'';
  // Match a deliberate subscription request in Catalan or English.
  const ca=/^(?:(?:si us plau,?\s+)?(?:crea(?:'m|’m)?|afegeix(?:-me)?|obre|vull)\s+(?:(?:una?|la)\s+)?(?:nov[ao]\s+)?(?:secci[oó]|canal|apartat)\s+de\s+not[ií]cies|(?:segueix|vull seguir)\s+(?:les\s+)?not[ií]cies)\s+(?:(?:de|del|dels|sobre|per(?: a)?)\s+|d['’]\s*)(.{1,100})$/iu;
  const en=/^(?:(?:create|add|open)\s+(?:a\s+)?(?:new\s+)?news\s+section|follow\s+(?:the\s+)?news)\s+(?:on|about|for)\s+(.{1,100})$/iu;
  m=text.match(ca)||text.match(en);
  if(!m)return null;
  return m[1].replace(/[.?!]+$/,'').replace(/^[«“"]|[»”"]$/gu,'').trim();
}

export function shownStories(desk,id,query='',unread=false) {
  const match=s=>String(s||'').normalize('NFD').replace(/\p{M}/gu,'').toLowerCase();
  const part=match(query.trim());
  const sections=desk.sections||[];
  const items=id==='saved'?(desk.saved||[]).map(a=>({...a,topic:sections.find(s=>s.articles?.some(b=>b.id===a.id))})):
    sections.filter(s=>id==='front'||s.id===id).flatMap(topic=>(topic.articles||[]).map(a=>({...a,topic})));
  const seen=new Set();
  // Give each followed section a place above the fold, then order by date.
  const result=items.filter(a=>{
    if((unread&&a.read)||seen.has(a.id)||!match([a.title,a.source,a.description,a.topic?.term].join(' ')).includes(part))return false;
    seen.add(a.id);return true;
  });
  if(id!=='front')return result;
  const featured=new Set(),first=[],rest=[];
  for(const a of result) {
    if(!featured.has(a.topic.id)){featured.add(a.topic.id);first.push(a)}
    else rest.push(a);
  }
  return [...first,...rest.sort((a,b)=>Date.parse(b.published)-Date.parse(a.published))];
}

export function articleLink(raw){
  try{
    if(typeof raw!=='string'||raw.length>4096||/[\u0000-\u001f\u007f]/.test(raw))return '';
    if(!/^https?:\/\/[^\\\s]+$/i.test(raw))return '';
    const u=new URL(raw);
    if(u.port||u.username||u.password||!/^(?:[a-z0-9][a-z0-9-]*\.)+[a-z][a-z0-9-]*$/i.test(u.hostname)||/\.(local|lan|localhost)$|^\d+\.\d+\.\d+\.\d+$/i.test(u.hostname))return '';
    return u.href;
  }catch{return ''}
}

export function thumbnail(raw){
  const href=articleLink(raw);
  if(!href)return '';
  const u=new URL(href);
  return u.protocol==='https:'&&(
    (u.hostname==='www.bing.com'&&u.pathname==='/th'&&u.searchParams.get('id')?.startsWith('ONUT.'))||
    (/^static[1-3]?\.ara\.cat$/.test(u.hostname)&&u.pathname.startsWith('/clip/')))?href:'';
}

// Press reviews contain only dated, attributed links. Treat every title,
// topic and publisher as plain text, including Markdown punctuation.
const plain=v=>String(v||'').replace(/[\p{Cc}\p{Cf}]/gu,' ').replace(/\s+/g,' ').trim();
const literal=v=>plain(v).replace(/[\\`*_{}\[\]()<>#+~!=|^&$]/g,'\\$&');
export function pressReview(title,items,locale='ca-ES',at=new Date()){
  const en=locale.startsWith('en');
  const label=plain(title).slice(0,160);
  const links=new Set();
  const stories=[];
  const fmt=new Intl.DateTimeFormat(locale,{year:'numeric',month:'short',day:'numeric',hour:'2-digit',minute:'2-digit'});
  for(const a of items){
    const href=articleLink(a.url),when=new Date(a.published);
    if(!href||links.has(href)||!a.published||!Number.isFinite(when.getTime())||!plain(a.title)||!plain(a.source))continue;
    links.add(href);
    const link=href.replace(/[()\[\]<>\x60]/g,m=>'%'+m.charCodeAt(0).toString(16).toUpperCase());
    const meta='['+literal(a.source)+']('+link+')  ·  '+fmt.format(when);
    stories.push('## '+literal(a.title)+'\n\n'+meta);
    if(stories.length===32)break;
  }
  if(!stories.length||!label)return null;
  const count=stories.length+(en?(stories.length===1?' headline':' headlines'):(stories.length===1?' titular':' titulars'));
  const line=(en?'Press review':'Recull de premsa')+'  ·  '+fmt.format(at)+'  ·  '+count;
  return {kind:'doc',title:label,md:['# '+literal(label),'*'+line+'*',...stories].join('\n\n')};
}
