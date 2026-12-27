package hub

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/hg0mv/Rigway/rig"
)

// A web page can reach the gateways of the machine it is opened on, so
// every gateway has to refuse what only a browser would send.

// A browser cannot open a raw TCP connection, but it can POST to the CAT
// port and put rigctld commands in the body.
func TestCATRejectsHTTP(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	d, err := rig.StartDaemon(context.Background(), rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: freePort(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	h := New(rig.NewClient(d.Addr))
	defer h.Rig().Close()
	addr := serveOn(t, (&CATGateway{Hub: h, Backend: d.Addr}).Serve)
	c := dialCAT(t, addr)
	defer c.c.Close()
	fmt.Fprint(c.c, "POST / HTTP/1.1\r\nHost: x\r\nContent-Length: 4\r\n\r\nT 1\n")
	c.c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if b, _ := io.ReadAll(c.rd); len(b) != 0 {
		t.Errorf("válasz érkezett: %q", b)
	}
	if owner := h.PTTOwner(); owner != "" {
		t.Errorf("HTTP-kérés adásba kapcsolta a rádiót (%s)", owner)
	}
}

func TestFlrigRejectsBrowser(t *testing.T) {
	h, _ := recordingRig(t)
	addr := serveOn(t, (&FlrigGateway{Hub: h, Xcvr: "Dummy"}).Serve)
	body := "<?xml version=\"1.0\"?><methodCall><methodName>rig.set_ptt</methodName>" +
		"<params><param><value><i4>1</i4></value></param></params></methodCall>"
	req, err := http.NewRequest("POST", "http://"+addr+"/RPC2", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", "http://evil.example")
	req.Header.Set("Content-Type", "text/plain")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Errorf("státusz %d, want 403", resp.StatusCode)
	}
	if owner := h.PTTOwner(); owner != "" {
		t.Errorf("weboldal adásba kapcsolta a rádiót (%s)", owner)
	}
}

// Even a page served from the same host and port may not connect.
func TestTCIRejectsBrowser(t *testing.T) {
	h, _ := recordingRig(t)
	addr := serveOn(t, (&TCIGateway{Hub: h}).Serve)
	for _, origin := range []string{"http://evil.example", "http://" + addr, "null"} {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		c, resp, err := websocket.Dial(ctx, "ws://"+addr,
			&websocket.DialOptions{HTTPHeader: http.Header{"Origin": {origin}}})
		cancel()
		if err == nil {
			c.CloseNow()
			t.Errorf("Origin %q: a kapcsolat létrejött", origin)
		} else if resp == nil || resp.StatusCode != http.StatusForbidden {
			t.Errorf("Origin %q: %v, want 403", origin, err)
		}
	}
}
