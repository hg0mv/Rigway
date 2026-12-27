package web

import (
	"context"
	"github.com/hg0mv/Rigway/msg"
	"log"
	"net/http"
	"strings"
	"sync"

	"github.com/hg0mv/Rigway/mixer"
)

// Mixer sets the levels of the radio's sound card (mixer.Mixer).
type Mixer interface {
	State(context.Context) (mixer.State, error)
	Set(ctx context.Context, capture, playback *float64) error
}

// Option adds an optional part to Handler.
type Option func(*options)

type options struct{ mixer Mixer }

// WithMixer offers the sound card's levels and warnings.
func WithMixer(m Mixer) Option { return func(o *options) { o.mixer = m } }

type mixerState struct {
	Available bool           `json:"available"`
	Capture   *float64       `json:"capture"`
	Playback  *float64       `json:"playback"`
	Warnings  []*msg.Message `json:"warnings"`
}

// warnings names what could put foreign sound on air, or silence the radio.
func warnings(s mixer.State) []*msg.Message {
	w := []*msg.Message{}
	if s.DefaultOutput {
		w = append(w, msg.New("warn.default_output"))
	}
	if len(s.Others) > 0 {
		w = append(w, msg.New("warn.others", "names", strings.Join(s.Others, ", ")))
	}
	if s.CaptureMuted {
		w = append(w, msg.New("warn.capture_muted"))
	}
	if s.PlaybackMuted {
		w = append(w, msg.New("warn.playback_muted"))
	}
	return w
}

func registerMixer(mux *http.ServeMux, m Mixer) {
	var mu sync.Mutex
	last := "" // the page polls: log a lasting failure once
	mux.HandleFunc("GET /api/mixer", func(w http.ResponseWriter, r *http.Request) {
		res := mixerState{Warnings: []*msg.Message{}}
		if m != nil {
			s, err := m.State(r.Context())
			failure := ""
			if err != nil {
				failure = err.Error()
			} else {
				res = mixerState{Available: true, Capture: s.Capture, Playback: s.Playback, Warnings: warnings(s)}
			}
			mu.Lock()
			if failure != "" && failure != last && r.Context().Err() == nil {
				log.Printf("audio levels: %v", err)
			}
			last = failure
			mu.Unlock()
		}
		writeJSON(w, res)
	})

	mux.HandleFunc("POST /api/mixer", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Capture, Playback *float64
		}
		if !readJSON(w, r, &req) {
			return
		}
		inRange := func(v *float64) bool { return v == nil || (*v >= 0 && *v <= 1) }
		if (req.Capture == nil && req.Playback == nil) || !inRange(req.Capture) || !inRange(req.Playback) {
			msg.Write(w, http.StatusBadRequest, msg.New("mixer.bad_level"))
			return
		}
		if m == nil {
			msg.Write(w, http.StatusServiceUnavailable, msg.New("mixer.unavailable"))
			return
		}
		if err := m.Set(r.Context(), req.Capture, req.Playback); err != nil {
			reply(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}
