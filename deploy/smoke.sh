#!/bin/sh
# Tries an unpacked package as a user would: smoke.sh <folder> <version>
# It starts Rigway on Hamlib's dummy radio from another directory and waits
# until it says it is connected.
set -eu

folder=$(cd "${1:?folder}" && pwd)
version=${2:?version}
exe=$folder/rigway
if [ -f "$folder/rigway.exe" ]; then exe=$folder/rigway.exe; fi

said=$("$exe" -version | tr -d '\r')
case $said in
	*-dirty*) echo "built from uncommitted changes: $said" >&2; exit 1 ;;
	"Rigway $version" | "Rigway $version ("*) echo "$said" ;;
	*) echo "wrong version: $said, want $version" >&2; exit 1 ;;
esac

tmp=$(mktemp -d)
cd "$tmp"
"$exe" -model 1 -config config.json -cert-dir . -http 127.0.0.1:18099 -https "" \
	-cat 127.0.0.1:18100 -flrig "" -tci "" >log 2>&1 &
pid=$!
trap 'kill "$pid" 2>/dev/null || true; cat "$tmp/log"' EXIT

for _ in $(seq 60); do
	if curl -fs http://127.0.0.1:18099/api/state | grep -q '"connected":true'; then
		echo "connected to the dummy radio"
		exit 0
	fi
	sleep 1
done
echo "no connection to the dummy radio within a minute" >&2
exit 1
