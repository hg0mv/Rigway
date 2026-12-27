package web

import (
	"github.com/hg0mv/Rigway/msg"
	"net/http"
	"strconv"
	"strings"

	"github.com/hg0mv/Rigway/audio"
	"github.com/hg0mv/Rigway/config"
	"github.com/hg0mv/Rigway/setup"
)

// Setup connects the wizard to the program: it reads the station settings
// and applies new ones (which saves them and restarts the radio side).
type Setup struct {
	Rigctl     string
	Current    func() config.Station
	Apply      func(config.Station) error
	NeedsSetup bool
}

func (st *Setup) register(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/setup", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"station":        st.Current(),
			"needsSetup":     st.NeedsSetup,
			"audioAvailable": audio.Available,
		})
	})
	mux.HandleFunc("GET /api/setup/rigs", func(w http.ResponseWriter, r *http.Request) {
		rigs, err := setup.Rigs(st.Rigctl)
		if err != nil && len(rigs) == 0 {
			msg.Write(w, http.StatusBadGateway, msg.Wrap("setup.rigs_failed", err))
			return
		}
		writeJSON(w, rigs)
	})
	mux.HandleFunc("GET /api/setup/caps", func(w http.ResponseWriter, r *http.Request) {
		m, err := strconv.Atoi(r.URL.Query().Get("model"))
		if err != nil || m < 1 {
			msg.Write(w, http.StatusBadRequest, msg.New("setup.bad_model"))
			return
		}
		writeJSON(w, setup.RigCaps(st.Rigctl, m))
	})
	mux.HandleFunc("GET /api/setup/ports", func(w http.ResponseWriter, r *http.Request) {
		ports := setup.SerialPorts()
		if ports == nil {
			ports = []setup.Port{}
		}
		writeJSON(w, ports)
	})
	mux.HandleFunc("GET /api/setup/audio", func(w http.ResponseWriter, r *http.Request) {
		capture, playback, err := audio.ListDevices()
		resp := map[string]any{"capture": nonNil(capture), "playback": nonNil(playback)}
		if err != nil {
			resp["error"] = err.Error()
		}
		writeJSON(w, resp)
	})
	mux.HandleFunc("POST /api/setup", func(w http.ResponseWriter, r *http.Request) {
		var s config.Station
		if !readJSON(w, r, &s) {
			return
		}
		s.PTTType = strings.ToUpper(s.PTTType)
		if err := s.Validate(); err != nil {
			msg.Write(w, http.StatusBadRequest, err)
			return
		}
		if err := st.Apply(s); err != nil {
			msg.Write(w, http.StatusInternalServerError, err)
			return
		}
		writeJSON(w, map[string]bool{"ok": true})
	})
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
