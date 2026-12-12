//go:build cgo

package audio

import (
	"testing"
	"time"
)

// Runs a real miniaudio device on the "null" backend that every system has
// (it is listed as "Discard all samples ... generate zero samples").
func TestSoundCardNullBackend(t *testing.T) {
	sc, err := OpenSoundCard("zero samples")
	if err != nil {
		t.Skipf("no null audio device: %v", err)
	}
	defer sc.Close()
	got := make(chan []int16, 10)
	if err := sc.Start(func(f []int16) {
		select {
		case got <- f:
		default:
		}
	}); err != nil {
		t.Fatal(err)
	}
	sc.Play(make([]int16, 2*FrameSamples))
	select {
	case f := <-got:
		if len(f) != FrameSamples {
			t.Fatalf("frame len %d", len(f))
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no capture frame from null device")
	}
}
