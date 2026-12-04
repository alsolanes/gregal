const { test } = require('node:test');
const assert = require('node:assert/strict');
const core = require('./voice-core.js');

test('wav writes a 16-bit mono PCM file that says how long it is', () => {
  const samples = new Float32Array([0, 0.5, -0.5, 1, -1, 2, -2]);
  const bytes = core.wav(samples, 16000);
  const v = new DataView(bytes.buffer);
  const text = (at, n) => String.fromCharCode(...bytes.slice(at, at + n));
  assert.equal(bytes.length, 44 + samples.length * 2);
  assert.equal(text(0, 4), 'RIFF');
  assert.equal(v.getUint32(4, true), bytes.length - 8);
  assert.equal(text(8, 8), 'WAVEfmt ');
  assert.equal(v.getUint16(20, true), 1, 'PCM');
  assert.equal(v.getUint16(22, true), 1, 'one channel');
  assert.equal(v.getUint32(24, true), 16000);
  assert.equal(v.getUint32(28, true), 32000, 'byte rate');
  assert.equal(v.getUint16(32, true), 2, 'block align');
  assert.equal(v.getUint16(34, true), 16, 'bits');
  assert.equal(text(36, 4), 'data');
  assert.equal(v.getUint32(40, true), samples.length * 2);
  const out = [...samples].map((_, i) => v.getInt16(44 + i * 2, true));
  // Fora de -1..1 es retalla: no fa la volta.
  assert.deepEqual(out, [0, 16384, -16384, 32767, -32768, 32767, -32768]);
});

test('mono averages the channels and resample changes the rate', () => {
  const m = core.mono([new Float32Array([1, 0, 1, 0]), new Float32Array([0, 0, 1, 1])]);
  assert.deepEqual([...m], [0.5, 0, 1, 0.5]);
  const one = new Float32Array([1, 2]);
  assert.equal(core.mono([one]), one);
  assert.equal(core.mono([]).length, 0);

  // 48 kHz → 16 kHz: una mostra per cada tres, la mitjana.
  const down = core.resample(new Float32Array([0, 3, 6, 9, 9, 9, 1, 1, 1]), 48000, 16000);
  assert.deepEqual([...down], [3, 9, 1]);
  // 44,1 kHz (no és múltiple): la durada es conserva.
  const second = core.resample(new Float32Array(44100).fill(0.25), 44100, 16000);
  assert.equal(second.length, 16000);
  assert.ok(second.every(x => Math.abs(x - 0.25) < 1e-6));
  // 8 kHz → 16 kHz: interpola.
  const up = core.resample(new Float32Array([0, 1]), 8000, 16000);
  assert.deepEqual([...up], [0, 0.5, 1, 1]);
  const same = new Float32Array([1, 2, 3]);
  assert.equal(core.resample(same, 16000, 16000), same);
});

test('maxSeconds keeps a recording under both server limits', () => {
  // Halogen: 20 minuts o 25 MiB. A 16 kHz i 16 bits mana la mida (uns 13 minuts i mig).
  const secs = core.maxSeconds({ max_wav_bytes: 25 * 1024 * 1024, max_wav_seconds: 1200 });
  assert.ok(secs < 1200 && secs > 780, String(secs));
  assert.ok(44 + secs * core.RATE * 2 < 25 * 1024 * 1024);
  assert.equal(core.maxSeconds({ max_wav_bytes: 1e12, max_wav_seconds: 60 }), 55);
  // Sense dades del servidor, els límits oficials.
  assert.equal(core.maxSeconds(null), secs);
});

test('gate ends a phrase after the silence that follows speech', () => {
  const g = core.gate({ waitMs: 5000, quietMs: 1000, minSpeechMs: 150 });
  const events = [];
  let now = 0;
  const feed = (rms, ms) => { for (let t = 0; t < ms; t += 50) { now += 50; const e = g.push(rms, now); if (e) events.push([e, now]); } };
  feed(0.004, 600);   // soroll de fons
  assert.deepEqual(events, []);
  feed(0.2, 800);     // veu
  assert.equal(events[0][0], 'speech');
  assert.ok(g.heard);
  feed(0.004, 400);   // una pausa curta dins la frase
  feed(0.15, 400);
  assert.equal(events.length, 1, 'a short pause does not end the phrase');
  feed(0.004, 1100);  // silenci
  assert.equal(events.length, 2);
  assert.equal(events[1][0], 'end');
  feed(0.3, 500);     // un cop acabada, no diu res més
  assert.equal(events.length, 2);
});

test('gate says empty when nobody speaks, and ignores a click', () => {
  const g = core.gate({ waitMs: 2000, quietMs: 1000, minSpeechMs: 200 });
  const events = [];
  let now = 0;
  const feed = (rms, ms) => { for (let t = 0; t < ms; t += 50) { now += 50; const e = g.push(rms, now); if (e) events.push(e); } };
  feed(0.005, 500);
  feed(0.4, 100);     // un cop sec: massa curt per ser veu
  feed(0.005, 2000);
  assert.deepEqual(events, ['empty']);
  assert.equal(g.heard, false);
});

test('gate adapts to a noisy room instead of calling the noise speech', () => {
  const g = core.gate({ waitMs: 3000, quietMs: 800, minSpeechMs: 150 });
  const events = [];
  let now = 0;
  const feed = (rms, ms) => { for (let t = 0; t < ms; t += 50) { now += 50; const e = g.push(rms, now); if (e) events.push(e); } };
  feed(0.03, 1500);   // un ventilador: per sobre del llindar mínim, però constant
  assert.deepEqual(events, []);
  feed(0.3, 600);
  feed(0.03, 900);
  assert.deepEqual(events, ['speech', 'end']);
});

test('gate hears someone who is already talking when the recording starts', () => {
  const g = core.gate({ waitMs: 5000, quietMs: 1000, minSpeechMs: 150 });
  const events = [];
  let now = 0;
  const feed = (rms, ms) => { for (let t = 0; t < ms; t += 50) { now += 50; const e = g.push(rms, now); if (e) events.push(e); } };
  feed(0.28, 1500);   // veu des del primer instant
  feed(0.003, 1200);
  assert.deepEqual(events, ['speech', 'end']);
});

test('chunks cuts long text at sentence ends and keeps every word', () => {
  assert.deepEqual(core.chunks('', 100), []);
  assert.deepEqual(core.chunks('  Bon dia.\n\nCom va?  ', 100), ['Bon dia. Com va?']);
  const text = 'La primera frase és força llarga i acaba aquí. La segona també té la seva llargada, amb una coma. I la tercera tanca el paràgraf sense pressa!';
  const parts = core.chunks(text, 60);
  assert.ok(parts.length >= 3, JSON.stringify(parts));
  assert.ok(parts.every(p => p.length <= 60), JSON.stringify(parts));
  assert.equal(parts.join(' '), text);
  assert.ok(/[.!,]$/.test(parts[0]), parts[0]);
  // Sense cap lloc on tallar, talla a la mida.
  const solid = core.chunks('a'.repeat(250), 100);
  assert.deepEqual(solid.map(p => p.length), [100, 100, 50]);
  // El límit del servidor (4.096) no es passa mai, sigui quin sigui el text.
  const long = Array.from({ length: 900 }, (_, i) => 'paraula' + i).join(' ');
  assert.ok(core.chunks(long, 4096).every(p => p.length <= 4096));
  assert.equal(core.chunks(long, 4096).join(' '), long);
});

test('the browser is used only when the server has no model or the person chose it', () => {
  const server = { transcribe: true, speech: true }, none = { transcribe: false, speech: false };
  assert.equal(core.listenEngine(server, true, 'server'), 'server');
  assert.equal(core.listenEngine(server, false, 'server'), 'server');
  assert.equal(core.listenEngine(server, true, 'browser'), 'browser', 'an explicit choice');
  assert.equal(core.listenEngine(server, false, 'browser'), 'server', 'no browser recognition to choose');
  assert.equal(core.listenEngine(none, true, 'server'), 'browser');
  assert.equal(core.listenEngine(none, false, 'server'), '');
  assert.equal(core.listenEngine(null, true, 'server'), 'browser');
});

test('the answer is read by the server when it has a voice, by the browser otherwise', () => {
  assert.equal(core.speakEngine({ speech: true }, true), 'server');
  assert.equal(core.speakEngine({ speech: true }, false), 'server');
  assert.equal(core.speakEngine({ speech: false }, true), 'browser');
  assert.equal(core.speakEngine(null, true), 'browser');
  assert.equal(core.speakEngine({ speech: false }, false), '');
});

test('level is the RMS of a frame', () => {
  assert.equal(core.level(new Float32Array(8)), 0);
  assert.equal(core.level(new Float32Array([0.5, -0.5, 0.5, -0.5])), 0.5);
  assert.equal(core.level(null), 0);
});
