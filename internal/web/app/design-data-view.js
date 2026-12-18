import { parseRows, series, DATA_LIMITS } from './design-data.js';

// Asks for the rows and what to draw from them. Resolves to {kind, rows}, or
// null when the person cancels. Nothing is added to the page from here.
export function askData(t){
  return new Promise(resolve=>{
    const d=document.createElement('dialog');
    d.className='ask-dialog ds-data';
    const kinds=[['table',t('Taula','Table')],['bars',t('Gràfic de barres','Bar chart')],['pie',t('Gràfic circular','Pie chart')]];
    d.innerHTML=`<form class="ask-form" method="dialog">
      <label>${t('Què vols afegir?','What do you want to add?')}
        <select name="kind">${kinds.map(([id,name])=>`<option value="${id}">${name}</option>`).join('')}</select></label>
      <label>${t('Dades: una fila per línia','Data: one row per line')}
        <textarea name="rows" rows="7" spellcheck="false" placeholder="${t('Gener, 12&#10;Febrer, 18&#10;Març, 9','January, 12&#10;February, 18&#10;March, 9')}"></textarea></label>
      <small>${t(`Separa les columnes amb comes, punt i coma o enganxant des d’un full de càlcul. Fins a ${DATA_LIMITS.rows} files i ${DATA_LIMITS.cols} columnes.`,`Separate columns with commas, semicolons or by pasting from a spreadsheet. Up to ${DATA_LIMITS.rows} rows and ${DATA_LIMITS.cols} columns.`)}</small>
      <small data-problem role="alert" hidden></small>
      <div class="ask-actions"><button type="button" class="ghost" value="cancel">${t('Cancel·la','Cancel')}</button><button type="submit" class="ghost">${t('Afegeix','Add')}</button></div>
    </form>`;
    const form=d.querySelector('form'),problem=d.querySelector('[data-problem]');
    const done=value=>{d.close();d.remove();resolve(value);};
    d.querySelector('[value=cancel]').onclick=()=>done(null);
    d.addEventListener('cancel',e=>{e.preventDefault();done(null);});
    // Keys typed here belong to this dialog, not to the editor underneath.
    d.addEventListener('keydown',e=>e.stopPropagation());
    form.addEventListener('submit',e=>{
      e.preventDefault();
      const kind=form.elements.kind.value,rows=parseRows(form.elements.rows.value);
      const enough=kind==='table'?rows.length>0:series(rows).filter(i=>kind!=='pie'||i.value>0).length>=(kind==='pie'?2:1);
      if(!enough){
        problem.hidden=false;
        problem.textContent=kind==='table'?t('Escriu almenys una fila.','Write at least one row.'):
          kind==='pie'?t('Calen almenys dues files amb un número més gran que zero.','At least two rows with a number above zero are needed.'):
          t('Cal almenys una fila amb un número.','At least one row with a number is needed.');
        return;
      }
      done({kind,rows});
    });
    document.body.append(d);
    d.showModal();
    form.elements.rows.focus();
  });
}
