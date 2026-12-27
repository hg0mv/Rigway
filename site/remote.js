// The phone's end of the connection: it offers through the signalling script,
// believes only an answer made with the pairing secret, and then talks to
// Rigway over a data channel. Tested with node.

const SECRET_KEY = 'rigway.secret';
const STUN = 'stun:stun.l.google.com:19302';
const PROTOCOL = 1;

// takeSecret keeps the secret of a pairing link and takes it out of the
// address bar; without one it returns what was kept before, or null.
function takeSecret(location, storage, history) {
  const hash = location.hash.slice(1);
  if (/^[A-Za-z0-9_-]{43}$/.test(hash)) {
    history.replaceState(null, '', location.pathname + location.search);
    try { storage.setItem(SECRET_KEY, hash); } catch { return hash; } // not remembered
    return hash;
  }
  try { return storage.getItem(SECRET_KEY); } catch { return null; }
}

// dial connects to Rigway. o: {secret, fetch, RTCPeerConnection, pairing,
// codecs() → what the browser can receive,
// on: {hello, state, error, audio(there), unsteady, track, fail(textKey, args)}}. It returns
// {send(command) → whether it went out, talk(track or null), close()}. fail is called once, and the
// connection is closed by then.
function dial(o) {
  let pc = null, channel = null, voice = null, done = false, ready = false;
  const timers = new Set();
  const later = (f, ms) => { const id = setTimeout(() => { timers.delete(id); f(); }, ms); timers.add(id); return id; };
  const sleep = ms => new Promise(r => later(r, ms));
  const forget = id => { clearTimeout(id); timers.delete(id); };

  function close() {
    done = true; ready = false;
    timers.forEach(clearTimeout); timers.clear();
    if (channel) channel.close();
    if (pc) pc.close();
  }
  function fail(key, args) {
    if (done) return;
    close();
    o.on.fail(key, args);
  }

  async function signal(query, body) {
    const url = 'api.php?station=' + await o.pairing.station(o.secret) + '&' + query;
    const r = await o.fetch(url, body ? { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(body) } : { cache: 'no-store' });
    if (!r.ok) throw new Error('HTTP ' + r.status);
    return r.json();
  }

  function hear(data) {
    let m;
    try { m = JSON.parse(data); } catch { return; }
    if (done) return;
    if (m.t === 'hello') {
      if (m.v !== PROTOCOL) return fail('ui.remote.version', { version: m.version });
      ready = true;
      o.on.hello(m);
    } else if (ready && m.t === 'state') o.on.state(m.state);
    else if (ready && m.t === 'audio') o.on.audio(m.on);
    else if (ready && m.t === 'error') o.on.error(m.error);
  }

  async function run() {
    pc = new o.RTCPeerConnection({ iceServers: [{ urls: STUN }] });
    let direct = null; // the timer of the connection itself
    channel = pc.createDataChannel('ctl');
    // The place for the sound, taken now so that nothing has to be agreed
    // again when it is turned on. G.711 is what Rigway speaks.
    voice = pc.addTransceiver('audio', { direction: 'sendrecv' });
    const g711 = (o.codecs ? o.codecs() : []).filter(c => c.mimeType.toLowerCase() === 'audio/pcmu');
    if (g711.length && voice.setCodecPreferences) voice.setCodecPreferences(g711);
    pc.ontrack = e => o.on.track(e.track);
    channel.onopen = () => forget(direct);
    channel.onmessage = e => hear(e.data);
    channel.onclose = () => fail('ui.remote.lost');
    pc.onconnectionstatechange = () => {
      if (pc.connectionState === 'failed') fail(ready ? 'ui.remote.lost' : 'ui.remote.no_direct');
      else if (pc.connectionState === 'disconnected') o.on.unsteady();
    };

    // The offer goes out whole, with every address found within a few seconds.
    await pc.setLocalDescription(await pc.createOffer());
    if (pc.iceGatheringState !== 'complete') {
      await new Promise(gathered => {
        pc.addEventListener('icegatheringstatechange', () => { if (pc.iceGatheringState === 'complete') gathered(); });
        later(gathered, 5000);
      });
    }
    const sdp = pc.localDescription.sdp;
    const mac = await o.pairing.offerMAC(o.secret, sdp);
    const { sid } = await signal('a=offer', { v: PROTOCOL, sdp, mac });

    const patience = later(() => fail('ui.remote.no_answer'), 20000);
    let answer;
    while (!done) {
      ({ answer } = await signal('a=answer&sid=' + encodeURIComponent(sid)));
      if (answer) break;
      await sleep(1000);
    }
    if (done) return;
    forget(patience);
    if (answer.mac !== await o.pairing.answerMAC(o.secret, mac, answer.sdp)) return fail('ui.remote.bad_answer');
    await pc.setRemoteDescription({ type: 'answer', sdp: answer.sdp });
    if (channel.readyState !== 'open') direct = later(() => fail('ui.remote.no_direct'), 20000);
  }
  run().catch(e => fail('ui.remote.server', { cause: e.message }));

  return {
    send(command) {
      if (!ready || channel.readyState !== 'open') return false;
      channel.send(JSON.stringify(command));
      return true;
    },
    talk(track) { if (voice && !done) voice.sender.replaceTrack(track).catch(() => {}); },
    close,
  };
}

if (typeof module !== 'undefined') module.exports = { takeSecret, dial, SECRET_KEY };
