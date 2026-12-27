const test = require('node:test');
const assert = require('node:assert');
const { station, offerMAC, answerMAC } = require('./static/pairing.js');
const v = require('../remote/testdata/mac.json'); // shared with the Go tests

test('the page computes the same pairing values as Rigway', async () => {
  assert.strictEqual(await station(v.secret), v.station);
  assert.strictEqual(await offerMAC(v.secret, v.offer), v.offerMAC);
  assert.strictEqual(await answerMAC(v.secret, v.offerMAC, v.answer), v.answerMAC);
});
