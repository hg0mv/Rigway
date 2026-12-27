package rig

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// dummyDaemon is a config for a real rigctld with Hamlib's dummy radio,
// started through a wrapper that records the process id, so a test can
// kill it the way a crash would.
func dummyDaemon(t *testing.T) (DaemonConfig, func() int) {
	t.Helper()
	real, err := exec.LookPath("rigctld")
	if err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	dir := t.TempDir()
	pidFile := filepath.Join(dir, "pid")
	wrapper := filepath.Join(dir, "rigctld")
	script := fmt.Sprintf("#!/bin/sh\necho $$ > '%s'\nexec '%s' \"$@\"\n", pidFile, real)
	if err := os.WriteFile(wrapper, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	pid := func() int {
		b, err := os.ReadFile(pidFile)
		if err != nil {
			t.Fatal(err)
		}
		n, err := strconv.Atoi(strings.TrimSpace(string(b)))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	return DaemonConfig{Binary: wrapper, Model: 1, Port: port}, pid
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(8 * time.Second); time.Now().Before(end); time.Sleep(50 * time.Millisecond) {
		if ok() {
			return
		}
	}
	t.Fatalf("nem történt meg: %s", what)
}

func listening(addr string) bool {
	c, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
	if err != nil {
		return false
	}
	c.Close()
	return true
}

func TestDaemonRestartsAfterCrash(t *testing.T) {
	cfg, pid := dummyDaemon(t)
	d, err := StartDaemon(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()

	first := pid()
	if err := syscall.Kill(first, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	eventually(t, "az új rigctld válaszol", func() bool { return pid() != first && listening(d.Addr) })
}

func TestDaemonReportsRestart(t *testing.T) {
	cfg, pid := dummyDaemon(t)
	restarted := make(chan struct{}, 4)
	cfg.OnRestart = func() { restarted <- struct{}{} }
	d, err := StartDaemon(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	if len(restarted) != 0 {
		t.Fatal("az első indítás nem újraindulás")
	}

	if err := syscall.Kill(pid(), syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	select {
	case <-restarted:
	case <-time.After(8 * time.Second):
		t.Fatal("nem jött jelzés az újraindulásról")
	}
	if !listening(d.Addr) {
		t.Fatal("a jelzéskor a rigctld még nem válaszol")
	}
}

func TestDaemonStopIsFinal(t *testing.T) {
	cfg, _ := dummyDaemon(t)
	d, err := StartDaemon(context.Background(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	d.Stop()
	time.Sleep(restartDelay + 500*time.Millisecond)
	if listening(d.Addr) {
		t.Fatal("a rigctld Stop után újraindult")
	}
}
