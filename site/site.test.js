// The built phone page, as it goes to the web hosting.
const test = require('node:test');
const assert = require('node:assert');
const fs = require('node:fs');
const os = require('node:os');
const path = require('node:path');
const crypto = require('node:crypto');
const { execFileSync } = require('node:child_process');

// A hosting was seen to have browsers keep .js and .css for a year, but not
// the pages: a new page then ran with the old scripts.
test('every script and style is asked for by its content', () => {
  const out = path.join(fs.mkdtempSync(path.join(os.tmpdir(), 'rigway-site-')), 'site');
  execFileSync('sh', [path.join(__dirname, '../deploy/site.sh'), out], { stdio: 'ignore' });
  const sum = f => crypto.createHash('sha256').update(fs.readFileSync(path.join(out, f))).digest('hex').slice(0, 12);
  for (const page of ['index.html', 'privacy.html']) {
    const refs = [...fs.readFileSync(path.join(out, page), 'utf8').matchAll(/(?:src|href)="([^"]+\.(?:js|css)[^"]*)"/g)].map(m => m[1]);
    assert.ok(refs.length, page + ' refers to nothing');
    for (const ref of refs) {
      const [file, query] = ref.split('?');
      assert.strictEqual(query, 'v=' + sum(file), page + ': ' + ref);
    }
  }
  fs.rmSync(path.dirname(out), { recursive: true, force: true });
});
