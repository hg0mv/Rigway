package audio

import (
	"math"
	"testing"
	"time"
)

func tone(freq float64, rate, n int) []int16 {
	s := make([]int16, n)
	for i := range s {
		s[i] = int16(10000 * math.Sin(2*math.Pi*freq*float64(i)/float64(rate)))
	}
	return s
}

func peak(s []int16) int {
	m := 0
	for _, v := range s {
		if a := int(math.Abs(float64(v))); a > m {
			m = a
		}
	}
	return m
}

func TestDecimatorPassesVoiceBand(t *testing.T) {
	out := NewDecimator().Process(tone(1000, DeviceRate, DeviceRate))
	if len(out) != Rate {
		t.Fatalf("len = %d, want %d", len(out), Rate)
	}
	if p := peak(out[200:]); p < 9500 || p > 10500 {
		t.Fatalf("1 kHz peak after decimation = %d, want about 10000", p)
	}
}

func TestDecimatorRejectsAliases(t *testing.T) {
	// 10 kHz would alias onto 2 kHz at 12 kHz; the filter must remove it.
	out := NewDecimator().Process(tone(10000, DeviceRate, DeviceRate))
	if p := peak(out[200:]); p > 100 {
		t.Fatalf("10 kHz leaked through with peak %d", p)
	}
}

func TestInterpolatorKeepsLevel(t *testing.T) {
	out := NewInterpolator().Process(tone(1000, Rate, Rate))
	if len(out) != DeviceRate {
		t.Fatalf("len = %d, want %d", len(out), DeviceRate)
	}
	if p := peak(out[800:]); p < 9500 || p > 10500 {
		t.Fatalf("1 kHz peak after interpolation = %d, want about 10000", p)
	}
}

func TestEncodeDecode(t *testing.T) {
	in := []int16{0, 1, -1, 32767, -32768}
	got := Decode(Encode(in))
	for i := range in {
		if got[i] != in[i] {
			t.Fatalf("roundtrip %v -> %v", in, got)
		}
	}
}

func TestEngineFansOut(t *testing.T) {
	dev := NewToneDevice()
	e := NewEngine(dev)
	a, ua := e.Subscribe()
	b, ub := e.Subscribe()
	defer ua()
	defer ub()
	if err := e.Start(); err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	for _, ch := range []<-chan []int16{a, b} {
		select {
		case f := <-ch:
			if len(f) != FrameSamples {
				t.Fatalf("frame len %d", len(f))
			}
		case <-time.After(time.Second):
			t.Fatal("no frame")
		}
	}
	e.Transmit(make([]int16, 240))
	if dev.Played() != 240 {
		t.Fatalf("played %d", dev.Played())
	}
}

func TestPickDeviceSkipsMonitor(t *testing.T) {
	capture := []string{
		"Monitor of PCM2902 Audio Codec Analóg sztereó",
		"PCM2902 Audio Codec Analóg monó",
		"Family 17h/19h HD Audio Controller Digital Microphone",
	}
	if got := pickDevice(capture, "pcm2902"); got != 1 {
		t.Fatalf("picked %d, want 1 (the real codec input)", got)
	}
	if got := pickDevice([]string{"Monitor of X"}, "x"); got != 0 {
		t.Fatalf("monitor-only match: got %d, want 0", got)
	}
	playback := []string{"PCM2902 Audio Codec Analóg sztereó", "Family 17h/19h HD Audio Controller Speaker + Headphones"}
	if got := pickDevice(playback, "PCM2902 Audio Codec Analóg monó"); got != 0 {
		t.Fatalf("full capture name on playback side: got %d, want 0", got)
	}
	if got := pickDevice(capture, "nope"); got != -1 {
		t.Fatalf("no match: got %d", got)
	}
}

// Windows names the two sides of a card differently; only the part in
// parentheses is the card. The setup page saves the capture side's name.
func TestPickDeviceWindowsNames(t *testing.T) {
	playback := []string{
		"Speakers (Realtek(R) Audio)",
		"Hangszórók (USB Audio CODEC )",
		"Speakers (2- USB Audio CODEC )",
	}
	for saved, want := range map[string]int{
		"Mikrofon (USB Audio CODEC )":      1,
		"Microphone (2- USB Audio CODEC )": 2,
		"Microphone (3- USB Audio CODEC )": 1, // renumbered after replugging
		"Microphone (Realtek(R) Audio)":    0,
		"Microphone (Some Other Headset)":  -1, // never some other card
		"Speakers (Some Other Headset)":    -1,
		"USB Audio CODEC":                  1, // typed by hand
	} {
		if got := pickDevice(playback, saved); got != want {
			t.Errorf("%q: %d, want %d", saved, got, want)
		}
	}
}
