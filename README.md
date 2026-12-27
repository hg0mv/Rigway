# Rigway – prototípus

Márkafüggetlen rádió-központ: a rádió CAT-vezérlését megosztja minden programmal, és böngészőből kezelhetővé teszi.

![Rigway webes felület](docs/kepernyokep.png)

Egyetlen Go szolgáltatás, ami fogja a rádiót, és ezeket adja:

1. **CAT-kaput** (rigctld-kompatibilis TCP, alapból a 4532-es porton): ehhez egyszerre több program csatlakozhat (WSJT-X, logprogramok, Flrig helyett bármi, ami „Hamlib NET rigctl”-t tud). A frekvencia és üzemmód parancsok átmennek, a **PTT viszont a központon keresztül**: egyszerre csak egy kliens adhat, és ha az adó kliens adás közben lecsatlakozik, a központ azonnal elengedi a PTT-t.

   Mellette még két kapu fut, ugyanazzal a közös PTT-zárral:
   - **Flrig-kapu** (XML-RPC, 12345-ös port): a programok úgy látják, mintha Flrig futna. Fldigi, illetve minden program, ami a Hamlib „FLRig” modelljét használja.
   - **TCI-kapu** (WebSocket, 50001-es port): a TCI vezérlő része (frekvencia, üzemmód, PTT). JTDX, MSHV, Log4OM, N1MM+ és más TCI-képes programok. A TCI-n át hang egyelőre nem megy, ahhoz továbbra is hangkártya kell.
2. **Böngészős VFO-t** (alapból http://localhost:8080): frekvencia, hangolás (gombok, egérgörgő, kHz-beírás), sávgombok FT8 frekvenciákkal, üzemmód, S-méter, PTT (gomb vagy szóköz nyomva tartva). Ha a böngésző kapcsolata adás közben megszakad, a PTT elenged.

3. **Hangot és vízesést a böngészőben** (1. fázis): a rádió vételi hangja szól a böngészőben, alatta vízesés (0–6 kHz), és PTT alatt a böngésző mikrofonja megy a rádióba. A mikrofon hangja **csak akkor** hagyja el a böngészőt és csak akkor jut a rádióba, ha éppen az a böngésző adás alatt tartja a PTT-t.

Védelem: adási időkorlát (alapból 3 perc, `-max-tx`).

### Hang beállítása

A mikrofon jelét a böngésző szűri (100 Hz alatt), és a „Mikrofonerősítés” csúszkával erősíthető. A szintmérő PTT nélkül is mutatja a jelet: beszéd közben a csúcs −12 és −6 dBFS között legyen.

A hangkártyát legegyszerűbb a varázslóban kiválasztani. Parancssorból is megy, név alapján; előbb listázd ki az eszközöket:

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

## Telepítés és első indítás

**Kész csomagból:** a kiadások oldalán Linux (x86-64), 64 bites Raspberry Pi és Windows csomag van; a teendők a csomagban lévő `INSTALL.txt`-ben. A windowsos csomag a Hamlibet is tartalmazza.

**Forrásból, Debianon / Ubuntun / Raspberry Pi OS-en:**

```sh
git clone https://github.com/hg0mv/Rigway.git
cd Rigway
./deploy/install-linux.sh
```

A szkript felteszi a szükséges csomagokat, és lefordítja a programot a `~/.local/bin` mappába. Szolgáltatást nem telepít.

**Kézzel (bármely rendszeren):**

```sh
go build -o rigway .
./rigway
```

Ezután nyisd meg a http://localhost:8080 címet. Az első indításkor a **beállítóvarázsló** jelenik meg:

1. **Rádió:** keresd meg a típust (pl. „FT-891”).
2. **Csatlakozás:** válaszd ki a soros portot. A sebességet a Hamlib alapján felajánlja; a rádió CAT RATE menüjében is ugyanezt állítsd be.
3. **Hang:** válaszd ki a rádió USB-hangkártyáját.

![Beállítóvarázsló](docs/varazslo.png)

A beállítás a `~/.config/rigway/config.json` fájlba kerül. Később a felület jobb felső sarkában lévő **Beállítás** linkkel módosíthatod, és a Rigway a program újraindítása nélkül újracsatlakozik.

A parancssori kapcsolók (`-model`, `-device`, `-speed`, `-audio-device`) továbbra is működnek, és felülírják a mentett beállítást, például rádió nélküli próbához: `./rigway -model 1 -audio-device test`.

### WSJT-X beállítása

Settings → Radio: Rig = **Hamlib NET rigctl**, Network Server = `localhost:4532`, PTT method = **CAT**. Ugyanígy állítható be bármely más program, és egyszerre is futhatnak.

### Fldigi és más Flrig-kliensek

Fldigiben: Configure → Rig Control → **flrig**, cím `127.0.0.1`, port `12345`. Hamlib-alapú programokban (pl. WSJT-X) Rig = **FLRig FLRig**, Network Server = `localhost:12345`. Ha egy Flrig-kliens adás közben elhallgat (30 mp-ig nem kérdez), a központ elengedi a PTT-t.

### TCI-kliensek

A programban TCI-t válassz, cím `localhost:50001` (más gépről a Rigway gépének címe, ehhez a Rigwayt a `-lan-gateways` kapcsolóval kell indítani). Ha a TCI-kliens adás közben bont, a PTT elenged.

A három kapu alapból csak arról a gépről érhető el, amelyiken a Rigway fut, mert ezek a protokollok nem tudnak jelszót kérni. A `-lan-gateways` kapcsolóval a hálózat többi gépe is eléri őket; ilyenkor a hálózaton bárki adásba kapcsolhatja a rádiót.

## Elérés más gépről

A Rigwayt futtató gépen minden jelszó nélkül megy. Más gépről (telefonról) a webes felület **csak jelszóval és HTTPS-en** érhető el; amíg nincs jelszó, minden kérést elutasít.

A jelszót a futtató gépen a **Beállítás** oldal „Távoli elérés” részében, vagy képernyő nélküli gépen (pl. Raspberry Pi SSH-n) a `./rigway -set-password` paranccsal állíthatod be. Utána a másik gépen a `https://<a gép címe>:8443` címet nyisd meg; a saját aláírású tanúsítványra a böngésző egyszer rákérdez. A belépés 30 napig érvényes, a jelszó megváltoztatása mindenkit kiléptet. Törlés: üres sor a `-set-password`-nek, vagy a Beállítás oldal gombja. A jelszó kivonata a beállításfájl melletti `auth.json`-ba kerül, ezért `-config` használata esetén azt a `-set-password` mellett is add meg.

A címben ki kell írni a `https://`-t. Ha a másik gépen üres marad az oldal vagy nem tölt be, valószínűleg tűzfal zárja el a portot. Ubuntun (`ufw`), ha a helyi hálózatod a 192.168.1.x:

```sh
sudo ufw allow from 192.168.1.0/24 to any port 8443 proto tcp
sudo ufw allow from 192.168.1.0/24 to any port 8080 proto tcp
```

Ha ugyanezen a gépen fordított proxyt futtatsz a Rigway elé, a kérések helyinek látszanak, és a jelszó nem véd: ilyenkor a proxynak kell hitelesítenie.

## Nyelv és megjelenés

A felület magyar nyelvű böngészőben magyarul, minden másban angolul jelenik meg; a HU/EN kapcsolóval felülírható (a váltás újratölti az oldalt). A sötét változat a rendszer beállítását követi. A napló és a parancssor angol. A szövegek a `msg/hu.json` és `msg/en.json` fájlban vannak.

## Hangszintek és figyelmeztetések

A webes felület a vízesés alatt mutatja a vételi jelet, és ha PipeWire fut (`pw-dump`, `wpctl`), a „Szintek és erősítés” rész „Vételi szint” és „Adási szint” csúszkájával a rádió hangkártyájának rendszerbeli szintjét állítja. Ha a vételi jel túlvezérelt, a vételi szintet vedd lejjebb. PipeWire nélkül (pl. Windowson) a csúszkák nem látszanak.

Ugyanitt figyelmeztetés jelenik meg, ha a rádió hangkártyája a rendszer alapértelmezett kimenete, más program van rákötve, vagy némítva van. Ilyenkor a rendszer hangjai adásba mehetnek.

Ha a `rigctld` nem indul el (pl. foglalt port), a Rigway 5 másodpercenként újrapróbálja.

## Verziószám

A `./rigway -version`, a napló első sora és a vezérlő és beállítás oldal alja mutatja, melyik változat fut, például `0.1.0 (bbca969)`; a `-dirty` végződés nem commitolt módosítást jelent. Hibabejelentéshez ezt add meg. Kiadáskor a szám a `version/version.go`-ban írandó át.

## Kapcsolók

| Kapcsoló | Alapérték | Jelentés |
| --- | --- | --- |
| `-version` | – | a verziószám kiírása és kilépés |
| `-model` | – | Hamlib modellszám (1 = dummy); felülírja a mentett beállítást |
| `-device` | – | soros eszköz (Windows: `COM3`) |
| `-speed` | 0 | soros sebesség |
| `-ptt-type` | RIG | PTT módja: RIG (CAT), DTR, RTS, NONE |
| `-backend` | – | meglévő rigctld címe; ekkor nem indul saját. Figyelem: a rigctld-hez egy ezen a gépen megnyitott weboldal is küldhet parancsot, ha a portját a böngésző nem tiltja |
| `-internal-port` | 0 | a saját rigctld portja; 0 = olyan port, amelyre a böngészők nem csatlakoznak. Más értéknél weboldal is elérheti |
| `-cat` | :4532 | CAT-kapu címe |
| `-flrig` | :12345 | Flrig-kapu címe; üres = ki |
| `-tci` | :50001 | TCI-kapu címe; üres = ki |
| `-set-password` | | a távoli elérés jelszavának beállítása, majd kilépés |
| `-lan-gateways` | ki | a CAT-, Flrig- és TCI-kapu a hálózatról is elérhető (jelszó nélkül!) |
| `-http` | :8080 | webes felület címe |
| `-max-tx` | 3m | adási időkorlát, 0 = nincs |
| `-poll` | 250ms | lekérdezési időköz |
| `-config` | ~/.config/rigway/config.json | a beállításfájl helye |
| `-rigctld` | rigctld | a rigctld program útvonala |
| `-audio-device` | – | hangeszköz nevének része; `test` = teszthang; üres = nincs hang |
| `-list-audio` | – | hangeszközök listázása |
| `-https` | :8443 | HTTPS cím (mikrofonhoz); üres = ki |
| `-cert-dir` | ~/.config/rigway | saját aláírású tanúsítvány helye |

## Tesztek

```sh
go test ./...
node --test web/*.test.js   # a mikrofon jelfeldolgozása
```

Az integrációs tesztek a Hamlib dummy rádióval futnak (ha a `rigctld` telepítve van): két CAT-kliens egyszerre, PTT-ütközés elutasítása (`RPRT -9`), lecsatlakozáskori PTT-elengedés, adási időkorlát. A Flrig-kaput a Hamlib saját FLRig-kliense (`rigctl -m 4`) is végigpróbálja, a TCI-kaput két egyszerre csatlakozó WebSocket-kliens.

## Felépítés

- `rig/` – rigctld-kliens (kiterjesztett válaszprotokoll, újracsatlakozás) és a saját rigctld indítása
- `hub/` – állapot-lekérdezés, PTT-döntőbíró, CAT-, Flrig- és TCI-kapu
- `config/` – a mentett beállítás
- `access/` – jelszó, belépés, és hogy honnan érhetők el a kapuk
- `setup/` – a varázsló adatai: Hamlib rádiólista, soros portok
- `deploy/` – forrásból telepítő szkript, csomagkészítés és a csomag próbája
- `.github/workflows/` – tesztek minden pushra, kiadás `v*` címkére
- `audio/` – hangkártya (miniaudio), 48↔12 kHz FIR-átalakítás, teszthang
- `web/` – HTTP API (JSON + Server-Sent Events), hang WebSocketen, HTTPS-tanúsítvány és a beágyazott felület

## Ismert korlátok (0. fázis)

- A hang egyelőre tömörítetlen 12 kHz-es PCM WebSocketen (kb. 190 kbit/s irányonként), ami otthoni hálózatra elég. Az internetes távoli eléréshez a 2. fázisban Opus-tömörítés és WebRTC-relé jön.
- A jelszavas védelem otthoni hálózatra készült: **ne tedd ki közvetlenül az internetre**.
- A CAT-kapu a PTT-n kívül minden parancsot átenged.
- A Flrig- és a TCI-kapu csak az A VFO-t kezeli (osztott üzem nincs), a TCI-n nincs hang- és IQ-folyam. A Flrig-kapu fldigivel, a TCI-kapu JTDX-szel ki van próbálva.
- A CAT, a PTT, a védelem, valamint a vételi és adási hang Yaesu FT-891-en ki van próbálva.

## Licenc

GPL-3.0, lásd [LICENSE](LICENSE). A kiadott programokba épített könyvtárak licencei: [deploy/THIRD-PARTY-LICENSES.txt](deploy/THIRD-PARTY-LICENSES.txt); a windowsos csomag Hamlibjéé a csomag `hamlib-licenses` mappájában.
