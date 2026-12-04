// Composer: dictat per veu i imatges enganxades o arrossegades. Mantenir
// premut = parlar mentre es prem; un clic curt (o Enter/Espai) l'encén fins
// que es torna a clicar.
// El dictat es fa amb el model del servidor si en té (voice-server.js: es
// grava aquí, es transcriu a /api/voice/transcribe i el text arriba al camp en
// acabar) o, si no, amb la Web Speech API del navegador, que escriu el text
// provisional en directe. El botó diu quin dels dos fa servir; una fallada
// del servidor es mostra i no es passa mai al navegador per darrere.
// Les imatges passen pel mateix flux que el clip (#imgPick), amb els seus
// límits (3 imatges, 8 MB cadascuna) i els seus missatges.
import './fun-core.js';

const fun = window.gregalFunCore;
const T = key => (window.gregalT && window.gregalT(key)) || key;
const KEY_ON = 'gregal_fun_voice';
const HOLD_MS = 280;

export const voiceEnabled = () => { try { return localStorage.getItem(KEY_ON) !== '0'; } catch (e) { return true; } };
const Recognition = () => (typeof window !== 'undefined' && (window.SpeechRecognition || window.webkitSpeechRecognition)) || null;

const MIC = '<svg viewBox="0 0 24 24" width="17" height="17" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' +
  '<rect x="9" y="3" width="6" height="11" rx="3"/><path d="M5 11a7 7 0 0 0 14 0M12 18v3"/></svg>';

const st = { btn: null, rec: null, listening: false, busy: false, base: '', final: '', downAt: 0, held: false };
const V = () => (typeof window !== 'undefined' && window.gregalVoice) || null;
// 'server' (el model del servidor), 'browser' (Web Speech) o '' (no hi ha dictat).
const engine = () => (V() ? V().listenEngine() : (Recognition() ? 'browser' : ''));

function input() { return document.getElementById('in'); }
function sys(text) { try { window.gregal?.sys?.(text); } catch (e) {} }

function paintBtn() {
  const b = st.btn;
  if (!b) return;
  const eng = engine();
  b.hidden = !eng || !voiceEnabled();
  b.classList.toggle('is-listening', st.listening);
  b.classList.toggle('is-busy', st.busy);
  b.setAttribute('aria-pressed', String(st.listening));
  b.setAttribute('aria-busy', String(st.busy));
  const label = T(st.busy ? 'voice.busy' : st.listening ? 'voice.stop' : 'voice.start');
  b.setAttribute('aria-label', label);
  b.title = label + (st.busy ? '' : ' — ' + T('voice.hint')) + ' · ' + T(eng === 'server' ? 'voice.engine.server' : 'voice.engine.browser');
}

function writeField(interim) {
  const el = input();
  if (!el) return;
  el.value = fun.dictation(st.base, st.final, interim);
  el.dispatchEvent(new Event('input'));
}

// Un dictat engegat amb un clic no deixa el micròfon obert: als dos minuts, o
// quan la pestanya s'amaga, s'atura sol i es transcriu el que hi ha.
const DICTATION_MAX_MS = 2 * 60 * 1000;

// Dictat amb el model del servidor: no hi ha text provisional; en aturar, la
// gravació es transcriu i el text s'afegeix al que hi hagi al camp.
function startServer() {
  const el = input();
  if (!el || st.listening || st.busy) return;
  const rec = V().record({ auto: false, maxMs: DICTATION_MAX_MS, stopOnHide: true, onState: s => { if (s === 'limit') sys(T('voice.limit')); if (s === 'hidden') sys(T('voice.hidden')); } });
  st.rec = rec; st.listening = true;
  paintBtn();
  rec.done.then(async got => {
    st.listening = false; st.rec = null; st.busy = !!got.wav;
    paintBtn();
    if (!got.wav) return;
    const text = await V().transcribe(got.wav);
    if (!text) { sys(T('voice.empty')); return; }
    st.base = (input() || el).value; st.final = text;
    writeField('');
  }).catch(e => {
    const why = V().micReason(e);
    sys(why === 'denied' ? T('voice.denied') : why === 'nomic' ? T('voice.nomic') : why === 'unsupported' ? T('voice.unsupported') : T('voice.error') + ' ' + ((e && e.message) || e));
  }).finally(() => {
    st.listening = false; st.rec = null; st.busy = false;
    paintBtn();
    const f = input(); if (f) f.focus();
  });
}

function start() {
  if (engine() === 'server') { startServer(); return; }
  const R = Recognition();
  if (!R || st.listening) return;
  const el = input();
  if (!el) return;
  const rec = new R();
  rec.lang = fun.speechLang(document.documentElement.lang || 'en');
  rec.interimResults = true;
  rec.continuous = true;
  st.base = el.value; st.final = '';
  rec.onresult = e => {
    let interim = '';
    for (let i = e.resultIndex; i < e.results.length; i++) {
      const r = e.results[i];
      if (r.isFinal) st.final = (st.final ? st.final + ' ' : '') + r[0].transcript.trim();
      else interim += r[0].transcript;
    }
    writeField(interim);
  };
  rec.onerror = e => {
    if (e && (e.error === 'not-allowed' || e.error === 'service-not-allowed')) sys(T('voice.denied'));
    else if (e && e.error && e.error !== 'aborted' && e.error !== 'no-speech') sys(T('voice.error') + ' ' + e.error);
  };
  rec.onend = () => {
    st.listening = false; st.rec = null;
    writeField('');
    paintBtn();
    const f = input(); if (f) f.focus();
  };
  try { rec.start(); } catch (e) { sys(T('voice.error') + ' ' + e.message); return; }
  st.rec = rec; st.listening = true;
  paintBtn();
}

function stop() {
  if (st.rec) { try { st.rec.stop(); } catch (e) {} }
}

function wireMic() {
  const attach = document.getElementById('attach');
  if (!attach || st.btn) return;
  const b = document.createElement('button');
  b.type = 'button';
  b.id = 'micBtn';
  b.className = 'icon-btn mic-btn';
  b.innerHTML = MIC;
  attach.parentNode.insertBefore(b, attach);
  st.btn = b;
  // Mantenir premut = parlar; clic curt = commutar.
  b.addEventListener('pointerdown', e => {
    if (e.button !== 0) return;
    st.downAt = Date.now(); st.held = false;
    if (!st.listening) { start(); st.held = true; }
  });
  const release = () => {
    if (!st.downAt) return;
    const long = Date.now() - st.downAt > HOLD_MS;
    st.downAt = 0;
    if (st.held && long) stop();          // push-to-talk acabat
    else if (!st.held && st.listening) stop(); // segon clic: atura
  };
  b.addEventListener('pointerup', release);
  b.addEventListener('pointerleave', () => { if (st.downAt && st.held && Date.now() - st.downAt > HOLD_MS) release(); });
  b.addEventListener('keydown', e => {
    if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); st.listening ? stop() : start(); }
    if (e.key === 'Escape' && st.listening) { e.preventDefault(); e.stopPropagation(); stop(); }
  });
  paintBtn();
}

// --- imatges: enganxar i arrossegar ---

function feed(files) {
  const pick = document.getElementById('imgPick');
  if (!pick || !files.length) return false;
  try {
    const dt = new DataTransfer();
    files.forEach(f => dt.items.add(f));
    pick.files = dt.files;
  } catch (e) { sys(T('voice.imgUnsupported')); return false; }
  pick.dispatchEvent(new Event('change'));
  return true;
}

function wireImages() {
  const field = input();
  const composer = document.getElementById('composer');
  if (field) field.addEventListener('paste', e => {
    const cd = e.clipboardData;
    if (!cd) return;
    const files = fun.imageFiles(cd.files && cd.files.length ? cd.files : [...(cd.items || [])].filter(i => i.kind === 'file').map(i => i.getAsFile()).filter(Boolean));
    if (!files.length) return;
    // La imatge es veu en miniatura a sobre del camp i prou: el text que
    // l'acompanya (el camí o el nom del fitxer quan es copia des de
    // l'Explorador, l'URL quan ve d'una web) no s'enganxa al camp. Només es
    // deixa passar un text de debò de diverses línies (copiar un tros de
    // pàgina amb una imatge al mig).
    const text = (cd.getData && cd.getData('text/plain')) || '';
    if (!fun.realText(text)) e.preventDefault();
    feed(files);
  });
  if (!composer) return;
  const hasFiles = e => [...((e.dataTransfer && e.dataTransfer.types) || [])].includes('Files');
  let depth = 0;
  composer.addEventListener('dragenter', e => { if (!hasFiles(e)) return; e.preventDefault(); depth++; composer.classList.add('drop-over'); });
  composer.addEventListener('dragover', e => { if (!hasFiles(e)) return; e.preventDefault(); e.dataTransfer.dropEffect = 'copy'; });
  composer.addEventListener('dragleave', e => { if (!hasFiles(e)) return; depth = Math.max(0, depth - 1); if (!depth) composer.classList.remove('drop-over'); });
  composer.addEventListener('drop', e => {
    if (!hasFiles(e)) return;
    e.preventDefault();
    depth = 0; composer.classList.remove('drop-over');
    const files = fun.imageFiles(e.dataTransfer.files);
    if (!files.length) { sys(T('voice.imgOnly')); return; }
    feed(files);
  });
}

export function boot() {
  wireMic();
  wireImages();
  document.addEventListener('gregal:fun-prefs', () => { if (!voiceEnabled()) stop(); paintBtn(); });
  document.addEventListener('gregal:idioma', paintBtn);
  document.addEventListener('gregal:voice-caps', () => { if (!st.listening) paintBtn(); });
}
