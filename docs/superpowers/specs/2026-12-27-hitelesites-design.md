# Hitelesítés – tervdokumentum

Dátum: 2026. december 27. Állapot: a megközelítés és a fő szabályok jóváhagyva.

## Cél

A Rigway adót vezérel, és nyilvános kiadás lesz. Aki letölti, ne hagyhasson véletlenül olyan rendszert, amelyet más a hálózatról vagy egy weboldalról adásba kapcsolhat.

## Célok

- Más gépről a webes felület (vezérlés, hang, beállítás) csak jelszóval és HTTPS-en érhető el.
- A CAT-, Flrig- és TCI-kapu alapból csak erről a gépről érhető el.
- Idegen weboldal sem a webes felületen, sem a kapukon nem tud parancsot adni.
- Ezen a gépen a mostani használat változatlan: WSJT-X, fldigi, JTDX és a böngésző jelszó nélkül megy.

## Nem célok

- Több felhasználó, jogosultsági szintek.
- Védelem olyasvalaki ellen, aki ezen a gépen már be van jelentkezve.
- Internetre közvetlenül kitett üzem. Az a távoli elérés (2. fázis) feladata.

## Ami nem történhet meg

- Frissítés után a helyi program vagy böngésző jelszót kér.
- Jelszó nélküli telepítés kívülről elérhető.

## Megközelítések

| Megközelítés | Előny | Hátrány |
| --- | --- | --- |
| **A. Belépőoldal és munkamenet-süti, helyben jelszó nélkül** | helyben semmi nem változik; telefonon kényelmes; a WebSocket és az eseményfolyam is viszi a sütit | saját belépés- és munkamenet-kezelés |
| B. HTTP Basic hitelesítés | kevés kód | nincs kiléptetés, a böngészők a WebSocketnél következetlenek |
| C. Jelszó helyben is | több felhasználós gépen is véd | minden egyéni használót lassít |

**Választott: A.**

## Szabályok

### Ki számít helyinek

A kérés akkor helyi, ha a kapcsolat loopback címről jön, **és** a `Host` fejléc `localhost`, `127.0.0.1` vagy `::1`. A második feltétel a DNS-átkötéses támadás ellen kell.

### Webes felület

- Helyi kérés: nincs jelszó.
- Nem helyi kérés: ha nincs jelszó beállítva, minden elutasítva, magyarázó üzenettel. Ha van, HTTP-n átirányítás HTTPS-re, HTTPS-en belépés.
- Belépés után a süti 30 napig érvényes, a Rigway újraindítása után is. Jelszócsere minden munkamenetet érvénytelenít.
- A védelem minden útvonalra érvényes: `/api/*`, a hang WebSocketje és a felület oldalai. Kivétel a belépőoldal.

### Jelszó

- Megadás a Beállítás oldalon, **csak helyi kérésből**, vagy parancssorból (képernyő nélküli gép).
- Csak a jelszó kivonata tárolódik, a beállításfájl más felhasználónak nem olvasható.

### Kapuk

- Alapból csak loopback címen figyelnek, IPv4-en és IPv6-on is.
- Egy kapcsolóval megnyithatók a hálózatra. Jelszó nem kérhető, mert a protokollok nem tudnak bejelentkezni; induláskor figyelmeztetés kerül a naplóba.

### Idegen weboldalak elleni védelem

- Webes felület: ha a kérésben van `Origin`, egyeznie kell a `Host`-tal. Ez a helyi kérésekre is érvényes.
- Flrig és TCI: a böngészőből jövő (`Origin` fejlécet küldő) kérés elutasítva.
- CAT-kapu: ha a kapcsolat HTTP-kéréssel kezdődik, azonnal bontás. Enélkül egy weboldal a kérés törzsében `T 1` sort küldhetne.

## Elfogadáskor ellenőrzendő

- Másik gépről jelszó nélkül: a felület, az API, a hang és a kapuk sem érhetők el.
- Idegen eredetű PTT-kérés mind a négy bejáraton elutasítva.
- WSJT-X, fldigi és JTDX ezen a gépen változtatás nélkül működik.

## A megvalósítóra bízott döntések (az én javaslataim)

- Jelszókivonat: bcrypt. Legkisebb jelszóhossz: 8 karakter.
- Sikertelen belépések lassítása címenként.
- A munkamenet-süti aláírt, `HttpOnly`, `Secure`, `SameSite=Strict`.
- A jelszó csak helyből cserélhető, távoli belépés után sem.

## Ismert kockázatok

- Az idegen weboldalas támadás lehetőségét kódolvasásból állapítottam meg, kipróbálva nincs. A javítást először elbukó teszttel kell igazolni.
- Nem ellenőrzött, hogy a JTDX vagy más TCI-kliens küld-e `Origin` fejlécet. Ha igen, a TCI szabályát módosítani kell.
- Ha valaki ugyanezen a gépen fordított proxyt futtat a Rigway elé, a kérések helyinek látszanak. Ezt a dokumentációnak jeleznie kell.
