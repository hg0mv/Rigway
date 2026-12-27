// The phone's sound, against stand-ins for the browser.
const test = require('node:test');
const assert = require('node:assert');
const { phoneSound } = require('./sound.js');

const settle = () => new Promise(r => setImmediate(r));

// setup gives a sound whose microphone is granted when allow() is called, or
// at once; refuse makes it denied.
function setup({ refuse = false, later = false } = {}) {
  const got = { sent: [], talk: [], notes: [], asked: [], stopped: 0, contexts: 0, closed: 0, played: 0, resumed: 0 };
  const node = () => ({ connect() {}, frequency: {}, gain: {}, fftSize: 0, getFloatTimeDomainData() {} });
  class Context {
    constructor() { got.contexts++; }
    async resume() { got.resumed++; }
    async close() { got.closed++; }
    createMediaStreamSource() { return node(); }
    createBiquadFilter() { return (got.filter = node()); }
    createGain() { return (got.gain = node()); }
    createAnalyser() { return node(); }
    createMediaStreamDestination() { return { stream: { getAudioTracks: () => ['processed'] } }; }
  }
  let allow;
  const track = { stop: () => got.stopped++ };
  const stream = { getTracks: () => [track] };
  const mediaDevices = {
    getUserMedia: c => {
      got.asked.push(c);
      if (refuse) return Promise.reject(new Error('NotAllowedError'));
      return later ? new Promise(r => { allow = () => r(stream); }) : Promise.resolve(stream);
    },
  };
  const player = { muted: false, async play() { got.played++; }, pause() {} };
  const sound = phoneSound({
    mediaDevices, AudioContext: Context, MediaStream: class { constructor(t) { this.tracks = t; } }, player,
    send: c => got.sent.push(c), talk: t => got.talk.push(t), level() {}, note: k => got.notes.push(k), changed() {}, frame() {},
  });
  return { got, sound, player, track, allow: () => allow() };
}

test('start asks for the radio\'s sound and the raw microphone', async () => {
  const { got, sound, player } = setup();
  sound.heard('the radio');
  sound.start(); await settle();
  assert.deepStrictEqual(got.sent, [{ t: 'audio', on: true }]);
  assert.deepStrictEqual(got.asked, [{ audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: false } }]);
  assert.deepStrictEqual(player.srcObject.tracks, ['the radio']);
  assert.strictEqual(got.played, 1);
  assert.strictEqual(got.filter.frequency.value, 100);
  sound.gain(20);
  assert.strictEqual(got.gain.gain.value, 10);
});

test('the microphone goes out only while keyed', async () => {
  const { got, sound, player } = setup();
  sound.start(); await settle();
  assert.strictEqual(got.talk.at(-1), null);
  sound.key(true);
  assert.strictEqual(got.talk.at(-1), 'processed');
  assert.strictEqual(player.muted, true);
  sound.key(false);
  assert.strictEqual(got.talk.at(-1), null);
  assert.strictEqual(player.muted, false);
});

test('no microphone: listening still works', async () => {
  const { got, sound } = setup({ refuse: true });
  sound.start(); await settle();
  assert.strictEqual(got.notes.at(-1), 'ui.remote.no_mic');
  assert.strictEqual(sound.on(), true);
  sound.key(true);
  assert.deepStrictEqual(got.talk.filter(Boolean), []);
});

test('permission after keying attaches the microphone', async () => {
  const { got, sound, allow } = setup({ later: true });
  sound.start(); await settle();
  sound.key(true);
  assert.deepStrictEqual(got.talk.filter(Boolean), []);
  allow(); await settle();
  assert.strictEqual(got.talk.at(-1), 'processed');
});

test('stop ends the microphone and the context', async () => {
  const { got, sound } = setup();
  sound.start(); await settle();
  sound.key(true);
  sound.stop();
  assert.strictEqual(got.stopped, 1);
  assert.strictEqual(got.closed, 1);
  assert.strictEqual(got.talk.at(-1), null);
  assert.deepStrictEqual(got.sent.at(-1), { t: 'audio', on: false });
  assert.strictEqual(sound.on(), false);
});

test('stop before the permission came still ends the microphone', async () => {
  const { got, sound, allow } = setup({ later: true });
  sound.start(); await settle();
  sound.stop();
  allow(); await settle();
  assert.strictEqual(got.stopped, 1);
  assert.deepStrictEqual(got.talk.filter(Boolean), []);
});

test('two starts make one microphone', async () => {
  const { got, sound } = setup({ later: true });
  sound.start(); sound.start(); await settle();
  assert.strictEqual(got.asked.length, 1);
  assert.strictEqual(got.contexts, 1);
});

test('a page put away gets no sound until it is back', async () => {
  const { got, sound } = setup();
  sound.away(true);
  assert.deepStrictEqual(got.sent, [], 'asked while off');
  sound.start(); await settle();
  sound.away(true);
  sound.away(false);
  assert.deepStrictEqual(got.sent.map(c => c.on), [true, false, true]);
});

// iOS stops audio for a call or a locked screen and does not start it again.
test('coming back and keying wake the audio up', async () => {
  const { got, sound, player } = setup();
  sound.start(); await settle();
  player.paused = true;
  sound.away(true);
  let { resumed, played } = got;
  sound.away(false);
  assert.strictEqual(got.resumed, resumed + 1);
  assert.strictEqual(got.played, played);        // no radio track yet, nothing to play
  sound.heard('the radio');
  player.paused = true;
  ({ resumed, played } = got);
  sound.key(true);
  assert.strictEqual(got.resumed, resumed + 1);
  assert.strictEqual(got.played, played + 1);
});

test('a microphone that goes away is told and not sent', async () => {
  const { got, sound, track } = setup();
  sound.start(); await settle();
  sound.key(true);
  track.onended();
  assert.strictEqual(got.talk.at(-1), null);
  assert.strictEqual(got.notes.at(-1), 'ui.remote.no_mic');
  assert.strictEqual(sound.mic(), false);
});
