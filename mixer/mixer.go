// Package mixer reads and sets the levels of the radio's sound card through
// PipeWire's command line tools, and tells what else could end up on air.
// The radio's devices are those Rigway's own audio streams are linked to.
package mixer

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/hg0mv/Rigway/msg"
	"math"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"
)

// State describes the radio's sound card. Levels are on the scale of the
// system's volume sliders (0..1); nil means there is no such device.
type State struct {
	Capture, Playback           *float64
	CaptureMuted, PlaybackMuted bool
	DefaultOutput               bool     // system sounds play into the radio
	Others                      []string // other programs connected to it
}

// Mixer talks to PipeWire.
type Mixer struct {
	pid  int
	dump func(context.Context) ([]byte, error)
	run  func(context.Context, ...string) error // wpctl
}

const timeout = 3 * time.Second

// New returns nil if the PipeWire tools are not installed.
func New() *Mixer {
	pwDump, err1 := exec.LookPath("pw-dump")
	wpctl, err2 := exec.LookPath("wpctl")
	if err1 != nil || err2 != nil {
		return nil
	}
	return &Mixer{
		pid: os.Getpid(),
		dump: func(ctx context.Context) ([]byte, error) {
			return exec.CommandContext(ctx, pwDump).Output()
		},
		run: func(ctx context.Context, args ...string) error {
			out, err := exec.CommandContext(ctx, wpctl, args...).CombinedOutput()
			if err != nil {
				return fmt.Errorf("wpctl: %w: %s", err, strings.TrimSpace(string(out)))
			}
			return nil
		},
	}
}

// object is the part of a pw-dump entry that is used here.
type object struct {
	ID    int    `json:"id"`
	Type  string `json:"type"`
	Props struct {
		MetadataName string `json:"metadata.name"`
	} `json:"props"`
	Metadata []struct {
		Key   string          `json:"key"`
		Value json.RawMessage `json:"value"`
	} `json:"metadata"`
	Info struct {
		OutputNode int `json:"output-node-id"`
		InputNode  int `json:"input-node-id"`
		Props      struct {
			Class string `json:"media.class"`
			Name  string `json:"node.name"`
			App   string `json:"application.name"`
			PID   any    `json:"application.process.id"`
		} `json:"props"`
		Params struct {
			Props []struct {
				ChannelVolumes []float64 `json:"channelVolumes"`
				Mute           bool      `json:"mute"`
			} `json:"Props"`
		} `json:"params"`
	} `json:"info"`
}

// level returns the volume of a node on the sliders' scale, which is the
// cube root of PipeWire's linear one.
func (o *object) level() (v *float64, muted bool) {
	for _, p := range o.Info.Params.Props {
		if len(p.ChannelVolumes) > 0 {
			c := math.Cbrt(p.ChannelVolumes[0])
			return &c, p.Mute
		}
	}
	return nil, false
}

type devices struct {
	State
	captureID, playbackID int // 0 = none
}

func (m *Mixer) read(ctx context.Context) (devices, error) {
	var d devices
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	b, err := m.dump(ctx)
	if err != nil {
		return d, fmt.Errorf("pw-dump: %w", err)
	}
	var objects []object
	if err := json.Unmarshal(b, &objects); err != nil {
		return d, fmt.Errorf("pw-dump: %w", err)
	}
	nodes := map[int]*object{}
	var links []*object
	defaultSink := ""
	for i := range objects {
		o := &objects[i]
		switch {
		case strings.HasSuffix(o.Type, ":Node"):
			nodes[o.ID] = o
		case strings.HasSuffix(o.Type, ":Link"):
			links = append(links, o)
		case strings.HasSuffix(o.Type, ":Metadata") && o.Props.MetadataName == "default":
			for _, e := range o.Metadata {
				var v struct{ Name string }
				if e.Key == "default.audio.sink" && json.Unmarshal(e.Value, &v) == nil {
					defaultSink = v.Name
				}
			}
		}
	}
	own := func(n *object) bool { return fmt.Sprint(n.Info.Props.PID) == strconv.Itoa(m.pid) }
	// ends returns the nodes of a link, or false if either is unknown.
	ends := func(l *object) (from, to *object, ok bool) {
		from, to = nodes[l.Info.OutputNode], nodes[l.Info.InputNode]
		return from, to, from != nil && to != nil
	}
	for _, l := range links {
		from, to, ok := ends(l)
		if !ok {
			continue
		}
		if own(from) && to.Info.Props.Class == "Audio/Sink" {
			d.playbackID = to.ID
		}
		if own(to) && from.Info.Props.Class == "Audio/Source" {
			d.captureID = from.ID
		}
	}
	if n := nodes[d.captureID]; n != nil {
		d.Capture, d.CaptureMuted = n.level()
	}
	if n := nodes[d.playbackID]; n != nil {
		d.Playback, d.PlaybackMuted = n.level()
		d.DefaultOutput = defaultSink != "" && defaultSink == n.Info.Props.Name
		for _, l := range links {
			from, to, ok := ends(l)
			// Whatever its class: JACK clients have none, and a patchbay
			// can wire a microphone straight in.
			if ok && to == n && !own(from) {
				name := from.Info.Props.App
				if name == "" {
					name = from.Info.Props.Name
				}
				d.Others = append(d.Others, name)
			}
		}
		slices.Sort(d.Others)
		d.Others = slices.Compact(d.Others)
	}
	return d, nil
}

// State reads the current levels and warnings.
func (m *Mixer) State(ctx context.Context) (State, error) {
	d, err := m.read(ctx)
	return d.State, err
}

// Set changes the levels that are not nil (0..1).
func (m *Mixer) Set(ctx context.Context, capture, playback *float64) error {
	d, err := m.read(ctx)
	if err != nil {
		return err
	}
	// Check both first, so that nothing changes on an error.
	if (capture != nil && d.captureID == 0) || (playback != nil && d.playbackID == 0) {
		return msg.New("mixer.device_missing")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	set := func(id int, v *float64) error {
		if v == nil {
			return nil
		}
		return m.run(ctx, "set-volume", strconv.Itoa(id), strconv.FormatFloat(*v, 'f', 2, 64))
	}
	if err := set(d.captureID, capture); err != nil {
		return err
	}
	return set(d.playbackID, playback)
}
