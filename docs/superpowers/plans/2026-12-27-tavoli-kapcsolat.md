# Remote Connection and Control Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task.

**Goal:** A phone on any network pairs with Rigway by QR code and tunes, switches mode and keys the radio (no audio yet; release 0.2.0).

**Architecture:** A small PHP signalling script on the owner's web hosting passes one offer and one answer (complete SDP, no trickle). Rigway polls it, verifies an HMAC made with the pairing secret, and answers with a Pion WebRTC connection; control travels on a data channel. The phone page is static files built from the existing web UI.

**Tech Stack:** Go; `github.com/pion/webrtc/v4`; `github.com/skip2/go-qrcode`; PHP 8 without database; plain JavaScript.

**Spec:** `docs/superpowers/specs/2026-12-27-tavoli-eleres-design.md`, parts 2–5.

## Global Constraints

- Default signalling server `https://hg0mv.hu/rigway` (a folder: the page uses relative paths only and works under any path), STUN `stun:stun.l.google.com:19302`; both and an optional TURN server (url, user, password) are settings.
- Minimum Go rises to 1.24 (current Pion releases need it). go.mod, README, guide and CI say so.
- Remote access is off until the user turns it on. Settings and passwords are not reachable remotely.
- The pairing secret (32 random bytes, base64url) never reaches the signalling server; in the link it follows `#`. The page shares its origin with the rest of the domain, so its `localStorage` key is `rigway.secret`. It is stored in `remote.json` (mode 0600) next to the settings file.
- `key = HMAC-SHA256(secret, "rigway-signal-v1")`; `station = base64url(HMAC-SHA256(secret, "rigway-station-v1")[:16])`.
- Offer `{v:1, sdp, mac}`, `mac = HMAC(key, "offer\n1\n"+sdp)`; answer `{v:1, sdp, mac}`, `mac = HMAC(key, "answer\n1\n"+offer.mac+"\n"+sdp)`; base64url. An offer with a bad MAC gets no answer and creates no connection; a page given a bad answer MAC closes.
- Polling every 5 s; messages at most 16 KiB, kept 60 s; at most 3 remote sessions.
- PTT: heartbeat 1 s, release after 2.5 s, and at once when the channel or connection closes or disconnects. TX time limit and the single arbiter apply.
- UI texts only through `msg/`; logs in English; new dependencies listed in `deploy/THIRD-PARTY-LICENSES.txt`.

## Review Focus

1. The signalling server alters, replays or invents messages: it never gets a connection that can key the radio.
2. The phone vanishes, the page is closed or the pairing revoked while transmitting: the radio returns to receive within 3 s.
3. The radio setup is changed while a remote session is open: commands reach the new radio, nothing stays keyed.
4. The hosting is down, slow or returns HTML errors: local use is unaffected, polling backs off and recovers.
5. A stranger floods the signalling script: size, age and rate limits hold and the disk does not fill.

---

### Task 1: One PTT watch and one set of checks for all remote-like clients

**Files:** Create `hub/watch.go`, `hub/control.go`, tests; Modify `web/streams.go`, `web/web.go`.

**Interfaces:** Produces `hub.NewWatch(h *Hub, silence time.Duration) *Watch` with `Key(owner string) error`, `Beat(owner string) bool`, `Unkey(owner string) error`, `Gone(owner string)`; `(*Hub) Tune(hz int64) error` and `(*Hub) SetModeChecked(mode string, passband int) error`, returning the same message codes as `/api/freq` and `/api/mode` today.

- [ ] Failing tests in `hub` for the four Watch methods and the range/mode checks. Run `go test ./hub` — FAIL.
- [ ] Move the timer logic from `web/streams.go`; `streams` keeps only the stream counting. `go test ./...` — PASS. Commit.

### Task 2: The signalling script

**Files:** Create `site/api.php`, `site/.htaccess`, `signal_test.go`.

**Interfaces:** Produces `api.php?a=offer&station=S` (POST offer JSON → `{sid}`), `a=poll&station=S` (GET → `{sid, offer}` once, or `{}`), `a=answer&station=S&sid=I` (POST answer / GET `{answer}` or `{}`). Errors: 400 malformed, 413 too large, 429 rate limited. CORS not needed (same origin). Data in `site/data/*.php`, each file starting with `<?php exit; ?>`.

- [ ] Failing Go test that starts `php -S` on a copy of `site/` (skip without php): round trip; offer handed out once; expiry (TTL overridable by env); 16 KiB limit; bad station or sid rejected; rate limit per IP (stored hashed); a direct request for a data file yields no content.
- [ ] Implement; run `go test -run Signal .` — PASS. Commit.

### Task 3: Pairing and message authentication

**Files:** Create `remote/pairing.go`, `remote/pairing_test.go`, `web/static/pairing.js`, `web/pairing.test.js`.

**Interfaces:** Produces `remote.Settings{Enabled bool; Secret, Server, STUN, TURN, TURNUser, TURNPass string}`, `remote.Load(path)`, `(Settings) Save(path)`, `NewSecret() string`, `Station(secret) string`, `OfferMAC(secret, sdp)`, `AnswerMAC(secret, offerMAC, sdp) string`; the same three functions in JavaScript on WebCrypto.

- [ ] Failing tests in both languages against one shared vector file `remote/testdata/mac.json`, so the two sides cannot drift.
- [ ] Implement; both suites PASS. Commit.

### Task 4: Rigway answers and obeys

**Files:** Create `remote/agent.go`, `remote/session.go`, tests; Modify `main.go`, `go.mod`, `.github/workflows/ci.yml`, `release.yml`, README and guide build requirements.

**Interfaces:** Consumes Tasks 1–3. Produces `remote.NewAgent(cur func() *hub.Hub) *Agent`, `(*Agent) Apply(Settings)` (starts, stops or restarts; drops sessions and releases PTT when the secret changes or it is turned off), `(*Agent) Status() (sessions int, err *msg.Message)`. Data channel `ctl`, JSON: client `{t:"freq",hz}`, `{t:"mode",mode,passband}`, `{t:"ptt",on}`, `{t:"alive"}`; server `{t:"state",state:hub.State}`, `{t:"error",error:msg.Message}`, `{t:"hello",v:1,version}`. PTT owner `remote:<n>`.

- [ ] Failing tests with a Pion client, `php -S` and a dummy rig: connect and tune; wrong secret gets no answer; `ptt`+beats hold, silence releases; closing the client releases; revoking releases; replacing the hub sends commands to the new one; server errors do not stop the loop (back off up to 60 s).
- [ ] Implement; CI installs `php-cli`. `go test ./...` and `-race ./remote` — PASS. Commit.

### Task 5: Turning it on, on the Rigway machine

**Files:** Create `web/remote.go`, test; Modify `web/static/setup.html`, `msg/*.json`, `access/guard.go` if needed.

**Interfaces:** Produces local-only `GET /api/remote` (`{enabled, link, server, stun, turn, turnUser, sessions, error}`), `POST /api/remote` (settings; `newSecret:true` revokes), `GET /api/remote/qr.png`.

- [ ] Failing tests: another machine gets 403 even with the password; enabling creates the secret and a link `<server>/#<secret>` (one slash, whether or not the setting ends in one); revoking changes it.
- [ ] Implement with a "Phone access (internet)" section: switch, QR code, link, new pairing, advanced fields. Tests PASS. Commit.

### Task 6: The phone page

**Files:** Create `web/static/control.js` (the controls moved out of `index.html`), `site/index.html`, `site/remote.js`, `site/privacy.html`, `deploy/site.sh`, tests; Modify `web/static/index.html`.

**Interfaces:** Consumes Tasks 3–4. `control.js` takes a transport `{send(command), onState(cb), onError(cb)}`; `index.html` implements it over HTTP/SSE, `remote.js` over the data channel. `deploy/site.sh` writes `dist/site/`, ready to upload, with the dictionaries prepended to `i18n.js`.

- [ ] Failing node tests: `remote.js` rejects a bad answer MAC; keeps the secret in `localStorage` and removes it from the address bar; shows the version message when `hello.v` differs; says so when no direct connection forms within 20 s.
- [ ] Move the controls, keeping the local page's behaviour (`node --test web/*.test.js`, `go test ./...`, screenshots before/after). Commit.
- [ ] Build the phone page; the privacy page states what the hosting sees (IP address, times, encrypted-connection setup data), how long, and who runs it, in Hungarian and English. Commit.

### Task 7: End to end, documents, version

**Files:** Modify guide pages (both languages), `deploy/package.sh`, `deploy/THIRD-PARTY-LICENSES.txt`, `version/version.go` (`0.2.0`).

- [ ] Headless Chromium on the built `dist/site` served by `php -S localhost`, against Rigway with a dummy rig: pair, tune, key, then block the network and see PTT released within 3 s.
- [ ] Guide: turning it on, pairing, revoking, what does not work without a relay, uploading the site (for people hosting their own). All tests PASS. Commit.

## Needs the owner

- Check that PHP 8 is on for `hg0mv.hu`, then upload `dist/site/` into its `rigway` folder.
- Acceptance: phone on mobile data, Wi-Fi off; tune and key; airplane mode while transmitting.
- Merging, tagging and publishing are asked for separately.
