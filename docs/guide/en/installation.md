# Installation

[Magyarul](../hu/installation.md) · [Back to the README](../../../README.md)

Download the package for your system from the [releases page](https://github.com/hg0mv/Rigway/releases). `SHA256SUMS` on the same page lets you check the download.

| System | Package | Needs |
| --- | --- | --- |
| Linux PC | `rigway-…-linux-amd64.tar.gz` | Debian 12, Ubuntu 22.04 or newer |
| Raspberry Pi | `rigway-…-linux-arm64.tar.gz` | 64-bit Raspberry Pi OS (bookworm or newer) |
| Windows | `rigway-…-windows-amd64.zip` | 64-bit Windows |

Rigway is one program that you start when you need it. It installs no service.

## Linux and Raspberry Pi

*The Raspberry Pi package is tested automatically in an emulator with a simulated radio; it has not yet been tried on a real Raspberry Pi.*

```sh
sudo apt install libhamlib-utils        # Hamlib, which talks to the radio
sudo usermod -aG dialout $USER          # access to the serial port; then log out and in
tar -xzf rigway-*-linux-*.tar.gz
cd rigway-*-linux-*/
./rigway
```

Then open http://localhost:8080 in a browser. Stop the program with `Ctrl+C`.

## Windows

*The package is tested automatically with a simulated radio; it has not yet been tried with a real radio on Windows.*

1. Install the USB driver of your radio or interface cable (for the FT-891: Silicon Labs CP210x, from Silicon Labs or Yaesu).
2. Unpack the whole zip into a folder. Hamlib is included, keep the files together.
3. Run `rigway.exe`. A console window opens; closing it stops Rigway. Windows may warn because the program is not signed. If the firewall asks, allowing private networks is enough.
4. Open http://localhost:8080.

## Building from source

You need Go 1.24 or newer, a C compiler (for sound card support) and Hamlib. On Debian, Ubuntu or Raspberry Pi OS:

```sh
git clone https://github.com/hg0mv/Rigway.git
cd Rigway
./deploy/install-linux.sh    # installs the packages and builds into ~/.local/bin
```

On other systems: `go build -o rigway .` (on Windows with MinGW-w64, on macOS with the Xcode command line tools; macOS is untested).

## Updating and removing

Rigway can tell you when a new version is out: on the machine running it, open **Setup → New versions** and tick **Tell me when there is a new version**. It is off until you do. Rigway then asks GitHub at start and once a day, and GitHub sees your IP address; nothing is downloaded or installed, you get a link to the release.

To update, unpack the new package and use it instead of the old one. Your settings are kept in `~/.config/rigway` (Windows: `%AppData%\rigway`). To remove Rigway, delete the program folder and that settings folder.

Next: [connecting the radio](connecting.md).
