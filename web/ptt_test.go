package web

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/rig"
)

// A browser's PTT lives as long as its event stream. Keying without one would
// leave nothing to release it when the connection or the session ends.
func TestPTTNeedsEventStream(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	d, err := rig.StartDaemon(context.Background(), rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: testPort(t)})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	h := hub.New(rig.NewClient(d.Addr))
	defer h.Rig().Close()
	srv := httptest.NewServer(Handler(h, nil, nil))
	defer srv.Close()

	ptt := func(on string) int {
		resp, err := http.Post(srv.URL+"/api/ptt", "application/json", strings.NewReader(`{"id":"a","on":`+on+`}`))
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := ptt("true"); code != http.StatusConflict || h.PTTOwner() != "" {
		t.Fatalf("eseményfolyam nélkül: %d, gazda %q", code, h.PTTOwner())
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	req, _ := http.NewRequestWithContext(ctx, "GET", srv.URL+"/api/events?id=a", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if _, err := bufio.NewReader(resp.Body).ReadString('\n'); err != nil {
		t.Fatal(err)
	}
	if code := ptt("true"); code != http.StatusOK || h.PTTOwner() != "web:a" {
		t.Fatalf("eseményfolyammal: %d, gazda %q", code, h.PTTOwner())
	}
	cancel()
	for end := time.Now().Add(3 * time.Second); h.PTTOwner() != ""; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("a folyam megszakadt, a PTT nem engedett el")
		}
	}
	if code := ptt("true"); code != http.StatusConflict {
		t.Errorf("a megszakadt folyam után: %d", code)
	}
	if code := ptt("false"); code != http.StatusOK {
		t.Errorf("elengedés folyam nélkül: %d", code)
	}
}

func testPort(t *testing.T) int {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port
}
