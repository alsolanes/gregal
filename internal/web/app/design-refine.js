// Refine layout independently from the copy and the generated bitmap. A
// locked property is enforced locally even if the second model ignores it.
export function refineDialog(t,card,provider,apply){
  const dialog=document.createElement('dialog');
  dialog.className='design-copy design-refine';
  const heading=t('Afina la plantilla','Refine template');
  dialog.setAttribute('aria-label',heading);
  dialog.innerHTML=`<div class="dc-top"><strong>${heading}</strong><button data-close aria-label="${t('Tanca','Close')}">×</button></div>
    <div class="dc-fields">
      <label>${t('Què vols canviar?','What should change?')}
        <textarea maxlength="500" rows="3" placeholder="${t('Títol en serif a baix a la dreta i un filet grana sota la data.','Serif title in the bottom right and a burgundy rule below the date.')}"></textarea>
      </label>
      <div class="dr-hints"></div>
      <fieldset><legend>${t('Mantén','Keep')}</legend>
        ${[['position',t('Posicions','Positions')],['font',t('Tipografia','Typography')],['colors',t('Colors','Colors')]].map(([k,s])=>
          `<label><input type="checkbox" value="${k}"> ${s}</label>`).join('')}
      </fieldset>
      <p>${t('La IA rep el text, l’encàrrec i les posicions. La foto es queda al dispositiu. Conserves el contingut i pots recuperar la proposta anterior.',
        'AI receives the copy, brief and positions. Photos stay on this device. Your content is kept and you can go back to the previous design.')}</p>
      <p data-provider></p>
    </div>
    <div class="dc-foot"><span></span><button data-apply disabled>${t('Proposa canvis','Suggest changes')} →</button></div>`;
  const $=s=>dialog.querySelector(s);
  const input=$('textarea'),go=$('[data-apply]');
  const choices=[...dialog.querySelectorAll('input')];
  $('fieldset').hidden=!card.directed;
  $('[data-provider]').textContent=provider;
  const sync=()=>{go.disabled=!input.value.trim()||choices.every(el=>el.checked);};
  input.oninput=sync;
  for(const item of choices)item.onchange=sync;
  for(const pair of [
    ['Títol amb més pes','Bolder headline'],
    ['Més espai en blanc','More white space'],
    ['Paleta més càlida','Warmer palette'],
    ['Composició asimètrica','Asymmetric layout'],
  ]){
    const button=document.createElement('button');
    button.textContent=t(...pair);
    button.onclick=()=>{
      input.value=(input.value.trim()?input.value.trim()+'. ':'')+button.textContent;
      input.value=input.value.slice(0,input.maxLength);
      sync();input.focus();
    };
    $('.dr-hints').append(button);
  }
  go.onclick=()=>{
    const keep=Object.fromEntries(choices.map(el=>[el.value,el.checked]));
    dialog.close();
    apply({note:input.value.trim(),keep});
  };
  dialog.onkeydown=e=>{
    e.stopPropagation();
    if(e.key==='Enter'&&(e.ctrlKey||e.metaKey)&&!e.isComposing)go.click();
  };
  $('[data-close]').onclick=()=>dialog.close();
  dialog.onclose=()=>dialog.remove();
  document.body.append(dialog);dialog.showModal();input.focus();
}
