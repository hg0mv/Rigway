# New Release Notice Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** When turned on, Rigway says that a newer release is out, with a link to it.

**Architecture:** A small `update` package asks GitHub for the latest release at start and once a day, and keeps the answer. The web interface reads it from `/api/update`; only this machine can turn it on or off. Nothing is downloaded or installed.

**Tech Stack:** Go (go.mod stays `go 1.24.0`), plain page scripts, node --test.

**Spec:** `docs/superpowers/specs/2026-12-27-frissites-jelzes-design.md`

## Global Constraints

- Off by default; while off, no request leaves the machine.
- Request: `GET https://api.github.com/repos/hg0mv/Rigway/releases/latest`, `User-Agent: Rigway`, nothing about the user.
- Link: `https://github.com/hg0mv/Rigway/releases/tag/v<version>`; only the version number comes from the reply.
- Changing the setting: this machine only.
- No notice on the phone page (`site/`).
- No new dependency. Release number `0.4.0`, after `0.3.1` is out.
- Branch `frissites-jelzes`; commits end with `Co-Authored-By: Claude Sonnet 5.6 <noreply@anthropic.com>`.
- Tests never contact GitHub. Test copies of Rigway use `-model 1`, own ports and config directory.

## Review Focus

Each has its test in the task named.

1. Turned off while a request is on its way: no notice appears (Task 1).
2. GitHub does not answer: saving the setting returns at once (Task 1).
3. Rate limit (403) or a page instead of JSON: a problem on the setup page only, the last known notice stays (Task 1).
4. The settings file is damaged: the check is off, the interface works (Task 1).
5. A logged-in phone or laptop on the home network sees the notice but cannot change the setting (Task 2).

---

### Task 1: The checker

**Files:**
- Create: `update/update.go`, `update/update_test.go`
- Modify: `msg/en.json`, `msg/hu.json` (`update.failed`)

**Interfaces:**
- Produces:
  - `func New(path, current string) *Checker` — `path` is the settings file (`{"enabled":bool}`), `current` is `version.Number`; exported fields `URL string` and `Client *http.Client` (10 s timeout), for tests.
  - `func (c *Checker) Run(ctx context.Context)` — checks at start and every 24 h while enabled; returns when ctx ends.
  - `func (c *Checker) Set(enabled bool) error` — saves; on enabling starts a check without waiting for it; on disabling forgets the answer.
  - `func (c *Checker) State() State`; `type State struct { Enabled bool; Version, URL string; Error *msg.Message }` with JSON tags `enabled`, `version`, `url`, `error`; `Version` and `URL` are empty unless the release is newer.
  - `func newer(tag, current string) (string, bool)` — `tag` must match `^v(\d+)\.(\d+)\.(\d+)$`; numeric comparison; returns the version without `v`.

- [ ] **Step 1: Write the failing tests** (fake server by `httptest`)
  - `TestNewer`: `("v0.4.1","0.4.0")`, `("v0.10.0","0.9.9")`, `("v1.0.0","0.99.0")` true; equal, older, `"0.5.0"` without v, `"v0.5"`, `"v0.5.0-rc1"`, `"v9.9.9\"><script>"` false.
  - `TestOffAsksNothing`: new checker, `Run` for 200 ms → server saw no request.
  - `TestNewerReleaseIsTold`: `Set(true)` → within 2 s `State()` has `Version "0.4.1"`, `URL "https://github.com/hg0mv/Rigway/releases/tag/v0.4.1"`; the request's `User-Agent` is `Rigway`. A second checker on the same path is enabled.
  - `TestNothingNewIsSilent`: same and older tag, `"draft":true`, `"prerelease":true` → empty `Version`, nil `Error`.
  - `TestTroubleKeepsWhatIsKnown`: after a good answer the server returns 403, then `<html>`: `Error.Code == "update.failed"`, `Version` stays.
  - `TestOffWhileAsking`: the server holds the reply; `Set(false)`; release it → `Version` stays empty.
  - `TestSetDoesNotWait`: server never answers; `Set(true)` returns within 200 ms.
  - `TestDamagedSettingsAreOff`: file holds `{{{` → `State().Enabled` false, `Set(true)` repairs it.
- [ ] **Step 2:** `go test ./update/` — FAIL, undefined.
- [ ] **Step 3: Implement.** A generation number raised by every `Set` drops late answers. Read the reply through `io.LimitReader(…, 1<<20)`. Log `Rigway <v> is out: <url>` once per version.
- [ ] **Step 4:** `go test -race ./update/ ./msg/` — PASS.
- [ ] **Step 5: Commit** `Ask GitHub for a newer release`.

### Task 2: The interface and the version

**Files:**
- Create: `web/update.go`, `web/update_test.go`
- Modify: `access/guard.go`, `main.go`, `web/static/index.html`, `web/static/setup.html`, `web/page.test.js` (only if its stubs need it), `msg/en.json`, `msg/hu.json`, `version/version.go`, `docs/guide/{en,hu}/installation.md`, `docs/TERV.md`

**Interfaces:**
- Consumes: Task 1.
- Produces:
  - `type Updates interface { Set(bool) error; State() update.State }`, `func UpdateSettings(u Updates) http.Handler` — `GET /api/update` answers the State; `POST /api/update` takes `{"enabled":bool}` and answers the State.
  - `access.Guard`: a non-GET `/api/update` from elsewhere gets 403 `update.local_only`.
  - Texts: `update.local_only`, `ui.update.title`, `ui.update.enable` ("Tell me when there is a new version"), `ui.update.note` (GitHub sees the IP address), `ui.update.out` ("Rigway {version} is out"), `ui.update.current` ("No newer version is known.").

- [ ] **Step 1: Write the failing tests**
  - `TestUpdateSettings` (web): GET shows off; POST `{"enabled":true}` turns it on and answers `enabled:true`; a bad body is 400.
  - `TestOnlyThisMachineChangesTheUpdateCheck` (access, beside the `/api/remote` test): logged-in remote GET passes, remote POST is 403 and does not reach the handler, local POST passes.
  - `the update notice has its place on both pages` (in `lang_test`-covered keys): add the new keys to the pages so `go test ./web/ ./` checks them.
- [ ] **Step 2:** `go test ./web/ ./access/` — FAIL.
- [ ] **Step 3: Implement.**
  - `main.go`: `update.New(filepath.Join(filepath.Dir(o.configPath), "update.json"), version.Number)`, `go checker.Run(ctx)`, route `/api/update` in `front`.
  - `index.html`: below the header `<p id="update" class="note" hidden>` with a link (`target="_blank" rel="noopener"`), filled from `/api/update` at load and every hour.
  - `setup.html`: section shown to this machine only: checkbox, note, state line; after saving, read the state again after 2 s and 8 s.
  - `version.Number = "0.4.0"`; guides: how to turn it on, what it sends; TERV: the item ticked.
- [ ] **Step 4:** `go test ./... && node --test web/*.test.js site/*.test.js` — PASS.
- [ ] **Step 5: Look at it in a browser:** a scratch copy of the tree with `Number = "0.2.0"`, `-model 1`, own ports; turn the check on; both pages show "Rigway <latest> is out" and the link opens the release. This one run does contact GitHub.
- [ ] **Step 6: Commit** `Say when a newer release is out, 0.4.0`.

The owner's look comes before any merge. `0.3.1` is merged and released first; then this branch takes `main` in (`version.Number` stays `0.4.0`).
