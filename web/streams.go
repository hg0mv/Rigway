package web

import (
	"log"
	"sync"

	"github.com/hg0mv/Rigway/hub"
)

// streams counts the open event streams of each browser. A browser may hold
// the PTT only while it has one: the stream ending (closed tab, lost network,
// ended session) is what releases it.
type streams struct {
	h    *hub.Hub
	mu   sync.Mutex // also held while keying, so a stream cannot end in between
	open map[string]int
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
	return true, s.h.AcquirePTT("web:" + id)
}
