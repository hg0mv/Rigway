package mixer

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"reflect"
	"strings"
	"testing"
)

// fake returns a Mixer of process pid that sees the sample dump, and the
// wpctl commands it runs.
func fake(t *testing.T, pid int, edit ...string) (*Mixer, *[]string) {
	t.Helper()
	b, err := os.ReadFile("testdata/pwdump.json")
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i+1 < len(edit); i += 2 {
		b = bytes.ReplaceAll(b, []byte(edit[i]), []byte(edit[i+1]))
	}
	cmds := &[]string{}
	return &Mixer{
		pid:  pid,
		dump: func(context.Context) ([]byte, error) { return b, nil },
		run: func(_ context.Context, args ...string) error {
			*cmds = append(*cmds, strings.Join(args, " "))
			return nil
		},
	}, cmds
}

func state(t *testing.T, m *Mixer) State {
	t.Helper()
	s, err := m.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func near(v *float64, want float64) bool { return v != nil && math.Abs(*v-want) < 0.005 }

func TestState(t *testing.T) {
	m, _ := fake(t, 1000)
	s := state(t, m)
	if !near(s.Capture, 0.50) || !near(s.Playback, 0.54) {
		t.Errorf("szintek: %v %v", s.Capture, s.Playback)
	}
	// An idle program connected to the radio counts, the laptop's does not.
	if !reflect.DeepEqual(s.Others, []string{"speech-dispatcher-dummy"}) {
		t.Errorf("mások: %q", s.Others)
	}
	if s.DefaultOutput || s.CaptureMuted || s.PlaybackMuted {
		t.Errorf("%+v", s)
	}
}

// JACK clients have no media.class, and a patchbay can wire a microphone or
// a monitor straight into the radio: all of that goes on air.
func TestOthersOfAnyClass(t *testing.T) {
	for _, class := range []string{"", "Audio/Source"} {
		const tail = "\",\n    \"node.name\": \"speech-dispatcher-dummy\""
		m, _ := fake(t, 1000, `"media.class": "Stream/Output/Audio`+tail, `"media.class": "`+class+tail)
		if got := state(t, m).Others; !reflect.DeepEqual(got, []string{"speech-dispatcher-dummy"}) {
			t.Errorf("osztály %q: %q", class, got)
		}
	}
}

func TestDefaultOutput(t *testing.T) {
	// The configured default is not enough: what counts is the one in use.
	if m, _ := fake(t, 1000); state(t, m).DefaultOutput {
		t.Error("nem a rádió az alapértelmezett")
	}
	m, _ := fake(t, 1000, `"alsa_output.laptop"`, `"alsa_output.usb-radio"`)
	if !state(t, m).DefaultOutput {
		t.Error("a rádió az alapértelmezett kimenet")
	}
}

func TestMuted(t *testing.T) {
	m, _ := fake(t, 1000, `"mute": false`, `"mute": true`)
	if s := state(t, m); !s.CaptureMuted || !s.PlaybackMuted {
		t.Errorf("%+v", s)
	}
}

func TestNoOwnStreams(t *testing.T) {
	m, _ := fake(t, 1)
	if s := state(t, m); s.Capture != nil || s.Playback != nil || s.Others != nil || s.DefaultOutput {
		t.Errorf("%+v", s)
	}
}

// pw-dump gives the process id as a number or as a string.
func TestStringPID(t *testing.T) {
	m, _ := fake(t, 1000, `"application.process.id": 1000`, `"application.process.id": "1000"`)
	if s := state(t, m); s.Capture == nil || s.Playback == nil {
		t.Errorf("%+v", s)
	}
}

func TestSet(t *testing.T) {
	low, high := 0.3, 0.75
	m, cmds := fake(t, 1000)
	if err := m.Set(context.Background(), nil, &low); err != nil {
		t.Fatal(err)
	}
	if err := m.Set(context.Background(), &high, &low); err != nil {
		t.Fatal(err)
	}
	want := []string{"set-volume 35 0.30", "set-volume 62 0.75", "set-volume 35 0.30"}
	if !reflect.DeepEqual(*cmds, want) {
		t.Errorf("parancsok: %q", *cmds)
	}
	m, cmds = fake(t, 1)
	if err := m.Set(context.Background(), &high, &low); err == nil || len(*cmds) != 0 {
		t.Errorf("eszköz nélkül: %v %q", err, *cmds)
	}
}

func TestBrokenDump(t *testing.T) {
	for _, dump := range []func(context.Context) ([]byte, error){
		func(context.Context) ([]byte, error) { return nil, errors.New("nincs PipeWire") },
		func(context.Context) ([]byte, error) { return []byte("szemét"), nil },
	} {
		if _, err := (&Mixer{pid: 1000, dump: dump}).State(context.Background()); err == nil {
			t.Error("nem adott hibát")
		}
	}
}
