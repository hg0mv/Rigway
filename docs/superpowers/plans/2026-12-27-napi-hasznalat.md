# Napi használat – megvalósítási terv

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A rádió induláskor magától újrapróbálkozik, a felület szól az adásba mehető idegen hangról, és a hangszintek ott láthatók és állíthatók.

**Architecture:** A `rig` csomag kap egy addig próbálkozó indítót. Az új `mixer` csomag a `pw-dump` kimenetéből megkeresi a Rigway saját folyamataihoz kapcsolt eszközöket, és `wpctl`-lel állít. A `web` csomag egy `/api/mixer` végponton adja tovább; a vételi kijelző a böngészőben számol.

**Tech Stack:** Go (`os/exec`, `encoding/json`), PipeWire `pw-dump` és `wpctl`, beágyazott HTML/JS, `node --test`.

**Spec:** `docs/superpowers/specs/2026-12-27-napi-hasznalat-design.md`

## Global Constraints

- `go.mod`: `go 1.22` marad, új Go-függőség nincs.
- A felhasználónak szóló szövegek magyarul, a kódmegjegyzések angolul.
- A tesztek nem nyúlhatnak a valódi rádióhoz és a rendszer hangbeállításaihoz: Hamlib dummy vagy kamu `rigctld`, rögzített `pw-dump` minta, kamu `wpctl`.
- Szolgáltatás és `deploy/` nem változik.
- Commit vége: `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.

## Review Focus

1. Nincs `pw-dump`/`wpctl`, vagy hibát adnak: a csúszkák nem látszanak, a felület többi része működik, a napló nem telik meg (2. és 3. feladat).
2. A hangkártya nincs bedugva vagy a hang ki van kapcsolva: nincs csúszka, és `POST` sem állít más eszközt (2. és 3. feladat).
3. Hallgató, de bekötött idegen program (`speech-dispatcher`): figyelmeztetés (2. feladat).
4. A lekérdezés nem rántja vissza a csúszkát húzás közben (4. feladat).
5. Tartományon kívüli vagy hiányos `POST`: 400, semmi nem változik (3. feladat).

---

### Task 1: Újrapróbálkozó rádióindítás

**Files:**
- Create: `rig/retry.go`, `rig/retry_test.go`
- Modify: `main.go` (`station`)

**Interfaces:**
- Produces: `func StartDaemonRetrying(ctx context.Context, cfg DaemonConfig, delay time.Duration, report func(error)) *Daemon` — addig hívja a `StartDaemon`-t, amíg sikerül; `nil`, ha a `ctx` véget ért. `report` csak akkor hívódik, ha a hibaüzenet eltér az előzőtől.

- [ ] **Step 1: Elbukó tesztek.** `cfg.Binary` egy `t.TempDir()`-be írt héjszkript.
  - `TestRetryUntilRigctldStarts`: a szkript az első két hívásra `echo "port foglalt"; exit 1` (számláló fájlban), utána `exec rigctld "$@"`; eredmény nem `nil`, `report` pontosan egyszer hívódott, az üzenetben `port foglalt`.
  - `TestRetryStopsWithContext`: mindig elbukó szkript, `ctx` 300 ms; `nil` jön vissza 2 s-on belül.
- [ ] **Step 2:** `go test -count=1 -run Retry ./rig/` — Expected: FAIL, `undefined: StartDaemonRetrying`.
- [ ] **Step 3: Megvalósítás**, majd `main.go`: a `StartDaemon` hívás és a hibaág helyett ez, `delay` 5 s; a `report` naplóz (`rádió: …`) és `wait.SetError("a rádió nem indult, újrapróbálom: …")`. `nil` eredménynél `wait.Close()` és visszatérés.
- [ ] **Step 4:** `go test -count=1 ./...` — Expected: minden `ok`.
- [ ] **Step 5:** Próba: `./rigway -model 1036 -device /dev/nincs -config <tmp>/config.json -internal-port 3659 -http :18080 -https "" -cat :14532 -flrig "" -tci ""`; Expected: a hiba egyszer a naplóban, `/api/state` `error` mezőjében `újrapróbálom`.
- [ ] **Step 6: Commit** — `Retry when rigctld does not start`

### Task 2: A PipeWire olvasása és állítása

**Files:**
- Create: `mixer/mixer.go`, `mixer/mixer_test.go`, `mixer/testdata/pwdump.json`

**Interfaces:**
- Produces:
  - `type State struct { Capture, Playback *float64; CaptureMuted, PlaybackMuted, DefaultOutput bool; Others []string }` — `nil` szint: nincs ilyen eszköz.
  - `func New() *Mixer` — `nil`, ha nincs `pw-dump` vagy `wpctl` a `PATH`-on.
  - `func (m *Mixer) State(ctx context.Context) (State, error)`
  - `func (m *Mixer) Set(ctx context.Context, capture, playback *float64) error`
  - A `Mixer` mezői `dump`, `run` függvények és `pid int`, hogy a teszt kicserélhesse.

Szabályok: saját folyam az a `Stream/*/Audio` csomópont, amelynek `application.process.id` értéke a `pid` (a JSON-ban szám vagy szöveg lehet). Lejátszó eszköz az az `Audio/Sink`, amelybe saját folyamtól kapcsolat megy; felvevő az az `Audio/Source`, amelyből saját folyamba. Szint = `channelVolumes[0]` köbgyöke (a `wpctl` skálája). `Others`: a lejátszó eszközbe kötött idegen folyamok `application.name` értékei, ismétlés nélkül, rendezve, a kapcsolat állapotától függetlenül. `DefaultOutput`: a `default` metaadat `default.audio.sink` neve a lejátszó eszközé.

- [ ] **Step 1:** `testdata/pwdump.json`: kézzel rövidített minta a `pw-dump` alakjában: rádió `Sink` (id 35, `channelVolumes` 0.158676) és `Source` (62, 0.125), laptop `Sink` (70, alapértelmezett), saját két folyam (pid 1000), `speech-dispatcher-dummy` két `init` kapcsolattal a 35-be, `Chromium` a 70-be. Személyes adat (gépnév, felhasználó) nélkül.
- [ ] **Step 2: Elbukó tesztek**
  - `TestState`: `Capture` ≈ 0.50, `Playback` ≈ 0.54 (±0.005), `Others == ["speech-dispatcher-dummy"]`, `DefaultOutput` hamis.
  - `TestDefaultOutput`: a minta metaadata a rádióra átírva → igaz.
  - `TestNoOwnStreams`: `pid` 1 → mindkét szint `nil`, `Others` üres, hiba nincs.
  - `TestSet`: csak `playback` 0.3 → egyetlen `wpctl` hívás `set-volume 35 0.30`; mindkettő → 62 és 35; saját folyam nélkül hiba és nulla hívás.
  - `TestBrokenDump`: a `dump` hibát vagy szemetet ad → hiba.
- [ ] **Step 3:** `go test ./mixer/` — Expected: FAIL, `undefined`.
- [ ] **Step 4: Megvalósítás.** A külső programok 3 s időkorláttal futnak.
- [ ] **Step 5:** `go test -count=1 ./mixer/` — Expected: `ok`.
- [ ] **Step 6: Commit** — `mixer: find the radio's PipeWire devices and set their levels`

### Task 3: `/api/mixer`

**Files:**
- Create: `web/mixer.go`, `web/mixer_test.go`
- Modify: `web/web.go`, `main.go`

**Interfaces:**
- Consumes: `mixer.State`, `*mixer.Mixer`.
- Produces:
  - `type Mixer interface { State(context.Context) (mixer.State, error); Set(context.Context, *float64, *float64) error }`
  - `func Handler(h, eng, st, opts ...Option)`; `func WithMixer(m Mixer) Option`
  - `GET /api/mixer` → `{"available":bool,"capture":0.5|null,"playback":0.54|null,"warnings":[string]}`
  - `POST /api/mixer` `{"capture":0..1,"playback":0..1}` (legalább az egyik) → 204.

Figyelmeztetések szövege:
- `A rádió hangkártyája a rendszer alapértelmezett kimenete: a rendszerhangok adásba mehetnek.`
- `Más program is a rádió hangkártyájára van kötve, a hangja adásba mehet: <nevek vesszővel>.`
- `A rádió felvevő eszköze némítva van.` / `A rádió lejátszó eszköze némítva van.`

- [ ] **Step 1: Elbukó tesztek** kamu `Mixer`-rel:
  - `TestMixerWithoutMixer`: `GET` → `available:false`, `POST` → 503.
  - `TestMixerState`: szintek és mind a négy figyelmeztetés; `Others` két névvel.
  - `TestMixerError`: `State` hibát ad → 200, `available:false`; két hívás után a napló egyszer tartalmazza.
  - `TestMixerSet`: `{"playback":0.3}` → 204, `capture` `nil`; `{}`, `{"playback":1.5}`, `{"capture":-0.1}`, szemét → 400 és nulla `Set` hívás.
- [ ] **Step 2:** `go test -run Mixer ./web/` — Expected: FAIL, `undefined: WithMixer`.
- [ ] **Step 3: Megvalósítás.** `main.go`: a `WithMixer` csak valódi hangkártyánál (nem `test`, és megnyílt), és ha `mixer.New()` nem `nil` (típusos `nil` ne kerüljön az interfészbe).
- [ ] **Step 4:** `go test -count=1 ./...` — Expected: minden `ok`.
- [ ] **Step 5: Commit** — `web: mixer API with warnings`

### Task 4: Felület és dokumentáció

**Files:**
- Modify: `web/static/index.html`, `web/static/micdsp.js`, `web/micdsp.test.js`, `README.md`, `docs/TERV.md`

**Interfaces:**
- Consumes: a 3. feladat végpontjai.
- Produces: `function peakDb(pcm /* Int16Array */)` → dBFS, a `micdsp.js`-ben.

- [ ] **Step 1: Elbukó teszt** (`micdsp.test.js`): `peakDb(Int16Array.of(0, -32768))` ≈ 0 (±0.01); `peakDb(Int16Array.of(16384))` ≈ −6.02; csupa nulla → −120 alatt vagy −120.
- [ ] **Step 2:** `node --test web/*.test.js` — Expected: FAIL, `peakDb is not a function`.
- [ ] **Step 3: Megvalósítás.** `index.html`, a „Hang és vízesés” panelben: figyelmeztető sor(ok); „Vételi szint” és „Adási szint” csúszka 0–100%, rejtve, ha nincs szint; 5 másodpercenként frissül, de a fogott vagy 2 másodpercen belül elengedett csúszkát nem írja felül; küldés `change` eseményre. „Vételi jel” kijelző a `#micmeter` mintájára a beérkező keretekből, `-1 dBFS` felett `túlvezérelt – vedd lejjebb a vételi szintet`.
- [ ] **Step 4:** README: a szintek és figyelmeztetések, PipeWire-követelmény; az újrapróbálkozás. `TERV.md` 3. szakasz: a szolgáltatás pont törölve („elvetve”), a többi kipipálva az elfogadás után.
- [ ] **Step 5: Böngészős próba** fej nélküli Chromiummal, dummy rádióval, `-audio-device test`, külön portokon, kamu `pw-dump`/`wpctl` a `PATH` elején: figyelmeztetés látszik, csúszka állítása a kamu `wpctl` naplójában megjelenik, vételi kijelző mozog, JavaScript-hiba nincs. A teszthangnál a `WithMixer` nem aktív, ezért a próbához a `mixer` végpontot kamu kiszolgálóval vagy `web.Handler` tesztszerverrel kell adni.
- [ ] **Step 6: Elfogadás** (a felhasználó a valódi rádióval): a csúszka a rendszer hangbeállításaiban is mozog; a `speech-dispatcher` figyelmeztetés megjelenik; vételi kijelző.
- [ ] **Step 7: Commit** — `web: levels and warnings in the UI`
