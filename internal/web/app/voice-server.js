// Veu amb el model del servidor: el micròfon i el so. Grava al navegador,
// converteix a WAV (voice-core.js) i ho envia a /api/voice/transcribe. El
// navegador parla només amb el servidor de Gregal, amb la seva clau: mai amb
// el servidor de models.
//
// El fa servir el dictat del camp (voice.js) quan /api/voice diu que el
// servidor té el model. Si no en té, continua amb la Web Speech API del
// navegador i ho diu al botó. Una fallada del servidor es mostra: no es passa
// mai al reconeixement del navegador per darrere.
//
// La conversa per veu dels vents (winds-workspace.js) hi escolta igual, i hi
// llegeix la resposta en veu alta amb /api/voice/speech (speak).
(function (root) {
  'use strict';
  if (root.gregalVoice) return;
  const core = root.gregalVoiceCore;
  const KEY_LISTEN = 'gregal_voice_listen';
  const KEY_VOICE = 'gregal_voice_name';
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
  // no se sent res); sense, fins que es crida stop() o s'arriba al límit: el
  // del servidor o maxMs, el que sigui més curt. Amb stopOnHide també s'atura
  // quan la pestanya s'amaga: un micròfon obert que ningú veu no s'hi queda.
  // done → {wav: Blob|null, seconds, heard, cancelled}.
  function record(opts) {
    const o = opts || {};
    const parts = [];
    let stream = null, rec = null, source = null, timer = 0, stopped = false, cancelled = false, heard = !o.auto;
    let finish, reject;
    const done = new Promise((res, rej) => { finish = res; reject = rej; });
    const say = s => { try { if (o.onState) o.onState(s); } catch (e) {} };
    const hide = () => { if (document.hidden && !stopped) { say('hidden'); stop(); } };
    const cleanup = () => {
      clearInterval(timer);
      if (o.stopOnHide) document.removeEventListener('visibilitychange', hide);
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
      const limit = Math.min(core.maxSeconds(caps) * 1000, o.maxMs > 0 ? o.maxMs : Infinity), t0 = performance.now();
      if (o.stopOnHide) document.addEventListener('visibilitychange', hide);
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

  async function transcribe(wav, opts) {
    const r = await api('/api/voice/transcribe', { method: 'POST', headers: { 'Content-Type': 'audio/wav' }, body: wav, signal: opts && opts.signal });
    if (!r.ok) throw await failure(r);
    return String((await r.json()).text || '').trim();
  }

  // Grava una frase i la transcriu. abort() ho deixa córrer del tot: talla la
  // gravació i la petició de transcripció, i el que encara pugui arribar no es
  // lliura. done → {text, stopped}; stopped vol dir que s'ha avortat.
  function hear(opts) {
    const rec = record(opts), ac = new AbortController();
    const gone = { text: '', stopped: true };
    const done = rec.done
      .then(got => (got.wav && !ac.signal.aborted ? transcribe(got.wav, { signal: ac.signal }) : ''))
      .then(text => (ac.signal.aborted ? gone : { text, stopped: false }), e => { if (ac.signal.aborted) return gone; throw e; });
    return { stop: rec.stop, abort() { ac.abort(); rec.cancel(); }, done };
  }

  // Trossos curts: la veu comença quan el primer és fet, i el següent es
  // prepara mentre sona l'anterior.
  const SPEECH_CHUNK = 240;
  // Llegeix un text en veu alta. done → true si ha acabat de sonar, false si
  // s'ha aturat; rebutja amb l'error del servidor si no s'ha pogut fer.
  function speak(text, opts) {
    const o = opts || {};
    const parts = core.chunks(text, SPEECH_CHUNK), abort = new AbortController();
    const voice = o.voice || voiceName();
    let stopped = false, node = null;
    const fetchOne = async part => {
      const r = await api('/api/voice/speech', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ text: part, voice }), signal: abort.signal });
      if (!r.ok) throw await failure(r);
      return context().decodeAudioData(await r.arrayBuffer());
    };
    const play = buffer => new Promise(res => {
      const ctx = context();
      node = ctx.createBufferSource();
      node.buffer = buffer;
      node.connect(ctx.destination);
      node.onended = res;
      node.start();
    });
    const done = (async () => {
      try {
        context();
        let next = parts.length ? fetchOne(parts[0]) : null;
        for (let i = 0; i < parts.length && !stopped; i++) {
          const buffer = await next;
          next = i + 1 < parts.length ? fetchOne(parts[i + 1]) : null;
          if (next) next.catch(() => {});
          if (stopped) break;
          if (i === 0 && o.onStart) { try { o.onStart(); } catch (e) {} }
          await play(buffer);
        }
        return !stopped;
      } catch (e) {
        if (stopped) return false;
        throw e;
      }
    })();
    return { stop() { stopped = true; abort.abort(); try { if (node) node.stop(); } catch (e) {} }, done };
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
  function voiceName() {
    const c = caps || NONE, v = get(KEY_VOICE, '');
    return (c.voices || []).includes(v) ? v : (c.voice || '');
  }

  root.gregalVoice = {
    load,
    caps: () => caps || NONE,
    hasBrowserListen: () => !!Rec(),
    listenEngine: () => core.listenEngine(caps, !!Rec(), listenChoice()),
    listenChoice,
    setListenChoice(v) { set(KEY_LISTEN, v === 'browser' ? 'browser' : 'server'); document.dispatchEvent(new CustomEvent('gregal:voice-caps')); },
    record, transcribe, hear, micReason,
    speakEngine: () => core.speakEngine(caps, !!root.speechSynthesis),
    voiceName,
    setVoiceName(v) { set(KEY_VOICE, String(v || '')); },
    speak,
  };

  load();
  // Abans d'entrar, /api/voice respon 401: es torna a mirar quan l'app ja té estat.
  document.addEventListener('gregal:state', () => { if (!good && Date.now() - asked > 2000) load(true); });
})(window);
