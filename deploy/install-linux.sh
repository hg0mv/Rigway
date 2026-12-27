#!/bin/sh
# Builds Rigway from source on Debian, Ubuntu or Raspberry Pi OS. It installs
# no service: start it when you need it.
set -eu

cd "$(dirname "$0")/.."

echo "== Packages (Go, Hamlib, C compiler) =="
sudo apt-get update
sudo apt-get install -y golang-go libhamlib-utils build-essential

# Debian 12 / Raspberry Pi OS (bookworm) ships Go 1.19, which is too old.
minor=$(go env GOVERSION | sed -n 's/^go1\.\([0-9]*\).*/\1/p')
if [ "${minor:-0}" -lt 24 ]; then
	echo "The installed Go ($(go env GOVERSION)) is too old, 1.24 or newer is needed."
	echo "Get it from https://go.dev/dl/ (Raspberry Pi: linux-arm64) and run this again,"
	echo "or download a ready package from the project's releases page."
	exit 1
fi

echo "== Building =="
mkdir -p "$HOME/.local/bin"
go build -o "$HOME/.local/bin/rigway" .

echo "== Serial port permission (dialout group) =="
if ! id -nG "$USER" | grep -qw dialout; then
	sudo usermod -aG dialout "$USER"
	echo "Added to the dialout group: log out and in again for it to take effect."
fi

echo
echo "Done. Start it with:   $HOME/.local/bin/rigway"
echo "then open:             http://localhost:8080"
echo "For other machines set a password first:  $HOME/.local/bin/rigway -set-password"
