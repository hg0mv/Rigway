# Telepítés

[In English](../en/installation.md) · [Vissza a README-hez](../../../README.hu.md)

Töltsd le a rendszeredhez való csomagot a [kiadások oldaláról](https://github.com/hg0mv/Rigway/releases). Az ugyanott lévő `SHA256SUMS` fájllal ellenőrizheted a letöltést.

| Rendszer | Csomag | Követelmény |
| --- | --- | --- |
| Linuxos PC | `rigway-…-linux-amd64.tar.gz` | Debian 12, Ubuntu 22.04 vagy újabb |
| Raspberry Pi | `rigway-…-linux-arm64.tar.gz` | 64 bites Raspberry Pi OS (bookworm vagy újabb) |
| Windows | `rigway-…-windows-amd64.zip` | 64 bites Windows |

A Rigway egyetlen program, akkor indítod, amikor kell. Szolgáltatást nem telepít.

## Linux és Raspberry Pi

*A Raspberry Pi-s csomag automatikusan, emulátorban, szimulált rádióval ki van próbálva; valódi Raspberry Pi-n még nem.*

```sh
sudo apt install libhamlib-utils        # Hamlib, ez beszél a rádióval
sudo usermod -aG dialout $USER          # soros port jogosultság; utána jelentkezz ki és be
tar -xzf rigway-*-linux-*.tar.gz
cd rigway-*-linux-*/
./rigway
```

Ezután nyisd meg a böngészőben a http://localhost:8080 címet. A programot `Ctrl+C` állítja le.

## Windows

*A csomag automatikusan, szimulált rádióval ki van próbálva; valódi rádióval Windowson még nem.*

1. Telepítsd a rádió vagy az illesztőkábel USB-illesztőprogramját (FT-891-hez: Silicon Labs CP210x, a Silicon Labs vagy a Yaesu oldaláról).
2. Csomagold ki a teljes zip fájlt egy mappába. A Hamlib benne van, a fájlok maradjanak együtt.
3. Indítsd el a `rigway.exe` programot. Megnyílik egy parancssori ablak; ha bezárod, a Rigway leáll. A Windows figyelmeztethet, mert a program nincs aláírva. Ha a tűzfal kérdez, elég a magánhálózatot engedélyezni.
4. Nyisd meg a http://localhost:8080 címet.

## Fordítás forrásból

Go 1.24 vagy újabb, C-fordító (a hangkártya-támogatáshoz) és Hamlib kell. Debianon, Ubuntun vagy Raspberry Pi OS-en:

```sh
git clone https://github.com/hg0mv/Rigway.git
cd Rigway
./deploy/install-linux.sh    # telepíti a csomagokat, és a ~/.local/bin mappába fordít
```

Más rendszeren: `go build -o rigway .` (Windowson MinGW-w64-gyel, macOS-en az Xcode parancssori eszközeivel; a macOS nincs kipróbálva).

## Frissítés és eltávolítás

A Rigway szólni tud, ha új verzió jelent meg: a gépen, amelyen fut, nyisd meg a **Beállítás → Új verziók** részt, és pipáld be a **Szóljon, ha van új verzió** mezőt. Alapból ki van kapcsolva. Bekapcsolva induláskor és naponta egyszer megkérdezi a GitHubot, amely látja az IP-címedet; semmit nem tölt le és nem telepít, csak a kiadásra mutató linket adja.

Frissítéskor csomagold ki az új csomagot, és azt használd a régi helyett. A beállítások a `~/.config/rigway` (Windowson `%AppData%\rigway`) mappában maradnak. Eltávolításhoz töröld a program mappáját és a beállítások mappáját.

Tovább: [a rádió bekötése](connecting.md).
