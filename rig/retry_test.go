package rig

import (
	"context"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func retryPort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

// script writes a stand-in for rigctld.
func script(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "rigctld")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestRetryUntilRigctldStarts(t *testing.T) {
	real, err := exec.LookPath("rigctld")
	if err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	count := filepath.Join(t.TempDir(), "count")
	bin := script(t, `echo x >> `+count+`
if [ $(wc -l < `+count+`) -le 2 ]; then echo "port foglalt"; exit 1; fi
exec `+real+` "$@"`)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	var reports []string
	d := StartDaemonRetrying(ctx, DaemonConfig{Binary: bin, Model: 1, PTTType: "RIG", Port: retryPort(t)},
		10*time.Millisecond, func(err error) { reports = append(reports, err.Error()) })
	if d == nil {
		t.Fatal("nem indult el")
	}
	defer d.Stop()
	// The same failure twice is reported once.
	if len(reports) != 1 || !strings.Contains(reports[0], "port foglalt") {
		t.Errorf("jelentések: %q", reports)
	}
}

// rigctld's own output must not fill the log on every attempt either.
func TestRetryShowsOutputOnce(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stderr
	os.Stderr = w
	ctx, cancel := context.WithTimeout(context.Background(), 700*time.Millisecond)
	defer cancel()
	out := make(chan string)
	go func() { b, _ := io.ReadAll(r); out <- string(b) }()
	StartDaemonRetrying(ctx, DaemonConfig{Binary: script(t, "echo zaj >&2; exit 1"), Model: 1, Port: retryPort(t)},
		50*time.Millisecond, func(error) {})
	os.Stderr = old
	w.Close()
	if n := strings.Count(<-out, "zaj"); n != 1 {
		t.Errorf("a kimenet %d-szer jelent meg", n)
	}
}

func TestRetryStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	done := make(chan *Daemon)
	go func() {
		done <- StartDaemonRetrying(ctx, DaemonConfig{Binary: script(t, "exit 1"), Model: 1, Port: retryPort(t)},
			10*time.Millisecond, func(error) {})
	}()
	select {
	case d := <-done:
		if d != nil {
			t.Fatal("elbukó rigctld mellett is visszaadott egy démont")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("nem állt le a context végén")
	}
}
