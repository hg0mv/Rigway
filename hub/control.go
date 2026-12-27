package hub

import (
	"strings"

	"github.com/hg0mv/Rigway/msg"
)

// The checks on what a user of the web page or of a paired phone asks for.
var (
	ErrFreqRange   error = msg.New("err.freq_range")
	ErrUnknownMode error = msg.New("err.unknown_mode")
)

var modes = map[string]bool{"USB": true, "LSB": true, "CW": true, "CWR": true, "AM": true, "FM": true,
	"RTTY": true, "RTTYR": true, "PKTUSB": true, "PKTLSB": true, "PKTFM": true}

// Tune sets the frequency, if it is one a radio could have.
func (h *Hub) Tune(hz int64) error {
	if hz < 100_000 || hz > 3_000_000_000 {
		return ErrFreqRange
	}
	return h.rig.SetFreq(hz)
}

// SetModeChecked sets a known mode with a sensible passband.
func (h *Hub) SetModeChecked(mode string, passband int) error {
	mode = strings.ToUpper(mode)
	if !modes[mode] || passband < 0 || passband > 50_000 {
		return ErrUnknownMode
	}
	return h.rig.SetMode(mode, passband)
}
