package remote

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/pion/webrtc/v4/pkg/media"

	"github.com/hg0mv/Rigway/audio"
)

func toneEngine(t *testing.T) (*audio.Engine, *audio.ToneDevice) {
	t.Helper()
	d := audio.NewToneDevice()
	e := audio.NewEngine(d)
	if err := e.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(e.Close)
	return e, d
}

func (p *phone) hello(t *testing.T) map[string]any {
	t.Helper()
	if p == nil {
		t.Fatal("no answer")
	}
	return p.await(t, "hello", func(m map[string]any) bool { return m["t"] == "hello" })
}

// speak sends a tone for as long as the test runs.
func (p *phone) speak(t *testing.T) {
	t.Helper()
	tone := make([]int16, 160)
	for i := range tone {
		tone[i] = int16(8000 * math.Sin(2*math.Pi*float64(i)/8))
	}
	payload := audio.MuLawEncode(tone)
	stop, done := make(chan struct{}), make(chan struct{})
	t.Cleanup(func() { close(stop); <-done })
	go func() {
		defer close(done)
		tick := time.NewTicker(20 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				_ = p.voice.WriteSample(media.Sample{Data: payload, Duration: 20 * time.Millisecond})
			}
		}
	}()
}

// hears waits for one packet of sound.
func (p *phone) hears(d time.Duration) []byte {
	select {
	case b := <-p.heard:
		return b
	case <-time.After(d):
		return nil
	}
}

// quiet says whether nothing arrives any more.
func (p *phone) quiet() bool {
	time.Sleep(200 * time.Millisecond)
	for len(p.heard) > 0 {
		<-p.heard
	}
	return p.hears(500*time.Millisecond) == nil
}

func TestPhoneHearsAfterAsking(t *testing.T) {
	_, _, snd, s := stationWithSound(t)
	e, _ := toneEngine(t)
	snd.Store(e)
	p := dial(t, s, s.Secret)
	if h := p.hello(t); h["audio"] != true {
		t.Fatalf("hello: %v", h)
	}
	if p.hears(500*time.Millisecond) != nil {
		t.Fatal("sound before it was asked for")
	}
	p.send(t, `{"t":"audio","on":true}`)
	var loudest float64
	for range 10 {
		b := p.hears(3 * time.Second)
		if len(b) != 160 {
			t.Fatalf("a packet of %d bytes", len(b))
		}
		var sum float64
		for _, v := range audio.MuLawDecode(b) {
			sum += float64(v) * float64(v)
		}
		loudest = max(loudest, math.Sqrt(sum/160))
	}
	if loudest < 1000 {
		t.Fatalf("RMS %.0f", loudest)
	}
	p.send(t, `{"t":"audio","on":false}`)
	if !p.quiet() {
		t.Fatal("sound after it was turned off")
	}
}

// grows says whether the device is being given samples.
func grows(d *audio.ToneDevice) bool {
	n := d.Played()
	time.Sleep(300 * time.Millisecond)
	return d.Played() > n
}

func TestPhoneVoiceOnlyUnderItsPTT(t *testing.T) {
	_, cur, snd, s := stationWithSound(t)
	e, dev := toneEngine(t)
	snd.Store(e)
	h := cur.Load()
	p := dial(t, s, s.Secret)
	p.hello(t)
	p.speak(t)
	time.Sleep(500 * time.Millisecond)
	if dev.Played() != 0 {
		t.Fatal("the phone's voice reached the radio without PTT")
	}

	p.send(t, `{"t":"ptt","on":true}`)
	if !owner(h, true, 2*time.Second) {
		t.Fatal("not keyed")
	}
	n := dev.Played()
	for range 8 {
		time.Sleep(100 * time.Millisecond)
		p.send(t, `{"t":"alive"}`)
	}
	// 800 ms at 12 kHz, with room for a slow start.
	if got := dev.Played() - n; got < 4000 {
		t.Fatalf("%d samples while keyed", got)
	}
	p.send(t, `{"t":"ptt","on":false}`)
	if !owner(h, false, 2*time.Second) {
		t.Fatal("not released")
	}
	time.Sleep(200 * time.Millisecond)
	if grows(dev) {
		t.Fatal("still heard after the PTT was let go")
	}

	if err := h.AcquirePTT("web:other"); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = h.ReleasePTT("web:other") }()
	if grows(dev) {
		t.Fatal("heard under another's PTT")
	}
}

func TestPhoneWithoutSound(t *testing.T) {
	_, cur, _, s := stationWithSound(t)
	p := dial(t, s, s.Secret)
	if h := p.hello(t); h["audio"] != false {
		t.Fatalf("hello: %v", h)
	}
	p.speak(t)
	p.send(t, `{"t":"audio","on":true}`)
	p.send(t, `{"t":"ptt","on":true}`)
	if !owner(cur.Load(), true, 2*time.Second) {
		t.Fatal("not keyed")
	}
	p.send(t, `{"t":"freq","hz":14074000}`)
	p.await(t, "new frequency", hasState("freq", float64(14074000)))
}

func TestSoundFollowsTheNewEngine(t *testing.T) {
	_, _, snd, s := stationWithSound(t)
	first, _ := toneEngine(t)
	snd.Store(first)
	p := dial(t, s, s.Secret)
	p.hello(t)
	p.send(t, `{"t":"audio","on":true}`)
	if p.hears(3*time.Second) == nil {
		t.Fatal("no sound")
	}
	second, _ := toneEngine(t)
	snd.Store(second)
	first.Close()
	time.Sleep(time.Second)
	for len(p.heard) > 0 {
		<-p.heard
	}
	if p.hears(2*time.Second) == nil {
		t.Fatal("no sound from the new device")
	}
}

func TestLateAndRepeatedPacketsAreNotNewer(t *testing.T) {
	for _, c := range []struct {
		last, seq uint16
		want      bool
	}{{5, 6, true}, {65535, 0, true}, {6, 6, false}, {6, 5, false}, {0, 65535, false}} {
		if newer(c.last, c.seq) != c.want {
			t.Errorf("newer(%d, %d) = %v", c.last, c.seq, !c.want)
		}
	}
}

// The sound device may start after the phone has connected, or be chosen later.
func TestPhoneIsToldWhenSoundComesAndGoes(t *testing.T) {
	_, _, snd, s := stationWithSound(t)
	p := dial(t, s, s.Secret)
	p.hello(t)
	told := func(on bool) {
		t.Helper()
		p.await(t, "news of the sound", func(m map[string]any) bool { return m["t"] == "audio" && m["on"] == on })
	}
	e, _ := toneEngine(t)
	snd.Store(e)
	told(true)
	p.send(t, `{"t":"audio","on":true}`)
	if p.hears(3*time.Second) == nil {
		t.Fatal("no sound from the late device")
	}
	snd.Store(nil)
	told(false)
}

// A browser that cannot be told to prefer G.711 lists Opus first; the answer
// must still settle on G.711, or the voice would be dropped unheard.
func TestAnswerSettlesOnG711(t *testing.T) {
	_, _, s := station(t)
	p := dial(t, s, s.Secret)
	p.hello(t)
	if offer := p.pc.LocalDescription().SDP; !strings.Contains(offer, "opus/48000") {
		t.Fatal("the test phone no longer offers Opus")
	}
	for _, line := range strings.Split(p.pc.RemoteDescription().SDP, "\r\n") {
		if strings.HasPrefix(line, "m=audio ") {
			if f := strings.Fields(line); len(f) != 4 || f[3] != "0" {
				t.Fatalf("answer: %q", line)
			}
			return
		}
	}
	t.Fatal("no audio in the answer")
}
