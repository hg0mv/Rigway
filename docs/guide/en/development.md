# Command line switches and development

[Magyarul](../hu/development.md) · [Back to the README](../../../README.md)

## Switches

Switches override the saved settings.

| Switch | Default | Meaning |
| --- | --- | --- |
| `-version` | – | print the version and exit |
| `-model` | – | Hamlib model number (1 = dummy radio) |
| `-device` | – | serial device (Windows: `COM3`) |
| `-speed` | 0 | serial speed (0 = Hamlib default) |
| `-ptt-type` | RIG | RIG (CAT), DTR, RTS or NONE |
| `-rigctld` | – | path of rigctld; default: the one next to Rigway, else from PATH |
| `-backend` | – | address of a running rigctld, then none is started. A web page open on this machine may send commands to it unless the browser blocks its port |
| `-internal-port` | 0 | port of Rigway's own rigctld; 0 = one that browsers cannot reach |
| `-config` | ~/.config/rigway/config.json | settings file (Windows: under `%AppData%`) |
| `-http` | :8080 | web interface |
| `-https` | :8443 | HTTPS web interface; empty = off |
| `-cert-dir` | ~/.config/rigway | where the self-signed certificate is kept |
| `-set-password` | – | set the remote access password and exit; with `-config`, give both |
| `-cat` | :4532 | rigctld-compatible CAT gateway |
| `-flrig` | :12345 | Flrig gateway; empty = off |
| `-tci` | :50001 | TCI gateway; empty = off |
| `-lan-gateways` | off | open the three gateways to the network, without a password |
| `-max-tx` | 3m | transmit time limit, 0 = none |
| `-poll` | 250ms | polling interval |
| `-audio-device` | – | part of the sound card's name; `test` = test tone; empty = no sound |
| `-list-audio` | – | list sound devices and exit |

Without a radio: `./rigway -model 1 -audio-device test`.

## Tests

```sh
go test ./...
node --test web/*.test.js site/*.test.js
```

Integration tests use Hamlib's dummy radio and are skipped without `rigctld`; those of the signalling script need `php` too.

## Layout

- `rig/` – rigctld client and our own rigctld
- `hub/` – state polling, PTT arbitration, CAT, Flrig and TCI gateways
- `web/` – HTTP API, audio over WebSocket, certificate, embedded pages
- `audio/` – sound card (miniaudio), resampling, test tone
- `mixer/` – sound levels and warnings (PipeWire)
- `msg/` – all texts, `en.json` and `hu.json`
- `access/` – password, login, what is reachable from where
- `remote/` – phone access: pairing, polling, WebRTC
- `site/` – what goes on the web hosting: phone page and signalling script (`deploy/site.sh` puts it together)
- `config/`, `setup/`, `version/` – saved settings, setup page data, version number
- `deploy/`, `.github/workflows/` – installer, packaging, tests and releases

## Releasing

Set the number in `version/version.go`, commit, then push a tag such as `v0.1.0`. GitHub Actions builds and tries the packages and creates a **draft** release, to be published by hand.

The licence notices are checked by a test; after changing dependencies run `go test -run ThirdPartyLicenses -update .`

Plans and design notes (in Hungarian) are in [docs](../../TERV.md).

## Limits

- Audio is uncompressed 12 kHz PCM (about 190 kbit/s each way): fine on a home network.
- The CAT gateway passes every command except PTT, which is arbitrated.
- Flrig and TCI handle VFO A only; TCI has no audio or IQ streams.
