package update

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// github stands in for the release API.
type github struct {
	mu     sync.Mutex
	code   int
	body   string
	agent  string
	asked  atomic.Int32
	hold   chan struct{} // a reply waits for this, if set
	server *httptest.Server
}

func fake(t *testing.T, body string) *github {
	g := &github{code: 200, body: body}
	g.server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		g.mu.Lock()
		code, body, hold := g.code, g.body, g.hold
		g.agent = r.UserAgent()
		g.mu.Unlock()
		g.asked.Add(1)
		if hold != nil {
			<-hold
		}
		w.WriteHeader(code)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(g.server.Close)
	return g
}

func (g *github) answer(code int, body string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.code, g.body = code, body
}

func checker(t *testing.T, g *github) *Checker {
	c := New(filepath.Join(t.TempDir(), "update.json"), "0.4.0")
	c.URL = g.server.URL
	return c
}

func wait(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for end := time.Now().Add(2 * time.Second); !ok(); time.Sleep(10 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("no " + what)
		}
	}
}

const later = `{"tag_name":"v0.4.1","draft":false,"prerelease":false}`

func TestNewer(t *testing.T) {
	for _, c := range [][3]string{{"v0.4.1", "0.4.0", "0.4.1"}, {"v0.10.0", "0.9.9", "0.10.0"}, {"v1.0.0", "0.99.0", "1.0.0"}} {
		if v, ok := newer(c[0], c[1]); !ok || v != c[2] {
			t.Errorf("newer(%q, %q) = %q, %v", c[0], c[1], v, ok)
		}
	}
	for _, tag := range []string{"v0.4.0", "v0.3.9", "0.5.0", "v0.5", "v0.5.0-rc1", `v9.9.9"><script>`, "", "v99999999999999999999.0.0"} {
		if v, ok := newer(tag, "0.4.0"); ok {
			t.Errorf("newer(%q) = %q", tag, v)
		}
	}
}

func TestOffAsksNothing(t *testing.T) {
	g := fake(t, later)
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	checker(t, g).Run(ctx)
	if n := g.asked.Load(); n != 0 {
		t.Fatalf("asked %d times", n)
	}
}

func TestNewerReleaseIsTold(t *testing.T) {
	g := fake(t, later)
	c := checker(t, g)
	if err := c.Set(true); err != nil {
		t.Fatal(err)
	}
	wait(t, "notice", func() bool { return c.State().Version == "0.4.1" })
	if s := c.State(); !s.Enabled || s.URL != "https://github.com/hg0mv/Rigway/releases/tag/v0.4.1" || s.Error != nil {
		t.Fatalf("%+v", s)
	}
	g.mu.Lock()
	agent := g.agent
	g.mu.Unlock()
	if agent != "Rigway" {
		t.Errorf("User-Agent %q", agent)
	}
	// Kept for the next start, when Run asks again.
	next := New(c.path, "0.4.0")
	next.URL = g.server.URL
	if !next.State().Enabled {
		t.Fatal("not saved")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go next.Run(ctx)
	wait(t, "notice after a start", func() bool { return next.State().Version == "0.4.1" })
}

func TestNothingNewIsSilent(t *testing.T) {
	for _, body := range []string{
		`{"tag_name":"v0.4.0"}`, `{"tag_name":"v0.3.0"}`,
		`{"tag_name":"v0.5.0","draft":true}`, `{"tag_name":"v0.5.0","prerelease":true}`,
	} {
		g := fake(t, body)
		c := checker(t, g)
		if err := c.Set(true); err != nil {
			t.Fatal(err)
		}
		wait(t, "request", func() bool { return g.asked.Load() == 1 })
		time.Sleep(50 * time.Millisecond)
		if s := c.State(); s.Version != "" || s.URL != "" || s.Error != nil {
			t.Errorf("%s: %+v", body, s)
		}
	}
}

func TestTroubleKeepsWhatIsKnown(t *testing.T) {
	g := fake(t, later)
	c := checker(t, g)
	_ = c.Set(true)
	wait(t, "notice", func() bool { return c.State().Version != "" })
	for _, bad := range []struct {
		code int
		body string
	}{{403, `{"message":"rate limit"}`}, {200, "<html>"}} {
		g.answer(bad.code, bad.body)
		c.check(context.Background())
		s := c.State()
		if s.Error == nil || s.Error.Code != "update.failed" || s.Version != "0.4.1" {
			t.Errorf("%d: %+v", bad.code, s)
		}
	}
}

func TestOffWhileAsking(t *testing.T) {
	g := fake(t, later)
	g.hold = make(chan struct{})
	c := checker(t, g)
	_ = c.Set(true)
	wait(t, "request", func() bool { return g.asked.Load() == 1 })
	if err := c.Set(false); err != nil {
		t.Fatal(err)
	}
	close(g.hold)
	time.Sleep(200 * time.Millisecond)
	if s := c.State(); s.Enabled || s.Version != "" || s.Error != nil {
		t.Fatalf("%+v", s)
	}
}

func TestSetDoesNotWait(t *testing.T) {
	g := fake(t, later)
	g.hold = make(chan struct{})
	t.Cleanup(func() { close(g.hold) }) // before the server closes
	c := checker(t, g)
	start := time.Now()
	_ = c.Set(true)
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Fatalf("Set took %v", d)
	}
}

func TestDamagedSettingsAreOff(t *testing.T) {
	path := filepath.Join(t.TempDir(), "update.json")
	if err := os.WriteFile(path, []byte("{{{"), 0o600); err != nil {
		t.Fatal(err)
	}
	c := New(path, "0.4.0")
	c.URL = fake(t, later).server.URL
	if c.State().Enabled {
		t.Fatal("on")
	}
	if err := c.Set(true); err != nil {
		t.Fatal(err)
	}
	if !New(path, "0.4.0").State().Enabled {
		t.Fatal("not repaired")
	}
}

// The setup page must not call it "nothing new" before there is an answer.
func TestSaysWhileItIsAsking(t *testing.T) {
	g := fake(t, later)
	g.hold = make(chan struct{})
	c := checker(t, g)
	_ = c.Set(true)
	if !c.State().Checking {
		t.Fatal("not checking right after it was turned on")
	}
	close(g.hold)
	wait(t, "end of the check", func() bool { return !c.State().Checking })
	if c.State().Version != "0.4.1" {
		t.Fatalf("%+v", c.State())
	}
	_ = c.Set(false)
	if c.State().Checking {
		t.Error("checking while off")
	}
}
