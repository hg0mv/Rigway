// Run with: node --test web/*.test.js
const test = require('node:test');
const assert = require('node:assert');
const { MicHighpass, micBlock, peakDb } = require('./static/micdsp.js');

const RATE = 48000;
const db = v => 20 * Math.log10(v + 1e-12);
const rms = a => Math.sqrt(a.reduce((s, v) => s + v * v, 0) / a.length);
const mean = a => a.reduce((s, v) => s + v, 0) / a.length;
const tone = (hz, amp, dc = 0) => Float32Array.from({ length: RATE }, (_, i) => dc + amp * Math.sin(2 * Math.PI * hz * i / RATE));
// The second half only, after the filter has settled.
const filtered = x => { const f = new MicHighpass(RATE, 100); return x.map(v => f.step(v)).slice(RATE / 2); };
const change = hz => db(rms(filtered(tone(hz, 0.1)))) - db(0.1 / Math.SQRT2);

test('removes the DC offset of a laptop microphone', () => {
  const y = filtered(tone(1000, 0.01, 0.09));
  assert.ok(Math.abs(mean(y)) < 1e-4, `maradék DC: ${mean(y)}`);
  assert.ok(Math.abs(db(rms(y)) - db(0.01 / Math.SQRT2)) < 0.2, 'a hasznos jel megmarad');
});

test('keeps the voice band and weakens mains hum', () => {
  assert.ok(Math.abs(change(300)) < 0.5, `300 Hz: ${change(300)} dB`);
  assert.ok(Math.abs(change(2500)) < 0.2, `2500 Hz: ${change(2500)} dB`);
  assert.ok(change(50) < -11, `50 Hz: ${change(50)} dB`);
});

test('applies the gain and reports the peak', () => {
  const r = micBlock(Float32Array.of(0.01, -0.02, 0), 20);
  assert.deepStrictEqual(Array.from(r.pcm), [3276, -6553, 0]);
  assert.ok(Math.abs(r.peakDb - db(0.2)) < 0.01, `${r.peakDb}`);
  assert.strictEqual(r.clipped, false);
});

test('limits instead of wrapping around, and says so', () => {
  const r = micBlock(Float32Array.of(0.5, -0.5), 20);
  assert.deepStrictEqual(Array.from(r.pcm), [32767, -32767]);
  assert.strictEqual(r.clipped, true);
});

test('reports the peak of received samples', () => {
  assert.ok(Math.abs(peakDb(Int16Array.of(0, -32768))) < 0.01);
  assert.ok(Math.abs(peakDb(Int16Array.of(16384, -100)) + 6.02) < 0.01);
  assert.ok(peakDb(new Int16Array(240)) <= -120);
});
