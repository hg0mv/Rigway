package msg

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func catalog(t *testing.T, lang string) map[string]string {
	t.Helper()
	b, err := fs.ReadFile(Files, lang+".json")
	if err != nil {
		t.Fatal(err)
	}
	m := map[string]string{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", lang, err)
	}
	return m
}

func TestDictionariesMatch(t *testing.T) {
	en, hu := catalog(t, "en"), catalog(t, "hu")
	holes := func(s string) []string {
		h := regexp.MustCompile(`\{\w+\}`).FindAllString(s, -1)
		slices.Sort(h)
		return h
	}
	for k, v := range en {
		if h, ok := hu[k]; !ok {
			t.Errorf("missing in hu: %s", k)
		} else if !slices.Equal(holes(v), holes(h)) {
			t.Errorf("%s: placeholders differ: %q / %q", k, v, h)
		}
	}
	for k := range hu {
		if _, ok := en[k]; !ok {
			t.Errorf("missing in en: %s", k)
		}
	}
}

func TestNew(t *testing.T) {
	if got := New("rig.no_answer", "addr", "a:1").Error(); got != "rigctld does not answer: a:1" {
		t.Errorf("%q", got)
	}
}

func TestWrapNested(t *testing.T) {
	m := Wrap("state.retrying", New("rig.exited"))
	if !strings.HasSuffix(m.Error(), "retrying: rigctld exited") {
		t.Errorf("en: %q", m.Error())
	}
	hu := Translate("hu", m)
	if !strings.Contains(hu, "újrapróbálom") || !strings.Contains(hu, "kilépett") {
		t.Errorf("hu: %q", hu)
	}
}

func TestUnknownError(t *testing.T) {
	m := From(errors.New("boom {cause}"))
	if m.Code != "" || Translate("hu", m) != "boom {cause}" {
		t.Errorf("%+v", m)
	}
}

func TestLang(t *testing.T) {
	for header, want := range map[string]string{"hu-HU,hu;q=0.9,en": "hu", "HU": "hu", "en-US,hu;q=0.5": "en", "": "en"} {
		if got := Lang(header); got != want {
			t.Errorf("%q: %s", header, got)
		}
	}
}

func TestWrite(t *testing.T) {
	w := httptest.NewRecorder()
	Write(w, 409, New("ptt.busy"))
	var m Message
	if err := json.Unmarshal(w.Body.Bytes(), &m); err != nil {
		t.Fatal(err)
	}
	if w.Code != 409 || w.Header().Get("Content-Type") != "application/json" || m.Code != "ptt.busy" || m.Text != "another client is transmitting" {
		t.Errorf("%d %v %+v", w.Code, w.Header(), m)
	}
}

func TestErrorsAs(t *testing.T) {
	busy := New("ptt.busy")
	err := fmt.Errorf("x: %w", busy)
	var m *Message
	if !errors.Is(err, busy) || !errors.As(err, &m) || m != busy || From(err) != busy {
		t.Error("wrapped message not recognised")
	}
}
