package access

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const (
	lanPeer  = "192.168.1.9:5"
	password = "titkos jelszó"
)

// ok stands for the web interface behind the guard.
var ok = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})

type req struct {
	method, path, from, host, origin, cookie, body string
	tls                                            bool
}

func serve(h http.Handler, q req) *httptest.ResponseRecorder {
	if q.method == "" {
		q.method = "GET"
	}
	if q.path == "" {
		q.path = "/"
	}
	r := httptest.NewRequest(q.method, q.path, strings.NewReader(q.body))
	r.RemoteAddr, r.Host, r.TLS = q.from, q.host, nil
	if q.tls {
		r.TLS = &tls.ConnectionState{}
	}
	if q.origin != "" {
		r.Header.Set("Origin", q.origin)
	}
	if q.cookie != "" {
		r.AddCookie(&http.Cookie{Name: "rigway_session", Value: q.cookie})
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func remote(method, path string) req {
	return req{method: method, path: path, from: lanPeer, host: "gepnev:8443", tls: true}
}

func local(method, path string) req {
	return req{method: method, path: path, from: "127.0.0.1:5", host: "localhost:8080"}
}

func newGuard(t *testing.T, pw string) *Guard {
	t.Helper()
	s, _ := newStore(t)
	if pw != "" {
		setPassword(t, s, pw)
	}
	return &Guard{Store: s, HTTPSPort: "8443"}
}

func TestGuardRules(t *testing.T) {
	const evil = "http://evil.example"
	cases := []struct {
		name            string
		q               req
		set, goodCookie bool
		code            int
		location        string
	}{
		{name: "local without password", q: req{from: "127.0.0.1:5", host: "localhost:8080"}, code: 200},
		{name: "local IPv6", q: req{from: "[::1]:5", host: "[::1]:8080"}, set: true, code: 200},
		{name: "local mapped IPv4", q: req{from: "[::ffff:127.0.0.1]:5", host: "127.0.0.1:8080"}, set: true, code: 200},
		{name: "local without a port", q: req{from: "[::1]:5", host: "[::1]"}, set: true, code: 200},
		{name: "local own origin", q: req{method: "POST", from: "127.0.0.1:5", host: "localhost:8080", origin: "http://LocalHost:8080"}, code: 200},
		{name: "foreign page on this machine", q: req{from: "127.0.0.1:5", host: "localhost:8080", origin: evil}, code: 403},
		{name: "opaque origin", q: req{from: "127.0.0.1:5", host: "localhost:8080", origin: "null"}, code: 403},
		{name: "DNS rebinding", q: req{from: "127.0.0.1:5", host: "evil.example:8080", origin: evil + ":8080"}, code: 403},
		{name: "remote, no password", q: req{from: lanPeer, host: "192.168.1.2:8080"}, code: 403},
		{name: "remote claiming localhost", q: req{from: lanPeer, host: "localhost:8080"}, code: 403},
		{name: "remote HTTP", q: req{from: lanPeer, host: "gepnev:8080"}, set: true, code: 302, location: "https://gepnev:8443/"},
		{name: "remote HTTP keeps the path", q: req{path: "/setup.html?x=1", from: lanPeer, host: "gepnev:8080"}, set: true, code: 302, location: "https://gepnev:8443/setup.html?x=1"},
		{name: "remote HTTP IPv6", q: req{from: "[fd00::9]:5", host: "[fd00::2]:8080"}, set: true, code: 302, location: "https://[fd00::2]:8443/"},
		{name: "remote HTTP post", q: req{method: "POST", path: "/api/login", from: lanPeer, host: "gepnev:8080"}, set: true, code: 403},
		{name: "remote page", q: remote("GET", "/"), set: true, code: 302, location: "/login.html"},
		{name: "remote API", q: remote("GET", "/api/state"), set: true, code: 401},
		{name: "remote login page", q: remote("GET", "/login.html"), set: true, code: 200},
		{name: "remote logged in", q: remote("GET", "/api/state"), set: true, goodCookie: true, code: 200},
		{name: "logged in, foreign origin", q: req{from: lanPeer, host: "gepnev:8443", tls: true, origin: evil}, set: true, goodCookie: true, code: 403},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			pw := ""
			if c.set {
				pw = password
			}
			g := newGuard(t, pw)
			if c.goodCookie {
				c.q.cookie = session(t, g.Store, time.Now())
			}
			w := serve(g.Wrap(ok), c.q)
			if w.Code != c.code || w.Header().Get("Location") != c.location {
				t.Errorf("%d %q, want %d %q", w.Code, w.Header().Get("Location"), c.code, c.location)
			}
		})
	}
}

func TestEveryRouteIsProtected(t *testing.T) {
	for _, pw := range []string{"", password} {
		h := newGuard(t, pw).Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			t.Errorf("átjutott: %s %s", r.Method, r.URL.Path)
		}))
		for _, path := range []string{"/", "/setup.html", "/micdsp.js", "/login.html/..", "//login.html",
			"/api/state", "/api/events?id=a", "/api/audio?id=a", "/api/setup", "/api/login"} {
			serve(h, remote("GET", path))
		}
		serve(h, remote("POST", "/api/setup"))
		serve(h, remote("POST", "/api/ptt"))
		serve(h, remote("POST", "/login.html"))
	}
}

func login(h http.Handler, from, pw string) *httptest.ResponseRecorder {
	b, _ := json.Marshal(map[string]string{"password": pw})
	q := remote("POST", "/api/login")
	q.from, q.body = from, string(b)
	return serve(h, q)
}

func TestLogin(t *testing.T) {
	now := time.Now()
	g := newGuard(t, password)
	g.Now = func() time.Time { return now }
	h := g.Wrap(ok)

	w := login(h, lanPeer, password)
	cookies := w.Result().Cookies()
	if w.Code != 204 || len(cookies) != 1 {
		t.Fatalf("belépés: %d, %d süti", w.Code, len(cookies))
	}
	c := cookies[0]
	if c.Name != "rigway_session" || !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteStrictMode ||
		c.MaxAge != 2592000 || c.Path != "/" {
		t.Errorf("süti: %+v", c)
	}
	q := remote("GET", "/api/state")
	q.cookie = c.Value
	if w := serve(h, q); w.Code != 200 {
		t.Errorf("a süti nem jut át: %d", w.Code)
	}

	// A success resets the count.
	for i := 0; i < 4; i++ {
		login(h, lanPeer, "rossz jelszó")
	}
	if w := login(h, lanPeer, password); w.Code != 204 {
		t.Fatalf("4 hiba után: %d", w.Code)
	}
	for i := 0; i < 5; i++ {
		if w := login(h, lanPeer, "rossz jelszó"); w.Code != 401 {
			t.Fatalf("%d. rossz jelszó: %d", i+1, w.Code)
		}
	}
	if w := login(h, "192.168.1.9:999", password); w.Code != 429 {
		t.Errorf("5 hiba után: %d, want 429", w.Code)
	}
	if w := login(h, "192.168.1.10:5", password); w.Code != 204 {
		t.Errorf("másik cím: %d", w.Code)
	}
	now = now.Add(61 * time.Second)
	if w := login(h, lanPeer, password); w.Code != 204 {
		t.Errorf("várakozás után: %d", w.Code)
	}
}

// Guesses sent all at once must not all be checked.
func TestLoginParallelGuesses(t *testing.T) {
	h := newGuard(t, password).Wrap(ok)
	codes := make(chan int)
	for i := 0; i < 20; i++ {
		go func() { codes <- login(h, lanPeer, "rossz jelszó").Code }()
	}
	checked := 0
	for i := 0; i < 20; i++ {
		if <-codes == 401 {
			checked++
		}
	}
	if checked > 5 {
		t.Errorf("%d próbálkozást ellenőrzött, legfeljebb 5 lehet", checked)
	}
}

func TestAuthStatus(t *testing.T) {
	g := newGuard(t, "")
	if body := serve(g.Wrap(ok), local("GET", "/api/auth")).Body.String(); strings.TrimSpace(body) != `{"local":true,"passwordSet":false}` {
		t.Errorf("helyben: %s", body)
	}
	setPassword(t, g.Store, password)
	q := remote("GET", "/api/auth")
	q.cookie = session(t, g.Store, time.Now())
	if body := serve(g.Wrap(ok), q).Body.String(); strings.TrimSpace(body) != `{"local":false,"passwordSet":true}` {
		t.Errorf("távolról: %s", body)
	}
}

func TestPasswordOnlyLocally(t *testing.T) {
	g := newGuard(t, password)
	h := g.Wrap(ok)
	q := remote("POST", "/api/password")
	q.cookie, q.body = session(t, g.Store, time.Now()), `{"password":"új jelszó 123"}`
	if w := serve(h, q); w.Code != 403 || !g.Store.Check(password) {
		t.Fatalf("távolról: %d", w.Code)
	}
	set := func(body string) int {
		q := local("POST", "/api/password")
		q.body = body
		return serve(h, q).Code
	}
	if code := set(`{"password":"új jelszó 123"}`); code != 204 || !g.Store.Check("új jelszó 123") {
		t.Fatalf("helyből: %d", code)
	}
	if code := set(`{"password":"rövid"}`); code != 400 {
		t.Errorf("rövid jelszó: %d", code)
	}
	if code := set(`{}`); code != 400 || !g.Store.Enabled() {
		t.Errorf("hiányzó mező törölte a jelszót: %d", code)
	}
	if code := set(`{"password":""}`); code != 204 || g.Store.Enabled() {
		t.Errorf("törlés: %d", code)
	}
}

// Somebody sitting at the machine but using its LAN address must be told
// which address does work.
func TestRefusalNamesLocalAddress(t *testing.T) {
	g := newGuard(t, "")
	g.HTTPPort = "8080"
	body := serve(g.Wrap(ok), req{from: lanPeer, host: "192.168.1.2:8080"}).Body.String()
	if !strings.Contains(body, "http://localhost:8080") {
		t.Errorf("üzenet: %s", body)
	}
}

// A failing disk is not the user's mistake, and file paths stay in the log.
func TestPasswordSaveFailure(t *testing.T) {
	g := newGuard(t, "")
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	g.Store = OpenStore(filepath.Join(dir, "file", "auth.json"))
	q := local("POST", "/api/password")
	q.body = `{"password":"titkos jelszó"}`
	w := serve(g.Wrap(ok), q)
	if w.Code != 500 || strings.Contains(w.Body.String(), dir) {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}

func TestPasswordChangeCutsOpenRequest(t *testing.T) {
	g := newGuard(t, password)
	g.Recheck = 20 * time.Millisecond
	started, done := make(chan struct{}), make(chan struct{})
	h := g.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-r.Context().Done()
	}))
	q := remote("GET", "/api/events?id=a")
	q.cookie = session(t, g.Store, time.Now())
	go func() {
		serve(h, q)
		close(done)
	}()
	<-started
	select {
	case <-done:
		t.Fatal("az érvényes munkamenet kérése megszakadt")
	case <-time.After(100 * time.Millisecond):
	}
	setPassword(t, g.Store, "másik jelszó")
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("a nyitott kérés nem szakadt meg")
	}
}

// A foreign page must not put the interface in a frame: a click meant for
// that page would land on PTT, and the framed page's own requests pass the
// origin check.
func TestNoFraming(t *testing.T) {
	for _, q := range []req{local("GET", "/"), remote("GET", "/login.html"), remote("GET", "/")} {
		h := serve(newGuard(t, password).Wrap(ok), q).Header()
		if h.Get("X-Frame-Options") != "DENY" || h.Get("Content-Security-Policy") != "frame-ancestors 'none'" {
			t.Errorf("%s %s: keretbe tehető", q.from, q.path)
		}
	}
}

// The phone link lets its holder transmit: a password is not enough to see it.
func TestRemoteSettingsAreLocalOnly(t *testing.T) {
	store := OpenStore(filepath.Join(t.TempDir(), "auth.json"))
	if err := store.SetPassword("password123"); err != nil {
		t.Fatal(err)
	}
	reached := false
	g := &Guard{Store: store}
	h := g.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { reached = true }))
	token, err := store.NewSession(time.Now())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/remote", "/api/remote/qr.png"} {
		r := httptest.NewRequest("GET", "https://gepnev:8443"+path, nil)
		r.RemoteAddr = lanPeer
		r.AddCookie(&http.Cookie{Name: cookieName, Value: token})
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != http.StatusForbidden || reached {
			t.Errorf("%s from another machine: %d", path, w.Code)
		}
	}
}

// Asking GitHub tells it this machine's address: only here is that decided.
func TestOnlyThisMachineChangesTheUpdateCheck(t *testing.T) {
	g := newGuard(t, password)
	h := g.Wrap(ok)
	token := session(t, g.Store, time.Now())
	read := remote("GET", "/api/update")
	read.cookie = token
	if w := serve(h, read); w.Code != 200 {
		t.Errorf("a logged in machine cannot see the notice: %d", w.Code)
	}
	change := remote("POST", "/api/update")
	change.cookie, change.body = token, `{"enabled":true}`
	if w := serve(h, change); w.Code != 403 || !strings.Contains(w.Body.String(), "update.local_only") {
		t.Errorf("from elsewhere: %d %s", w.Code, w.Body)
	}
	if w := serve(h, local("POST", "/api/update")); w.Code != 200 {
		t.Errorf("from this machine: %d", w.Code)
	}
}
