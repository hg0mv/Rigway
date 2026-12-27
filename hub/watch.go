package hub

import (
	"log"
	"sync"
	"time"
)

// Watch holds the PTT for clients that can vanish without closing anything (a
// browser or a phone that loses its network): they have to keep saying that
// they are there.
type Watch struct {
	h       *Hub
	silence time.Duration
	mu      sync.Mutex
	timers  map[string]*time.Timer
}

func NewWatch(h *Hub, silence time.Duration) *Watch {
	return &Watch{h: h, silence: silence, timers: map[string]*time.Timer{}}
}

// Key takes the PTT for owner and starts listening for its beats.
func (w *Watch) Key(owner string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if err := w.h.AcquirePTT(owner); err != nil {
		return err
	}
	w.stop(owner)
	var t *time.Timer
	t = time.AfterFunc(w.silence, func() { w.silent(owner, &t) })
	w.timers[owner] = t
	return nil
}

// Beat puts off the release of a transmitting owner. It never keys.
func (w *Watch) Beat(owner string) bool {
	w.mu.Lock()
	defer w.mu.Unlock()
	t := w.timers[owner]
	if t == nil || w.h.PTTOwner() != owner {
		return false
	}
	t.Reset(w.silence)
	return true
}

// Unkey releases the PTT at the owner's own request.
func (w *Watch) Unkey(owner string) error {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stop(owner)
	return w.h.ReleasePTT(owner)
}

// Gone releases whatever an owner held whose connection ended.
func (w *Watch) Gone(owner string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stop(owner)
	if w.h.PTTOwner() == owner {
		log.Printf("%s lost its connection while transmitting, releasing PTT", owner)
		w.release(owner)
	}
}

// release unkeys a transmitting owner; w.mu is held.
func (w *Watch) release(owner string) {
	if err := w.h.ReleasePTT(owner); err != nil {
		log.Printf("%s: releasing PTT failed, retrying: %v", owner, err)
	}
}

func (w *Watch) stop(owner string) {
	if t := w.timers[owner]; t != nil {
		t.Stop()
		delete(w.timers, owner)
	}
}

func (w *Watch) silent(owner string, t **time.Timer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.timers[owner] != *t {
		return // keyed again or released meanwhile
	}
	delete(w.timers, owner)
	if w.h.PTTOwner() == owner {
		log.Printf("%s went silent while transmitting, releasing PTT", owner)
		w.release(owner)
	}
}
