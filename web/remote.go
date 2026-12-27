package web

import (
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/pion/stun/v4"
	qrcode "github.com/skip2/go-qrcode"

	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/remote"
)

// Phones is the running remote access (remote.Agent).
type Phones interface {
	Apply(remote.Settings)
	Status() (int, *msg.Message)
}

// RemoteSettings serves /api/remote, which turns phone access on and hands
// out the pairing link. access.Guard lets only this machine reach it.
func RemoteSettings(path string, phones Phones) http.Handler {
	var mu sync.Mutex // one change of the file at a time
	mux := http.NewServeMux()

	show := func(w http.ResponseWriter, s remote.Settings) {
		sessions, err := phones.Status()
		writeJSON(w, map[string]any{
			"enabled": s.Enabled, "link": pairingLink(s), "server": s.Server, "stun": s.STUN,
			"turn": s.TURN, "turnUser": s.TURNUser, "turnPassSet": s.TURNPass != "",
			"sessions": sessions, "error": err,
		})
	}
	load := func(w http.ResponseWriter) (remote.Settings, bool) {
		s, err := remote.Load(path)
		if err != nil {
			log.Printf("remote access settings: %v", err)
			msg.Write(w, http.StatusInternalServerError, msg.Wrap("setup.save_failed", err))
		}
		return s, err == nil
	}

	mux.HandleFunc("GET /api/remote", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if s, ok := load(w); ok {
			show(w, s)
		}
	})

	mux.HandleFunc("GET /api/remote/qr.png", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		s, ok := load(w)
		if !ok {
			return
		}
		link := pairingLink(s)
		if link == "" {
			http.NotFound(w, r)
			return
		}
		png, err := qrcode.Encode(link, qrcode.Medium, 320)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})

	mux.HandleFunc("POST /api/remote", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled   bool   `json:"enabled"`
			Server    string `json:"server"`
			STUN      string `json:"stun"`
			TURN      string `json:"turn"`
			TURNUser  string `json:"turnUser"`
			TURNPass  string `json:"turnPass"`
			NewSecret bool   `json:"newSecret"`
		}
		if !readJSON(w, r, &req) {
			return
		}
		mu.Lock()
		defer mu.Unlock()
		s, ok := load(w)
		if !ok {
			return
		}
		s.Enabled = req.Enabled
		if s.Server = strings.TrimSpace(req.Server); s.Server == "" {
			s.Server = remote.DefaultServer
		}
		if s.STUN = strings.TrimSpace(req.STUN); s.STUN == "" {
			s.STUN = remote.DefaultSTUN
		}
		s.TURN, s.TURNUser = strings.TrimSpace(req.TURN), strings.TrimSpace(req.TURNUser)
		switch {
		case s.TURN == "":
			s.TURNUser, s.TURNPass = "", ""
		case req.TURNPass != "":
			s.TURNPass = req.TURNPass
		}
		// What the WebRTC library would refuse later, with only a log line to
		// show for it, is refused here.
		if !validServer(s.Server) || !validICE(s.STUN, "stun:") ||
			(s.TURN != "" && (!validICE(s.TURN, "turn:", "turns:") || s.TURNUser == "" || s.TURNPass == "")) {
			msg.Write(w, http.StatusBadRequest, msg.New("remote.bad_settings"))
			return
		}
		if req.NewSecret || (s.Enabled && s.Secret == "") {
			s.Secret = remote.NewSecret()
		}
		if err := s.Save(path); err != nil {
			msg.Write(w, http.StatusInternalServerError, msg.Wrap("setup.save_failed", err))
			return
		}
		phones.Apply(s)
		show(w, s)
	})
	return mux
}

// pairingLink is what the phone opens. The secret follows '#', which a
// browser does not send to the server.
func pairingLink(s remote.Settings) string {
	if !s.Enabled || s.Secret == "" {
		return ""
	}
	return strings.TrimRight(s.Server, "/") + "/#" + s.Secret
}

// validICE: a STUN or TURN address of one of the given kinds.
func validICE(address string, schemes ...string) bool {
	for _, scheme := range schemes {
		if strings.HasPrefix(address, scheme) {
			_, err := stun.ParseURI(address)
			return err == nil
		}
	}
	return false
}

// validServer: the phone page needs HTTPS; plain HTTP only for trying it on
// this machine.
func validServer(server string) bool {
	u, err := url.Parse(server)
	if err != nil || u.Host == "" || u.Fragment != "" || u.RawQuery != "" {
		return false
	}
	if u.Scheme == "http" {
		ip := net.ParseIP(u.Hostname())
		return u.Hostname() == "localhost" || (ip != nil && ip.IsLoopback())
	}
	return u.Scheme == "https"
}
