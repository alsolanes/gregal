// Veu amb el model del servidor: la part que no toca el navegador (i es pot
// provar amb node). El micròfon es grava al navegador i s'envia com a WAV de
// 16 kHz, mono i 16 bits a /api/voice/transcribe. voice-server.js hi posa el
// micròfon i el so.
// La resposta es llegeix en veu alta amb /api/voice/speech, a trossos.
(function (root) {
  'use strict';

  const RATE = 16000;
  const HEADER = 44;

  // Diversos canals → un de sol (la mitjana).
  function mono(channels) {
    const list = (channels || []).filter(c => c && c.length);
    if (!list.length) return new Float32Array(0);
    if (list.length === 1) return list[0];
    const out = new Float32Array(list[0].length);
    for (const c of list) for (let i = 0; i < out.length; i++) out[i] += (c[i] || 0) / list.length;
    return out;
  }

  // Canvi de freqüència. En baixar, cada mostra nova és la mitjana del tros
  // que substitueix (prou filtre per a la veu); en pujar, interpolació.
  function resample(samples, from, to) {
    if (!samples.length || from === to || !(from > 0) || !(to > 0)) return samples;
    const ratio = from / to, n = Math.max(1, Math.round(samples.length / ratio));
    const out = new Float32Array(n);
    if (ratio > 1) {
      for (let i = 0; i < n; i++) {
        const a = Math.floor(i * ratio), b = Math.min(samples.length, Math.max(a + 1, Math.floor((i + 1) * ratio)));
        let sum = 0;
        for (let j = a; j < b; j++) sum += samples[j];
        out[i] = sum / (b - a);
      }
      return out;
    }
    for (let i = 0; i < n; i++) {
      const x = i * ratio, a = Math.floor(x), b = Math.min(samples.length - 1, a + 1);
      out[i] = samples[a] + (samples[b] - samples[a]) * (x - a);
    }
    return out;
  }

  // WAV PCM de 16 bits i un canal: el format que qualsevol servidor de
  // models sap llegir (n'hi ha que no accepten WebM ni Opus).
  function wav(samples, rate) {
    const n = samples.length, bytes = new Uint8Array(HEADER + n * 2), v = new DataView(bytes.buffer);
    const text = (at, s) => { for (let i = 0; i < s.length; i++) bytes[at + i] = s.charCodeAt(i); };
    text(0, 'RIFF'); v.setUint32(4, 36 + n * 2, true); text(8, 'WAVE');
    text(12, 'fmt '); v.setUint32(16, 16, true); v.setUint16(20, 1, true); v.setUint16(22, 1, true);
    v.setUint32(24, rate, true); v.setUint32(28, rate * 2, true); v.setUint16(32, 2, true); v.setUint16(34, 16, true);
    text(36, 'data'); v.setUint32(40, n * 2, true);
    for (let i = 0; i < n; i++) {
      const s = Math.max(-1, Math.min(1, samples[i] || 0));
      v.setInt16(HEADER + i * 2, Math.round(s < 0 ? s * 32768 : s * 32767), true);
    }
    return bytes;
  }

  // Quants segons es poden gravar sense passar dels límits del servidor
  // (20 minuts o 25 MiB, el que arribi abans): a 16 kHz mana la mida.
  function maxSeconds(caps) {
    const c = caps || {};
    const byTime = Number(c.max_wav_seconds) > 0 ? Number(c.max_wav_seconds) : 20 * 60;
    const byBytes = Number(c.max_wav_bytes) > 0 ? Number(c.max_wav_bytes) : 25 * 1024 * 1024;
    return Math.max(1, Math.floor(Math.min(byTime, (byBytes - HEADER) / (RATE * 2)) - 5));
  }

  // Volum d'un tros de senyal (RMS, 0..1).
  function level(frame) {
    if (!frame || !frame.length) return 0;
    let sum = 0;
    for (let i = 0; i < frame.length; i++) sum += frame[i] * frame[i];
    return Math.sqrt(sum / frame.length);
  }

  // Quan s'ha acabat de parlar: se li passa el volum de cada instant i diu
  // «speech» el primer cop que sent veu, «end» quan després de la veu hi ha
  // un silenci de quietMs, i «empty» si en waitMs no ha sentit res. El llindar
  // s'adapta al soroll de fons, que es dona per fet que no passa de noiseCap:
  // així qui ja parla quan comença la gravació no es pren per soroll.
  function gate(opts) {
    const o = Object.assign({ waitMs: 8000, quietMs: 1400, minSpeechMs: 180, floor: 0.012, factor: 3, noiseCap: 0.04 }, opts || {});
    let start = null, last = null, noise = 0, voiced = 0, heard = false, lastVoice = 0, over = '';
    return {
      get heard() { return heard; },
      push(rms, now) {
        if (over) return '';
        if (start === null) { start = now; last = now; noise = Math.min(rms, o.noiseCap); }
        const dt = Math.max(0, now - last);
        last = now;
        const loud = rms > Math.max(o.floor, noise * o.factor);
        // El soroll de fons només s'aprèn dels instants sense veu: baixa de
        // pressa (les pauses entre síl·labes) i puja a poc a poc.
        if (!loud) noise = Math.min(o.noiseCap, noise + (rms - noise) * (rms < noise ? 0.3 : 0.05));
        if (loud) {
          voiced += dt;
          lastVoice = now;
          if (!heard && voiced >= o.minSpeechMs) { heard = true; return 'speech'; }
          return '';
        }
        if (!heard) {
          voiced = Math.max(0, voiced - dt / 2);
          if (now - start >= o.waitMs) { over = 'empty'; return over; }
          return '';
        }
        if (now - lastVoice >= o.quietMs) { over = 'end'; return over; }
        return '';
      },
    };
  }

  // Un text llarg, a trossos que el model de veu accepta (per defecte força
  // menys que el màxim, perquè la veu comenci aviat): es talla al final d'una
  // frase; si no n'hi ha, en una coma o un espai.
  function chunks(text, max) {
    const limit = Math.max(40, Number(max) || 600);
    let rest = String(text || '').replace(/\s+/g, ' ').trim();
    const out = [];
    while (rest.length > limit) {
      const head = rest.slice(0, limit + 1);
      let cut = -1;
      for (const re of [/[.!?…:;](?=\s)/g, /,(?=\s)/g, /\s/g]) {
        let m;
        while ((m = re.exec(head))) if (m.index >= limit * 0.4) cut = m.index + 1;
        if (cut > 0) break;
      }
      if (cut <= 0) cut = limit;
      out.push(rest.slice(0, cut).trim());
      rest = rest.slice(cut).trim();
    }
    if (rest) out.push(rest);
    return out;
  }

  // Amb què s'escolta: «server» (el model del servidor de Gregal), «browser»
  // (la Web Speech API del navegador) o '' (res). El navegador només es fa
  // servir si el servidor no té el model, o si la persona ho ha triat: mai
  // com a recanvi d'una fallada.
  function listenEngine(caps, hasBrowser, choice) {
    if (caps && caps.transcribe && choice !== 'browser') return 'server';
    return hasBrowser ? 'browser' : (caps && caps.transcribe ? 'server' : '');
  }
  // Amb què es llegeix la resposta: la veu del servidor si en té; si no, la
  // del navegador.
  function speakEngine(caps, hasBrowser) {
    if (caps && caps.speech) return 'server';
    return hasBrowser ? 'browser' : '';
  }

  const api = {
    RATE, mono, resample, wav, maxSeconds, level, gate, listenEngine,
    chunks, speakEngine,
  };
  if (typeof module === 'object' && module.exports) module.exports = api;
  if (root) root.gregalVoiceCore = api;
})(typeof window !== 'undefined' ? window : null);
