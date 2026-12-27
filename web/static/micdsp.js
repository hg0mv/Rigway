// Microphone processing for transmit. Laptop microphones deliver a quiet
// signal with a large DC offset when the browser's own processing is off.

// MicHighpass is a second order Butterworth high-pass. It is also copied
// into the capture worklet, so it must not depend on anything outside.
class MicHighpass {
  constructor(rate, cutoff) {
    const w = 2 * Math.PI * cutoff / rate, alpha = Math.sin(w) / Math.SQRT2, c = Math.cos(w), a0 = 1 + alpha;
    this.b0 = (1 + c) / 2 / a0; this.b1 = -(1 + c) / a0;
    this.a1 = -2 * c / a0; this.a2 = (1 - alpha) / a0;
    this.x1 = this.x2 = this.y1 = this.y2 = 0;
  }
  step(x) {
    const y = this.b0 * (x + this.x2) + this.b1 * this.x1 - this.a1 * this.y1 - this.a2 * this.y2;
    this.x2 = this.x1; this.x1 = x; this.y2 = this.y1; this.y1 = y;
    return y;
  }
}

// micBlock applies the gain (in dB) to a block of samples and returns the
// 16 bit PCM to send, the peak in dBFS and whether it had to be limited.
function micBlock(samples, gainDb) {
  const gain = Math.pow(10, gainDb / 20), pcm = new Int16Array(samples.length);
  let peak = 0;
  for (let i = 0; i < samples.length; i++) {
    const v = samples[i] * gain;
    peak = Math.max(peak, Math.abs(v));
    pcm[i] = Math.max(-1, Math.min(1, v)) * 32767;
  }
  return { pcm, peakDb: 20 * Math.log10(peak + 1e-6), clipped: peak > 1 };
}

// peakDb is the peak of 16 bit samples in dBFS.
function peakDb(pcm) {
  let peak = 0;
  for (let i = 0; i < pcm.length; i++) peak = Math.max(peak, Math.abs(pcm[i]));
  return 20 * Math.log10(peak / 32768 + 1e-6);
}

if (typeof module !== 'undefined') module.exports = { MicHighpass, micBlock, peakDb };
