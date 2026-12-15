const safeText=s=>s.replace(/[\u0000-\u0008\u000b-\u001f\u007f-\u009f\u200b-\u200f\u202a-\u202e\u2066-\u2069\ufeff]/gu,
  x=>'\\u'+x.codePointAt(0).toString(16).padStart(4,'0'));
const object=v=>!!v&&typeof v==='object'&&!Array.isArray(v);
const keys=(v,...allowed)=>object(v)&&Object.keys(v).every(k=>allowed.includes(k));
const text=s=>typeof s==='string';

// Render the proposed operations themselves. The worker may edit by a
// matching block or line number, so never guess the surrounding file.
 export function approvalOutline(tool,args){
  let a;
  try{a=JSON.parse(args)}catch{return null}
  if(!object(a))return null;
  if(tool==='bash'&&keys(a,'command','timeout')&&text(a.command)){
    return {action:'shell',blocks:[{body:a.command}],timeout:a.timeout};
  }
  if(!text(a.path)||!a.path.trim())return null;
  if(tool==='write'&&keys(a,'path','content','append')&&text(a.content)&&(!('append' in a)||typeof a.append==='boolean')){
    return {action:a.append?'append':'write',path:a.path,blocks:[{body:a.content}]};
  }
  if(tool==='edit'&&keys(a,'path','old_string','new_string','replace_all')&&text(a.old_string)&&text(a.new_string)&&(!('replace_all' in a)||typeof a.replace_all==='boolean')){
    return {action:a.replace_all?'all':'edit',path:a.path,blocks:[{old:a.old_string,body:a.new_string}]};
  }
  if(tool==='patch'&&keys(a,'path','edits')&&Array.isArray(a.edits)&&a.edits.length&&a.edits.length<=128){
    const blocks=[];
    for(const edit of a.edits){
      if(!keys(edit,'old','new','after_line')||!text(edit.new))return null;
      if(Number.isSafeInteger(edit.after_line)&&edit.after_line>0&&!edit.old)blocks.push({after:edit.after_line,body:edit.new});
      else if(text(edit.old)&&!edit.after_line)blocks.push({old:edit.old,body:edit.new});
      else return null;
    }
    return {action:'patch',path:a.path,blocks};
  }
  return null;
}

 export function showApproval(host,tool,args,t,tag){
  const outline=approvalOutline(tool,args);
  const raw=tag('pre','pr-raw',safeText(args));
  raw.tabIndex=0;
  if(!outline){host.append(raw);return}
  const actions={
    shell:t('Executa a la terminal','Run in the shell'),
    append:t('Afegeix al final','Append to the end'),
    write:t('Escriu el fitxer sencer','Write the whole file'),
    edit:t('Substitueix un bloc','Replace a block'),
    all:t('Substitueix totes les coincidències','Replace all matches'),
    patch:t('Aplica els canvis en ordre','Apply changes in order')
  };
  const proposal=tag('div','pr-proposal');
  const label=tag('div','pr-change-name',actions[outline.action]);
  if(outline.path)label.append(tag('code','',safeText(outline.path)));
  if(outline.timeout!=null)label.append(tag('code','','timeout '+safeText(JSON.stringify(outline.timeout))));
  proposal.append(label);
  if(outline.action==='write')proposal.append(tag('p','pr-muted',t('Si ja existeix, se’n substituirà tot el contingut.', 'If the file exists, its entire contents will be replaced.')));
  const content=tag('div','pr-changes');
  content.tabIndex=0;
  const block=(s,cls,lead)=>{
    const row=tag('div','pr-hunk '+cls);
    row.append(tag('span','',lead),tag('code','',s?safeText(s):t('(buit)','(empty)')));
    content.append(row);
  };
  for(const entry of outline.blocks){
    if(entry.after)content.append(tag('div','pr-line',t('Després de la línia ','After line ')+entry.after));
    if(entry.old!=null)block(entry.old,'minus',t('Abans','Before'));
    if(outline.action==='shell')block(entry.body,'shell','$');
    else if(entry.old!=null)block(entry.body,'plus',t('Després','After'));
    else block(entry.body,'plus','+');
  }
  proposal.append(content);
  const full=tag('details','pr-raw-toggle');
  full.append(tag('summary','',t('Petició completa','Full request')),raw);
  host.append(proposal,full);
}
