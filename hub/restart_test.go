package hub

import (
	"context"
	"os/exec"
	"testing"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

// A rigctld that died while transmitting may leave the radio keyed, and
// the client that keyed it no longer controls anything.
func TestRadioRestartedReleasesPTT(t *testing.T) {
	if _, err := exec.LookPath("rigctld"); err != nil {
		t.Skip("rigctld nincs telepítve")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	d, err := rig.StartDaemon(ctx, rig.DaemonConfig{Model: 1, Port: freePort(t), PTTType: "RIG"})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Stop()
	h := New(rig.NewClient(d.Addr))
	h.MaxTX = time.Hour
	defer h.Rig().Close()
	if err := h.AcquirePTT("web:egy"); err != nil {
		t.Fatal(err)
	}

	h.RadioRestarted()

	if on, err := h.Rig().PTT(); err != nil || on {
		t.Fatalf("PTT = %v, %v; elengedve kellene lennie", on, err)
	}
	if o := h.PTTOwner(); o != "" {
		t.Fatalf("a PTT gazdája még %q", o)
	}
	if err := h.AcquirePTT("web:ketto"); err != nil {
		t.Fatalf("más kliens nem tud adni: %v", err)
	}
}
