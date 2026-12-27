package main

import (
	"os"
	"path/filepath"
)

// findRigctld picks the rigctld to run: the one named on the command line,
// else the one a package put next to Rigway, else whatever is in PATH.
func findRigctld(given, exeDir, goos string) string {
	if given != "" {
		return given
	}
	name := "rigctld"
	if goos == "windows" {
		name += ".exe"
	}
	if exeDir != "" {
		if fi, err := os.Stat(filepath.Join(exeDir, name)); err == nil && !fi.IsDir() {
			return filepath.Join(exeDir, name)
		}
	}
	return "rigctld"
}

// exeDir is where the running program is, "" if that cannot be told.
func exeDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return filepath.Dir(exe)
}
