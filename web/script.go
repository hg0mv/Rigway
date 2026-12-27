package web

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"net/http"

	"github.com/hg0mv/Rigway/msg"
)

// i18nScript is static/i18n.js with both dictionaries in front, so the pages
// have their texts as soon as they have their script.
func i18nScript() http.HandlerFunc {
	read := func(files fs.FS, name string) []byte {
		b, err := fs.ReadFile(files, name)
		if err != nil {
			panic("web: " + err.Error()) // built in, so a broken build
		}
		return b
	}
	compact := func(lang string) []byte {
		var one bytes.Buffer
		if err := json.Compact(&one, read(msg.Files, lang+".json")); err != nil {
			panic("web: " + lang + ": " + err.Error())
		}
		return one.Bytes()
	}
	script := bytes.Join([][]byte{
		[]byte(`var builtinDictionaries = {"en":`), compact("en"), []byte(`,"hu":`), compact("hu"), []byte("};\n"),
		read(static, "static/i18n.js"),
	}, nil)
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		_, _ = w.Write(script)
	}
}
