package web

import (
	"encoding/json"
	"io/fs"
	"regexp"
	"testing"

	"github.com/hg0mv/Rigway/msg"
)

// Every text the pages ask for must be in the dictionaries.
func TestPageKeysExist(t *testing.T) {
	b, err := fs.ReadFile(msg.Files, "en.json")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]string{}
	if err := json.Unmarshal(b, &known); err != nil {
		t.Fatal(err)
	}
	use := regexp.MustCompile(`data-i18n(?:-placeholder|-aria-label|-title)?="([^"]+)"|\bt\('([^']+)'`)
	for _, page := range []string{"login.html", "setup.html", "index.html"} {
		src, err := static.ReadFile("static/" + page)
		if err != nil {
			t.Fatal(err)
		}
		found := use.FindAllStringSubmatch(string(src), -1)
		if len(found) == 0 {
			t.Errorf("%s: no translated text", page)
		}
		for _, m := range found {
			if key := m[1] + m[2]; known[key] == "" {
				t.Errorf("%s: %q is not in the dictionaries", page, key)
			}
		}
	}
}
