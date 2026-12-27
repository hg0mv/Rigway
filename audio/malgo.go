//go:build cgo

package audio

import (
	"fmt"
	"log"
	"sync"

	"github.com/gen2brain/malgo"
)

// Available reports whether real sound card support is compiled in.
const Available = true

// SoundCard is a Device backed by miniaudio (ALSA/PulseAudio on Linux,
// WASAPI on Windows, Core Audio on macOS).
type SoundCard struct {
	ctx      *malgo.AllocatedContext
	capDev   *malgo.Device
	playDev  *malgo.Device
	capID    *malgo.DeviceID
	playID   *malgo.DeviceID
	dec      *Decimator
	interp   *Interpolator
	mu       sync.Mutex
	queue    []int16 // TX samples at DeviceRate waiting for playback
	captured []int16
}

// ListDevices returns the names of capture and playback devices.
func ListDevices() (capture, playback []string, err error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = ctx.Uninit(); ctx.Free() }()
	for _, k := range []malgo.DeviceType{malgo.Capture, malgo.Playback} {
		infos, err := ctx.Devices(k)
		if err != nil {
			return nil, nil, err
		}
		for _, i := range infos {
			if k == malgo.Capture {
				capture = append(capture, i.Name())
			} else {
				playback = append(playback, i.Name())
			}
		}
	}
	return capture, playback, nil
}

// OpenSoundCard opens the first capture and playback devices whose name
// contains match (case-insensitive), e.g. "USB Audio CODEC".
func OpenSoundCard(match string) (*SoundCard, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, err
	}
	sc := &SoundCard{ctx: ctx, dec: NewDecimator(), interp: NewInterpolator()}
	find := func(k malgo.DeviceType) (*malgo.DeviceID, string, error) {
		infos, err := ctx.Devices(k)
		if err != nil {
			return nil, "", err
		}
		names := make([]string, len(infos))
		for n, i := range infos {
			names[n] = i.Name()
		}
		n := pickDevice(names, match)
		if n < 0 {
			return nil, "", fmt.Errorf("no audio device named %q (list: -list-audio)", match)
		}
		id := infos[n].ID
		return &id, infos[n].Name(), nil
	}
	var capName, playName string
	if sc.capID, capName, err = find(malgo.Capture); err != nil {
		sc.Close()
		return nil, err
	}
	if sc.playID, playName, err = find(malgo.Playback); err != nil {
		sc.Close()
		return nil, err
	}
	log.Printf("audio: receiving from %q, transmitting to %q", capName, playName)
	return sc, nil
}

func (sc *SoundCard) Start(onCapture func([]int16)) error {
	cc := malgo.DefaultDeviceConfig(malgo.Capture)
	cc.Capture.Format, cc.Capture.Channels, cc.SampleRate = malgo.FormatS16, 1, DeviceRate
	cc.Capture.DeviceID = sc.capID.Pointer()
	cap, err := malgo.InitDevice(sc.ctx.Context, cc, malgo.DeviceCallbacks{
		Data: func(_, in []byte, frames uint32) {
			out := sc.dec.Process(Decode(in))
			sc.captured = append(sc.captured, out...)
			for len(sc.captured) >= FrameSamples {
				frame := make([]int16, FrameSamples)
				copy(frame, sc.captured)
				sc.captured = sc.captured[FrameSamples:]
				onCapture(frame)
			}
		},
	})
	if err != nil {
		return fmt.Errorf("capture device: %w", err)
	}
	sc.capDev = cap

	pc := malgo.DefaultDeviceConfig(malgo.Playback)
	pc.Playback.Format, pc.Playback.Channels, pc.SampleRate = malgo.FormatS16, 1, DeviceRate
	pc.Playback.DeviceID = sc.playID.Pointer()
	play, err := malgo.InitDevice(sc.ctx.Context, pc, malgo.DeviceCallbacks{
		Data: func(out, _ []byte, frames uint32) {
			sc.mu.Lock()
			want := int(frames)
			got := want
			if len(sc.queue) < got {
				got = len(sc.queue)
			}
			for i := 0; i < got; i++ {
				v := uint16(sc.queue[i])
				out[2*i], out[2*i+1] = byte(v), byte(v>>8)
			}
			for i := 2 * got; i < 2*want; i++ {
				out[i] = 0 // underrun: silence
			}
			sc.queue = sc.queue[got:]
			sc.mu.Unlock()
		},
	})
	if err != nil {
		cap.Uninit()
		return fmt.Errorf("playback device: %w", err)
	}
	sc.playDev = play
	if err := cap.Start(); err != nil {
		return err
	}
	return play.Start()
}

func (sc *SoundCard) Play(s []int16) {
	sc.mu.Lock()
	up := sc.interp.Process(s) // two senders can meet where the PTT changes hands
	sc.queue = append(sc.queue, up...)
	if max := DeviceRate / 2; len(sc.queue) > max { // keep latency below 0.5 s
		sc.queue = sc.queue[len(sc.queue)-max:]
	}
	sc.mu.Unlock()
}

func (sc *SoundCard) Close() {
	if sc.capDev != nil {
		sc.capDev.Uninit()
	}
	if sc.playDev != nil {
		sc.playDev.Uninit()
	}
	if sc.ctx != nil {
		_ = sc.ctx.Uninit()
		sc.ctx.Free()
	}
}
