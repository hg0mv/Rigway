package web

import (
	"sync"
	"time"

	"github.com/hg0mv/Rigway/hub"
)

// streams counts the open event streams of each browser. A browser may hold
// the PTT only while it has one: the stream ending (closed tab, lost network,
// ended session) is what releases it, and so is its silence (hub.Watch).
type streams struct {
	watch *hub.Watch
	mu    sync.Mutex // also held while keying, so a stream cannot end in between
	open  map[string]int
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
	s.watch.Gone("web:" + id)
}

// key takes the PTT for a browser; ok is false if it has no event stream.
func (s *streams) key(id string) (ok bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.open[id] == 0 {
		return false, nil
	}
	return true, s.watch.Key("web:" + id)
}

// How long a transmitting browser may stay silent.
var pttSilence = 2500 * time.Millisecond
