package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var guidePages = []string{"installation.md", "connecting.md", "troubleshooting.md", "development.md"}

// The guide exists in two languages, its links lead somewhere, and both
// developer pages list every command line switch.
func TestDocs(t *testing.T) {
	files := []string{"README.md", "README.hu.md"}
	for _, lang := range []string{"en", "hu"} {
		for _, page := range guidePages {
			files = append(files, filepath.Join("docs", "guide", lang, page))
		}
	}
	link := regexp.MustCompile(`\]\(([^)#\s]+)(#[^)]*)?\)`)
	source, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatal(err)
	}
	flags := regexp.MustCompile(`flag\.(?:\w+Var\(&[\w.]+, |\w+\()"([\w-]+)"`).FindAllStringSubmatch(string(source), -1)
	if len(flags) < 20 {
		t.Fatalf("found only %d switches in main.go", len(flags))
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Error(err)
			continue
		}
		for _, m := range link.FindAllStringSubmatch(string(text), -1) {
			if strings.Contains(m[1], "://") {
				continue
			}
			if _, err := os.Stat(filepath.Join(filepath.Dir(file), m[1])); err != nil {
				t.Errorf("%s: broken link %s", file, m[1])
			}
		}
		if filepath.Base(file) == "development.md" {
			for _, f := range flags {
				if !strings.Contains(string(text), "`-"+f[1]+"`") {
					t.Errorf("%s: switch -%s is missing", file, f[1])
				}
			}
		}
	}
}
