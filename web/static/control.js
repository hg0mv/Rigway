// The radio controls, the same on Rigway's own page and on the phone's. The
// page that uses them says how to reach the radio:
//   me()           the name this page has at the PTT
//   send(command)  {t:'freq',hz} {t:'mode',mode,passband} {t:'ptt',on} {t:'alive'};
//                  resolves to whether it was taken
//   onState(cb)    cb(state) whenever the radio's state changes
//   onError(cb)    cb(text) when something was refused
//   onKey(keyed)   optional: this page's key went down or up
// Needs i18n.js, dial.js and ptt.js, and initI18n() done.
function startControls(transport) {
  const $ = s => document.querySelector(s);
  const bands = [["160m",1840000],["80m",3573000],["40m",7074000],["30m",10136000],["20m",14074000],["17m",18100000],["15m",21074000],["12m",24915000],["10m",28074000],["6m",50313000],["2m",144174000]];
  const modes = [["USB",0],["LSB",0],["CW",500],["PKTUSB",3000],["AM",0],["FM",0]];
  let state = {};
  // S-meter scale: dB relative to S9, 6 dB per S-unit, shown from -54 dB to +60 dB.
  const sPct = db => Math.max(0, Math.min(100, (db + 54) / 114 * 100));
  for (const [t, db] of [["S1",-48],["S3",-36],["S5",-24],["S7",-12],["S9",0],["+20",20],["+40",40],["+60",60]]) {
    const e = document.createElement('span'); e.textContent = t; e.style.left = sPct(db) + '%'; $('#mscale').append(e);
  }

  const edges = { '160m': [1800, 2000], '80m': [3500, 4000], '40m': [7000, 7300], '30m': [10100, 10150], '20m': [14000, 14350], '17m': [18068, 18168], '15m': [21000, 21450], '12m': [24890, 24990], '10m': [28000, 29700], '6m': [50000, 54000], '2m': [144000, 148000] };
  const bandOf = hz => Object.keys(edges).find(b => hz >= edges[b][0] * 1000 && hz <= edges[b][1] * 1000) || '';
  function renderDial(hz) {
    $('#dial').replaceChildren(...dialTicks(hz).map(k => {
      const e = document.createElement('span'); e.style.left = k.pct + '%';
      if (k.label) e.dataset.label = k.label;
      return e;
    }));
  }
  function msg(t) { $('#msg').textContent = t || ''; if (t) setTimeout(() => { if ($('#msg').textContent === t) $('#msg').textContent = ''; }, 4000); }
  const setFreq = hz => transport.send({ t: 'freq', hz: Math.round(hz) });

  for (const [name, hz] of bands) {
    const b = document.createElement('button'); b.textContent = name; b.className = 'choice'; b.dataset.band = name; b.onclick = () => setFreq(hz); $('#bands').append(b);
  }
  for (const [m, pb] of modes) {
    const b = document.createElement('button'); b.textContent = m; b.dataset.mode = m; b.className = 'choice';
    b.onclick = () => transport.send({ t: 'mode', mode: m, passband: pb }); $('#modes').append(b);
  }
  function stepOf(v) { const s = Number($('#step').value); return v === 's' ? s : v === '-s' ? -s : Number(v); }
  document.querySelectorAll('[data-step]').forEach(b => b.onclick = () => state.freq && setFreq(state.freq + stepOf(b.dataset.step)));
  for (const tuned of [$('#freq'), $('#dial')]) tuned.addEventListener('wheel', e => { e.preventDefault(); if (!state.freq) return; const s = Number($('#step').value); setFreq(state.freq + (e.deltaY < 0 ? s : -s)); }, { passive: false });
  function go() { const v = parseKHz($('#khz').value, lang); if (!isNaN(v)) setFreq(v * 1000); }
  $('#go').onclick = go; $('#khz').addEventListener('keydown', e => { if (e.key === 'Enter') go(); });

  // PTT: hold the button or the space bar.
  const ptt = pttKey(body => transport.send(body.alive ? { t: 'alive' } : { t: 'ptt', on: body.on }), 1000,
    keyed => { if (transport.onKey) transport.onKey(keyed); });
  const pttBtn = $('#ptt');
  pttBtn.addEventListener('pointerdown', e => { pttBtn.setPointerCapture(e.pointerId); ptt(true); });
  ['pointerup', 'pointercancel'].forEach(ev => pttBtn.addEventListener(ev, () => ptt(false)));
  // Space transmits, except where it belongs to the control in focus.
  const ownsSpace = e => e.tagName === 'INPUT' || e.tagName === 'SUMMARY';
  document.addEventListener('keydown', e => { if (e.code === 'Space' && !ownsSpace(e.target) && !e.repeat) { e.preventDefault(); ptt(true); } });
  document.addEventListener('keyup', e => { if (e.code === 'Space') { if (e.target.tagName !== 'SUMMARY') e.preventDefault(); ptt(false); } });
  window.addEventListener('blur', () => ptt(false));

  function render(s) {
    state = s;
    $('#conn').classList.toggle('on', !!s.connected);
    delete $('#conntext').dataset.i18n;
    $('#conntext').textContent = s.connected ? t('ui.connected') : t('ui.disconnected') + (s.error ? ': ' + tm(s.error) : '');
    $('#cat').textContent = t('ui.cat', { n: s.catClients || 0 });
    $('#freq').textContent = fmtKHz(s.freq, lang);
    renderDial(s.freq);
    const band = s.freq ? bandOf(s.freq) : '';
    $('#modeline').textContent = [band, s.mode, s.passband ? s.passband + ' Hz' : ''].filter(Boolean).join(' · ') || '–';
    document.querySelectorAll('[data-mode]').forEach(b => b.setAttribute('aria-pressed', b.dataset.mode === s.mode));
    document.querySelectorAll('[data-band]').forEach(b => b.setAttribute('aria-pressed', b.dataset.band === band));
    $('#smeter').style.width = (s.strength === undefined ? 0 : sPct(s.strength)) + '%';
    $('#sval').textContent = sUnit(s.strength);
    // On a phone the rows scroll: keep the chosen band and mode in sight.
    for (const row of [$('#bands'), $('#modes')]) {
      const chosen = row.querySelector('[aria-pressed=true]');
      if (chosen && row.dataset.shown !== chosen.textContent) {
        row.dataset.shown = chosen.textContent;
        row.scrollLeft += chosen.getBoundingClientRect().left - row.getBoundingClientRect().left - (row.clientWidth - chosen.offsetWidth) / 2;
      }
    }
    document.body.classList.toggle('onair', !!s.ptt);
    const mine = s.pttOwner === transport.me();
    delete $('#pttsub').dataset.i18n;
    $('#pttmain').textContent = s.ptt ? t('ui.ptt.tx') : 'PTT';
    $('#pttsub').textContent = !s.ptt ? t('ui.ptt.hold') : mine ? t('ui.ptt.release') : t('ui.ptt.other', { owner: s.pttOwner || t('ui.ptt.radio') });
  }

  transport.onError(msg);
  transport.onState(render);
  return { ptt, msg };
}
