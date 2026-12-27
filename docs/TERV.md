# Rigway – fejlesztési terv (vázlat)

Állapot: 2026. december 27. **Cél: nyilvános kiadás.** A sorrend javaslat, a „Nyitott kérdések” eldöntése után változhat.

## Ami kész

- Jelszavas távoli elérés, csak helyben figyelő kapuk, weboldalak elleni védelem
- CAT-kapu (rigctld-kompatibilis), közös PTT-döntőbíróval és adási időkorláttal
- Böngészős VFO
- Böngészős vételi és adási hang, vízesés, HTTPS
- Beállítóvarázsló, forrásból telepítő szkript Linuxra
- Flrig- és TCI-kapu

Yaesu FT-891-en ki van próbálva a CAT, a PTT, a védelem, valamint a vételi és adási hang.

## 1. Lezárás: ami megvan, legyen kipróbálva

- [x] Az adáshang ellenőrzése monitorvevőn vagy WebSDR-en
- [x] Flrig-kapu kipróbálása fldigivel
- [x] TCI-kapu kipróbálása JTDX-szel vagy más TCI-klienssel
- [x] WSJT-X-próba a CAT-kapun, FT8-adással

**Kész, ha:** mindegyik klienssel megy a frekvencia, az üzemmód és a PTT, és a monitorozott adás tiszta.

## 2. Hitelesítés

A nyilvános kiadás és az internetes elérés előfeltétele.

- [x] Jelszavas belépés a webes felületen (vezérlés, hang, varázsló)
- [x] A CAT-, Flrig- és TCI-kapu alapból csak a helyi gépről legyen elérhető, kapcsolóval megnyitható

**Kész, ha:** jelszó nélkül sem a rádió, sem a beállítás nem érhető el a hálózatról.

## 3. Napi használat

- Telepítés szolgáltatásként: elvetve (a Rigway kézzel indul)
- [x] Hangszintek (vétel, adás) kijelzése és állítása a felületen
- [x] Figyelmeztetés, ha a rádió hangkártyája a rendszer alapértelmezett kimenete, vagy más program kötődik rá (a hangja adásba mehet)
- [x] Automatikus újrapróbálkozás, ha a `rigctld` nem indul el (az első indításkor egyszer látott `rigctld nem válaszol` hibát nem sikerült megismételni)

**Kész, ha:** bekapcsolás után kézi beavatkozás nélkül használható.

## 4. Első nyilvános kiadás

- [x] Új kinézet és angol nyelvű felület (terv: `superpowers/specs/2026-12-27-uj-felulet-design.md`)
- [x] Kész telepítőcsomagok (Linux x86-64, Raspberry Pi, Windows), hogy ne kelljen fordítani
- [x] Automatikus tesztelés és csomagkészítés (GitHub Actions)
- [x] Verziószám a programban és a felületen
- Próba Windowson és Raspberry Pi-n valódi gépen: kihagyva (nincs gép), az útmutató kipróbálatlannak jelöli
- macOS: az első kiadásban nincs csomag
- [x] Felhasználói útmutató: telepítés, bekötés, hibakeresés; angol README
- [x] A függőségek licencének ellenőrzése (GPL-3.0 kompatibilitás)
- [x] A repó átállítása nyilvánosra

**Kész, ha:** egy idegen a letöltött csomaggal, segítség nélkül be tudja üzemelni.

## 5. Távoli elérés (2. fázis)

- [x] Hang a telefonon (G.711; az Opust elvetettük, lásd `superpowers/specs/2026-12-27-tavoli-hang-design.md`)
- [ ] WebRTC-kapcsolat és relé
- [x] PTT-elengedés ellenőrzése megszakadó és késleltetett hálózaton (mobilneten, repülő módban, FT-891-gyel)

**Kész, ha:** mobilnetről használható, és a kapcsolat elvesztésekor az adás biztosan leáll.

## Később

- [x] Jelzés új verzióról (terv: `superpowers/specs/2026-12-27-frissites-jelzes-design.md`)
- Osztott üzem (B VFO) a Flrig- és TCI-kapun
- Hang a TCI-n
- További rádiótípusok kipróbálása

## Nyitott kérdések

1. A távoli elérés benne legyen az első kiadásban, vagy jöjjön utána? (A terv most utána teszi.)
2. A Windows támogatás kell-e már az első kiadásban?
3. Ki üzemeltesse a WebRTC-relét?
