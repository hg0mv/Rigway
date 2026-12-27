// The phone's half of remote/pairing.go: the secret from the link proves to
// each side who the other is, without the signalling server seeing it.

const bytes = text => new TextEncoder().encode(text);
const fromB64 = s => Uint8Array.from(atob(s.replace(/-/g, '+').replace(/_/g, '/')), c => c.charCodeAt(0));
const toB64 = a => btoa(String.fromCharCode(...a)).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');

async function hmac(key, text) {
  const k = await crypto.subtle.importKey('raw', key, { name: 'HMAC', hash: 'SHA-256' }, false, ['sign']);
  return new Uint8Array(await crypto.subtle.sign('HMAC', k, bytes(text)));
}

const station = async secret => toB64((await hmac(fromB64(secret), 'rigway-station-v1')).slice(0, 16));
const signed = async (secret, text) => toB64(await hmac(await hmac(fromB64(secret), 'rigway-signal-v1'), text));
const offerMAC = (secret, sdp) => signed(secret, 'offer\n1\n' + sdp);
const answerMAC = (secret, offer, sdp) => signed(secret, 'answer\n1\n' + offer + '\n' + sdp);

if (typeof module !== 'undefined') module.exports = { station, offerMAC, answerMAC };
