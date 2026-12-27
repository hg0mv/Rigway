package web

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/version"
)

func TestInfoTellsTheVersion(t *testing.T) {
	h := mixerHandler(t)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/info", nil))
	var info struct{ Version string }
	if err := json.Unmarshal(w.Body.Bytes(), &info); err != nil || info.Version != version.String() {
		t.Errorf("%v %s", err, w.Body)
	}
	// Both pages have a place for it.
	for _, page := range []string{"static/index.html", "static/setup.html"} {
		src, err := static.ReadFile(page)
		if err != nil || !strings.Contains(string(src), `id="version"`) {
			t.Errorf("%s: no version line (%v)", page, err)
		}
	}
}
