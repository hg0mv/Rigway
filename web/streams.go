package web

import (
	"log"
	"sync"
	"time"

	"github.com/hg0mv/Rigway/hub"
)

// streams counts the open event streams of each browser. A browser may hold
// the PTT only while it has one: the stream ending (closed tab, lost network,
// ended session) is what releases it.
type streams struct {
	h    *hub.Hub
	mu   sync.Mutex // also held while keying, so a stream cannot end in between
	open map[string]int
	// A network that goes quiet closes nothing, so a keyed browser must
	// also keep saying that it is there.
	beats map[string]*time.Timer
}

func (s *streams) add(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.open[id]++
}

// remove drops one stream and unkeys its browser.
func (s *streams) remove(id string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open[id]--; s.open[id] <= 0 {
		delete(s.open, id)
	}
	s.stop(id)
	owner := "web:" + id
	if s.h.PTTOwner() == owner {
		log.Printf("%s lost its connection while transmitting, PTT released", owner)
		_ = s.h.ReleasePTT(owner)
	}
}

// key takes the PTT for a browser; ok is false if it has no event stream.
func (s *streams) key(id string) (ok bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open[id] == 0 {
		return false, nil
	}
	if err = s.h.AcquirePTT("web:" + id); err != nil {
		return true, err
	}
	s.stop(id)
	var t *time.Timer
	t = time.AfterFunc(pttSilence, func() { s.silent(id, &t) })
	s.beats[id] = t
	return true, nil
}

// beat puts off the release of a transmitting browser. It never keys.
func (s *streams) beat(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	t := s.beats[id]
	if t == nil || s.h.PTTOwner() != "web:"+id {
		return false
	}
	t.Reset(pttSilence)
	return true
}

// unkey releases a browser's PTT at its own request.
func (s *streams) unkey(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stop(id)
	return s.h.ReleasePTT("web:" + id)
}

// stop ends the watch on a browser; s.mu is held.
func (s *streams) stop(id string) {
	if t := s.beats[id]; t != nil {
		t.Stop()
		delete(s.beats, id)
	}
}

func (s *streams) silent(id string, t **time.Timer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.beats[id] != *t {
		return // keyed again or released meanwhile
	}
	delete(s.beats, id)
	owner := "web:" + id
	if s.h.PTTOwner() == owner {
		log.Printf("%s went silent while transmitting, releasing PTT", owner)
		if err := s.h.ReleasePTT(owner); err != nil {
			log.Printf("%s: releasing PTT failed, retrying: %v", owner, err)
		}
	}
}

// How long a transmitting browser may stay silent.
var pttSilence = 2500 * time.Millisecond
