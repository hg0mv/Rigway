#!/bin/sh
# Makes one release archive: package.sh linux-amd64|linux-arm64|windows-amd64
# The result goes to $DIST (default: dist). HAMLIB_ZIP may name an already
# downloaded Hamlib archive; its checksum is checked all the same.
set -eu

cd "$(dirname "$0")/.."

HAMLIB=4.6.5
HAMLIB_SHA256=2a7bfae280ec8aef1d42558b73eaef7f5f0d1dfa9fd8463c15adde5fdec63851
HAMLIB_URL=https://github.com/Hamlib/Hamlib/releases/download/$HAMLIB

target=${1:?usage: package.sh linux-amd64|linux-arm64|windows-amd64}
exe=rigway
case $target in
	linux-amd64) cc=${CC:-gcc} ;;
	linux-arm64) cc=${CC:-aarch64-linux-gnu-gcc} ;;
	windows-amd64) cc=${CC:-x86_64-w64-mingw32-gcc}; exe=rigway.exe ;;
	*) echo "unknown target: $target" >&2; exit 2 ;;
esac

version=$(sed -n 's/^const Number = "\(.*\)"$/\1/p' version/version.go)
[ -n "$version" ] || { echo "no version in version/version.go" >&2; exit 1; }
name=rigway-$version-$target
dist=${DIST:-dist}
mkdir -p "$dist"
dist=$(cd "$dist" && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/$name"

CGO_ENABLED=1 GOOS=${target%-*} GOARCH=${target#*-} CC=$cc \
	go build -trimpath -ldflags '-s -w' -o "$work/$name/$exe" .
cp LICENSE deploy/INSTALL.txt "$work/$name/"

if [ "$target" = windows-amd64 ]; then
	zip=${HAMLIB_ZIP:-$work/hamlib.zip}
	[ -n "${HAMLIB_ZIP:-}" ] || curl -fsSL -o "$zip" "$HAMLIB_URL/hamlib-w64-$HAMLIB.zip"
	echo "$HAMLIB_SHA256  $zip" | sha256sum -c - >/dev/null
	unzip -q "$zip" -d "$work/hamlib"
	from=$work/hamlib/hamlib-w64-$HAMLIB
	cp "$from/bin/rigctld.exe" "$from"/bin/*.dll "$work/$name/"
	mkdir "$work/$name/hamlib-licenses"
	cp "$from/COPYING.txt" "$from/COPYING.LIB.txt" "$from/LICENSE.txt" "$work/$name/hamlib-licenses/"
	printf '%s\n' "rigctld.exe and the DLLs beside it are Hamlib $HAMLIB, unchanged." \
		"Source code: $HAMLIB_URL/hamlib-$HAMLIB.tar.gz" >"$work/$name/hamlib-licenses/SOURCE.txt"
	(cd "$work" && zip -qr "$dist/$name.zip" "$name")
	echo "$dist/$name.zip"
else
	tar -C "$work" -czf "$dist/$name.tar.gz" "$name"
	echo "$dist/$name.tar.gz"
fi
