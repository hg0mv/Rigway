package hub

import (
	"testing"

	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/rig"
)

func TestSameErrorNotResent(t *testing.T) {
	h := New(rig.NewClient("127.0.0.1:1"))
	defer h.Close()
	ch, cancel := h.Subscribe()
	defer cancel()
	<-ch
	h.SetError(msg.New("state.connecting"))
	h.SetError(msg.New("state.connecting"))
	if len(ch) != 1 {
		t.Fatalf("%d updates, want 1", len(ch))
	}
	<-ch
	h.SetError(msg.Wrap("state.retrying", msg.New("rig.exited")))
	if len(ch) != 1 {
		t.Fatalf("a new error: %d updates", len(ch))
	}
}
