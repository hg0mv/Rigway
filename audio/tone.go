package audio

import (
	"math"
	"sync"
	"time"
)

// ToneDevice is a test device: its "RX" is a 1 kHz tone with a slow sweep
// tone above it, and it counts the TX samples it is given. Useful without a
// radio (-audio-device test) and in tests.
type ToneDevice struct {
	mu      sync.Mutex
	played  int
	stop    chan struct{}
	stopped sync.Once
}

func NewToneDevice() *ToneDevice { return &ToneDevice{stop: make(chan struct{})} }

func (t *ToneDevice) Start(onCapture func([]int16)) error {
	go func() {
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		var n int
		for {
			select {
			case <-t.stop:
				return
			case <-tick.C:
			}
			frame := make([]int16, FrameSamples)
			for i := range frame {
				ts := float64(n) / Rate
				sweep := 1500 + 1000*math.Sin(2*math.Pi*0.05*ts)
				v := 6000*math.Sin(2*math.Pi*1000*ts) + 3000*math.Sin(2*math.Pi*sweep*ts)
				frame[i] = int16(v)
				n++
			}
			onCapture(frame)
		}
	}()
	return nil
}

func (t *ToneDevice) Play(s []int16) {
	t.mu.Lock()
	t.played += len(s)
	t.mu.Unlock()
}

// Played returns how many TX samples were received.
func (t *ToneDevice) Played() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.played
}

func (t *ToneDevice) Close() { t.stopped.Do(func() { close(t.stop) }) }
