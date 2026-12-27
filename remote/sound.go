package remote

import (
	"log"
	"strings"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"

	"github.com/hg0mv/Rigway/audio"
)

// The sound of a phone: G.711 µ-law both ways, in 20 ms packets.

// A packet of 20 ms is 160 bytes; one far longer is not a phone's voice.
const maxVoicePacket = 1000

// offerSound gives the answer a track for the radio's sound, if the phone
// page has a place for one (an older page does not) and can take G.711.
func (c *session) offerSound() error {
	offer := c.pc.RemoteDescription()
	if offer == nil || !strings.Contains(offer.SDP, "\nm=audio ") || !strings.Contains(offer.SDP, "PCMU/8000") {
		return nil
	}
	track, err := webrtc.NewTrackLocalStaticSample(webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: audio.PhoneRate}, "audio", "rigway")
	if err != nil {
		return err
	}
	sender, err := c.pc.AddTrack(track)
	if err != nil {
		return err
	}
	// Only G.711 in the answer: a browser that lists Opus first would send
	// that, and it could not be heard here.
	for _, t := range c.pc.GetTransceivers() {
		if t.Sender() != sender {
			continue
		}
		if err := t.SetCodecPreferences([]webrtc.RTPCodecParameters{{
			RTPCodecCapability: webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypePCMU, ClockRate: audio.PhoneRate},
			PayloadType:        0,
		}}); err != nil {
			return err
		}
	}
	go func() { // the phone's reports have to be read for Pion to act on them
		b := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(b); err != nil {
				return
			}
		}
	}()
	go c.play(track)
	return nil
}

// play sends the radio's sound to the phone while it wants to hear it,
// from whichever sound device is current.
func (c *session) play(track *webrtc.TrackLocalStaticSample) {
	look := time.NewTicker(500 * time.Millisecond)
	defer look.Stop()
	var engine *audio.Engine
	var frames <-chan []int16
	cancel := func() {}
	defer func() { cancel() }()
	rate := audio.NewToPhone()
	for {
		var now *audio.Engine
		if c.a.sound != nil {
			now = c.a.sound()
		}
		if now != engine {
			cancel()
			engine, frames, cancel = now, nil, func() {}
			if now != nil {
				frames, cancel = now.Subscribe()
			}
		}
		for waiting := true; waiting; {
			select {
			case <-c.quit:
				return
			case <-look.C:
				waiting = false
			case frame, ok := <-frames:
				if !ok {
					frames = nil // that device is closed; the next look finds its successor
				} else if c.listening.Load() {
					// An error means no connection just now; the sound is then lost.
					_ = track.WriteSample(media.Sample{Data: audio.MuLawEncode(rate.Process(frame)), Duration: 20 * time.Millisecond})
				}
			}
		}
	}
}

// newer says whether packet seq comes after packet last; the numbers wrap.
func newer(last, seq uint16) bool { return int16(seq-last) > 0 }

// speak passes the phone's voice to the radio while the phone holds the PTT,
// and only then.
func (c *session) speak(track *webrtc.TrackRemote) {
	rate := audio.NewFromPhone()
	var last uint16
	heard, aired := false, false
	for {
		packet, _, err := track.ReadRTP()
		if err != nil {
			return
		}
		if !strings.EqualFold(track.Codec().MimeType, webrtc.MimeTypePCMU) ||
			len(packet.Payload) == 0 || len(packet.Payload) > maxVoicePacket ||
			(heard && !newer(last, packet.SequenceNumber)) {
			continue
		}
		last, heard = packet.SequenceNumber, true
		h := c.a.cur()
		if h == nil || h.PTTOwner() != c.owner || c.a.sound == nil {
			continue
		}
		if e := c.a.sound(); e != nil {
			if !aired {
				aired = true
				log.Printf("%s: the phone's microphone is on the air", c.owner)
			}
			e.Transmit(rate.Process(audio.MuLawDecode(packet.Payload)))
		}
	}
}
