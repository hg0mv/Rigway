package rig

import (
	"bufio"
	"context"
	"net"
	"os"
	"slices"
	"testing"
	"time"
)

// The test binary stands in for a rigctld that is slow to answer its first
// query and leaves a note once it has.
func TestMain(m *testing.M) {
	note := os.Getenv("RIGWAY_FAKE_RIGCTLD")
	if note == "" {
		os.Exit(m.Run())
	}
	ln, err := net.Listen("tcp", "127.0.0.1:"+os.Args[slices.Index(os.Args, "-t")+1])
	if err != nil {
		os.Exit(1)
	}
	for {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		if line, _ := bufio.NewReader(c).ReadString('\n'); line == "f\n" {
			time.Sleep(300 * time.Millisecond)
			_ = os.WriteFile(note, nil, 0o600)
			_, _ = c.Write([]byte("14074000\n"))
		}
		c.Close()
	}
}

// Hamlib's rigctld may drop connections that arrive together before it has
// answered one, so nobody else may talk to it until it has.
func TestStartDaemonWaitsForAnAnswer(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	note := t.TempDir() + "/answered"
	t.Setenv("RIGWAY_FAKE_RIGCTLD", note)
	d, err := StartDaemon(context.Background(), DaemonConfig{Binary: os.Args[0], Model: 1, Port: port})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	if _, err := os.Stat(note); err != nil {
		t.Error("returned before rigctld had answered")
	}
}
