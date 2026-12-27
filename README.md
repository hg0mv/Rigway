# Rigway

[Magyarul](README.hu.md)

Rigway is a radio hub for amateur radio. It holds your transceiver's CAT connection, shares it with all your programs at once, and lets you operate the radio from a web browser.

![The Rigway control page](docs/guide/img/main-en.png)

- **One radio, many programs.** WSJT-X, JTDX, fldigi, loggers and others connect at the same time, over the rigctld, Flrig or TCI protocol.
- **One transmitter at a time.** PTT is arbitrated: only one client can key the radio, a disconnected client is unkeyed at once, and transmissions are limited to 3 minutes by default.
- **Operate from the browser:** tuning, bands and modes, S-meter, PTT, receive audio with a waterfall, and your microphone on transmit, from the same machine or from a phone on your home network. A phone on any other network can tune and transmit too (no sound yet).
- **Any radio Hamlib knows.** Tried so far on a real Yaesu FT-891, on Linux.

## Get it

Ready packages for Linux (x86-64), 64-bit Raspberry Pi and Windows are on the [releases page](https://github.com/hg0mv/Rigway/releases). Unpack, start `rigway`, open http://localhost:8080 and follow the three-step setup.

## Guide

1. [Installation](docs/guide/en/installation.md): Linux, Raspberry Pi, Windows, building from source
2. [Connecting the radio and your programs](docs/guide/en/connecting.md): cables, setup page, sound, WSJT-X, JTDX, fldigi, phone access
3. [Troubleshooting](docs/guide/en/troubleshooting.md)
4. [Command line switches and development](docs/guide/en/development.md)

**Safety:** Rigway keys a real transmitter. Its password protection is meant for a home network: do not expose it to the internet.

## Licence

GPL-3.0, see [LICENSE](LICENSE). Licences of the libraries built into the programs: [deploy/THIRD-PARTY-LICENSES.txt](deploy/THIRD-PARTY-LICENSES.txt); those of the Hamlib shipped with the Windows package are in its `hamlib-licenses` folder.
