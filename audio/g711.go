package audio

import "math/bits"

// A paired phone's sound travels as G.711 µ-law, which every browser knows:
// PhoneRate samples a second, a byte each.
const PhoneRate = 8000

const muBias, muClip = 0x84, 32635

// MuLawEncode compresses 16 bit samples to µ-law bytes.
func MuLawEncode(s []int16) []byte {
	b := make([]byte, len(s))
	for i, x := range s {
		v, sign := int(x), 0
		if v < 0 {
			v, sign = -v, 0x80
		}
		v = min(v, muClip) + muBias
		exp := bits.Len(uint(v)) - 8 // which octave above the bias
		b[i] = ^byte(sign | exp<<4 | (v>>(exp+3))&0x0F)
	}
	return b
}

// MuLawDecode is the inverse of MuLawEncode.
func MuLawDecode(b []byte) []int16 {
	s := make([]int16, len(b))
	for i, c := range b {
		c = ^c
		v := (int(c&0x0F)<<3+muBias)<<(c>>4&7) - muBias
		if c&0x80 != 0 {
			v = -v
		}
		s[i] = int16(v)
	}
	return s
}

// phoneLowpass runs at 24 kHz, the rate Rate and PhoneRate meet at.
var phoneLowpass = windowedSinc(97, 3600.0/24000)

// converter changes the rate by up/down through phoneLowpass.
type converter struct {
	up, down, phase int
	hist            []float64
}

func newConverter(up, down int) converter {
	return converter{up: up, down: down, hist: make([]float64, len(phoneLowpass))}
}

func (c *converter) process(in []int16) []int16 {
	out := make([]int16, 0, len(in)*c.up/c.down+1)
	n := len(c.hist)
	for _, s := range in {
		for k := 0; k < c.up; k++ {
			copy(c.hist, c.hist[1:])
			c.hist[n-1] = 0
			if k == 0 {
				c.hist[n-1] = float64(s) * float64(c.up) // zero-stuffing loses 1/up gain
			}
			if c.phase++; c.phase < c.down {
				continue
			}
			c.phase = 0
			var acc float64
			for i, h := range phoneLowpass {
				acc += h * c.hist[n-1-i]
			}
			out = append(out, clamp16(acc))
		}
	}
	return out
}

// ToPhone converts Rate samples to PhoneRate.
type ToPhone struct{ c converter }

func NewToPhone() *ToPhone                    { return &ToPhone{newConverter(2, 3)} }
func (r *ToPhone) Process(in []int16) []int16 { return r.c.process(in) }

// FromPhone converts PhoneRate samples to Rate.
type FromPhone struct{ c converter }

func NewFromPhone() *FromPhone                  { return &FromPhone{newConverter(3, 2)} }
func (r *FromPhone) Process(in []int16) []int16 { return r.c.process(in) }
