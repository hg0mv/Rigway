// Package web serves the browser UI and a small JSON/SSE API.
package web

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/version"
	"io/fs"
	"net/http"
	"regexp"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/hub"
)

//go:embed static
var static embed.FS

var validID = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)

// Handler returns the HTTP handler for the UI and API.
// eng may be nil when audio is disabled; st may be nil when the setup
// wizard is not offered (tests).
func Handler(h *hub.Hub, eng *audio.Engine, st *Setup, opts ...Option) http.Handler {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	mux := http.NewServeMux()
	if st != nil {
		st.register(mux)
	}
	sub, _ := fs.Sub(static, "static")
	mux.Handle("/", http.FileServer(http.FS(sub)))
	mux.HandleFunc("GET /i18n.js", i18nScript())

	registerMixer(mux, o.mixer)

	live := &streams{watch: hub.NewWatch(h, pttSilence), open: map[string]int{}}

	mux.HandleFunc("GET /api/audio", audioHandler(h, eng))

	mux.HandleFunc("GET /api/info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"audio": eng != nil, "audioRate": audio.Rate, "needsSetup": st != nil && st.NeedsSetup, "version": version.String()})
	})

	mux.HandleFunc("GET /api/state", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, h.Snapshot())
	})

	// Server-Sent Events stream of state changes. The client id ties a
	// browser's PTT to this stream: if the stream drops, PTT is released.
	mux.HandleFunc("GET /api/events", func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if !validID.MatchString(id) {
			msg.Write(w, http.StatusBadRequest, msg.New("err.bad_id"))
			return
		}
		fl, ok := w.(http.Flusher)
		if !ok {
			msg.Write(w, http.StatusInternalServerError, msg.New("err.no_streaming"))
			return
		}
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		ch, cancel := h.Subscribe()
		defer cancel()
		live.add(id)
		defer live.remove(id)
		for {
			select {
			case <-r.Context().Done():
				return
			case s, ok := <-ch:
				if !ok {
					return
				}
				b, _ := json.Marshal(s)
				fmt.Fprintf(w, "data: %s\n\n", b)
				fl.Flush()
			}
		}
	})

	mux.HandleFunc("POST /api/freq", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Hz int64 `json:"hz"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		replyChecked(w, h.Tune(req.Hz))
	})

	mux.HandleFunc("POST /api/mode", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Mode     string `json:"mode"`
			Passband int    `json:"passband"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		replyChecked(w, h.SetModeChecked(req.Mode, req.Passband))
	})

	mux.HandleFunc("POST /api/ptt", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ID    string `json:"id"`
			On    bool   `json:"on"`
			Alive bool   `json:"alive"` // heartbeat while the button is held
		}
		if !readJSON(w, r, &req) {
			return
		}
		if !validID.MatchString(req.ID) {
			msg.Write(w, http.StatusBadRequest, msg.New("err.bad_id"))
			return
		}
		if req.Alive {
			if !live.watch.Beat("web:" + req.ID) {
				w.WriteHeader(http.StatusConflict)
				return
			}
			reply(w, nil)
			return
		}
		var err error
		if req.On {
			ok, kerr := live.key(req.ID)
			if !ok {
				msg.Write(w, http.StatusConflict, msg.New("err.no_stream"))
				return
			}
			err = kerr
		} else {
			err = live.watch.Unkey("web:" + req.ID)
		}
		if errors.Is(err, hub.ErrPTTBusy) {
			msg.Write(w, http.StatusConflict, err)
			return
		}
		reply(w, err)
	})
	return mux
}

// replyChecked answers a tuning request: a refused value is the sender's
// mistake, anything else the radio's.
func replyChecked(w http.ResponseWriter, err error) {
	if errors.Is(err, hub.ErrFreqRange) || errors.Is(err, hub.ErrUnknownMode) {
		msg.Write(w, http.StatusBadRequest, err)
		return
	}
	reply(w, err)
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		msg.Write(w, http.StatusBadRequest, msg.New("err.bad_request"))
		return false
	}
	return true
}

func reply(w http.ResponseWriter, err error) {
	if err != nil {
		msg.Write(w, http.StatusBadGateway, err)
		return
	}
	writeJSON(w, map[string]bool{"ok": true})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}
