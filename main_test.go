package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/access"
	"github.com/hg0mv/Rigway/version"
)

// setPasswordRun runs "rigway -set-password" with input on stdin.
func setPasswordRun(t *testing.T, config, input string) (string, error) {
	t.Helper()
	cmd := exec.Command("go", "run", ".", "-config", config, "-set-password")
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestSetPasswordFlag(t *testing.T) {
	config := filepath.Join(t.TempDir(), "config.json")
	store := access.OpenStore(filepath.Join(filepath.Dir(config), "auth.json"))

	if out, err := setPasswordRun(t, config, "titkos jelszó\n"); err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	if !store.Check("titkos jelszó") {
		t.Fatal("a jelszó nincs beállítva")
	}
	if out, err := setPasswordRun(t, config, "rövid\n"); err == nil {
		t.Errorf("rövid jelszóra sikerrel lépett ki\n%s", out)
	}
	// No input at all (a script run without stdin) must not remove it.
	if out, err := setPasswordRun(t, config, ""); err == nil {
		t.Errorf("üres bemenetre sikerrel lépett ki\n%s", out)
	}
	if !store.Check("titkos jelszó") {
		t.Fatal("a régi jelszó elveszett")
	}
	// An empty line removes the password, and says so.
	if out, err := setPasswordRun(t, config, "\n"); err != nil || !strings.Contains(out, "removed") {
		t.Errorf("törlés: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(config), "auth.json")); !os.IsNotExist(err) {
		t.Error("a jelszófájl megmaradt")
	}
}

// Without -internal-port our rigctld must land where no web page reaches it.
func TestDefaultInternalPortIsNotReachableFromBrowsers(t *testing.T) {
	p, err := internalPort(0)
	if err != nil || !access.BrowserBlocked(p) {
		t.Fatalf("belső port: %d, %v", p, err)
	}
}

func TestVersionFlag(t *testing.T) {
	out, err := exec.Command("go", "run", ".", "-version").CombinedOutput()
	if err != nil || strings.TrimSpace(string(out)) != "Rigway "+version.String() {
		t.Errorf("%v %q", err, out)
	}
}
