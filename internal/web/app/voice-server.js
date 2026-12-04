// Veu amb el model del servidor: el micròfon i el so. Grava al navegador,
// converteix a WAV (voice-core.js) i ho envia a /api/voice/transcribe. El
// navegador parla només amb el servidor de Gregal, amb la seva clau: mai amb
// el servidor de models.
//
// El fa servir el dictat del camp (voice.js) quan /api/voice diu que el
// servidor té el model. Si no en té, continua amb la Web Speech API del
// navegador i ho diu al botó. Una fallada del servidor es mostra: no es passa
// mai al reconeixement del navegador per darrere.
(function (root) {
  'use strict';
  if (root.gregalVoice) return;
  const core = root.gregalVoiceCore;
  const KEY_LISTEN = 'gregal_voice_listen';
  const NONE = { transcribe: false, speech: false };
  let caps = null, good = false, loading = null, audio = null, asked = 0;

  const api = (p, o) => (typeof root.api === 'function' ? root.api(p, o) : fetch(p, o));
  const get = (k, d) => { try { return localStorage.getItem(k) || d; } catch (e) { return d; } };
  const set = (k, v) => { try { localStorage.setItem(k, v); } catch (e) {} };
  const Rec = () => root.SpeechRecognition || root.webkitSpeechRecognition || null;

  function load(force) {
    if (loading && !force) return loading;
    asked = Date.now();
    loading = api('/api/voice')
      .then(r => { good = r.ok; return r.ok ? r.json() : NONE; })
      .catch(() => { good = false; return NONE; })
      .then(c => { caps = c || NONE; document.dispatchEvent(new CustomEvent('gregal:voice-caps')); return caps; });
    return loading;
  }

  // Un sol AudioContext, que es crea (o es desperta) dins d'un gest de la
  // persona: així el so de la resposta pot sonar més tard sense cap altre clic.
  function context() {
    const AC = root.AudioContext || root.webkitAudioContext;
    if (!AC) { const e = new Error('no AudioContext'); e.name = 'NotSupportedError'; throw e; }
    if (!audio || audio.state === 'closed') audio = new AC();
    if (audio.state === 'suspended') audio.resume().catch(() => {});
    return audio;
  }

  // El que ha gravat el navegador (WebM/Opus, MP4…) → mostres a 16 kHz, mono.
  async function decode(blob) {
    const raw = await blob.arrayBuffer();
    const Off = root.OfflineAudioContext || root.webkitOfflineAudioContext;
    let decoded = null;
    // Un context de 16 kHz ja torna l'àudio a aquesta freqüència.
    if (Off) { try { decoded = await new Off(1, 1, core.RATE).decodeAudioData(raw.slice(0)); } catch (e) { decoded = null; } }
    if (!decoded) decoded = await context().decodeAudioData(raw.slice(0));
    const channels = [];
    for (let i = 0; i < decoded.numberOfChannels; i++) channels.push(decoded.getChannelData(i));
    return core.resample(core.mono(channels), decoded.sampleRate, core.RATE);
  }

  // Grava el micròfon. Amb auto, s'atura sola quan s'ha acabat de parlar (o si
  // no se sent res); sense, fins que es crida stop() o s'arriba al límit del
  // servidor. done → {wav: Blob|null, seconds, heard, cancelled}.
  function record(opts) {
    const o = opts || {};
    const parts = [];
    let stream = null, rec = null, source = null, timer = 0, stopped = false, cancelled = false, heard = !o.auto;
    let finish, reject;
    const done = new Promise((res, rej) => { finish = res; reject = rej; });
    const say = s => { try { if (o.onState) o.onState(s); } catch (e) {} };
    const cleanup = () => {
      clearInterval(timer);
      try { if (source) source.disconnect(); } catch (e) {}
      try { if (stream) stream.getTracks().forEach(t => t.stop()); } catch (e) {}
    };
    const nothing = () => finish({ wav: null, seconds: 0, heard: false, cancelled });
    const stop = () => {
      if (stopped) return;
      stopped = true;
      clearInterval(timer);
      if (rec && rec.state !== 'inactive') { try { rec.stop(); } catch (e) { cleanup(); reject(e); } }
    };
    (async () => {
      if (!navigator.mediaDevices || !navigator.mediaDevices.getUserMedia || !root.MediaRecorder) {
        const e = new Error('no microphone API'); e.name = 'NotSupportedError'; throw e;
      }
      const ctx = context();
      stream = await navigator.mediaDevices.getUserMedia({ audio: { channelCount: 1, echoCancellation: true, noiseSuppression: true, autoGainControl: true } });
      if (stopped) { cleanup(); nothing(); return; }
      rec = new root.MediaRecorder(stream);
      rec.ondataavailable = e => { if (e.data && e.data.size) parts.push(e.data); };
      rec.onerror = e => { cleanup(); reject((e && e.error) || new Error('recorder')); };
      rec.onstop = async () => {
        cleanup();
        if (cancelled || !heard || !parts.length) { nothing(); return; }
        try {
          say('encoding');
          const samples = await decode(new Blob(parts, { type: rec.mimeType || parts[0].type }));
          finish({ wav: new Blob([core.wav(samples, core.RATE)], { type: 'audio/wav' }), seconds: samples.length / core.RATE, heard: true, cancelled: false });
        } catch (e) { reject(e); }
      };
      source = ctx.createMediaStreamSource(stream);
      const analyser = ctx.createAnalyser();
      analyser.fftSize = 1024;
      source.connect(analyser);
      const frame = new Float32Array(analyser.fftSize);
      const gate = o.auto ? core.gate(o.gate) : null;
      const limit = core.maxSeconds(caps) * 1000, t0 = performance.now();
      rec.start(1000);
      say('recording');
      timer = setInterval(() => {
        const now = performance.now();
        analyser.getFloatTimeDomainData(frame);
        const lv = core.level(frame);
        if (o.onLevel) { try { o.onLevel(lv); } catch (e) {} }
        if (gate) {
          const ev = gate.push(lv, now);
          if (ev === 'speech') { heard = true; say('speech'); }
          if (ev === 'end' || ev === 'empty') stop();
        }
        if (now - t0 >= limit) { say('limit'); stop(); }
      }, 50);
    })().catch(e => { cleanup(); reject(e); });
    return { stop, cancel() { cancelled = true; stop(); if (!rec) { cleanup(); } }, done };
  }

  async function failure(r) {
    const text = (await r.text().catch(() => '')).trim();
    return new Error(text || ('HTTP ' + r.status));
  }

  async function transcribe(wav) {
    const r = await api('/api/voice/transcribe', { method: 'POST', headers: { 'Content-Type': 'audio/wav' }, body: wav });
    if (!r.ok) throw await failure(r);
    return String((await r.json()).text || '').trim();
  }

  // Per què no s'ha pogut gravar: «denied» (permís), «nomic» (cap micròfon),
  // «unsupported» (navegador, o pàgina sense HTTPS) o '' (un altre error).
  function micReason(e) {
    const n = (e && e.name) || '';
    if (n === 'NotAllowedError' || n === 'SecurityError') return 'denied';
    if (n === 'NotFoundError' || n === 'OverconstrainedError') return 'nomic';
    if (n === 'NotSupportedError') return 'unsupported';
    return '';
  }

  const listenChoice = () => (get(KEY_LISTEN, 'server') === 'browser' ? 'browser' : 'server');

  root.gregalVoice = {
    load,
    caps: () => caps || NONE,
    hasBrowserListen: () => !!Rec(),
    listenEngine: () => core.listenEngine(caps, !!Rec(), listenChoice()),
    listenChoice,
    setListenChoice(v) { set(KEY_LISTEN, v === 'browser' ? 'browser' : 'server'); document.dispatchEvent(new CustomEvent('gregal:voice-caps')); },
    record, transcribe, micReason,
  };

  load();
  // Abans d'entrar, /api/voice respon 401: es torna a mirar quan l'app ja té estat.
  document.addEventListener('gregal:state', () => { if (!good && Date.now() - asked > 2000) load(true); });
})(window);
