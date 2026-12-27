package main

import (
	"flag"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const noticesFile = "deploy/THIRD-PARTY-LICENSES.txt"

var update = flag.Bool("update", false, "rewrite "+noticesFile)

// Every release package carries this file, so it must name every library
// linked into any of them, at the version linked, with its licence text.
func TestThirdPartyLicenses(t *testing.T) {
	modules := map[string]string{} // "path version" -> source directory
	for _, target := range []string{"linux/amd64", "linux/arm64", "windows/amd64"} {
		goos, goarch, _ := strings.Cut(target, "/")
		cmd := exec.Command("go", "list", "-deps", "-f",
			"{{with .Module}}{{if not .Main}}{{.Path}} {{.Version}}\t{{.Dir}}{{end}}{{end}}", ".")
		cmd.Env = append(os.Environ(), "CGO_ENABLED=1", "GOOS="+goos, "GOARCH="+goarch)
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("go list for %s: %v", target, err)
		}
		for _, line := range strings.Split(string(out), "\n") {
			if name, dir, ok := strings.Cut(line, "\t"); ok {
				modules[name] = dir
			}
		}
	}

	var want strings.Builder
	add := func(title, file string) {
		text, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		want.WriteString("\n" + strings.Repeat("=", 72) + "\n" + title + "\n" + strings.Repeat("=", 72) + "\n\n")
		want.WriteString(strings.TrimSpace(strings.ReplaceAll(string(text), "\r\n", "\n")) + "\n")
	}
	want.WriteString("Rigway is licensed under the GNU GPL version 3, see the file LICENSE.\n" +
		"The programs in the release packages also contain the following software.\n")
	add("Go runtime and standard library", "deploy/licenses/go.txt")
	names := make([]string, 0, len(modules))
	for name := range modules {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		var files []string
		for _, pattern := range []string{"LICENSE*", "COPYING*", "NOTICE*", "PATENTS*"} {
			found, _ := filepath.Glob(filepath.Join(modules[name], pattern))
			for _, f := range found {
				// Some modules also have a LICENSES folder; the file in
				// the root is the module's licence.
				if fi, err := os.Stat(f); err == nil && !fi.IsDir() {
					files = append(files, f)
				}
			}
		}
		if len(files) == 0 {
			t.Errorf("%s: no licence file", name)
		}
		for _, file := range files {
			add(name+" – "+filepath.Base(file), file)
		}
	}
	add("MinGW-w64 runtime (Windows)", "deploy/licenses/mingw-w64-runtime.txt")
	add("winpthreads, libwinpthread-1.dll (Windows)", "deploy/licenses/winpthreads.txt")

	if *update {
		if err := os.WriteFile(noticesFile, []byte(want.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, _ := os.ReadFile(noticesFile)
	if string(got) != want.String() {
		t.Errorf("%s is out of date: run go test -run ThirdPartyLicenses -update .", noticesFile)
	}
}
