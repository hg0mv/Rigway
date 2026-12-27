const test = require('node:test');
const assert = require('node:assert');
const { pttKey } = require('./static/ptt.js');

const settle = () => new Promise(r => setImmediate(r));
function setup(t, accept = () => true) {
  t.mock.timers.enable({ apis: ['setInterval'] });
  const sent = [];
  const ptt = pttKey(async body => { sent.push(body); return accept(body); });
  const wait = async ms => { for (; ms > 0; ms -= 1000) { t.mock.timers.tick(1000); await settle(); } };
  return { sent, ptt, wait };
}

test('a held key beats every second until it is let go', async t => {
  const { sent, ptt, wait } = setup(t);
  await ptt(true); await wait(3000); await ptt(false); await wait(3000);
  assert.deepStrictEqual(sent, [{ on: true }, { alive: true }, { alive: true }, { alive: true }, { on: false }]);
});

test('a refused key does not beat and can be pressed again', async t => {
  const { sent, ptt, wait } = setup(t, () => false);
  await ptt(true); await wait(2000); await ptt(true);
  assert.deepStrictEqual(sent, [{ on: true }, { on: true }]);
});

test('a refused beat ends the beating and sends nothing else', async t => {
  const { sent, ptt, wait } = setup(t, body => !body.alive);
  await ptt(true); await wait(3000);
  assert.deepStrictEqual(sent, [{ on: true }, { alive: true }]);
  await ptt(true); // the button was not let go, but the next press must key
  assert.deepStrictEqual(sent.at(-1), { on: true });
});

test('pressing a held key again sends nothing', async t => {
  const { sent, ptt } = setup(t);
  await ptt(true); await ptt(true);
  assert.deepStrictEqual(sent, [{ on: true }]);
});

test('let go before the answer came: no beats', async t => {
  const { sent, ptt, wait } = setup(t);
  const down = ptt(true), up = ptt(false);
  await down; await up; await wait(3000);
  assert.deepStrictEqual(sent, [{ on: true }, { on: false }]);
});

test('a late refusal of the last press does not end the next one', async t => {
  t.mock.timers.enable({ apis: ['setInterval'] });
  const sent = []; let refuseBeat;
  const ptt = pttKey(body => {
    sent.push(body);
    if (body.alive && !refuseBeat) return new Promise(r => { refuseBeat = () => r(false); });
    return Promise.resolve(true);
  });
  const tick = async () => { t.mock.timers.tick(1000); await settle(); };
  await ptt(true); await tick();          // this beat stays unanswered
  await ptt(false); await ptt(true);
  refuseBeat(); await settle(); await tick();
  assert.deepStrictEqual(sent.at(-1), { alive: true });
  await ptt(false);
  assert.deepStrictEqual(sent.at(-1), { on: false });
});

test('a refused second press leaves no beats behind', async t => {
  t.mock.timers.enable({ apis: ['setInterval'] });
  const sent = [], answer = [];
  const ptt = pttKey(body => {
    sent.push(body);
    return body.on ? new Promise(r => answer.push(r)) : Promise.resolve(true);
  });
  ptt(true); ptt(false); ptt(true);
  answer[0](true); await settle(); answer[1](false); await settle();
  const before = sent.length;
  t.mock.timers.tick(3000); await settle();
  assert.strictEqual(sent.length, before);
});

test('letting go after a refused beat still releases', async t => {
  const { sent, ptt, wait } = setup(t, body => !body.alive);
  await ptt(true); await wait(1000); await ptt(false);
  assert.deepStrictEqual(sent.at(-1), { on: false });
});

test('changed tells every change of the key', async t => {
  t.mock.timers.enable({ apis: ['setInterval'] });
  const told = [];
  let accept = true;
  const ptt = pttKey(async () => accept, 1000, on => told.push(on));
  await ptt(true); await ptt(false);
  accept = false;
  await ptt(true);
  assert.deepStrictEqual(told, [true, false, true, false]);
});
