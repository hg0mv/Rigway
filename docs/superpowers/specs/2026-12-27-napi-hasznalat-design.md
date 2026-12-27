# Napi használat – tervdokumentum

Dátum: 2026. december 27. Állapot: jóváhagyva.

## Cél

A Rigway indítása után ne kelljen a rendszer hangbeállításaiban matatni, és egy átmeneti rádióhiba ne igényeljen kézi újraindítást.

## Célok

1. Ha a `rigctld` indulása nem sikerül, a Rigway magától újrapróbálja.
2. A felület figyelmeztet, ha idegen hang mehet adásba.
3. A rádió vételi és adási hangszintje látszik és állítható a felületen.

## Nem célok

- Szolgáltatásként futtatás: elvetve. A meglévő telepítő nem változik.
- Hangszintállítás Windowson, macOS-en vagy PipeWire nélküli rendszeren: ott a csúszkák nem látszanak.
- Más programok leválasztása a rádió hangkártyájáról: a Rigway csak szól.

## Megközelítések a hangszintekre

| Megközelítés | Előny | Hátrány |
| --- | --- | --- |
| A. Csak kijelző | mindenhol működik | a szintet a rendszerben kell állítani |
| **B. Kijelző és csúszkák, amelyek a hangkártya rendszerbeli szintjét állítják** | a vételi túlvezérlést is megoldja | egyelőre csak PipeWire-rel |
| C. Erősítés a Rigwayen belül | hordozható | a túlvezérelt vételt nem javítja |

**Választott: B.**

## Szabályok

### Újraindítás induláskor

- Sikertelen indulás után 5 másodpercenként új próba, amíg nem sikerül vagy a beállítás nem változik.
- A felület közben a hibát mutatja, a varázsló használható.
- A napló ugyanazt a hibát nem ismétli.

### Figyelmeztetések

- A rádió hangkártyája a rendszer alapértelmezett kimenete.
- Más program van a rádió hangkártyájára kötve (név szerint), akkor is, ha éppen hallgat.
- A rádió hangkártyája némítva van.

### Hangszintek

- Vételi csúszka: a rádió felvevő eszközének szintje. Adási csúszka: a lejátszó eszközé. 0–100%, ugyanaz a skála, mint a rendszerben.
- Vételi kijelző a felületen, amikor a hang be van kapcsolva, túlvezérlés jelzésével. Adásra a meglévő mikrofonkijelző marad.
- Aki be tud lépni, az állíthatja, távolról is.

## A megvalósítóra bízott döntések (az én javaslataim)

- A PipeWire elérése a `pw-dump` és `wpctl` programokon át, C-függőség nélkül.
- A rádió eszközei azok, amelyekre a Rigway saját hangfolyamai kapcsolódnak.
