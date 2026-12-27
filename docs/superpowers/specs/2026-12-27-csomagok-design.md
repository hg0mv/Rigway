# Automatikus tesztelés és csomagkészítés – terv

2026-12-27.

## Miért

Nyilvános kiadás lesz: egy idegennek fordítás nélkül kell tudnia elindítani a
Rigwayt, és a hibák derüljenek ki, mielőtt a `main` ágba vagy egy kiadásba
kerülnek. A TERV 4. szakaszának két pontját fedi le: a telepítőcsomagokat és
az automatikus tesztelést.

## Cél

- Minden pushnál és pull requestnél lefutnak a tesztek.
- `v0.1.0` alakú címkére három csomag készül, egy **piszkozat** GitHub-kiadásban,
  `SHA256SUMS` fájllal. Közzétenni a tulajdonos teszi közzé, kézzel.

| Csomag | Tartalom | Követelmény |
| --- | --- | --- |
| `rigway-<v>-linux-amd64.tar.gz` | program, licenc, telepítési leírás | glibc 2.34+ (Debian 12, Ubuntu 22.04 vagy újabb); Hamlib a csomagkezelőből |
| `rigway-<v>-linux-arm64.tar.gz` | ugyanaz | 64 bites Raspberry Pi OS (bookworm vagy újabb) |
| `rigway-<v>-windows-amd64.zip` | ugyanaz és a hivatalos Hamlib (`rigctld.exe` a DLL-jeivel, licencei, forrásának linkje) | 64 bites Windows |

## Nem cél

- `.deb` csomag, Windows-telepítő, kódaláírás.
- macOS, 32 bites Raspberry Pi.
- Szolgáltatás telepítése (a Rigway kézzel indul).
- Teljes felhasználói útmutató és angol README (a TERV külön pontja). A
  csomagba csak rövid, kétnyelvű telepítési leírás kerül.

## Megfontolt megoldások

| Megoldás | Mellette | Ellene |
| --- | --- | --- |
| **Tömörített fájlok, a Windowsos Hamlibbel (választott)** | egyszerű, Windowson azonnal indul | Linuxon a Hamlibet kézzel kell telepíteni |
| Plusz `.deb` | a függőség magától települ | több kipróbálni való |
| Plusz Windows-telepítő | megszokott élmény | sok munka, aláírás nélkül figyelmeztet |

## Döntések

- **Egy gépen fordul minden.** A Windows és az ARM64 Linuxról, keresztfordítóval.
  A linuxos kiadás Ubuntu 22.04-en készül, hogy a régebbi glibc-vel is fusson.
- **A csomagot a kész állapotában próbáljuk ki**, kiadás előtt: kicsomagolás,
  indítás a Hamlib álrádiójával (`-model 1`), az `/api/state` mutassa, hogy
  csatlakozik, a verzió pedig egyezzen a címkével és ne legyen `-dirty`.
  Linux x86-64-en közvetlenül, ARM64-en Debian bookworm konténerben
  (emulálva), Windowson windowsos futtatógépen.
- **A címke és a programbeli verzió egyezik**, különben a kiadás leáll.
- **A Hamlib rögzített verziójú** (4.6.5), a letöltött fájl SHA-256 összege
  ellenőrzött.
- **A Rigway előbb a saját mappájában keresi a `rigctld`-t**, utána a
  rendszerben; a `-rigctld` kapcsoló mindkettőt felülírja. Enélkül a
  windowsos csomag nem találná meg a mellékelt Hamlibet.
- **A tesztek nem maradhatnak ki csendben:** ha a GitHubon bármelyik teszt
  `SKIP`, az hiba. Ha a Go-s, JavaScript- vagy versenyhelyzet-teszt elbukik,
  nincs csomag.
- A tesztek a `go.mod`-ban ígért Go 1.22-vel is lefordulnak.
- Az ismerten néha elbukó `TestGatewayWithDummyRig` okát ki kell deríteni és
  javítani, különben a tesztfutások megbízhatatlanok.
- A `deploy/install-linux.sh` (forrásból telepít) angol lesz és nem hoz létre
  szolgáltatást; a `deploy/rigway.service` törlődik.
- A csomagkészítés címke nélkül is kipróbálható egy próbaágról, ilyenkor
  kiadás nem jön létre.

## Kipróbálás

A GitHub-folyamatok csak a GitHubon futnak: ehhez az ágat fel kell tölteni, a
futás a privát repó ingyenes perckeretét használja.

Elfogadás: zöld tesztfutás és próbacsomagok a GitHubon; a felhasználó a
letöltött Linux-csomagot a saját gépén, a valódi rádióval elindítja. Windowsos
és Raspberry Pi-s próba valódi gépen a TERV külön pontja marad.

## Nyitott a nyilvános kiadás előtt

A csomagokban a felhasznált Go-könyvtárak licencszövegei még nincsenek benne;
ez a TERV licencellenőrzési pontja, a kiadás közzététele előtt meg kell lennie.
