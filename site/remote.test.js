// The phone page's side of the connection, against stand-ins for the
// signalling server and the browser's WebRTC.
const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const { takeSecret, dial } = require('./remote.js');
const pairing = require('../web/static/pairing.js');

const SECRET = 'AAECAwQFBgcICQoLDA0ODxAREhMUFRYXGBkaGxwdHh8';
// WebCrypto works on other threads, so this waits real time (the tests that
// mock setTimeout leave setImmediate and the clock alone).
const settle = async () => { const end = performance.now() + 50; while (performance.now() < end) await new Promise(r => setImmediate(r)); };

test('the secret from the link is kept and leaves the address bar', () => {
  const kept = {}, shown = [];
  const storage = { getItem: k => kept[k] ?? null, setItem: (k, v) => { kept[k] = v; } };
  const history = { replaceState: (_, __, url) => shown.push(url) };
  const at = hash => ({ hash, pathname: '/rigway/', search: '' });

  assert.strictEqual(takeSecret(at(''), storage, history), null);
  assert.strictEqual(takeSecret(at('#' + SECRET), storage, history), SECRET);
  assert.deepStrictEqual(kept, { 'rigway.secret': SECRET });
  assert.deepStrictEqual(shown, ['/rigway/']);
  assert.strictEqual(takeSecret(at(''), storage, history), SECRET, 'not remembered');
  assert.strictEqual(takeSecret(at('#nonsense'), storage, history), SECRET, 'junk replaced the pairing');
});

// setup gives dial a signalling server that answers with answer(offer), and a
// connection that opens nothing by itself.
function setup(answer) {
  const got = { fails: [], states: [], errors: [], hellos: [], sent: [], transceivers: [], replaced: [], tracks: [], audio: [] };
  const channel = { readyState: 'connecting', send: m => got.sent.push(JSON.parse(m)), close() {} };
  class Peer {
    constructor(config) { got.config = config; got.pc = this; this.iceGatheringState = 'complete'; this.connectionState = 'new'; }
    createDataChannel(label) { got.label = label; return channel; }
    addTransceiver(kind, init) {
      got.transceivers.push([kind, init.direction]);
      return { sender: { replaceTrack: async t => got.replaced.push(t) }, setCodecPreferences: c => { got.codecs = c; } };
    }
    async createOffer() { return { type: 'offer', sdp: 'offer sdp' }; }
    async setLocalDescription(d) { this.localDescription = d; }
    async setRemoteDescription(d) { got.remote = d; }
    addEventListener() {}
    close() { got.closed = true; }
  }
  let offer;
  const fetch = async (url, init) => {
    got.url = url;
    let body = {};
    if (url.includes('a=offer')) { offer = JSON.parse(init.body); got.offer = offer; body = { sid: 'S'.repeat(22) }; }
    else { const a = await answer(offer); if (a) body = { answer: a }; }
    return { ok: true, status: 200, json: async () => body };
  };
  const on = {
    hello: h => got.hellos.push(h), state: s => got.states.push(s), error: e => got.errors.push(e),
    fail: (key, args) => got.fails.push([key, args]), unsteady() {}, track: t => got.tracks.push(t),
    audio: there => got.audio.push(there),
  };
  const receive = m => channel.onmessage({ data: JSON.stringify(m) });
  const open = () => { channel.readyState = 'open'; channel.onopen(); };
  return { got, channel, receive, open, start: () => dial({ secret: SECRET, fetch, RTCPeerConnection: Peer, pairing, on, codecs: () => [{ mimeType: 'audio/opus' }, { mimeType: 'audio/PCMU' }] }) };
}

const good = async offer => ({ v: 1, sdp: 'answer sdp', mac: await pairing.answerMAC(SECRET, offer.mac, 'answer sdp') });

test('the offer is signed and the signed answer accepted', async () => {
  const s = setup(good);
  const link = s.start();
  await settle();
  assert.strictEqual(s.got.offer.mac, await pairing.offerMAC(SECRET, 'offer sdp'));
  assert.ok(s.got.url.startsWith('api.php?station=' + await pairing.station(SECRET)), s.got.url);
  assert.strictEqual(s.got.label, 'ctl');
  assert.deepStrictEqual(s.got.remote, { type: 'answer', sdp: 'answer sdp' });
  assert.strictEqual(link.send({ t: 'alive' }), false, 'sent before the channel opened');
  s.open();
  s.receive({ t: 'hello', v: 1, version: '0.2.0', you: 'remote:1' });
  s.receive({ t: 'state', state: { freq: 7074000 } });
  s.receive({ t: 'error', error: { code: 'ptt.busy' } });
  assert.strictEqual(link.send({ t: 'freq', hz: 14074000 }), true);
  assert.deepStrictEqual(s.got.sent, [{ t: 'freq', hz: 14074000 }]);
  assert.strictEqual(s.got.hellos[0].you, 'remote:1');
  assert.deepStrictEqual(s.got.states, [{ freq: 7074000 }]);
  assert.deepStrictEqual(s.got.errors, [{ code: 'ptt.busy' }]);
  assert.deepStrictEqual(s.got.fails, []);
  link.close();
});

test('an answer with a bad MAC is refused', async () => {
  const s = setup(async () => ({ v: 1, sdp: 'answer sdp', mac: 'forged' }));
  s.start();
  await settle();
  assert.strictEqual(s.got.remote, undefined, 'the forged answer was used');
  assert.ok(s.got.closed);
  assert.deepStrictEqual(s.got.fails.map(f => f[0]), ['ui.remote.bad_answer']);
});

test('another protocol version says which Rigway it is', async () => {
  const s = setup(good);
  s.start();
  await settle();
  s.open();
  s.receive({ t: 'hello', v: 2, version: '0.9.0', you: 'remote:1' });
  assert.deepStrictEqual(s.got.fails, [['ui.remote.version', { version: '0.9.0' }]]);
  assert.strictEqual(s.got.hellos.length, 0);
  assert.ok(s.got.closed);
});

test('no direct connection is told after 20 seconds', async t => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const s = setup(good);
  s.start();
  await settle();
  t.mock.timers.tick(19999); await settle();
  assert.deepStrictEqual(s.got.fails, []);
  t.mock.timers.tick(1); await settle();
  assert.deepStrictEqual(s.got.fails.map(f => f[0]), ['ui.remote.no_direct']);
});

test('silence from Rigway is told after 20 seconds', async t => {
  t.mock.timers.enable({ apis: ['setTimeout'] });
  const s = setup(async () => null);
  s.start();
  await settle();
  for (let i = 0; i < 20; i++) { t.mock.timers.tick(1000); await settle(); }
  assert.deepStrictEqual(s.got.fails.map(f => f[0]), ['ui.remote.no_answer']);
  assert.ok(s.got.closed);
});

test('a lost channel is told once', async () => {
  const s = setup(good);
  s.start();
  await settle();
  s.open();
  s.channel.onclose();
  s.got.pc.connectionState = 'failed';
  s.got.pc.onconnectionstatechange();
  assert.deepStrictEqual(s.got.fails.map(f => f[0]), ['ui.remote.lost']);
});

test('the offer has a place for sound, G.711 only', async () => {
  const s = setup(good);
  const link = s.start();
  await settle();
  assert.deepStrictEqual(s.got.transceivers, [['audio', 'sendrecv']]);
  assert.deepStrictEqual(s.got.codecs, [{ mimeType: 'audio/PCMU' }]);
  s.got.pc.ontrack({ track: 'the radio' });
  assert.deepStrictEqual(s.got.tracks, ['the radio']);
  link.talk('the microphone');
  link.talk(null);
  assert.deepStrictEqual(s.got.replaced, ['the microphone', null]);
  link.close();
});

test('news of the sound is passed on', async () => {
  const s = setup(good);
  const link = s.start();
  await settle();
  s.open();
  s.receive({ t: 'hello', v: 1, version: '0.3.0', you: 'remote:1', audio: false });
  s.receive({ t: 'audio', on: true });
  assert.deepStrictEqual(s.got.audio, [true]);
  link.close();
});

// The phone page carries the same controls as Rigway's own.
test('the two control pages have the same controls', () => {
  const controls = f => fs.readFileSync(__dirname + f, 'utf8').split('<!-- controls -->')[1].split('<!-- /controls -->')[0];
  assert.strictEqual(controls('/index.html'), controls('/../web/static/index.html'));
});
