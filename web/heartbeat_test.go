package web

import (
	"bufio"
	"context"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/rig"
)

// keyer serves a dummy rig to one browser "a" with an open event stream, and
// returns a function posting to /api/ptt.
func keyer(t *testing.T) (*hub.Hub, func(fields string) int) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld is not installed")
	}
	silence := pttSilence
	pttSilence = 300 * time.Millisecond
	t.Cleanup(func() { pttSilence = silence })
	d, err := rig.StartDaemon(context.Background(), rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: testPort(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Stop)
	h := hub.New(rig.NewClient(d.Addr))
	t.Cleanup(func() { h.Rig().Close() })
	srv := httptest.NewServer(Handler(h, nil, nil))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel) // runs before srv.Close, which waits for the stream
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events?id=a", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	if _, err := bufio.NewReader(resp.Body).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	return h, func(fields string) int {
		resp, err := http.Post(srv.URL+"/api/ptt", "application/json", strings.NewReader(`{"id":"a",`+fields+`}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
}

func releasedWithin(h *hub.Hub, d time.Duration) bool {
	for end := time.Now().Add(d); h.PTTOwner() != ""; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			return false
		}
	}
	on, _ := h.Rig().PTT()
	return !on
}

// A phone that loses its signal leaves the stream looking open.
func TestPTTReleasedWhenSilent(t *testing.T) {
	h, ptt := keyer(t)
	if code := ptt(`"on":true`); code != http.StatusOK {
		t.Fatal(code)
	}
	if !releasedWithin(h, time.Second) {
		t.Fatal("still transmitting for a silent browser")
	}
}

func TestPTTHeartbeatKeepsKey(t *testing.T) {
	h, ptt := keyer(t)
	ptt(`"on":true`)
	for range 9 {
		time.Sleep(100 * time.Millisecond)
		if code := ptt(`"alive":true`); code != http.StatusOK || h.PTTOwner() != "web:a" {
			t.Fatalf("beat: %d, owner %q", code, h.PTTOwner())
		}
	}
	if !releasedWithin(h, time.Second) {
		t.Fatal("not released after the beats stopped")
	}
}

func TestPTTHeartbeatNeverKeys(t *testing.T) {
	h, ptt := keyer(t)
	check := func(when, owner string) {
		t.Helper()
		if code := ptt(`"alive":true`); code != http.StatusConflict || h.PTTOwner() != owner {
			t.Errorf("%s: %d, owner %q", when, code, h.PTTOwner())
		}
	}
	check("never keyed", "")
	ptt(`"on":true`)
	ptt(`"on":false`)
	check("after release", "")
	if err := h.AcquirePTT("cat#1"); err != nil {
		t.Fatal(err)
	}
	check("another transmits", "cat#1")
}
