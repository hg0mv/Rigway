# PTT Heartbeat Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task.

**Goal:** A browser that vanishes while transmitting is unkeyed within seconds (release 0.1.1).

**Architecture:** While PTT is held the browser posts a heartbeat once a second. The web layer keeps one timer per keyed browser and releases PTT when the beats stop. Releasing on a closed event stream and the TX time limit stay as they are.

**Tech Stack:** Go 1.22 standard library; plain JavaScript; node --test.

**Spec:** `docs/superpowers/specs/2026-12-27-tavoli-eleres-design.md`, part 1.

## Global Constraints

- Heartbeat every 1 s; release after 2.5 s of silence.
- A heartbeat never takes the PTT; only `{"on":true}` does.
- An old page left open (no heartbeat) may not transmit for more than 2.5 s.
- No new dependencies; go.mod stays at `go 1.22`. CAT, Flrig and TCI clients are unaffected.
- UI texts only through `msg/en.json` and `msg/hu.json`; log lines in English.

## Review Focus

1. A heartbeat arriving after the release (slow network): the radio stays in receive.
2. The TX time limit releases while the button is still held: heartbeats do not key again.
3. A background tab, where timers run once a second at most: no false release.
4. A keying request that arrives late, after the button was let go: released within 2.5 s.
5. One short stall on Wi-Fi (under 1.5 s): transmission goes on.

---

### Task 1: The server releases a silent browser

**Files:** Modify `web/streams.go`, `web/web.go`; Test `web/ptt_test.go`.

**Interfaces:** Produces `POST /api/ptt {"id": string, "alive": true}` → 200 while `web:<id>` holds PTT, else 409; `var pttSilence = 2500 * time.Millisecond` (tests shorten it); `(*streams).beat(id string) bool`.

- [ ] Failing tests, with `pttSilence` set to 300 ms, an open event stream and a dummy rig:
  `TestPTTReleasedWhenSilent`: after `on:true` and no beats, `h.PTTOwner() == ""` within 1 s although the stream is open.
  `TestPTTHeartbeatKeepsKey`: beats every 100 ms for 900 ms keep owner `web:a`; after they stop it is released.
  `TestPTTHeartbeatNeverKeys`: `alive:true` without PTT → 409, owner empty; after `on:false` → 409, owner empty; with another owner (`cat#1`) → 409, owner unchanged.
- [ ] Run `go test ./web -run PTT` — expected: FAIL.
- [ ] Implement: a timer per id in `streams`, started by `key`, reset by `beat`, stopped on release and when the stream ends; its callback releases only if it is still that id's timer and `web:<id>` owns PTT, and logs `web:<id> went silent while transmitting, PTT released`. The handler answers `alive` before the on/off branches.
- [ ] Run `go test ./web ./hub` — expected: PASS. Commit.

### Task 2: The page sends the heartbeat

**Files:** Create `web/static/ptt.js`, `web/ptt.test.js`; Modify `web/static/index.html`.

**Interfaces:** Produces `pttKey(send, every = 1000)` → `async (on) => void`, where `send(body) => Promise<boolean>` gets `{on}` or `{alive: true}`; the page adds `id` and posts to `/api/ptt`.

- [ ] Failing tests with node's mock timers: keying sends `{on:true}` then `{alive:true}` each second; releasing sends `{on:false}` and no more beats; a refused `on:true` sends no beats and the next press keys again; a refused beat stops the beats and sends nothing else; a second `true` while held sends nothing.
- [ ] Run `node --test web/*.test.js` — expected: FAIL.
- [ ] Implement `ptt.js`; in `index.html` load it and replace the inline `ptt` function. A refused heartbeat must not raise an error message on the page.
- [ ] Run `node --test web/*.test.js` and `go test ./...` — expected: PASS. Commit.

### Task 3: Check in a real browser, document, set the version

**Files:** Modify `version/version.go` (`0.1.1`), `docs/guide/{en,hu}/connecting.md`, `docs/guide/{en,hu}/troubleshooting.md`.

- [ ] In headless Chromium against a copy with the dummy rig (own ports): holding the space bar for 6 s keeps PTT; releasing drops it; with `/api/ptt` blocked in the browser after keying, PTT drops within 3 s.
- [ ] Guide, both languages: PTT is released if the browser is silent for 2.5 s; a weak link can therefore cut a transmission.
- [ ] Run `go test ./...` and `node --test web/*.test.js` — expected: PASS. Commit.

Merging, tagging `v0.1.1` and publishing are not part of this plan: ask first.
