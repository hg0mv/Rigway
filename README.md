# Rigway – 0. fázis prototípus

Márkafüggetlen rádió-központ: a rádió CAT-vezérlését megosztja minden programmal, és böngészőből kezelhetővé teszi.

![Rigway webes felület](docs/kepernyokep.png)

Egyetlen Go szolgáltatás, ami fogja a rádiót, és két dolgot ad:

1. **CAT-kaput** (rigctld-kompatibilis TCP, alapból a 4532-es porton): ehhez egyszerre több program csatlakozhat (WSJT-X, logprogramok, Flrig helyett bármi, ami „Hamlib NET rigctl”-t tud). A frekvencia és üzemmód parancsok átmennek, a **PTT viszont a központon keresztül**: egyszerre csak egy kliens adhat, és ha az adó kliens adás közben lecsatlakozik, a központ azonnal elengedi a PTT-t.
2. **Böngészős VFO-t** (alapból http://localhost:8080): frekvencia, hangolás (gombok, egérgörgő, kHz-beírás), sávgombok FT8 frekvenciákkal, üzemmód, S-méter, PTT (gomb vagy szóköz nyomva tartva). Ha a böngésző kapcsolata adás közben megszakad, a PTT elenged.

Védelem: adási időkorlát (alapból 3 perc, `-max-tx`).

## Követelmények

- Go 1.22+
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

## Tesztek

```sh
go test ./...
```

Az integrációs tesztek a Hamlib dummy rádióval futnak (ha a `rigctld` telepítve van): két CAT-kliens egyszerre, PTT-ütközés elutasítása (`RPRT -9`), lecsatlakozáskori PTT-elengedés, adási időkorlát.

## Felépítés

- `rig/` – rigctld-kliens (kiterjesztett válaszprotokoll, újracsatlakozás) és a saját rigctld indítása
- `hub/` – állapot-lekérdezés, PTT-döntőbíró, CAT-kapu
- `web/` – HTTP API (JSON + Server-Sent Events) és a beágyazott felület

## Ismert korlátok (0. fázis)

- Nincs még hang (WebRTC) és távoli elérés (relé): ezek az 1. és 2. fázisban jönnek.
- Nincs hitelesítés: **csak megbízható helyi hálózaton futtasd**, ne tedd ki az internetre.
- A CAT-kapu a PTT-n kívül minden parancsot átenged; a Flrig- és TCI-kapu később jön.
- Valódi rádión még nincs kipróbálva; az első teszt a Yaesu.

## Licenc

GPL-3.0, lásd [LICENSE](LICENSE).
