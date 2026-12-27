# Új kinézet és angol nyelvű felület – terv

2026-12-27. Látványterv: [2026-12-27-uj-felulet-vazlat.html](2026-12-27-uj-felulet-vazlat.html)
(böngészőben megnyitható; a jóváhagyott irány, nem pixelpontos minta).

## Miért

A mostani felület sablonos, és csak magyar. Nyilvános kiadás lesz: a
programnak felismerhető arca kell, és külföldi rádióamatőröknek is
használhatónak kell lennie.

## Cél

- Mindhárom oldal (vezérlő, belépés, beállítás) a „világos állomásnapló”
  stílusban.
- A teljes felület magyarul és angolul.
- Minden mostani funkció megmarad.

## Nem cél

- Új funkció, harmadik nyelv, választható témák.
- Kattintható vagy húzható frekvenciaskála.
- A README és a felhasználói útmutató fordítása (a TERV 4. szakaszának külön pontja).

Kudarc lenne, ha szép, de az adás állapota nem látszik rajta azonnal, vagy
telefonon nehezebb kezelni, mint a mostanit.

## Kinézet

- Világos változat: meleg törtfehér háttér, sötét tinta, egy jelzőszín
  (égetett narancs). Sötét változat: a rendszer beállítását követi
  (`prefers-color-scheme`), kapcsoló nélkül.
- Kevés doboz: a részeket vonalak választják el, nem lekerekített panelek.
- A frekvencia és a cím talpas rendszerbetűvel, a többi talpatlannal.
  Külső betűkészlet és külső fájl nincs (a program internet nélkül is fut).
- A frekvencia kHz-ben, két tizedessel: magyarul `7 093,00`, angolul
  `7,093.00`. 144 MHz-en is elfér telefonon.
- A frekvencia alatt skála, amely hangoláskor a frekvenciával együtt
  mozog. Csak kijelző; az egérgörgős hangolás megmarad rajta és a számon.
- Kiválasztott sáv és mód: aláhúzás és félkövér.
- PTT: gépen a frekvencia melletti nagy kör, keskeny képernyőn alul, teljes
  szélességben, görgetés nélkül elérhető helyen (rögzítve).
- **Adás állapota:** a PTT sötétvörösre vált, „ADÁS” feliratot kap, és a
  fejléc alatti vonal is vörös lesz. Ha más kliens ad, a felirat megnevezi.
- A vízesés a háttérszíntől a tintán át a jelzőszínig színez.
- Keskeny képernyőn a sáv- és módsor vízszintesen görgethető, a szintek és
  az erősítés összecsukva indulnak. A figyelmeztetések és a túlvezérlés
  jelzése összecsukva is látszik.
- A vezérlők valódi gombok és csúszkák maradnak; a kiválasztott állapot a
  képernyőolvasónak is jelzett (`aria-pressed`), a szöveg kontrasztja
  legalább WCAG AA.

## Nyelvek

- Alapértelmezés: magyar nyelvű böngészőben magyar, minden másban angol.
- HU/EN kapcsoló mindhárom oldalon; a böngésző megjegyzi.
- A böngészőbe kerülő szövegek egy helyen vannak, nyelvenként egy lista.
- A program üzenetei (hibák, figyelmeztetések, a rádió állapota) azonosítót
  és az esetleges részleteket küldenek, a fordítás a böngészőben történik.
  Ismeretlen azonosítónál az angol szöveg jelenik meg. A rendszertől vagy a
  Hamlibtől jövő részlet fordítatlan marad.
- Ahol nincs oldal, amely fordítson (más gépről, jelszó nélkül kapott 403),
  a program a böngésző nyelve (`Accept-Language`) szerint válaszol.
- A napló, a parancssori súgó és a `-set-password` ezentúl csak angol.
- A kapuk (CAT, Flrig, TCI) protokollja nem változik.

## Megkötés: bejelentkezés

Belépés nélkül ma csak a belépőoldal érhető el. Ha a közös stílus és
szövegek külön fájlba kerülnek, pontosan ezek a statikus fájlok adhatók ki
belépés nélkül, más nem.

## Megfontolt megoldások

| Megoldás | Mellette | Ellene |
| --- | --- | --- |
| **Sima HTML és JavaScript, közös stílus- és szövegfájl (választott)** | nincs fordítási lépés és új függőség, a program egyetlen fájl marad | a szövegcserét kézzel kell megírni (kevés kód) |
| Webes keretrendszer (pl. Svelte) | kényelmesebb, ha a felület nagyra nő | Node kell a fordításhoz; három oldalhoz sok |
| Külön angol és magyar HTML-oldalak | egyszerű | minden módosítás kétszer, elcsúsznak |

Az üzeneteknél a szerveroldali fordítás is szóba jött; azért nem, mert az
állapotüzenetet minden kliens közösen kapja, és ezek nyelve eltérhet.

## Ellenőrzés

- Teszt: a két nyelvi lista kulcsai megegyeznek, és a program minden
  üzenetazonosítójához van szöveg.
- Teszt: belépés nélkül csak a megnevezett fájlok érhetők el.
- Képernyőképek mindkét nyelven, világos és sötét változatban, gépes és
  telefonos szélességben, vétel, adás, hiba és figyelmeztetés állapotban.
- Elfogadás: a felhasználó a valódi rádióval, gépen és telefonon.

## A megvalósítóra bízva

A fájlok és azonosítók nevei, a pontos színkódok, méretek és térközök, a
töréspont.
