package web

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/msg"
)

func TestLangFiles(t *testing.T) {
	h := mixerHandler(t)
	for _, path := range []string{"/lang/en.json", "/lang/hu.json"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", path, nil))
		m := map[string]string{}
		if err := json.Unmarshal(w.Body.Bytes(), &m); w.Code != http.StatusOK || err != nil || m["ptt.busy"] == "" {
			t.Errorf("%s: %d %v", path, w.Code, err)
		}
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
