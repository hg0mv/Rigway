#!/bin/sh
# Makes one release archive: package.sh linux-amd64|linux-arm64|windows-amd64|phone-page
# (the last one is the page for a web hosting of one's own). The result goes to $DIST (default: dist). HAMLIB_ZIP may name an already
# downloaded Hamlib archive; its checksum is checked all the same.
set -eu

cd "$(dirname "$0")/.."

HAMLIB=4.6.5
HAMLIB_SHA256=2a7bfae280ec8aef1d42558b73eaef7f5f0d1dfa9fd8463c15adde5fdec63851
HAMLIB_URL=https://github.com/Hamlib/Hamlib/releases/download/$HAMLIB
HAMLIB_SRC_SHA256=90d6f1dba59417c00f8f4545131c7efd31930cd0e178598980a8210425e3852e
# The libusb DLL in the Hamlib archive is this version.
LIBUSB=1.0.24
LIBUSB_SHA256=7efd2685f7b327326dcfb85cee426d9b871fd70e22caa15bb68d595ce2a2b12a
LIBUSB_URL=https://github.com/libusb/libusb/releases/download/v$LIBUSB

# fetch <url> <sha256> <file>
fetch() {
	curl -fsSL -o "$3" "$1"
	echo "$2  $3" | sha256sum -c - >/dev/null
}

target=${1:?usage: package.sh linux-amd64|linux-arm64|windows-amd64|phone-page}
exe=rigway
case $target in
	linux-amd64) cc=${CC:-gcc} ;;
	linux-arm64) cc=${CC:-aarch64-linux-gnu-gcc} ;;
	windows-amd64) cc=${CC:-x86_64-w64-mingw32-gcc}; exe=rigway.exe ;;
	phone-page) ;;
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

if [ "$target" = phone-page ]; then
	sh deploy/site.sh "$work/$name" >/dev/null
	cp LICENSE "$work/$name/"
	(cd "$work" && zip -qr "$dist/$name.zip" "$name")
	echo "$dist/$name.zip"
	exit 0
fi

CGO_ENABLED=1 GOOS=${target%-*} GOARCH=${target#*-} CC=$cc \
	go build -trimpath -ldflags '-s -w' -o "$work/$name/$exe" .
cp LICENSE deploy/INSTALL.txt deploy/THIRD-PARTY-LICENSES.txt "$work/$name/"

if [ "$target" = windows-amd64 ]; then
	zip=${HAMLIB_ZIP:-$work/hamlib.zip}
	[ -n "${HAMLIB_ZIP:-}" ] || curl -fsSL -o "$zip" "$HAMLIB_URL/hamlib-w64-$HAMLIB.zip"
	echo "$HAMLIB_SHA256  $zip" | sha256sum -c - >/dev/null
	unzip -q "$zip" -d "$work/hamlib"
	from=$work/hamlib/hamlib-w64-$HAMLIB
	cp "$from/bin/rigctld.exe" "$from"/bin/*.dll "$work/$name/"
	mkdir "$work/$name/hamlib-licenses"
	cp "$from/COPYING.txt" "$from/COPYING.LIB.txt" "$from/LICENSE.txt" "$work/$name/hamlib-licenses/"
	# The sources go beside the packages in the release (GPL and LGPL).
	fetch "$HAMLIB_URL/hamlib-$HAMLIB.tar.gz" "$HAMLIB_SRC_SHA256" "$dist/hamlib-$HAMLIB.tar.gz"
	fetch "$LIBUSB_URL/libusb-$LIBUSB.tar.bz2" "$LIBUSB_SHA256" "$dist/libusb-$LIBUSB.tar.bz2"
	cat >"$work/$name/hamlib-licenses/SOURCE.txt" <<END
These files are unchanged from the official hamlib-w64-$HAMLIB.zip.

rigctld.exe, libhamlib-4.dll
    Hamlib $HAMLIB, GPL / LGPL (COPYING.txt, COPYING.LIB.txt, LICENSE.txt).
    Source: hamlib-$HAMLIB.tar.gz on this release's page, or
    $HAMLIB_URL/hamlib-$HAMLIB.tar.gz

libusb-1.0.dll
    libusb $LIBUSB, LGPL 2.1 or later (COPYING.LIB.txt).
    Source: libusb-$LIBUSB.tar.bz2 on this release's page, or
    $LIBUSB_URL/libusb-$LIBUSB.tar.bz2

libgcc_s_seh-1.dll
    GCC 13 runtime library, GPL 3 with the GCC Runtime Library Exception
    (https://www.gnu.org/licenses/gcc-exception-3.1.html).
    Source: https://ftp.gnu.org/gnu/gcc/

libwinpthread-1.dll
    mingw-w64 winpthreads, see ../THIRD-PARTY-LICENSES.txt.
END
	(cd "$work" && zip -qr "$dist/$name.zip" "$name")
	echo "$dist/$name.zip"
else
	tar -C "$work" -czf "$dist/$name.tar.gz" "$name"
	echo "$dist/$name.tar.gz"
fi
