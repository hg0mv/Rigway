# Hang a telefonon (távoli elérés, 3. szakasz) – terv

2026-12-27. Kiadás: `0.3.0`. Előzmény: `2026-12-27-tavoli-eleres-design.md`.

## Miért

A telefon mobilnetről már hangol és adásba kapcsol, de nem hall és nem visz át
beszédet. Ettől lesz a távoli elérés használható.

## Cél

- A telefonon egy gombbal bekapcsolható a hang: hallatszik a vétel.
- Nyomott PTT alatt a telefon mikrofonja megy a rádió hangbemenetére.
- A mikrofon szintje a telefonon állítható, és látszik (mint a helyi felületen).

## Nem cél

- Opus és relé (TURN) üzemeltetése.
- Vízesés a telefonon.
- Hallgatás lezárt képernyőnél vagy háttérben.
- Digitális üzemmódok a telefon hangján keresztül.

## Ami kudarc lenne

- A telefon hangja PTT nélkül, vagy más PTT-je alatt jut a rádióba.
- A PTT elengedése (3 másodpercen belül, kapcsolatvesztéskor) rosszabb lesz.
- A hang hibája elviszi a vezérlést.

## Korlátok

- A 0.2.0 kapcsolatfelvétele, párosítása és jelző szervere marad.
- Új függőség és új cgo-rész nincs; a három csomag ugyanúgy készül, mint most.
- A tárhely a hangot nem látja (a WebRTC titkosítása a hitelesített
  ujjlenyomattal a médiasávra is érvényes).

## Megfontolt megoldások

| Megoldás | Mellette | Ellene |
| --- | --- | --- |
| **G.711 µ-law WebRTC-médiasávban (választott)** | minden böngésző ismeri; tisztán Go, néhány sor | kb. 40 MB/óra; 4 kHz-ig |
| Opus, pion/opus (tisztán Go) | kb. 20 MB/óra | fiatal kódoló, hiányzó funkciókkal |
| Opus, libopus (cgo) | a legjobb minőség | fordítás és csomagolás három célra |

A tulajdonos a G.711-et választotta (2026-12-27). Az eredeti terv „Opus” sora
ezzel érvénytelen.

## Működés

**Kapcsolat.** A telefon az ajánlatba egy kétirányú hangsávot (PCMU) is tesz,
eleinte mikrofon nélkül, így később nem kell újra egyeztetni. A Rigway `hello`
üzenete `audio: true` mezőt kap, ha van hangja (hangkártya vagy próbahang); a
protokoll verziója marad 1. A régi oldal az új Rigwayjel, az új oldal a régi
Rigwayjel a mostani módon, hang nélkül működik tovább.

**Hang bekapcsolása.** A telefonon egy gomb, amely a lejátszást indítja és a
mikrofonra is engedélyt kér (a böngészők csak érintésre
engednek lejátszást és mikrofont). A Rigway csak ezután küld vételi hangot
(`{t:'audio', on:true}`), addig nincs hangadat-forgalom. Kikapcsolható, és a
kapcsolat bontásakor véget ér.

**Vétel.** A 12 kHz-es hang 8 kHz-re kerül (aluláteresztő szűréssel), µ-law,
20 ms-os csomagok. Saját adás közben a telefon a lejátszást némítja.

**Adás.** A telefon a mikrofont csak a saját PTT-je alatt küldi. A Rigway a
beérkező hangot ettől függetlenül csak akkor adja a rádiónak, ha a PTT gazdája
az adott telefon (ugyanaz a szabály, mint a helyi böngészőnél). A megkésett,
sorrendből kiesett csomag eldobódik; az elveszett helyén csend van.

**Mikrofon.** A böngésző saját feldolgozása kikapcsolva, mélyvágó, erősítés-
csúszka és szintmérő, mint a helyi felületen. Ha a mikrofont nem engedélyezik,
a vétel szól, a PTT működik, és az oldal jelzi, hogy nincs mikrofon.

**Beállításváltás.** Ha a Rigwayben a rádió vagy a hangeszköz megváltozik, a
telefon hangja az újat követi, a PTT előbb elenged.

## Dokumentáció

Angol és magyar útmutató (mobiladat mennyisége is), az oldal adatkezelési
tájékoztatója, a `docs/TERV.md` 5. szakasza. A „hang még nem jön” felirat
megszűnik; hang nélküli Rigwaynél jelenik csak meg ehhez hasonló.

## A megvalósítóra marad

A 12↔8 kHz-es átalakító, a csomagok időzítése, a felület elrendezése.

## Elfogadás

- Automatikusan: hang mindkét irányban két Pion-végpont és egy böngésző között;
  PTT nélkül és más PTT-je alatt semmi nem jut a hangeszközre.
- A tulajdonos, FT-891-gyel, mobilneten: hallja a vételt; adásban a
  teljesítmény a beszédet követi, az ALC a skálán belül; repülő módra
  kapcsolva adás közben a PTT 3 másodpercen belül elenged.
