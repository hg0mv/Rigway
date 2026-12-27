# Rigway

[In English](README.md)

A Rigway rádióamatőr rádió-központ. Ő tartja a rádió CAT-kapcsolatát, egyszerre megosztja minden programoddal, és böngészőből is kezelhetővé teszi a rádiót.

![A Rigway vezérlőoldala](docs/guide/img/main-hu.png)

- **Egy rádió, több program.** A WSJT-X, a JTDX, az fldigi, a logprogramok egyszerre csatlakozhatnak rigctld, Flrig vagy TCI protokollon.
- **Egyszerre egy adó.** A PTT-t a Rigway osztja ki: egyszerre csak egy kliens adhat, a lecsatlakozó klienst azonnal visszakapcsolja vételre, az adás pedig alapból 3 percre van korlátozva.
- **Kezelés böngészőből:** hangolás, sávok és üzemmódok, S-méter, PTT, vételi hang vízeséssel, adáskor a saját mikrofonod; a gépen vagy az otthoni hálózaton telefonról is. Más hálózaton lévő telefonról is lehet hangolni és adni (hang még nincs).
- **Minden rádió, amelyet a Hamlib ismer.** Eddig valódi Yaesu FT-891-en, Linuxon van kipróbálva.

## Letöltés

Kész csomag Linuxra (x86-64), 64 bites Raspberry Pi-re és Windowsra a [kiadások oldalán](https://github.com/hg0mv/Rigway/releases) van. Csomagold ki, indítsd el a `rigway` programot, nyisd meg a http://localhost:8080 címet, és kövesd a háromlépéses beállítást.

## Útmutató

1. [Telepítés](docs/guide/hu/installation.md): Linux, Raspberry Pi, Windows, fordítás forrásból
2. [A rádió és a programok bekötése](docs/guide/hu/connecting.md): kábelek, beállítás, hang, WSJT-X, JTDX, fldigi, telefonos elérés
3. [Hibakeresés](docs/guide/hu/troubleshooting.md)
4. [Kapcsolók és fejlesztés](docs/guide/hu/development.md)

**Biztonság:** a Rigway valódi adót kapcsol. A jelszavas védelem otthoni hálózatra készült: ne tedd ki az internetre.

## Licenc

GPL-3.0, lásd [LICENSE](LICENSE). A programokba épített könyvtárak licencei: [deploy/THIRD-PARTY-LICENSES.txt](deploy/THIRD-PARTY-LICENSES.txt); a windowsos csomaghoz adott Hamlibé a csomag `hamlib-licenses` mappájában.
