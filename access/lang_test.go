package access

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNoPasswordMessageFollowsBrowserLanguage(t *testing.T) {
	g := newGuard(t, "")
	g.HTTPPort = "8080"
	for header, word := range map[string]string{"hu-HU,hu;q=0.9": "jelszóval", "en-US": "password", "": "password"} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr, r.Host = lanPeer, "192.168.1.2:8080"
		r.Header.Set("Accept-Language", header)
		w := httptest.NewRecorder()
		g.Wrap(ok).ServeHTTP(w, r)
		if body := w.Body.String(); w.Code != 403 || !strings.Contains(body, word) || !strings.Contains(body, "http://localhost:8080") {
			t.Errorf("%q: %d %s", header, w.Code, body)
		}
	}
}

// The login page needs its style and texts; nothing else is open.
func TestPublicFilesWithoutSession(t *testing.T) {
	h := newGuard(t, password).Wrap(ok)
	for _, path := range []string{"/login.html", "/i18n.js", "/style.css"} {
		if w := serve(h, remote("GET", path)); w.Code != 200 {
			t.Errorf("%s: %d", path, w.Code)
		}
		if w := serve(h, remote("POST", path)); w.Code == 200 {
			t.Errorf("POST %s: %d", path, w.Code)
		}
	}
	for _, path := range []string{"/", "/micdsp.js", "/dial.js", "/index.html", "/lang/", "/lang/en.json", "/lang/../index.html", "/style.css/x"} {
		if w := serve(h, remote("GET", path)); w.Code == 200 {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
	w := serve(h, remote("GET", "/api/state"))
	var m struct{ Code string }
	if err := json.Unmarshal(w.Body.Bytes(), &m); w.Code != 401 || err != nil || m.Code != "auth.login_required" {
		t.Errorf("api: %d %s", w.Code, w.Body)
	}
}

// No page can translate this refusal, so it comes as words.
func TestHTTPSOnlyRefusalIsText(t *testing.T) {
	g := newGuard(t, password)
	g.HTTPSPort = ""
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr, r.Host = lanPeer, "gepnev:8080"
	r.Header.Set("Accept-Language", "hu")
	w := httptest.NewRecorder()
	g.Wrap(ok).ServeHTTP(w, r)
	if w.Code != 403 || strings.TrimSpace(w.Body.String()) != "más gépről csak HTTPS-en" {
		t.Errorf("%d %q", w.Code, w.Body)
	}
}
