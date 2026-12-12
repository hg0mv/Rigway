package hub

import (
	"bufio"
	"context"
	"fmt"
	"net"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

func TestParsePTT(t *testing.T) {
	cases := []struct {
		in     string
		on, ok bool
	}{
		{"T 1\n", true, true},
		{"T 0\n", false, true},
		{"+T 1\n", true, true},
		{`\set_ptt 1` + "\n", true, true},
		{"T VFOA 0\n", false, true},
		{"t\n", false, false},
		{"F 14074000\n", false, false},
		{`\get_ptt` + "\n", false, false},
	}
	for _, c := range cases {
		on, ok := parsePTT(c.in)
		if on != c.on || ok != c.ok {
			t.Errorf("parsePTT(%q) = %v,%v; want %v,%v", c.in, on, ok, c.on, c.ok)
		}
	}
}

func freePort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}

type catClient struct {
	c  net.Conn
	rd *bufio.Reader
}

func dialCAT(t *testing.T, addr string) *catClient {
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	return &catClient{c, bufio.NewReader(c)}
}

func (cc *catClient) cmd(t *testing.T, s string) string {
	t.Helper()
	cc.c.SetDeadline(time.Now().Add(3 * time.Second))
	fmt.Fprintf(cc.c, "%s\n", s)
	line, err := cc.rd.ReadString('\n')
	if err != nil {
		t.Fatalf("%s: %v", s, err)
	}
	return strings.TrimSpace(line)
}

// Integration test against Hamlib's dummy rig. Skipped if rigctld is missing.
func TestGatewayWithDummyRig(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd, addr, err := rig.StartDaemon(ctx, rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()

	h := New(rig.NewClient(addr))
	go h.Run(ctx, 50*time.Millisecond)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go (&CATGateway{Hub: h, Backend: addr}).Serve(ln)

	a := dialCAT(t, ln.Addr().String())
	b := dialCAT(t, ln.Addr().String())
	defer b.c.Close()

	// Pass-through: one client sets, the other reads the same frequency.
	if r := a.cmd(t, "F 14074000"); r != "RPRT 0" {
		t.Fatalf("set_freq: %q", r)
	}
	if r := b.cmd(t, "f"); r != "14074000" {
		t.Fatalf("get_freq via b: %q", r)
	}

	// PTT arbitration.
	if r := a.cmd(t, "T 1"); r != "RPRT 0" {
		t.Fatalf("a T 1: %q", r)
	}
	if r := b.cmd(t, "T 1"); r != "RPRT -9" {
		t.Fatalf("b T 1 while a transmits: %q, want RPRT -9", r)
	}
	if r := b.cmd(t, "T 0"); r != "RPRT -9" {
		t.Fatalf("b must not unkey a: %q", r)
	}
	if on, _ := h.Rig().PTT(); !on {
		t.Fatal("radio should be transmitting")
	}

	// a disconnects while transmitting: the gateway must unkey.
	a.c.Close()
	deadline := time.Now().Add(2 * time.Second)
	for h.PTTOwner() != "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if on, _ := h.Rig().PTT(); on || h.PTTOwner() != "" {
		t.Fatal("PTT should be released after the transmitting client disconnects")
	}
	if r := b.cmd(t, "T 1"); r != "RPRT 0" {
		t.Fatalf("b T 1 after release: %q", r)
	}
	if r := b.cmd(t, "+T 0"); r != "set_ptt: 0" {
		t.Fatalf("extended reply: %q", r)
	}
}

func TestTXTimeLimit(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	cmd, addr, err := rig.StartDaemon(ctx, rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	h := New(rig.NewClient(addr))
	h.MaxTX = 200 * time.Millisecond
	go h.Run(ctx, 50*time.Millisecond)
	if err := h.AcquirePTT("web:x"); err != nil {
		t.Fatal(err)
	}
	time.Sleep(500 * time.Millisecond)
	if on, _ := h.Rig().PTT(); on {
		t.Fatal("TX time limit did not release PTT")
	}
}
