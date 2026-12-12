// Package audio moves the radio's audio between the USB sound card and the
// browser. The browser side always works at Rate (12 kHz, 16-bit mono),
// enough for SSB/CW/digital audio up to 6 kHz; sound cards run at 48 kHz
// and are resampled with an FIR filter.
package audio

import (
	"encoding/binary"
	"sync"
)

const (
	Rate         = 12000 // browser-side sample rate
	DeviceRate   = 48000 // sound card sample rate
	Factor       = DeviceRate / Rate
	FrameSamples = Rate / 50 // 20 ms frames
)

// Device is a full-duplex audio device working at Rate.
type Device interface {
	// Start begins capturing; onCapture receives frames of RX audio.
	Start(onCapture func([]int16)) error
	// Play queues TX audio (towards the radio's audio input).
	Play([]int16)
	Close()
}

// Engine fans the captured RX audio out to subscribers and passes TX audio
// to the device.
type Engine struct {
	dev  Device
	mu   sync.Mutex
	subs map[chan []int16]struct{}
}

func NewEngine(dev Device) *Engine {
	return &Engine{dev: dev, subs: map[chan []int16]struct{}{}}
}

func (e *Engine) Start() error { return e.dev.Start(e.broadcast) }

// Close stops the device and ends every subscription.
func (e *Engine) Close() {
	e.dev.Close()
	e.mu.Lock()
	defer e.mu.Unlock()
	for ch := range e.subs {
		delete(e.subs, ch)
		close(ch)
	}
}

// Transmit sends TX audio to the radio.
func (e *Engine) Transmit(s []int16) { e.dev.Play(s) }

// Subscribe returns a channel of RX frames. Slow readers lose frames rather
// than delaying the others.
func (e *Engine) Subscribe() (<-chan []int16, func()) {
	ch := make(chan []int16, 50)
	e.mu.Lock()
	e.subs[ch] = struct{}{}
	e.mu.Unlock()
	return ch, func() {
		e.mu.Lock()
		if _, ok := e.subs[ch]; ok {
			delete(e.subs, ch)
			close(ch)
		}
		e.mu.Unlock()
	}
}

func (e *Engine) broadcast(frame []int16) {
	e.mu.Lock()
	defer e.mu.Unlock()
	for ch := range e.subs {
		select {
		case ch <- frame:
		default:
		}
	}
}

// Encode turns samples into little-endian bytes for the wire.
func Encode(s []int16) []byte {
	b := make([]byte, 2*len(s))
	for i, v := range s {
		binary.LittleEndian.PutUint16(b[2*i:], uint16(v))
	}
	return b
}

// Decode is the inverse of Encode; a trailing odd byte is ignored.
func Decode(b []byte) []int16 {
	s := make([]int16, len(b)/2)
	for i := range s {
		s[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return s
}
