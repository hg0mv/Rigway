package web

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/msg"
)

// The pages' script carries both dictionaries: nothing else has to load
// before the page can speak.
func TestScriptCarriesDictionaries(t *testing.T) {
	w := httptest.NewRecorder()
	mixerHandler(t).ServeHTTP(w, httptest.NewRequest("GET", "/i18n.js", nil))
	first, rest, _ := strings.Cut(w.Body.String(), "\n")
	data, ok := strings.CutPrefix(first, "var builtinDictionaries = ")
	var d map[string]map[string]string
	if err := json.Unmarshal([]byte(strings.TrimSuffix(data, ";")), &d); !ok || err != nil {
		t.Fatalf("%d %v %.60s", w.Code, err, first)
	}
	if d["en"]["ui.ptt.tx"] != "ON AIR" || d["hu"]["ui.ptt.tx"] != "ADÁS" || !strings.Contains(rest, "function initI18n") {
		t.Errorf("content: %q %q", d["en"]["ui.ptt.tx"], d["hu"]["ui.ptt.tx"])
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/javascript") {
		t.Errorf("type: %q", ct)
	}
}

func TestErrorBodyHasCode(t *testing.T) {
	w := httptest.NewRecorder()
	mixerHandler(t).ServeHTTP(w, httptest.NewRequest("POST", "/api/freq", strings.NewReader(`{"hz":1}`)))
	var m msg.Message
	if err := json.Unmarshal(w.Body.Bytes(), &m); w.Code != 400 || err != nil || m.Code != "err.freq_range" {
		t.Errorf("%d %s", w.Code, w.Body)
	}
}
