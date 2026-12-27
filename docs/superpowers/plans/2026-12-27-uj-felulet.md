# Új kinézet és angol felület – megvalósítási terv

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Mindhárom oldal az új stílusban, magyarul és angolul; a program üzenetei azonosítóval mennek a böngészőnek, a napló és a parancssor angol.

**Architecture:** Az új `msg` csomag egyetlen helyen tartja a két szótárat (`msg/en.json`, `msg/hu.json`): a Go ebből veszi az angol szövegeket, a web a `/lang/` alatt adja ki. A böngészőben az `i18n.js` fordít, a közös `style.css` adja a stílust; keretrendszer és fordítási lépés nincs.

**Tech Stack:** Go (`embed`, `encoding/json`), sima HTML/CSS/JS, `node --test`.

**Spec:** `docs/superpowers/specs/2026-12-27-uj-felulet-design.md` (látványterv mellette: `...-vazlat.html`)

## Global Constraints

- `go.mod`: `go 1.22` marad; új Go- vagy JS-függőség nincs; külső betűkészlet és külső fájl nincs.
- A magyar szövegek a mostaniak, szó szerint, kivéve ahol a terv újat ír elő (`ADÁS`).
- Nyelv: magyar nyelvű böngészőben `hu`, minden másban `en`; HU/EN kapcsoló, a böngésző megjegyzi. A kapcsoló újratölti az oldalt (ez a PTT-t és a hangot is leállítja).
- Frekvencia kHz-ben, két tizedessel: `7 093,00` (hu, nem törő szóközzel), `7,093.00` (en).
- A napló, a parancssori súgó és a `-set-password` csak angol.
- Belépés nélkül pontosan ezek adhatók ki: `/login.html`, `/i18n.js`, `/style.css`, `/lang/en.json`, `/lang/hu.json`.
- A CAT-, Flrig- és TCI-kapu protokollja nem változik; a PTT biztonsági viselkedése (elengedés `blur`, megszakadt folyam, oldalbezárás esetén) nem változik.
- Kontraszt legalább WCAG AA (4,5:1) a szöveges színpárokra, mindkét változatban.
- A tesztek nem nyúlnak a valódi rádióhoz és a rendszer hangbeállításaihoz.
- Commit vége: `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.

## Review Focus

1. Ismeretlen vagy azonosító nélküli üzenet (Hamlib, rendszerhiba): a szöveg látszik, nem üres és nem kulcsnév (4. feladat).
2. A `localStorage` nem elérhető vagy szemét van benne: a böngésző nyelve dönt, az oldal működik (4. feladat).
3. A szótár nem tölthető le (újrainduló szerver): a PTT és a vezérlők akkor is működnek (4. és 5. feladat).
4. 360 px széles telefon, hosszú angol szövegek: a rögzített PTT nem takar el vezérlőt, nincs vízszintes görgetés az egész oldalon (5. feladat).
5. Eszköz- vagy programnév a figyelmeztetésben HTML-jelekkel: szövegként jelenik meg (4. és 5. feladat).

---

### Task 1: `msg` csomag és szótárak

**Files:**
- Create: `msg/msg.go`, `msg/en.json`, `msg/hu.json`, `msg/msg_test.go`

**Interfaces:**
- Produces:
  - `type Message struct { Code string; Args map[string]string; Cause *Message; Text string }` (JSON: `code`, `args`, `cause`, `text`; az üresek kimaradnak, `text` angol)
  - `func New(code string, kv ...string) *Message` – `kv` kulcs-érték párok a `{kulcs}` helyekre; `func (*Message) Error() string`
  - `func Wrap(code string, err error) *Message` – `Cause = From(err)`, a szövegben `{cause}`
  - `func From(err error) *Message` – `errors.As`; egyébként `{Text: err.Error()}`
  - `func Write(w http.ResponseWriter, status int, err error)` – JSON törzs
  - `func Lang(acceptLanguage string) string` – `"hu"`, ha az első nyelv `hu`-val kezdődik, különben `"en"`
  - `func Translate(lang string, m *Message) string`
  - `var Files fs.FS` – a két JSON
- Szótárformátum: lapos `{"kulcs": "szöveg {hely}"}`. Az üzenetkulcsok és angol szövegeik:

| Kulcs | Angol | Kulcs | Angol |
| --- | --- | --- | --- |
| `err.bad_id` | invalid id | `auth.foreign_origin` | request from a foreign web page |
| `err.bad_request` | invalid request | `auth.no_password` | Other machines can reach Rigway only with a password. Set it on the machine running Rigway: open {url} there and choose Setup. |
| `err.no_streaming` | streaming not supported | `auth.login_required` | please log in |
| `err.freq_range` | frequency out of range | `auth.https_only` | only HTTPS from another machine |
| `err.unknown_mode` | unknown mode | `auth.too_many` | too many attempts, wait a minute |
| `err.no_stream` | no live connection to the server, reload the page | `auth.wrong_password` | wrong password |
| `ptt.busy` | another client is transmitting | `auth.local_only` | the password can only be set on the machine running Rigway |
| `audio.disabled` | audio is off (-audio-device) | `auth.save_failed` | saving the password failed, see the Rigway log |
| `mixer.bad_level` | invalid audio level | `password.short` | the password must be at least 8 characters |
| `mixer.unavailable` | audio levels cannot be set here | `password.long` | the password is too long: at most 72 bytes (fewer accented letters fit) |
| `mixer.device_missing` | the radio's sound card was not found | `password.none` | no password is set |
| `warn.default_output` | The radio's sound card is the system's default output: system sounds may go on air. | `rig.failed` | rigctld: {detail} |
| `warn.others` | Another program is connected to the radio's sound card, its sound may go on air: {names}. | `rig.exited` | rigctld exited |
| `warn.capture_muted` | The radio's recording device is muted. | `rig.no_answer` | rigctld does not answer: {addr} |
| `warn.playback_muted` | The radio's playback device is muted. | `rig.start_failed` | starting rigctld failed: {cause} |
| `setup.rigs_failed` | Hamlib's radio list is not available: {cause} | `port.none` | no free internal port for rigctld (set one with -internal-port) |
| `setup.bad_model` | invalid model | `state.restarting` | restarting with the new settings… |
| `setup.save_failed` | saving failed: {cause} | `state.no_rig` | no radio configured – open the setup page |
| `config.bad_model` | invalid radio model | `state.connecting` | connecting to the radio… |
| `config.no_port` | enter the serial port | `state.start_failed` | the radio did not start: {cause} |
| `config.bad_speed` | invalid speed | `state.retrying` | the radio did not start, retrying: {cause} |
| `config.bad_ptt` | invalid PTT type | | |
| `config.name_too_long` | name too long | | |

- [ ] **Step 1: Elbukó tesztek** (`msg/msg_test.go`)
  - `TestDictionariesMatch`: `en.json` és `hu.json` kulcshalmaza azonos, és kulcsonként azonos a `{…}` helyek halmaza.
  - `TestNew`: `New("rig.no_answer", "addr", "a:1").Error() == "rigctld does not answer: a:1"`.
  - `TestWrapNested`: `Wrap("state.retrying", New("rig.exited"))` angolul `…retrying: rigctld exited`, `Translate("hu", …)` mindkét részt magyarul adja.
  - `TestUnknownError`: `From(errors.New("boom"))` → `Code == ""`, `Translate("hu", m) == "boom"`.
  - `TestLang`: `"hu-HU,hu;q=0.9,en"`→`hu`; `"en-US,hu;q=0.5"`→`en`; `""`→`en`.
  - `TestWrite`: státusz, `Content-Type: application/json`, a törzs `code` és `text` mezője.
  - `TestErrorsAs`: `errors.Is(fmt.Errorf("x: %w", busy), busy)` és `errors.As` `*Message`-re.
- [ ] **Step 2:** `go test ./msg/` – Expected: FAIL (a csomag nem létezik).
- [ ] **Step 3: Megvalósítás.** A magyar értékek a mostani Go-forrásokból szó szerint.
- [ ] **Step 4:** `go test ./msg/` – Expected: ok.
- [ ] **Step 5: Commit** – `msg: message codes with English and Hungarian catalogs`

### Task 2: A program azonosítókat küld

**Files:**
- Modify: `hub/hub.go`, `web/web.go`, `web/audio.go`, `web/mixer.go`, `web/setup.go`, `web/streams.go`, `config/config.go`, `access/guard.go`, `access/store.go`, `access/port.go`, `mixer/mixer.go`, `rig/daemon.go`, `main.go`
- Test: `web/mixer_test.go`, `access/guard_test.go`, `station_test.go`, `hub` és `rig` tesztek

**Interfaces:**
- Consumes: az 1. feladat `msg` csomagja.
- Produces:
  - `hub.State.Error *msg.Message` (`json:"error,omitempty"`), `func (h *Hub) SetError(m *msg.Message)`; `stateEqual` a hibát tartalom szerint hasonlítja
  - `var ErrPTTBusy = msg.New("ptt.busy")`
  - `GET /api/mixer` → `warnings: []*msg.Message`
  - minden `/api/` hibaválasz törzse egy `Message` JSON, a státuszkód a mostani
  - `GET /lang/en.json`, `/lang/hu.json`
- A `PasswordError` típus megszűnik; a `Store` `*msg.Message`-et ad, a `Guard` `errors.As`-szal ad rá 400-at.
- A jelszó nélküli, más gépről jövő 403 sima szöveg, `Translate(Lang(Accept-Language), …)`.

- [ ] **Step 1: Elbukó tesztek**
  - `web/mixer_test.go`: a figyelmeztetéseknél a `code` értékeket várja (`warn.default_output`, `warn.others` `args.names`-szel, `warn.capture_muted`, `warn.playback_muted`).
  - `hub`: `TestSameErrorNotResent` – kétszer `SetError(msg.New("state.connecting"))` egy feliratkozónak egy frissítés.
  - `access`: `TestNoPasswordMessageFollowsBrowserLanguage` – `Accept-Language: hu` → a törzsben „jelszóval”; `en` → „password”; mindkettőben `http://localhost:<port>`.
  - `access`: `TestPublicFilesWithoutSession` – süti nélkül, hálózatról: az öt nyilvános út 200; `/micdsp.js`, `/dial.js`, `/`, `/lang/`, `/lang/../index.html` nem 200; `/api/state` 401 `code == "auth.login_required"`.
  - `web`: `TestLangFiles` – `GET /lang/hu.json` 200, érvényes JSON.
  - `web`: `TestErrorBodyHasCode` – `POST /api/freq {"hz":1}` → 400, `code == "err.freq_range"`.
- [ ] **Step 2:** `go test ./...` – Expected: FAIL a fenti tesztekben.
- [ ] **Step 3: Megvalósítás.** A `guard_test` ál-`next`-jével a nyilvános utak pontos egyezéssel (`r.URL.Path` egy rögzített halmazban, csak GET/HEAD) adhatók ki.
- [ ] **Step 4:** `go test ./... && go test -race . ./hub ./web ./access` – Expected: ok.
- [ ] **Step 5: Commit** – `Send message codes to the browser instead of Hungarian text`

A régi oldalak innen az 5. feladatig nyers JSON-t mutatnának hibánál; ez az ágon rendben van.

### Task 3: Angol napló és parancssor

**Files:**
- Modify: `main.go`, `setpassword.go`, `access/guard.go`, `audio/*.go`, `hub/*.go`, `rig/*.go`, `web/mixer.go`
- Test: `lang_test.go` (új), `main_test.go`

- [ ] **Step 1: Elbukó tesztek**
  - `TestGoSourcesAreEnglish`: a nem `_test.go` fájlok nem megjegyzés soraiban nincs `[áéíóöőúüűÁÉÍÓÖŐÚÜŰ]` idézőjeles szövegben.
  - `main_test.go`: a törlés kimenetében `removed` (eddig `törölve`).
- [ ] **Step 2:** `go test .` – Expected: FAIL, felsorolva a magyar sorokat.
- [ ] **Step 3:** Átírás angolra: naplósorok, `flag` leírások, `-list-audio`, `-set-password` (kérdések és válaszok), a nem böngészőbe menő `error` szövegek.
- [ ] **Step 4:** `go test ./...` – Expected: ok. `go run . -h` – Expected: csak angol.
- [ ] **Step 5: Commit** – `Log and command line in English`

### Task 4: `i18n.js`, közös stílus, belépés és beállítás

**Files:**
- Create: `web/static/i18n.js`, `web/static/style.css`, `web/i18n.test.js`, `web/style.test.js`, `web/strings_test.go`
- Modify: `web/static/login.html`, `web/static/setup.html`, `msg/en.json`, `msg/hu.json` (`ui.*` kulcsok)

**Interfaces:**
- Consumes: `/lang/*.json`, a `Message` JSON.
- Produces (`i18n.js`, böngészőben globális, node-ban `module.exports`, mint a `micdsp.js`):
  - `pickLang(saved, navLang) -> 'hu'|'en'`
  - `translate(dict, key, args) -> string` (hiányzó kulcsnál a kulcs)
  - `message(dict, m) -> string` (ismert `code` → fordítás, `cause` rekurzívan; egyébként `m.text`; `m` hiányzik → `''`)
  - `fmtKHz(hz, lang) -> string` (`0` vagy hiányzik → `'–'`)
  - `initI18n() -> Promise<void>` (szótár letöltése; hiba esetén üres szótárral teljesül; `data-i18n`, `data-i18n-placeholder`, `data-i18n-aria-label` kitöltése `textContent`/attribútum írásával; `[data-lang]` gombok bekötése, mentés `localStorage.lang`-ba és újratöltés)
  - `t(key, args)`, `tm(m)`, `errorText(response) -> Promise<string>` (JSON `Message`, különben a nyers szöveg), `lang`
- `style.css`: színváltozók `--bg --ink --quiet --line --accent --on-accent --onair --on-onair --track`, világos `:root`, sötét `@media (prefers-color-scheme: dark)`; a látványterv értékei, a `--quiet` világosban legalább 4,5:1 (kiindulás: `#6b6455`), sötétben az `--on-accent` sötét.

- [ ] **Step 1: Elbukó tesztek**
  - `web/i18n.test.js`: `pickLang(null,'hu-HU')='hu'`, `pickLang(null,'de')='en'`, `pickLang('en','hu')='en'`, `pickLang('xx','hu')='hu'`; `translate({}, 'a.b') = 'a.b'`; `translate({k:'x {n}'},'k',{n:'<b>'}) = 'x <b>'`; `message({}, {code:'q', text:'boom'}) = 'boom'`; `message` egymásba ágyazott `cause`-zal; `message(d, undefined) = ''`; `fmtKHz(7093000,'hu') = '7\u00a0093,00'`, `fmtKHz(144174000,'en') = '144,174.00'`, `fmtKHz(0,'en') = '–'`.
  - `web/style.test.js`: a `style.css` mindkét változatában `ink/bg`, `quiet/bg`, `on-accent/accent`, `on-onair/onair` kontrasztja ≥ 4,5.
  - `web/strings_test.go` `TestPageKeysExist`: a `static/` minden `data-i18n*` értéke és `t('…')` kulcsa megvan `msg.Files` `en.json`-jában.
- [ ] **Step 2:** `node --test web/*.test.js; go test ./web` – Expected: FAIL.
- [ ] **Step 3: Megvalósítás.** A belépés és a beállítás minden látható szövege `ui.*` kulcs (a `confirm()` és a `<title>` is); `<html lang>` a választott nyelv; a szerverhibák `errorText`-tel; a beállítás „Tovább a vezérlőhöz” linkje DOM-műveletekkel készül, nem `innerHTML`-lel. Az űrlapok a szótár nélkül is elküldhetők.
- [ ] **Step 4:** `node --test web/*.test.js && go test ./...` – Expected: ok.
- [ ] **Step 5: Commit** – `web: translations and the new look for login and setup`

### Task 5: A vezérlő oldal

**Files:**
- Create: `web/static/dial.js`, `web/dial.test.js`
- Modify: `web/static/index.html`, `web/static/style.css`, `msg/*.json`, `README.md`

**Interfaces:**
- Consumes: a 4. feladat `i18n.js`-e; `micdsp.js` változatlan.
- Produces: `dialTicks(hz, spanHz = 25000) -> [{pct, label}]` – kHz-enként egy vonás a `hz ± spanHz/2` tartományban, `label` 5 kHz-enként (kHz szám), egyébként `null`; `hz` nélkül `[]`. A mutató középen (50%) áll, a skála mozog alatta.

- [ ] **Step 1: Elbukó teszt** (`web/dial.test.js`): `dialTicks(7093000)` első `pct ≥ 0`, utolsó `≤ 100`; a `7095` címkés vonás `pct == 58`; `dialTicks(7093010)` ugyanazon vonása kisebb `pct`; `dialTicks(0)` és `dialTicks(undefined)` üres.
- [ ] **Step 2:** `node --test web/dial.test.js` – Expected: FAIL.
- [ ] **Step 3: `dial.js`, majd az oldal átépítése** a látványterv és a spec „Kinézet” pontja szerint. A meglévő elem-azonosítók maradnak. Kötött döntések:
  - sáv- és módgombok valódi `button`, `aria-pressed`-del;
  - adáskor `body.onair`: a PTT és a fejléc alatti vonal `--onair`, a felirat `ADÁS` / `ON AIR`; más kliensnél megnevezi;
  - keskeny nézet (`max-width: 640px`): a PTT alul rögzítve, a `main` alsó belső margója nagyobb a magasságánál; sáv- és módsor vízszintesen görgethető;
  - a három szintcsúszka (`capture`, `playback`, `micgain`) egy `<details id="levels">`-ben, széles nézetben nyitva, keskenyben csukva; a figyelmeztetések és a két jelszintmérő (a túlvezérlés jelzésével) kívül;
  - a vízesés `--bg` → `--ink` → `--accent` színez, a színeket a CSS-változókból olvassa;
  - az egérgörgős hangolás a számon és a skálán;
  - a PTT eseménykezelői az `initI18n()`-re nem várnak.
- [ ] **Step 4:** `node --test web/*.test.js && go test ./...` – Expected: ok.
- [ ] **Step 5: Ellenőrzés headless Chromiumban**, `./rigway -model 1 -audio-device test` példánnyal, külön `-config`, `-cert-dir` és portok (a futó példány marad): képernyőkép `hu`/`en` × világos/sötét × 1000/360 px; vétel, adás (PTT nyomva), megszakadt szerver állapot; figyelmeztetés kamu `Mixer`-rel. Expected: nincs JS-hiba; 360 px-en `scrollWidth == clientWidth`; a lap aljára görgetve az utolsó vezérlő a PTT fölött van; nem tölthető szótárnál (`/lang/` blokkolva) a PTT ad és elenged; a `<img>` nevű kamu program szövegként látszik.
- [ ] **Step 6:** README: a nyelvválasztás egy bekezdésben, és a csúszkák új helye.
- [ ] **Step 7: Commit** – `web: the new look and two languages on the control page`
- [ ] **Step 8: Elfogadás** (a felhasználó a valódi rádióval): gépen és telefonon, mindkét nyelven; vétel, adás, mikrofon, hangolás, sáv/mód, beállítás oldal. Utána TERV pipa.
