package web

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/remote"
)

type fakePhones struct{ got []remote.Settings }

func (f *fakePhones) Apply(s remote.Settings)     { f.got = append(f.got, s) }
func (f *fakePhones) Status() (int, *msg.Message) { return 1, nil }

func TestRemoteSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "remote.json")
	phones := &fakePhones{}
	h := RemoteSettings(path, phones)
	get := func(url string) (*httptest.ResponseRecorder, map[string]any) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", url, nil))
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w, out
	}
	post := func(body string) (int, map[string]any) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", "/api/remote", strings.NewReader(body)))
		var out map[string]any
		_ = json.Unmarshal(w.Body.Bytes(), &out)
		return w.Code, out
	}

	_, out := get("/api/remote")
	if out["enabled"] != false || out["link"] != "" || out["server"] != remote.DefaultServer {
		t.Fatalf("at first: %v", out)
	}
	if w, _ := get("/api/remote/qr.png"); w.Code != http.StatusNotFound {
		t.Errorf("a QR code while off: %d", w.Code)
	}

	code, out := post(`{"enabled":true,"server":"https://example.org/r/","stun":"stun:s:1","turn":"turn:t:2","turnUser":"u","turnPass":"p"}`)
	saved, _ := remote.Load(path)
	link, _ := out["link"].(string)
	if code != 200 || saved.Secret == "" || link != "https://example.org/r/#"+saved.Secret || out["sessions"] != float64(1) {
		t.Fatalf("enabling: %d %v", code, out)
	}
	if out["turnPassSet"] != true || out["turnPass"] != nil {
		t.Errorf("the relay password is sent back: %v", out)
	}
	if len(phones.got) != 1 || phones.got[0] != saved {
		t.Errorf("applied: %+v", phones.got)
	}
	w, _ := get("/api/remote/qr.png")
	if w.Code != 200 || !bytes.HasPrefix(w.Body.Bytes(), []byte("\x89PNG")) {
		t.Errorf("QR: %d", w.Code)
	}

	// Saving again keeps the pairing and the relay password; revoking does not.
	post(`{"enabled":true,"server":"https://example.org/r","turn":"turn:t:2","turnUser":"u"}`)
	again, _ := remote.Load(path)
	if again.Secret != saved.Secret || again.TURNPass != "p" {
		t.Errorf("saving again: %+v", again)
	}
	post(`{"enabled":true,"server":"https://example.org/r","newSecret":true}`)
	revoked, _ := remote.Load(path)
	if revoked.Secret == saved.Secret || revoked.TURNPass != "" {
		t.Errorf("revoking: %+v", revoked)
	}

	for _, bad := range []string{
		`{"enabled":true,"server":"http://example.org"}`,
		`{"enabled":true,"server":"ftp://x"}`,
		`{"enabled":true,"server":"https://x/#y"}`,
		`{"enabled":true,"stun":"http://x"}`,
		`{"enabled":true,"turn":"x:1"}`,
		`{"enabled":true,"turn":"turn:t:2"}`,
		`{"enabled":true,"turn":"turn:t:2","turnUser":"u"}`,
		`{"enabled":true,"stun":"stun:"}`,
		`nonsense`,
	} {
		if code, _ := post(bad); code != http.StatusBadRequest {
			t.Errorf("%s: %d", bad, code)
		}
	}
}
