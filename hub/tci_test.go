package hub

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

type tciClient struct {
	c   *websocket.Conn
	got []string
}

func dialTCI(t *testing.T, addr string) *tciClient {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws://"+addr, nil)
	if err != nil {
		t.Fatal(err)
	}
	tc := &tciClient{c: c}
	tc.waitFor(t, "ready;")
	return tc
}

func (tc *tciClient) send(t *testing.T, m string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := tc.c.Write(ctx, websocket.MessageText, []byte(m)); err != nil {
		t.Fatal(err)
	}
}

// waitFor reads messages until one equals want (case-insensitive).
func (tc *tciClient) waitFor(t *testing.T, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	for {
		_, data, err := tc.c.Read(ctx)
		if err != nil {
			t.Fatalf("waiting for %q (got %q): %v", want, tc.got, err)
		}
		tc.got = append(tc.got, string(data))
		if strings.EqualFold(string(data), want) {
			return
		}
	}
}

func TestTCIGateway(t *testing.T) {
	h, _, stop := startFlrigTest(t) // a hub on Hamlib's dummy rig
	defer stop()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go (&TCIGateway{Hub: h, Device: "Dummy"}).Serve(ln)
	addr := ln.Addr().String()

	a := dialTCI(t, addr)
	if !strings.HasPrefix(a.got[0], "protocol:") {
		t.Fatalf("greeting starts with %q", a.got[0])
	}
	b := dialTCI(t, addr)
	defer b.c.CloseNow()

	// Set from one client; the reply and the other client both see it.
	a.send(t, "VFO:0,0,7074000;")
	a.waitFor(t, "vfo:0,0,7074000;")
	b.waitFor(t, "vfo:0,0,7074000;")
	if f, _ := h.Rig().Freq(); f != 7074000 {
		t.Fatalf("freq %d", f)
	}
	a.send(t, "modulation:0,DIGU;")
	a.waitFor(t, "modulation:0,digu;")
	if m, _, _ := h.Rig().Mode(); m != "PKTUSB" {
		t.Fatalf("mode %q", m)
	}
	a.send(t, "vfo:0,0;")
	a.waitFor(t, "vfo:0,0,7074000;")

	// PTT through the hub's lock.
	a.send(t, "trx:0,true;")
	a.waitFor(t, "trx:0,true;")
	b.send(t, "trx:0,true;")
	b.waitFor(t, "trx:0,false;") // refused: a transmits
	if !strings.HasPrefix(h.PTTOwner(), "tci#1") {
		t.Fatalf("owner %q", h.PTTOwner())
	}
	a.c.CloseNow()
	deadline := time.Now().Add(2 * time.Second)
	for h.PTTOwner() != "" && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if on, _ := h.Rig().PTT(); on || h.PTTOwner() != "" {
		t.Fatal("PTT should be released when the transmitting TCI client disconnects")
	}
}
