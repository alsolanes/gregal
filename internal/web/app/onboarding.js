// Local discovery and hosted key validation use the admin-only provider API.
// Language changes preserve the draft. No credentials enter the local path.
import { profileAddress, exportLocalProfile, readLocalProfile } from './local-profile.js';
import { idioma, posa as posaIdioma, IDIOMES } from './i18n.js';

const G = () => window.gregal || {};
const api = (url, opts) => (G().api ? G().api(url, opts) : fetch(url, opts));
const L = (ca, en) => (idioma() === 'en' ? en : ca);
const esc = s => String(s == null ? '' : s).replace(/[&<>"']/g, c => ({ '&': '&amp;', '<': '&lt;', '>': '&gt;', '"': '&quot;', "'": '&#39;' }[c]));
const icon = n => (window.gregalIcon && window.gregalIcon(n)) || '';
const LATER = 'gregal_ob_later';
// El nom de l'app (Gregal Jocs té el seu perfil i el seu model).
const app = () => (window.gregalProduct === 'jocs' ? 'Gregal Jocs' : 'Gregal');

// Els que surten al diàleg, en aquest ordre. La resta (Together, Cerebras,
// OpenAI Responses, endpoints propis) viuen a «Models i connexions».
const TRIA = [
  ['openrouter', ['Centenars de models amb una sola clau', 'Hundreds of models with one key'], 'https://openrouter.ai/keys'],
  ['anthropic', ['Els models Claude', 'The Claude models'], 'https://console.anthropic.com/settings/keys'],
  ['openai', ['Els models GPT', 'The GPT models'], 'https://platform.openai.com/api-keys'],
  ['deepseek', ['Models DeepSeek, a bon preu', 'DeepSeek models, low cost'], 'https://platform.deepseek.com/api_keys'],
  ['mistral', ['Models europeus de Mistral AI', 'European models by Mistral AI'], 'https://console.mistral.ai/api-keys'],
  ['groq', ['Respostes molt ràpides', 'Very fast answers'], 'https://console.groq.com/keys'],
  ['zen', ['El pla Go d’opencode.ai', 'The opencode.ai Go plan'], 'https://opencode.ai'],
];

const local = url => {
  try {
    const h = new URL(url).hostname.toLowerCase();
    return h === 'localhost' || h === '::1' || h === '[::1]' || h.startsWith('127.') || h.endsWith('.local') || h.endsWith('.localhost') ||
      h.startsWith('10.') || h.startsWith('192.168.') || /^172\.(1[6-9]|2\d|3[01])\./.test(h) || h === 'host.docker.internal';
  } catch (e) { return false; }
};

// Les frases del proveïdor, en una que es pugui entendre.
function humanErr(raw, label) {
  const m = String(raw || '').trim();
  const l = m.toLowerCase();
  if (/\b40[13]\b|unauthori[sz]ed|forbidden|invalid.*key|api key|incorrect/.test(l))
    return L('El proveïdor no accepta aquesta clau. Comprova que l’has copiada sencera i que el compte té crèdit.',
      'The provider does not accept this key. Check that you copied all of it and that the account has credit.');
  if (/no such host|dns|connection refused|network|unreachable|timeout|deadline|eof/.test(l))
    return L('No s’ha pogut arribar a ' + label + '. Comprova la connexió a internet i torna-ho a provar.',
      'Could not reach ' + label + '. Check your internet connection and try again.');
  if (/admin/.test(l) || /^403/.test(l))
    return L('Només l’administrador d’aquest servidor pot connectar models.', 'Only this server’s administrator can connect models.');
  return m || L('No s’ha pogut connectar.', 'Could not connect.');
}

async function post(body, signal) {
  const r = await api('/api/providers', { method: 'POST', signal, headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) });
  const text = (await r.text()).trim();
  if (!r.ok) {
    const err = new Error(r.status === 403 ? 'admin' : text || 'HTTP ' + r.status);
    err.status = r.status;
    throw err;
  }
  return JSON.parse(text);
}

export const onboarding = {
  info: null,   // { needs, provider, model, label, admin }
  dlg: null,

  // status: què fa servir ara Gregal i si pot respondre. null si no es pot
  // saber (p. ex. un compte que no és administrador no veu els proveïdors).
  async status() {
    try {
      const [rs, rp, rg] = await Promise.all([api('/api/state'), api('/api/providers'), api('/api/plugins').catch(() => null)]);
      if (!rs.ok || !rp.ok) return (this.info = null);
      const st = await rs.json(), d = await rp.json();
      // Només l'administrador pot posar claus (/api/providers és adminWrites);
      // /api/plugins ho diu. Sense resposta, se suposa que sí (un sol usuari).
      let admin = true;
      try { if (rg && rg.ok) admin = (await rg.json()).admin !== false; } catch (e) {}
      const provs = d.providers || [], cat = d.catalog || [];
      const name = st.provider || (d.roles && d.roles.code && d.roles.code.provider) || '';
      const p = provs.find(x => x.name === name);
      const c = cat.find(x => x.name === name);
      const ok = !!p && (p.has_api_key || p.keyless_local || local(p.url));
      this.info = { needs: !ok, admin, provider: name, model: st.model_name || st.model || '', label: (c && c.label) || name, catalog: cat, providers: provs, image: d.roles?.image };
      // Gregal Jocs té el seu perfil i arrenca sense model: si el de Gregal
      // en té un, s'ofereix una vegada copiar-lo (gregal-jocs/server/model_import.go).
      this.info.gregal = null;
      if (!ok && admin && window.gregalProduct === 'jocs') {
        try {
          const ri = await api('/api/jocs/model-import');
          const m = ri.ok ? await ri.json() : null;
          if (m && m.offer) this.info.gregal = { provider: m.provider, model: m.model, label: m.label || m.provider };
        } catch (e) {}
      }
      return this.info;
    } catch (e) { return (this.info = null); }
  },

  async init() {
    const info = await this.status();
    // Qui no ho pot arreglar no ha de veure el diàleg: ho veurà a Preferències.
    if (!info || !info.needs || !info.admin) return;
    let later = false;
    try { later = sessionStorage.getItem(LATER) === '1'; } catch (e) {}
    if (later) return;
    // Mai damunt d'un altre diàleg (el de com es diuen els ajudants, a Vents).
    const prova = (n = 0) => {
      if (document.querySelector('dialog[open], #prefsModal.on') && n < 60) { setTimeout(() => prova(n + 1), 1000); return; }
      this.open();
    };
    prova();
  },

  // open(keep): keep = {prov, key} quan es torna a pintar (canvi d'idioma)
  // sense perdre el que ja havies triat.
  async open(keep) {
    if (this.dlg && this.dlg.open && !keep) return;
    if (!this.info) await this.status();
    const info = this.info || { catalog: [], providers: [] };
    const cat = info.catalog || [];
    const opcions = TRIA.map(([id, desc, keyURL]) => {
      const c = cat.find(x => x.name === id);
      return c ? { id, label: c.label, desc: L(desc[0], desc[1]), keyURL, url: c.url, model: c.default_model } : null;
    }).filter(Boolean);
    const cloud = opcions.find(o => o.id === keep?.cloud) || opcions.find(o => o.id === info.provider) || opcions[0];
    const services = [
      ['halogen', 'Halogen', 'http://127.0.0.1:8731/v1'],
      ...cat.filter(p => p.local).map(p => [p.name, p.label, p.url]),
      ['local', L('Compatible amb OpenAI', 'OpenAI compatible'), ''],
    ];
    const provider=info.providers.find(p=>p.name===info.provider);
    const previous=provider&&!provider.has_api_key&&profileAddress(provider.url);
    const previousService=previous&&(services.find(s=>s[0]===provider.name.replace(/-\d+$/,''))||services.at(-1));
    const service=services.find(p=>p[0]===keep?.service)||previousService||services[0];
    const useLocal=keep?keep.prov==='local':!cloud||!!info.needs||!!previousService;
    let preferred=keep?.preferred||(!keep&&previousService?{model:info.model,image_model:info.image?.provider===provider.name?info.image.model:''}:null);

    const d = this.dlg || document.createElement('dialog');
    d.className = 'ob';
    d.id = 'gregalOnboarding';
    d.setAttribute('aria-labelledby', 'obTitle');
    const canvi = !!(this.info && !this.info.needs);
    const gregal = !canvi && info.gregal;
    const llengua = `<div class="ob-lang" role="group" aria-label="${L('Idioma', 'Language')}">
      ${IDIOMES.map(([v, nom]) => `<button type="button" data-lang="${v}" aria-pressed="${v === idioma()}" class="${v === idioma() ? 'on' : ''}">${esc(nom)}</button>`).join('')}</div>`;
    d.innerHTML = `
      <form class="ob-card" method="dialog" novalidate>
        <div class="ob-banner">
          <div class="ob-brand"><img src="/app/ventet.svg" alt="" width="34" height="34">${esc(app())}</div>
          ${canvi ? '' : llengua}
        </div>
        <header class="ob-head"><div>
          <h2 id="obTitle">${canvi ? L('Canvia de model', 'Switch model') : L('Connecta el primer model', 'Connect your first model')}</h2>
          <p>${L('Tria amb quin model treballaran Codi i els teus vents.', 'Choose the model for Code and your assistants.')}</p>
        </div></header>
        ${gregal ? `<div class="ob-gregal"><b>${esc(gregal.label)} · ${esc(gregal.model)}</b>
          <button type="button" class="ob-primary" id="obGregal">${L('Fes servir el mateix model que Gregal','Use the same model as Gregal')}</button>
          <small>${L('Es copien el proveïdor, el model i la clau a Gregal Jocs.', 'Copies the provider, model and key into Gregal Jocs.')}</small></div>` : ''}
        <fieldset class="ob-grid"><legend>${L('Connexió', 'Connection')}</legend>
          <label class="ob-opt"><input type="radio" name="obProv" value="local" ${useLocal ? 'checked' : ''}>
            <span><b>${L('Servidor propi', 'Your server')}</b><small>${L('Aquest equip o la xarxa local', 'This computer or your network')}</small></span></label>
          <label class="ob-opt"><input type="radio" name="obProv" value="cloud" ${!useLocal ? 'checked' : ''}>
            <span><b>${L('Proveïdor amb clau', 'API provider')}</b><small>DeepSeek, OpenAI, Anthropic…</small></span></label>
        </fieldset>
        <div class="ob-key" hidden>
          <label for="obCloud">${L('Proveïdor i model','Provider and model')}</label>
          <select id="obCloud">${opcions.map(o=>`<option value="${esc(o.id)}" ${cloud===o?'selected':''}>${esc(o.label)} · ${esc(o.model)}</option>`).join('')}</select>
          <label for="obKey" id="obKeyLabel"></label>
          <div class="ob-key-row"><input id="obKey" type="password" autocomplete="off" spellcheck="false">
            <a id="obKeyLink" target="_blank" rel="noopener">${L('Aconsegueix-ne una','Get a key')}${icon('external')}</a></div>
          <p>${L('Provarem la clau només amb el proveïdor seleccionat abans de desar-la.', 'We’ll check your key with the selected provider before saving it.')}</p>
        </div>
        <div class="ob-local" hidden>
          <div class="ob-source">
            <label>${L('Servei', 'Service')}<select id="obService">${services.map(s=>`<option value="${s[0]}" ${service===s?'selected':''}>${esc(s[1])}</option>`).join('')}</select></label>
            <label>${L('Adreça del servidor', 'Server address')}<input type="url" autocomplete="off" spellcheck="false" id="obUrl" placeholder="http://192.168.1.20:8000/v1"></label>
          </div>
          <p class="ob-about">${L('Engega el servei i comprova els models disponibles. No cal clau ni s’envia cap conversa.', 'Start the service and check available models. No key is required and no conversation is sent.')}</p>
          <div class="ob-models" hidden>
            <label>${L('Model de conversa i codi','Chat and code model')}<select id="obModel"></select></label>
            <label hidden>${L('Model d’imatges','Image model')}<select id="obImage"></select></label>
            <div class="ob-transfer">
              <button type="button" id="obProbe" aria-describedby="obProbeHelp">${L('Prova les eines', 'Test tools')}</button>
              <button type="button" id="obCheck">${L('Actualitza la llista', 'Refresh list')}</button>
              <button type="button" id="obExport">${icon('download')}${L('Descarrega la connexió','Download connection')}</button>
            </div>
            <p id="obProbeHelp">${L('La prova opcional simula una eina en dos passos. No accedeix als teus fitxers.', 'This optional two-step test simulates a tool without accessing your files.')}</p>
          </div>
          <div class="ob-transfer ob-first">
            <input id="obProfile" type="file" accept=".json,application/json" hidden>
            <button type="button" id="obImport">${icon('files')}${L('Obre un fitxer de connexió','Open a connection file')}</button>
          </div>
        </div>
        <p class="ob-status" id="obStatus" role="status" aria-live="polite"></p>
        <footer class="ob-foot"><button type="button" class="ob-ghost" id="obLater">${canvi ? L('Cancel·la', 'Cancel') : L('Ara no', 'Not now')}</button>
          <button type="submit" class="ob-primary" id="obGo"></button></footer>
      </form>`;
    if (!d.isConnected) document.body.append(d);
    this.dlg = d;
    const $ = sel => d.querySelector(sel);
    const keyBox = $('.ob-key'), localBox = $('.ob-local'), key = $('#obKey'), go = $('#obGo'), status = $('#obStatus');
    const localService = $('#obService'), address = $('#obUrl'), models = $('.ob-models'), list = $('#obModel'), images = $('#obImage');
    address.value = keep?.address ?? (previous || service[2]);
    const say = (t, bad) => { status.textContent = t || ''; status.classList.toggle('bad', !!bad); };
    const actual = () => d.querySelector('input[name=obProv]:checked')?.value;
    const selected = () => actual() === 'local' ? null : opcions.find(x => x.id === $('#obCloud').value);
    let busy = false;
    const enable = on => {
      busy = !on;
      d.querySelectorAll('button, input, select').forEach(el => { el.disabled = !on; });
      d.setAttribute('aria-busy', String(busy));
    };
    const pinta = () => {
      const o = selected();
      keyBox.hidden = !o;
      $('.ob-first').hidden=!models.hidden;
      $('.ob-about').hidden=!models.hidden;
      localBox.hidden = !!o;
      go.textContent = o ? L('Connecta', 'Connect') : models.hidden ? L('Comprova els models', 'Check models') : L('Fes servir aquests models', 'Use these models');
      if (o) {
        $('#obKeyLabel').textContent = L('Clau d’API de ', 'API key for ') + o.label;
        const desada = info.providers.some(p => p.name === o.id && p.has_api_key);
        key.placeholder = desada ? L('Deixa-ho buit per mantenir la clau', 'Leave empty to keep your key') : L('Enganxa-la aquí', 'Paste your key');
        const a = $('#obKeyLink'); a.href = o.keyURL; a.hidden = !o.keyURL;
      }
      say('');
    };
    d.querySelectorAll('input[name=obProv]').forEach(r => { r.onchange = pinta; });
    $('#obCloud').onchange = () => { key.value = ''; pinta(); };
    localService.onchange = () => {
      preferred=null;
      address.value = services.find(s => s[0] === localService.value)?.[2] || '';
      models.hidden = true; pinta();
      if (!address.value) address.focus();
    };
    address.oninput = () => { preferred=null;models.hidden = true; pinta(); };
    $('#obImport').onclick=()=>$('#obProfile').click();
    $('#obProfile').onchange=async e=>{
      const file=e.target.files?.[0];
      e.target.value='';
      if(!file||busy)return;
      enable(false);
      try{
        if(file.size>4096)throw Error('profile');
        const imported=readLocalProfile(new TextDecoder('utf-8',{fatal:true,ignoreBOM:true}).decode(await file.arrayBuffer()));
        if(!services.some(s=>s[0]===imported.service))throw Error('profile');
        localService.value=imported.service;
        address.value=imported.url;
        preferred=imported;
        models.hidden=true;pinta();
        say(L('Revisa el servidor i comprova que ofereix aquests models · ','Review this server and check that it offers these models · ')+
          [preferred.model,preferred.image_model].filter(Boolean).join(' · '));
      }catch{
        say(L('Tria un fitxer de connexió local de Gregal (.gregal-local.json).',
          'Choose a Gregal local connection file (.gregal-local.json).'),true);
      }finally{enable(true);address.focus();}
    };
    $('#obExport').onclick=()=>{
      try{
        const blob=exportLocalProfile({service:localService.value,url:address.value,model:list.value,image_model:images.value});
        const link=document.createElement('a');
        link.download=localService.value+'.gregal-local.json';
        link.href=URL.createObjectURL(blob);
        link.click();
        setTimeout(()=>URL.revokeObjectURL(link.href),30000);
        say(L('El fitxer conté l’adreça del servidor i els models. Obre’l al primer inici de l’altre equip.',
          'The file contains the server address and models. Open it on first launch on the other computer.'));
      }catch{say(L('No s’ha pogut preparar la connexió. Torna a comprovar els models.','Could not prepare the connection. Check models again.'),true);}
    };
    const probe = $('#obProbe');
    const startLabel = probe.textContent;
    let checking = null;
    list.onchange = () => say('');
    probe.onclick = async () => {
      if (checking) { checking.abort(); return; }
      if (busy || models.hidden || !list.value) return;
      const run = checking = new AbortController();
      enable(false);
      probe.disabled = false;
      probe.textContent = L('Atura la prova', 'Stop test');
      probe.focus();
      say(L('Provant una eina simulada i la resposta del model…', 'Testing a simulated tool and the model’s reply…'));
      try {
        const r = await post({ action:'local_check', name:localService.value, url:address.value.trim(), model:list.value }, run.signal);
        if (run.signal.aborted) return;
        const elapsed = new Intl.NumberFormat(idioma()==='ca'?'ca-ES':'en-GB',{maximumFractionDigits:2}).format(r.elapsed_ms/1000)+' s';
        if (r.model === list.value && r.tool && r.followup && !r.problem) {
          say(L('Ha demanat l’eina i ha fet servir el resultat', 'The model called the tool and used its result')+' · '+elapsed);
        } else {
          const detail = {
            timeout:L('S’ha esgotat el temps de prova.', 'The test timed out.'),
            arguments:L('El model ha triat l’eina però hi ha passat un valor incorrecte.', 'The model chose the tool but supplied the wrong value.'),
            tools:L('El model no ha demanat l’eina esperada.', 'The model did not call the expected tool.'),
            followup:L('El model ha demanat l’eina però no ha retornat el codi correcte.', 'The model called the tool but did not return the correct code.'),
            http:L('El servidor ha rebutjat la prova', 'The server rejected the test')+' (HTTP '+Number(r.http)+').'
          }[r.problem];
          say((detail||L('No s’ha pogut completar la prova.', 'The test could not be completed.'))+' '+
              L('Pots connectar igualment el model per al xat.', 'You can still connect the model for chat.'), true);
        }
      } catch {
        if (!run.signal.aborted) say(L('Comprova la connexió i actualitza la llista de models.', 'Check the connection and refresh the model list.'), true);
      } finally {
        if (run.signal.aborted) say(L('Prova aturada.', 'Test stopped.'));
        checking = null;
        probe.textContent = startLabel;
        if (probe.isConnected) enable(true);
      }
    };
    const selection=()=>({model:list.value,image_model:images.value});
    $('#obCheck').onclick = () => { preferred=selection();models.hidden = true; $('form').requestSubmit(); };
    pinta();
    if (keep?.key) key.value = keep.key;
    d.querySelectorAll('.ob-lang button').forEach(b => {
      b.onclick = async () => {
        if (b.dataset.lang === idioma()) return;
        enable(false);
        try {
          await posaIdioma(b.dataset.lang, G().api);
          if (G().refresh) await G().refresh();
        } catch (err) { say(err.message, true); return; }
        finally { enable(true); }
        this.open({ prov: actual(), key: key.value, cloud: $('#obCloud').value, service: localService.value, address: address.value, preferred:models.hidden?preferred:selection() });
        d.querySelector('.ob-lang button.on')?.focus();
      };
    });

    // L'oferta del model de Gregal surt una sola vegada: «Ara no» la
    // descarta (el servidor ho apunta).
    const later = () => {
      try { sessionStorage.setItem(LATER, '1'); } catch (e) {}
      if (gregal) api('/api/jocs/model-import', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action: 'dismiss' }) }).catch(() => {});
      d.close();
    };
    if (gregal) $('#obGregal').onclick = async () => {
      const b = $('#obGregal');
      b.disabled = true; go.disabled = true;
      say(L('Copiant el model de Gregal…', 'Copying Gregal’s model…'));
      try {
        const r = await api('/api/jocs/model-import', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ action: 'import' }) });
        const j = await r.json().catch(() => ({}));
        if (!r.ok) throw new Error(j.error || 'HTTP ' + r.status);
        try { sessionStorage.removeItem(LATER); } catch (e2) {}
        if (G().refresh) await G().refresh();
        document.dispatchEvent(new CustomEvent('gregal:model-ready', { detail: { provider: j.provider, model: j.model } }));
        await this.status();
        this.fet({ id: j.provider, label: gregal.label, model: j.model });
      } catch (err) {
        say(err.message || L('No s’ha pogut copiar.', 'Could not copy it.'), true);
        b.disabled = false; go.disabled = false;
      }
    };
    $('#obLater').onclick = later;
    d.oncancel = e => { e.preventDefault(); if (checking) checking.abort(); else if (!busy) later(); };
    d.onclose = () => { checking?.abort(); if (this.tornaFocus && this.tornaFocus.isConnected) this.tornaFocus.focus(); };

    const connected = async o => {
      try { sessionStorage.removeItem(LATER); } catch (e) {}
      if (G().refresh) await G().refresh();
      document.dispatchEvent(new CustomEvent('gregal:model-ready', { detail: { provider: o.id, model: o.model } }));
      await this.status();
      d.removeAttribute('aria-busy');
      this.fet(o);
    };
    $('form').onsubmit = async e => {
      e.preventDefault();
      if (busy) return;
      const o = selected();
      let focus;
      enable(false);
      try {
        if (!o) {
          const check = models.hidden;
          const url = address.value.trim();
          if (!url) { focus = address; say(L('Indica l’adreça del servidor.', 'Enter your server address.'), true); return; }
          say(check ? L('Comprovant els models…', 'Looking for models…') : L('Desant la selecció…','Saving your selection…'));
          const result = await post({ action: check ? 'local_models' : 'local_setup', name: localService.value, url,
            ...(!check && selection()) });
          if (!check) {
            await connected({id: result.provider, model: result.model, warning: result.warning, label: localService.selectedOptions[0].textContent});
            return;
          }
          const chatModels = (result.models || []).filter(m => m.kind === 'chat');
          const imageModels = (result.models || []).filter(m => m.kind === 'image');
          if (!chatModels.length) {
            say(L('El servei respon, però no hi ha cap model de conversa. Carrega’n un i torna-ho a provar.',
              'The server is online but has no chat model. Load one and try again.'), true);
            return;
          }
          const option = m => new Option(m.id + (m.window && m.kind==='chat' ? ` · ${Math.round(m.window / 1024)}k` : '') + (m.vision ? L(' · visió', ' · vision') : ''), m.id);
          list.replaceChildren(...chatModels.map(option));
          images.replaceChildren(new Option(L('Mantén la configuració actual','Keep current settings'), ''), ...imageModels.map(option));
          images.closest('label').hidden = !imageModels.length;
          address.value = result.url;
          models.hidden = false; pinta();
          if(preferred){
            if(chatModels.some(m=>m.id===preferred.model))list.value=preferred.model;
            if(imageModels.some(m=>m.id===preferred.image_model))images.value=preferred.image_model;
            if(preferred.model&&preferred.model!==list.value||preferred.image_model&&preferred.image_model!==images.value){
              say(L('Algun model del perfil no està disponible. Revisa la selecció abans de continuar.',
                'Some profile models are unavailable. Review the selection before continuing.'),true);
              focus=list;return;
            }
          }
          say(L('Servei disponible. Codi i Vents faran servir el model de text sense cap proveïdor alternatiu.',
            'Server available. Code and Vents will use this text model with no fallback.'));

          focus = list;
          return;
        }
        const k = key.value.trim();
        const old = info.providers.find(p => p.name === o.id);
        if (old && old.url !== o.url) {
          say(L('Aquest nom ja apunta a una adreça personalitzada. Revisa-la a Models i connexions.',
            'This name already uses a custom address. Review it in Models & connections.'), true);
          return;
        }
        if (!k && !old?.has_api_key) {
          say(L('Enganxa la clau abans de connectar.', 'Paste your key before connecting.'), true);
          focus = key; return;
        }
        say(L('Provant la connexió amb ', 'Testing the connection to ') + o.label + '…');
        if (k) {
          const result = await post({action: 'check_key', name: o.id, key: k});
          if (result.status !== 'available') {
            say(result.status === 'rejected' ? humanErr('401', o.label) :
              L('No s’ha pogut validar la clau. Comprova la connexió i torna-ho a provar.', 'Could not validate this key. Check your connection and try again.'), true);
            focus = key; return;
          }
          await post({action: 'preset_key', name: o.id, key: k});
        } else await post({ action: 'test', name: o.id });
        const {warning} = await post({ action: 'preset', name: o.id });
        await connected({...o, warning});
      } catch (err) {
        const message = err.message || '';
        if (o || err.status === 403) say(humanErr(message, o?.label || app()), true);
        else if (/localhost or a private IP/.test(message)) {
          say(L('Fes servir localhost o una IP privada, per exemple http://192.168.1.20:8731/v1.', 'Use localhost or a private IP, for example http://192.168.1.20:8731/v1.'), true);
        } else if (err.status === 502) {
          say(L('No s’ha pogut llegir el catàleg. Comprova l’adreça, el port i que el servei accepti connexions sense clau.',
            'Cannot read the model catalogue. Check the address, port and that the server accepts keyless connections.'), true);
        } else {
          models.hidden = true; pinta();
          say(L('No s’ha pogut desar la selecció. Torna a comprovar els models i els permisos.', 'Could not save your selection. Recheck the models and permissions.'), true);
        }
        focus = o ? key : address;
      } finally {
        enable(true);
        focus?.focus();
      }
    };

    if (keep) return;
    this.tornaFocus = document.activeElement;
    if (!d.open) d.showModal();
    (keyBox.hidden ? localService : key).focus();
  },

  // Tot a punt: què farà servir i on es canvia.
  fet(o) {
    const d = this.dlg;
    if (!d) return;
    const model = o.model;
    d.innerHTML = '<div class="ob-card ob-done">' +
      '<span class="ob-ok" aria-hidden="true">' + icon('check') + '</span>' +
      '<h2 id="obTitle">' + esc(L('Tot a punt', 'All set')) + '</h2>' +
      '<p>' + esc(L(app() + ' farà servir ' + model + ' de ' + o.label + '. Ho pots canviar quan vulguis a Configuració → Models.',
        app() + ' will use ' + model + ' from ' + o.label + '. You can change it any time in Settings → Models.')) + '</p>' +
      (o.warning ? '<p role="alert">' + esc(o.warning) + '</p>' : '') +
      '<footer class="ob-foot"><button type="button" class="ob-primary" id="obStart">' + esc(L('Comença', 'Start')) + '</button></footer></div>';
    const start = d.querySelector('#obStart');
    start.onclick = () => {
      // El focus va al camp de text, no on era abans d'obrir el diàleg.
      this.tornaFocus = null;
      d.close();
      const input = document.getElementById(window.gregalProduct === 'vents' ? 'windChatInput' : 'in');
      if (input && input.offsetParent) input.focus();
    };
    start.focus();
  },
};

window.gregalOnboarding = onboarding;
// L'estil va a part: el diàleg es pinta tard (després de preguntar al
// servidor), i així index.html no ha de saber res d'aquest fitxer.
(() => {
  if (document.querySelector('link[href="/app/onboarding.css"]')) return;
  const l = document.createElement('link');
  l.rel = 'stylesheet'; l.href = '/app/onboarding.css';
  document.head.appendChild(l);
})();
