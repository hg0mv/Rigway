package web

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/update"
)

type fakeUpdates struct{ state update.State }

func (f *fakeUpdates) Set(on bool) error   { f.state.Enabled = on; return nil }
func (f *fakeUpdates) State() update.State { return f.state }

func TestUpdateSettings(t *testing.T) {
	f := &fakeUpdates{}
	h := UpdateSettings(f)
	do := func(method, body string) (int, update.State) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(method, "/api/update", strings.NewReader(body)))
		var s update.State
		_ = json.Unmarshal(w.Body.Bytes(), &s)
		return w.Code, s
	}
	if code, s := do("GET", ""); code != 200 || s.Enabled {
		t.Fatalf("at first: %d %+v", code, s)
	}
	if code, s := do("POST", `{"enabled":true}`); code != 200 || !s.Enabled || !f.state.Enabled {
		t.Fatalf("turned on: %d %+v", code, s)
	}
	if code, _ := do("POST", `nonsense`); code != 400 || !f.state.Enabled {
		t.Errorf("a bad body: %d", code)
	}
}
