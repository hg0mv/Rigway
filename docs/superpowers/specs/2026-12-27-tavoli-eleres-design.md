# Távoli elérés (2. fázis) – terv

2026-12-27.

A hang tömörítése később G.711-re változott (nem Opus): lásd
`2026-12-27-tavoli-hang-design.md`.

## Miért

A rádió mobilnetről is kezelhető legyen, a telefonra való telepítés nélkül, a
nyilvános kiadás minden felhasználójának. Ha a kapcsolat elvész, az adás
biztosan leálljon.

## Cél

- A felhasználó a Rigwayben bekapcsolja a távoli elérést, egy QR-kódot (vagy
  linket) megnyit a telefonján, és onnantól hall, ad, hangol.
- Ha adás közben elvész a kapcsolat, a PTT 3 másodpercen belül elenged.
- A tárhely sem a hangot, sem a vezérlést nem látja.

## Nem cél

- Saját relé (TURN) üzemeltetése.
- Felhasználói fiókok, regisztráció, a rádiók listája a tárhelyen.
- Az otthoni hálózaton eddig működő elérés lecserélése.

## Ami kudarc lenne

- Idegen adásba tudja kapcsolni valaki rádióját.
- Az adó bekapcsolva marad, miután a telefon eltűnt.

## Megfontolt megoldások

| Megoldás | Mellette | Ellene |
| --- | --- | --- |
| VPN (Tailscale) és Opus | nincs üzemeltetni való | telepíteni kell a telefonra |
| **WebRTC, jelző szerver a tulajdonos webtárhelyén, relé nélkül (választott)** | a telefonra nem kell semmi | egyes hálózatokról nem jön létre a kapcsolat |
| WebRTC saját relével (VPS) | mindenhonnan működik | havidíj, üzemeltetés, idegenek forgalma |

A tulajdonos elfogadta, hogy ahol a közvetlen kapcsolat nem jön létre, ott a
távoli elérés egyelőre nem működik.

## Részek

```
telefon ──HTTPS── tárhely (statikus oldal + PHP jelző) ──HTTPS── Rigway
telefon ═══════════ WebRTC: hang + adatcsatorna ═══════════════ Rigway
```

1. **PTT-életjel (előbb, `0.1.1`-ként, a mostani felületen).** Nyomva tartás
   közben a böngésző másodpercenként életjelet küld; 2,5 másodperc csend után a
   Rigway elengedi a PTT-t. A mostani szabályok (bontás, időkorlát) maradnak.
   Régi, nyitva maradt oldal nem adhat életjel nélkül tovább 2,5 másodpercnél.
2. **Jelző szerver:** néhány PHP-fájl, adatbázis nélkül vagy a tárhely
   adatbázisával. Csak a kapcsolatfelvétel üzeneteit adja át, rövid ideig
   tárolja őket, és korlátozza a kérések számát és méretét.
3. **Rigway-oldal:** kikapcsolva indul. Bekapcsolva néhány (kb. 5)
   másodpercenként megkérdezi a tárhelyet. Hang Opus-ként, WebRTC-médiasávban;
   vezérlés és állapot adatcsatornán. A telefonról jövő hang csak PTT alatt jut
   a rádióba, mint most. A PTT ugyanazon a döntőbírón megy át, a távoli
   kliens egy a többi közül.
4. **Telefonos oldal:** a tárhelyről töltődik be, a mostani felület kezelőivel.
   A beállítás és a jelszókezelés távolról nem érhető el.
5. **Beállítható:** a jelző szerver címe (alapértéke a tulajdonosé), és saját
   TURN-relé azoknak, akiknek a közvetlen kapcsolat nem megy.

## Biztonság

- A párosításkor a Rigway hosszú, véletlen titkot készít. A QR-kód a link
  `#` utáni részében viszi, ez a tárhelyre nem jut el; a telefon megjegyzi.
- Mindkét fél ezzel a titokkal hitelesíti a kapcsolat titkosítási
  ujjlenyomatait, így a jelző szerver (vagy aki feltöri) nem tud közbeékelődni.
  Hitelesítés előtt a Rigway semmilyen parancsot és hangot nem fogad el.
- A párosítás a Rigwayben visszavonható (új titok).
- **Ami megmarad:** a telefonos oldal kódját a tárhely adja. Aki a tárhelyet
  feltöri, a kódot is kicserélheti, és megszerezheti a titkot. A tárhely
  védelme (erős jelszó, kétlépcsős belépés) ezért a rendszer része.
- A tárhely látja a felhasználók IP-címét: adatkezelési tájékoztató kell, és a
  naplókat a lehető legrövidebb ideig őrizzük.

## Korlátok

- Megosztott webtárhely (mHosting): csak PHP, folyamatosan futó program nincs.
- STUN-hoz nyilvános szerver; ez is beállítható.
- Terhelés: n bekapcsolt Rigway n/5 kérés másodpercenként. Néhány tíz
  felhasználóig várhatóan elfér; a tárhely korlátait ki kell mérni.
- A tárhely kiesése a távoli elérést mindenkinél leállítja; a helyi nem érintett.
- A telefonos oldal és a Rigway verziója eltérhet: a protokoll verziószámot
  visz, és eltérésnél érthető üzenet jelenik meg.

## A megvalósítóra marad

- Könyvtárak (várhatóan Pion a WebRTC-hez és libopus a hanghoz), mindhárom
  csomagcélra lefordítva, GPL-3.0-val összeférő licenccel. Ha emiatt a
  legkisebb Go-verzió emelkedne a mostani 1.22-ről, azt jelezni kell.
- A felület közös használata a helyi és a távoli kapcsolathoz.

## Sorrend és elfogadás

Három külön terv és kiadás: (1) PTT-életjel; (2) jelző szerver, párosítás és
vezérlés távolról; (3) hang.

Elfogadás: a telefon mobilneten, a Wi-Fi kikapcsolva csatlakozik, hangol, hall
és ad; repülő módra kapcsolva adás közben a PTT 3 másodpercen belül elenged
(álrádióval, majd FT-891-gyel).
