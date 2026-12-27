package access

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/hg0mv/Rigway/msg"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	cookieName  = "rigway_session"
	maxFailures = 5
	lockout     = time.Minute
)

// Guard stands in front of the web interface. This machine gets in without a
// password; others need HTTPS and a login, and get nothing at all while no
// password is set.
type Guard struct {
	Store     *Store
	HTTPPort  string           // named to someone at the machine who came by its LAN address
	HTTPSPort string           // where plain HTTP from outside is sent; "" = refuse it
	Now       func() time.Time // nil = time.Now
	Recheck   time.Duration    // how often open requests re-check the session; 0 = 2 s

	mu    sync.Mutex
	tries map[string]*attempts // login attempts by address
}

type attempts struct {
	n    int
	last time.Time
}

// public are the files of the login page: all that is served without a
// session, matched exactly.
var public = map[string]bool{"/login.html": true, "/i18n.js": true, "/style.css": true}

// Wrap returns next behind the guard.
func (g *Guard) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { g.serve(w, r, next) })
}

func (g *Guard) serve(w http.ResponseWriter, r *http.Request, next http.Handler) {
	// No page may frame the interface and collect clicks meant for itself.
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("Content-Security-Policy", "frame-ancestors 'none'")
	// A browser says where a request comes from: only our own pages may
	// send one, even from this machine.
	if origin := r.Header.Get("Origin"); origin != "" && !sameOrigin(origin, r.Host) {
		msg.Write(w, http.StatusForbidden, msg.New("auth.foreign_origin"))
		return
	}
	local := isLocal(r)
	if !local {
		if !g.Store.Enabled() {
			here := "http://localhost"
			if g.HTTPPort != "" {
				here += ":" + g.HTTPPort
			}
			// Shown by the browser as it is: no page is there to translate it.
			lang := msg.Lang(r.Header.Get("Accept-Language"))
			http.Error(w, msg.Translate(lang, msg.New("auth.no_password", "url", here)), http.StatusForbidden)
			return
		}
		if r.TLS == nil {
			g.toHTTPS(w, r)
			return
		}
	}

	if r.URL.Path == "/api/login" && r.Method == http.MethodPost {
		g.login(w, r)
		return
	}
	var token string
	if !local {
		if public[r.URL.Path] && (r.Method == http.MethodGet || r.Method == http.MethodHead) {
			next.ServeHTTP(w, r)
			return
		}
		if c, err := r.Cookie(cookieName); err == nil {
			token = c.Value
		}
		if !g.Store.Valid(token, g.now()) {
			if strings.HasPrefix(r.URL.Path, "/api/") {
				msg.Write(w, http.StatusUnauthorized, msg.New("auth.login_required"))
			} else {
				http.Redirect(w, r, "/login.html", http.StatusFound)
			}
			return
		}
	}

	switch {
	case r.URL.Path == "/api/auth" && r.Method == http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(struct {
			Local       bool `json:"local"`
			PasswordSet bool `json:"passwordSet"`
		}{local, g.Store.Enabled()})
	case strings.HasPrefix(r.URL.Path, "/api/remote") && !local:
		// The link there lets its holder transmit.
		msg.Write(w, http.StatusForbidden, msg.New("remote.local_only"))
	case r.URL.Path == "/api/update" && r.Method != http.MethodGet && r.Method != http.MethodHead && !local:
		msg.Write(w, http.StatusForbidden, msg.New("update.local_only"))
	case r.URL.Path == "/api/password" && r.Method == http.MethodPost:
		g.setPassword(w, r, local)
	case local:
		next.ServeHTTP(w, r)
	default:
		g.whileValid(w, r, next, token)
	}
}

// whileValid serves a remote request and cancels it (event stream, audio)
// once its session ends, for instance because the password changed.
func (g *Guard) whileValid(w http.ResponseWriter, r *http.Request, next http.Handler, token string) {
	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	every := g.Recheck
	if every == 0 {
		every = 2 * time.Second
	}
	go func() {
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				if !g.Store.Valid(token, g.now()) {
					cancel()
					return
				}
			}
		}
	}()
	next.ServeHTTP(w, r.WithContext(ctx))
}

func (g *Guard) now() time.Time {
	if g.Now != nil {
		return g.Now()
	}
	return time.Now()
}

func sameOrigin(origin, host string) bool {
	u, err := url.Parse(origin)
	return err == nil && u.Host != "" && strings.EqualFold(u.Host, host)
}

// hostName is the Host header without the port and IPv6 brackets.
func hostName(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		return h
	}
	return strings.Trim(host, "[]")
}

// isLocal reports whether the request comes from this machine. The Host name
// is checked too: a web page whose domain resolves to 127.0.0.1 (DNS
// rebinding) connects from loopback but keeps its own name.
func isLocal(r *http.Request) bool {
	peer, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	if ip := net.ParseIP(peer); ip == nil || !ip.IsLoopback() {
		return false
	}
	switch strings.ToLower(hostName(r.Host)) {
	case "localhost", "127.0.0.1", "::1":
		return true
	}
	return false
}

func (g *Guard) toHTTPS(w http.ResponseWriter, r *http.Request) {
	name := hostName(r.Host)
	if (r.Method != http.MethodGet && r.Method != http.MethodHead) || g.HTTPSPort == "" || name == "" {
		lang := msg.Lang(r.Header.Get("Accept-Language")) // no page to translate it
		http.Error(w, msg.Translate(lang, msg.New("auth.https_only")), http.StatusForbidden)
		return
	}
	http.Redirect(w, r, "https://"+net.JoinHostPort(name, g.HTTPSPort)+r.URL.RequestURI(), http.StatusFound)
}

// attempt counts a login try before the password is checked, so that
// parallel guesses cannot slip past the limit.
func (g *Guard) attempt(addr string) bool {
	now := g.now()
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.tries == nil {
		g.tries = map[string]*attempts{}
	}
	for a, t := range g.tries { // forget old ones
		if now.Sub(t.last) > lockout && (t.n >= maxFailures || len(g.tries) > 1000) {
			delete(g.tries, a)
		}
	}
	t := g.tries[addr]
	if t == nil {
		t = &attempts{}
		g.tries[addr] = t
	}
	if t.n >= maxFailures {
		return false
	}
	t.n++
	t.last = now
	return true
}

// readPassword reads {"password":"…"}; a missing field is an error.
func readPassword(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req struct {
		Password *string `json:"password"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil || req.Password == nil {
		msg.Write(w, http.StatusBadRequest, msg.New("err.bad_request"))
		return "", false
	}
	return *req.Password, true
}

func (g *Guard) login(w http.ResponseWriter, r *http.Request) {
	pw, ok := readPassword(w, r)
	if !ok {
		return
	}
	addr := hostName(r.RemoteAddr)
	if !g.attempt(addr) {
		msg.Write(w, http.StatusTooManyRequests, msg.New("auth.too_many"))
		return
	}
	if !g.Store.Check(pw) {
		log.Printf("failed login from %s", addr)
		msg.Write(w, http.StatusUnauthorized, msg.New("auth.wrong_password"))
		return
	}
	g.mu.Lock()
	delete(g.tries, addr)
	g.mu.Unlock()
	token, err := g.Store.NewSession(g.now())
	if err != nil {
		msg.Write(w, http.StatusInternalServerError, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: "/", MaxAge: int(SessionLife / time.Second),
		HttpOnly: true, Secure: true, SameSite: http.SameSiteStrictMode,
	})
	log.Printf("login from %s", addr)
	w.WriteHeader(http.StatusNoContent)
}

func (g *Guard) setPassword(w http.ResponseWriter, r *http.Request, local bool) {
	if !local {
		msg.Write(w, http.StatusForbidden, msg.New("auth.local_only"))
		return
	}
	pw, ok := readPassword(w, r)
	if !ok {
		return
	}
	if err := g.Store.SetPassword(pw); err != nil {
		var bad *msg.Message // says why the password was not accepted
		if errors.As(err, &bad) {
			msg.Write(w, http.StatusBadRequest, bad)
			return
		}
		log.Printf("saving the password: %v", err)
		msg.Write(w, http.StatusInternalServerError, msg.New("auth.save_failed"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
