# Kapcsolók és fejlesztés

[In English](../en/development.md) · [Vissza a README-hez](../../../README.hu.md)

## Kapcsolók

A kapcsolók felülírják a mentett beállítást.

| Kapcsoló | Alapérték | Jelentés |
| --- | --- | --- |
| `-version` | – | a verzió kiírása és kilépés |
| `-model` | – | Hamlib modellszám (1 = álrádió) |
| `-device` | – | soros eszköz (Windows: `COM3`) |
| `-speed` | 0 | soros sebesség (0 = Hamlib alapértéke) |
| `-ptt-type` | RIG | RIG (CAT), DTR, RTS vagy NONE |
| `-rigctld` | – | a rigctld útvonala; alapból a Rigway melletti, különben a rendszerben lévő |
| `-backend` | – | futó rigctld címe, ekkor nem indul saját. Egy ezen a gépen megnyitott weboldal küldhet neki parancsot, hacsak a böngésző nem tiltja a portját |
| `-internal-port` | 0 | a saját rigctld portja; 0 = olyan, amelyet böngészők nem érnek el |
| `-config` | ~/.config/rigway/config.json | beállításfájl (Windows: `%AppData%` alatt) |
| `-http` | :8080 | webes felület |
| `-https` | :8443 | HTTPS webes felület; üres = ki |
| `-cert-dir` | ~/.config/rigway | a saját aláírású tanúsítvány helye |
| `-set-password` | – | a távoli elérés jelszava, majd kilépés; `-config` esetén mindkettőt add meg |
| `-cat` | :4532 | rigctld-kompatibilis CAT-kapu |
| `-flrig` | :12345 | Flrig-kapu; üres = ki |
| `-tci` | :50001 | TCI-kapu; üres = ki |
| `-lan-gateways` | ki | a három kapu a hálózatról is elérhető, jelszó nélkül |
| `-max-tx` | 3m | adási időkorlát, 0 = nincs |
| `-poll` | 250ms | lekérdezési időköz |
| `-audio-device` | – | a hangkártya nevének része; `test` = teszthang; üres = nincs hang |
| `-list-audio` | – | hangeszközök listája |

Rádió nélkül: `./rigway -model 1 -audio-device test`.

## Tesztek

```sh
go test ./...
node --test web/*.test.js site/*.test.js
```

Az integrációs tesztek a Hamlib álrádiójával futnak, `rigctld` nélkül kimaradnak; a jelző szkript tesztjeihez `php` is kell.

## Felépítés

- `rig/` – rigctld-kliens és a saját rigctld
- `hub/` – állapotlekérdezés, PTT-döntőbíró, CAT-, Flrig- és TCI-kapu
- `web/` – HTTP API, hang WebSocketen, tanúsítvány, beágyazott oldalak
- `audio/` – hangkártya (miniaudio), átmintavételezés, teszthang
- `mixer/` – hangszintek és figyelmeztetések (PipeWire)
- `msg/` – minden szöveg, `en.json` és `hu.json`
- `access/` – jelszó, belépés, mi honnan érhető el
- `remote/` – telefonos elérés: párosítás, lekérdezés, WebRTC
- `site/` – ami a webtárhelyre kerül: telefonos oldal és jelző szkript (a `deploy/site.sh` rakja össze)
- `config/`, `setup/`, `version/` – mentett beállítás, a beállítás oldal adatai, verziószám
- `deploy/`, `.github/workflows/` – telepítő, csomagkészítés, tesztek és kiadás

## Kiadás

Írd át a számot a `version/version.go` fájlban, commitold, majd tölts fel egy `v0.1.0` alakú címkét. A GitHub Actions elkészíti és kipróbálja a csomagokat, és **piszkozat** kiadást hoz létre, amelyet kézzel kell közzétenni.

A licencgyűjteményt teszt ellenőrzi; függőség módosítása után futtasd: `go test -run ThirdPartyLicenses -update .`

A tervek a [docs](../../TERV.md) mappában vannak.

## Korlátok

- A hang tömörítetlen 12 kHz-es PCM (irányonként kb. 190 kbit/s): otthoni hálózatra elég.
- A CAT-kapu a PTT-n kívül minden parancsot átenged; a PTT-t a döntőbíró kezeli.
- A Flrig- és a TCI-kapu csak az A VFO-t kezeli; a TCI-n nincs hang- és IQ-folyam.
