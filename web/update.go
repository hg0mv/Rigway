package web

import (
	"log"
	"net/http"

	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/update"
)

// Updates is the running check for a newer release (update.Checker).
type Updates interface {
	Set(bool) error
	State() update.State
}

// UpdateSettings serves /api/update: what is known of a newer release, and
// whether to look at all. access.Guard lets only this machine change that.
func UpdateSettings(u Updates) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/update", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, u.State())
	})
	mux.HandleFunc("POST /api/update", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled bool `json:"enabled"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		if err := u.Set(req.Enabled); err != nil {
			log.Printf("update check settings: %v", err)
			msg.Write(w, http.StatusInternalServerError, msg.Wrap("setup.save_failed", err))
			return
		}
		writeJSON(w, u.State())
	})
	return mux
}
