package main

import (
	"os"
	"path/filepath"
	"testing"
)

// A package brings its own rigctld; the flag beats it.
func TestFindRigctld(t *testing.T) {
	empty, bundled := t.TempDir(), t.TempDir()
	for _, name := range []string{"rigctld", "rigctld.exe"} {
		if err := os.WriteFile(filepath.Join(bundled, name), nil, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	for _, c := range []struct{ flag, dir, goos, want string }{
		{"/opt/rigctld", bundled, "linux", "/opt/rigctld"},
		{"", bundled, "linux", filepath.Join(bundled, "rigctld")},
		{"", bundled, "windows", filepath.Join(bundled, "rigctld.exe")},
		{"", empty, "linux", "rigctld"},
		{"", "", "linux", "rigctld"},
	} {
		if got := findRigctld(c.flag, c.dir, c.goos); got != c.want {
			t.Errorf("%+v: %q", c, got)
		}
	}
}
