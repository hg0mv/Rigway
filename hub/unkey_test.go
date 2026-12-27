package hub

import (
	"bufio"
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

// A radio that refuses one "receive" command (RF on the cable) must be told
// again: by then nobody holds the PTT, so nothing else would do it.
func TestRefusedUnkeyIsRetried(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	var mu sync.Mutex
	keyed, offs := false, 0
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		for r := bufio.NewReader(c); ; {
			line, err := r.ReadString('\n')
			if err != nil {
				return
			}
			reply := "RPRT 0\n"
			mu.Lock()
			switch line {
			case "+T 1\n":
				keyed = true
			case "+T 0\n":
				if offs++; offs == 1 {
					reply = "RPRT -9\n"
				} else {
					keyed = false
				}
			}
			mu.Unlock()
			c.Write([]byte(reply))
		}
	}()

	h := New(rig.NewClient(ln.Addr().String()))
	defer h.Rig().Close()
	if err := h.AcquirePTT("web:a"); err != nil {
		t.Fatal(err)
	}
	if err := h.ReleasePTT("web:a"); err == nil {
		t.Fatal("the refusal was not reported")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go h.Run(ctx, 20*time.Millisecond)
	time.Sleep(300 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if keyed {
		t.Errorf("still transmitting after %d receive commands", offs)
	}
	if offs != 2 {
		t.Errorf("%d receive commands, want 2: retried until it succeeds, no more", offs)
	}
}
