// The Studio's keyboard and mouse shortcuts, in one place people can open.
export function shortcutList(t,mac=false){
  const cmd=mac?'⌘':'Ctrl',alt=mac?'⌥':'Alt';
  return [
    [t('Afegir','Add'),[
      ['T',t('Text','Text')],['R',t('Rectangle','Rectangle')],['C',t('Cercle','Circle')],['L',t('Línia','Line')],
    ]],
    [t('Seleccionar i moure','Select and move'),[
      [t('Maj + clic','Shift + click'),t('Afegeix o treu de la selecció','Add to or remove from the selection')],
      [`${cmd} + A`,t('Selecciona-ho tot','Select everything')],
      [t('Fletxes','Arrow keys'),t('Mou 1 px; amb Maj, 10 px','Move 1 px; with Shift, 10 px')],
      [t(`${alt} + arrossega`,`${alt} + drag`),t('Emporta’t una còpia','Drag a copy away')],
      [t(`${cmd} mentre arrossegues`,`${cmd} while dragging`),t('Sense imant','No snapping')],
      [t('Maj mentre gires','Shift while rotating'),t('Gira de 15 en 15 graus','Rotate in 15-degree steps')],
      ['Esc',t('Deixa la selecció','Clear the selection')],
    ]],
    [t('Editar','Edit'),[
      [`${cmd} + Z · ${cmd} + Y`,t('Desfés i refés','Undo and redo')],
      [`${cmd} + C · ${cmd} + V`,t('Copia i enganxa','Copy and paste')],
      [`${cmd} + D`,t('Duplica','Duplicate')],
      [`${cmd} + ${alt} + C · ${cmd} + ${alt} + V`,t('Copia i enganxa l’estil','Copy and paste the style')],
      [`${cmd} + G · ${cmd} + ${t('Maj','Shift')} + G`,t('Agrupa i desagrupa','Group and ungroup')],
      [`${cmd} + ] · ${cmd} + [`,t('Puja o baixa una capa','Bring forward or send backward')],
      [`${cmd} + B · ${cmd} + I`,t('Negreta i cursiva','Bold and italic')],
      [t('Retorn','Enter'),t('Edita el text seleccionat','Edit the selected text')],
      [t('Supr','Delete'),t('Esborra','Delete')],
    ]],
    [t('Document','Document'),[
      [`${cmd} + S`,t('Desa','Save')],[`${cmd} + P`,t('PDF per imprimir','Print PDF')],
      [`${cmd} + + · ${cmd} + - · ${cmd} + 0`,t('Apropa, allunya i ajusta','Zoom in, zoom out and fit')],
      [t('Re Pàg · Av Pàg','Page Up · Page Down'),t('Pàgina anterior i següent','Previous and next page')],
      ['?',t('Aquesta llista','This list')],
    ]],
  ];
}
const esc=s=>s.replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'})[c]);
export function showShortcuts(t){
  const d=document.createElement('dialog');
  d.className='ask-dialog ds-help';
  d.setAttribute('aria-label',t('Dreceres de l’Estudi','Studio shortcuts'));
  d.innerHTML=`<div class="ask-form"><strong>${t('Dreceres de l’Estudi','Studio shortcuts')}</strong>
    <div class="ds-help-list">${shortcutList(t,/Mac|iPhone|iPad/.test(navigator.platform)).map(([title,rows])=>
      `<section><h3>${esc(title)}</h3><dl>${rows.map(([keys,what])=>`<dt>${esc(keys)}</dt><dd>${esc(what)}</dd>`).join('')}</dl></section>`).join('')}</div>
    <div class="ask-actions"><button type="button" class="ghost">${t('Tanca','Close')}</button></div></div>`;
  const done=()=>{d.close();d.remove();};
  d.querySelector('button').onclick=done;
  d.addEventListener('cancel',e=>{e.preventDefault();done();});
  d.addEventListener('keydown',e=>e.stopPropagation());
  d.addEventListener('click',e=>{if(e.target===d)done();});
  document.body.append(d);
  d.showModal();
}
