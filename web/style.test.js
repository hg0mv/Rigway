const test = require('node:test');
const assert = require('node:assert');
const css = require('node:fs').readFileSync(__dirname + '/static/style.css', 'utf8');

const vars = block => Object.fromEntries([...block.matchAll(/--([\w-]+):\s*(#[0-9a-f]{6})/gi)].map(m => [m[1], m[2]]));
const lum = hex => [1, 3, 5].map(i => parseInt(hex.slice(i, i + 2), 16) / 255)
  .map(c => c <= 0.04045 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4)
  .reduce((s, c, i) => s + c * [0.2126, 0.7152, 0.0722][i], 0);
const contrast = (a, b) => { const [x, y] = [lum(a), lum(b)].sort((m, n) => n - m); return (x + 0.05) / (y + 0.05); };

const [light, dark] = css.split('prefers-color-scheme: dark');
for (const [name, v] of [['light', vars(light)], ['dark', { ...vars(light), ...vars(dark.split('}')[0]) }]]) {
  test(`${name}: text colours meet WCAG AA`, () => {
    for (const [fg, bg] of [['ink', 'bg'], ['quiet', 'bg'], ['on-accent', 'accent'], ['on-onair', 'onair'], ['bad', 'bg'], ['ok', 'bg']]) {
      const c = contrast(v[fg], v[bg]);
      assert.ok(c >= 4.5, `${fg} on ${bg}: ${c.toFixed(2)}`);
    }
  });
}

// The setup page has an element with the id "ptt" too (a choice, not the key).
test('the big PTT button is styled on the control page only', () => {
  const stray = [...css.matchAll(/^[^{}@/]*#(ptt|msg)\b[^{}]*(?=\{)/gm)]
    .flatMap(m => m[0].split(',')).map(x => x.trim()).filter(x => /#(ptt|msg)\b/.test(x) && !x.startsWith('body.control') && !x.startsWith('body.onair'));
  assert.deepStrictEqual(stray, []);
});
