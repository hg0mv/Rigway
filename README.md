# Rigway – prototípus

Márkafüggetlen rádió-központ: a rádió CAT-vezérlését megosztja minden programmal, és böngészőből kezelhetővé teszi.

![Rigway webes felület](docs/kepernyokep.png)

Egyetlen Go szolgáltatás, ami fogja a rádiót, és két dolgot ad:

1. **CAT-kaput** (rigctld-kompatibilis TCP, alapból a 4532-es porton): ehhez egyszerre több program csatlakozhat (WSJT-X, logprogramok, Flrig helyett bármi, ami „Hamlib NET rigctl”-t tud). A frekvencia és üzemmód parancsok átmennek, a **PTT viszont a központon keresztül**: egyszerre csak egy kliens adhat, és ha az adó kliens adás közben lecsatlakozik, a központ azonnal elengedi a PTT-t.
2. **Böngészős VFO-t** (alapból http://localhost:8080): frekvencia, hangolás (gombok, egérgörgő, kHz-beírás), sávgombok FT8 frekvenciákkal, üzemmód, S-méter, PTT (gomb vagy szóköz nyomva tartva). Ha a böngésző kapcsolata adás közben megszakad, a PTT elenged.

3. **Hangot és vízesést a böngészőben** (1. fázis): a rádió vételi hangja szól a böngészőben, alatta vízesés (0–6 kHz), és PTT alatt a böngésző mikrofonja megy a rádióba. A mikrofon hangja **csak akkor** hagyja el a böngészőt és csak akkor jut a rádióba, ha éppen az a böngésző adás alatt tartja a PTT-t.

Védelem: adási időkorlát (alapból 3 perc, `-max-tx`).

### Hang beállítása

A rádió USB-s hangkártyáját név alapján választod ki. Előbb listázd ki az eszközöket:

```sh
./rigway -list-audio
```

A beépített USB-hangkártyák általában „USB Audio CODEC” vagy „PCM2902 Audio Codec” néven jelennek meg. Elég a név egy részét megadni. A „Monitor of …” kezdetű bejegyzéseket a Rigway kihagyja, mert azok csak a lejátszott hangot hurkolják vissza.

```sh
./rigway -model 1036 -device /dev/ttyUSB0 -speed 38400 -audio-device "USB Audio CODEC"
```

Rádió nélküli próbához: `-audio-device test` (1 kHz-es teszthang és egy mozgó második hang).

A böngészők a mikrofont csak HTTPS-en vagy `localhost`-on engedik. Ezért a Rigway a 8443-as porton HTTPS-t is ad egy saját aláírású tanúsítvánnyal. Másik gépről vagy telefonról a `https://<a-gép-címe>:8443` címet nyisd meg, és az első alkalommal fogadd el a tanúsítványt.

**FT-891 tipp:** SSB-adásnál a rádió csak akkor veszi az USB-n érkező hangot, ha a menüben az SSB mikrofonforrás (SSB MIC SELECT) REAR értékre van állítva; a pontos menüpontot a kézikönyv írja le. A hangszinteket a rádió USB-szint menüpontjai és a számítógép hangkeverője állítják.

## Követelmények

- Go 1.22+
- C-fordító a hangkártya-támogatáshoz (Linux: `sudo apt install build-essential`; Windows: MinGW-w64, pl. az MSYS2-ből; macOS: `xcode-select --install`). Enélkül is lefordul (`CGO_ENABLED=0`), csak hang nélkül.
- Hamlib (`rigctld`): Debian/Ubuntu/Raspberry Pi OS: `sudo apt install libhamlib-utils`, Windows/macOS: hamlib.github.io

## Indítás

```sh
go build -o rigway .

# próba rádió nélkül (Hamlib dummy):
./rigway -model 1

# Yaesu példa (a modellszámot a `rigctl -l` listából vedd):
./rigway -model 1035 -device /dev/ttyUSB0 -speed 38400
```

Ha már fut egy rigctld, a központ azt is használhatja: `-backend 127.0.0.1:4533`.

### WSJT-X beállítása

Settings → Radio: Rig = **Hamlib NET rigctl**, Network Server = `localhost:4532`, PTT method = **CAT**. Ugyanígy állítható be bármely más program, és egyszerre is futhatnak.

## Kapcsolók

| Kapcsoló | Alapérték | Jelentés |
| --- | --- | --- |
| `-model` | 1 | Hamlib modellszám (1 = dummy) |
| `-device` | – | soros eszköz (Windows: `COM3`) |
| `-speed` | 0 | soros sebesség |
| `-ptt-type` | RIG | PTT módja: RIG (CAT), DTR, RTS, NONE |
| `-backend` | – | meglévő rigctld címe; ekkor nem indul saját |
| `-cat` | :4532 | CAT-kapu címe |
| `-http` | :8080 | webes felület címe |
| `-max-tx` | 3m | adási időkorlát, 0 = nincs |
| `-poll` | 250ms | lekérdezési időköz |
| `-audio-device` | – | hangeszköz nevének része; `test` = teszthang; üres = nincs hang |
| `-list-audio` | – | hangeszközök listázása |
| `-https` | :8443 | HTTPS cím (mikrofonhoz); üres = ki |
| `-cert-dir` | ~/.config/rigway | saját aláírású tanúsítvány helye |

## Tesztek

```sh
go test ./...
```

Az integrációs tesztek a Hamlib dummy rádióval futnak (ha a `rigctld` telepítve van): két CAT-kliens egyszerre, PTT-ütközés elutasítása (`RPRT -9`), lecsatlakozáskori PTT-elengedés, adási időkorlát.

## Felépítés

- `rig/` – rigctld-kliens (kiterjesztett válaszprotokoll, újracsatlakozás) és a saját rigctld indítása
- `hub/` – állapot-lekérdezés, PTT-döntőbíró, CAT-kapu
- `audio/` – hangkártya (miniaudio), 48↔12 kHz FIR-átalakítás, teszthang
- `web/` – HTTP API (JSON + Server-Sent Events), hang WebSocketen, HTTPS-tanúsítvány és a beágyazott felület

## Ismert korlátok (0. fázis)

- A hang egyelőre tömörítetlen 12 kHz-es PCM WebSocketen (kb. 190 kbit/s irányonként), ami otthoni hálózatra elég. Az internetes távoli eléréshez a 2. fázisban Opus-tömörítés és WebRTC-relé jön.
- Nincs hitelesítés: **csak megbízható helyi hálózaton futtasd**, ne tedd ki az internetre.
- A CAT-kapu a PTT-n kívül minden parancsot átenged; a Flrig- és TCI-kapu később jön.
- A CAT, a PTT és a védelem Yaesu FT-891-en ki van próbálva; a hang még nincs valódi rádión tesztelve.

## Licenc

GPL-3.0, lásd [LICENSE](LICENSE).
