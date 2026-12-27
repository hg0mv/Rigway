const test = require('node:test');
const assert = require('node:assert');
const { dialTicks, parseKHz, sUnit } = require('./static/dial.js');

test('the dial is centred on the frequency and moves with it', () => {
  const ticks = dialTicks(7093000);
  assert.ok(ticks[0].pct >= 0 && ticks.at(-1).pct <= 100);
  const at = (list, label) => list.find(k => k.label === label).pct;
  assert.strictEqual(at(ticks, '7095'), 58);
  assert.ok(at(dialTicks(7093010), '7095') < 58);
  assert.strictEqual(ticks.filter(k => k.label).length, 4); // 7105 is at the edge, where it would be cut off
});

test('no frequency, no dial', () => {
  assert.deepStrictEqual(dialTicks(0), []);
  assert.deepStrictEqual(dialTicks(undefined), []);
});

test('typed frequencies are read in the notation on the page', () => {
  assert.strictEqual(parseKHz('14074', 'en'), 14074);
  assert.strictEqual(parseKHz('7,093.00', 'en'), 7093);
  assert.strictEqual(parseKHz('144,174', 'en'), 144174);
  assert.strictEqual(parseKHz('14074,5', 'en'), 14074.5);
  assert.strictEqual(parseKHz('7\u00a0093,00', 'hu'), 7093);
  assert.strictEqual(parseKHz('14 074,5', 'hu'), 14074.5);
  assert.strictEqual(parseKHz('14074.5', 'hu'), 14074.5);
  assert.ok(Number.isNaN(parseKHz('', 'en')));
  assert.ok(Number.isNaN(parseKHz('abc', 'hu')));
});

test('signal strength in S units', () => {
  assert.strictEqual(sUnit(0), 'S9');
  assert.strictEqual(sUnit(-12), 'S7');
  assert.strictEqual(sUnit(20), 'S9+20');
  assert.strictEqual(sUnit(-90), 'S0');
  assert.strictEqual(sUnit(undefined), '');
});
