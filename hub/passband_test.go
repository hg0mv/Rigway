package hub

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

// Changing the mode through a gateway must not reset the radio's filter. In
// Hamlib a passband of 0 asks for the mode's default width (1700 Hz for
// PKTUSB on an FT-891, too narrow for FT8) and -1 means "leave it". The
// dummy rig does not tell the two apart, so this checks what rigctld is sent.

// recordingRig is a stand-in rigctld that reports the set_mode commands.
func recordingRig(t *testing.T) (*Hub, <-chan string) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	modes := make(chan string, 8)
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer c.Close()
				for rd := bufio.NewReader(c); ; {
					line, err := rd.ReadString('\n')
					if err != nil {
						return
					}
					cmd := strings.TrimPrefix(strings.TrimSpace(line), "+")
					switch {
					case cmd == "m":
						fmt.Fprint(c, "get_mode:\nMode: PKTUSB\nPassband: 3000\nRPRT 0\n")
					case strings.HasPrefix(cmd, "M "):
						modes <- cmd
						fmt.Fprint(c, "RPRT 0\n")
					default:
						fmt.Fprint(c, "RPRT 0\n")
					}
				}
			}()
		}
	}()
	h := New(rig.NewClient(ln.Addr().String()))
	t.Cleanup(h.Rig().Close)
	return h, modes
}

func wantCommand(t *testing.T, modes <-chan string, want string) {
	t.Helper()
	select {
	case got := <-modes:
		if got != want {
			t.Fatalf("rigctld parancs: %q, want %q", got, want)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("nem ment üzemmódváltás a rádió felé")
	}
}

func serveOn(t *testing.T, serve func(net.Listener) error) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go serve(ln)
	return ln.Addr().String()
}

func TestFlrigModeChangeKeepsPassband(t *testing.T) {
	h, modes := recordingRig(t)
	addr := serveOn(t, (&FlrigGateway{Hub: h, Xcvr: "Dummy"}).Serve)
	xmlrpc(t, addr, "rig.set_mode", "DATA-U")
	wantCommand(t, modes, "M PKTUSB -1")
}

func TestTCIModeChangeKeepsPassband(t *testing.T) {
	h, modes := recordingRig(t)
	a := dialTCI(t, serveOn(t, (&TCIGateway{Hub: h, Device: "Dummy"}).Serve))
	defer a.c.CloseNow()
	a.send(t, "modulation:0,DIGU;")
	wantCommand(t, modes, "M PKTUSB -1")
}
