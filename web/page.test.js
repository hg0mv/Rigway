// Runs the scripts of the control page against a stand-in for the browser, so
// that a name lost between them shows up here and not on the air.
const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const vm = require('node:vm');

const file = name => fs.readFileSync(__dirname + '/static/' + name, 'utf8');

// anything answers every property and call with something harmless, and
// remembers what was assigned.
function anything(own = {}) {
  const inner = new Proxy(function () {}, {
    get(_, p) {
      if (p in own) return own[p];
      if (p === 'then') return undefined;
      if (p === Symbol.toPrimitive) return () => 0;
      if (p === Symbol.iterator) return function* () {};
      return (own[p] = anything());
    },
    set(_, p, v) { own[p] = v; return true; },
    apply: () => anything(),
    construct: () => anything(),
  });
  return inner;
}

test('the microphone reaches the socket while the PTT is held, and only then', async () => {
  const elements = {}, listeners = {}, nodes = [], sent = [];
  const element = selector => (elements[selector] ||= anything({ value: '0', checked: false, open: false }));
  const document = anything({
    querySelector: element,
    querySelectorAll: () => [],
    addEventListener: (type, f) => { listeners[type] = f; },
    createElement: () => anything({ style: {}, dataset: {} }),
    documentElement: anything(),
    activeElement: null,
  });
  class Node { constructor() { this.port = { postMessage() {} }; nodes.push(this); } connect() {} }
  class Audio {
    constructor() { this.audioWorklet = { addModule: async () => {} }; }
    createAnalyser() { return anything(); }
    createGain() { return anything({ gain: {} }); }
    createMediaStreamSource() { return anything(); }
    close() {}
  }
  class Socket { constructor() { this.readyState = 1; } send(data) { sent.push(data); } close() {} }
  const context = vm.createContext({
    document, window: anything({ isSecureContext: true }), navigator: anything({ language: 'en', mediaDevices: { getUserMedia: async () => anything() } }),
    location: anything({ protocol: 'https:', host: 'x' }), localStorage: anything(), crypto: { randomUUID: () => 'id' },
    fetch: async () => ({ ok: true, json: async () => ({}) }), EventSource: class {}, WebSocket: Socket,
    AudioContext: Audio, AudioWorkletNode: Node, Blob: class {}, URL: { createObjectURL: () => 'blob:' },
    requestAnimationFrame() {}, matchMedia: () => anything(), getComputedStyle: () => anything({ getPropertyValue: () => '#000000' }),
    setTimeout: () => 0, setInterval: () => 0, clearInterval() {}, console, TextEncoder, Float32Array, Int16Array, Uint8Array,
    builtinDictionaries: { en: {}, hu: {} },
  });
  for (const name of ['i18n.js', 'dial.js', 'ptt.js', 'control.js', 'micdsp.js']) vm.runInContext(file(name), context);
  const html = file('index.html');
  vm.runInContext(html.slice(html.lastIndexOf('<script>') + 8, html.lastIndexOf('</script>')), context);

  const settle = () => new Promise(r => setImmediate(r));
  element('#mic').onchange({ target: { checked: true } });
  for (let i = 0; i < 5; i++) await settle();
  const capture = nodes.at(-1).port;
  const block = () => capture.onmessage({ data: new Float32Array(240).fill(0.1) });
  const space = type => listeners[type]({ code: 'Space', repeat: false, target: { tagName: 'BODY' }, preventDefault() {} });

  block();
  assert.strictEqual(sent.length, 0, 'sent without PTT');
  space('keydown'); await settle(); block();
  assert.strictEqual(sent.length, 1, 'nothing sent while the PTT is held');
  space('keyup'); await settle(); block();
  assert.strictEqual(sent.length, 1, 'sent after the PTT was let go');
});
