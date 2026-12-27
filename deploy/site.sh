#!/bin/sh
# Puts the phone page and the signalling script into dist/site/, ready to be
# uploaded into the web hosting's "rigway" folder.
#
#   sh deploy/site.sh [folder]
set -eu
cd "$(dirname "$0")/.."

out=${1:-dist/site}
rm -rf "$out"
mkdir -p "$out"
cp site/index.html site/remote.js site/sound.js site/privacy.html site/api.php site/.htaccess "$out/"
cp web/static/style.css web/static/dial.js web/static/ptt.js web/static/control.js web/static/pairing.js "$out/"
# As the Go server does: the dictionaries in front of the language code.
{
	printf 'var builtinDictionaries = {"en":'
	cat msg/en.json
	printf ',"hu":'
	cat msg/hu.json
	printf '};\n'
	cat web/static/i18n.js
} >"$out/i18n.js"
echo "$out is ready"
