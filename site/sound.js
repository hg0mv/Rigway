// The phone's sound: the radio through the page, the microphone to the radio
// while the PTT is held. Tested with node.

// phoneSound returns the sound of the page. env: {mediaDevices, AudioContext,
// MediaStream, player (an audio element), send(command), talk(track|null),
// level(peakDb), note(textKey or ''), changed(), frame(f)}.
function phoneSound(env) {
  let on = null, keyed = false, gainDb = 0, radio = null;

  // The microphone leaves the phone only while keyed.
  const attach = () => env.talk(on && keyed && on.out ? on.out : null);
  const volume = () => Math.pow(10, gainDb / 20);

  function play() {
    if (!on || !radio) return;
    env.player.srcObject = new env.MediaStream([radio]);
    env.player.play().catch(() => {}); // refused without a touch; the button was one
  }

  // start has to be called from a touch: browsers play and listen no other way.
  function start() {
    if (on) return;
    const mine = on = { context: new env.AudioContext(), stream: null, gain: null, out: null };
    mine.context.resume().catch(() => {});
    env.player.muted = keyed;
    play();
    env.send({ t: 'audio', on: true });
    env.note('');
    env.changed();
    listen(mine);
  }

  async function listen(mine) {
    let stream;
    try {
      stream = await env.mediaDevices.getUserMedia({ audio: { echoCancellation: false, noiseSuppression: false, autoGainControl: false } });
    } catch {
      if (on === mine) env.note('ui.remote.no_mic');
      return;
    }
    if (on !== mine) return stream.getTracks().forEach(t => t.stop());
    mine.stream = stream;
    // Unplugged, or the permission taken back.
    stream.getTracks().forEach(track => { track.onended = () => {
      if (on !== mine) return;
      mine.out = null;
      attach();
      env.note('ui.remote.no_mic');
      env.changed();
    }; });
    // As on Rigway's own page: the rumble and the offset off, then the gain.
    const c = mine.context, high = c.createBiquadFilter(), meter = c.createAnalyser(), to = c.createMediaStreamDestination();
    high.type = 'highpass'; high.frequency.value = 100;
    mine.gain = c.createGain(); mine.gain.gain.value = volume();
    meter.fftSize = 1024;
    c.createMediaStreamSource(stream).connect(high);
    high.connect(mine.gain); mine.gain.connect(meter); meter.connect(to);
    mine.out = to.stream.getAudioTracks()[0];
    attach();
    env.changed();
    watch(mine, meter, new Float32Array(meter.fftSize), -90);
  }

  // watch shows the level, also without PTT, so the gain can be set in advance.
  function watch(mine, meter, samples, held) {
    env.frame(() => {
      if (on !== mine) return;
      meter.getFloatTimeDomainData(samples);
      let peak = 0;
      for (const v of samples) peak = Math.max(peak, Math.abs(v));
      held = Math.max(20 * Math.log10(peak + 1e-6), held - 0.5);
      env.level(held);
      watch(mine, meter, samples, held);
    });
  }

  // wake starts again what a call or a locked screen has stopped.
  function wake() {
    if (!on) return;
    on.context.resume().catch(() => {});
    if (env.player.paused) play();
  }

  function stop() {
    if (!on) return;
    const { context, stream } = on;
    on = null;
    attach();
    env.send({ t: 'audio', on: false });
    if (stream) stream.getTracks().forEach(t => t.stop());
    context.close().catch(() => {});
    env.player.pause();
    env.note('');
    env.changed();
  }

  return {
    start, stop,
    key(down) { keyed = down; env.player.muted = down; wake(); attach(); },
    heard(track) { radio = track; play(); },
    gain(db) { gainDb = db; if (on && on.gain) on.gain.gain.value = volume(); },
    // away saves mobile data while the page cannot be seen.
    away(hidden) { if (!on) return; env.send({ t: 'audio', on: !hidden }); if (!hidden) wake(); },
    on: () => !!on,
    mic: () => !!(on && on.out),
  };
}

if (typeof module !== 'undefined') module.exports = { phoneSound };
