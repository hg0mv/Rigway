package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/hg0mv/Rigway/hub"
	"github.com/hg0mv/Rigway/mixer"
	"github.com/hg0mv/Rigway/msg"
	"github.com/hg0mv/Rigway/rig"
)

type fakeMixer struct {
	state mixer.State
	err   error
	sets  [][2]*float64
}

func (f *fakeMixer) State(context.Context) (mixer.State, error) { return f.state, f.err }

func (f *fakeMixer) Set(_ context.Context, capture, playback *float64) error {
	f.sets = append(f.sets, [2]*float64{capture, playback})
	return f.err
}

type mixerReply struct {
	Available         bool
	Capture, Playback *float64
	Warnings          []msg.Message
}

func mixerHandler(t *testing.T, opts ...Option) http.Handler {
	t.Helper()
	h := hub.New(rig.NewClient("127.0.0.1:1"))
	t.Cleanup(h.Close)
	return Handler(h, nil, nil, opts...)
}

func mixerGet(t *testing.T, h http.Handler) mixerReply {
	t.Helper()
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/mixer", nil))
	var r mixerReply
	if err := json.Unmarshal(w.Body.Bytes(), &r); w.Code != 200 || err != nil {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	return r
}

func mixerPost(h http.Handler, body string) int {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("POST", "/api/mixer", strings.NewReader(body)))
	return w.Code
}

func TestMixerWithoutMixer(t *testing.T) {
	h := mixerHandler(t)
	if mixerGet(t, h).Available {
		t.Error("available")
	}
	if code := mixerPost(h, `{"playback":0.3}`); code != 503 {
		t.Errorf("POST: %d", code)
	}
}

func TestMixerState(t *testing.T) {
	c, p := 0.5, 0.54
	m := &fakeMixer{state: mixer.State{Capture: &c, Playback: &p}}
	h := mixerHandler(t, WithMixer(m))
	r := mixerGet(t, h)
	if !r.Available || *r.Capture != 0.5 || *r.Playback != 0.54 || r.Warnings == nil || len(r.Warnings) != 0 {
		t.Errorf("%+v", r)
	}
	m.state.DefaultOutput, m.state.CaptureMuted, m.state.PlaybackMuted = true, true, true
	m.state.Others = []string{"firefox", "speech-dispatcher"}
	w := mixerGet(t, h).Warnings
	codes := []string{}
	for _, m := range w {
		codes = append(codes, m.Code)
	}
	if got, want := strings.Join(codes, " "), "warn.default_output warn.others warn.capture_muted warn.playback_muted"; got != want {
		t.Fatalf("%q, want %q", got, want)
	}
	if n := w[1].Args["names"]; n != "firefox, speech-dispatcher" {
		t.Errorf("names: %q", n)
	}
}

func TestMixerError(t *testing.T) {
	var out bytes.Buffer
	log.SetOutput(&out)
	defer log.SetOutput(os.Stderr)
	h := mixerHandler(t, WithMixer(&fakeMixer{err: errors.New("elszállt a pw-dump")}))
	for i := 0; i < 2; i++ {
		if mixerGet(t, h).Available {
			t.Error("available")
		}
	}
	if n := strings.Count(out.String(), "elszállt a pw-dump"); n != 1 {
		t.Errorf("%d naplósor", n)
	}
}

func TestMixerSet(t *testing.T) {
	m := &fakeMixer{}
	h := mixerHandler(t, WithMixer(m))
	if code := mixerPost(h, `{"playback":0.3}`); code != 204 || len(m.sets) != 1 {
		t.Fatalf("%d %d", code, len(m.sets))
	}
	if m.sets[0][0] != nil || *m.sets[0][1] != 0.3 {
		t.Errorf("%v", m.sets[0])
	}
	for _, bad := range []string{`{}`, `{"playback":1.5}`, `{"capture":-0.1}`, `{"capture":0.2,"playback":2}`, `szemét`} {
		if code := mixerPost(h, bad); code != 400 {
			t.Errorf("%s: %d", bad, code)
		}
	}
	if len(m.sets) != 1 {
		t.Errorf("%d hívás", len(m.sets))
	}
}
