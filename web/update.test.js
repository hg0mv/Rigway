// The new-release part of the setup page.
const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const vm = require('node:vm');

const html = fs.readFileSync(__dirname + '/static/setup.html', 'utf8');

// updates runs the page's showUpdates and gives what the state line says, and
// whether another look is planned.
function updates(state) {
  const line = { parts: [], className: '', set textContent(v) { this.parts = v ? [{ textContent: v }] : []; }, replaceChildren(...p) { this.parts = p; } };
  const later = [];
  const context = vm.createContext({
    $: s => (s === '#updatestate' ? line : {}),
    document: { createElement: () => ({}), createTextNode: textContent => ({ textContent }) },
    t: (key, args) => key + (args && args.version ? ' ' + args.version : ''), tm: m => m.code,
    setTimeout: f => later.push(f), clearTimeout() {}, getJSON: async () => state, fetch() {}, errorText() {},
  });
  const from = html.indexOf('// A newer release:'), to = html.indexOf("$('#updateon').onchange");
  vm.runInContext('(function(){' + html.slice(from, to) + 'globalThis.show = showUpdates; })()', context);
  context.show(state);
  return { text: line.parts.map(p => (p.textContent || '').trim() + (p.className ? ' [' + p.className + ']' : '')).filter(Boolean).join('|'), again: later.length };
}

test('a known release and a failed check are both told', () => {
  const s = updates({ enabled: true, checking: false, version: '0.4.1', url: 'u', error: { code: 'update.failed' } });
  assert.strictEqual(s.text, 'ui.update.out 0.4.1|update.failed [bad]');
});

test('nothing is claimed while the check is running', () => {
  const s = updates({ enabled: true, checking: true, version: '', url: '', error: null });
  assert.strictEqual(s.text, 'ui.update.checking');
  assert.strictEqual(s.again, 1, 'the page does not look again');
  assert.strictEqual(updates({ enabled: true, checking: false, version: '', url: '', error: null }).text, 'ui.update.current');
});
