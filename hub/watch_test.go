package hub

import (
	"context"
	"errors"
	"net"
	"os/exec"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

func dummyHub(t *testing.T) *Hub {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld is not installed")
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	l.Close()
	d, err := rig.StartDaemon(context.Background(), rig.DaemonConfig{Model: 1, PTTType: "RIG", Port: port})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(d.Stop)
	h := New(rig.NewClient(d.Addr))
	t.Cleanup(func() { h.Rig().Close() })
	return h
}

func keyedAfter(h *Hub, d time.Duration) string {
	time.Sleep(d)
	return h.PTTOwner()
}

func TestWatch(t *testing.T) {
	h := dummyHub(t)
	w := NewWatch(h, 300*time.Millisecond)

	if err := w.Key("x"); err != nil {
		t.Fatal(err)
	}
	for range 6 {
		time.Sleep(100 * time.Millisecond)
		if !w.Beat("x") {
			t.Fatal("beat refused while transmitting")
		}
	}
	if owner := keyedAfter(h, 600*time.Millisecond); owner != "" {
		t.Errorf("silent client still transmits: %q", owner)
	}
	if w.Beat("x") || h.PTTOwner() != "" {
		t.Error("a beat keyed the radio")
	}

	_ = w.Key("x")
	if err := w.Unkey("x"); err != nil || h.PTTOwner() != "" {
		t.Errorf("unkey: %v, %q", err, h.PTTOwner())
	}
	_ = w.Key("x")
	w.Gone("x")
	if h.PTTOwner() != "" {
		t.Error("a client that is gone still transmits")
	}
	_ = w.Key("x")
	if err := w.Key("y"); !errors.Is(err, ErrPTTBusy) {
		t.Errorf("second key: %v", err)
	}
	w.Gone("y")
	if h.PTTOwner() != "x" {
		t.Error("one client's leaving unkeyed another")
	}
	w.Gone("x")
}

func TestCheckedControls(t *testing.T) {
	h := dummyHub(t)
	for _, hz := range []int64{0, 99_999, 3_000_000_001} {
		if err := h.Tune(hz); !errors.Is(err, ErrFreqRange) {
			t.Errorf("Tune(%d) = %v", hz, err)
		}
	}
	if err := h.Tune(14_074_000); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		mode string
		pb   int
	}{{"", 0}, {"NOPE", 0}, {"USB", -1}, {"USB", 50_001}} {
		if err := h.SetModeChecked(c.mode, c.pb); !errors.Is(err, ErrUnknownMode) {
			t.Errorf("mode %q %d = %v", c.mode, c.pb, err)
		}
	}
	if err := h.SetModeChecked("usb", 2400); err != nil {
		t.Fatal(err)
	}
}
