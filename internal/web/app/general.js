import { salutacio } from './i18n.js';

// General és una presentació del mateix xat. El compositor, les sessions,
// les eines, les aprovacions i Atura els controla el client habitual.
if (document.documentElement.classList.contains('general-web')) {
  const field = document.getElementById('in');
  const t = (ca,en) => document.documentElement.lang === 'en' ? en : ca;
  const selector = document.createElement('select');
  selector.id = 'gc-mode';
  selector.innerHTML = '<option value="/">General</option><option value="/codi/">Codi</option><option value="/vents/">Vents</option><option value="docs">Gregal Docs</option><option value="design">Estudi gràfic</option>';
  selector.onchange = () => {
    const dest = selector.value;
    selector.value = '/';
    if (dest === 'design') { window.gregalDesign(); return; }
    if (dest === 'docs') { window.gregalDocs.home(); return; }
    location.assign(dest);
  };
  document.getElementById('menu').after(selector);
  const intro = document.createElement('section');
  intro.className = 'gc-intro';
  intro.innerHTML = `<div class="gc-breeze" aria-hidden="true"><svg viewBox="0 0 760 145" fill="none">
            <defs><linearGradient id="gc-spectrum"><stop stop-color="#35bdcc" stop-opacity="0"/><stop offset=".25" stop-color="#39b8bc"/><stop offset=".57" stop-color="#8c86fa"/><stop offset=".78" stop-color="#dd91c8"/><stop offset="1" stop-color="#dd91c8" stop-opacity="0"/></linearGradient></defs>
            <g stroke="url(#gc-spectrum)" stroke-width=".85">${Array.from({length:26},(_,i)=>'<path d="M0 80 C215 '+(185-i*4)+' 270 '+(-95+i*7)+' 404 '+(65+i*1.6)+' S590 '+(18+i*6)+' 760 52"/>').join('')}</g>
          </svg><img src="/app/ventet.svg" alt=""></div>
          <div role="heading" aria-level="1" class="gc-greeting"></div><div class="gc-lead"></div>`;
  document.getElementById('hero').append(intro);
  const suggestions = document.createElement('div');
  suggestions.className = 'gc-suggestions';
  document.getElementById('composer').append(suggestions);

  function labels() {
    selector.ariaLabel = t('Mode de Gregal','Gregal mode');
    selector.options[1].text = t('Codi','Code');
    selector.options[2].text = t('Vents','Winds');
    selector.options[4].text = t('Estudi gràfic','Design studio');
    const hour = new Date().getHours();
    intro.querySelector('.gc-greeting').textContent = t(salutacio(hour), hour < 6 ? 'Good night' : hour < 13 ? 'Good morning' : hour < 20 ? 'Good afternoon' : 'Good evening');
    intro.querySelector('.gc-lead').textContent = t('Què vols descobrir?', 'What would you like to discover?');
    suggestions.replaceChildren();
    for (const [label, draft] of [
      [t('Investiga','Research'), t('Busca fonts recents i compara ','Find recent sources and compare ')],
      [t('Aprèn','Learn'), t('Explica’m amb un exemple ','Explain with an example ')],
      [t('Escriu','Write'),t('Ajuda’m a escriure ','Help me write ')],
      [t('Planifica','Plan'),t('Prepara un itinerari per ','Plan a trip to ')]
    ]) {
      const b = document.createElement('button');
      b.textContent = label;
      b.onclick = () => { field.value += (field.value ? '\n' : '')+draft; field.dispatchEvent(new Event("input",{bubbles:true})); field.focus(); };
      suggestions.append(b);
    }
    const studio = document.createElement('button');
    studio.textContent = t('Estudi gràfic','Design studio');
    studio.onclick = () => window.gregalDesign();
    suggestions.append(studio);
  }
  document.addEventListener('gregal:idioma',labels);
  labels();
}
