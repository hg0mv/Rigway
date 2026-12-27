// Package hub owns the radio: it polls its state, arbitrates PTT between
// clients and fans state changes out to subscribers (the web UI).
package hub

import (
	"context"
	"github.com/hg0mv/Rigway/msg"
	"log"
	"sync"
	"time"

	"github.com/hg0mv/Rigway/rig"
)

// State is a snapshot of the radio and the hub.
type State struct {
	Connected  bool         `json:"connected"`
	Freq       int64        `json:"freq"`
	Mode       string       `json:"mode"`
	Passband   int          `json:"passband"`
	PTT        bool         `json:"ptt"`
	Strength   *int         `json:"strength,omitempty"`
	PTTOwner   string       `json:"pttOwner"`
	CATClients int          `json:"catClients"`
	Error      *msg.Message `json:"error,omitempty"`
}

// ErrPTTBusy is returned when another client already transmits.
var ErrPTTBusy error = msg.New("ptt.busy")

type Hub struct {
	rig *rig.Client

	mu       sync.Mutex
	state    State
	pttOwner string
	pttSince time.Time
	// unsure: the radio did not confirm that it is receiving.
	unsure bool
	subs   map[chan State]struct{}

	// MaxTX is the transmit time limit; 0 disables it.
	MaxTX time.Duration
}

func New(r *rig.Client) *Hub {
	return &Hub{rig: r, subs: map[chan State]struct{}{}, MaxTX: 3 * time.Minute}
}

func (h *Hub) Rig() *rig.Client { return h.rig }

// Snapshot returns the current state.
func (h *Hub) Snapshot() State {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.state
}

// Subscribe returns a channel of state updates; call the cancel func when done.
func (h *Hub) Subscribe() (<-chan State, func()) {
	ch := make(chan State, 8)
	h.mu.Lock()
	h.subs[ch] = struct{}{}
	ch <- h.state
	h.mu.Unlock()
	return ch, func() {
		h.mu.Lock()
		if _, ok := h.subs[ch]; ok {
			delete(h.subs, ch)
			close(ch)
		}
		h.mu.Unlock()
	}
}

// Close ends every subscription, so open browser streams reconnect to
// whatever replaces this hub.
func (h *Hub) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for ch := range h.subs {
		delete(h.subs, ch)
		close(ch)
	}
}

// SetError marks the hub as not connected, with a reason shown in the UI.
func (h *Hub) SetError(m *msg.Message) {
	h.update(func(s *State) { s.Connected = false; s.Error = m })
}

// update applies f to the state and notifies subscribers if it changed.
func (h *Hub) update(f func(s *State)) {
	h.mu.Lock()
	defer h.mu.Unlock()
	old := h.state
	f(&h.state)
	if !stateEqual(old, h.state) {
		for ch := range h.subs {
			select {
			case ch <- h.state:
			default: // slow subscriber: drop this update, the next one follows
			}
		}
	}
}

func stateEqual(a, b State) bool {
	if (a.Strength == nil) != (b.Strength == nil) || (a.Strength != nil && *a.Strength != *b.Strength) {
		return false
	}
	a.Strength, b.Strength = nil, nil
	if (a.Error == nil) != (b.Error == nil) || (a.Error != nil && (a.Error.Code != b.Error.Code || a.Error.Text != b.Error.Text)) {
		return false
	}
	a.Error, b.Error = nil, nil
	return a == b
}

// Run polls the radio until ctx is cancelled.
func (h *Hub) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		h.poll()
		h.checkTXLimit()
		h.retryUnkey()
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		}
	}
}

func (h *Hub) poll() {
	freq, err := h.rig.Freq()
	if err != nil {
		h.update(func(s *State) { s.Connected = false; s.Error = msg.From(err) })
		return
	}
	mode, pb, merr := h.rig.Mode()
	ptt, perr := h.rig.PTT()
	var strength *int
	if v, err := h.rig.Strength(); err == nil {
		strength = &v
	}
	h.update(func(s *State) {
		s.Connected, s.Error, s.Freq, s.Strength = true, nil, freq, strength
		if merr == nil {
			s.Mode, s.Passband = mode, pb
		}
		if perr == nil {
			s.PTT = ptt
		}
	})
}

func (h *Hub) checkTXLimit() {
	h.mu.Lock()
	owner, since, limit := h.pttOwner, h.pttSince, h.MaxTX
	h.mu.Unlock()
	if owner != "" && limit > 0 && time.Since(since) > limit {
		log.Printf("transmit time limit (%s) reached, PTT released: %s", limit, owner)
		h.ReleasePTT(owner)
	}
}

// RadioRestarted unkeys the radio after its connection was rebuilt: a
// crash during transmission can leave it keyed with nobody in control.
func (h *Hub) RadioRestarted() {
	if err := h.ReleasePTT(h.PTTOwner()); err != nil {
		log.Printf("releasing PTT after restart: %v", err)
	}
}

// keepPassband as a set_mode width leaves the radio's filter alone (Hamlib's
// RIG_PASSBAND_NOCHANGE).
const keepPassband = -1

// AcquirePTT keys the radio for owner, unless someone else transmits.
func (h *Hub) AcquirePTT(owner string) error {
	h.mu.Lock()
	if h.pttOwner != "" && h.pttOwner != owner {
		h.mu.Unlock()
		return ErrPTTBusy
	}
	h.pttOwner, h.pttSince = owner, time.Now()
	h.mu.Unlock()
	if err := h.rig.SetPTT(true); err != nil {
		h.setUnsure(true) // the radio may have keyed and only the reply got lost
		h.clearOwner(owner)
		return err
	}
	h.setUnsure(false)
	h.update(func(s *State) { s.PTT = true; s.PTTOwner = owner })
	return nil
}

// ReleasePTT unkeys the radio if owner holds it. Returns ErrPTTBusy if
// another client holds the PTT.
func (h *Hub) ReleasePTT(owner string) error {
	h.mu.Lock()
	if h.pttOwner != "" && h.pttOwner != owner {
		h.mu.Unlock()
		return ErrPTTBusy
	}
	h.mu.Unlock()
	err := h.rig.SetPTT(false)
	h.setUnsure(err != nil)
	h.clearOwner(owner)
	h.update(func(s *State) {
		if err == nil {
			s.PTT = false
		}
		s.PTTOwner = ""
	})
	return err
}

func (h *Hub) clearOwner(owner string) {
	h.mu.Lock()
	if h.pttOwner == owner {
		h.pttOwner = ""
	}
	h.mu.Unlock()
}

func (h *Hub) setUnsure(v bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.unsure = v
}

// retryUnkey keeps telling the radio to receive until it confirms, as long
// as nobody else has taken the PTT.
func (h *Hub) retryUnkey() {
	h.mu.Lock()
	needed := h.unsure && h.pttOwner == ""
	h.mu.Unlock()
	if !needed || h.rig.SetPTT(false) != nil {
		return
	}
	h.setUnsure(false)
	log.Printf("PTT released after retrying")
	h.update(func(s *State) { s.PTT = false })
}

// PTTOwner returns who currently transmits ("" if nobody).
func (h *Hub) PTTOwner() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.pttOwner
}

func (h *Hub) setCATClients(delta int) {
	h.update(func(s *State) { s.CATClients += delta })
}
