const test = require('node:test');
const assert = require('node:assert');
const { pickLang, translate, message, fmtKHz } = require('./static/i18n.js');

test('the saved choice wins, otherwise the browser language decides', () => {
  assert.strictEqual(pickLang(null, 'hu-HU'), 'hu');
  assert.strictEqual(pickLang(null, 'de'), 'en');
  assert.strictEqual(pickLang(null, undefined), 'en');
  assert.strictEqual(pickLang('en', 'hu'), 'en');
  assert.strictEqual(pickLang('xx', 'hu'), 'hu');
});

test('an unknown key stays visible and arguments are not interpreted', () => {
  assert.strictEqual(translate({}, 'a.b'), 'a.b');
  assert.strictEqual(translate({ k: 'x {n}' }, 'k', { n: '<b> $&' }), 'x <b> $&');
});

test('messages are translated with their cause, unknown ones show their text', () => {
  const d = { 'state.retrying': 'újra: {cause}', 'rig.exited': 'kilépett' };
  assert.strictEqual(message({}, { code: 'q', text: 'boom' }), 'boom');
  assert.strictEqual(message(d, { text: 'Hamlib says' }), 'Hamlib says');
  assert.strictEqual(message(d, { code: 'state.retrying', cause: { code: 'rig.exited', text: 'exited' }, text: 'x' }), 'újra: kilépett');
  assert.strictEqual(message(d, undefined), '');
});

test('frequencies are kHz in the reader\'s notation', () => {
  assert.strictEqual(fmtKHz(7093000, 'hu'), '7\u00a0093,00');
  assert.strictEqual(fmtKHz(144174000, 'en'), '144,174.00');
  assert.strictEqual(fmtKHz(475000, 'hu'), '475,00');
  assert.strictEqual(fmtKHz(0, 'en'), '–');
  assert.strictEqual(fmtKHz(undefined, 'en'), '–');
});
