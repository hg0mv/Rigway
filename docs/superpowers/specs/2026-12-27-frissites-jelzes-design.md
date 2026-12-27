# Jelzés új verzióról – terv

2026-12-27.

## Miért

Aki letöltötte a Rigwayt, tudja meg, hogy van újabb (javított) kiadás.

## Megfontolt megoldások

| Megoldás | Mellette | Ellene |
| --- | --- | --- |
| **Csak jelzés (választott)** | magától semmit nem változtat | a letöltés és a csere kézi |
| Jelzés és letöltés | nem kell keresgélni a fájlt | több kód, a csere így is kézi |
| Teljes önfrissítés | egy gombnyomás | Windowson kényes; aláírt kiadás kellene |

A tulajdonos a csak jelzést választotta.

## Működés

- A Beállítás oldalon **„Szóljon, ha van új verzió”** jelölő, alapból
  kikapcsolva, mellette egy mondat: ilyenkor a program a GitHubhoz fordul,
  amely látja az IP-címet. Csak a Rigway gépéről állítható.
- Bekapcsolva a Rigway bekapcsoláskor, induláskor és naponta egyszer
  lekérdezi a GitHubon a legfrissebb kiadást. A kérés nem visz adatot a
  felhasználóról.
- Ha a kiadás újabb a futónál, a vezérlő és a Beállítás oldalon sor jelenik
  meg: „Megjelent a Rigway 0.4.1”, a kiadás oldalára mutató linkkel; a naplóba
  is bekerül egyszer. A link a Rigway saját tárolójára mutat, a válaszból csak
  a verziószám származik.
- Ha a lekérdezés nem sikerül, a vezérlő oldalon nem látszik semmi, a
  Beállítás oldal írja ki. A rádió kezelését nem érinti.
- A telefonos oldalon nincs jelzés.

## Nem cél

Letöltés, telepítés, a program cseréje.

## Kiadás

`0.4.0`, a `0.3.1` javítás után. A korábbi kiadások nem jeleznek.

## Elfogadás

Automatikus tesztek álszerverrel (újabb, azonos, régebbi, hibás válasz,
kikapcsolt állapot); a tulajdonos a gépén bekapcsolja, és régebbinek
beállított verziószámmal látja a jelzést.
