package audio

import "math"

// lowpass is used both for decimation and interpolation between DeviceRate
// and Rate; its cutoff is a little below Rate/2.
var lowpass = windowedSinc(97, 5000.0/DeviceRate)

// windowedSinc is a Blackman-windowed sinc FIR with unity gain at DC; cutoff
// is a fraction of the rate the filter runs at.
func windowedSinc(taps int, cutoff float64) []float64 {
	h := make([]float64, taps)
	var sum float64
	for i := range h {
		n := float64(i - taps/2)
		var sinc float64
		if n == 0 {
			sinc = 2 * cutoff
		} else {
			sinc = math.Sin(2*math.Pi*cutoff*n) / (math.Pi * n)
		}
		w := 0.42 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(taps-1)) + 0.08*math.Cos(4*math.Pi*float64(i)/float64(taps-1))
		h[i] = sinc * w
		sum += h[i]
	}
	for i := range h {
		h[i] /= sum
	}
	return h
}

func clamp16(v float64) int16 {
	if v > 32767 {
		return 32767
	}
	if v < -32768 {
		return -32768
	}
	return int16(math.Round(v))
}

// Decimator converts DeviceRate samples to Rate.
type Decimator struct {
	hist  []float64
	phase int
}

func NewDecimator() *Decimator { return &Decimator{hist: make([]float64, len(lowpass))} }

func (d *Decimator) Process(in []int16) []int16 {
	out := make([]int16, 0, len(in)/Factor+1)
	n := len(d.hist)
	for _, s := range in {
		copy(d.hist, d.hist[1:])
		d.hist[n-1] = float64(s)
		d.phase++
		if d.phase == Factor {
			d.phase = 0
			var acc float64
			for i, h := range lowpass {
				acc += h * d.hist[n-1-i]
			}
			out = append(out, clamp16(acc))
		}
	}
	return out
}

// Interpolator converts Rate samples to DeviceRate.
type Interpolator struct{ hist []float64 }

func NewInterpolator() *Interpolator { return &Interpolator{hist: make([]float64, len(lowpass))} }

func (p *Interpolator) Process(in []int16) []int16 {
	out := make([]int16, 0, len(in)*Factor)
	n := len(p.hist)
	for _, s := range in {
		for k := 0; k < Factor; k++ {
			copy(p.hist, p.hist[1:])
			if k == 0 {
				p.hist[n-1] = float64(s) * Factor // zero-stuffing loses 1/Factor gain
			} else {
				p.hist[n-1] = 0
			}
			var acc float64
			for i, h := range lowpass {
				acc += h * p.hist[n-1-i]
			}
			out = append(out, clamp16(acc))
		}
	}
	return out
}
