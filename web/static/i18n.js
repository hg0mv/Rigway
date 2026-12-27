// The two languages of the pages. The texts are in /lang/<lang>.json, which
// the server's messages use too. The pure parts are tested with node.

function pickLang(saved, navLang) {
  if (saved === 'hu' || saved === 'en') return saved;
  return /^hu/i.test(navLang || '') ? 'hu' : 'en';
}

// A missing text shows its key; arguments are inserted as they are.
function translate(dict, key, args) {
  const s = Object.hasOwn(dict, key) ? dict[key] : key;
  return s.replace(/\{(\w+)\}/g, (all, name) => (args && Object.hasOwn(args, name) ? args[name] : all));
}

// message puts a server message ({code, args, cause, text}) into words. What
// has no known code (a text from Hamlib or the system) is shown as it is.
function message(dict, m) {
  if (!m) return '';
  if (!m.code || !Object.hasOwn(dict, m.code)) return m.text || m.code || '';
  const args = { ...m.args };
  if (m.cause) args.cause = message(dict, m.cause);
  return translate(dict, m.code, args);
}

function fmtKHz(hz, lang) {
  if (!hz) return '–';
  const tens = Math.round(hz / 10);
  const whole = String(Math.floor(tens / 100)).replace(/\B(?=(\d{3})+$)/g, lang === 'hu' ? '\u00a0' : ',');
  return whole + (lang === 'hu' ? ',' : '.') + String(tens % 100).padStart(2, '0');
}

let lang = 'en';
let dictionary = {};
const t = (key, args) => translate(dictionary, key, args);
const tm = m => message(dictionary, m);

// errorText reads a refused request: a message, or plain text.
async function errorText(response) {
  const body = (await response.text()).trim();
  try {
    const m = JSON.parse(body);
    if (m && typeof m.text === 'string') return tm(m);
  } catch { /* plain text */ }
  return body || response.statusText;
}

function applyI18n() {
  for (const e of document.querySelectorAll('[data-i18n]')) e.textContent = t(e.dataset.i18n);
  for (const [attr, name] of [['placeholder', 'i18nPlaceholder'], ['aria-label', 'i18nAriaLabel'], ['title', 'i18nTitle']]) {
    for (const e of document.querySelectorAll(`[data-i18n-${attr}]`)) e.setAttribute(attr, t(e.dataset[name]));
  }
}

// initI18n resolves once the dictionary has loaded or failed to load. The
// page works either way: its own English texts stay, and loading goes on.
function initI18n() {
  let saved = null;
  try { saved = localStorage.getItem('lang'); } catch { /* storage is off */ }
  lang = pickLang(saved, navigator.language);
  document.documentElement.lang = lang;
  for (const b of document.querySelectorAll('[data-lang]')) {
    b.setAttribute('aria-pressed', b.dataset.lang === lang);
    b.onclick = () => {
      if (b.dataset.lang === lang) return;
      try { localStorage.setItem('lang', b.dataset.lang); } catch { return; }
      location.reload(); // also ends transmitting and the sound
    };
  }
  const load = () => fetch(`/lang/${lang}.json`)
    .then(r => { if (!r.ok) throw new Error(r.status); return r.json(); })
    .then(d => { dictionary = d; applyI18n(); document.dispatchEvent(new Event('i18n')); })
    .catch(() => { setTimeout(load, 3000); });
  return load();
}

if (typeof module !== 'undefined') module.exports = { pickLang, translate, message, fmtKHz };
