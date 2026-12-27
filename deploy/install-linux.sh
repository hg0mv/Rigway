#!/bin/sh
# Rigway telepítő Debianhoz, Ubuntuhoz és Raspberry Pi OS-hez.
# Lefordítja a programot, és felhasználói szolgáltatásként elindítja, így
# bekapcsolás után magától fut. A rádiót utána a böngészőben kell beállítani.
set -eu

cd "$(dirname "$0")/.."

echo "== Csomagok (Go, Hamlib, C-fordító) =="
sudo apt-get update
sudo apt-get install -y golang-go libhamlib-utils build-essential

# A Debian 12 / Raspberry Pi OS (bookworm) Go-ja 1.19, ez túl régi.
minor=$(go env GOVERSION | sed -n 's/^go1\.\([0-9]*\).*/\1/p')
if [ "${minor:-0}" -lt 22 ]; then
	echo "A telepített Go ($(go env GOVERSION)) túl régi, legalább go1.22 kell."
	echo "Tedd fel a https://go.dev/dl/ oldalról (Raspberry Pi: linux-arm64), majd futtasd újra."
	exit 1
fi

echo "== Fordítás =="
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/rigway" .

echo "== Soros port jogosultság (dialout csoport) =="
if ! id -nG "$USER" | grep -qw dialout; then
	sudo usermod -aG dialout "$USER"
	echo "Hozzáadva a dialout csoporthoz: a változás a következő bejelentkezéskor él."
fi

echo "== Szolgáltatás =="
mkdir -p "$HOME/.config/systemd/user"
cp deploy/rigway.service "$HOME/.config/systemd/user/rigway.service"
# Fusson bejelentkezés nélkül is (pl. fej nélküli Raspberry Pi-n).
sudo loginctl enable-linger "$USER"
systemctl --user daemon-reload
systemctl --user enable --now rigway.service

ip=$(hostname -I 2>/dev/null | awk '{print $1}')
echo
echo "Kész. Ezen a gépen nyisd meg böngészőben:  http://localhost:8080"
echo "Más gépről előbb jelszó kell:  $HOME/.local/bin/rigway -set-password"
echo "utána:  https://${ip:-localhost}:8443"
echo "Napló:  journalctl --user -u rigway -f"
