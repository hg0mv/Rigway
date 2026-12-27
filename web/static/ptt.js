// Holding the PTT. While it is held the server has to keep hearing from this
// page, or it releases the radio. Tested with node.

// pttKey returns ptt(on); ptt.keyed() tells whether the key is down, and
// changed(keyed) is told each time that changes. send(body) posts {on} or
// {alive: true} and resolves to whether the server accepted it.
function pttKey(send, every = 1000, changed = () => {}) {
  // keyed: the key is down and transmitting. owed: the server may think we
  // transmit, so letting go has to say so. Answers to an earlier press are
  // told apart by its number and ignored.
  let keyed = false, owed = false, press = 0, beats = null;
  const key = on => { if (keyed !== on) { keyed = on; changed(on); } };
  const stop = () => { clearInterval(beats); beats = null; };
  async function ptt(on) {
    if (on ? keyed : !owed) return;
    const mine = ++press;
    owed = on;
    key(on);
    stop();
    const ok = await send({ on });
    if (!on || mine !== press) return;
    if (!ok) { owed = false; key(false); return; }
    beats = setInterval(async () => {
      if (!await send({ alive: true }) && mine === press) { key(false); stop(); }
    }, every);
  }
  ptt.keyed = () => keyed;
  return ptt;
}

if (typeof module !== 'undefined') module.exports = { pttKey };
