// The frequency dial under the number, and reading what is typed. Tested with
// node.

// dialTicks places a tick at every kHz around hz; the needle stays in the
// middle. Every fifth kHz is labelled.
function dialTicks(hz, spanHz = 25000) {
  if (!hz) return [];
  const low = hz - spanHz / 2, ticks = [];
  for (let f = Math.ceil(low / 1000) * 1000; f <= low + spanHz; f += 1000) {
    const pct = (f - low) * 100 / spanHz; // a number at the very edge is cut off
    ticks.push({ pct, label: f % 5000 === 0 && pct >= 4 && pct <= 96 ? String(f / 1000) : null });
  }
  return ticks;
}

// parseKHz reads a typed frequency. In English a comma before three digits
// groups thousands, as the page writes them; any other comma is a decimal one.
function parseKHz(text, lang) {
  let s = text.replace(/\s/g, '');
  if (lang !== 'hu') s = s.replace(/,(?=\d{3}(\D|$))/g, '');
  s = s.replace(',', '.');
  return /^\d+(\.\d*)?$/.test(s) ? Number(s) : NaN;
}

// sUnit names a strength given in dB relative to S9 (6 dB per unit).
function sUnit(db) {
  if (db === undefined || db === null) return '';
  if (db > 0) return 'S9+' + Math.round(db);
  return 'S' + Math.max(0, Math.round(9 + db / 6));
}

if (typeof module !== 'undefined') module.exports = { dialTicks, parseKHz, sUnit };
