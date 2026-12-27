package audio

import (
	"math"
	"testing"
)

func TestMuLawKnownValues(t *testing.T) {
	got := MuLawEncode([]int16{0, 32767, -32768})
	if got[0] != 0xFF || got[1] != 0x80 || got[2] != 0x00 {
		t.Fatalf("encoded % x", got)
	}
	if v := MuLawDecode([]byte{0xFF})[0]; v != 0 {
		t.Fatalf("0xFF is %d", v)
	}
}

func TestMuLawRoundTrip(t *testing.T) {
	for v := -32000; v <= 32000; v++ {
		back := int(MuLawDecode(MuLawEncode([]int16{int16(v)}))[0])
		abs := v
		if abs < 0 {
			abs = -abs
		}
		if d := back - v; d > abs/16+8 || -d > abs/16+8 {
			t.Fatalf("%d came back as %d", v, back)
		}
	}
}

// through feeds 50 frames of a tone one by one and returns the output, the
// filter's start cut off.
func through(t *testing.T, hz, rate float64, in, out int, process func([]int16) []int16) []int16 {
	t.Helper()
	var all []int16
	n := 0
	for f := 0; f < 50; f++ {
		frame := make([]int16, in)
		for i := range frame {
			frame[i] = int16(10000 * math.Sin(2*math.Pi*hz*float64(n)/rate))
			n++
		}
		got := process(frame)
		if len(got) != out {
			t.Fatalf("%d samples in, %d out", in, len(got))
		}
		all = append(all, got...)
	}
	return all[out*5:]
}

// level is the amplitude of one frequency in s.
func level(s []int16, hz, rate float64) float64 {
	var re, im float64
	for i, v := range s {
		a := 2 * math.Pi * hz * float64(i) / rate
		re += float64(v) * math.Cos(a)
		im += float64(v) * math.Sin(a)
	}
	return 2 * math.Hypot(re, im) / float64(len(s))
}

func db(a, b float64) float64 { return 20 * math.Log10(a/b+1e-9) }

func TestToPhone(t *testing.T) {
	out := through(t, 1000, Rate, FrameSamples, 160, NewToPhone().Process)
	if d := db(level(out, 1000, PhoneRate), 10000); math.Abs(d) > 1 {
		t.Fatalf("1 kHz changed by %.1f dB", d)
	}
}

func TestFromPhone(t *testing.T) {
	out := through(t, 1000, PhoneRate, 160, FrameSamples, NewFromPhone().Process)
	if d := db(level(out, 1000, Rate), 10000); math.Abs(d) > 1 {
		t.Fatalf("1 kHz changed by %.1f dB", d)
	}
}

func TestToPhoneDoesNotAlias(t *testing.T) {
	out := through(t, 5000, Rate, FrameSamples, 160, NewToPhone().Process)
	// 5 kHz would fold down to 3 kHz.
	if d := db(level(out, 3000, PhoneRate), 10000); d > -30 {
		t.Fatalf("alias at %.1f dB", d)
	}
}

func TestFromPhoneHasNoImage(t *testing.T) {
	out := through(t, 3000, PhoneRate, 160, FrameSamples, NewFromPhone().Process)
	if d := db(level(out, 5000, Rate), level(out, 3000, Rate)); d > -30 {
		t.Fatalf("image at %.1f dB", d)
	}
}
