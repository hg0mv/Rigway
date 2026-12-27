// Holding the PTT. While it is held the server has to keep hearing from this
// page, or it releases the radio. Tested with node.

// pttKey returns ptt(on). send(body) posts {on} or {alive: true} and resolves
// to whether the server accepted it.
function pttKey(send, every = 1000) {
  let keyed = false, beats = null;
  const stop = () => { clearInterval(beats); beats = null; };
  return async function ptt(on) {
    if (on === keyed) return;
    keyed = on;
    stop();
    const ok = await send({ on });
    if (!on) return;
    if (!ok) { keyed = false; return; }
    if (!keyed || beats) return; // let go, or keyed again, while waiting
    beats = setInterval(async () => {
      if (!await send({ alive: true }) && keyed) { keyed = false; stop(); }
    }, every);
  };
}

if (typeof module !== 'undefined') module.exports = { pttKey };
