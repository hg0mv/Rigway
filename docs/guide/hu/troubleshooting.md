# Hibakeresés

[In English](../en/troubleshooting.md) · [Vissza a README-hez](../../../README.hu.md)

## A rádió nem válaszol, vagy „Nincs kapcsolat”

- Be van kapcsolva a rádió, és be van dugva az USB-kábel?
- A beállítás oldalon megadott **sebesség** egyezik a rádió **CAT RATE** értékével?
- Jó a **port**? A kétportos rádiók az elsőt használják CAT-re.
- Nem fogja **másik program** a soros portot? Zárd be, és azt a programot [a Rigwayen át](connecting.md#a-programok-csatlakoztatása) kösd be.
- Linux: benne vagy a `dialout` csoportban? Az `id` parancs mutatja; hozzáadás után jelentkezz ki és be.
- Linux: telepítve van a Hamlib? A `rigctld --version` kiír egy verziót.

A Rigway 5 másodpercenként újrapróbálja, a hiba elhárítása után nem kell újraindítani.

## Nincs hang vagy vízesés

- Nyomd meg a **Hang bekapcsolása** gombot: a böngésző kattintás előtt nem játszik le semmit.
- Ki van választva a rádió hangkártyája a beállítás oldalon? A `./rigway -list-audio` felsorolja, mit lát a Rigway.

## Ad, de nincs teljesítmény vagy moduláció

- FT-891, SSB: az **SSB MIC SELECT** legyen `REAR`.
- Be van pipálva a **Mikrofon adáskor**, és mozog a mikrofonszint, amikor beszélsz?
- Nem túl alacsony az adási szint? A **Szintek és erősítés** résznél vagy a rendszer hangkeverőjében állítható.
- Digitális üzemmód: a programban (WSJT-X, …) a rádió hangkártyája a kimenet?

## Nem használható a mikrofon

A böngészők a mikrofont csak `localhost`-on vagy HTTPS-en engedik. Másik eszközről a `https://<cím>:8443` címet nyisd meg, és engedélyezd a mikrofont, amikor a böngésző kérdezi.

## Torz a vételi hang

Ha az oldal azt írja, hogy a vételi jel túlvezérelt, vedd lejjebb a **vételi szintet** (vagy a rádió USB-kimeneti szintjét).

## Telefonról nem jön be az oldal

- Kiírtad a `https://`-t és a `8443`-as portot?
- Van jelszó beállítva? Nélküle a Rigway más eszközt nem enged be.
- Az üres oldal vagy a végtelen töltés általában tűzfalat jelent. Ubuntun, ha az otthoni hálózatod 192.168.1.x:

```sh
sudo ufw allow from 192.168.1.0/24 to any port 8443 proto tcp
sudo ufw allow from 192.168.1.0/24 to any port 8080 proto tcp
```

Ha ugyanazon a gépen fordított proxyt teszel a Rigway elé, minden kérés helyinek látszik, és a jelszó nem véd: ilyenkor a proxynak kell hitelesítenie.

## Nyomva tartott gombnál megszakad az adás

A böngésző és a Rigway közötti kapcsolat 2,5 másodpercnél hosszabban akadt meg, többnyire gyenge Wi-Fi miatt. A Rigway szándékosan engedi el a PTT-t: engedd fel a gombot, és nyomd meg újra.

## Egy program nem tud adásba kapcsolni

Egyszerre csak egy kliens adhat; a PTT gomb kiírja, ki ad. Az adás 3 perc után megszakad (`-max-tx`).

## Hibabejelentés

[Nyiss egy hibajegyet](https://github.com/hg0mv/Rigway/issues), és add meg a verziót (az oldal alján, vagy `rigway -version`), a rendszeredet, a rádió típusát és a Rigway által a terminálba írt sorokat.
