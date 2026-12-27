package web

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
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
	use := regexp.MustCompile(`data-i18n(?:-placeholder|-aria-label|-title)?="([^"]+)"|\bt\('([^']+)'|'(ui\.[a-z_.]+)'`)
	// The phone page is not built in: it goes to the web hosting.
	for _, page := range []string{"static/login.html", "static/setup.html", "static/index.html", "static/control.js", "../site/index.html", "../site/remote.js", "../site/sound.js"} {
		src, err := static.ReadFile(page)
		if strings.HasPrefix(page, "../") {
			src, err = os.ReadFile(page)
		}
		if err != nil {
			t.Fatal(err)
		}
		found := use.FindAllStringSubmatch(string(src), -1)
		if len(found) == 0 {
			t.Errorf("%s: no translated text", page)
		}
		for _, m := range found {
			if key := m[1] + m[2] + m[3]; known[key] == "" {
				t.Errorf("%s: %q is not in the dictionaries", page, key)
			}
		}
	}
}

// Every code the program can send has a text.
func TestMessageCodesExist(t *testing.T) {
	b, err := fs.ReadFile(msg.Files, "en.json")
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]string{}
	if err := json.Unmarshal(b, &known); err != nil {
		t.Fatal(err)
	}
	use := regexp.MustCompile(`msg\.(?:New|Wrap)\("([^"]+)"`)
	count := 0
	err = filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		src, err := os.ReadFile(path)
		for _, m := range use.FindAllStringSubmatch(string(src), -1) {
			count++
			if known[m[1]] == "" {
				t.Errorf("%s: %q has no text", path, m[1])
			}
		}
		return err
	})
	if err != nil || count < 30 {
		t.Fatalf("%v, %d codes found", err, count)
	}
}
