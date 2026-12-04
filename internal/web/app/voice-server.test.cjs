// voice-server.js amb un navegador de mentida: què demana al servidor de
// Gregal, en quin ordre sona la veu i què passa quan el servidor falla.
const { test } = require('node:test');
const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const vm = require('node:vm');

const read = name => fs.readFileSync(path.join(__dirname, name), 'utf8');
const tick = () => new Promise(r => setImmediate(r));
const wait = ms => new Promise(r => setTimeout(r, ms));
const soon = p => { let id; return Promise.race([p, new Promise((_, no) => { id = setTimeout(() => no(new Error('still waiting after 3 s')), 3000); })]).finally(() => clearTimeout(id)); };

// Un navegador amb el mínim: api() (la crida autenticada de la web), un
// AudioContext que «sona» fins que el test diu que ha acabat, i localStorage.
// Amb mic: true també té micròfon i gravadora (que «graven» una dècima de
// segon de silenci) i un rellotge (clock.t, en ms) que mou el test.
function browser(opts = {}) {
  const calls = [], playing = [], store = new Map(), listeners = {}, clock = { t: 0 }, mic = { released: 0 };
  const caps = opts.caps || { transcribe: true, speech: true, voices: ['aiden', 'ryan', 'serena'], voice: 'ryan', max_wav_bytes: 26214400, max_wav_seconds: 1200 };
  const reply = (status, body) => ({
    ok: status >= 200 && status < 300, status,
    json: async () => JSON.parse(body), text: async () => String(body),
    arrayBuffer: async () => new TextEncoder().encode(String(body)).buffer,
  });
  class AudioContext {
    constructor() { this.state = 'running'; this.destination = {}; }
    resume() { return Promise.resolve(); }
    async decodeAudioData(buf) { return { decoded: new TextDecoder().decode(buf), numberOfChannels: 1, sampleRate: 16000, getChannelData: () => new Float32Array(1600) }; }
    createMediaStreamSource() { return { connect() {}, disconnect() {} }; }
    createAnalyser() { return { fftSize: 0, getFloatTimeDomainData(frame) { frame.fill(0); } }; }
    createBufferSource() {
      const node = { connect() {}, start() { playing.push(node); }, stop() { node.stopped = true; if (node.onended) node.onended(); } };
      return node;
    }
  }
  class MediaRecorder {
    constructor() { this.state = 'inactive'; this.mimeType = 'audio/webm'; }
    start() { this.state = 'recording'; }
    stop() { this.state = 'inactive'; this.ondataavailable({ data: new Blob(['opus']) }); this.onstop(); }
  }
  const navigator = opts.mic ? { mediaDevices: { getUserMedia: async () => ({ getTracks: () => [{ stop() { mic.released++; } }] }) } } : {};
  const window = {
    MediaRecorder: opts.mic ? MediaRecorder : undefined,
    AudioContext, localStorage: { getItem: k => (store.has(k) ? store.get(k) : null), setItem: (k, v) => store.set(k, String(v)) },
    SpeechRecognition: opts.noBrowserSpeech ? undefined : function () {},
    speechSynthesis: opts.noBrowserSpeech ? undefined : {},
    api: async (url, o = {}) => {
      calls.push({ url, method: o.method || 'GET', headers: o.headers || {}, body: o.body });
      if (o.signal && o.signal.aborted) throw Object.assign(new Error('aborted'), { name: 'AbortError' });
      if (url === '/api/voice') return opts.capsStatus ? reply(opts.capsStatus, 'no') : reply(200, JSON.stringify(caps));
      return (opts.answer || (() => reply(200, 'RIFF')))(url, o, reply);
    },
  };
  const document = { hidden: false, addEventListener: (n, f) => { (listeners[n] = listeners[n] || []).push(f); }, removeEventListener: (n, f) => { listeners[n] = (listeners[n] || []).filter(x => x !== f); }, dispatchEvent: e => { (listeners[e.type] || []).forEach(f => f(e)); return true; } };
  const sandbox = { window, document, localStorage: window.localStorage, navigator, performance: { now: () => clock.t }, AbortController, Blob, TextEncoder, TextDecoder,
    CustomEvent: class { constructor(type) { this.type = type; } }, setInterval, clearInterval, console };
  vm.createContext(sandbox);
  vm.runInContext(read('voice-core.js'), sandbox);
  vm.runInContext(read('voice-server.js'), sandbox);
  return { voice: window.gregalVoice, calls, playing, store, document, window, clock, mic, listeners };
}

test('capabilities come from /api/voice and decide who listens', async () => {
  const b = browser();
  await b.voice.load();
  assert.equal(b.calls[0].url, '/api/voice');
  assert.equal(b.voice.listenEngine(), 'server');
  // El navegador, només si la persona el tria.
  b.voice.setListenChoice('browser');
  assert.equal(b.voice.listenEngine(), 'browser');
  b.voice.setListenChoice('server');
  assert.equal(b.voice.listenEngine(), 'server');

  // Un servidor sense models (o que no respon): es queda amb el navegador, sense inventar res.
  for (const o of [{ caps: { transcribe: false, speech: false } }, { capsStatus: 401 }]) {
    const plain = browser(o);
    await plain.voice.load();
    assert.equal(plain.voice.listenEngine(), 'browser');
  }
  const bare = browser({ caps: { transcribe: false, speech: false }, noBrowserSpeech: true });
  await bare.voice.load();
  assert.equal(bare.voice.listenEngine(), '');
});

test('transcribe posts the WAV to Gregal and returns the text', async () => {
  const b = browser({ answer: (url, o, reply) => reply(200, JSON.stringify({ text: '  Bon dia  ' })) });
  await b.voice.load();
  const wav = new Blob([new Uint8Array(64)], { type: 'audio/wav' });
  assert.equal(await b.voice.transcribe(wav), 'Bon dia');
  const call = b.calls[1];
  assert.equal(call.url, '/api/voice/transcribe');
  assert.equal(call.method, 'POST');
  assert.equal(call.headers['Content-Type'], 'audio/wav');
  assert.equal(call.body, wav);
});

test('a server failure is the error shown: nothing else is tried', async () => {
  const b = browser({ answer: (url, o, reply) => reply(502, 'The voice model qwen3-asr-0.6b (halogen) is not answering: connection refused\n') });
  await b.voice.load();
  await assert.rejects(b.voice.transcribe(new Blob(['x'])), /qwen3-asr-0\.6b \(halogen\) is not answering/);
  // Totes les crides han anat a /api/voice…: cap altre servei, cap altre camí.
  assert.ok(b.calls.every(c => c.url.startsWith('/api/voice')), JSON.stringify(b.calls.map(c => c.url)));
  assert.equal(b.playing.length, 0);
  // I el motor continua sent el servidor: no ha canviat al navegador per la fallada.
  assert.equal(b.voice.listenEngine(), 'server');
});

test('the voice is the server\'s when it has one, and a chosen name must be on its list', async () => {
  const b = browser();
  await b.voice.load();
  assert.equal(b.voice.speakEngine(), 'server');
  assert.equal(b.voice.voiceName(), 'ryan');
  b.voice.setVoiceName('serena');
  assert.equal(b.voice.voiceName(), 'serena');
  b.voice.setVoiceName('alloy'); // no és de la llista: torna a la del servidor
  assert.equal(b.voice.voiceName(), 'ryan');
  for (const o of [{ caps: { transcribe: false, speech: false } }, { capsStatus: 401 }]) {
    const plain = browser(o);
    await plain.voice.load();
    assert.equal(plain.voice.speakEngine(), 'browser');
  }
  const bare = browser({ caps: { transcribe: false, speech: false }, noBrowserSpeech: true });
  await bare.voice.load();
  assert.equal(bare.voice.speakEngine(), '');
});

test('a speech failure is the error shown, and nothing sounds', async () => {
  const b = browser({ answer: (url, o, reply) => reply(502, 'The voice model qwen3-tts-1.7b-customvoice (halogen) is not answering: connection refused\n') });
  await b.voice.load();
  await assert.rejects(b.voice.speak('Hola').done, /qwen3-tts-1\.7b-customvoice \(halogen\) is not answering/);
  assert.ok(b.calls.every(c => c.url.startsWith('/api/voice')), JSON.stringify(b.calls.map(c => c.url)));
  assert.equal(b.playing.length, 0);
  // I la veu continua sent la del servidor: no ha canviat a la del navegador per la fallada.
  assert.equal(b.voice.speakEngine(), 'server');
});

test('speak plays the parts in order and finishes only when the last one has sounded', async () => {
  const b = browser({ answer: (url, o, reply) => reply(200, 'RIFF:' + JSON.parse(o.body).text) });
  await b.voice.load();
  const first = 'Una frase prou llarga per omplir el primer tros de la lectura en veu alta, que arriba fins aquí i una mica més enllà del que caldria per a una sola petició al model, perquè la veu comenci aviat i no faci esperar.';
  const second = 'I una segona frase, igual de llarga, que el servidor ha de llegir després de la primera sense trepitjar-la: va en una altra petició, que es prepara mentre la primera encara sona pels altaveus de qui escolta.';
  let started = 0, finished = null;
  const p = b.voice.speak(first + ' ' + second, { voice: 'serena', onStart: () => started++ });
  p.done.then(v => { finished = v; });
  await tick(); await tick();
  const speech = () => b.calls.filter(c => c.url === '/api/voice/speech');
  assert.equal(speech().length, 2, 'the second part is fetched while the first sounds');
  assert.deepEqual(speech().map(c => JSON.parse(c.body).voice), ['serena', 'serena']);
  assert.equal(speech().map(c => JSON.parse(c.body).text).join(' '), first + ' ' + second);
  assert.ok(speech().every(c => c.method === 'POST' && c.headers['Content-Type'] === 'application/json' && Object.keys(JSON.parse(c.body)).sort().join() === 'text,voice'));
  assert.equal(b.playing.length, 1, 'one part at a time');
  assert.equal(started, 1);
  assert.equal(finished, null);
  b.playing[0].onended();
  await tick(); await tick();
  assert.equal(b.playing.length, 2);
  assert.ok(b.playing[1].buffer.decoded.includes('segona frase'));
  assert.equal(finished, null, 'still sounding');
  b.playing[1].onended();
  await tick();
  assert.equal(finished, true);
  assert.equal(started, 1);
});

test('stop silences the voice and resolves false', async () => {
  const b = browser({ answer: (url, o, reply) => reply(200, 'RIFF') });
  await b.voice.load();
  const p = b.voice.speak('Hola, què tal?');
  await tick(); await tick();
  assert.equal(b.playing.length, 1);
  p.stop();
  assert.equal(await p.done, false);
  assert.equal(b.playing[0].stopped, true);
  // Aturar abans que arribi l'àudio tampoc no és un error.
  const q = b.voice.speak('Una altra');
  q.stop();
  assert.equal(await q.done, false);
  assert.equal(b.playing.length, 1);
});

test('recording without a microphone API says so instead of failing silently', async () => {
  const b = browser();
  await b.voice.load();
  const rec = b.voice.record({ auto: true });
  const err = await rec.done.then(() => null, e => e);
  assert.ok(err);
  assert.equal(b.voice.micReason(err), 'unsupported');
  assert.equal(b.voice.micReason({ name: 'NotAllowedError' }), 'denied');
  assert.equal(b.voice.micReason({ name: 'NotFoundError' }), 'nomic');
  assert.equal(b.voice.micReason(new Error('x')), '');
});

test('a dictation ends by itself at its time limit, and when the tab is hidden', async () => {
  const b = browser({ mic: true });
  await b.voice.load();
  const states = [];
  const rec = b.voice.record({ auto: false, maxMs: 120000, stopOnHide: true, onState: s => states.push(s) });
  await wait(30);
  b.clock.t = 119000;
  await wait(130);
  assert.deepEqual(states, ['recording'], 'still open just before the limit');
  b.clock.t = 120000;
  const got = await soon(rec.done);
  assert.deepEqual(states, ['recording', 'limit', 'encoding']);
  assert.equal(got.wav.type, 'audio/wav');
  assert.equal(b.mic.released, 1, 'the microphone is released');

  // Amagar la pestanya l'atura igual, i el que hi havia es transcriu.
  const hidden = [];
  const rec2 = b.voice.record({ auto: false, maxMs: 120000, stopOnHide: true, onState: s => hidden.push(s) });
  await wait(30);
  b.document.hidden = true;
  b.document.dispatchEvent({ type: 'visibilitychange' });
  const got2 = await soon(rec2.done);
  assert.deepEqual(hidden, ['recording', 'hidden', 'encoding']);
  assert.ok(got2.wav);
  assert.equal(b.mic.released, 2);
  assert.equal((b.listeners.visibilitychange || []).length, 0, 'no listener is left behind');

  // Sense maxMs el límit és el del servidor (uns 13 minuts), no dos.
  b.document.hidden = false;
  b.clock.t = 0;
  const long = [];
  const rec3 = b.voice.record({ auto: false, onState: s => long.push(s) });
  await wait(30);
  b.clock.t = 10 * 60 * 1000;
  await wait(130);
  assert.deepEqual(long, ['recording']);
  rec3.cancel();
  assert.equal((await soon(rec3.done)).wav, null);
});

test('a listen that was aborted never delivers its late transcription', async () => {
  let release = null, signal = null;
  const slow = browser({ mic: true, answer: (url, o, reply) => new Promise(res => { signal = o.signal; release = () => res(reply(200, JSON.stringify({ text: 'la frase vella' }))); }) });
  await slow.voice.load();
  const h = slow.voice.hear({ auto: false });
  await wait(30);
  h.stop(); // la frase s'ha acabat: es transcriu, i el servidor triga
  await wait(60);
  assert.equal(slow.calls[slow.calls.length - 1].url, '/api/voice/transcribe');
  h.abort(); // s'atura la conversa mentrestant
  assert.equal(signal.aborted, true, 'the request is aborted');
  release(); // …i el servidor respon igualment
  const late = await soon(h.done);
  assert.equal(late.stopped, true);
  assert.equal(late.text, '');

  // Sense avortar, la frase arriba.
  const ok = browser({ mic: true, answer: (url, o, reply) => reply(200, JSON.stringify({ text: ' Bon dia ' })) });
  await ok.voice.load();
  const h2 = ok.voice.hear({ auto: false });
  await wait(30);
  h2.stop();
  const heard = await soon(h2.done);
  assert.equal(heard.stopped, false);
  assert.equal(heard.text, 'Bon dia');
  // Avortada mentre encara grava: no hi ha res a transcriure, ni es demana.
  const h3 = ok.voice.hear({ auto: false });
  await wait(30);
  const before = ok.calls.length;
  h3.abort();
  assert.equal((await soon(h3.done)).stopped, true);
  assert.equal(ok.calls.length, before);
  // Un error del servidor, en canvi, arriba tal com és.
  const bad = browser({ mic: true, answer: (url, o, reply) => reply(502, 'The voice model asr (local) is not answering.\n') });
  await bad.voice.load();
  const h4 = bad.voice.hear({ auto: false });
  await wait(30);
  h4.stop();
  await assert.rejects(soon(h4.done), /is not answering/);
});
