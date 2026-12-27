// The radio list of the setup page.
const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const vm = require('node:vm');

const html = fs.readFileSync(__dirname + '/static/setup.html', 'utf8');
const source = html.slice(html.indexOf('function renderRigs()'), html.indexOf('async function choose('));

function shown(rigs, search) {
  const buttons = [];
  const box = { appendChild() {}, append: b => buttons.push(b.text), set innerHTML(_) {} };
  const element = () => ({ text: '', setAttribute() {}, append(...parts) { this.text = parts[0]; } });
  const context = vm.createContext({
    rigs, chosen: null, choose() {},
    $: s => (s === '#rigsearch' ? { value: search } : box),
    document: { createElement: element },
  });
  vm.runInContext(source + 'renderRigs();', context);
  return buttons;
}

// Hamlib lists by number, so the makers come one after another: Icom starts
// past the hundredth.
test('every radio is in the list without searching', () => {
  const rigs = Array.from({ length: 300 }, (_, i) => ({ model: i, mfg: i < 200 ? 'Yaesu' : 'Icom', name: 'R' + i, status: 'Stable' }));
  assert.strictEqual(shown(rigs, '').length, 300);
  assert.strictEqual(shown(rigs, 'icom').length, 100);
});
