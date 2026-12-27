# Sound on the Phone Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A paired phone hears the radio and talks on it while it holds the PTT.

**Architecture:** The existing WebRTC connection gets one audio section, G.711 µ-law both ways. Rigway converts between it and the engine's 12 kHz PCM and passes the phone's audio to the radio only while that phone owns the PTT. The phone page starts sound on a button press and attaches the microphone only while keyed.

**Tech Stack:** Go (go.mod stays `go 1.24.0`), pion/webrtc v4.2.31 (already in go.mod), browser WebRTC and Web Audio, node --test.

**Spec:** `docs/superpowers/specs/2026-12-27-tavoli-hang-design.md`

## Global Constraints

- No new dependency, no new cgo code; `deploy/package.sh` targets keep building.
- Codec: PCMU, 8000 Hz, mono, 20 ms packets (160 bytes).
- Audio from a phone reaches `Engine.Transmit` only when `hub.PTTOwner()` is that phone's owner name.
- The 2.5 s PTT beat watch is not changed.
- Signalling protocol version stays 1; `site/api.php` is not changed (`MAX_BODY` 16384).
- Old page with new Rigway and new page with old Rigway work as now, without sound.
- Release number: `0.3.0`.
- Work on branch `tavoli-hang`; commits end with `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Test copies of Rigway use `-model 1`, their own ports and config directory; never the live instance.

## Review Focus

Each has its test in the task named.

1. Microphone refused: listening and PTT work, the page says there is no microphone (Task 3).
2. Permission granted after the PTT is already held: the microphone attaches then (Task 3).
3. Connection lost with sound on: microphone tracks are stopped, the button reads "Sound on" again (Task 3).
4. Sound button pressed twice quickly: one microphone, one audio context (Task 3).
5. Rigway's sound device replaced while a phone listens: sound continues from the new one (Task 2).

---

### Task 1: µ-law and 12 ↔ 8 kHz

**Files:**
- Create: `audio/g711.go`, `audio/g711_test.go`

**Interfaces:**
- Produces:
  - `const PhoneRate = 8000`
  - `func MuLawEncode(s []int16) []byte`, `func MuLawDecode(b []byte) []int16`
  - `type ToPhone struct`, `func NewToPhone() *ToPhone`, `func (r *ToPhone) Process(in []int16) []int16` (12 kHz → 8 kHz; 240 in, 160 out)
  - `type FromPhone struct`, `func NewFromPhone() *FromPhone`, `func (r *FromPhone) Process(in []int16) []int16` (8 → 12 kHz; 160 in, 240 out)

- [ ] **Step 1: Write the failing tests**
  - `TestMuLawKnownValues`: encode of `0, 32767, -32768` is `0xFF, 0x80, 0x00`; decode of `0xFF` is `0`.
  - `TestMuLawRoundTrip`: for every int16 `v` with `|v| <= 32000`, `|decode(encode(v)) - v| <= |v|/16 + 8`.
  - `TestToPhone` / `TestFromPhone`: 240→160 and 160→240 samples per frame; over 50 frames fed one by one (state carries across), a 1 kHz tone of amplitude 10000 keeps its RMS within ±1 dB.
  - `TestToPhoneDoesNotAlias`: a 5 kHz tone comes out at least 30 dB down.
  - `TestFromPhoneHasNoImage`: for a 3 kHz input, the 5 kHz component of the output (single-bin DFT) is at least 30 dB below the 3 kHz one.
- [ ] **Step 2:** `go test ./audio/` — FAIL, undefined names.
- [ ] **Step 3: Implement.** Both converters run one windowed-sinc FIR at 24 kHz, cutoff 3600 Hz (To: up 2, filter, down 3; From: up 3 with gain 3, filter, down 2), built like `lowpass` in `resample.go`.
- [ ] **Step 4:** `go test ./audio/` — PASS.
- [ ] **Step 5: Commit** `Add G.711 and the phone's sample rate`.

### Task 2: Sound in Rigway's session

**Files:**
- Create: `remote/sound.go`, `remote/sound_test.go`
- Modify: `remote/agent.go` (`NewAgent`), `remote/session.go`, `remote/agent_test.go` (helpers), `main.go`, `audio/malgo.go` (`Play`: run the interpolator under `sc.mu`, two senders can meet at a PTT handover)

**Interfaces:**
- Consumes: Task 1.
- Produces:
  - `func NewAgent(cur func() *hub.Hub, sound func() *audio.Engine) *Agent`; `sound` returns nil without a sound device.
  - `hello` gains `"audio": bool`.
  - Command `{"t":"audio","on":bool}` (reuses `command.On`).
  - `func newer(last, seq uint16) bool` (RTP order, wrapping).
  - Log line, once per session, on the first packet passed to the radio: `"%s: the phone's microphone is on the air"`.

- [ ] **Step 1: Write the failing tests.** The test phone gets an audio transceiver (`sendrecv`, its own `TrackLocalStaticSample` PCMU) added before the offer; `station` also returns `*atomic.Pointer[audio.Engine]`. Engines are `audio.NewEngine(audio.NewToneDevice())`, started.
  - `TestPhoneHearsAfterAsking`: `hello.audio` is true; no RTP in 500 ms; after `{t:audio,on:true}` PCMU packets of 160 bytes arrive with decoded RMS > 1000; after `on:false` they stop (none in a 500 ms window following a 200 ms grace).
  - `TestPhoneVoiceOnlyUnderItsPTT`: the phone sends a tone all along; `ToneDevice.Played()` stays 0 without PTT; grows after `ptt on` (keep beating); stops growing after `ptt off`; stays unchanged while `"web:other"` holds the PTT (`h.SetPTT`).
  - `TestPhoneWithoutSound`: `sound` returns nil → `hello.audio` false, tuning still works, sent audio is harmless.
  - `TestSoundFollowsTheNewEngine`: listening; store a second engine and close the first → packets arrive again within 2 s.
  - `TestLateAndRepeatedPacketsAreNotNewer`: `newer(5,6)`, `newer(65535,0)` true; `newer(6,6)`, `newer(6,5)`, `newer(0,65535)` false.
- [ ] **Step 2:** `go test ./remote/` — FAIL to compile.
- [ ] **Step 3: Implement.**
  - `accept`: between `SetRemoteDescription` and `CreateAnswer`, if the offer has an audio section, `AddTrack` a PCMU `TrackLocalStaticSample` and drain the sender's RTCP (`answerTo` takes a callback for this).
  - Sending: one goroutine per session, subscribed to the current engine, rechecked every 500 ms; while listening, `ToPhone` → `MuLawEncode` → `WriteSample` with 20 ms. It ends with `c.quit`.
  - Receiving: `pc.OnTrack`, first audio track only; skip non-PCMU, payloads over 1000 bytes and packets that are not `newer`; `MuLawDecode` → `FromPhone`; `Transmit` only if `h.PTTOwner() == c.owner`.
  - `main.go`: an `atomic.Pointer[audio.Engine]` beside `radio`: set when the engine starts, set to nil before it is closed or while the station is rebuilt.
- [ ] **Step 4:** `go test ./... && go test -race ./remote/ ./audio/` — PASS.
- [ ] **Step 5: Commit** `Carry sound to and from a paired phone`.

### Task 3: Sound on the phone page

**Files:**
- Create: `site/sound.js`, `site/sound.test.js`
- Modify: `site/remote.js`, `site/remote.test.js`, `site/index.html`, `web/static/ptt.js`, `web/static/control.js`, `web/ptt.test.js`, `msg/en.json`, `msg/hu.json`, `deploy/site.sh`

**Interfaces:**
- Consumes: `hello.audio`, `{t:'audio',on}` from Task 2.
- Produces:
  - `pttKey(send, every = 1000, changed = () => {})`: `changed(bool)` each time `keyed` changes. `startControls` passes it on as optional `transport.onKey(bool)`.
  - `dial(...)`: the peer adds `addTransceiver('audio', {direction:'sendrecv'})`, PCMU only via `setCodecPreferences` where available; `o.on.track(mediaStreamTrack)`; the result gains `talk(trackOrNull)` (`sender.replaceTrack`).
  - `phoneSound(env)` → `{start(), stop(), key(on), heard(track), gain(db), on()}`; `env = {mediaDevices, AudioContext, player, send(cmd), talk(track|null), level(peakDb), note(textKey|''), changed()}`.
  - Texts: `ui.remote.sound_on`, `ui.remote.sound_off`, `ui.remote.no_mic`, `ui.remote.no_audio` ("This Rigway has no sound device."); `ui.remote.no_sound` is removed. Level and gain reuse `ui.mic.level`, `ui.mic.gain`, `ui.mic.off`.

- [ ] **Step 1: Write the failing tests**
  - `ptt.test.js` `changed tells every change of the key`: press, release → `[true,false]`; a refused press → `[true,false]`.
  - `remote.test.js`: the offer side has one `sendrecv` audio transceiver; `talk(t)` calls `replaceTrack(t)`; `ontrack` reaches `on.track`.
  - `sound.test.js`, with stand-ins:
    - `start asks for the radio's sound and the raw microphone`: sends `{t:'audio',on:true}`; constraints are `echoCancellation`, `noiseSuppression`, `autoGainControl` all false.
    - `the microphone goes out only while keyed`: `talk` gets null, then the processed track on `key(true)`, null on `key(false)`; `player.muted` follows the key.
    - `no microphone: listening still works`: `getUserMedia` rejects → `note('ui.remote.no_mic')`, `on()` true, `talk` never gets a track.
    - `permission after keying attaches the microphone`.
    - `stop ends the microphone and the context`: every track stopped, context closed, `{t:'audio',on:false}` sent, `on()` false; also when `stop` comes before permission is granted.
    - `two starts make one microphone`.
- [ ] **Step 2:** `node --test web/*.test.js site/*.test.js` — the new tests FAIL.
- [ ] **Step 3: Implement.**
  - `sound.js`: graph is microphone → biquad high-pass 100 Hz → gain → analyser → `MediaStreamDestination`. `context.resume()` and `player.play()` are called inside `start()` before the first `await` (iOS needs the touch).
  - `index.html`: below the controls (outside the `<!-- controls -->` markers) a section with the sound button, gain slider 0–36 dB kept in `localStorage` `micGain`, level bar, note and a hidden `<audio autoplay playsinline>`. Hidden unless `hello.audio`; otherwise `ui.remote.no_audio`. `lost()` calls `sound.stop()`.
  - `deploy/site.sh`: copy `site/sound.js`.
- [ ] **Step 4:** `node --test web/*.test.js site/*.test.js && go test ./...` — PASS.
- [ ] **Step 5: Commit** `Add sound to the phone page`.

### Task 4: A real browser, documents, version

**Files:**
- Modify: `version/version.go`, `docs/guide/{en,hu}/connecting.md`, `README.md`, `README.hu.md`, `site/privacy.html`, `docs/TERV.md`, `docs/superpowers/specs/2026-12-27-tavoli-eleres-design.md` (note that the codec changed)

- [ ] **Step 1: Run in headless Chromium** (scratchpad script, not committed): `sh deploy/site.sh <scratch>/site`, served by `php -S`; a test Rigway with `-model 1 -audio-device test` and phone access pointed there; Chromium with `--use-fake-device-for-media-stream --use-fake-ui-for-media-stream`. Stop every browser process of the test profile afterwards.
  Expected, from `getStats` and Rigway's log: received audio bytes grow only after the sound button; sent audio packets grow only while the PTT is held; the log has `the phone's microphone is on the air` (this proves Rigway recognises Chrome's late-attached track); freezing the page while keyed releases the PTT within 3 s; with sound on, tuning still works.
- [ ] **Step 2: Documents.** Guide: how to turn sound on, about 40 MB of mobile data per hour of listening, no sound with the screen locked; remove "Sound does not go over this yet". Privacy page: the sound goes directly and encrypted, not through the hosting. TERV section 5: replace the Opus line with `[x] Hang a telefonon (G.711)`; leave the relay and real-network lines unticked until the owner's test.
- [ ] **Step 3:** `const Number = "0.3.0"`.
- [ ] **Step 4:** `go test ./... && node --test web/*.test.js site/*.test.js && DIST=<scratch>/dist sh deploy/package.sh phone-page` — PASS, the zip holds `sound.js`.
- [ ] **Step 5: Commit** `Document sound on the phone, 0.3.0`.

After the final review, the owner's test comes before any merge or release: upload `dist/site`, then on mobile data with the FT-891: hears receive; power follows speech with ALC in scale; airplane mode while transmitting releases PTT within 3 s.
